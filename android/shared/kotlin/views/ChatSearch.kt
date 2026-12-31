package ai.semenov.hegemon

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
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
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.contextmenu.builder.item
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.serialization.json.put

// Search in one chat (docs/chat-ui.md, Search in a chat; ChatSearch.swift). What's found opens on a page of its own, a piece of the conversation.

/** Words to mark in the texts below: what a search has found. */
val LocalSearch = compositionLocalOf<SearchWords?> { null }
fun AnnotatedString.marked(w: SearchWords?, light: Float = 0.45f): AnnotatedString {
    val places = w?.places(text)?.ifEmpty { null } ?: return this
    return buildAnnotatedString { append(this@marked); for (p in places) addStyle(SpanStyle(background = Theme.violet.copy(alpha = light)), p.first, p.last + 1) }
}

@Composable fun ChatSearchPage(store: Store, r: Route.Search, back: () -> Unit, go: (Route) -> Unit) {
    val chat = watched(store, r.chat); val s = remember(store, r) { store.fetched.searching(r.chat) }; val query = rememberTextFieldState(); val q = query.text.toString().trim(); var again by remember { mutableIntStateOf(0) }
    val focus = remember { FocusRequester() }; val keys = LocalFocusManager.current; var begun by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(Unit) { if (!begun) { begun = true; focus.requestFocus() } }
    LaunchedEffect(q, again) { s.find(q) }
    val list = rememberLazyListState(); LaunchedEffect(list) { snapshotFlow { list.isScrollInProgress }.collect { if (it) keys.clearFocus() } }
    Frame(tr("Search in the chat", "Поиск по чату"), back) {
        Box(Modifier.focusRequester(focus)) { SearchField(query, tr("Words from any message", "Слова из любого сообщения")) }
        Listed(list) { side -> LazyColumn(Modifier.fillMaxSize().imePadding(), list, PaddingValues(side + 16.dp, 4.dp, side + 16.dp, 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            val why = s.problem; val found = s.found
            if (why != null) item(" why") { Again(why) { again++ } }
            else if (found != null) {
                if (found.isEmpty()) item(" none") { Box(Modifier.fillMaxWidth().padding(top = 40.dp), Alignment.Center) { Text(tr("Nothing found", "Ничего не нашлось"), style = quiet(15)) } }
                items(found, { it.id }) { m -> FoundRow(m, chat.model.meta, s.words) { keys.clearFocus(); go(Route.Found(r.chat, m.id, m.at ?: 0, s.words.words.joinToString(" "))) } }
                if (s.next.isNotEmpty()) item(" more") { Box(Modifier.fillMaxWidth().height(50.dp), Alignment.Center) { Beacon(Beacon.Working) }; LaunchedEffect(s.next) { s.more() } }
            } else if (q.isNotEmpty()) item(" wait") { Box(Modifier.fillMaxWidth().padding(top = 40.dp), Alignment.Center) { Beacon(Beacon.Working) } }
        } }
    }
}

@Composable private fun Again(why: String, does: () -> Unit) = Column(Modifier.fillMaxWidth().padding(top = 40.dp), Arrangement.spacedBy(4.dp), Alignment.CenterHorizontally) {
    Text(why, style = quiet(15), textAlign = TextAlign.Center)
    Box(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = does).heightIn(min = 48.dp).padding(horizontal = 16.dp), Alignment.Center) { Text(tr("Try again", "Попробовать снова"), style = ui(15, FontWeight.Medium, Theme.link)) }
}

@Composable private fun FoundRow(m: FoundMessage, chat: ChatMeta, words: SearchWords, open: () -> Unit) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).clickable(onClick = open).padding(14.dp), Arrangement.spacedBy(5.dp)) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(m.who(chat), Modifier.weight(1f), style = ui(13.5, FontWeight.SemiBold, if (m.mine) Theme.text else Theme.violet), maxLines = 1, overflow = TextOverflow.Ellipsis)
        m.at?.let { Text(Times.moment(it), style = ui(12.5, color = Theme.faint).figures, maxLines = 1) }
    }
    Text(remember(m, words) { val s = Markdown.plain(m.found); buildAnnotatedString { append(AnnotatedString(s).marked(words, 0.35f)); for (p in words.places(s)) addStyle(SpanStyle(Theme.text), p.first, p.last + 1) } }, style = ui(15, color = Theme.muted).airy(), maxLines = 4, overflow = TextOverflow.Ellipsis)
}

/** The conversation around a found message. It comes to the message's beginning, or, if the words are far down in a long one, to them. */
@Composable fun FoundPage(store: Store, r: Route.Found, back: () -> Unit, go: (Route) -> Unit) {
    val chat = watched(store, r.chat); val p = remember(store, r) { ChatPiece(store, chat) }; val list = rememberLazyListState(); val words = remember(r) { SearchWords(r.words) }
    var landed by remember { mutableStateOf(false) }; var lit by remember { mutableStateOf(true) }; var again by remember { mutableIntStateOf(0) }; val density = LocalDensity.current
    // The found one may stand in another's row: that has its place
    fun place(): String? { val all = p.feed.lines.mapNotNull { it.item?.id }.toSet(); val at = p.model.boxes.indexOfFirst { it.id == r.item }; return if (r.item in all) r.item else if (at < 0) null else p.model.boxes.take(at).lastOrNull { it.id in all }?.id }
    val target = remember(p.model.boxes.size) { place() }
    fun lines() = p.feed.lines.filter { it !is Line.Earlier && it !is Line.End }
    val first = if (p.model.earlier > 0) 1 else 0
    LaunchedEffect(again) {
        if (!p.model.loaded) p.load(r.item)
        if (!p.model.loaded || landed) return@LaunchedEffect
        val target = place(); val all = lines(); val at = all.indexOfFirst { it.item?.id == target } // the one above is from before it was loaded
        if (at >= 0) {
            val up = with(density) { 40.dp.roundToPx() }; list.scrollToItem(at + first, -up)
            val piece = all.indexOfFirst { it is Line.Piece && it.item?.id == target && words.places(it.box.parts.getOrNull(it.n)?.block?.let(Markdown::plain).orEmpty()).isNotEmpty() }
            if (piece > at) { withFrameNanos {}; val high = list.layoutInfo.viewportSize.height; val y = list.layoutInfo.visibleItemsInfo.firstOrNull { it.index == piece + first }?.offset; if (y == null || y > high * 0.6f) list.scrollToItem(piece + first, -(high * 0.35f).toInt()) }
        }
        landed = true; delay(1_400); lit = false
    }
    val seen by animateFloatAsState(if (landed) 1f else 0f, tween(150)); val light by animateFloatAsState(if (lit) 0.13f else 0f, tween(600))
    val link = links(store, go, r.chat); val taps = remember(chat, go, link) { Taps(link, task = { go(Route.Task(r.chat, it.id, it.key)) }, chat = { go(Route.Chat(it)) }, entry = { go(Route.Waiting(InboxEntry.id(r.chat, it))) }) }
    var menu by rememberSaveable { mutableStateOf<String?>(null) }; var select by rememberSaveable { mutableStateOf<String?>(null) }; val context = LocalShell.current
    Frame(if (r.at > 0) Times.dated(r.at) else tr("Search in the chat", "Поиск по чату"), back) { Box(Modifier.weight(1f).fillMaxWidth(), Alignment.Center) {
        val why = p.problem
        if (!p.model.loaded) { if (why != null) Again(why) { again++ } else Beacon(Beacon.Working) }
        else CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides chat) {
            Marks { LazyColumn(Modifier.fillMaxSize().graphicsLayer { alpha = seen }, list, PaddingValues(16.dp, 12.dp, 16.dp, 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), horizontalAlignment = Alignment.CenterHorizontally) {
                val all = lines()
                if (first > 0) item(" before") { MoreButton(tr("Show earlier", "Показать раньше"), p.fetching == true, Modifier.padding(bottom = 20.dp)) { p.more(true) { put ->
                    val was = list.layoutInfo.visibleItemsInfo; put()
                    val now = lines().withIndex().associate { (i, l) -> l.key to i }; val shift = if (p.model.earlier > 0) 1 else 0
                    was.firstOrNull { it.key in now && !it.key.toString().startsWith(" ") }?.let { list.requestScrollToItem(now.getValue(it.key as String) + shift, -it.offset) }
                } } }
                items(all, { it.key }, { if (it is Line.Whole) it.item!!.kind else it::class }) { l ->
                    val found = target != null && l.item?.id == target
                    CompositionLocalProvider(LocalSearch provides if (found) words else null) {
                        Box(readable.fillMaxWidth().then(if (found) Modifier.drawBehind { drawRoundRect(Theme.violet.copy(alpha = light), Offset(-8.dp.toPx(), 0f), Size(size.width + 16.dp.toPx(), size.height + 1), CornerRadius(4.dp.toPx())) } else Modifier)) { LineView(l, p.model, { menu = it }) {} }
                    }
                }
                if (p.model.later > 0) item(" after") { MoreButton(tr("Show later", "Показать дальше"), p.fetching == false, Modifier.padding(top = 20.dp)) { p.more(false) {} } }
            } }
            Scrolls(list)
        }
    } }
    // As in the chat; a reply goes to the chat's own field
    fun box(id: String?) = p.model.boxes.firstOrNull { it.id == id }
    box(menu)?.let { b -> MessageMenu({ select = b.id }, { context.copy(p.model.said(b)) }) { menu = null } }
    box(select)?.let { b -> CompositionLocalProvider(LocalReply provides { q -> chat.field.quote(q); go(Route.Chat(r.chat)) }) { SelectSheet(p.model.said(b)) { select = null } } }
}

@Composable private fun MoreButton(words: String, busy: Boolean, modifier: Modifier, does: () -> Unit) = Box(modifier.clip(CircleShape).background(Theme.surface).clickable(!busy, role = Role.Button, onClick = does).heightIn(min = 44.dp).padding(horizontal = 16.dp), Alignment.Center) {
    Text(words, style = ui(14, FontWeight.Medium, if (busy) Color.Transparent else Theme.muted)); if (busy) Beacon(Beacon.Working, 6.dp)
}
