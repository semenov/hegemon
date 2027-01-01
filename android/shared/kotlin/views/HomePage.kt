package ai.semenov.hegemon

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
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
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import java.time.Instant

/** One line of an agent's words: without the marks of code and bold. */
fun plainLine(s: String) = s.replace("`", "").replace("**", "")
fun two(a: String, colorA: Color, b: String, colorB: Color) = buildAnnotatedString { withStyle(SpanStyle(colorA)) { append(a) }; withStyle(SpanStyle(colorB)) { append(b) } }

/** Whether a chat has a message that wasn't sent. */
private val LocalUnsent = compositionLocalOf<(String) -> Boolean> { { false } }

/** The main screen: the projects or the topics, over them how the agents and the tasks are and what waits (ChatListView in ListViews.swift). */
@Composable fun HomePage(computers: Computers, store: Store, onTopics: Boolean, turn: (Boolean) -> Unit, /** A key asks for its search. */ seek: Boolean = false, sought: () -> Unit = {}, go: (Route) -> Unit) {
    val list = store.list; val projects = store.projects; val now by minute()
    val home = remember(list, projects, now) { Home(list?.chats?.rows.orEmpty(), projects.orEmpty(), Instant.ofEpochMilli(now)) }
    val mine = list?.topics?.rows.orEmpty(); val older = list?.olderTopics ?: 0
    // Before the first project there's one thing to begin with
    val hasTopics = mine.isNotEmpty() || older > 0 || home.total > 0
    val topics = onTopics && hasTopics
    val query = rememberTextFieldState(); var searching by rememberSaveable { mutableStateOf(false) }
    val q = query.text.toString().trim()
    var about by rememberSaveable { mutableStateOf<String?>(null) }; var held by remember { mutableStateOf<Entry?>(null) }
    var computersOpen by rememberSaveable { mutableStateOf(false) }
    var under by remember { mutableIntStateOf(0) } // how much the bar below covers
    val focus = LocalFocusManager.current

    fun leaveSearch() { focus.clearFocus(); query.clearText(); searching = false }
    // The search is done once something found is open: back leads to the list
    fun open(r: Route) { go(r); if (searching) leaveSearch() }
    // Beside a chat Escape is the chat's
    Back(topics && !searching && LocalBeside.current == null) { turn(false) }
    LaunchedEffect(seek) { if (seek) { searching = true; sought() } }
    Back(searching) { leaveSearch() }

    CompositionLocalProvider(LocalUnsent provides store::notSent) { Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Top)), horizontalAlignment = Alignment.CenterHorizontally) {
        Bar(store, hasTopics, topics, { leaveSearch(); turn(it) }, ::open)
        Box(Modifier.weight(1f).fillMaxWidth()) {
            key(topics) { // each from its top
                var showRest by kept("showRest"); var showArchived by kept("showArchived")
                val rows = rememberLazyListState()
                LazyColumn(Modifier.fillMaxSize(), rows, PaddingValues(bottom = with(LocalDensity.current) { under.toDp() }), horizontalAlignment = Alignment.CenterHorizontally) {
                    item("top") { Top(computers, store, q.isEmpty(), { computersOpen = true }, go) }
                    if (topics) item("topics") { TopicRows(store, mine, older, q, now, ::open) }
                    else if (q.isNotEmpty()) {
                        val found = home.find(q); val slug = ProjectName.slug(q)
                        entries(found, list, store::asks, now, ::open) { held = it }
                        if (ProjectName.valid(slug) && home.all.none { it.name.lowercase() == slug }) item("new") {
                            Row(Modifier.wide().clickable { open(Route.Draft(slug, create = true)) }.heightIn(min = 54.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
                                Sign(Glyph.Plus, 16, Theme.accent); Text(tr("New project “$slug”", "Новый проект «$slug»"), style = ui(16, FontWeight.SemiBold, Theme.accent))
                            }
                        }
                    } else if (list == null) { if (store.connection !is Connection.Offline) item("wait") { Box(Modifier.fillMaxWidth().padding(60.dp), Alignment.Center) { CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp) } } }
                    else {
                        if (list.agents.let { a -> a.any { it.ready } || a.none { it.state == "unknown" } }) card("agents") { AgentsCard(list.agents, now) { go(Route.Usage) } }
                        if (store.waiting.isNotEmpty()) card("inbox") { InboxCard(store.waiting, { go(Route.Inbox) }) { go(it.route) } }
                        // Nothing has been asked for yet with one project or none: a card of zeros says nothing
                        if (!home.few || list.tasks.rows.isNotEmpty() || home.all.any { it.chat != null }) card("tasks") { TasksCard(list.tasks.rows, list.latest, store.daysNow(now), now, go) }
                        if (!home.few || list.general != null) card("general") { GeneralCard(list.general, list.general?.let(store::asks), now) { go(list.general?.let { Route.Chat(it.id) } ?: Route.GeneralDraft) } }
                        if (home.total == 0 && projects != null) item("first") { Empty(tr("Your first project", "Первый проект"), tr("Say what to build, research or try. An agent does it on ${store.computer.name}, and you follow along here.",
                            "Скажите, что сделать, исследовать или попробовать. Агент сделает это на ${store.computer.name}, а вы следите за ним здесь.")) }
                        entries(home.recent, list, store::asks, now, ::open) { held = it }
                        // Folded away, there'd be no project on the screen at all
                        if (home.recent.isEmpty()) entries(home.rest, list, store::asks, now, ::open) { held = it }
                        else if (home.rest.isNotEmpty()) {
                            item("rest") { Fold(Glyph.Folder, tr("Other projects", "Остальные проекты"), home.rest.size, showRest) { showRest = !showRest } }
                            if (showRest) entries(home.rest, list, store::asks, now, ::open) { held = it }
                        }
                        if (home.archived.isNotEmpty()) {
                            item("archived") { Fold(Glyph.Archive, tr("Archived", "Архив"), home.archived.size, showArchived) { showArchived = !showArchived } }
                            if (showArchived) entries(home.archived, list, store::asks, now, ::open) { held = it }
                        }
                    }
                }
                Scrolls(rows)
            }
            SearchBar(query, searching, if (topics) mine.isNotEmpty() || older > 0 else !home.few, topics, Modifier.align(Alignment.BottomCenter).onSizeChanged { under = it.height },
                { searching = true }, ::leaveSearch, { if (!topics && q.isNotEmpty()) home.find(q).firstOrNull()?.let { e -> open(e.chat?.let { Route.Chat(it.id) } ?: Route.Draft(e.name)) } }) { go(if (topics) Route.NewTopic else Route.Draft("")) }
        }
    } }

    held?.let { e -> Menu({ held = null }) { leave ->
        if (!DESK) Text(e.name, Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(19, FontWeight.SemiBold))
        Choice(Glyph.Pin, if (e.pinned) tr("Unpin", "Открепить") else tr("Pin", "Закрепить")) { leave { store.pin(e, !e.pinned) } }
        Choice(Glyph.Archive, if (e.archived) tr("Unarchive", "Вернуть из архива") else tr("Archive", "В архив")) { leave { store.archive(e, !e.archived) } }
        if (e.project != null) Choice(Glyph.Info, tr("About the project", "О проекте")) { leave { about = e.project.name } }
    } }
    about?.let { ProjectPanel(it, store, { about = null }, ::open) }
    if (computersOpen) ComputersMenu(computers, { computersOpen = false }) { go(Route.Pair()) }
}

/** What's unfolded stays so, on this device. */
@Composable private fun kept(name: String): MutableState<Boolean> {
    val shell = LocalShell.current; val now = remember { mutableStateOf(shell.unfolded(name)) }
    return remember { object : MutableState<Boolean> by now { override var value get() = now.value; set(on) { now.value = on; shell.unfold(name, on) } } }
}

private fun LazyListScope.card(key: String, content: @Composable () -> Unit) = item("card $key", "card") { Box(Modifier.animateItem().wide().padding(horizontal = 16.dp).padding(bottom = 10.dp)) { content() } }

private fun LazyListScope.entries(all: List<Entry>, list: ListState?, asked: (ChatRow) -> String?, now: Long, open: (Route) -> Unit, hold: (Entry) -> Unit) = items(all, { it.id }, { "entry" }) { e ->
    val tasks = remember(list?.tasks, e.id) { list?.tasks?.rows.orEmpty().filter { it.chat == e.chat?.id && it.going } }
    Column(Modifier.animateItem().wide().opened(LocalBeside.current?.let { b -> if (e.chat != null) (b as? Route.Chat)?.id == e.chat.id else (b as? Route.Draft)?.project == e.name } == true)) {
        val press = { open(e.chat?.let { Route.Chat(it.id) } ?: Route.Draft(e.name)) }
        if (e.chat != null) ChatLine(e.chat, asked(e.chat), tasks, list?.start, now, press) { hold(e) } else ProjectLine(e.project!!, now, press) { hold(e) }
        if (tasks.isNotEmpty()) Column(Modifier.padding(start = 46.dp, end = 16.dp, bottom = 14.dp), Arrangement.spacedBy(6.dp)) { for (w in Home.works(tasks)) Running(w) { open(Route.Task(w[0].chat, w[0].id)) } }
        Between()
    }
}

// The top

/** The inbox, "Projects | Topics" in place of a title, the settings. */
@Composable private fun Bar(store: Store, hasTopics: Boolean, topics: Boolean, turn: (Boolean) -> Unit, go: (Route) -> Unit) = Bounded {
    Row(Modifier.wide().heightIn(min = 56.dp).padding(horizontal = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        val waiting = store.waiting.size; val news = store.inbox.any { !it.waits && it.closed == null }
        val said = if (waiting > 0) tr("Waiting for you: $waiting", "Ждут вас: $waiting") else if (news) tr("Something new", "Есть новое") else ""
        Row(Modifier.widthIn(min = 56.dp).heightIn(min = 48.dp).clip(CircleShape).clickable(role = Role.Button) { go(Route.Inbox) }.semantics { contentDescription = tr("Inbox", "Входящие"); stateDescription = said }, Arrangement.spacedBy(5.dp, Alignment.CenterHorizontally), Alignment.CenterVertically) {
            Dotted(waiting == 0 && news, Theme.accent) { Sign(Glyph.Tray, 21, if (waiting > 0) Theme.text else Theme.muted) }
            if (waiting > 0) Text("${waiting.coerceAtMost(99)}", style = ui(15, FontWeight.Bold, Theme.attention))
        }
        Box(Modifier.weight(1f), Alignment.Center) { if (hasTopics) HomeSwitch(store.list, topics, turn) else Text("Lunokod", Modifier.semantics { heading() }, style = ui(20, FontWeight.SemiBold)) }
        Box(Modifier.widthIn(min = 56.dp), Alignment.Center) {
            IconPress(Glyph.Gear, tr("Settings", "Настройки")) { go(Route.Settings) }
            // Something in there is to be updated
            if (store.server?.let { it.old || it.wantsNewerApp } == true) Box(Modifier.align(Alignment.TopEnd).padding(top = 9.dp, end = 13.dp).size(7.dp).clip(CircleShape).background(Theme.accent))
        }
    }
}

@Composable private fun Dotted(on: Boolean, color: Color, content: @Composable () -> Unit) = Box { content(); if (on) Box(Modifier.align(Alignment.TopEnd).offset(3.dp, (-2).dp).size(7.dp).clip(CircleShape).background(color)) }

@Composable private fun HomeSwitch(list: ListState?, topics: Boolean, turn: (Boolean) -> Unit) = Row(Modifier.clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape).padding(3.dp).selectableGroup()) {
    for (half in listOf(false, true)) {
        val on = half == topics; val rows = if (half) list?.topics?.rows.orEmpty() else list?.chats?.rows.orEmpty().filter { !it.archived }
        // What the other half has: pink, it waits for an answer; mint, something new to read
        val calls = if (on) null else if (rows.any { it.waiting } || !half && list?.tasks?.rows.orEmpty().any { it.stage == "needs_you" }) Theme.attention else if (rows.any { it.unread && !it.busy }) Theme.accent else null
        val said = if (calls == Theme.attention) tr("Waiting for you", "Ждёт вас") else if (calls != null) tr("Something new", "Есть новое") else ""
        Box(Modifier.clip(CircleShape).background(if (on) Theme.raised else Color.Transparent).selectable(on, role = Role.Tab) { turn(half) }.semantics { stateDescription = said }.heightIn(min = 38.dp).padding(horizontal = if (LocalDensity.current.fontScale > 1.15f) 10.dp else 15.dp), Alignment.Center) {
            Text(if (half) tr("Topics", "Темы") else tr("Projects", "Проекты"), style = ui(15.5, FontWeight.SemiBold, if (on) Theme.text else Theme.muted), maxLines = 1)
            if (calls != null) Box(Modifier.align(Alignment.TopEnd).offset(9.dp, 8.dp).size(7.dp).clip(CircleShape).background(calls))
        }
    }
}

/** Whose list this is, and what's wrong with it. */
@Composable private fun Top(computers: Computers, store: Store, notes: Boolean, choose: () -> Unit, go: (Route) -> Unit) = Column(Modifier.wide().padding(horizontal = 16.dp).padding(bottom = 10.dp), Arrangement.spacedBy(10.dp)) {
    if (computers.all.size > 1) Row(Modifier.clip(CircleShape).background(Theme.raised).clickable(role = Role.Button, onClick = choose).heightIn(min = 40.dp).padding(horizontal = 14.dp, vertical = 8.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        ConnectionDot(store.connection); Text(store.computer.name, style = ui(14.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
    } else Row(Modifier.padding(start = 2.dp), Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
        ConnectionDot(store.connection)
        Text(when (store.connection) { Connection.Online -> store.computer.name; Connection.Connecting -> tr("Connecting", "Подключение"); is Connection.Offline -> tr("Offline", "Не в сети") }, style = ui(13, FontWeight.Medium, Theme.muted), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
    }
    if (notes) Trouble(store) { go(Route.Pair(again = true)) }
    if (notes && store.connection == Connection.Online) store.server?.takeIf { it.old }?.let { s -> Update.computerHow(s).let { (how, command) -> Note(Update.computerTitle, how) { command?.let { Command(it) } } } }
    if (notes) NotesAsk(store)
    if (notes) NearCard(store)
    if (notes) SharedWaiting(store)
}

@Composable fun Trouble(store: Store, again: () -> Unit) {
    val t = (store.connection as? Connection.Offline)?.trouble ?: return
    Note(t.title(store.computer.name), t.advice) { if (t == ai.semenov.hegemon.Trouble.Removed) MainButton(tr("Connect again", "Подключить заново"), press = again); if (t == ai.semenov.hegemon.Trouble.OldApp) UpdateHere(store) }
}

@Composable fun Note(title: String, text: String, more: @Composable () -> Unit = {}) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(6.dp)) {
    Text(title, style = ui(15.5, FontWeight.SemiBold)); Text(withCode(text), style = quiet(14)); more()
}

@Composable fun ConnectionDot(state: Connection) = Box(Modifier.size(12.dp), Alignment.Center) {
    if (state == Connection.Connecting) CircularProgressIndicator(Modifier.size(11.dp), color = Theme.muted, strokeWidth = 1.5.dp)
    else Box(Modifier.size(7.dp).clip(CircleShape).background(if (state == Connection.Online) Theme.green else Theme.red))
}

// The rows

/** A light and the words beside it: the light stands in the middle of the name's small letters, whatever the font's size. */
@OptIn(ExperimentalFoundationApi::class)
@Composable private fun Line(light: @Composable () -> Unit, modifier: Modifier, press: () -> Unit, hold: (() -> Unit)?, words: @Composable () -> Unit) {
    val up = with(LocalDensity.current) { (16.5f * Fonts.scale * 0.26f).sp.roundToPx() }
    Row(Modifier.tapped(hold, role = Role.Button, tap = press).then(modifier).fillMaxWidth(), Arrangement.spacedBy(12.dp)) {
        Box(Modifier.alignBy { it.measuredHeight / 2 + up }) { light() }
        Column(Modifier.weight(1f).alignByBaseline(), Arrangement.spacedBy(4.dp)) { words() }
    }
}
private val row = Modifier.padding(horizontal = 16.dp, vertical = 12.dp)
/** The one that's open beside the list. */
private fun Modifier.opened(on: Boolean) = if (on) background(Theme.raised) else this

@Composable private fun NameRow(name: String, pinned: Boolean, at: Instant, now: Long, tags: @Composable RowScope.() -> Unit = {}, right: @Composable RowScope.() -> Unit = {}) = Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
    Row(Modifier.weight(1f), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
        Text(name, Modifier.weight(1f, fill = false), style = ui(16.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
        if (pinned) Sign(Glyph.Pin, 11, Theme.faint, label = tr("Pinned", "Закреплён"))
        tags()
    }
    right()
    if (at != Instant.MIN) Text(Times.ago(at.toEpochMilli(), now), style = ui(13, color = Theme.faint), maxLines = 1)
}

@Composable private fun ChatLine(c: ChatRow, asked: String?, tasks: List<Todo>, start: StartsOn?, now: Long, press: () -> Unit, hold: (() -> Unit)?) {
    val own = c.atWork(tasks); val unread = c.unread && !own && !c.waiting; val lost = LocalUnsent.current(c.id)
    Line({ Beacon(if (c.waiting) Beacon.Waiting else if (c.busy) Beacon.Working else if (unread) Beacon.Unread else Beacon.Idle, 8.dp) }, row, press, hold) {
        NameRow(c.name, c.pinned, c.at, now, {
            // The agent, only where it isn't the one new projects start on: said in every row, it's noise
            Engine.of(c.engine)?.takeIf { start?.engine != null && it.tag != start.engine }?.let { Text(it.title, style = ui(12.5, color = Theme.muted), maxLines = 1) }
        }) {
            val tint = if (c.needYou > 0) Theme.attention else Theme.muted
            if (c.todos > 0) Mark(Glyph.Checklist, "${c.todos}", tint, tr(if (c.todos == 1) "1 task" else "${c.todos} tasks", many(c.todos, "задача", "задачи", "задач")) + if (c.needYou > 0) tr(", needs you", ", ждёт вас") else "")
            if (c.background > 0) Mark(Glyph.Timer, if (c.background > 1) "${c.background}" else "", Theme.accent.copy(alpha = 0.85f), tr("${c.background} in the background", "${c.background} в фоне"))
        }
        c.topicOf?.let { Row(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Into, 12, Theme.violet); Text(it, style = ui(13, FontWeight.Medium, Theme.violet), maxLines = 1, overflow = TextOverflow.Ellipsis) } }
        // Always two lines' room: a row that changes its height as the agent works would shake the list
        Text(subtitle(c, asked, own, lost), style = ui(14.5, color = if (c.waiting || lost) Theme.attention else if (unread) Theme.text.copy(alpha = 0.85f) else Theme.muted).copy(lineHeight = 1.3.em), minLines = 2, maxLines = 2, overflow = TextOverflow.Ellipsis)
    }
}

@Composable private fun Mark(glyph: Glyph, n: String, color: Color, label: String) = Row(Modifier.semantics(true) { contentDescription = label }, Arrangement.spacedBy(3.dp), Alignment.CenterVertically) {
    Sign(glyph, 12.5, color); if (n.isNotEmpty()) Text(n, style = ui(12.5, FontWeight.Medium, color))
}

private fun subtitle(c: ChatRow, asked: String?, own: Boolean, notSent: Boolean): String {
    if (c.waiting) return asked ?: tr("Waiting for your answer", "Ждёт вашего ответа")
    if (notSent) return tr("Your message wasn't sent", "Ваше сообщение не отправлено")
    if (own) return c.doing ?: if (c.status == "thinking") tr("Thinking…", "Думает…") else tr("Working…", "Работает…")
    var p = plainLine(c.preview.orEmpty())
    if (p.startsWith("You: ")) p = tr("You: ", "Вы: ") + p.drop(5) // the computer's
    return p.replaceFirst(Regex("^(#{1,3}|[-*•]) "), "")
}

@Composable private fun ProjectLine(p: Project, now: Long, press: () -> Unit, hold: () -> Unit) =
    Line({ Box(Modifier.size(16.dp).padding(4.dp).border(1.2.dp, Theme.faint, CircleShape)) }, row, press, hold) {
        NameRow(p.name, p.pinned, p.active, now)
        if (p.folder == "gone") Text(tr("The folder isn't there", "Папка не найдена"), style = ui(14.5, color = Theme.attention))
        else p.about?.ifEmpty { null }?.let { Text(it, style = ui(14.5, color = Theme.muted).copy(lineHeight = 1.3.em), maxLines = 2, overflow = TextOverflow.Ellipsis) }
    }

/** The chat over all the projects: always first, before its first message too. */
@Composable private fun GeneralCard(c: ChatRow?, asked: String?, now: Long, press: () -> Unit) = Box(Modifier.clip(RoundedCornerShape(18.dp)).background(Theme.violet.copy(alpha = if (LocalBeside.current?.let { it == Route.GeneralDraft || it is Route.Chat && it.id == c?.id } == true) 0.24f else 0.11f))) {
    val lost = c != null && LocalUnsent.current(c.id)
    Line({ Beacon(if (c == null) Beacon.Idle else if (c.waiting) Beacon.Waiting else if (c.busy) Beacon.Working else if (c.unread) Beacon.Unread else Beacon.Idle, 8.dp) }, Modifier.padding(horizontal = 14.dp, vertical = 12.dp), press, null) {
        NameRow(General.name, false, c?.at ?: Instant.MIN, now)
        Row(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Stack, 12.5, Theme.violet); Text(General.over, style = ui(13, FontWeight.Medium, Theme.violet)) }
        Text(if (c == null) General.about else subtitle(c, asked, c.busy, lost), style = ui(14.5, color = if (c?.waiting == true || lost) Theme.attention else Theme.muted).copy(lineHeight = 1.3.em), minLines = 2, maxLines = 2, overflow = TextOverflow.Ellipsis)
    }
}

/** A task under way, below its project's message; those done in one session are one card, a line for each. */
@Composable private fun Running(tasks: List<Todo>, open: () -> Unit) = Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(13.dp)).background(Theme.text.copy(alpha = 0.08f)).clickable(role = Role.Button, onClick = open).heightIn(min = 48.dp).padding(horizontal = 13.dp, vertical = 6.dp),
    Arrangement.spacedBy(9.dp), Alignment.CenterVertically) {
    Sign(Glyph.Play, 11, Theme.accent)
    Column(Modifier.weight(1f), Arrangement.spacedBy(5.dp)) { for (t in tasks) Text(plainLine(t.name), style = ui(14.5), maxLines = 1, overflow = TextOverflow.Ellipsis) }
    Sign(Glyph.Right, 11, Theme.faint)
}

@Composable private fun Fold(glyph: Glyph, title: String, n: Int, open: Boolean, press: () -> Unit) = Row(Modifier.wide().clickable(role = Role.Button, onClick = press).heightIn(min = 52.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
    Sign(glyph, 14, Theme.faint); Text("$title · $n", style = ui(14, FontWeight.Medium, Theme.faint)); Sign(if (open) Glyph.Up else Glyph.Down, 11, Theme.faint)
}

@Composable private fun Empty(title: String, text: String?) = Column(Modifier.wide().padding(start = 24.dp, end = 24.dp, top = 60.dp, bottom = 24.dp), Arrangement.spacedBy(14.dp), Alignment.CenterHorizontally) {
    if (text != null) Beacon(Beacon.Idle, 14.dp)
    Text(title, style = ui(20, FontWeight.SemiBold), textAlign = TextAlign.Center)
    if (text != null) Text(text, style = quiet(15), textAlign = TextAlign.Center)
}

// The topics

/** All of them in one item: there are a few dozen at most, those with a word in the last two weeks. */
@Composable private fun TopicRows(store: Store, mine: List<ChatRow>, older: Int, q: String, now: Long, open: (Route) -> Unit) = Column(Modifier.wide()) {
    var found by remember { mutableStateOf<Pair<String, List<ChatRow>>?>(null) }
    var held by remember { mutableStateOf<ChatRow?>(null) }; var naming by remember { mutableStateOf<ChatRow?>(null) }; var deleting by remember { mutableStateOf<ChatRow?>(null) }
    LaunchedEffect(q) { if (q.isNotEmpty()) { delay(250); store.findTopics(q)?.let { found = q to it } } } // not while it's being typed
    val theirs = found?.takeIf { it.first == q }?.second; val low = q.lowercase()
    val rows = if (q.isEmpty()) mine else theirs?.map { t -> mine.find { it.id == t.id } ?: t } ?: mine.filter { wordStarts(it.name.lowercase(), low) || wordStarts(it.preview.orEmpty().lowercase(), low) }
    for (t in rows) key(t.id) { Box(Modifier.opened((LocalBeside.current as? Route.Chat)?.id == t.id)) { ChatLine(t, store.asks(t), emptyList(), null, now, { open(Route.Chat(t.id)) }) { held = t } }; Between() }
    if (rows.isEmpty() && store.list != null && (q.isEmpty() || theirs != null)) {
        if (q.isEmpty()) Empty(tr("Ask or talk something over", "Спросить или обсудить"), tr("A question, an idea to think through, something small to get done, apart from your projects.", "Вопрос, мысль, которую надо обдумать, мелкое дело: отдельно от проектов."))
        else Empty(tr("Nothing found", "Ничего не нашлось"), null)
    }
    if (q.isEmpty() && older > 0) Row(Modifier.padding(horizontal = 16.dp, vertical = 18.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Sign(Glyph.Search, 14, Theme.faint)
        Text(tr("$older older, found by search", "Ещё " + many(older, "старая тема находится поиском", "старые темы находятся поиском", "старых тем находятся поиском")), style = ui(14, FontWeight.Medium, Theme.faint))
    }
    held?.let { t -> Menu({ held = null }) { leave ->
        if (!DESK) Text(t.name, Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(19, FontWeight.SemiBold), maxLines = 2, overflow = TextOverflow.Ellipsis)
        Choice(Glyph.Pencil, tr("Rename", "Переименовать")) { leave { naming = t } }
        if (store.keepsSecrets) Choice(Glyph.Key, tr("Secrets", "Секреты")) { leave { open(Route.Secrets(t.project)) } }
        Choice(Glyph.Trash, tr("Delete", "Удалить"), Theme.red) { leave { deleting = t } }
    } }
    naming?.let { t -> Rename(t.name) { to -> naming = null; if (to != null) store.retitle(t.id, to) } }
    deleting?.let { t -> Ask(tr("Delete “${t.name}”?", "Удалить «${t.name}»?"), tr("The topic leaves the list. If files were made in it, they go to the computer's Trash.", "Тема уйдёт из списка. Если в ней появились файлы, они отправятся в Корзину компьютера."), tr("Delete", "Удалить"), true) { yes ->
        deleting = null
        if (yes) { store.deleteTopic(t.id); found = found?.let { (of, all) -> of to all.filter { it.id != t.id } } }
    } }
}

// Under the list

/** Search and New; a tap on search widens it into the field, over the keyboard, and New gives way to a button that closes it. */
@Composable private fun SearchBar(query: TextFieldState, searching: Boolean, find: Boolean, topics: Boolean, modifier: Modifier, search: () -> Unit, close: () -> Unit, first: () -> Unit, new: () -> Unit) = Bounded {
    val prompt = if (topics) tr("Find a topic", "Найти тему") else tr("Find or name a project", "Найти или назвать проект")
    Row(modifier.fillMaxWidth().background(Brush.verticalGradient(listOf(Theme.ground.copy(alpha = 0f), Theme.ground.copy(alpha = 0.95f)))).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Bottom)).padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 10.dp),
        Arrangement.spacedBy(12.dp, Alignment.CenterHorizontally), Alignment.CenterVertically) {
        val round = Modifier.clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape)
        if (searching) {
            val focus = remember { FocusRequester() }
            LaunchedEffect(Unit) { focus.requestFocus() }
            BasicTextField(query, Modifier.weight(1f).widthIn(max = 560.dp).focusRequester(focus).semantics { contentDescription = prompt }, lineLimits = TextFieldLineLimits.SingleLine, textStyle = ui(17, color = Theme.text), cursorBrush = SolidColor(Theme.accent),
                keyboardOptions = KeyboardOptions(KeyboardCapitalization.None, autoCorrectEnabled = false, imeAction = ImeAction.Search), onKeyboardAction = { if (DESK) first() else it() }, decorator = { field ->
                    Row(round.heightIn(min = 52.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
                        Sign(Glyph.Search, 17, Theme.muted)
                        Box(Modifier.weight(1f)) { if (query.text.isEmpty()) Text(prompt, style = ui(17, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis); field() }
                    }
                })
            Box(round) { IconPress(Glyph.Cross, tr("Close search", "Закрыть поиск"), Theme.text, 17, close) }
        } else {
            if (find) Box(round.padding(2.dp)) { IconPress(Glyph.Search, tr("Search", "Поиск"), Theme.text, 18, search) }
            Row(Modifier.clip(CircleShape).background(Theme.aurora).clickable(role = Role.Button, onClick = new).heightIn(min = 52.dp).padding(horizontal = 22.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
                Sign(Glyph.Plus, 16, Theme.ground)
                Text(if (topics) tr("New topic", "Новая тема") else tr("New project", "Новый проект"), style = ui(17, FontWeight.SemiBold, Theme.ground), maxLines = 1, softWrap = false, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}
