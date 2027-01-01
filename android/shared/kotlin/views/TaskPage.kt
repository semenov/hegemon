package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import javax.crypto.Mac
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

// A task's page (TaskDetails in TaskList.swift, TaskPage.swift, TaskSession.swift). The same parts in the same order whatever its state: the title, what was
// asked for, the agent's place with what it says now, the comments, in which all that happened to it stands too.

@Composable fun TaskPage(store: Store, r: Route.Task, back: () -> Unit, go: (Route) -> Unit) {
    val chat = watched(store, r.chat); val own = store.fetched.task(r.chat, r.id); val m = chat.model
    val row = store.list?.tasks?.rows?.firstOrNull { it.id == r.id }; val listed = m.task(r.id); val t = listed ?: own.found
    // The chat has only its last finished ones: an older one comes by its number
    LaunchedEffect(m.loaded || chat.refused != null, listed == null, store.connection) { if (listed == null && (m.loaded || chat.refused != null)) own.find(row?.key ?: r.key) }
    LaunchedEffect(t != null, t?.events?.size, t?.events?.lastOrNull()?.at, t?.thread?.size, t?.talking, store.connection) { if (t != null) own.load() }
    val parts = t?.work?.parts.orEmpty(); val changing = store.server?.can("task_changes") == true
    LaunchedEffect(parts, changing, store.connection) { if (changing && parts.isNotEmpty() && store.connection == Connection.Online) own.changes.load() }
    // Not in the chat's lists and not finished: it left them long ago, and is only to read
    val apart = t != null && t.done == null && m.todos.rows.none { it.id == t.id }
    val list = rememberLazyListState(); var menu by rememberSaveable { mutableStateOf(false) }; var undoing by rememberSaveable { mutableStateOf(false) }; val link = links(store, go, r.chat, r.id)
    val taps = remember(store, go, link) { Taps(link, task = { store.openTask(it, go) }, chat = { go(Route.Chat(it)) }) }
    val name = store.list?.row(r.chat)?.takeIf { !it.general }?.name?.takeIf { (store.projects?.size ?: 2) > 1 }; val here = m.meta.name

    val all = t?.let { remember(it, own.comments(it), Language.tongue) { own.comments(it) } }.orEmpty(); val rows = remember(all) { Remark.rows(all) }
    val now = if (t != null && (t.status == Stage.NeedsYou || t.status == Stage.Done)) all.lastOrNull { it.reports } else null
    val answering = t?.takeIf { it.talking != null }?.let { Author("agent", engine = it.engine) }
    val last = all.lastOrNull { it.isTalk }
    GoesToSaid(list, last, rows.size - 1 - rows.indexOfLast { it is Remark.One && it.c.id == last?.id } + after(answering), own.said) { own.said = false }

    Written({ Column(Modifier.background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Top)).fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        PageBar("", back) { if (t != null) IconPress(Glyph.Dots, tr("More", "Ещё"), Theme.text) { menu = true } }
    } }, { when {
        t == null || apart -> {}
        t.status == Stage.Cancelled -> Below(Glyph.Back, tr("Return to work", "Вернуть в работу")) { store.restoreTask(r.chat, r.id) }
        // Its text is changed by the project's chat, not by hand: its number is there already
        t.status == Stage.New && !t.runsLong && !t.running && t.key != null && t.thread == null -> Below(Glyph.Pencil, tr("Change", "Изменить")) { chat.field.mention(t.key); go(Route.Chat(r.chat, write = true)) }
        else -> Composer(own.field, listOf(tr("Write a comment", "Написать комментарий")), own::say, sending = own.sending)
    } }) { room -> CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides own) {
        Box { Marks { LazyColumn(Modifier.fillMaxSize(), list, PaddingValues(20.dp, room.calculateTopPadding() + 4.dp, 20.dp, room.calculateBottomPadding() + 16.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            fun part(key: String, content: @Composable () -> Unit) = item(" $key") { Column(readable.fillMaxWidth().padding(bottom = 18.dp), Arrangement.spacedBy(14.dp)) { content() } }
            val head = t ?: row
            if (head != null) part("head") { Head(head, name, apart) { go(Route.ProjectTasks(r.chat)) } }
            if (t == null) return@LazyColumn part("wait") { Box(Modifier.fillMaxWidth().padding(top = 24.dp), Alignment.Center) { own.missing?.let { Text(it, style = quiet(15)) } ?: chat.refused?.let { Text(it, style = quiet(15)) } ?: Waiting() } }
            if (t.continues != null || t.follows) part("continues") { ContinuesRow(t) { store.openTask(it, go) } }
            if (t.text.isNotEmpty() || t.attached.words != null) part("text") { Assignment(t, all, here) }
            part("place") { Place(t, own.changes.takeIf { store.server?.can("task_changes") == true }, { undoing = true }, now, r.chat, store, chat, apart, back, go) }
            if ((t.limit || t.pace != null) && !apart) part("limit") { Limited(t, store, chat) }
            // One that failed too: its limit may be what's wrong. One being done goes over from where it is
            if ((t.status == Stage.New || t.failed || t.running && store.list?.moves != null) && !apart) part("doer") { Doer(t, store, chat) }
            if (t.with.isNotEmpty()) part("with") { Together(t.with, m, link) }
            if (!t.isParked && !(t.status == Stage.New && t.asker != null) && (t.awaits.isNotEmpty() || t.next.isNotEmpty())) part("linked") { LinkedTasks(t) }
            if (t.work?.parts?.isNotEmpty() == true) part("commits") { Commits(t, t.work.parts) }
            comments(rows, here, t, now?.id, answering, t.status == Stage.NeedsYou)
        } }; Scrolls(list, room) }
    } }
    if (menu && t != null) TaskMenu(t, r.chat, store, true, { menu = false }, back) { undoing = true }
    // One finished long ago isn't in the lists, so nothing of it comes by itself
    if (undoing && t != null) UndoPanel(t, r.chat, store, { undoing = false }) { if (own.found != null) store.quietly { own.find(t.key) } }
}

@Composable private fun Head(t: Todo, project: String?, apart: Boolean, tasks: () -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(7.dp)) {
    if (project != null) Row(Modifier.clip(CircleShape).clickable(role = Role.Button, onClickLabel = tr("Opens the project's tasks", "Открывает задачи проекта"), onClick = tasks).heightIn(min = 40.dp).padding(end = 12.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) { Text(project, style = ui(15, FontWeight.SemiBold, Theme.violet)); Sign(Glyph.Right, 10.5, Theme.faint) }
    t.title?.let { Rich(remember(it) { Words.plain(it) }, ui(21, FontWeight.SemiBold).airy(1.25f), Modifier.semantics { heading() }) }
    Meta(t, null, if (t.isUndone) Theme.muted else t.standing.color, copies = true)
    @Composable fun Way(glyph: Glyph, words: String) = Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) { Sign(glyph, 13, Theme.muted); Text(words, style = ui(13, color = Theme.muted)) }
    if (t.readonly) Way(Glyph.Eye, tr("Changes no files", "Не меняет файлы")) else if (t.alone && !apart && t.done == null) Way(Glyph.Dotted, tr("Goes alone", "Идёт одна"))
    if (!t.runsLong) Runs(t) // those have their place below, with what they write
}

/** Which one it goes on after, in that one's session. */
@Composable private fun ContinuesRow(t: Todo, open: (String) -> Unit) {
    val c = t.continues; val there = c != null && !c.gone
    Row(Modifier.pageCard(if (there) ({ open(c.key) }) else null), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Column(Modifier.weight(1f), Arrangement.spacedBy(4.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                Sign(Glyph.Into, 12, Theme.muted)
                Text(if (c == null) tr("Continues an earlier task", "Продолжает более раннюю задачу") else tr("Continues", "Продолжает"), Modifier.weight(1f), style = ui(13.5, FontWeight.Medium, Theme.muted))
                if (c != null) TaskNumber(c.key, 12.75)
            }
            if (c != null) Marked(c.name, ui(15.5, FontWeight.Medium).airy(1.3f), max = 2)
            Text(if (c?.gone == true) tr("That task was deleted. The agent remembers it all the same.", "Ту задачу удалили, но агент её помнит.")
                else if (t.status == Stage.New && !t.ready) tr("Begins after that one, in the same chat: the agent will know what was done there.", "Начнётся после неё, в том же чате: агент будет знать, что там сделано.")
                else tr("In the same chat: the agent knows what was done there.", "В том же чате: агент знает, что там сделано."), style = quiet(13))
        }
        if (there) Sign(Glyph.Right, 11, Theme.faint)
    }
}

/** What was asked for: whole until the agent has written something, then its beginning. */
@Composable private fun Assignment(t: Todo, all: List<Comment>, here: String) = Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
    (all.firstOrNull { it.event?.kind == "added" } ?: t.ownComments.firstOrNull { it.event?.kind == "added" })?.let { AuthorLine(it.by, here, it.at.toLong(), tr("Set by:", "Поставил:")) }
    if (t.text.isNotEmpty()) Selectable { Folded(remember(t) { t.plainText }, ui(16.5).airy(), t.hasWords) { if (t.isMarkdown) Blocks(t.text) else Rich(remember(t.text) { Words.plain(t.text) }, ui(16.5).airy()) } }
    t.attached.words?.let { Text(it, style = ui(13, color = Theme.muted)) }
}

/** The agent's place: how it stands, or what it says. Only what stands now: what was said before and since is in the comments. */
@Composable private fun Place(t: Todo, changes: TaskChanges?, undo: () -> Unit, now: Comment?, id: String, store: Store, chat: OpenChat, apart: Boolean, back: () -> Unit, go: (Route) -> Unit) {
    val working = t.status == Stage.Running && !t.isLater && !t.waitsForRun && t.background.isEmpty(); val quiet = quiet(15)
    HorizontalDivider(color = Theme.line)
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(t.placeName, Modifier.weight(1f, false).semantics { heading() }, style = ui(17, FontWeight.SemiBold, t.standing.color))
        if (t.status != Stage.Cancelled && !t.waitsForRun && (t.hasWords || t.status == Stage.Running)) Text("· " + t.agent, style = ui(14, color = Theme.muted))
        if (working) Beacon(Beacon.Working, 7.dp)
    }
    if (t.work?.session == true && t.room != null) Row(Modifier.pageCard { go(Route.Session(id, t.id, t.room)) }, Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        Tile(Glyph.Bubble, Theme.accent)
        Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
            Text(tr("Task's chat", "Чат задачи"), style = ui(15.5, FontWeight.SemiBold))
            Text(if (working) tr("What ${t.agent} is doing now", "Что ${t.agent} делает сейчас") else tr("All that ${t.agent} wrote and did", "Всё, что ${t.agent} писал и делал"), style = ui(13, color = Theme.muted))
        }
        Sign(Glyph.Right, 11, Theme.faint)
    }
    changes?.takeIf { t.work?.parts?.isNotEmpty() == true && (it.parts == null || it.count > 0) }?.let { c -> ChangesRow(c, t.work!!.parts.sumOf { it.commits.size + it.more }) { go(Route.TaskChanges(id, t.id)) } }
    if (t.status == Stage.Done) Undone(t, undo) { store.dropUndo(id, t.id) }
    if (t.status == Stage.Running) {
        val s = t.lastStep
        if (s == null) Text(tr("It has begun; its first step will show here.", "Начал; первый сделанный шаг появится здесь."), style = quiet)
        else Column(verticalArrangement = Arrangement.spacedBy(4.dp)) { Rich(remember(s.text) { Words.plain(Markdown.plain(s.text)) }, ui(16).airy()); Text(Times.clock(s.at.toLong()), style = small) }
    }
    if (t.runsLong) LongRuns(t, t.room ?: id, store)
    if (t.things.isNotEmpty()) ThingLines(t.things)
    if (t.status == Stage.NeedsYou || t.status == Stage.Done) Report(t, now, id, store, apart, back)
    if (t.made.isNotEmpty()) MadeThings(t)
    if (t.status == Stage.New) {
        if (t.isParked || t.asker != null) LinkedTasks(t)
        val auto = chat.model.meta.auto
        if (t.isParked) {} else if (t.toMerge) Rich(remember(t, Language.tongue) { Words.plain(t.mergeLine) }, quiet)
        else if (t.answered || t.go || t.goesOn || t.stands == "busy") Text(t.standsLine, style = quiet)
        else if (!apart) {
            t.lost?.let { l -> Rich(remember(l, Language.tongue) { Words.plain(tr("It was to continue ${l.key}, “${l.name}”, which was cancelled, so it doesn't start by itself. Start it if it makes sense alone, or cancel it too.",
                "Она должна была продолжить ${l.key} «${l.name}», а ту отменили, поэтому сама она не начнётся. Запустите её, если она нужна и без той, или тоже отмените.")) }, quiet) }
            Box(Modifier.clip(RoundedCornerShape(16.dp)).background(Theme.raised).padding(horizontal = 12.dp)) {
                SwitchRow(tr("Auto-start", "Автозапуск"), t.auto, if (!t.auto) tr("You start it yourself.", "Запускаете её вы.")
                    else if (auto?.held() == true) Queue.holding
                    else if (auto?.on != true) tr("Starts by itself once auto-start is on for the project.", "Начнётся сама, когда в проекте включат автозапуск.")
                    else tr("Starts by itself, in its turn.", "Начнётся сама, в свою очередь.") + (auto.fewWords(chat.model.todos.rows)?.takeIf { !t.readonly && auto.few?.task != t.id }?.let { " $it" } ?: "")) { store.setTask(id, t.id, "auto", it) }
            }
        }
    }
    if (t.status == Stage.Cancelled) {
        t.result?.ifEmpty { null }?.let { Rich(remember(it) { Words.plain(Markdown.plain(it)) }, ui(16.5).airy()) }
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) { for (s in listOf(t.cancelledWords) + t.leftWords) Rich(remember(s) { Words.plain(s) }, quiet) }
    }
}

@Composable internal fun Tile(glyph: Glyph, color: Color) = Box(Modifier.size(38.dp).clip(RoundedCornerShape(11.dp)).background(color.copy(alpha = 0.15f)), Alignment.Center) { Sign(glyph, 15, color) }

/** What it reported: the result, what broke, or what led to its question and the question itself with the ready answers. */
@Composable private fun Report(t: Todo, now: Comment?, id: String, store: Store, apart: Boolean, back: () -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    val words = now?.words?.ifEmpty { null } ?: t.report
    val asks = if (t.status == Stage.NeedsYou && !t.failed) t.questionWords?.takeIf { it.isNotEmpty() && words.endsWith(it) } else null // else another one was asked since: ordinary words
    if (asks == null) Selectable { Blocks(words) } else {
        val rest = words.removeSuffix(asks).trim()
        if (rest.isNotEmpty()) Selectable { Blocks(rest) }
        Card(round = 18, edge = Theme.attention.copy(alpha = 0.45f)) { Column(Modifier.padding(14.dp), Arrangement.spacedBy(12.dp)) {
            Asked(asks)
            val key = store.inbox.firstOrNull { it.task == t.id && it.closed == null && it.brief?.card?.asks == true }; val card = key?.brief?.card
            if (key != null && card != null) KeyForm(remember(store, key.id) { store.gift(key.id, card.shared) }, card, key.project.isEmpty(), { store.doer(id, t.id) }) { back() }
            else if (t.replies.isNotEmpty()) { val e = store.inbox.firstOrNull { it.task == t.id && it.closed == null }; PictureReplies(e?.id.orEmpty(), e?.pictures.orEmpty(), t.replies, !apart, settled(asks) { words -> back(); store.answerTask(id, t.id, words) }) }
        } }
        Text(if (t.replies.isNotEmpty()) tr("Tap an answer, and the task goes on. To ask something first, write below.", "Нажмите на ответ, и задача пойдёт дальше. Чтобы сначала спросить, напишите ниже.")
            else tr("Write your answer below, or ask something first.", "Напишите ответ ниже или сначала спросите."), style = quiet(13.5))
    }
    val out = signedOut(t.signin, t.skipped)?.takeIf { t.status == Stage.NeedsYou && store.setsUpAgents && store.agent(it)?.ready == false }
    var door by rememberSaveable { mutableStateOf<String?>(null) }; Door(store, door) { door = it }
    if (out != null) MainButton(tr("Sign in", "Войти")) { door = out.tag }
    else if (t.failed && !apart) MainButton(tr("Continue", "Продолжить")) { store.startTask(id, t.id) }
}

/** What it changed is out of the project, or on its way there, or couldn't be taken out. */
@Composable private fun Undone(t: Todo, open: () -> Unit, drop: () -> Unit) {
    val u = t.undoing?.takeIf { !it.agent }
    val (glyph, color, title, note) = if (u?.waits == true) Four(Glyph.Hourglass, Theme.violet, if (u.back) tr("The changes will be back soon", "Изменения скоро вернутся") else tr("The changes will be undone soon", "Изменения скоро уберутся"),
            tr("Another task is being merged. This happens by itself right after it.", "Сейчас вливается другая задача. Это произойдёт само сразу после неё."))
        else if (u != null) Four(Glyph.Warning, Theme.attention, if (u.back) tr("The changes couldn't be brought back", "Не удалось вернуть изменения") else tr("The changes couldn't be undone", "Не удалось убрать изменения"),
            tr("Nothing in the project was touched.", "В проекте ничего не тронуто."))
        else if (t.isUndone) Four(Glyph.Back, Theme.muted, tr("Changes undone", "Изменения убраны"), tr("What this task changed isn't in the project now.", "Того, что изменила эта задача, сейчас в проекте нет.") + " " + Times.moment(t.undone!!.toLong()) + fullStop)
        else return
    Row(Modifier.pageCard(), Arrangement.spacedBy(12.dp)) {
        Tile(glyph, color)
        Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
            Text(title, style = ui(15.5, FontWeight.SemiBold)); Text(note, style = quiet(13))
            QuietButton(if (u?.waits == true) tr("Don't do it", "Не нужно") else if (u != null) tr("Why, and what to do", "Почему и что делать") else undoName(true), Modifier.padding(top = 8.dp).border(1.dp, Theme.line, RoundedCornerShape(14.dp)), if (u?.waits == true) drop else open)
        }
    }
}
private data class Four(val glyph: Glyph, val color: Color, val title: String, val note: String)

/** The commands it has handed over: each with a Stop, its output as it's written, what the task does then. */
@Composable private fun LongRuns(t: Todo, room: String, store: Store) = Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
    for (run in t.long) key(run.task) { Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        var stopping by remember { mutableStateOf(false) }; val scope = rememberCoroutineScope()
        Row(Modifier.pageCard(), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
            Sign(Glyph.Terminal, 14, Theme.accent)
            Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
                Text(run.name, style = ui(15, FontWeight.Medium), maxLines = 2, overflow = TextOverflow.Ellipsis)
                run.start?.let { Text(tr("Command", "Команда") + " · " + Times.running(maxOf(0, now(1000) - it.toLong())), style = small) }
            }
            Box(Modifier.clip(CircleShape).background(Theme.surface).clickable(!stopping, role = Role.Button) { stopping = true; val j = store.stopRun(room, run.task); scope.launch { j.join(); delay(5_000); stopping = false } }.heightIn(min = 40.dp).padding(horizontal = 14.dp), Alignment.Center) {
                Text(tr("Stop", "Остановить"), style = ui(14, FontWeight.Medium, if (stopping) Theme.faint else Theme.red))
            }
        }
        var output by remember { mutableStateOf("") }
        Every(2_000, run.task) { store.output(room, run.task)?.let { output = it } }
        if (output.isBlank()) Text(tr("No output yet", "Вывода пока нет"), style = ui(13.5, color = Theme.faint)) else Output(output, 8, Theme.text.copy(alpha = 0.85f), tail = true)
        run.then?.ifEmpty { null }?.let { Rich(remember(it, Language.tongue) { Words.plain(Markdown.plain(it).let { s -> tr("Then: $s", "Потом: $s") }) }, quiet(15)) }
    } }
    if (t.waitsForRun) Text(t.keepsLine, style = ui(13.5, color = Theme.faint).airy())
}

/** The whole line for each thing there's only one of, with who has moved whom. */
@Composable private fun ThingLines(lines: List<ThingLine>) = Column(verticalArrangement = Arrangement.spacedBy(18.dp)) {
    val now = now(30_000)
    for (l in lines) Column(verticalArrangement = Arrangement.spacedBy(11.dp)) {
        Text(l.title, style = ui(13.5, FontWeight.Medium, Theme.muted))
        for ((i, r) in (l.rows.filter { it.holds } + l.waiting).withIndex()) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.widthIn(min = 20.dp).padding(top = 2.dp), Alignment.TopCenter) { if (r.holds) Sign(Glyph.Play, 11, Theme.accent) else Text("${i + 1 - l.rows.count { it.holds }}", style = ui(14, color = Theme.faint).figures) }
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Marked(if (r.me) tr("This task", "Эта задача") else r.who, ui(15, color = if (r.me) Theme.accent else Theme.text).airy(1.25f), max = 2)
                Text(listOfNotNull(r.project, r.state(now)).joinToString(" · "), style = ui(12.5, color = Theme.faint))
                r.moved?.let { Text(it, style = ui(13.5, color = Theme.violet).airy(1.3f)) }
            }
        }
    }
}

@Composable private fun MadeThings(t: Todo) = Column(verticalArrangement = Arrangement.spacedBy(11.dp)) {
    Text(tr("Made outside the project", "Создано вне проекта"), style = ui(13.5, FontWeight.Medium, Theme.muted))
    @Composable fun One(glyph: Glyph, color: Color, title: String, note: String) = Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Sign(glyph, 13, color, Modifier.padding(top = 3.dp))
        Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) { Text(title, style = ui(15), maxLines = 2, overflow = TextOverflow.MiddleEllipsis); Text(note, style = quiet(13), maxLines = 4, overflow = TextOverflow.Ellipsis) }
    }
    val (gone, left) = t.made.partition { it.isGone }
    for (m in left) One(when (m.kind) { "simulator" -> Glyph.Phone; "vm" -> Glyph.Laptop; "process" -> Glyph.Gear; "elsewhere" -> Glyph.Globe; else -> Glyph.Archive }, Theme.muted, m.title.replaceFirstChar { it.uppercase() }, m.stands(t.done != null))
    if (gone.isNotEmpty()) One(Glyph.Check, Theme.accent, tr("Removed", "Убрано"), gone.joinToString { it.title })
}

/** Its agent's limit has run out, or little of it is left. Another agent is given it on an iPhone or a Mac so far. */
@Composable private fun Limited(t: Todo, store: Store, chat: OpenChat) = Column(Modifier.pageCard(), Arrangement.spacedBy(12.dp)) {
    val list = store.list; val others = list?.taskMoves(t.doer).orEmpty(); val or = if (others.isEmpty()) "" else tr(" Or another agent does it now.", " Или сейчас её сделает другой агент.")
    Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Text(if (t.pace != null) tr("The ${t.agent} limit is spread evenly", "Лимит ${t.agent} тратится равномерно") else t.cap?.let { tr("Tasks have reached $it% of the ${t.agent} limit", "Задачи дошли до $it% лимита ${t.agent}") }
            ?: t.spare?.let { tr("$it% of the ${t.agent} limit is left", "Осталось $it% лимита ${t.agent}") } ?: tr("The ${t.agent} limit is used up", "Лимит ${t.agent} исчерпан"), style = ui(15.5, FontWeight.SemiBold))
        val till = t.pausedTill?.let { " ($it)" }.orEmpty()
        Text(if (t.pace != null) t.pace.words + or else if (t.spare == null) (if (others.isNotEmpty()) (if (t.running) tr("It goes on by itself once the limit is back. Or another agent goes on now: the steps, the files and the conversation stay.", "Продолжится сама, когда лимит обновится. Или сейчас продолжит другой агент: шаги, файлы и разговор сохранятся.")
                else tr("It starts by itself once the limit is back. Or another agent does it now.", "Начнётся сама, когда лимит обновится. Или сейчас её сделает другой агент.")) else if (t.running) tr("It goes on by itself once the limit is back.", "Продолжится сама, когда лимит обновится.") else tr("It starts by itself once the limit is back.", "Начнётся сама, когда лимит обновится."))
            else (if (t.cap != null) (if (t.running) tr("That's the ceiling you set, the rest is for your chats. The task is paused where it was, and goes on by itself once the limit is back$till or you raise the ceiling.", "Это ваш потолок, остальное для чатов. Задача на паузе и продолжится сама с того же места, когда лимит обновится$till или вы поднимете потолок.")
                else tr("That's the ceiling you set, the rest is for your chats. The task starts by itself once the limit is back or you raise the ceiling.", "Это ваш потолок, остальное для чатов. Задача начнётся сама, когда лимит обновится или вы поднимете потолок."))
            else if (t.running) tr("It's kept for your chats, so the task is paused where it was. It goes on by itself once the limit is back$till.", "Они для ваших чатов, поэтому задача стоит на паузе. Продолжится сама с того же места, когда лимит обновится$till.")
            else tr("It's kept for your chats. The task starts by itself once the limit is back.", "Они для ваших чатов. Задача начнётся сама, когда лимит обновится.")) + or, style = quiet(13))
    }
    if ((t.spare != null || t.pace != null) && !t.go) QuietButton(if (t.running) tr("Go on now", "Продолжить сейчас") else tr("Start now", "Начать сейчас"), Modifier.border(1.dp, Theme.accent.copy(alpha = 0.45f), RoundedCornerShape(14.dp))) { store.startTask(chat.id, t.id) }
    if (list != null) ContinueOn(others, question = { SwitchAsk.of(t, ModelPick(it.model), chat.pick, store.models, list.switched) }) { store.setTaskModel(chat.id, t.id, ModelPick(it.model)) }
}

/** Who does it: the chat's model, unless another is named, by a word in the chat or here. One that was begun goes over with its conversation. */
@Composable private fun Doer(t: Todo, store: Store, chat: OpenChat) {
    var choosing by rememberSaveable { mutableStateOf(false) }; val m = store.models; val now = ModelPick(t.model, t.effort.orEmpty())
    fun named(p: ModelPick) = m.label(p.model) + (m.level(p)?.let { " · " + ModelInfo.effortName(it) } ?: "")
    // Which agent, where the model's name doesn't tell, and whose limit
    val who = when (t.doer) {
        Engine.Codex -> tr("Codex, on your ChatGPT plan", "Codex, по вашей подписке ChatGPT"); Engine.OpenCode -> tr("OpenCode, on your Go subscription", "OpenCode, по вашей подписке Go")
        Engine.Antigravity -> tr("Antigravity, on your Google account", "Antigravity, по вашему аккаунту Google"); Engine.Claude -> tr("on your Claude plan", "по вашей подписке Claude")
    }
    Column(Modifier.pageCard { choosing = true }, Arrangement.spacedBy(4.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(tr("Who does it", "Кто делает"), Modifier.weight(1f), style = ui(15.5, FontWeight.SemiBold))
            Text(named(now), Modifier.weight(1.4f, false), style = ui(15, FontWeight.Medium, Theme.accent), textAlign = TextAlign.End); Sign(Glyph.Right, 11, Theme.faint)
        }
        Text((if (t.chosen) tr("Picked for this task", "Выбрано для этой задачи") else tr("As in the chat", "Как в чате")) + (if (t.doer == Engine.Claude) ", " else ": ") + who + fullStop +
            if (t.running) tr(" Another would go on from the same place.", " Другой продолжит с того же места.") else "", style = quiet(13))
        if (t.doer == Engine.Antigravity) Text(Engine.googleKeeps, style = quiet(13))
    }
    if (choosing) ModelPanel(store, if (t.chosen) now else ModelPick.asChat, false, { SwitchAsk.of(t, it, chat.pick, m, store.list?.switched ?: Switched()) }, { choosing = false }, chat.model.meta.agent.title + " · " + named(chat.pick), t.doer) { store.setTaskModel(chat.id, t.id, it) }
}

/** The other tasks its session did, or does. */
@Composable private fun Together(keys: List<String>, m: ChatModel, link: (String, Link) -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
    Text(tr("Done together, in one chat", "Делаются вместе, в одном чате"), Modifier.padding(bottom = 3.dp), style = ui(13.5, FontWeight.Medium, Theme.muted))
    for (k in keys) { val t = (m.todos.rows + m.done.rows).firstOrNull { it.key == k }
        Row(Modifier.pageCard { link("", Link.Task(k)) }.heightIn(min = 28.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
            Sign(t?.standing?.glyph ?: Glyph.Circle, 13, t?.standing?.color ?: Theme.faint, label = t?.stateName)
            Box(Modifier.weight(1f)) { if (t != null) Marked(t.name, ui(15), max = 1) else TaskNumber(k, 14) }
            Sign(Glyph.Right, 11, Theme.faint)
        }
    }
}

/** What it waits for in other projects, what asks it, and what goes on after it. */
@Composable private fun LinkedTasks(t: Todo) {
    val (asks, waits) = t.awaits.partition { !it.asks.isNullOrEmpty() }
    if (asks.isEmpty() && waits.isEmpty() && t.next.isEmpty()) return
    @Composable fun Part(name: String, glyph: Glyph, list: List<LinkedTask>, stands: (LinkedTask) -> String?) = Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) { Sign(glyph, 12.5, Theme.muted); Text(name, style = ui(13.5, FontWeight.Medium, Theme.muted)) }
        for (l in list) Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(l.project, style = ui(13, FontWeight.SemiBold, Theme.violet))
            Marked(l.title ?: if (l.kind == "ask") tr("an answer to a question", "ответ на вопрос") else tr("the project's chat", "чат проекта"), ui(15.5).airy(1.3f))
            l.asks?.ifEmpty { null }?.let { Marked(Markdown.plain(it).let { q -> tr("“$q”", "«$q»") }, ui(15).airy(1.3f), Modifier.padding(vertical = 4.dp)) }
            stands(l)?.let { Text(it, style = ui(14, color = if (l.needsYou && l.asks.isNullOrEmpty()) Theme.attention else Theme.muted)) }
            l.key?.let { k -> Rich(remember(k) { Words.plain(k) }, ui(13)) }
        }
    }
    Column(Modifier.pageCard(), Arrangement.spacedBy(14.dp)) {
        if (asks.isNotEmpty()) Part(tr("Asks this task", "Спрашивает эту задачу"), Glyph.Ask, asks) { t.answersWhen }
        if (waits.isNotEmpty()) Part(tr("Waits for", "Ждёт"), Glyph.Hourglass, waits) { it.standing }
        if (t.next.isNotEmpty()) { if (t.relay != null) Part(tr("Waits for an answer from", "Ждёт ответа от"), Glyph.Hourglass, t.next) { it.answers?.replaceFirstChar { c -> c.uppercase() } } else Part(tr("Goes on after it", "После неё продолжится"), Glyph.Into, t.next) { null } }
    }
}

@Composable private fun Commits(t: Todo, parts: List<Todo.Part>) = SelectionContainer { Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
    for (p in parts) Column(verticalArrangement = Arrangement.spacedBy(9.dp)) {
        val what = if (p.branch == null) tr("Commits", "Коммиты") else t.branchWord
        val place = listOfNotNull(p.repo, p.branch?.let { tr("branch ", "ветка ") + it }).joinToString()
        Text(two(what, Theme.muted, if (place.isEmpty()) "" else " · $place", Theme.faint), style = ui(13.5, FontWeight.Medium))
        if (p.more > 0) Text(tr("${p.more} earlier", "Раньше: ${p.more}"), style = small)
        for (c in p.commits) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) { Text(c.hash, Modifier.alignByBaseline(), style = code(11.5, color = Theme.faint), softWrap = false); Text(c.subject, Modifier.alignByBaseline(), style = ui(14.5).airy(1.3f), maxLines = 3, overflow = TextOverflow.Ellipsis) }
    }
} }
