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
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleStartEffect

/** The chat that's on the page; null where one is only read (DemoActivity). */
val LocalOpenChat = staticCompositionLocalOf<OpenChat?> { null }

/** A chat: its name, what was said, the field. */
@Composable fun ChatPage(store: Store, id: String, back: () -> Unit, go: (Route) -> Unit) {
    val chat = remember(store, id) { store.chat(id) }; val context = LocalContext.current; val projects = store.projects
    DisposableEffect(chat) { store.enter(chat); onDispose { store.leave(chat) } }
    LifecycleStartEffect(chat) { chat.front = true; onStopOrDispose { chat.front = false } }
    remember(projects) { Known.projects(projects.orEmpty().map { it.name }) }
    var later by rememberSaveable { mutableStateOf(false) }; var choosing by rememberSaveable { mutableStateOf(false) }
    val message = listOf(tr("Message", "Сообщение")); val queue = listOf(tr("Queue a message", "Сообщение в очередь"), tr("Queue", "В очередь"))
    val taps = remember(chat, go) { Taps(
        link = { _, l -> when (l) {
            is Link.Web -> context.web(l.url)
            is Link.Task -> store.list?.tasks?.rows?.firstOrNull { it.key == l.key }.let { t -> if (t != null) go(Route.Task(t.chat, t.id)) else later = true }
            is Link.Project -> store.projects?.firstOrNull { it.name == l.name }.let { p -> if (p != null) go(p.chat?.let { Route.Chat(it) } ?: Route.Draft(p.name)) else later = true }
            is Link.Site, is Link.File -> later = true
        } },
        task = { go(Route.Task(id, it.id)) }, chat = { go(Route.Chat(it)) }, reply = chat::reply, drop = chat::putAway, answer = chat::answer, entry = { go(Route.Inbox) }, earlier = chat::earlier) }

    Written({ ChatBar(store, chat, back) }, { Composer(chat.field, if (chat.model.state.works) queue else message, chat::send, if (chat.model.state.works) chat::stop else null, model = if (chat.model.loaded) faceOf(store, chat) { choosing = true } else null) }) { room ->
        val why = chat.refused; val trouble = (store.connection as? Connection.Offline)?.trouble
        if (!chat.model.loaded && chat.model.boxes.isEmpty() && (why != null || trouble != null)) Box(Modifier.fillMaxSize().padding(room).verticalScroll(rememberScrollState()).padding(16.dp), Alignment.Center) {
            if (why != null) Text(why, style = quiet(16)) else trouble?.let { Note(it.title(store.computer.name), it.advice) }
        } else CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides chat, LocalOpenChat provides chat) { ChatLines(chat.model, room = room) }
    }
    if (choosing) ModelPanel(store, chat.pick, true, { SwitchAsk.of(chat.model, it, store.models, store.list?.switched ?: Switched()) }, { choosing = false }, chat::setModel)
    if (later) Said(tr("Not on Android yet", "На Android пока нет"), tr("This can't be opened in the app for Android yet. On an iPhone, an iPad or a Mac it can.", "В приложении для Android это пока не открыть. На айфоне, айпаде и Маке можно.")) { later = false }
}

/** What answers in this chat, for its composer. */
private fun faceOf(store: Store, chat: OpenChat, press: () -> Unit): ModelFace {
    val p = chat.pick; val m = store.models
    return ModelFace(m.label(p.model, chat.model.meta.modelId.takeIf { chat.comingModel == null || p.model == chat.model.meta.model.orEmpty() }), m.level(p)?.let(ModelInfo::effortName), chat.comingModel != null, press)
}

/** A page with a field below that goes up with the keyboard. What's between lies under both, `room` says how far. */
@Composable private fun Written(top: @Composable () -> Unit, bottom: @Composable () -> Unit, content: @Composable (room: PaddingValues) -> Unit) =
    Scaffold(Modifier.background(Theme.ground).imePadding().windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal)), top, bottom, containerColor = Theme.ground, contentWindowInsets = WindowInsets(0), content = content)

/** The name in a capsule, and under it the agent and how large its context is; while there's no connection, that. */
@Composable private fun ChatBar(store: Store, chat: OpenChat, back: () -> Unit) = Bounded {
    val m = chat.model.meta; val name = if (chat.model.loaded) m.name else store.list?.row(chat.id)?.name ?: tr("Chat", "Чат")
    Bar(back) {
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

@Composable private fun Bar(back: () -> Unit, title: (@Composable () -> Unit)?) = Box(Modifier.fillMaxWidth().windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Top)).padding(horizontal = 8.dp, vertical = 4.dp)) {
    Box(Modifier.align(Alignment.CenterStart).clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape)) { IconPress(Glyph.Left, tr("Back", "Назад"), Theme.text, press = back) }
    if (title != null) Column(Modifier.align(Alignment.Center).padding(horizontal = 56.dp).clip(CircleShape).background(Theme.surface).border(1.dp, Theme.line, CircleShape).heightIn(min = 48.dp).padding(horizontal = 18.dp, vertical = 4.dp), Arrangement.Center, Alignment.CenterHorizontally) { title() }
}

/** Only what a browser, the mail or the phone is for: an agent's words may hold any address. */
private fun Context.web(url: String) {
    val u = Uri.parse(url)
    if (u.scheme?.lowercase() in listOf("http", "https", "mailto", "tel")) try { startActivity(Intent(Intent.ACTION_VIEW, u)) } catch (_: ActivityNotFoundException) {}
}

/** Under a message that didn't go: once more, or away with it. */
@Composable fun NotSent(item: Item) {
    val chat = LocalOpenChat.current?.takeIf { it.canSendAgain(item) } ?: return; var asking by rememberSaveable { mutableStateOf(false) }
    @Composable fun One(words: String, main: Boolean, does: () -> Unit) = Box(Modifier.clip(CircleShape).background(Theme.raised).clickable(role = Role.Button, onClick = does).heightIn(min = 44.dp).padding(horizontal = 16.dp, vertical = 8.dp), Alignment.Center) { Text(words, style = ui(14, FontWeight.Medium, if (main) Theme.link else Theme.muted)) }
    val lost = remember(item) { chat.lost(item) }
    if (lost != null) Text(lost, style = ui(13, color = Theme.muted).airy())
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        if (chat.isHere(item)) One(tr("Remove", "Убрать"), false) { asking = true }
        if (lost != null) One(tr("Back to the field", "Вернуть в поле"), true) { chat.toField(item) } else One(tr("Send again", "Отправить ещё раз"), true) { chat.sendAgain(item) }
    }
    if (asking) Ask(tr("Remove this message?", "Убрать это сообщение?"), tr("It wasn't sent, and it's only on this device.", "Оно не отправлено и есть только на этом устройстве."), tr("Remove", "Убрать"), true) { yes -> asking = false; if (yes) chat.remove(item) }
}

/** A chat before its first message: say what you want, and it starts (DraftChatView). */
@Composable fun BeginPage(store: Store, what: Route, back: () -> Unit, begun: (String) -> Unit) {
    val b = remember(store, what) { store.beginning(what) }; val made = b.made
    LaunchedEffect(made) { if (made != null) begun(made) }
    val project = (what as? Route.Draft)?.project.orEmpty(); val info = store.projects?.firstOrNull { it.name == project }
    val agent = (b.field.pick?.let { Engine.running(it.model) } ?: Engine.of(store.list?.start?.engine) ?: Engine.Claude).title; var choosing by rememberSaveable { mutableStateOf(false) }
    val face = store.models.let { m -> ModelFace(m.label(b.pick.model), m.level(b.pick)?.let(ModelInfo::effortName)) { choosing = true } }
    if (choosing) ModelPanel(store, b.pick, false, { null }, { choosing = false }, b.field::choose)
    Written({ Bar(back, null) }, { Composer(b.field, listOf(tr("Message", "Сообщение")), b::send, sending = b.sending, focused = project.isNotEmpty(), model = face) }) { room ->
        Box(Modifier.fillMaxSize().padding(room).verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp), Alignment.Center) {
            Column(readable.fillMaxWidth(), Arrangement.spacedBy(10.dp)) {
                Beacon(if (b.sending) Beacon.Working else Beacon.Idle, 12.dp)
                Text(when { what == Route.GeneralDraft -> General.name; what == Route.NewTopic -> tr("New topic", "Новая тема"); project.isEmpty() -> tr("New project", "Новый проект"); else -> project }, Modifier.semantics { heading() }, style = ui(30, FontWeight.Bold))
                if (what == Route.GeneralDraft) Text(General.over, style = ui(16, FontWeight.Medium, Theme.violet))
                Text(when {
                    what == Route.GeneralDraft -> tr("Ask what's going on and what waits for you, give work to any project or to several at once, talk over an idea. $agent here sees the tasks of all projects, hands work out and sees it through.", "Спросите, что сейчас идёт и что ждёт вас, дайте дело любому проекту или сразу нескольким, обсудите идею. $agent здесь видит задачи всех проектов, раздаёт работу и доводит её до конца.")
                    what == Route.NewTopic -> tr("A question, an idea to think through, something small to get done, apart from your projects.", "Вопрос, мысль, которую надо обдумать, мелкое дело: отдельно от проектов.")
                    project.isEmpty() -> tr("Something to build, research or try. It gets a folder of its own, named from your first message; you can rename it later.", "Что-то сделать, исследовать или попробовать. Получит свою папку с именем по первому сообщению, потом его можно поменять.")
                    (what as? Route.Draft)?.create == true -> tr("A new folder in your projects. Tell $agent what to build in it.", "Новая папка среди ваших проектов. Скажите $agent, что в ней сделать.")
                    else -> info?.about?.ifEmpty { null } ?: tr("What should $agent do here?", "Что здесь сделать $agent?")
                }, style = quiet(16))
                b.error?.let { Text(it, style = ui(14, color = Theme.red).airy()) }
            }
        }
    }
}
