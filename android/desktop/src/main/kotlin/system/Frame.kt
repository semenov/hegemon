package ai.semenov.hegemon

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.ComposeFoundationFlags
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.text.LocalTextContextMenu
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.DpSize
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.WindowPlacement
import androidx.compose.ui.window.WindowPosition
import androidx.compose.ui.window.WindowState
import java.awt.Dimension
import java.awt.GraphicsEnvironment
import java.awt.Toolkit
import java.awt.Window
import java.awt.event.MouseEvent
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlin.math.abs
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.debounce

// The window itself: how large it is drawn, and where it stands. docs/linux-app.md, The screen's scale

/**
 * The screen's scale. Java on Linux knows whole ones only, 1 or 2: at 125 or 150 % it draws as at 100, and all is small. What the desktop wants is in
 * X11's "Xft.dpi", 96 for each 100 %; what Java leaves out of it we add ourselves, to all the sizes there are.
 */
internal object Scale {
    /** So many times larger than Java draws. */
    var more by mutableFloatStateOf(find()); private set
    fun look() { more = find() }

    private fun find(): Float {
        if (OS.here != OS.Linux || GraphicsEnvironment.isHeadless()) return 1f
        val java = try { GraphicsEnvironment.getLocalGraphicsEnvironment().defaultScreenDevice.defaultConfiguration.defaultTransform.scaleX.toFloat() } catch (_: java.awt.HeadlessException) { 1f }
        return of(wanted(), java)
    }
    internal fun of(wanted: Float?, java: Float) = if (wanted == null || java <= 0) 1f else (wanted / java).takeIf { it > 1.04f }?.coerceAtMost(4f) ?: 1f
    /** From the desktop's settings program, or, without one, from the X server. */
    private fun wanted(): Float? = ((Toolkit.getDefaultToolkit().getDesktopProperty("gnome.Xft/DPI") as? Int)?.let { it / 1024f } ?: dpi(xrdb()))?.let { it / 96 }
    internal fun dpi(said: String) = Regex("^Xft\\.dpi:\\s*([0-9.]+)", RegexOption.MULTILINE).find(said)?.groupValues?.get(1)?.toFloatOrNull()?.takeIf { it in 48f..768f }
    private fun xrdb(): String = try {
        val p = ProcessBuilder("xrdb", "-query").redirectError(ProcessBuilder.Redirect.DISCARD).start(); p.outputStream.close()
        if (p.waitFor(2, TimeUnit.SECONDS)) p.inputStream.reader().readText() else { p.destroyForcibly(); "" }
    } catch (_: IOException) { "" }
}

/** Where the window was, and how large; else as large as a list and a chat beside it want, if the screen has that. */
internal fun placeKept(): WindowState {
    @OptIn(ExperimentalFoundationApi::class) run { ComposeFoundationFlags.isNewContextMenuEnabled = false } // TextMenu
    val screens = GraphicsEnvironment.getLocalGraphicsEnvironment().screenDevices.map { it.defaultConfiguration.bounds }
    val room = GraphicsEnvironment.getLocalGraphicsEnvironment().maximumWindowBounds
    val was = ThisComputer["window"]?.split(' ')?.mapNotNull { it.toIntOrNull() }?.takeIf { it.size == 5 }
    val s = Scale.more
    val size = DpSize((was?.get(2)?.toFloat() ?: (1180 * s)).coerceAtMost(room.width * 0.96f).coerceAtLeast(320f).dp, (was?.get(3)?.toFloat() ?: (820 * s)).coerceAtMost(room.height * 0.94f).coerceAtLeast(320f).dp)
    // On a screen that's gone nobody would find it
    val at = was?.takeIf { screens.any { r -> r.contains(it[0] + 60, it[1] + 20) } }?.let { WindowPosition(it[0].dp, it[1].dp) } ?: WindowPosition.PlatformDefault
    return WindowState(if (was?.get(4) == 1) WindowPlacement.Maximized else WindowPlacement.Floating, position = at, size = size)
}

/** All that's in the window: drawn as large as the screen wants, hearing the mouse. */
@OptIn(FlowPreview::class, ExperimentalFoundationApi::class)
@Composable internal fun Framed(window: Window, state: WindowState, shown: Boolean, content: @Composable () -> Unit) {
    val s = Scale.more; val d = LocalDensity.current
    LaunchedEffect(s) { val room = GraphicsEnvironment.getLocalGraphicsEnvironment().maximumWindowBounds; window.minimumSize = Dimension((380 * s).toInt().coerceAtMost(room.width), (440 * s).toInt().coerceAtMost(room.height)) }
    DisposableEffect(Unit) {
        val hears = java.beans.PropertyChangeListener { Scale.look() }; val kit = Toolkit.getDefaultToolkit()
        kit.addPropertyChangeListener("gnome.Xft/DPI", hears); onDispose { kit.removePropertyChangeListener("gnome.Xft/DPI", hears) }
    }
    DisposableEffect(Unit) {
        // The button on the mouse's side. Compose passes on five buttons, and on X11 this one is the 6th: Java leaves the wheel's two out of the eight
        val back = if (OS.here == OS.Linux) 6 else 4; val kit = Toolkit.getDefaultToolkit()
        val hears = java.awt.event.AWTEventListener { e -> if (e.id == MouseEvent.MOUSE_PRESSED && (e as? MouseEvent)?.button == back && Hears.covers == 0) Hears.back?.invoke() }
        kit.addAWTEventListener(hears, java.awt.AWTEvent.MOUSE_EVENT_MASK); onDispose { kit.removeAWTEventListener(hears) }
    }
    LaunchedEffect(shown) {
        if (!shown) return@LaunchedEffect
        // Until it's there Java guesses how wide the desktop's frame is, and is wrong by a few points: with each start the window would get smaller
        val asked = state.size; delay(500); val off = asked - state.size
        if (state.placement == WindowPlacement.Floating && (off.width.value != 0f || off.height.value != 0f) && abs(off.width.value) < 60 && abs(off.height.value) < 60) state.size = asked
    }
    LaunchedEffect(state) {
        // A full window's own size is the one it goes back to
        var own = state.size; var at = state.position
        snapshotFlow { Triple(state.placement, state.size, state.position) }.debounce(600).collect { (how, size, pos) ->
            if (how == WindowPlacement.Floating && !state.isMinimized) { own = size; at = pos }
            if (at.isSpecified) ThisComputer["window"] = listOf(at.x.value, at.y.value, own.width.value, own.height.value).joinToString(" ") { "${it.toInt()}" } + if (how == WindowPlacement.Floating) " 0" else " 1"
        }
    }
    CompositionLocalProvider(LocalDensity provides Density(d.density * s, d.fontScale), LocalTextContextMenu provides TextMenu) { Box(Modifier.fillMaxSize().mouse().takesDrops()) { content(); DropHere() } }
}
