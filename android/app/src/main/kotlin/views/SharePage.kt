package ai.semenov.hegemon

import android.content.Context
import android.content.Intent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay

/** What is shared, a few words to it if there are any, and where it goes: one screen (SharePage.swift). */
@Composable fun SharePage(computers: Computers, sharing: Sharing, close: () -> Unit) {
    val context = LocalContext.current; val prefs = remember { context.getSharedPreferences("settings", Context.MODE_PRIVATE) }; val focus = LocalFocusManager.current
    var computer by rememberSaveable { mutableStateOf(computers.current?.computer?.id) }
    val store = computers.all.find { it.id == computer }?.let(computers::store) ?: computers.current
    var chosen by rememberSaveable(computer) { mutableStateOf<String?>(null) }
    val last = remember(computer) { prefs.getString("share $computer", null) }
    // The one chosen the last time is on top, the rest by when they were last used
    val all = store?.let { SharePlace.all(it.list, it.projects) }?.let { l -> l.sortedByDescending { it.id == last } }
    val place = all?.let { l -> l.find { it.id == chosen } ?: l.firstOrNull() }
    val stage = sharing.stage; val writing = stage == Sharing.Stage.Writing
    val ready = writing && !sharing.loading && place != null && !(sharing.nothing && sharing.words.text.isBlank())
    LaunchedEffect(stage) { if (stage == Sharing.Stage.Sent) delay(900) else if (stage is Sharing.Stage.Later) delay(3_500) else return@LaunchedEffect; close() }

    Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Top)), horizontalAlignment = Alignment.CenterHorizontally) {
        Bounded { Row(Modifier.wide().heightIn(min = 56.dp).padding(start = 4.dp, end = 16.dp), Arrangement.spacedBy(4.dp), Alignment.CenterVertically) {
            IconPress(Glyph.Cross, if (writing) tr("Cancel", "Отмена") else tr("Close", "Закрыть"), Theme.text, 18, close)
            Text("Lunokod", Modifier.weight(1f).semantics { heading() }, style = ui(20, FontWeight.SemiBold))
            if (store != null && (writing || stage == Sharing.Stage.Sending)) Box(Modifier.clip(CircleShape).then(if (ready || !writing) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)).clickable(ready, role = Role.Button) {
                focus.clearFocus(); place?.let { prefs.edit().putString("share $computer", it.id).apply(); sharing.send(store, it) }
            }.heightIn(min = 44.dp).widthIn(min = 90.dp).padding(horizontal = 18.dp, vertical = 8.dp), Alignment.Center) {
                if (writing) Text(tr("Send", "Отправить"), style = ui(15.5, FontWeight.SemiBold, if (ready) Theme.ground else Theme.muted)) else CircularProgressIndicator(Modifier.size(20.dp), color = Theme.ground, strokeWidth = 2.dp)
            }
        } }
        if (store == null) End(Glyph.Laptop, tr("No computer yet", "Компьютера пока нет"), tr("Open Lunokod and connect your computer, then share again.", "Откройте Lunokod, подключите компьютер и поделитесь ещё раз.")) {
            MainButton(tr("Open Lunokod", "Открыть Lunokod"), Modifier.widthIn(max = 320.dp)) { context.startActivity(Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)); close() }
        } else when (stage) {
            Sharing.Stage.Sent -> End(Glyph.Check, tr("Sent", "Отправлено"), place?.name.orEmpty())
            is Sharing.Stage.Later -> End(Glyph.Clock, tr("Will be sent later", "Отправится позже"), stage.why)
            else -> {
                val query = rememberTextFieldState(); val q = query.text.toString().trim()
                LazyColumn(Modifier.weight(1f).fillMaxWidth().imePadding().alpha(if (writing) 1f else 0.5f), contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 6.dp, bottom = 30.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                    item("what") { Column(Modifier.wide(), Arrangement.spacedBy(10.dp)) {
                        sharing.problem?.let { Text(it, style = ui(14, color = Theme.red).airy()) }
                        Line(sharing.words, tr("Add a few words", "Добавить слова"), writing, 6)
                        What(sharing, writing)
                        Row(Modifier.fillMaxWidth().padding(top = 10.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
                            Text(tr("Where to", "Куда"), Modifier.weight(1f).semantics { heading() }, style = ui(15, FontWeight.SemiBold, Theme.muted))
                            if (computers.all.size > 1) Which(computers, store) { computer = it }
                        }
                        if ((all?.size ?: 0) > 8) Line(query, tr("Search", "Поиск"), writing, 1)
                        if (all == null) Text(tr("Open Lunokod once: it learns there which projects there are.", "Откройте Lunokod один раз: так он узнает, какие есть проекты."), style = quiet(15))
                    } }
                    items(all.orEmpty().filter { q.isEmpty() || it.name.contains(q, ignoreCase = true) }, { it.id }) { p ->
                        val on = p.id == place?.id
                        Column(Modifier.wide()) {
                            Row(Modifier.fillMaxWidth().selectable(on, writing, Role.RadioButton) { chosen = p.id; focus.clearFocus() }.heightIn(min = 52.dp).padding(vertical = 6.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
                                val new = p.kind == SharePlace.Kind.NewTopic
                                Sign(when (p.kind) { SharePlace.Kind.NewTopic -> Glyph.Compose; SharePlace.Kind.Topic -> Glyph.Bubble; SharePlace.Kind.General -> Glyph.Stack; SharePlace.Kind.Project -> Glyph.Folder }, 16, if (new) Theme.accent else Theme.muted)
                                Text(p.name, Modifier.weight(1f), style = ui(16, if (on) FontWeight.SemiBold else FontWeight.Normal, if (p.kind == SharePlace.Kind.Project) Theme.violet else Theme.text), maxLines = 1, overflow = TextOverflow.Ellipsis)
                                if (on) Sign(Glyph.Check, 15, Theme.accent)
                            }
                            Between(34)
                        }
                    }
                    item("end") { Box(Modifier.navigationBarsPadding()) }
                }
            }
        }
    }
}

@Composable private fun What(sharing: Sharing, writing: Boolean) {
    if (sharing.enclosed.isNotEmpty() || sharing.loading) Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        for (e in sharing.enclosed) { val away = if (writing) ({ sharing.remove(e) }) else null; if (e.picture) SmallPicture(e, away) else FileChip(e, away) }
        if (sharing.loading) Box(Modifier.size(72.dp), Alignment.Center) { CircularProgressIndicator(Modifier.size(22.dp), color = Theme.muted, strokeWidth = 2.dp) }
    }
    if (sharing.text.isNotEmpty()) Text(sharing.text, Modifier.fillMaxWidth().padding(vertical = 4.dp).beside(SolidColor(Theme.violet), 12.dp), style = ui(15).airy(), maxLines = 5, overflow = TextOverflow.Ellipsis)
    if (!sharing.loading && sharing.nothing) Text(tr("Couldn't read what was shared.", "Не удалось прочитать то, чем вы поделились."), style = quiet(15))
    sharing.left?.let { Text(it, style = quiet(13)) }
}

@Composable private fun Line(state: TextFieldState, words: String, on: Boolean, lines: Int) = BasicTextField(state, Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.surface), enabled = on, textStyle = ui(17, color = Theme.text), cursorBrush = SolidColor(Theme.accent),
    keyboardOptions = KeyboardOptions(if (lines > 1) KeyboardCapitalization.Sentences else KeyboardCapitalization.None), lineLimits = if (lines > 1) TextFieldLineLimits.MultiLine(1, lines) else TextFieldLineLimits.SingleLine,
    decorator = { inner -> Box(Modifier.heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 11.dp), Alignment.CenterStart) { if (state.text.isEmpty()) Text(words, style = ui(17, color = Theme.faint), maxLines = 1); inner() } })

@Composable private fun Which(computers: Computers, now: Store, turn: (String) -> Unit) {
    var open by rememberSaveable { mutableStateOf(false) }
    Row(Modifier.clip(CircleShape).clickable(role = Role.Button) { open = true }.heightIn(min = 44.dp).padding(horizontal = 10.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
        Text(now.computer.name, Modifier.widthIn(max = 200.dp), style = ui(15, color = Theme.link), maxLines = 1, overflow = TextOverflow.MiddleEllipsis); Sign(Glyph.UpDown, 11, Theme.link)
    }
    if (open) Panel({ open = false }) { leave -> for (c in computers.all) Choice(if (c.id == now.computer.id) Glyph.Check else Glyph.Laptop, c.name, if (c.id == now.computer.id) Theme.accent else Theme.text) { leave { turn(c.id) } } }
}

@Composable private fun End(glyph: Glyph, title: String, text: String, more: @Composable () -> Unit = {}) = Column(Modifier.fillMaxSize().padding(horizontal = 32.dp).padding(bottom = 60.dp), Arrangement.spacedBy(12.dp, Alignment.CenterVertically), Alignment.CenterHorizontally) {
    Sign(glyph, 30, Theme.accent); Text(title, style = ui(20, FontWeight.SemiBold)); Text(text, style = quiet(15), textAlign = TextAlign.Center); more()
}

/** Over the list, while something shared isn't sent: where it goes, that it goes by itself, or why the computer didn't take it and what to do (SharedWaiting). */
@Composable fun SharedWaiting(store: Store) {
    val all = store.shared.ifEmpty { return }; var menu by rememberSaveable { mutableStateOf<String?>(null) }
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised)) {
        all.forEachIndexed { i, m ->
            if (i > 0) Between()
            Row(Modifier.fillMaxWidth().padding(start = 16.dp, top = 11.dp, bottom = 11.dp), Arrangement.spacedBy(12.dp)) {
                Sign(if (m.error == null) Glyph.Clock else Glyph.Alert, 16, if (m.error == null) Theme.muted else Theme.red, Modifier.padding(top = 2.dp))
                Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
                    Text(if (m.error == null) tr("Shared, not sent yet", "Из «Поделиться», ещё не отправлено") else tr("Shared, not sent", "Из «Поделиться», не отправлено"), style = ui(15, FontWeight.SemiBold))
                    Text(m.brief, style = ui(14), maxLines = 2, overflow = TextOverflow.Ellipsis)
                    Text(m.error ?: m.place?.name.orEmpty().let { tr("To: $it. It will go by itself once the computer answers.", "Куда: $it. Уйдёт само, когда компьютер ответит.") }, style = quiet(13))
                }
                IconPress(Glyph.Dots, tr("Actions", "Действия"), size = 17) { menu = m.id }
            }
        }
    }
    all.find { it.id == menu }?.let { m -> Panel({ menu = null }) { leave ->
        Choice(Glyph.ArrowUp, tr("Send again", "Отправить ещё раз")) { leave { store.shareAgain(m) } }
        if (m.error != null && m.place?.kind != SharePlace.Kind.NewTopic) Choice(Glyph.Bubble, tr("Send to a new topic", "Отправить в новую тему")) { leave { store.shareAgain(m, SharePlace.newTopic) } }
        Choice(Glyph.Trash, tr("Remove", "Убрать"), Theme.red) { leave { store.dropShared(m) } }
    } }
}
