package ai.semenov.hegemon

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.webkit.WebView
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.content.consume
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.util.VelocityTracker
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.coerceIn
import androidx.compose.ui.unit.dp
import androidx.core.graphics.createBitmap
import androidx.core.graphics.scale
import androidx.core.graphics.withTranslation
import androidx.webkit.JavaScriptExecutionException
import androidx.webkit.JavaScriptReplyProxy
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import androidx.webkit.WebViewOutcomeReceiver
import kotlin.coroutines.resume
import kotlin.math.roundToInt
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.add
import kotlinx.serialization.json.doubleOrNull

// "Show a place" on a site's page: a tap outlines what's under the finger, and the field at the foot sends it to the chat or the task (docs/site.md, Showing a place; SitePointing.swift).

/** Picks elements of a page. While it's on, a glass lies over the page: that still scrolls and zooms, and no touch gets to it. */
class SitePointer(private val site: Site) {
    var on by mutableStateOf(false); private set
    var place by mutableStateOf<SitePlace?>(null); private set
    var picture by mutableStateOf<Enclosure?>(null); private set
    /** The element, from the page's beginning in its own points; null once the page has taken it away. */
    private var box by mutableStateOf<SitePlace.Box?>(null)
    private var scale by mutableFloatStateOf(1f); private var x by mutableIntStateOf(0); private var y by mutableIntStateOf(0)
    /** Where it is on the screen, in pixels. */
    val spot: Rect? get() = box?.let { b -> Rect(Offset((b.x * scale).toFloat() - x, (b.y * scale).toFloat() - y), Size((b.w * scale).toFloat(), (b.h * scale).toFloat())) }

    private var web: WebView? = null
    private var asked = 0
    /** Of the page's main frame, to run scripts in a world the page doesn't see. */
    private var own: JavaScriptReplyProxy? = null

    /** Once, for a new web view: what's put into a world of its own has to be there before the page. */
    fun ready(v: WebView) {
        own = null
        if (!WebViewFeature.isFeatureSupported(WebViewFeature.JS_INJECTION_IN_FRAME_AND_WORLD)) return
        val world = WebViewCompat.getExecutionWorld(v, "hegemon")
        WebViewCompat.addWebMessageListener(v, "hegemonHere", setOf("*"), world) { _, _, _, main, reply -> if (main) own = reply }
        WebViewCompat.addJavaScriptOnEvent(v, "hegemonHere.postMessage('')", WebViewCompat.INJECTION_EVENT_DOCUMENT_END, setOf("*"), world)
    }

    @Suppress("DEPRECATION") // there's no other way to know it before it changes
    fun start(v: WebView) {
        if (on) return
        web = v; scale = v.scale; x = v.scrollX; y = v.scrollY; on = true
        v.clearFocus(); v.setOnScrollChangeListener { _, nx, ny, _, _ -> x = nx; y = ny }
    }
    fun stop() { if (!on) return; on = false; web?.setOnScrollChangeListener(null); forget(); web = null }
    /** Nothing is picked any more. */
    fun forget() { asked++; place = null; picture = null; box = null }
    fun scaled(s: Float) { scale = s }

    fun scroll(by: Offset) { web?.scrollBy(by.x.roundToInt(), by.y.roundToInt()) }
    fun fling(v: Velocity) { web?.flingScroll(-v.x.roundToInt(), -v.y.roundToInt()) }
    fun zoom(by: Float) { if (by != 1f) web?.zoomBy(by.coerceIn(0.5f, 2f)) }

    private suspend fun run(script: String): JsonObject? {
        val v = web ?: return null; val o = own
        return SiteScript.read(withTimeoutOrNull(5_000) { suspendCancellableCoroutine { c ->
            fun done(s: String?) { if (c.isActive) c.resume(s) }
            if (o != null) o.executeJavaScript(script, object : WebViewOutcomeReceiver<String, JavaScriptExecutionException> { override fun onResult(r: String?) = done(r); override fun onError(e: JavaScriptExecutionException) { Log.add("a place: ${e.javaClass.simpleName}"); done(null) } })
            else v.evaluateJavascript(script, ::done)
        } })
    }

    /** The place under the finger, with the page's picture as it was when they tapped; null if there's nothing, or another tap came. */
    suspend fun pick(p: Offset, density: Float, keep: suspend (Bitmap) -> Enclosure?): Pair<SitePlace, Enclosure?>? {
        val v = web ?: return null; val n = ++asked; val z = scale
        val got = run(SiteScript.pick(((p.x + x) / z).toDouble(), ((p.y + y) / z).toDouble())) ?: return null; val whole = SiteScript.box(got)
        if (n != asked || !on || whole == null) return null
        fun s(k: String) = (got[k] as? JsonPrimitive)?.content.orEmpty()
        fun d(k: String) = (got[k] as? JsonPrimitive)?.doubleOrNull
        val new = SitePlace(SitePlace.address(s("url"), site.isPage), s("selector"), s("html"), whole.copy(x = whole.x - x / z, y = whole.y - y / z), (v.width / density).toDouble(), (v.height / density).toDouble(), d("scale") ?: 1.0, d("width") ?: (v.width / density).toDouble())
        val shot = shot(v, whole, z, density)?.let { keep(it) }
        if (n != asked || !on) return null
        place = new; picture = shot; box = whole
        return new to shot
    }

    private fun shot(v: WebView, b: SitePlace.Box, z: Float, density: Float): Bitmap? {
        if (v.width <= 0 || v.height <= 0) return null
        val image = createBitmap(v.width, v.height); val c = Canvas(image); c.drawColor(android.graphics.Color.WHITE)
        c.withTranslation(-v.scrollX.toFloat(), -v.scrollY.toFloat()) { v.draw(this) }
        val r = RectF((b.x * z).toFloat() - v.scrollX, (b.y * z).toFloat() - v.scrollY, ((b.x + b.w) * z).toFloat() - v.scrollX, ((b.y + b.h) * z).toFloat() - v.scrollY).apply { inset(-3 * density, -3 * density) }
        val edge = 2 * density
        if (r.intersect(edge, edge, v.width - edge, v.height - edge)) c.drawRoundRect(r, 5 * density, 5 * density, Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; strokeWidth = 3 * density; color = Theme.attention.toArgb() })
        return image
    }

    /** The outline goes with the page by itself. What stands still in it, or in a size of its own after a zoom, is found again once it's quiet. */
    suspend fun follow() {
        snapshotFlow { Triple(x, y, scale) }.drop(1).collectLatest { delay(120); if (place != null) { val n = asked; val got = run(SiteScript.find); if (n == asked && place != null) box = got?.let(SiteScript::box) } }
    }
}

/** The field for the words about a place: it goes to the task the site was opened from, or to the chat. */
class SiteWords(val field: Field, val remark: TaskRemark?, private val send: (after: () -> Unit) -> Unit) {
    /** The field is up: a place is picked, or words that didn't go are back in it. */
    var writes by mutableStateOf(false)
    var said by mutableIntStateOf(0)
    fun go() = send { said++ }
}
@Composable private fun words(store: Store, chat: String, task: String?): SiteWords = remember(store, chat, task) {
    val r = if (task == null) null else store.fetched.remark(chat, task, "site:$task")
    if (r != null) SiteWords(r.field, r) { r.say() } else { val f = store.fetched.box("site:$chat"); SiteWords(f, null) { done -> store.sayIn(chat, f, done) } }
}
@Composable fun siteWords(store: Store, site: Site): SiteWords? = site.about?.let { words(store, it, site.task) }

/** The page, and over it the glass, the outline, and at the foot what to do, then the field. */
@Composable fun SitePointed(p: SitePointer, w: SiteWords?, page: @Composable () -> Unit) = BoxWithConstraints(Modifier.fillMaxSize().clipToBounds(), Alignment.BottomCenter) {
    if (w == null) { page(); return@BoxWithConstraints }
    val density = LocalDensity.current; val scope = rememberCoroutineScope(); val taking = LocalContext.current.app?.taking; val touch = LocalHapticFeedback.current; val focus = LocalFocusManager.current
    var high by remember { mutableIntStateOf(0) }; var shot by remember { mutableStateOf<Enclosure?>(null) }; val full = constraints.maxHeight
    // No place any more: only the words are kept for the next one
    fun leave() { if (w.writes) { w.writes = false; w.field.place(null, null, shot); shot = null; focus.clearFocus() } }
    val sent = w.remark?.sent ?: w.said; val known = remember { intArrayOf(sent) }; var note by remember { mutableStateOf(false) }
    LaunchedEffect(sent) { if (sent != known[0]) { known[0] = sent; shot = null; w.writes = false; p.stop(); focus.clearFocus(); note = true; delay(2_500); note = false } }
    LaunchedEffect(p.on, p.place == null) { if (!p.on || p.place == null) if (w.writes && known[0] == sent && (p.on || shot != null)) leave() }
    // It didn't go the last time
    LaunchedEffect(w) { snapshotFlow { w.field.quotes.isNotEmpty() }.first { it }; if (p.place == null && !p.on) w.writes = true }
    LaunchedEffect(w) { snapshotFlow { w.writes && w.field.empty }.collect { if (it) { w.writes = false; shot = null; p.forget() } } }
    LaunchedEffect(p.on) { if (p.on) p.follow() }
    DisposableEffect(w) { onDispose { if (p.place != null) leave() } }

    // How far the page comes up so that the place isn't under the field; its upper edge stays in sight
    val edge = with(density) { 14.dp.toPx() }; val lift by animateFloatAsState(p.spot?.takeIf { w.writes }?.let { maxOf(0f, minOf(it.bottom + edge - (full - high), it.top - edge)) } ?: 0f, tween(250))
    Box(Modifier.fillMaxSize().offset { IntOffset(0, -lift.roundToInt()) }) {
        page()
        if (p.on) Box(Modifier.fillMaxSize().pointerInput(p) {
            detectTapGestures { at -> touch.performHapticFeedback(HapticFeedbackType.ContextClick); focus.clearFocus(); scope.launch {
                val (place, picture) = p.pick(at, density.density) { b -> taking?.shot(b) } ?: return@launch
                w.field.place(place.quote, picture, shot); shot = picture; note = false; w.writes = true
            } }
        }.pointerInput(p) {
            val speed = VelocityTracker()
            awaitEachGesture {
                awaitFirstDown(false); speed.resetTracking(); var moving = false; var gone = Offset.Zero
                while (true) {
                    val e = awaitPointerEvent(); val pan = e.calculatePan(); val zoom = e.calculateZoom()
                    gone += pan; if (!moving && (gone.getDistance() > viewConfiguration.touchSlop || e.changes.size > 1)) moving = true
                    if (moving) { p.scroll(-pan); p.zoom(zoom); e.changes.forEach { it.consume() } }
                    if (e.changes.size == 1) speed.addPosition(e.changes[0].uptimeMillis, e.changes[0].position) else speed.resetTracking()
                    if (e.changes.none { it.pressed }) break
                }
                if (moving) p.fling(speed.calculateVelocity())
            }
        }.drawBehind { p.spot?.let { s ->
            val r = s.inflate(3.dp.toPx()); val round = CornerRadius(5.dp.toPx())
            drawRoundRect(Theme.attention.copy(alpha = 0.14f), r.topLeft, r.size, round); drawRoundRect(Theme.attention, r.topLeft, r.size, round, style = Stroke(2.5.dp.toPx()))
        } })
    }
    if (w.writes) Box(Modifier.onSizeChanged { high = it.height }.imePadding()) { Composer(w.field, listOf(tr("What's wrong here", "Что здесь не так")), w::go, sending = w.remark?.sending == true) }
    else if (note) PageNote(Glyph.Check, if (w.remark == null) tr("It's in the chat", "Сообщение в чате") else tr("The task has it", "Передано в задачу"))
    else if (p.on) PageNote(Glyph.Hand, tr("Tap the place you mean", "Коснитесь нужного места"))
}
