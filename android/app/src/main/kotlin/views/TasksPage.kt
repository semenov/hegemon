package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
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
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first

// The lists of tasks: of all the projects, of one, the finished ones, and what happened (AllTasks.swift, TaskList.swift, DoneHistory.swift, Feed.swift).

/** The way back, the title, what else there is to press. */
@Composable fun PageBar(title: String, back: () -> Unit, right: @Composable () -> Unit = {}) = Bounded { Row(Modifier.wide().heightIn(min = 56.dp).padding(horizontal = 4.dp), Arrangement.spacedBy(4.dp), Alignment.CenterVertically) {
    IconPress(Glyph.Left, tr("Back", "Назад"), Theme.text, press = back)
    Text(title, Modifier.weight(1f).semantics { heading() }, style = ui(20, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
    right()
} }

/** As `Page`, of rows that come onto the screen one by one. `over` stays on top while they go by. */
@Composable fun ListPage(title: String, back: () -> Unit, state: LazyListState = rememberLazyListState(), right: @Composable () -> Unit = {}, over: @Composable () -> Unit = {}, rows: LazyListScope.() -> Unit) =
    Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Top)), horizontalAlignment = Alignment.CenterHorizontally) {
        PageBar(title, back, right)
        over()
        LazyColumn(Modifier.weight(1f).wide().imePadding(), state, PaddingValues(16.dp, 4.dp, 16.dp, 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), verticalArrangement = Arrangement.spacedBy(10.dp), content = rows)
    }

/** The box over a list one searches in. */
@Composable fun SearchField(query: TextFieldState, hint: String) = Row(Modifier.wide().padding(horizontal = 16.dp).padding(bottom = 6.dp).clip(CircleShape).background(Theme.raised).heightIn(min = 48.dp).padding(start = 14.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
    val focus = LocalFocusManager.current
    Sign(Glyph.Search, 15, Theme.muted)
    BasicTextField(query, Modifier.weight(1f).padding(vertical = 10.dp).semantics { contentDescription = hint }, lineLimits = TextFieldLineLimits.SingleLine, textStyle = ui(16, color = Theme.text), cursorBrush = SolidColor(Theme.accent),
        keyboardOptions = KeyboardOptions(KeyboardCapitalization.None, autoCorrectEnabled = false, imeAction = ImeAction.Search), onKeyboardAction = { focus.clearFocus() },
        decorator = { field -> Box { if (query.text.isEmpty()) Text(hint, style = ui(16, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis); field() } })
    if (query.text.isNotEmpty()) IconPress(Glyph.Cross, tr("Clear", "Очистить"), size = 14) { query.clearText() }
}

/** The end of what's here: the older rows are on their way, or didn't come. */
fun LazyListScope.older(pager: Pager<*>) { val next = pager.next ?: return; item(" older $next") {
    LaunchedEffect(Unit) { pager.more() }
    Box(Modifier.fillMaxWidth().heightIn(min = 60.dp), Alignment.Center) {
        if (pager.failed) TextButton(pager::more) { Text(tr("Couldn't get the older ones. Try again", "Не удалось получить более старые. Повторить"), style = ui(14, color = Theme.muted)) } else Waiting()
    }
} }
@Composable fun Waiting() = CircularProgressIndicator(Modifier.size(22.dp), color = Theme.muted, strokeWidth = 2.dp)
fun LazyListScope.nothing(title: String?, text: String?, waiting: Boolean = false) = item(" nothing") { Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 60.dp), Arrangement.spacedBy(10.dp), Alignment.CenterHorizontally) {
    if (waiting) Waiting()
    if (title != null) Text(title, style = ui(18, FontWeight.SemiBold), textAlign = TextAlign.Center)
    if (text != null) Text(text, style = quiet(14.5), textAlign = TextAlign.Center)
} }
@Composable fun ListTitle(text: String, color: Color, modifier: Modifier = Modifier) = Text(text, modifier.fillMaxWidth().padding(start = 4.dp, top = 12.dp).semantics { heading() }, style = ui(13.5, FontWeight.Medium, color).figures)

/** Where a project is named: not where it's the only one. */
private val Store.several get() = (projects?.size ?: 2) > 1

private fun LazyListScope.tasks(lines: List<TaskLine>, store: Store, go: (Route) -> Unit, hold: (Todo) -> Unit) = items(lines, { it.key }, { it::class }) { l -> val named = store.several; when (l) {
    is TaskLine.Title -> ListTitle("${l.text} · ${l.n}", l.stage.color)
    is TaskLine.Of -> if (named) Row(Modifier.clip(CircleShape).clickable(role = Role.Button) { go(Route.ProjectTasks(l.chat)) }.heightIn(min = 40.dp).padding(horizontal = 4.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) { Text(l.project, style = ui(14, FontWeight.SemiBold, Theme.violet)); Sign(Glyph.Right, 10.5, Theme.faint) }
    is TaskLine.One -> TaskCard(l.task, project = l.task.project.takeIf { l.named && named && it.isNotEmpty() }, hold = { hold(l.task) }) { store.openTask(l.task, go) }
    is TaskLine.Shared -> SharedCard(l.tasks, l.tasks[0].project.takeIf { named && it.isNotEmpty() }, { store.openTask(it, go) }) { l.tasks[0].let { go(it.session ?: it.route) } }
    is TaskLine.Today -> ToHistory(tr("Done today", "Готово сегодня") + " · ${l.n}", Theme.accent, tr("History", "История")) { go(Route.Done) }
    is TaskLine.More -> ToHistory(tr("All ${l.n} done today", "Все ${l.n} за сегодня"), Theme.text, "") { go(Route.Done) }
} }
/** Its talk with the agent. */
val Todo.session get() = room?.let { Route.Session(chat, id, it) }

@Composable private fun ToHistory(words: String, color: Color, way: String, open: () -> Unit) = Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).clickable(role = Role.Button, onClick = open).heightIn(min = 50.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
    Text(words, Modifier.weight(1f), style = ui(14.5, FontWeight.SemiBold, color).figures); Text(way, style = ui(13.5, FontWeight.Medium)); Sign(Glyph.Right, 11, Theme.muted)
}

/** Every project's tasks: about now, from `stage` on; on top a search over all of them, the finished ones too. */
@Composable fun TasksPage(store: Store, stage: String?, back: () -> Unit, go: (Route) -> Unit) {
    val list = store.list; val all = list?.tasks?.rows.orEmpty(); val now by minute()
    val query = rememberTextFieldState(); val q = query.text.toString().trim(); val found = store.fetched.found
    val lines = remember(all, now, Language.russian) { TaskLine.everywhere(all, now) }; val hits = remember(found.open, found.rows, Language.russian) { TaskLine.found(found.open, found.rows) }
    val state = rememberLazyListState(remember { maxOf(0, lines.indexOfFirst { it.key == " $stage" }) }); val seen = rememberLazyListState()
    LaunchedEffect(q, all) { if (q.isNotEmpty()) { delay(200); if (found.q != q) { found.fresh(q); seen.scrollToItem(0) } else if (seen.firstVisibleItemIndex == 0) found.fresh(q) } }
    var held by remember { mutableStateOf<Todo?>(null) }; var adding by rememberSaveable { mutableStateOf(false) }
    ListPage(tr("Tasks", "Задачи"), back, if (q.isEmpty()) state else seen, { IconPress(Glyph.Plus, tr("New task", "Новая задача"), Theme.text) { adding = true } }, { if (all.isNotEmpty()) SearchField(query, tr("Search all tasks", "Искать по всем задачам")) }) {
        if (q.isEmpty()) {
            if (all.isEmpty()) nothing(if (list != null) tr("No tasks", "Задач нет") else null, if (list != null) tr("Ask for something in a project's chat, and it becomes a task.", "Попросите о чём-нибудь в чате проекта, и это станет задачей.") else null, list == null)
            tasks(lines, store, go) { held = it }
        } else {
            tasks(hits, store, go) { held = it }
            if (hits.isEmpty()) nothing(if (found.loaded) tr("Nothing found", "Ничего не нашлось") else null, if (found.loaded) tr("It looks in the names, texts, reports and numbers of all tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам всех задач.") else found.problem, !found.loaded && found.problem == null)
            older(found)
        }
    }
    held?.let { h -> TaskMenu(all.firstOrNull { it.id == h.id } ?: h, h.chat, store, close = { held = null }) }
    if (adding) NewTask(store, { adding = false }, go)
}

/** A new task is said in its project's chat, which writes it down: which project. */
@Composable private fun NewTask(store: Store, close: () -> Unit, go: (Route) -> Unit) = Panel(close) { leave ->
    Column(Modifier.padding(horizontal = 22.dp).padding(bottom = 8.dp), Arrangement.spacedBy(6.dp)) {
        Text(tr("New task", "Новая задача"), Modifier.semantics { heading() }, style = ui(22, FontWeight.SemiBold))
        Text(tr("Ask for something in a project's chat, and it becomes a task.", "Попросите о чём-нибудь в чате проекта, и это станет задачей."), style = quiet(14))
    }
    val home = Home(store.list?.chats?.rows.orEmpty(), store.projects.orEmpty())
    for (e in home.recent + home.rest) Choice(Glyph.Folder, e.name) { leave { go(e.chat?.let { Route.Chat(it.id, write = true) } ?: Route.Draft(e.folder)) } }
}

/** One of a project's chat, subscribed to while a page shows something of it; what's unread in it stays so. */
@Composable fun watched(store: Store, id: String): OpenChat {
    val chat = remember(store, id) { store.chat(id) }
    DisposableEffect(chat) { store.enter(chat); onDispose { store.leave(chat) } }
    return chat
}

/** One project's tasks: the queue's switch, how many at once, the tasks in their order. */
@Composable fun ProjectTasksPage(store: Store, id: String, back: () -> Unit, go: (Route) -> Unit) {
    val chat = watched(store, id); val m = chat.model; val todos = m.todos.rows; val auto = m.meta.auto; val name = store.list?.row(id)?.name.orEmpty()
    val lines = remember(todos, m.done, Language.russian) { TaskLine.project(todos.map { it.copy(chat = id) }, m.done.rows.map { it.copy(chat = id) }) }
    var held by remember { mutableStateOf<Todo?>(null) }; val now by minute()
    ListPage(if (store.several && name.isNotEmpty()) tr("$name: tasks", "$name: задачи") else tr("Tasks", "Задачи"), back, right = { IconPress(Glyph.Plus, tr("New task", "Новая задача"), Theme.text) { go(Route.Chat(id, write = true)) } }) {
        if (!m.loaded) return@ListPage nothing(null, chat.refused, chat.refused == null)
        item(" auto") { Column(Modifier.padding(horizontal = 4.dp)) {
            SwitchRow(tr("Auto-start", "Автозапуск"), auto?.on == true, (auto ?: Queue()).note(todos, now)) { store.setAuto(id, it) }
            if (auto?.atOnce != null) AtOnce(chat, store)
        } }
        if (lines.isEmpty()) nothing(tr("No tasks", "Задач нет"), m.meta.agent.title.let { tr("Ask $it for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь $it в чате, и здесь появится задача.") })
        tasks(lines, store, go) { held = it }
    }
    held?.let { h -> TaskMenu((m.task(h.id) ?: h), id, store, close = { held = null }) }
}

/** The day begins at five, as in the counts. */
private fun day(at: Double) = at.toLong() - 5 * 3600_000
/** Rows by the day, each under its name. */
private fun <T> LazyListScope.byDay(rows: List<T>, at: (T) -> Double, id: (T) -> String, color: Color, row: @Composable (T) -> Unit) {
    var last: Long? = null
    for (r in rows) {
        val d = day(at(r))
        if (last?.let { Times.sameDay(it, d) } != true) item(" day ${id(r)}", "day") { ListTitle(Times.label(d, day(System.currentTimeMillis().toDouble())), color) }
        last = d
        item(id(r), "row") { row(r) }
    }
}

/** Every finished task, by the day, with a search over them. */
@Composable fun DonePage(store: Store, back: () -> Unit, go: (Route) -> Unit) {
    val done = store.fetched.done; val query = rememberTextFieldState(); val q = query.text.toString().trim(); val state = rememberLazyListState()
    val ends = store.list?.tasks?.rows.orEmpty().filter { it.done != null }.map { it.id }; var held by remember { mutableStateOf<Todo?>(null) }
    LaunchedEffect(q, ends, store.connection) { if (done.q != q) { delay(200); done.fresh(q); state.scrollToItem(0) } else if (!done.loaded || state.firstVisibleItemIndex == 0) done.fresh(q) }
    ListPage(tr("Done tasks", "Сделанные задачи"), back, state, over = { SearchField(query, tr("Words or hgm-…", "Слова или hgm-…")) }) {
        byDay(done.rows, { it.done ?: 0.0 }, { it.id }, Theme.accent) { t -> TaskCard(t, project = t.project.takeIf { store.several && it.isNotEmpty() }, hold = { held = t }) { store.openTask(t, go) } }
        if (done.rows.isEmpty()) when {
            !done.loaded -> nothing(null, done.problem, done.problem == null)
            q.isNotEmpty() -> nothing(tr("Nothing found", "Ничего не нашлось"), tr("It looks in the names, texts, reports and numbers of done tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам сделанных задач."))
            else -> nothing(tr("Nothing done yet", "Сделанных задач пока нет"), tr("Once a task is done, it's here.", "Когда задача будет сделана, она появится здесь."))
        }
        older(done)
    }
    held?.let { h -> TaskMenu(h, h.chat, store, close = { held = null }, gone = { done.fresh(done.q) }) }
}

/** What happened in all the projects, the latest first. */
@Composable fun FeedPage(store: Store, back: () -> Unit, go: (Route) -> Unit) {
    val feed = store.fetched.feed; val state = rememberLazyListState(); val named = store.several
    LaunchedEffect(store.list?.latest, store.connection) { if (!feed.loaded || state.firstVisibleItemIndex == 0) feed.fresh() }
    val asking = store.list?.tasks?.rows.orEmpty().filter { it.stage == "needs_you" }.mapTo(HashSet()) { it.id }; val lastOf = remember(feed.rows) { feed.rows.reversed().associate { it.task to it.id } }
    ListPage(tr("Activity", "Лента"), back, state) {
        byDay(feed.rows, { it.at }, { it.id }, Theme.muted) { r ->
            // Pink only while it still waits: a question answered since is the past
            val waits = (r.kind == "asked" || r.kind == "failed") && r.task in asking && lastOf[r.task] == r.id; val color = if (waits) Theme.attention else Theme.muted
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).clickable(role = Role.Button) {
                if (r.chat == null) store.problem = tr("Its project's chat is gone.", "Чата её проекта больше нет.") else go(if (r.task != null) Route.Task(r.chat, r.task, r.key) else Route.Chat(r.chat))
            }.padding(horizontal = 4.dp, vertical = 5.dp), Arrangement.spacedBy(12.dp)) {
                FeedMark(r.kind, waits || r.kind == "done", 12)
                Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Marked(remember(r) { Markdown.plain(r.name) }, ui(15.5, if (r.quiet) FontWeight.Normal else FontWeight.SemiBold, if (r.quiet) Theme.muted else Theme.text).airy(1.25f), Modifier.weight(1f), max = 2)
                        Text(Times.clock(r.at.toLong()), style = small)
                    }
                    Text(two(if (named && r.kind != "project") r.project + " · " else "", Theme.violet, r.what(waits), if (waits) color else if (r.kind == "done") Theme.accent else Theme.faint), style = ui(13))
                    r.words?.let { Marked(it, ui(14, color = color).airy(1.3f), max = if (waits) 3 else 2) }
                }
            }
        }
        if (feed.rows.isEmpty()) nothing(if (feed.loaded) tr("Nothing has happened yet", "Пока ничего не происходило") else null, feed.problem.takeIf { !feed.loaded }, !feed.loaded && feed.problem == null)
        older(feed)
    }
}
