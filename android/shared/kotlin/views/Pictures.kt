package ai.semenov.hegemon

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.spring
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.calculateCentroid
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import kotlinx.coroutines.launch
import java.util.Base64
import kotlin.math.abs

/** Where pictures come from; null: nowhere, and the row says so. */
val LocalPictures = staticCompositionLocalOf<Pictures?> { null }
/** A picture that comes by itself makes its row higher by so many pixels: if that's above what's read, the feed holds it in place. */
val LocalGrows = staticCompositionLocalOf<(item: String, by: Int) -> Unit> { { _, _ -> } }

private val corner = RoundedCornerShape(14.dp)
private val LARGE = Room(4096)

/** How wide a picture may be here, in pixels: by the window, in steps, so that a window being drawn wider doesn't unpack them anew at every pixel. */
@Composable internal fun roomWide(most: Dp): Int {
    val window = LocalWindowInfo.current.containerSize.width
    return with(LocalDensity.current) { val step = 200.dp.roundToPx(); minOf((window + step - 1) / step * step, most.roundToPx()).coerceAtLeast(1) }
}

/** One as it's shown, and why not if it isn't. */
private class Shown(val image: ImageBitmap?, val trouble: String? = null)

/** `![alt](src)` in an answer: a file on the computer, or one from the internet, which waits for a tap. */
@Composable fun AnswerPicture(alt: String, src: String, modifier: Modifier = Modifier) {
    val pictures = LocalPictures.current; val item = LocalItem.current; val grows by rememberUpdatedState(LocalGrows.current); val density = LocalDensity.current
    val web = remember(src) { WebPicture.of(src) }; val key = if (web != null) src else "$item/$src"
    var asked by remember(src) { mutableIntStateOf(if (web?.allowed == false) 0 else 1) }
    val room = Room(roomWide(760.dp), with(density) { 360.dp.roundToPx() }); var viewing by rememberSaveable { mutableStateOf(false) }
    var high by remember { mutableIntStateOf(0) }; var wide by remember { mutableIntStateOf(0) }
    suspend fun bytes() = web?.load() ?: (pictures ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))).file(item, src)
    val shown by produceState(Shown(Unpacked.now(key, room)), key, asked, room) {
        Unpacked.now(key, room)?.let { if (it !== value.image) value = Shown(it); return@produceState }
        if (asked == 0) return@produceState
        if (value.image == null) value = Shown(null)
        value = try {
            val had = Unpacked.shape(key) != null
            val image = Unpacked.get(key, room, ::bytes)
            // One that came after a tap grows downwards: it's looked at
            if (!had && web == null && wide > 0) with(density) { grows(item, (minOf(wide.toFloat(), image.width.toFloat()) * image.height / image.width).coerceAtMost(360.dp.toPx()).toInt() - high) }
            Shown(image)
        } catch (e: PictureTrouble) { if (value.image != null) value else Shown(null, e.words) }
    }
    Column(modifier.fillMaxWidth().onSizeChanged { high = it.height; wide = it.width }, Arrangement.spacedBy(6.dp)) {
        val image = shown.image; val shape = Unpacked.shape(key); val name = alt.ifEmpty { src.substringAfterLast('/') }
        if (image != null) {
            Image(image, name, Modifier.widthIn(max = with(density) { image.width.toDp() }).heightIn(max = 360.dp).aspectRatio(image.width.toFloat() / image.height, matchHeightConstraintsFirst = false).clip(corner).border(1.dp, Theme.line, corner).clickable { viewing = true })
            if (alt.isNotEmpty()) Text(alt, style = ui(13, color = Theme.muted).airy())
        } else Row(Modifier.fillMaxWidth().clip(corner).background(Theme.surface).then(if (shape != null && shown.trouble == null) Modifier.heightIn(max = 360.dp).aspectRatio(shape) else Modifier)
            .clickable(asked == 0 || shown.trouble != null) { web?.allow(); asked++ }.heightIn(min = 64.dp).padding(horizontal = 14.dp, vertical = 10.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
            if (shown.trouble != null) Sign(Glyph.Photo, 17, Theme.muted) else if (asked == 0) Sign(Glyph.Load, 19, Theme.accent) else Beacon(Beacon.Working, 7.dp)
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(name, style = ui(14, FontWeight.Medium, Theme.text), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                shown.trouble?.let { Text(it, style = ui(12, color = Theme.muted).airy(), maxLines = 2, overflow = TextOverflow.Ellipsis) }
                    ?: if (asked == 0) Text(tr("Picture from the internet. Tap to load", "Картинка из интернета. Нажмите, чтобы загрузить"), style = ui(12, color = Theme.muted).airy()) else Unit
                if (web != null) Text(web.host, style = code(12, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis) // its end says whose it is
            }
        }
    }
    if (viewing) Viewer(1, 0, { viewing = false }) { Unpacked.get(key, LARGE) { bytes() } }
}

/** What a step gave: a screenshot, a picture it read. */
@Composable fun PictureStrip(item: String, count: Int, modifier: Modifier = Modifier) = Row(modifier.horizontalScroll(rememberScrollState()), Arrangement.spacedBy(6.dp)) {
    val pictures = LocalPictures.current; var viewing by rememberSaveable { mutableIntStateOf(-1) }; val room = with(LocalDensity.current) { Room(60.dp.roundToPx(), 120.dp.roundToPx(), true) }
    for (n in 0..<count) {
        val key = "$item/$n"
        val image by produceState(Unpacked.now(key, room), key) { if (value == null && pictures != null) value = try { Unpacked.get(key, room) { pictures.of(item, n) } } catch (_: PictureTrouble) { null } }
        val shape = RoundedCornerShape(10.dp); val it = image; val ratio = it?.let { i -> i.width.toFloat() / i.height } ?: Unpacked.shape(key) ?: 1f
        Box(Modifier.size(width = (120 * ratio).coerceIn(60f, 280f).dp, height = 120.dp).clip(shape).background(Theme.raised).border(1.dp, Theme.line, shape).clickable(it != null) { viewing = n }, Alignment.Center) {
            if (it != null) Image(it, tr("Picture", "Картинка"), Modifier.fillMaxSize(), contentScale = ContentScale.Crop) else Sign(Glyph.Photo, 17, Theme.faint)
        }
    }
    if (viewing >= 0) Viewer(count, viewing, { viewing = -1 }) { n -> Unpacked.get("$item/$n", LARGE) { (pictures ?: throw PictureTrouble("")).of(item, n) } }
}

/** The person's own pictures: small ones come with the message and are there at once, sharp ones take their place when they're here; the picture itself when it's looked at. */
@Composable fun Thumbs(item: String, small: List<String>) = Row(Modifier.horizontalScroll(rememberScrollState()), Arrangement.spacedBy(6.dp)) {
    val pictures = LocalPictures.current; var viewing by rememberSaveable { mutableIntStateOf(-1) }; val room = with(LocalDensity.current) { Room(88.dp.roundToPx(), cover = true) }
    suspend fun thumb(n: Int) = Unpacked.get("$item/$n small", room) { try { Base64.getMimeDecoder().decode(small[n]) } catch (_: IllegalArgumentException) { throw PictureTrouble("") } }
    for (n in small.indices) {
        // By the number the computer gives the message, so the same one stays once it has it
        val key = "${if (item.startsWith(LOCAL)) "u-" + item.removePrefix(LOCAL) else item}/$n sent"
        val image by produceState(Unpacked.now(key, room) ?: Unpacked.now("$item/$n small", room), key, pictures, pictures?.online) {
            if (value == null) value = try { thumb(n) } catch (_: PictureTrouble) { null }
            if (pictures != null) try { value = Unpacked.get(key, room) { pictures.sent(item, n) } } catch (_: PictureTrouble) {}
        }
        Box(Modifier.size(88.dp).clip(corner).background(Theme.userBubble).clickable { viewing = n }, Alignment.Center) {
            image?.let { Image(it, tr("Picture", "Картинка"), Modifier.fillMaxSize(), contentScale = ContentScale.Crop) } ?: Sign(Glyph.Photo, 17, Theme.muted)
        }
    }
    if (viewing >= 0) Viewer(small.size, viewing, { viewing = -1 }, { thumb(it) }) { n -> Unpacked.get("$item/$n", LARGE) { (pictures ?: throw PictureTrouble("")).of(item, n) } }
}

/** Full screen: two fingers or a double tap make it larger, sideways to the next, up or down closes it, as does back. */
@Composable fun Viewer(count: Int, first: Int, close: () -> Unit, small: (suspend (Int) -> ImageBitmap)? = null, foot: (@Composable (Int) -> Unit)? = null, load: suspend (Int) -> ImageBitmap) {
    Covers()
    Dialog(close, wholeScreen) {
        NothingBehind()
        val pager = rememberPagerState(first) { count }; var pulled by remember { mutableFloatStateOf(0f) }; var large by remember { mutableStateOf(false) }
        Box(Modifier.fillMaxSize().background(Color.Black.copy(alpha = 1 - (pulled / 900).coerceIn(0f, 0.6f)))) {
            HorizontalPager(pager, userScrollEnabled = !large, key = { it }) { n ->
                val image by produceState<ImageBitmap?>(null, n) {
                    try { if (small != null) value = small(n) } catch (_: PictureTrouble) {}
                    try { value = load(n) } catch (_: PictureTrouble) {}
                }
                Zoomable(image, { large = it }, { pulled = abs(it) }, close)
            }
            val words = tr("Close", "Закрыть")
            Box(Modifier.align(Alignment.TopEnd).safeDrawingPadding().padding(8.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.5f)).clickable(role = Role.Button, onClick = close).size(48.dp).semantics { contentDescription = words }, Alignment.Center) { Sign(Glyph.Cross, 16, Color.White) }
            Column(Modifier.align(Alignment.BottomCenter).safeDrawingPadding().padding(12.dp), Arrangement.spacedBy(12.dp), Alignment.CenterHorizontally) { foot?.invoke(pager.currentPage); if (count > 1) Text("${pager.currentPage + 1} / $count", style = ui(14, FontWeight.Medium, Color.White)) }
        }
    }
}

@Composable private fun Zoomable(image: ImageBitmap?, large: (Boolean) -> Unit, pulling: (Float) -> Unit, close: () -> Unit) {
    val scope = rememberCoroutineScope(); val scale = remember { Animatable(1f) }; var x by remember { mutableFloatStateOf(0f) }; val y = remember { Animatable(0f) }
    LaunchedEffect(scale.value > 1.01f) { large(scale.value > 1.01f) }
    Box(Modifier.fillMaxSize().pointerInput(Unit) {
        detectTapGestures(onDoubleTap = { at -> scope.launch {
            val out = scale.value > 1.01f
            if (out) { x = 0f; launch { y.animateTo(0f) } } else { x = (size.width / 2 - at.x) * 1.5f; launch { y.animateTo((size.height / 2 - at.y) * 1.5f) } }
            scale.animateTo(if (out) 1f else 2.5f, spring(stiffness = 400f))
        } })
    }.pointerInput(Unit) {
        awaitEachGesture {
            awaitFirstDown(requireUnconsumed = false)
            var pull: Boolean? = null; var far = Offset.Zero // decided by which way the finger goes first
            while (true) {
                val e = awaitPointerEvent(); val down = e.changes.filter { it.pressed }
                if (down.isEmpty()) break
                if (down.size > 1 || scale.value > 1.01f) {
                    val next = (scale.value * e.calculateZoom()).coerceIn(1f, 8f); val pan = e.calculatePan(); val by = next / scale.value; val c = e.calculateCentroid() - Offset(size.width / 2f, size.height / 2f)
                    val maxX = size.width * (next - 1) / 2; val maxY = size.height * (next - 1) / 2
                    if (c.x.isFinite()) { x = ((x - c.x) * by + c.x + pan.x).coerceIn(-maxX, maxX); val to = ((y.value - c.y) * by + c.y + pan.y).coerceIn(-maxY, maxY); scope.launch { y.snapTo(to) } }
                    scope.launch { scale.snapTo(next) }
                    e.changes.forEach { it.consume() }; pull = false
                } else {
                    val d = down[0].positionChange(); far += d
                    if (pull == null && far.getDistance() > viewConfiguration.touchSlop) pull = abs(far.y) > abs(far.x) * 1.3f
                    if (pull == true) { down[0].consume(); val to = y.value + d.y; pulling(to); scope.launch { y.snapTo(to) } }
                }
            }
            if (pull == true) { if (abs(y.value) > size.height / 9) close() else { pulling(0f); scope.launch { y.animateTo(0f) } } }
        }
    }, Alignment.Center) {
        if (image == null) Beacon(Beacon.Working, 9.dp)
        else Image(image, null, Modifier.fillMaxSize().graphicsLayer { scaleX = scale.value; scaleY = scale.value; translationX = x; translationY = y.value })
    }
}
