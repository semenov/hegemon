package ai.semenov.hegemon

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.spring
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.selection.DisableSelection
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.MotionDurationScale
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleStartEffect
import kotlin.math.PI
import kotlin.math.exp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.serialization.json.put

/**
 * Going along with the chat's end (ChatEnd on the iPhone). It goes after a growing answer as a weight on a spring, so that lines coming in steps move the
 * chat evenly; whoever scrolls up is left there, and is taken along again once back near the end.
 */
class End(following: Boolean) {
    var on by mutableStateOf(following)
    /** It's this that scrolls now, not the person. */
    private var moving by mutableStateOf(false)

    /** From what's seen last to the end, in pixels; much if the end is further than what's laid out. */
    fun distance(list: LazyListState): Float {
        val i = list.layoutInfo; val last = i.visibleItemsInfo.lastOrNull() ?: return 0f
        val left = last.offset + last.size - (i.viewportEndOffset - i.afterContentPadding)
        return if (last.index < i.totalItemsCount - 1) maxOf(left, 0) + i.viewportSize.height * 0.7f else left.toFloat()
    }

    /** `near`: so close to the end, in pixels, whoever scrolled down to it wants to go along. */
    suspend fun go(list: LazyListState, near: Float) = coroutineScope {
        // Whoever scrolls: a finger, a wheel, a screen reader
        launch { snapshotFlow { list.isScrollInProgress && !moving }.collect { theirs ->
            if (theirs) on = false else if (!moving && !on && (!list.canScrollForward || list.lastScrolledForward && distance(list) < near)) on = true
        } }
        while (true) {
            snapshotFlow { on && !list.isScrollInProgress && distance(list) > 0.5f }.first { it }
            try { list.scroll {
                moving = true
                var v = 0f; var last = withFrameNanos { it }; val high = list.layoutInfo.viewportSize
                val still = currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f // the system's animations are off
                while (on) {
                    val now = withFrameNanos { it }; val dt = ((now - last) / 1e9f).coerceIn(0.001f, 0.05f); last = now
                    val d = distance(list); val size = list.layoutInfo.viewportSize
                    if (d <= 0.5f) { if (v < 20) break else v *= 0.8f; continue }
                    if (still || size != high) { scrollBy(d); v = 0f; continue } // the keyboard or a turned phone: the end stays where it was, at once
                    val (by, speed) = spring(d, v, dt)
                    v = speed; scrollBy(by)
                }
            } } catch (_: CancellationException) {
                // A finger came between: whose the scroll is now has to be heard first, or this would ask for it again and again
                currentCoroutineContext().ensureActive(); moving = false; withFrameNanos {}
            } finally { moving = false }
        }
    }

    companion object {
        /** Critically damped: it's there in some 0.7 s, without swinging over. */
        private const val W = (2 * PI / 0.7).toFloat()
        /** How far it goes in `dt` seconds with `left` still to go at the speed `v`, and its speed then; exact, whatever the time between frames. */
        internal fun spring(left: Float, v: Float, dt: Float): Pair<Float, Float> {
            val e = exp(-W * dt); val c = W * left - v; val then = (left + c * dt) * e
            return left - then to W * then - c * e
        }
        val Saver = Saver<End, Boolean>({ it.on }, { End(it) })
    }
}

/** A chat to read. `room`: what lies over it above and below (bars, the field). What taps do is in `LocalTaps`, pictures come from `LocalPictures`. */
@Composable fun ChatLines(chat: ChatModel, modifier: Modifier = Modifier, room: PaddingValues = PaddingValues(), at: String? = null) {
    LifecycleStartEffect(chat) { chat.seen = true; onStopOrDispose { chat.seen = false } }
    if (!chat.loaded && chat.boxes.isEmpty()) { Box(modifier.fillMaxSize(), Alignment.Center) { Beacon(Beacon.Working) }; return }
    val feed = remember(chat) { Feed(chat) }; val end = rememberSaveable(chat, saver = End.Saver) { End(true) }
    val list = rememberLazyListState(remember(feed) { feed.lines.lastIndex }); val near = with(LocalDensity.current) { 100.dp.toPx() }
    val context = LocalShell.current; val scope = rememberCoroutineScope()

    var shown by rememberSaveable(at) { mutableStateOf(at == null) }
    LaunchedEffect(chat, chat.loaded) { // what couldn't be sent is there before the rest
        if (end.on) list.scrollToItem(feed.lines.lastIndex) // also when the phone was turned meanwhile
        if (!shown && chat.loaded) {
            shown = true
            fun line() = feed.lines.indexOfFirst { it.item?.id == at }
            if (line() < 0 && chat.boxes.any { it.id == at }) feed.unfolded = true
            line().let { if (it >= 0) { end.on = false; list.scrollToItem(it) } }
        }
        end.go(list, near)
    }
    // What nobody waits for comes in below, and nothing moves for it; the person's own message goes on with the end
    LaunchedEffect(chat) { var had = chat.unasked; snapshotFlow { chat.unasked }.collect { if (it != had) { had = it; end.on = false } } }
    LaunchedEffect(chat) { snapshotFlow { chat.boxes.lastOrNull()?.id }.collect { if (it?.startsWith(LOCAL) == true) end.on = true } }
    LaunchedEffect(chat) {
        snapshotFlow { chat.writing }.collectLatest { on ->
            if (!on) return@collectLatest
            val pace = Pace(); val still = currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f
            while (chat.writing) withFrameNanos { now -> pace.step(now)?.let { chat.reveal(it.coerceAtMost(0.25), pace.fade && !still) } }
        }
    }

    OnKeys(listOf(Key.PageUp, Key.PageDown), bare = true) { key -> scope.launch { list.animateScrollBy(list.layoutInfo.viewportSize.height * if (key == Key.PageUp) -0.8f else 0.8f) } }
    var menu by rememberSaveable { mutableStateOf<String?>(null) }; var select by rememberSaveable { mutableStateOf<String?>(null) }
    val taps = LocalTaps.current
    val grows = remember(list) { { item: String, by: Int ->
        val first = list.firstVisibleItemIndex
        // Of a row whose top is above the screen only the end is seen: that stays
        if (!end.on && list.firstVisibleItemScrollOffset > 0 && feed.lines.getOrNull(first)?.item?.id == item) list.requestScrollToItem(first, maxOf(0, list.firstVisibleItemScrollOffset + by))
    } }
    Box(modifier.fillMaxSize()) {
        CompositionLocalProvider(LocalGrows provides grows) { Marks {
            LazyColumn(Modifier.fillMaxSize(), list, PaddingValues(16.dp, room.calculateTopPadding() + 12.dp, 16.dp, room.calculateBottomPadding() + 8.dp), verticalArrangement = Arrangement.Bottom, horizontalAlignment = Alignment.CenterHorizontally) {
                items(feed.lines, { it.key }, { if (it is Line.Whole) it.item!!.kind else it::class }) { line ->
                    Box(readable.fillMaxWidth()) { LineView(line, chat, { menu = it }) {
                        // What's read stays where it is as the earlier part comes in above it
                        val placing = { put: () -> Unit ->
                            // By the first row that's still there: the day above it may be said elsewhere now
                            val seen = list.layoutInfo.visibleItemsInfo
                            put(); feed.unfolded = true; end.on = false
                            val now = feed.lines.withIndex().associate { (i, l) -> l.key to i }
                            seen.firstOrNull { it.index > 0 && it.key in now }?.let { list.requestScrollToItem(now.getValue(it.key as String), -it.offset) }
                            Unit
                        }
                        if (!feed.unfolded && feed.lines.first().let { it is Line.Earlier && it.count > chat.earlier }) placing {} else taps.earlier(placing)
                    } }
                }
            }
        } }
        Scrolls(list, room)
        // What goes by under the clock doesn't mix with it
        Box(Modifier.fillMaxWidth().height(room.calculateTopPadding()).background(Brush.verticalGradient(0.6f to Theme.ground.copy(alpha = 0.92f), 1f to Color.Transparent)))
        ToEnd(chat, end, list, Modifier.align(Alignment.BottomEnd).padding(room).padding(16.dp)) { scope.launch {
            if (feed.lines.lastIndex - list.firstVisibleItemIndex > 30) list.scrollToItem(maxOf(0, feed.lines.lastIndex - 12))
            end.on = true
        } }
    }
    menu?.let { id -> val box = chat.boxes.firstOrNull { it.id == id }
        if (box == null) menu = null else MessageMenu({ select = id }, { context.copy(chat.said(box)) }) { menu = null } }
    select?.let { id -> val box = chat.boxes.firstOrNull { it.id == id }
        if (box == null) select = null else SelectSheet(chat.said(box)) { select = null } }
}

/** With a mouse one selects right in the chat; with a finger there's a sheet for it (`SelectSheet`). */
@Composable fun Marks(content: @Composable () -> Unit) = if (DESK) Selectable(content) else content()

@Composable fun LineView(line: Line, chat: ChatModel, menu: (String) -> Unit, earlier: () -> Unit) {
    val item = line.item
    val hold: (() -> Unit)? = remember(line.key, item?.text.isNullOrEmpty()) { if (item == null || item.text.isNullOrEmpty() || item.kind == "tool" || item.kind == "ask" || item.kind == "compact") null else { { menu(item.id) } } }
    CompositionLocalProvider(LocalItem provides item?.id.orEmpty(), LocalHold provides hold) {
        val top = Modifier.padding(top = maxOf(0, line.room).dp)
        when (line) {
            is Line.Earlier -> EarlierRow(line.count, chat.fetching, earlier)
            is Line.Day -> DisableSelection { Box(top.fillMaxWidth(), Alignment.Center) { Text(Times.label(line.at), style = ui(12.5, FontWeight.Medium, Theme.faint)) } }
            is Line.Time -> DisableSelection { Text(Times.clock(line.at), top, style = small) }
            is Line.Whole -> Box(top) { ItemRow(line.row, chat) }
            is Line.Piece -> line.box.parts.getOrNull(line.n)?.let { p ->
                val at = if (line.n == 0) top else Modifier.padding(top = gap(line.box.parts[line.n - 1].block, p.block).dp)
                val last = line.n == line.box.parts.lastIndex && !line.box.asks
                BlockView(p.block, at.fillMaxWidth().hold(hold), fade = if (last) line.box::fade else NONE)
            }
            is Line.Asks -> Box(top) { Question(line.box, chat) }
            Line.Working -> Box(top) { Working(chat.state) }
            Line.Background -> Box(top) { BackgroundLines(chat.state.background) }
            Line.End -> Spacer(Modifier.height(8.dp))
        }
    }
}
private val NONE = { 0 }

/** The way back to the end; with a light once something has come there. */
@Composable private fun ToEnd(chat: ChatModel, end: End, list: LazyListState, modifier: Modifier, go: () -> Unit) {
    val away by remember(end, list) { derivedStateOf { !end.on && list.canScrollForward } }; val last = chat.boxes.lastOrNull()?.id
    var known by remember { mutableStateOf(last) }
    if (!away) known = last
    AnimatedVisibility(away, modifier, fadeIn() + scaleIn(), fadeOut() + scaleOut()) {
        val words = tr("To the end of the chat", "В конец чата")
        Box {
            Box(Modifier.clip(CircleShape).background(Theme.raised).border(1.dp, Theme.line, CircleShape).clickable(role = Role.Button, onClick = go).size(48.dp).semantics { contentDescription = words }, Alignment.Center) { Sign(Glyph.Down, 15, Theme.text) }
            if (known != last) Box(Modifier.align(Alignment.TopEnd).size(12.dp).background(Theme.accent, CircleShape))
        }
    }
}
