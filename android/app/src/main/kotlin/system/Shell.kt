package ai.semenov.hegemon

import android.Manifest
import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.ImageDecoder
import android.net.Uri
import android.os.Build
import android.os.SystemClock
import android.provider.Settings
import android.text.format.Formatter
import android.webkit.MimeTypeMap
import android.widget.Toast
import androidx.activity.compose.BackHandler
import androidx.activity.compose.LocalActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.window.DialogWindowProvider
import androidx.core.content.FileProvider
import androidx.core.graphics.scale
import androidx.core.view.WindowCompat
import java.io.File
import java.io.IOException
import java.nio.ByteBuffer
import kotlin.math.max

// What the shared code (shared/kotlin) wants of the system, here Android's. The window on a computer has the same names in
// desktop/src/main/kotlin/system/Shell.kt: a new one goes into both, or one of the two isn't built. docs/linux-app.md

/** Which app this is to the server, and what only this one can (Versions.kt). */
internal const val CLIENT = "android"
internal val CAN = listOf("sites")

/** Whether one can dictate here at all. */
internal const val HEARS = true
/** Whether it opens again by itself once it's updated: Android opens nothing. */
internal const val REOPENS = false
/** Whether a code is scanned with a camera here. */
internal const val SCANS = true
/** Who may come to a site's port on this device, where the system's own browser shows sites; null: we show them ourselves (SitePage.kt). */
internal val browserLets: ((java.net.Socket) -> Boolean)? = null

/** Where the computer with this ID listens, if it's the very one the app runs on: a phone never is. */
internal fun portHere(@Suppress("unused") computer: String): Int? = null
/** Whether the server on this very device listens at that port. */
internal fun isServerHere(@Suppress("unused") port: Int) = false
/** On the page that connects a computer: a way to the one the app runs on. */
@Composable internal fun PairHere(@Suppress("unused") tying: Computers.Tying, @Suppress("unused") again: Paired?) {}

/** The app's place in the system. */
typealias Shell = Context
val LocalShell get() = LocalContext

val Shell.app get() = applicationContext as? HegemonApp
val Shell.world: World? get() = app?.world

fun Shell.copy(text: String) {
    getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText(null, text))
    // From Android 13 the system says it by itself
    if (Build.VERSION.SDK_INT < 33) Toast.makeText(this, tr("Copied", "Скопировано"), Toast.LENGTH_SHORT).show()
}
/** The text on the clipboard. */
fun Shell.pasted(): String? = getSystemService(ClipboardManager::class.java).primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.text?.toString()
fun clipOf(text: String) = ClipEntry(ClipData.newPlainText("", text))

/** Only what a browser, the mail or the phone is for: an agent's words may hold any address. */
fun Shell.web(url: String) {
    val u = Uri.parse(url)
    if (u.scheme?.lowercase() in listOf("http", "https", "mailto", "tel")) try { startActivity(Intent(Intent.ACTION_VIEW, u)) } catch (_: ActivityNotFoundException) {}
}

/** Over to another app, which may read this one file and nothing else of ours. */
fun Shell.hand(f: File, share: Boolean) {
    val uri = try { FileProvider.getUriForFile(this, "$packageName.files", f) } catch (_: IllegalArgumentException) { return }
    val type = MimeTypeMap.getSingleton().getMimeTypeFromExtension(f.extension.lowercase()) ?: if (Syntax.forPath(f.name) != null || f.extension.lowercase() in listOf("txt", "log")) "text/plain" else "application/octet-stream"
    val send = Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, uri).apply { clipData = android.content.ClipData.newRawUri(null, uri) }
    fun go(i: Intent) = startActivity(i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK))
    try { go(if (share) Intent.createChooser(send, null) else Intent(Intent.ACTION_VIEW).setDataAndType(uri, type)) }
    catch (_: ActivityNotFoundException) { if (!share) try { go(Intent.createChooser(send, null)) } catch (_: ActivityNotFoundException) {} }
}

/** A text for another app to pass on. */
fun Shell.send(text: String) = startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, text), null))
/** The app's page in the system's settings, with what it may do. */
fun Shell.ownSettings() = startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", packageName, null)))
/** "1.2 MB", as the system writes it. */
fun Shell.size(bytes: Long): String = Formatter.formatShortFileSize(this, bytes)

private val Shell.prefs get() = getSharedPreferences("settings", Context.MODE_PRIVATE)
/** Whether that part of the list was unfolded, on this device. */
fun Shell.unfolded(name: String) = prefs.getBoolean(name, false)
fun Shell.unfold(name: String, on: Boolean) = prefs.edit().putBoolean(name, on).apply()

/** Milliseconds that go on while the device sleeps, from some moment. */
fun elapsed() = SystemClock.elapsedRealtime()

/** The system's way back. */
@Composable fun Back(on: Boolean = true, does: () -> Unit) = BackHandler(on, does)
/** Whether the page goes only to be built anew, for a phone that's turned. */
@Composable fun isTurning(): () -> Boolean { val activity = LocalActivity.current; return { activity?.isChangingConfigurations == true } }
@Composable fun screenHigh(): Dp = LocalConfiguration.current.screenHeightDp.dp
/** The window for a computer has a section of its own in the settings. */
@Composable fun OnThisComputer() {}
/** "As on this phone". */
@Composable fun thisDevice() = if (LocalConfiguration.current.smallestScreenWidthDp >= 600) tr("tablet", "планшете") else tr("phone", "телефоне")
@Composable fun StayAwake(on: Boolean) { val view = LocalView.current; DisposableEffect(on) { view.keepScreenOn = on; onDispose { view.keepScreenOn = false } } }

/** Asks for the microphone if it has to; `done` gets whether we have it, and else whether only the settings help now. */
@Composable fun rememberMicLeave(done: (yes: Boolean, forGood: Boolean) -> Unit): () -> Unit {
    val context = LocalShell.current; val activity = LocalActivity.current
    val leave = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { yes ->
        // A plain no needs no word from us; after the second one Android doesn't ask any more, and only the settings help
        done(yes, !yes && activity?.shouldShowRequestPermissionRationale(Manifest.permission.RECORD_AUDIO) != true)
    }
    return { if (context.checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) done(true, false) else leave.launch(Manifest.permission.RECORD_AUDIO) }
}
/** Asks for what the network at home wants (`LocalNetwork.wants`). */
@Composable fun rememberNearLeave(done: () -> Unit): (String) -> Unit { val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { done() }; return { ask.launch(it) } }

/** Twice smaller, as many times: each pixel is the middle of four, none is left out. */
internal fun halved(b: Bitmap, times: Int): Bitmap = (1..times).fold(b) { i, _ -> i.scale(max(1, i.width / 2), max(1, i.height / 2)) }

/** A picture for `room`; an IOException if it isn't one, or has more than `most` pixels. */
internal fun decodePicture(data: ByteArray, room: Room, most: Long): ImageBitmap {
    var times = 0
    val b = ImageDecoder.decodeBitmap(ImageDecoder.createSource(ByteBuffer.wrap(data))) { d, info, _ ->
        val (w, h) = info.size.let { it.width to it.height }
        if (w.toLong() * h > most) throw IOException("too large")
        val to = room.size(w, h); times = Room.halvings(w, h, to)
        if (to != w to h) d.setTargetSize(to.first shl times, to.second shl times)
        if (times > 0) d.allocator = ImageDecoder.ALLOCATOR_SOFTWARE
    }
    // Where it's drawn from, as the decoder itself leaves them
    return (if (times == 0) b else halved(b, times).let { it.copy(Bitmap.Config.HARDWARE, false) ?: it }).asImageBitmap()
}

/** A dialog over everything, the system's bars too. */
internal val wholeScreen = DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)
/** In such a dialog: what's behind isn't darkened by the system, we do that. */
@Composable internal fun NothingBehind() {
    val window = (LocalView.current.parent as? DialogWindowProvider)?.window
    SideEffect { window?.let { it.setDimAmount(0f); WindowCompat.getInsetsController(it, it.decorView).isAppearanceLightStatusBars = false } }
}

internal val exoFiles = FontFamily(
    Font(R.font.exo2_regular), Font(R.font.exo2_italic, style = FontStyle.Italic), Font(R.font.exo2_medium, FontWeight.Medium),
    Font(R.font.exo2_semibold, FontWeight.SemiBold), Font(R.font.exo2_bold, FontWeight.Bold),
)
internal val monoFiles = FontFamily(Font(R.font.jetbrainsmono_regular), Font(R.font.jetbrainsmono_medium, FontWeight.Medium))
