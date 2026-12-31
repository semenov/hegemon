package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material3.Text
import androidx.compose.material3.VerticalDivider
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

// A large window: the list, the chat beside it, and in a very wide one its project's tasks (docs/linux-app.md; WideSplit and TasksColumn on the Mac, docs/mac-ipad.md).

/** From what width the list stands beside the chat. */
private val TWO = 760.dp
/** What the list takes of so much. */
internal fun listWide(all: Dp) = (all * 0.3f).coerceIn(310.dp, 390.dp)
/** Whether the tasks have room in what the list leaves; once there they go a little later than they came, or they'd blink at a window dragged about that width. */
internal fun tasksFit(left: Dp, there: Boolean) = left >= if (there) 910.dp else 940.dp
/** The chat gets its own 800 first. */
internal fun tasksWide(left: Dp) = (left - 800.dp).coerceIn(340.dp, 420.dp)

@Composable internal fun Beside(store: Store, pages: Pages, wide: MutableState<Boolean>, list: @Composable () -> Unit, back: () -> Unit, shown: @Composable (List<Route>) -> Unit) = BoxWithConstraints(Modifier.fillMaxSize().background(Theme.ground)) {
    val id = store.computer.id; val two = maxWidth >= TWO; val open = pages.of(id); val side = listWide(maxWidth)
    wide.value = two
    val first = open.getOrNull(1)?.takeIf { it.talks }
    Shortcuts(store, pages, two)
    BackButton { if (open.size > (if (two && first != null) 2 else 1)) back() }
    // The page that lies alone beside the list has nothing under it to go back to: it closes. Before the pages', so that theirs come first
    Back(two && open.size == 2 && first == null, back)

    var three by remember { mutableStateOf(false) }; val chat = (first as? Route.Chat)?.id
    // The chat over all the projects has everybody's on a page
    val tasks = chat?.takeIf { c -> store.list?.chats?.rows.orEmpty().any { it.id == c } && store.chat(c).model.let { it.todos.rows.isNotEmpty() || it.done.rows.isNotEmpty() || !it.loaded && three } }
    three = two && tasks != null && tasksFit(maxWidth - side, three); val left = maxWidth - side
    CompositionLocalProvider(LocalBeside provides if (two) first ?: open.last() else null) { Row(Modifier.fillMaxSize()) {
        if (two) { Box(Modifier.width(side).fillMaxHeight()) { list() }; VerticalDivider(color = Theme.line) }
        // It keeps its place among the children, and with it what's typed and how far one has read, as the window grows
        Box(Modifier.weight(1f).fillMaxHeight()) { shown(if (two && open.size > 1) open.drop(1) else open) }
        if (three && tasks != null) { VerticalDivider(color = Theme.line); Box(Modifier.width(tasksWide(left)).fillMaxHeight()) { key(tasks) { CompositionLocalProvider(LocalLeaving provides Leaving.Stays) { ProjectTasksPage(store, tasks, {}) { pages.beside(id, it) } } } } }
    } }
}

/** Beside the list, before a chat is chosen. */
@Composable internal fun PickOne() = Box(Modifier.fillMaxSize().background(Theme.ground).padding(32.dp), Alignment.Center) {
    Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(16.dp)) { Beacon(Beacon.Idle, 14.dp); Text(tr("Pick a chat, or start a new one", "Выберите чат или начните новый"), style = quiet(16), textAlign = TextAlign.Center) }
}

/** The keys that work everywhere (docs/linux-app.md, The keys). */
@Composable private fun Shortcuts(store: Store, pages: Pages, two: Boolean) {
    val id = store.computer.id
    fun to(r: Route) = if (two) pages.beside(id, r) else pages.lead(id, r)
    OnKeys(listOf(Key.N)) { to(if (pages.onTopics(id)) Route.NewTopic else Route.Draft("")) }
    OnKeys(listOf(Key.Comma)) { to(Route.Settings) }
    OnKeys(listOf(Key.K)) { if (!two) pages.home(id); pages.seeking = true }
    OnKeys(listOf(Key.Zero)) { to(store.list?.general?.let { Route.Chat(it.id) } ?: Route.GeneralDraft) }
    val digits = listOf(Key.One, Key.Two, Key.Three, Key.Four, Key.Five, Key.Six, Key.Seven, Key.Eight, Key.Nine)
    OnKeys(digits) { key ->
        val n = digits.indexOf(key); val l = store.list
        if (pages.onTopics(id)) l?.topics?.rows?.getOrNull(n)?.let { to(Route.Chat(it.id)) }
        // As they stand in the list, what's folded away after the rest
        else Home(l?.chats?.rows.orEmpty(), store.projects.orEmpty()).let { it.recent + it.rest }.getOrNull(n)?.let { e -> to(e.chat?.let { Route.Chat(it.id) } ?: Route.Draft(e.name)) }
    }
}
