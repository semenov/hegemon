package ai.semenov.hegemon

import android.Manifest
import android.content.ActivityNotFoundException
import android.content.ClipboardManager
import android.content.Context
import android.content.pm.PackageManager
import android.text.format.Formatter
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

// What goes with a message (AttachSheet.swift, ComposerAttachments.swift, SecretSheet.swift). The pictures are chosen in the system's own picker, which
// needs no leave to see them all, so there's no strip of the latest ones here.

val Context.app get() = applicationContext as? HegemonApp

/** What the plus offers. The pickers belong to the composer: the panel is gone by the time they answer. */
@Composable fun AttachPanel(field: Field, open: Boolean, close: () -> Unit) {
    val context = LocalContext.current; val taking = context.app?.taking; var secret by rememberSaveable { mutableStateOf(false) }
    val pictures = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia(Enclosure.PICTURES)) { taking?.into(field, it, true) }
    val files = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { taking?.into(field, it, false) }
    val camera = rememberLauncherForActivityResult(ActivityResultContracts.TakePicture()) { if (it) taking?.taken(field) }
    val none = tr("No app for that on this device.", "На этом устройстве нет подходящего приложения.")
    fun start(what: () -> Unit) = try { what() } catch (_: ActivityNotFoundException) { field.trouble = none }
    fun photo() = start { taking?.forCamera()?.let(camera::launch) }
    // The manifest names the camera, for the QR code: then the camera's own app is only started for whoever may use it
    val leave = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { yes -> if (yes) photo() else field.trouble = tr("Hegemon isn't allowed to use the camera. Allow it in the system's settings, or take the picture first and choose it from the photos.", "Hegemon не разрешено пользоваться камерой. Разрешите это в настройках системы или сначала снимите, а потом выберите из фото.") }

    if (open) Panel(close) { gone ->
        Row(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 8.dp), Arrangement.SpaceBetween, Alignment.CenterVertically) {
            Text(tr("Attach", "Прикрепить"), style = ui(19, FontWeight.SemiBold))
            field.room.let { if (it < Enclosure.PICTURES) Text(tr("Up to $it more", "Ещё до $it"), style = ui(13.5, color = Theme.faint)) }
        }
        fun roomy(then: () -> Unit) { if (field.room > 0) then() else field.trouble = Enclosure.tooMany }
        Choice(Glyph.Photo, tr("Photos", "Фото")) { gone { roomy { start { pictures.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) } } } }
        if (remember { context.packageManager.hasSystemFeature(PackageManager.FEATURE_CAMERA_ANY) }) Choice(Glyph.Camera, tr("Camera", "Камера")) {
            gone { roomy { if (context.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) photo() else leave.launch(Manifest.permission.CAMERA) } }
        }
        Choice(Glyph.Doc, tr("Files", "Файлы")) { gone { start { files.launch(arrayOf("*/*")) } } }
        Choice(Glyph.Key, tr("Secret", "Секрет")) { gone { secret = true } }
    }
    if (secret) SecretPanel({ secret = false }) { field.addSecret(it) }
    field.trouble?.let { Said(tr("Can't attach", "Нельзя прикрепить"), it) { field.trouble = null } }
}

/** A token or a password to go with the message: pasted, it's there at once; typed, with Add. Not kept through a turn of the phone: it would be written down. */
@Composable private fun SecretPanel(close: () -> Unit, add: (String) -> Unit) {
    val value = remember { TextFieldState() }; val focus = remember { FocusRequester() }; val clipboard = LocalContext.current.getSystemService(ClipboardManager::class.java)
    Panel(close) { gone ->
        fun done(s: String) = s.trim().let { if (it.isNotEmpty()) gone { add(it) } }
        LaunchedEffect(Unit) { focus.requestFocus() }
        Column(Modifier.padding(horizontal = 22.dp, vertical = 8.dp), Arrangement.spacedBy(14.dp)) {
            Text(tr("Secret", "Секрет"), style = ui(19, FontWeight.SemiBold))
            Text(tr("The agent can use it but doesn't see it. Say in your message what it is, like “the token from Telegram”.", "Агент может им пользоваться, но не видит его. Напишите в сообщении, что это, например «токен из Телеграма»."), style = quiet(14.5))
            OutlinedSecureTextField(value, Modifier.fillMaxWidth().focusRequester(focus), textStyle = ui(16, color = Theme.text), placeholder = { Text(tr("Token, key or password", "Токен, ключ или пароль"), style = ui(16, color = Theme.faint)) },
                keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, keyboardType = KeyboardType.Password), onKeyboardAction = { done(value.text.toString()) })
            QuietButton(tr("Paste", "Вставить")) { clipboard.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.text?.let { done(it.toString()) } }
            MainButton(tr("Add", "Добавить"), Modifier, value.text.isNotBlank()) { done(value.text.toString()) }
        }
    }
}

private val round = RoundedCornerShape(18.dp)

/** What's attached, over the words. `fixed`: it's being sent. */
@Composable fun Attached(field: Field, fixed: Boolean) = Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(6.dp), Arrangement.spacedBy(8.dp)) {
    for (e in field.enclosed) if (e.picture) SmallPicture(e, if (fixed) null else ({ field.remove(e) })) else FileChip(e, if (fixed) null else ({ field.remove(e) }))
    field.secrets.forEachIndexed { n, s -> Chip(Glyph.Key, Theme.accent, tr("Secret", "Секрет"), s.length.let { tr(if (it == 1) "1 character" else "$it characters", many(it, "символ", "символа", "символов")) }, if (fixed) null else ({ field.removeSecret(n) })) }
    repeat(field.coming) { Box(Modifier.size(64.dp).clip(round).background(Theme.raised), Alignment.Center) { Beacon(Beacon.Working, 7.dp) } }
}

@Composable fun SmallPicture(e: Enclosure, away: (() -> Unit)?) {
    val world = LocalContext.current.app?.world; var viewing by rememberSaveable { mutableStateOf(false) }
    suspend fun small() = Unpacked.get("${e.id} small", 240) { e.thumb.orEmpty().base64() }
    val image by produceState<ImageBitmap?>(Unpacked.now("${e.id} small", 240), e.id) { if (value == null) value = try { small() } catch (_: PictureTrouble) { null } }
    Box(Modifier.size(72.dp).clip(round).background(Theme.raised).clickable { viewing = true }) {
        image?.let { Image(it, tr("Picture", "Картинка"), Modifier.fillMaxSize(), contentScale = ContentScale.Crop) }
        if (away != null) Away(Modifier.align(Alignment.TopEnd), away)
    }
    if (viewing && world != null) Viewer(1, 0, { viewing = false }, { small() }) { Unpacked.get(e.id, 4096) { world.enclosed(e) } }
}

@Composable fun FileChip(e: Enclosure, away: (() -> Unit)?) = Chip(Glyph.Doc, Theme.violet, e.name, Formatter.formatShortFileSize(LocalContext.current, e.size), away)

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
