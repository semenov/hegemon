package ai.semenov.hegemon

import android.app.Activity
import android.app.KeyguardManager
import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ComponentName
import android.content.ContentProvider
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.database.Cursor
import android.database.MatrixCursor
import android.hardware.biometrics.BiometricManager
import android.hardware.biometrics.BiometricPrompt
import android.net.Uri
import android.os.Build
import android.os.CancellationSignal
import android.os.Handler
import android.os.HandlerThread
import android.os.Looper
import android.os.ParcelFileDescriptor
import android.os.PersistableBundle
import android.os.ProxyFileDescriptorCallback
import android.os.storage.StorageManager
import android.provider.OpenableColumns
import android.view.Window
import android.view.WindowManager
import android.webkit.MimeTypeMap
import androidx.activity.compose.LocalActivity
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.window.DialogWindowProvider
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import java.io.FileNotFoundException
import java.util.UUID
import java.util.WeakHashMap
import java.util.concurrent.ConcurrentHashMap
import kotlin.coroutines.resume
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine

// What secrets want of the system (docs/android-secrets.md); the window on a computer has the same names in desktop/src/main/kotlin/system/OwnSecrets.kt.

/** Whether words can be passed to another app; else only a file, and it's saved. */
internal const val SHARES = true

/** Whether it's the owner who holds the phone: by a finger, a face or the phone's own code. A phone that has no lock opens without a question. */
@Composable internal fun rememberOwner(): suspend () -> Boolean { val activity = LocalActivity.current; return remember(activity) { { activity != null && isOwner(activity) } } }

private suspend fun isOwner(a: Activity): Boolean = if (!a.getSystemService(KeyguardManager::class.java).isDeviceSecure) true else suspendCancellableCoroutine { said ->
    val stop = CancellationSignal(); said.invokeOnCancellation { stop.cancel() }
    val asks = BiometricPrompt.Builder(a).setTitle(tr("Show a secret", "Показать секрет"))
    if (Build.VERSION.SDK_INT >= 30) asks.setAllowedAuthenticators(BiometricManager.Authenticators.BIOMETRIC_WEAK or BiometricManager.Authenticators.DEVICE_CREDENTIAL) else @Suppress("DEPRECATION") asks.setDeviceCredentialAllowed(true)
    asks.build().authenticate(stop, a.mainExecutor, object : BiometricPrompt.AuthenticationCallback() {
        override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult?) { if (said.isActive) said.resume(true) }
        override fun onAuthenticationError(why: Int, words: CharSequence?) { Log.add("the owner wasn't shown: $why"); if (said.isActive) said.resume(false) }
    })
}

/** While `on`, this window is in no screenshot, recording or picture of the recent apps. */
@Composable internal fun Unseen(on: Boolean) {
    val activity = LocalActivity.current; val window = (LocalView.current.parent as? DialogWindowProvider)?.window ?: activity?.window
    DisposableEffect(window, on) {
        if (!on || window == null) return@DisposableEffect onDispose {}
        Covered.add(window); onDispose { Covered.drop(window, activity as? LifecycleOwner) }
    }
}
/** How many things in a window want it unseen. */
private object Covered {
    private val windows = WeakHashMap<Window, Int>(); private val main = Handler(Looper.getMainLooper())
    fun add(w: Window) { windows[w] = (windows[w] ?: 0) + 1; w.addFlags(WindowManager.LayoutParams.FLAG_SECURE) }
    /** Not at once: the value is hidden as the app is left, and the system takes its picture of it just then. So it's when we're in front, and the value is surely off the screen. */
    fun drop(w: Window, of: LifecycleOwner?) { main.postDelayed({
        val at = of?.lifecycle?.currentState
        if (at == null || at == Lifecycle.State.DESTROYED) windows.remove(w)
        else if (!at.isAtLeast(Lifecycle.State.RESUMED)) drop(w, of)
        else { val n = (windows[w] ?: 1) - 1; if (n > 0) windows[w] = n else { windows.remove(w); w.clearFlags(WindowManager.LayoutParams.FLAG_SECURE) } }
    }, 600) }
}

// The clipboard

/** Copied as a secret: the system doesn't show it, and a minute later it's gone. */
internal fun Shell.copySecret(text: String) {
    val mark = UUID.randomUUID().toString()
    getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText(null, text).apply { description.extras = PersistableBundle().apply { putBoolean("android.content.extra.IS_SENSITIVE", true); putString(ClearsClipboard.MARK, mark) } })
    // Android stops an app that isn't before the person, and the clock in it; the job wakes it
    world?.scope?.launch { delay(COPIED); ClearsClipboard.clear(this@copySecret.applicationContext, mark) }
    ClearsClipboard.later(applicationContext, mark)
}
class ClearsClipboard : JobService() {
    override fun onStartJob(p: JobParameters): Boolean { p.extras.getString(MARK)?.let { clear(this, it) }; return false }
    override fun onStopJob(p: JobParameters) = false

    companion object {
        internal const val MARK = "ai.semenov.hegemon.secret"
        internal fun later(c: Context, mark: String) { c.getSystemService(JobScheduler::class.java).schedule(JobInfo.Builder(3, ComponentName(c, ClearsClipboard::class.java)).setMinimumLatency(COPIED).setOverrideDeadline(COPIED + 5_000).setExtras(PersistableBundle().apply { putString(MARK, mark) }).build()) }
        /** Only what's ours. In the background nobody may look what's there: then it's emptied unseen, as password managers do. */
        internal fun clear(c: Context, mark: String) { val board = c.getSystemService(ClipboardManager::class.java); val now = board.primaryClipDescription; if (now == null || now.extras?.getString(MARK) == mark) board.clearPrimaryClip() }
    }
}

// Passed on

/** Over to another app. A file goes from memory, never by way of the disk. */
internal suspend fun Shell.pass(what: Held) { when (what) {
    is Held.Words -> send(what.value)
    is Held.File -> {
        val uri = GivenFiles.hold(packageName, what); world?.scope?.launch { delay(GivenFiles.STAYS); GivenFiles.drop(uri) }
        val send = Intent(Intent.ACTION_SEND).setType(GivenFiles.type(what.name)).putExtra(Intent.EXTRA_STREAM, uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION).apply { clipData = ClipData.newRawUri(null, uri) }
        try { startActivity(Intent.createChooser(send, null).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)) } catch (_: ActivityNotFoundException) { GivenFiles.drop(uri) }
    }
} }

/** Files of the cards, for the app each was given to: in memory, for ten minutes. */
class GivenFiles : ContentProvider() {
    private val line by lazy { Handler(HandlerThread("given").apply { start() }.looper) }
    private fun of(uri: Uri) = uri.pathSegments.firstOrNull()?.let(held::get)

    override fun onCreate() = true
    override fun getType(uri: Uri) = of(uri)?.let { type(it.name) }
    override fun query(uri: Uri, wanted: Array<out String>?, which: String?, with: Array<out String>?, order: String?): Cursor? {
        val f = of(uri) ?: return null; val columns = (wanted ?: arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE)).filter { it == OpenableColumns.DISPLAY_NAME || it == OpenableColumns.SIZE }
        return MatrixCursor(columns.toTypedArray(), 1).apply { addRow(columns.map { if (it == OpenableColumns.SIZE) f.data.size.toLong() else f.name }) }
    }
    override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
        val f = of(uri) ?: throw FileNotFoundException("no longer here")
        if (mode != "r") throw SecurityException("only to read")
        return context!!.getSystemService(StorageManager::class.java).openProxyFileDescriptor(ParcelFileDescriptor.MODE_READ_ONLY, object : ProxyFileDescriptorCallback() {
            override fun onGetSize() = f.data.size.toLong()
            override fun onRead(at: Long, n: Int, into: ByteArray): Int { if (at >= f.data.size) return 0; val k = minOf(n.toLong(), f.data.size - at).toInt(); f.data.copyInto(into, 0, at.toInt(), at.toInt() + k); return k }
            override fun onRelease() {}
        }, line)
    }
    override fun insert(uri: Uri, values: ContentValues?): Uri? = null
    override fun delete(uri: Uri, which: String?, with: Array<out String>?) = 0
    override fun update(uri: Uri, values: ContentValues?, which: String?, with: Array<out String>?) = 0

    companion object {
        internal const val STAYS = 600_000L
        private val held = ConcurrentHashMap<String, Held.File>()
        internal fun hold(app: String, f: Held.File): Uri { val id = UUID.randomUUID().toString(); held[id] = f; return Uri.Builder().scheme("content").authority("$app.given").appendPath(id).appendPath(f.name).build() }
        internal fun drop(uri: Uri) { uri.pathSegments.firstOrNull()?.let(held::remove) }
        internal fun type(name: String) = MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substringAfterLast('.', "").lowercase()) ?: "application/octet-stream"
    }
}
