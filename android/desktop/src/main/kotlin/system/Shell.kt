package ai.semenov.hegemon

import androidx.compose.runtime.Composable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.toComposeImageBitmap
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.platform.Font
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.window.DialogProperties
import androidx.navigationevent.NavigationEventInfo
import androidx.navigationevent.compose.NavigationBackHandler
import androidx.navigationevent.compose.rememberNavigationEventState
import org.jetbrains.skia.Codec
import org.jetbrains.skia.Data
import org.jetbrains.skia.Image
import org.jetbrains.skia.Rect
import org.jetbrains.skia.SamplingMode
import org.jetbrains.skia.Surface
import java.awt.Desktop
import java.awt.Toolkit
import java.awt.datatransfer.DataFlavor
import java.awt.datatransfer.StringSelection
import java.awt.datatransfer.UnsupportedFlavorException
import java.io.File
import java.io.IOException
import java.net.URI
import java.net.URISyntaxException

// What the shared code (shared/kotlin) wants of the system, here a computer's. Android has the same names in app/src/main/kotlin/system/Shell.kt: a new
// one goes into both, or one of the two isn't built. docs/linux-app.md

/** Which app this is to the server (Versions.kt): the system's own word, for Windows will have releases of its own. */
internal val CLIENT = OS.here.name.lowercase()
/** What only this one can. */
internal val CAN = emptyList<String>()
/** Whether one can dictate here at all: tried on Linux only. */
internal val HEARS = OS.here == OS.Linux
/** Whether a code is scanned with a camera here. */
internal const val SCANS = false

/** Whether it opens again by itself once it's updated (ThisInstaller.kt). */
internal const val REOPENS = true

/** The window's place in the system. */
class Shell internal constructor(val world: World?, internal val desk: Desk? = null)
val LocalShell = staticCompositionLocalOf { Shell(null) }

fun Shell.copy(text: String) = clipboard { setContents(StringSelection(text), null) }
/** The text on the clipboard. */
fun Shell.pasted(): String? { var s: String? = null; clipboard { s = getData(DataFlavor.stringFlavor) as? String }; return s }
/** Another program may have it just now, or hold something that isn't text. */
private fun clipboard(does: java.awt.datatransfer.Clipboard.() -> Unit) {
    try { Toolkit.getDefaultToolkit().systemClipboard.does() } catch (e: IllegalStateException) { Log.add("clipboard: ${e.brief}") } catch (e: IOException) { Log.add("clipboard: ${e.brief}") } catch (_: UnsupportedFlavorException) {}
}
@OptIn(androidx.compose.ui.ExperimentalComposeUiApi::class)
fun clipOf(text: String) = ClipEntry(StringSelection(text))

/** Only what a browser, the mail or the phone is for: an agent's words may hold any address. */
fun Shell.web(url: String) {
    val u = try { URI(url) } catch (_: URISyntaxException) { return }
    if (u.scheme?.lowercase() in listOf("http", "https", "mailto", "tel")) open(url) { Desktop.getDesktop().browse(u) }
}
/** Over to another app; `share`: shown in its folder, from where it goes anywhere. */
fun Shell.hand(f: File, share: Boolean) { val what = if (share) f.absoluteFile.parentFile else f.absoluteFile; open(what.path) { Desktop.getDesktop().open(what) } }
/** By the desktop's own command on Linux: Java's way there wants GNOME's libraries. What it's given is one argument, and no option: an address with its scheme, or a whole path. */
private fun open(what: String, other: () -> Unit) = Thread {
    try { if (OS.here == OS.Linux) ProcessBuilder("xdg-open", what).redirectErrorStream(true).redirectOutput(ProcessBuilder.Redirect.DISCARD).start() else other() }
    catch (e: IOException) { Log.add("nothing opens it: ${e.brief}") } catch (e: UnsupportedOperationException) { Log.add("nothing opens it: ${e.brief}") } catch (e: IllegalArgumentException) { Log.add("nothing opens it: ${e.brief}") }
}.apply { isDaemon = true }.start()
/** A text for another app to pass on: here one pastes it there. */
fun Shell.send(text: String) = copy(text)
/** A computer has no page of permissions for a program. */
@Suppress("UnusedReceiverParameter") fun Shell.ownSettings() {}
/** "1.2 MB". */
@Suppress("UnusedReceiverParameter") fun Shell.size(bytes: Long): String {
    val units = when (Language.tongue) { Tongue.Russian -> listOf("Б", "КБ", "МБ", "ГБ"); Tongue.French -> listOf("o", "Ko", "Mo", "Go"); else -> listOf("B", "KB", "MB", "GB") }
    var n = bytes.toDouble(); var i = 0
    while (n >= 1000 && i < units.lastIndex) { n /= 1000; i++ }
    return Language.decimal(if (i == 0 || n >= 100) "%.0f".format(java.util.Locale.ROOT, n) else "%.1f".format(java.util.Locale.ROOT, n).removeSuffix(".0")) + "\u00a0" + units[i]
}

/** Whether that part of the list was unfolded, on this device. */
@Suppress("UnusedReceiverParameter") fun Shell.unfolded(name: String) = ThisComputer["unfolded.$name"] != null
@Suppress("UnusedReceiverParameter") fun Shell.unfold(name: String, on: Boolean) { ThisComputer["unfolded.$name"] = if (on) "yes" else null }

/** How long the computer has slept while the window was open: Java's own clock stands still then (Main.kt adds it). */
@Volatile internal var slept = 0L
/** Milliseconds that go on while the device sleeps, from some moment. */
fun elapsed() = System.nanoTime() / 1_000_000 + slept

/** Escape. */
@Composable fun Back(on: Boolean = true, does: () -> Unit) = NavigationBackHandler(rememberNavigationEventState(NavigationEventInfo.None), isBackEnabled = on, onBackCompleted = does)
/** Whether the page goes only to be built anew: a window never does. */
@Composable fun isTurning(): () -> Boolean = { false }
@Composable fun screenHigh(): Dp = with(LocalDensity.current) { LocalWindowInfo.current.containerSize.height.toDp() }
/** "As on this computer". */
@Composable fun thisDevice() = tr("computer", "компьютере")
@Composable fun StayAwake(@Suppress("unused") on: Boolean) {}
@Composable fun rememberMicLeave(done: (yes: Boolean, forGood: Boolean) -> Unit): () -> Unit = { done(true, false) }
@Composable fun rememberNearLeave(done: () -> Unit): (String) -> Unit = { done() }

/** Made smaller by halves (`Room.halvings`): in one step pixels would be left out. `ground`: what's under its see-through parts. */
internal fun Image.shrunk(to: Pair<Int, Int>, ground: Int = org.jetbrains.skia.Color.TRANSPARENT): Image {
    fun one(from: Image, w: Int, h: Int) = Surface.makeRasterN32Premul(w, h).use { s ->
        s.canvas.clear(ground); s.canvas.drawImageRect(from, Rect.makeWH(from.width.toFloat(), from.height.toFloat()), Rect.makeWH(w.toFloat(), h.toFloat()), SamplingMode.LINEAR, null, true)
        s.makeImageSnapshot()
    }
    val times = Room.halvings(width, height, to); var i = one(this, to.first shl times, to.second shl times)
    for (n in times - 1 downTo 0) i = i.use { one(it, to.first shl n, to.second shl n) }
    return i
}

/** A picture for `room`; an IOException if it isn't one, or has more than `most` pixels. */
internal fun decodePicture(data: ByteArray, room: Room, most: Long): ImageBitmap = try {
    Codec.makeFromData(Data.makeFromBytes(data)).use { if (it.width.toLong() * it.height > most) throw IOException("too large") }
    Image.makeFromEncoded(data).use { full ->
        val to = room.size(full.width, full.height)
        if (to == full.width to full.height) full.toComposeImageBitmap() else full.shrunk(to).use { it.toComposeImageBitmap() }
    }
} catch (e: IllegalArgumentException) { throw IOException("not a picture", e) }

/** A dialog over the whole window. */
internal val wholeScreen = DialogProperties(usePlatformDefaultWidth = false, usePlatformInsets = false, scrimColor = Color.Transparent)
/** In such a dialog what's behind isn't darkened: `wholeScreen` says so already. */
@Composable internal fun NothingBehind() {}

@OptIn(androidx.compose.ui.text.ExperimentalTextApi::class)
private fun font(file: String, weight: FontWeight = FontWeight.Normal, style: FontStyle = FontStyle.Normal) = Font(file, resource("fonts/$file.ttf")!!, weight, style)
internal val exoFiles = FontFamily(font("Exo2-Regular"), font("Exo2-Italic", style = FontStyle.Italic), font("Exo2-Medium", FontWeight.Medium), font("Exo2-SemiBold", FontWeight.SemiBold), font("Exo2-Bold", FontWeight.Bold))
internal val monoFiles = FontFamily(font("JetBrainsMono-Regular"), font("JetBrainsMono-Medium", FontWeight.Medium))
