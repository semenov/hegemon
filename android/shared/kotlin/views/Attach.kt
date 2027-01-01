package ai.semenov.hegemon

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.material3.OutlinedSecureTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

// What goes with a message (AttachSheet.swift, ComposerAttachments.swift, SecretSheet.swift). The pictures are chosen in the system's own picker, which
// needs no leave to see them all, so there's no strip of the latest ones here.

/** A token or a password to go with the message: pasted, it's there at once; typed, with Add. Not kept through a turn of the phone: it would be written down. */
@Composable internal fun SecretPanel(close: () -> Unit, /** One the agent asked for, on its card: it's only typed here. */ name: String? = null, /** It may be for all projects. */ shares: Boolean = false, add: (String, shared: Boolean) -> Unit) {
    val value = remember { TextFieldState() }; val focus = remember { FocusRequester() }; val shell = LocalShell.current; var shared by remember { mutableStateOf(false) }
    Panel(close) { gone ->
        fun done(s: String) = s.trim().let { if (it.isNotEmpty()) gone { add(it, shared) } }
        LaunchedEffect(Unit) { focus.requestFocus() }
        Column(Modifier.padding(horizontal = 22.dp, vertical = 8.dp), Arrangement.spacedBy(14.dp)) {
            Text(name ?: tr("Secret", "Секрет"), style = ui(19, FontWeight.SemiBold))
            Text(if (name != null) tr("The agent can use it but doesn't see it.", "Агент может им пользоваться, но не видит его.") else tr("The agent can use it but doesn't see it. Say in your message what it is, like “the token from Telegram”.", "Агент может им пользоваться, но не видит его. Напишите в сообщении, что это, например «токен из Телеграма»."), style = quiet(14.5))
            if (shares) SharedSwitch(shared) { shared = it } // over the field: what's pasted goes at once
            OutlinedSecureTextField(value, Modifier.fillMaxWidth().focusRequester(focus), textStyle = ui(16, color = Theme.text), placeholder = { Text(tr("Token, key or password", "Токен, ключ или пароль"), style = ui(16, color = Theme.faint)) },
                keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, keyboardType = KeyboardType.Password, imeAction = ImeAction.Done), onKeyboardAction = { done(value.text.toString()) })
            QuietButton(tr("Paste", "Вставить")) { shell.pasted()?.let(::done) }
            MainButton(if (name != null) tr("Done", "Готово") else tr("Add", "Добавить"), Modifier, value.text.isNotBlank()) { done(value.text.toString()) }
        }
    }
}

private val round = RoundedCornerShape(18.dp)

/** What's attached, over the words. `fixed`: it's being sent. */
@Composable fun Attached(field: Field, fixed: Boolean) = Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(6.dp), Arrangement.spacedBy(8.dp)) {
    for (e in field.enclosed) if (e.picture) SmallPicture(e, if (fixed) null else ({ field.remove(e) })) else FileChip(e, if (fixed) null else ({ field.remove(e) }))
    field.secrets.forEachIndexed { n, s -> Chip(Glyph.Key, Theme.accent, tr("Secret", "Секрет"), s.value.length.let { tr(if (it == 1) "1 character" else "$it characters", many(it, "символ", "символа", "символов")) }, if (fixed) null else ({ field.removeSecret(n) })) }
    repeat(field.coming) { Box(Modifier.size(64.dp).clip(round).background(Theme.raised), Alignment.Center) { Beacon(Beacon.Working, 7.dp) } }
}

@Composable fun SmallPicture(e: Enclosure, away: (() -> Unit)?) {
    val world = LocalShell.current.world; var viewing by rememberSaveable { mutableStateOf(false) }
    val room = with(LocalDensity.current) { Room(72.dp.roundToPx(), cover = true) }
    // Of the picture itself: the small one that goes with the message has fewer pixels than this place
    suspend fun small() = Unpacked.get("${e.id} small", room) { try { world?.enclosed(e) } catch (_: PictureTrouble) { null } ?: e.thumb.orEmpty().base64() }
    val image by produceState<ImageBitmap?>(Unpacked.now("${e.id} small", room), e.id) { if (value == null) value = try { small() } catch (_: PictureTrouble) { null } }
    Box(Modifier.size(72.dp).clip(round).background(Theme.raised).clickable { viewing = true }) {
        image?.let { Image(it, tr("Picture", "Картинка"), Modifier.fillMaxSize(), contentScale = ContentScale.Crop) }
        if (away != null) Away(Modifier.align(Alignment.TopEnd), away)
    }
    if (viewing && world != null) Viewer(1, 0, { viewing = false }, { small() }) { Unpacked.get(e.id, Room(4096)) { world.enclosed(e) } }
}

@Composable fun FileChip(e: Enclosure, away: (() -> Unit)?) = Chip(Glyph.Doc, Theme.violet, e.name, LocalShell.current.size(e.size), away)

@Composable private fun Chip(glyph: Glyph, color: androidx.compose.ui.graphics.Color, name: String, more: String, away: (() -> Unit)?) = Box(Modifier.clip(round).background(Theme.raised)) {
    Column(Modifier.widthIn(min = 110.dp, max = 190.dp).heightIn(min = 72.dp).padding(start = 11.dp, end = if (away != null) 34.dp else 11.dp, top = 9.dp, bottom = 9.dp), Arrangement.spacedBy(2.dp)) {
        Sign(glyph, 14, color)
        Text(name, style = ui(12.5, FontWeight.Medium), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
        Text(more, style = ui(11, color = Theme.muted), maxLines = 1)
    }
    if (away != null) Away(Modifier.align(Alignment.TopEnd), away)
}

@Composable private fun Away(modifier: Modifier, does: () -> Unit) {
    val name = tr("Remove", "Убрать")
    Box(modifier.size(36.dp).clickable(role = Role.Button, onClick = does).semantics { contentDescription = name }, Alignment.Center) {
        Box(Modifier.size(20.dp).clip(CircleShape).background(Theme.ground.copy(alpha = 0.8f)), Alignment.Center) { Sign(Glyph.Cross, 9, Theme.text) }
    }
}
