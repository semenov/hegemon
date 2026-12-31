package ai.semenov.hegemon

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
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
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleStartEffect
import javax.crypto.Mac
import kotlin.math.min
import kotlinx.coroutines.flow.first

/** The chat that's on the page; null where one is only read (DemoActivity). */
val LocalOpenChat = staticCompositionLocalOf<OpenChat?> { null }

/** A chat: its name, what was said, the field. */
@Composable fun ChatPage(store: Store, r: Route.Chat, back: () -> Unit, go: (Route) -> Unit) {
    val id = r.id; val chat = watched(store, id); val projects = store.projects
    LifecycleStartEffect(chat) { chat.front = true; onStopOrDispose { chat.front = false } }
    remember(projects) { Known.projects(projects.orEmpty().map { it.name }) }
    var choosing by rememberSaveable { mutableStateOf(false) }
    val message = listOf(tr("Message", "Сообщение")); val queue = listOf(tr("Queue a message", "Сообщение в очередь"), tr("Queue", "В очередь"))
    val link = links(store, go, id)
    val taps = remember(chat, go, link) { Taps(link,
        task = { go(Route.Task(id, it.id, it.key)) }, chat = { go(Route.Chat(it)) }, reply = chat::reply, drop = chat::putAway, answer = chat::answer, entry = { go(Route.Waiting(InboxEntry.id(id, it))) }, about = { i -> store.inbox.firstOrNull { it.chat == id && it.item == i.id && it.closed == null } }, earlier = chat::earlier) }

    var door by rememberSaveable { mutableStateOf<String?>(null) }; val doer = chat.model.meta.agent; val out = chat.model.loaded && !chat.model.state.works && store.cannotWork(doer)
    // Signed in, here or in a terminal: what broke off for want of it goes on, as the card has said
    var wasOut by rememberSaveable { mutableStateOf(false) }; val ready = store.agent(doer)?.ready == true
    LaunchedEffect(out, ready) { if (out) wasOut = true else if (wasOut && ready) { wasOut = false; if (chat.model.brokeOffSignedOut) chat.goOn() } }
    Door(store, door) { door = it }

    Written({ ChatBar(store, chat, back) { go(Route.Search(id)) } }, { Under(store, chat, go); if (out) NoAgentCard(store, doer, chat.model.brokeOffSignedOut, { door = it }, { go(Route.Usage) }) { chat.Moves() } else Composer(chat.field, if (chat.model.state.works) queue else message, chat::send, if (chat.model.state.works) chat::stop else null, focused = r.write, model = if (chat.model.loaded) faceOf(store, chat) { choosing = true } else null) }) { room ->
        val why = chat.refused; val trouble = (store.connection as? Connection.Offline)?.trouble
        if (!chat.model.loaded && chat.model.boxes.isEmpty() && (why != null || trouble != null)) Box(Modifier.fillMaxSize().padding(room).verticalScroll(rememberScrollState()).padding(16.dp), Alignment.Center) {
            if (why != null) Text(why, style = quiet(16)) else trouble?.let { Note(it.title(store.computer.name), it.advice) }
        } else CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides chat, LocalOpenChat provides chat, LocalReply provides chat.field::quote) { ChatLines(chat.model, room = room, at = r.at) }
    }
    if (choosing) ModelPanel(store, chat.pick, true, { SwitchAsk.of(chat.model, it, store.models, store.list?.switched ?: Switched()) }, { choosing = false }, set = chat::setModel)
}

/** The agents that can take this chat over, a tap each. */
@Composable fun OpenChat.Moves() { val list = store.list ?: return; ContinueOn(list.moves(model.meta.agent), question = { SwitchAsk.of(model, ModelPick(it.model), store.models, list.switched, false) }) { setModel(ModelPick(it.model)) } }

/** Over the field: what of this chat waits for the person, and its tasks (TasksLine in TaskList.swift). The chat over all the projects counts everybody's; a topic has neither. */
@Composable private fun Under(store: Store, chat: OpenChat, go: (Route) -> Unit) {
    val general = store.list?.general?.id == chat.id
    if (!general && store.list?.chats?.rows.orEmpty().none { it.id == chat.id }) return
    val asks = store.waiting.count { general || it.chat == chat.id }
    val tasks = if (general) store.list?.tasks?.rows.orEmpty().filter { it.done == null } else chat.model.todos.rows
    val large = LocalDensity.current.fontScale > 1.3f // three with their words don't fit then: the sign and the number stay
    @Composable fun Pill(glyph: Glyph, color: Color, words: String, n: Int?, said: String? = null, open: () -> Unit) = Box(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = open).heightIn(min = 48.dp).padding(vertical = 5.dp).semantics(true) { if (said != null) contentDescription = said }, Alignment.Center) {
        Row(Modifier.clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape).heightIn(min = 36.dp).padding(start = 14.dp, end = 15.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
            Sign(glyph, 13.5, color); if (words.isNotEmpty()) Text(words, style = ui(14, FontWeight.Medium).figures, maxLines = 1); if (n != null) Text("$n", style = ui(14, FontWeight.Bold, Theme.attention).figures)
        }
    }
    Bounded { Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp), Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally)) { Row(readable.fillMaxWidth(), Arrangement.spacedBy(8.dp, Alignment.End)) {
        val project = chat.model.meta.project
        if (!general && store.showsFiles && project.isNotEmpty()) { Pill(Glyph.Folder, Theme.violet, if (asks == 0) tr("Files", "Файлы") else "", null, tr("Files", "Файлы")) { go(Route.Files(project)) }; Spacer(Modifier.weight(1f)) }
        if (asks > 0) Pill(Glyph.Ask, Theme.attention, if (large) "" else tr("Questions", "Вопросы"), asks, tr("Questions", "Вопросы") + " $asks") { go(if (general) Route.Inbox else Route.Questions(chat.id)) }
        val n = tasks.size
        val words = if (n == 0) tr("Tasks", "Задачи") else tr(if (n == 1) "1 task" else "$n tasks", many(n, "задача", "задачи", "задач"))
        Pill(Glyph.Checklist, if (tasks.any { it.status == Stage.NeedsYou }) Theme.attention else if (tasks.any { it.status == Stage.Running }) Theme.accent else Theme.violet,
            if (large && asks > 0 && n > 0) "$n" else words, null, words) { go(if (general) Route.Tasks() else Route.ProjectTasks(chat.id)) }
    } } }
}

/** A task's talk with its agent, live while it's at it, only to read; to write to it, there's the task's page (TaskSession.swift). */
@Composable fun SessionPage(store: Store, r: Route.Session, back: () -> Unit, go: (Route) -> Unit) {
    val chat = watched(store, r.room); val all = store.list?.tasks?.rows.orEmpty(); val task = store.opened(r.chat)?.model?.task(r.task) ?: all.firstOrNull { it.id == r.task } ?: store.fetched.task(r.chat, r.task).found
    val link = links(store, go, r.chat, r.task, r.room); val taps = remember(chat, go, link) { Taps(link, task = { go(Route.Task(r.chat, it.id, it.key)) }, chat = { go(Route.Chat(it)) }, earlier = chat::earlier) }
    Written({ Bounded { TopBar(back) {
        Text(task?.let { plainLine(it.name) } ?: tr("Task's chat", "Чат задачи"), Modifier.semantics { heading() }, style = ui(15, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
        if (task != null) Row(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(task.stateName + (task.together(all) - 1).let { if (it > 0) tr(" +$it more", " + ещё $it") else "" }, Modifier.weight(1f, false), style = ui(11.5, FontWeight.Medium, task.standing.color), maxLines = 1, overflow = TextOverflow.Ellipsis)
            task.key?.let { TaskNumber(it, 11.5) }
        }
    } } }, { if (task != null && task.status != Stage.Cancelled) Below(Glyph.Bubble, tr("Write to ${task.agent}", "Написать ${task.agent}")) { go(Route.Task(r.chat, r.task, task.key)) } }) { room ->
        val why = chat.refused
        // Its field is on the task's page, which opens
        val reply: ((Quote) -> Unit)? = if (task == null || task.status == Stage.Cancelled) null else ({ q -> store.fetched.task(r.chat, r.task).field.quote(q); go(Route.Task(r.chat, r.task, task.key)) })
        if (!chat.model.loaded && why != null) Box(Modifier.fillMaxSize().padding(room).padding(16.dp), Alignment.Center) { Text(why, style = quiet(16)) }
        else CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides chat, LocalReply provides reply) { ChatLines(chat.model, room = room) }
    }
}

/** The one thing to do on a page, where other pages have the field. */
@Composable fun Below(glyph: Glyph, words: String, press: () -> Unit) = Box(Modifier.fillMaxWidth().background(Brush.verticalGradient(0f to Color.Transparent, 0.4f to Theme.ground)).navigationBarsPadding().padding(vertical = 10.dp), Alignment.Center) {
    Row(Modifier.clip(CircleShape).background(Theme.raised).border(1.dp, Theme.line, CircleShape).clickable(role = Role.Button, onClick = press).heightIn(min = 48.dp).padding(horizontal = 20.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Sign(glyph, 15, Theme.violet); Text(words, style = ui(16, FontWeight.Medium))
    }
}

/** What answers in this chat, for its composer. */
private fun faceOf(store: Store, chat: OpenChat, press: () -> Unit): ModelFace {
    val p = chat.pick; val m = store.models
    return ModelFace(m.label(p.model, chat.model.meta.modelId.takeIf { chat.comingModel == null || p.model == chat.model.meta.model.orEmpty() }), m.level(p)?.let(ModelInfo::effortName), chat.comingModel != null, press)
}

/** A page with a field below that goes up with the keyboard. What's between lies under both, `room` says how far. */
@Composable fun Written(top: @Composable () -> Unit, bottom: @Composable () -> Unit, content: @Composable (room: PaddingValues) -> Unit) =
    Scaffold(Modifier.background(Theme.ground).imePadding().windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal)), top, { Column { bottom() } }, containerColor = Theme.ground, contentWindowInsets = WindowInsets(0), content = content)

/** The name in a capsule, and under it the agent and how large its context is; while there's no connection, that. */
@Composable private fun ChatBar(store: Store, chat: OpenChat, back: () -> Unit, search: () -> Unit) = Bounded {
    val m = chat.model.meta; val name = if (chat.model.loaded) m.name else store.list?.row(chat.id)?.name ?: tr("Chat", "Чат")
    TopBar(back, if (store.server?.can("chat_search") == true && chat.model.loaded) search else null) {
        Text(name, Modifier.semantics { heading() }, style = ui(15, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
        val off = store.connection
        if (off == Connection.Connecting) Text(tr("Connecting", "Подключение"), style = ui(11.5, FontWeight.Medium, Theme.muted), maxLines = 1)
        else if (off is Connection.Offline) Text(off.trouble.title(store.computer.name), style = ui(11.5, FontWeight.Medium, Theme.attention), maxLines = 1, overflow = TextOverflow.Ellipsis)
        else if (chat.model.loaded) Text(buildAnnotatedString {
            append(m.agent.title)
            m.contextTokens?.let { n -> append(" · "); withStyle(SpanStyle(if (n < 100_000) Theme.accent else if (n < 250_000) Theme.link else if (n < 500_000) Theme.yellow else Theme.red)) { append("${(n + 500) / 1000}k") } }
        }, style = ui(11.5, FontWeight.Medium, Theme.muted).figures, maxLines = 1)
    }
}

@Composable private fun TopBar(back: () -> Unit, search: (() -> Unit)? = null, title: (@Composable () -> Unit)?) = Box(Modifier.fillMaxWidth().windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Top)).padding(horizontal = 8.dp, vertical = 4.dp)) {
    Box(Modifier.align(Alignment.CenterStart).clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape)) { IconPress(Glyph.Left, tr("Back", "Назад"), Theme.text, press = back) }
    if (search != null) Box(Modifier.align(Alignment.CenterEnd).clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape)) { IconPress(Glyph.Search, tr("Search", "Поиск"), Theme.text, press = search) }
    if (title != null) Column(Modifier.align(Alignment.Center).padding(horizontal = 56.dp).clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape).heightIn(min = 48.dp).padding(horizontal = 18.dp, vertical = 4.dp), Arrangement.Center, Alignment.CenterHorizontally) { title() }
}

/** Only what a browser, the mail or the phone is for: an agent's words may hold any address. */
fun Context.web(url: String) {
    val u = Uri.parse(url)
    if (u.scheme?.lowercase() in listOf("http", "https", "mailto", "tel")) try { startActivity(Intent(Intent.ACTION_VIEW, u)) } catch (_: ActivityNotFoundException) {}
}

/** Under a message that didn't go: once more, or away with it. */
@Composable fun NotSent(item: Item) {
    val chat = LocalOpenChat.current?.takeIf { it.canSendAgain(item) || it.waits(item) } ?: return; var asking by rememberSaveable { mutableStateOf(false) }
    @Composable fun One(words: String, main: Boolean, does: () -> Unit) = Box(Modifier.clip(CircleShape).background(Theme.raised).clickable(role = Role.Button, onClick = does).heightIn(min = 44.dp).padding(horizontal = 16.dp, vertical = 8.dp), Alignment.Center) { Text(words, style = ui(14, FontWeight.Medium, if (main) Theme.link else Theme.muted)) }
    val lost = remember(item) { chat.lost(item) }
    if (lost != null) Text(lost, style = ui(13, color = Theme.muted).airy())
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        if (chat.isHere(item)) One(tr("Remove", "Убрать"), false) { asking = true }
        if (lost != null) One(tr("Back to the field", "Вернуть в поле"), true) { chat.toField(item) } else if (item.state == "failed") One(tr("Send again", "Отправить ещё раз"), true) { chat.sendAgain(item) }
    }
    if (asking) Ask(tr("Remove this message?", "Убрать это сообщение?"), tr("It wasn't sent, and it's only on this device.", "Оно не отправлено и есть только на этом устройстве."), tr("Remove", "Убрать"), true) { yes -> asking = false; if (yes) chat.remove(item) }
}

/** A chat before its first message: say what you want, and it starts (DraftChatView). */
@Composable fun BeginPage(store: Store, what: Route, back: () -> Unit, go: (Route) -> Unit, begun: (String) -> Unit) {
    val b = remember(store, what) { store.beginning(what) }; val made = b.made
    LaunchedEffect(made) { if (made != null) begun(made) }
    val project = (what as? Route.Draft)?.project.orEmpty(); val info = store.projects?.firstOrNull { it.name == project }
    val agent = (b.field.pick?.let { Engine.running(it.model) } ?: Engine.of(store.list?.start?.engine) ?: Engine.Claude).title; var choosing by rememberSaveable { mutableStateOf(false) }
    val face = store.models.let { m -> ModelFace(m.label(b.pick.model), m.level(b.pick)?.let(ModelInfo::effortName)) { choosing = true } }
    if (choosing) ModelPanel(store, b.pick, false, { null }, { choosing = false }, set = b.field::choose)
    var door by rememberSaveable { mutableStateOf<String?>(null) }; val doer = Engine.running(b.pick.model); Door(store, door) { door = it }
    Written({ TopBar(back, null, null) }, { if (store.cannotWork(doer)) NoAgentCard(store, doer, false, { door = it }, { go(Route.Usage) }) { ContinueOn(store.list?.moves(doer).orEmpty(), tr("Or begin with", "Или начать на")) { b.field.choose(ModelPick(it.model)) } }
        else Composer(b.field, listOf(tr("Message", "Сообщение")), b::send, sending = b.sending, focused = project.isNotEmpty(), model = face) }) { room ->
        Box(Modifier.fillMaxSize().padding(room).verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp), Alignment.Center) {
            Column(readable.fillMaxWidth(), Arrangement.spacedBy(10.dp)) {
                Beacon(if (b.sending) Beacon.Working else Beacon.Idle, 12.dp)
                Text(when { what == Route.GeneralDraft -> General.name; what == Route.NewTopic -> tr("New topic", "Новая тема"); project.isEmpty() -> tr("New project", "Новый проект"); else -> project }, Modifier.semantics { heading() }, style = ui(30, FontWeight.Bold))
                if (what == Route.GeneralDraft) Text(General.over, style = ui(16, FontWeight.Medium, Theme.violet))
                Text(when {
                    what == Route.GeneralDraft -> tr("Ask what's going on and what waits for you, give work to any project or to several at once, talk over an idea. $agent here sees the tasks of all projects, hands work out and sees it through.", "Спросите, что сейчас идёт и что ждёт вас, дайте дело любому проекту или сразу нескольким, обсудите идею. $agent здесь видит задачи всех проектов, раздаёт работу и доводит её до конца.")
                    what == Route.NewTopic -> tr("A question, an idea to think through, something small to get done, apart from your projects.", "Вопрос, мысль, которую надо обдумать, мелкое дело: отдельно от проектов.")
                    project.isEmpty() -> tr("Write what you want to build, research or try. The project gets its folder and its name from your first message.", "Напишите, что хотите сделать, исследовать или попробовать. Папку и название проект получит по первому сообщению.")
                    (what as? Route.Draft)?.create == true -> tr("A new folder in your projects. Tell $agent what to build in it.", "Новая папка среди ваших проектов. Скажите $agent, что в ней сделать.")
                    else -> info?.about?.ifEmpty { null } ?: tr("What should $agent do here?", "Что здесь сделать $agent?")
                }, style = quiet(16))
                b.error?.let { Text(it, style = ui(14, color = Theme.red).airy()) }
            }
        }
    }
}
