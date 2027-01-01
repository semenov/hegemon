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
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first

// What waits for the person (InboxView.swift, EntryPage.swift).

private val InboxEntry.endedGlyph get() = when (how) { "allowed", "answered", "read" -> Glyph.Check; "denied" -> Glyph.Hand; else -> Glyph.Minus }

/** From all the projects, or from one (`of`: its chat); then what has been closed, the latest first. */
@Composable fun InboxPage(store: Store, of: String?, back: () -> Unit, go: (Route) -> Unit) {
    val open = store.inbox.filter { it.closed == null && (of == null || it.chat == of) }; val (wait, read) = open.partition { it.waits }
    val closed = store.fetched.closed(of); val state = rememberLazyListState()
    // Not by what's open: an answer takes it off here before the computer has it, and Closed came without it
    LaunchedEffect(store.list?.closedAt, store.connection) { closed.fresh() }
    val past = closed.rows.filter { p -> open.none { it.id == p.id } }
    ListPage(if (of == null) tr("Inbox", "Входящие") else tr("Questions", "Вопросы"), back, state) {
        fun rows(title: String, color: Color, all: List<InboxEntry>) { if (all.isNotEmpty()) { item(" $title", "title") { ListTitle(title, color) }; items(all, { it.id }, { "row" }) { e -> EntryCard(e, of == null) { go(e.route) } } } }
        if (wait.isEmpty()) item(" none") { Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 30.dp), Arrangement.spacedBy(8.dp), Alignment.CenterHorizontally) {
            Sign(Glyph.Tray, 26, Theme.faint)
            Text(tr("Nothing waits for you", "Вас ничего не ждёт"), style = ui(17, FontWeight.SemiBold), textAlign = TextAlign.Center)
            Text(tr("Questions, requests for a permission and important news from all the projects come here.", "Сюда приходят вопросы, просьбы о разрешении и важные новости из всех проектов."), style = quiet(14), textAlign = TextAlign.Center)
        } }
        rows(tr("Waiting for you", "Ждут вас") + " · ${wait.size}", Theme.attention, wait)
        rows(tr("Important", "Важное") + " · ${read.size}", Theme.accent, read)
        rows(tr("Closed", "Закрытые"), Theme.muted, past)
        if (!closed.loaded) nothing(null, closed.problem, closed.problem == null)
        older(closed)
    }
}

@Composable private fun EntryCard(e: InboxEntry, named: Boolean, open: () -> Unit) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised.copy(alpha = if (e.closed == null) 1f else 0.55f)).clickable(role = Role.Button, onClick = open).padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(8.dp)) {
    val on = e.closed == null; val color = if (e.waits) Theme.attention else if (on) Theme.accent else Theme.muted
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Sign(if (on) e.glyph() else e.endedGlyph, 13, color, Modifier.padding(top = 2.dp))
        Text(if (on) e.needs else e.ended.orEmpty(), Modifier.weight(1f), style = ui(13, FontWeight.SemiBold, color), maxLines = 2, overflow = TextOverflow.Ellipsis)
        Text(Times.moment((e.closed ?: e.at).toLong()), style = ui(12.5, color = Theme.faint).figures)
    }
    Marked(remember(e.asks) { Markdown.plain(e.asks) }, ui(16, if (on) FontWeight.Medium else FontWeight.Normal, if (on) Theme.text else Theme.muted).airy(1.3f), max = if (on) 4 else 2)
    if (on) PictureThumbs(e.id, e.pictures)
    if (on) e.command?.ifEmpty { null }?.let { Text(it, Modifier.fillMaxWidth().clip(RoundedCornerShape(9.dp)).background(Theme.codeBg).padding(8.dp), style = code(12.5, color = Theme.codeText), maxLines = 2, overflow = TextOverflow.Ellipsis) }
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
        val about = e.title?.let(Markdown::plain) ?: e.by.words(e.project)
        Text(if (named) two(e.place, Theme.violet, " · $about", Theme.muted) else two("", Theme.muted, about, Theme.muted), Modifier.weight(1f), style = ui(13), maxLines = 1, overflow = TextOverflow.Ellipsis)
        if (e.busy) Beacon(Beacon.Working, 6.dp)
        if (e.comments > 0) { Sign(Glyph.Bubble, 12, Theme.muted); Text("${e.comments}", style = ui(13, color = Theme.muted)) }
    }
}

/** What an entry needs, said the same everywhere. */
@Composable private fun NeedBadge(e: InboxEntry) {
    val stands = e.closed == null || e.kind == "notice"; val color = if (e.waits) Theme.attention else Theme.muted
    Row(Modifier.clip(CircleShape).background(color.copy(alpha = 0.13f)).padding(horizontal = 9.dp, vertical = 4.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
        Sign(if (stands) e.glyph() else e.endedGlyph, 11.5, color)
        Text(if (e.kind == "notice") tr("Important", "Важное") else if (stands) e.needs else tr("Closed", "Закрыт"), style = ui(12.5, FontWeight.SemiBold, color))
    }
}

/** A question, a request for a permission or an important notice, whole, for somebody who has read nothing else, with its comments below. A task's is the task's own page. */
@Composable fun EntryPage(store: Store, id: String, back: () -> Unit, go: (Route) -> Unit) {
    val own = store.fetched.entry(id); val row = store.inbox.firstOrNull { it.id == id }; val e = own.entry; val whole = own.whole
    LaunchedEffect(id, row, store.connection) { own.load() }
    val comments = whole?.comments.orEmpty(); val rows = remember(comments) { Remark.rows(comments) }; val answering = own.answering(now(10_000))
    LaunchedEffect(answering) { while (answering) { delay(2_500); own.load() } } // the words come only whole
    LaunchedEffect(e?.id) { if (e != null && e.kind == "notice" && e.closed == null) store.seen(e) }
    val list = rememberLazyListState(); var menu by rememberSaveable { mutableStateOf(false) }; var said by rememberSaveable { mutableStateOf(false) }; val link = links(store, go, e?.chat)
    fun decide(does: () -> Unit) { back(); does() }
    val chat = remember(e?.chat) { ChatModel(e?.chat.orEmpty()) }; val pictures = remember(store, e?.chat) { store.chat(e?.chat.orEmpty()) }
    val taps = remember(store, go, link, e) { Taps(link, chat = { go(Route.Chat(it)) }, answer = { item, allow, answers -> if (e != null) {
        if (answers == null) decide { store.answer(e, item, allow) } else store.agreed(store.hears(e)) { decide { store.answer(e, item, allow, answers) } } // the page with what's typed stays till then
    } }) }
    val by = if (answering) e?.by else null; val last = comments.lastOrNull { it.isTalk }
    GoesToSaid(list, last, rows.size - 1 - rows.indexOfLast { it is Remark.One && it.c.id == last?.id } + after(by), said) { said = false }

    Written({ Column(Modifier.background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Top)).fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        PageBar("", back) { if (e != null && e.closed == null && e.kind == "question") IconPress(Glyph.Dots, tr("More", "Ещё"), Theme.text) { menu = true } }
    } }, { if (e != null && e.kind != "stopped" && e.kind != "signin" && e.item != null) Composer(own.field, listOf(tr("Write a comment", "Написать комментарий")), { said = true; own.say() }, sending = own.sending) }) { room -> CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides pictures, LocalItem provides e?.item.orEmpty()) {
        Box { Marks { LazyColumn(Modifier.fillMaxSize(), list, PaddingValues(20.dp, room.calculateTopPadding() + 4.dp, 20.dp, room.calculateBottomPadding() + 16.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            if (e == null) return@LazyColumn item(" wait") { Box(Modifier.fillMaxWidth().padding(top = 40.dp), Alignment.Center) { own.problem?.let { Text(it, style = quiet(15)) } ?: Waiting() } }
            item(" entry") { Column(readable.fillMaxWidth().padding(bottom = 10.dp), Arrangement.spacedBy(18.dp)) { Entry(e, whole?.item, chat, store, ::decide) { go(Route.Chat(e.chat, at = e.item)) } } }
            if (e.kind != "signin") comments(rows, e.project, null, null, by, e.waits)
        } }; Scrolls(list, room) }
    } }
    if (menu && e != null) Menu({ menu = false }) { leave -> Choice(Glyph.Cross, tr("Leave it unanswered", "Оставить без ответа")) { leave { decide { store.drop(e) } } } }
}

@Composable private fun Entry(e: InboxEntry, item: Item?, chat: ChatModel, store: Store, decide: (() -> Unit) -> Unit, toChat: () -> Unit) {
    @Composable fun Part(name: String, text: String?) { if (!text.isNullOrEmpty()) Column(verticalArrangement = Arrangement.spacedBy(5.dp)) { Text(name, Modifier.semantics { heading() }, style = ui(13.5, FontWeight.Medium, Theme.muted)); Selectable { Blocks(text) } } }
    val command = e.command?.ifEmpty { null }; val notice = e.kind == "notice"; val waits = e.closed == null && !notice
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Ends(end = { NeedBadge(e) }) { Text(e.place, style = ui(15, FontWeight.SemiBold, Theme.violet), maxLines = 1, overflow = TextOverflow.Ellipsis) }
        AuthorLine(e.by, e.project, e.at.toLong())
    }
    val card = e.brief?.card
    if (notice && card != null && e.item != null) GivenSecret(e.chat, e.item, card) else if (notice) { Asked(e.asks); SharedPictures(e.id, e.pictures) }
    // One asked without the parts: what its message says before the question
    Part(if (notice && card != null) tr("From the task", "Из задачи") else tr("What happened", "Что произошло"), e.brief?.happened?.ifEmpty { null }?.let(ServerText::show) ?: item?.takeIf { e.kind == "question" }?.let { remember(it) { Closing.of(it)?.takeIf { c -> c.question != null }?.rest?.let { t -> if (e.pictures.isEmpty()) t else QuestionPicture.without(t) } } })
    if (card == null) Part(tr("What is needed from you", "Что нужно от вас"), e.brief?.need) // the card says it
    if (waits && e.kind == "ask" && item?.tool == "AskUserQuestion") AskCard(item, chat)
    else if (!notice) Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Asked(e.asks)
        SharedPictures(e.id, if (waits) e.pictures.filter { it.reply.isEmpty() } else e.pictures)
        if (command != null) Output(command, 14, Theme.codeText)
        if (waits && card?.asks == true) KeyForm(remember(store, e.id) { store.gift(e.id, card.shared) }, card, e.project.isEmpty(), { store.hears(e) }) { decide {} }
        else if (waits) when (e.kind) {
            "ask" -> { val say = settled<Boolean>(item != null) { allow -> decide { store.answer(e, item!!, allow) } }
                Grid { Press(tr("Don't allow", "Не разрешать"), false, on = item != null) { say(false) }; Press(tr("Allow", "Разрешить"), true, on = item != null) { say(true) } } }
            "signin" -> { var door by rememberSaveable { mutableStateOf<String?>(null) }; Door(store, door, true) { door = it }; MainButton(tr("Sign in", "Войти")) { door = e.signin } }
            "stopped" -> MainButton(tr("Let the tasks go on", "Продолжить задачи")) { decide { store.goOn(e) } }
            else -> if (e.replies.isNotEmpty()) PictureReplies(e.id, e.pictures, e.replies, true, settled(e.id) { words -> decide { store.answer(e, words) } })
        }
    }
    Part(tr("What follows", "Что будет дальше"), e.brief?.then?.ifEmpty { null } ?: if (e.need == "allow" && waits && command != null) tr("If you allow it, the step runs once and the work goes on. If not, it doesn't run. Until you answer, it waits.",
        "Если разрешить, шаг выполнится один раз, и работа пойдёт дальше. Если нет, он не выполнится. Пока ответа нет, шаг ждёт.") else null)
    Part(tr("The agent's advice", "Совет агента"), e.brief?.advice)
    if (!notice) e.ended?.let { val color = if (e.how == "allowed" || e.how == "answered") Theme.accent else Theme.muted; Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) { Sign(e.endedGlyph, 14, color, Modifier.padding(top = 2.dp)); Text(it, style = ui(15, FontWeight.Medium, color).airy()) } }
    if (e.item != null) Row(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = toChat).heightIn(min = 48.dp).padding(end = 14.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
        Sign(Glyph.Bubble, 13, Theme.violet); Text(tr("Show it in the chat", "Показать в чате"), style = ui(14.5, FontWeight.Medium, Theme.violet)); Sign(Glyph.Right, 10.5, Theme.faint)
    }
}

