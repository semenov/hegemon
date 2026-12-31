package ai.semenov.hegemon

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em

/** Which page is on the screen. */
@Composable fun Root(computers: Computers) {
    val store = computers.current
    val tying = computers.tying
    // The page that ties one more, or this one again; it goes once that has worked.
    var adding by rememberSaveable { mutableStateOf<String?>(null) }
    val tied = tying.done
    var seen by remember { mutableStateOf(tied) }
    LaunchedEffect(tied) { if (tied != seen) { seen = tied; adding = null } }
    SideEffect { Computer.linux = store?.linux == true }

    val pairing = store == null || adding != null
    BackHandler(store != null && adding != null) { adding = null; tying.error = null }
    if (pairing) PairPage(tying, again = store?.computer?.takeIf { adding == "again" }, adding = store != null)
    else key(store.computer.id) { ListPage(computers, store) { tying.error = null; adding = it } }

    tying.question?.let { q -> Ask(q.title, q.text, tr("Connect", "Подключить"), q.dangerous) { q.say(it) } }
    if (!pairing) {
        val going = tying.going
        val error = tying.error
        if (going != null && tying.question == null) AlertDialog({}, {}, containerColor = Theme.raised, text = {
            Row(horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.CenterVertically) {
                CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp)
                Text(tr("Connecting to $going…", "Подключаюсь к $going…"), style = ui(16, color = Theme.text))
            }
        })
        if (error != null) AlertDialog({ tying.error = null }, { TextButton({ tying.error = null }) { Text("OK", style = ui(15.5, FontWeight.SemiBold, Theme.accent)) } }, containerColor = Theme.raised,
            title = { Text(tr("Couldn't connect", "Не удалось подключиться"), style = ui(19, FontWeight.SemiBold)) }, text = { Text(error, style = ui(15, color = Theme.muted)) })
    }
}

@Composable private fun Ask(title: String, text: String, yes: String, dangerous: Boolean, say: (Boolean) -> Unit) {
    AlertDialog({ say(false) }, { TextButton({ say(true) }) { Text(yes, style = ui(15.5, FontWeight.SemiBold, if (dangerous) Theme.red else Theme.accent)) } }, containerColor = Theme.raised,
        dismissButton = { TextButton({ say(false) }) { Text(tr("Cancel", "Отмена"), style = ui(15.5, FontWeight.Medium, Theme.text)) } },
        title = { Text(title, style = ui(19, FontWeight.SemiBold)) },
        text = if (text.isEmpty()) null else ({ Text(text, Modifier.verticalScroll(rememberScrollState()), style = ui(15, color = Theme.muted)) }))
}

/** The projects of the computer on the screen, plainly: how it looks and what a tap does is step 5 of docs/android.md. */
@Composable private fun ListPage(computers: Computers, store: Store, add: (String) -> Unit) {
    var menu by rememberSaveable { mutableStateOf(false) }
    val list = store.list
    val projects = store.projects
    val shown = remember(list, projects) {
        val chats = list?.chats?.rows.orEmpty().associateBy { it.id }
        projects.orEmpty().filter { !it.archived }.sortedWith(compareByDescending<Project> { it.pinned }.thenByDescending { it.active }).map { it to it.chat?.let(chats::get) }
    }
    LazyColumn(Modifier.fillMaxSize().background(Theme.ground), contentPadding = WindowInsets.safeDrawing.asPaddingValues(), horizontalAlignment = Alignment.CenterHorizontally) {
        item("top") {
            Column(Modifier.wide().padding(horizontal = 16.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(Modifier.clip(CircleShape).background(Theme.raised).clickable { menu = true }.heightIn(min = 40.dp).padding(horizontal = 14.dp, vertical = 8.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    ConnectionDot(store.connection)
                    Text(store.computer.name, style = ui(14.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                }
                (store.connection as? Connection.Offline)?.trouble?.let { t ->
                    Note(t.title(store.computer.name), t.advice) {
                        if (t == Trouble.Removed) MainButton(tr("Connect again", "Подключить заново")) { add("again") }
                    }
                }
                store.server?.let { s ->
                    if (s.old) Update.computerHow(s).let { (how, command) -> Note(Update.computerTitle, how) { command?.let { Command(it) } } }
                    if (s.wantsNewerApp) Note(Update.appTitle, Update.appHow)
                }
                Text(tr("Projects", "Проекты"), Modifier.padding(start = 4.dp, top = 6.dp), style = ui(24, FontWeight.Bold))
            }
        }
        if (projects == null && store.connection !is Connection.Offline) item("wait") { Box(Modifier.fillMaxWidth().padding(40.dp), Alignment.Center) { CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp) } }
        items(shown, key = { "project " + it.first.name }) { (p, chat) -> ProjectRow(p, chat) }
    }
    if (menu) ComputersMenu(computers, { menu = false }) { menu = false; add("more") }
}

private fun Modifier.wide() = widthIn(max = 700.dp).fillMaxWidth()

@Composable private fun ProjectRow(p: Project, chat: ChatRow?) {
    Row(Modifier.wide().padding(horizontal = 20.dp, vertical = 11.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Box(Modifier.padding(top = 3.dp)) {
            Beacon(when { chat == null -> Beacon.Idle; chat.waiting || chat.needYou > 0 -> Beacon.Waiting; chat.busy -> Beacon.Working; chat.unread -> Beacon.Unread; else -> Beacon.Idle })
        }
        Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(p.name, style = ui(17, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
            (chat?.doing?.takeIf { chat.busy } ?: chat?.preview ?: p.about)?.takeIf { it.isNotEmpty() }?.let { Text(it, style = ui(14.5, color = Theme.muted).copy(lineHeight = 1.3.em), maxLines = 2, overflow = TextOverflow.Ellipsis) }
        }
    }
}

@Composable private fun Note(title: String, text: String, more: @Composable () -> Unit = {}) {
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).padding(horizontal = 16.dp, vertical = 13.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(title, style = ui(15.5, FontWeight.SemiBold))
        Text(text, style = ui(14, color = Theme.muted).copy(lineHeight = 1.35.em))
        more()
    }
}

@Composable private fun ConnectionDot(state: Connection) {
    Box(Modifier.size(12.dp), Alignment.Center) {
        if (state == Connection.Connecting) CircularProgressIndicator(Modifier.size(11.dp), color = Theme.muted, strokeWidth = 1.5.dp)
        else Box(Modifier.size(7.dp).clip(CircleShape).background(if (state == Connection.Online) Theme.green else Theme.red))
    }
}

/** The computers this device is tied to, one more, and forgetting the one on the screen until there are settings (step 5). */
@OptIn(ExperimentalMaterial3Api::class)
@Composable private fun ComputersMenu(computers: Computers, close: () -> Unit, add: () -> Unit) {
    var forgetting by rememberSaveable { mutableStateOf(false) }
    val here = computers.current ?: return
    DisposableEffect(Unit) { computers.watch(true); onDispose { computers.watch(false) } }
    ModalBottomSheet(close, containerColor = Theme.surface) {
        Column(Modifier.verticalScroll(rememberScrollState()).navigationBarsPadding()) {
            for (c in computers.all) {
                val store = computers.store(c)
                val current = store === here
                val (words, color) = says(store, current)
                Row(Modifier.fillMaxWidth().clickable { close(); computers.show(c.id) }.heightIn(min = 66.dp).padding(horizontal = 20.dp, vertical = 10.dp),
                    horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                    ConnectionDot(when { current -> store.connection; !store.asked -> Connection.Connecting; store.attention == null -> Connection.Offline(Trouble.Computer); else -> Connection.Online })
                    Column(Modifier.weight(1f)) {
                        Text(c.name, style = ui(16.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                        Text(words, style = ui(13.5, color = color))
                    }
                    if (current) Text("✓", style = ui(16, FontWeight.Bold, Theme.accent))
                }
                HorizontalDivider(Modifier.padding(start = 44.dp), color = Theme.line)
            }
            Line(tr("Add a computer", "Добавить компьютер"), Theme.text, add)
            Line(trc("Forget this Mac", "Забыть этот Мак"), Theme.red) { forgetting = true }
        }
    }
    if (forgetting) Ask(trc("Forget this Mac?", "Забыть этот Мак?"),
        tr("The chats stay on the computer. To see them here again, connect with a new code: from another device, or from “~/.local/bin/hegemon pair” on the computer.",
            "Чаты останутся на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду: с другого устройства или командой «~/.local/bin/hegemon pair» на компьютере."),
        tr("Forget", "Забыть"), true) { yes -> forgetting = false; if (yes) { close(); computers.forget(here.computer.id) } }
}

@Composable private fun Line(text: String, color: Color, press: () -> Unit) =
    Text(text, Modifier.fillMaxWidth().clickable(onClick = press).padding(start = 44.dp, end = 20.dp, top = 16.dp, bottom = 16.dp), style = ui(16, FontWeight.Medium, color), textAlign = TextAlign.Start)

private fun says(store: Store, current: Boolean): Pair<String, Color> {
    if (if (current) store.connection == Connection.Connecting else !store.asked) return tr("Connecting", "Подключение") to Theme.muted
    val a = (if (current) store.list?.attention.takeIf { store.connection == Connection.Online } else store.attention) ?: return tr("Offline", "Не в сети") to Theme.muted
    return when {
        a.waiting > 0 -> tr("Waiting for you: ${a.waiting}", "Ждут вас: ${a.waiting}") to Theme.attention
        a.unread > 0 -> tr("New answers: ${a.unread}", "Новых ответов: ${a.unread}") to Theme.accent
        a.working > 0 -> tr("Working: ${a.working}", "Работают: ${a.working}") to Theme.muted
        else -> tr("Connected", "На связи") to Theme.muted
    }
}
