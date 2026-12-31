package ai.semenov.hegemon

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.content.pm.PackageInstaller.SessionParams
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.security.MessageDigest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** The system's part of an update; the tests give another. */
interface Installer {
    fun room(at: File): Long = Long.MAX_VALUE
    /** It's this very app, later than the one here, and signed with the same key. Android looks at that too, but says it badly. */
    fun fits(apk: File): Boolean = false
    /** The person has let Hegemon install apps. */
    val allowed: Boolean get() = false
    /** Opens the place where that's done. */
    fun ask() {}
    /** Hands it to the system. If all goes well this app is ended and the new one is there; else `failed` gets why, or null for a "no". */
    fun install(apk: File, failed: (String?) -> Unit) {}
}

/** The app from a file puts a newer one in its own place (docs/android.md, Updating itself). That there is one is the computer's word, `ServerInfo.newerApp`. */
class AppUpdate(private val world: World, private val installer: Installer) {
    sealed interface State {
        data object None : State
        /** `of` is 0 until it's known how much. */
        data class Coming(val got: Long, val of: Long) : State
        /** Here, whole, waiting for a yes to installing at all, or after a no. */
        data class Ready(val version: String) : State
        data class Installing(val version: String) : State
        data class Failed(val why: String) : State
    }

    var state by mutableStateOf<State>(State.None); private set
    val allowed get() = installer.allowed

    private val dir = world.disk.updates
    private var going: Job? = null
    /** The person was sent to the system's settings: back from there it goes on by itself. */
    private var asked = false

    init { world.scope.launch { withContext(world.io) { whole() }?.let { if (state == State.None) state = State.Ready(it.first) } } }

    /** What's here whole and later than this app; the rest, that of the last update too, goes. */
    private fun whole(): Pair<String, File>? {
        val all = dir.listFiles().orEmpty().mapNotNull { f -> named.matchEntire(f.name)?.let { it.groupValues[1] to f } }.filter { AppVersion.later(it.first, AppVersion.number) }
        val best = all.filter { it.second.extension == "apk" }.maxWithOrNull { a, b -> if (AppVersion.later(a.first, b.first)) 1 else if (AppVersion.later(b.first, a.first)) -1 else 0 }
        dir.listFiles().orEmpty().forEach { f -> if (all.none { it.second == f } || best != null && f != best.second) f.delete() }
        return best
    }

    /** Loads it and has it installed. */
    fun go() {
        if (going?.isActive == true || state is State.Installing) return
        state = State.Coming(0, 0)
        going = world.scope.launch {
            try { install(fetch()) }
            catch (e: Failed) { state = State.Failed(e.why) }
            catch (e: RelayError) { Log.add("update: ${e.brief}"); state = State.Failed(e.text) }
            catch (e: IOException) { Log.add("update: ${e.brief}"); state = State.Failed(tr("The download broke off. What's here already stays.", "Загрузка прервалась. То, что уже скачано, сохранится.")) }
        }
    }

    private class Failed(val why: String) : Exception(why)
    private class Release(val version: String, val sha: String, val size: Long)

    private suspend fun fetch(): Pair<String, File> {
        val at = Relay.http(Relay.forCodes) + "/dl"
        val said = world.net.read("$at/latest/android.txt", null, 0) { status, s -> if (status == 200) s.reader().buffered(1_000).readLine().orEmpty() else if (status == 404) "" else null } ?: throw RelayError.NoRelay()
        val r = line.find(said)?.destructured?.let { (v, sha, size) -> Release(v, sha, size.toLong()) }?.takeIf { it.size < MOST && AppVersion.later(it.version, AppVersion.number) }
            ?: throw Failed(tr("There's no newer version to download yet. Try again later.", "Новой версии для загрузки пока нет. Попробуйте позже."))
        val name = "${r.version}-${r.sha.take(16)}"; val part = File(dir, "$name.part"); val file = File(dir, "$name.apk")
        if (withContext(world.io) { whole() }?.second == file) return r.version to file
        var got = withContext(world.io) { dir.mkdirs(); if (part.length() > r.size) part.delete(); part.length() }
        val lacks = r.size * 2 - got + SPARE - withContext(world.io) { installer.room(dir) } // the system makes a copy of its own
        if (lacks > 0) throw Failed((lacks / 1_000_000 + 1).let { tr("Not enough space: $it MB more is needed.", "Не хватает места: нужно освободить ещё $it МБ.") })
        var tries = 0
        while (got < r.size) {
            val before = got
            val status = try { world.net.read("$at/${r.version}/hegemon-android.apk", null, before) { status, s ->
                if (status == 200 || status == 206) FileOutputStream(part, status == 206).use { out ->
                    val some = ByteArray(1 shl 16); var n = if (status == 206) before else 0
                    while (n < r.size) { val k = s.read(some, 0, minOf(some.size.toLong(), r.size - n).toInt()); if (k < 0) break; out.write(some, 0, k); n += k; val now = n; world.scope.launch { if (state is State.Coming) state = State.Coming(now, r.size) } }
                }
                status
            } } catch (e: RelayError) { if (tries >= 5) throw e; Log.add("update: the loading broke off (${e.brief})"); 0 }
            got = withContext(world.io) { part.length() }
            if (status == 404 || tries >= 5) throw IOException("status $status")
            if (got > before) tries = 0 else delay(1_000L shl tries++)
        }
        if (!withContext(world.io) { sum(part) == r.sha }) { withContext(world.io) { part.delete() }; throw Failed(tr("The download came damaged. Try once more.", "Файл скачался с ошибкой. Попробуйте ещё раз.")) }
        if (!withContext(world.io) { part.renameTo(file) }) throw IOException("not renamed")
        Log.add("update: ${r.version} is here")
        return r.version to file
    }

    private fun sum(f: File): String {
        val d = MessageDigest.getInstance("SHA-256")
        f.inputStream().use { s -> val some = ByteArray(1 shl 16); while (true) { val n = s.read(some); if (n < 0) break; d.update(some, 0, n) } }
        return d.digest().joinToString("") { "%02x".format(it) }
    }

    private suspend fun install(it: Pair<String, File>) {
        val (version, file) = it
        if (!withContext(world.io) { installer.fits(file) }) { withContext(world.io) { file.delete() }; Log.add("update: it doesn't fit"); throw Failed(tr("This version can't be put over the one here: it's signed with another key.", "Эту версию нельзя поставить поверх нынешней: она подписана другим ключом.")) }
        if (!installer.allowed) { state = State.Ready(version); return }
        state = State.Installing(version)
        withContext(world.io) { installer.install(file) { why -> world.scope.launch { Log.add("update: not installed"); state = if (why == null) State.Ready(version) else State.Failed(why) } } }
    }

    /** With the yes that's lacking the person goes to the system's settings. Android may end the app as the yes is given: what's loaded stays, and so does the button. */
    fun finish() { if (installer.allowed) go() else { asked = true; installer.ask() } }
    /** The app is on the screen again. */
    fun back() {
        if (asked) { asked = false; if (installer.allowed) go() }
        // The system's question was left without an answer: the button is there again
        val was = state as? State.Installing ?: return
        world.scope.launch { delay(5_000); if (state === was) state = State.Ready(was.version) }
    }

    private companion object {
        val line = Regex("""^hegemon-android (\d{1,3}\.\d{1,3}\.\d{1,3}) ([0-9a-f]{64}) (\d{1,10})\b""")
        val named = Regex("""(\d+\.\d+\.\d+)-[0-9a-f]{16}\.(apk|part)""")
        const val MOST = 500_000_000L; const val SPARE = 50_000_000L
    }
}

class ThisInstaller(private val context: Context) : Installer {
    override fun room(at: File): Long { at.mkdirs(); return at.usableSpace }
    override val allowed get() = context.packageManager.canRequestPackageInstalls()
    override fun ask() = context.startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:${context.packageName}")).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))

    override fun fits(apk: File): Boolean {
        val all = context.packageManager
        val new = all.getPackageArchiveInfo(apk.path, PackageManager.GET_SIGNING_CERTIFICATES) ?: return false; val own = all.getPackageInfo(context.packageName, PackageManager.GET_SIGNING_CERTIFICATES)
        val signed = new.signingInfo?.apkContentsSigners?.toSet()
        return new.packageName == own.packageName && new.longVersionCode > own.longVersionCode && (signed == null || signed == own.signingInfo?.apkContentsSigners?.toSet()) // one that couldn't be read is left to Android
    }

    override fun install(apk: File, failed: (String?) -> Unit) {
        val by = context.packageManager.packageInstaller
        try {
            by.mySessions.forEach { try { by.abandonSession(it.sessionId) } catch (_: SecurityException) {} } // of a time before
            val p = SessionParams(SessionParams.MODE_FULL_INSTALL).apply {
                setAppPackageName(context.packageName); setSize(apk.length())
                if (Build.VERSION.SDK_INT >= 31) setRequireUserAction(SessionParams.USER_ACTION_NOT_REQUIRED) // an app may renew itself without a second question
            }
            val id = by.createSession(p); UpdateSaid.failed = failed
            by.openSession(id).use { s ->
                s.openWrite("hegemon", 0, apk.length()).use { out -> apk.inputStream().use { it.copyTo(out) }; s.fsync(out) }
                val flags = PendingIntent.FLAG_UPDATE_CURRENT or if (Build.VERSION.SDK_INT >= 31) PendingIntent.FLAG_MUTABLE else 0 // the system writes its answer into it
                s.commit(PendingIntent.getBroadcast(context, id, Intent(context, UpdateSaid::class.java), flags).intentSender)
            }
        } catch (e: IOException) { failed(UpdateSaid.why(null)); Log.add("update: ${e.brief}") } catch (e: RuntimeException) { failed(UpdateSaid.why(null)); Log.add("update: ${e.brief}") }
    }
}

/** What the system says to an update: a question to be shown, or why it didn't work. That it did nobody hears: the app is ended. */
class UpdateSaid : BroadcastReceiver() {
    override fun onReceive(context: Context, said: Intent) {
        val status = said.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)
        if (status == PackageInstaller.STATUS_SUCCESS) return
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            @Suppress("DEPRECATION") val question = said.getParcelableExtra<Intent>(Intent.EXTRA_INTENT) ?: return
            context.startActivity(question.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)); return
        }
        Log.add("update: the system's answer is $status")
        failed?.invoke(if (status == PackageInstaller.STATUS_FAILURE_ABORTED) null else why(status))
    }
    companion object {
        @Volatile var failed: ((String?) -> Unit)? = null
        fun why(status: Int?) = when (status) {
            PackageInstaller.STATUS_FAILURE_STORAGE -> tr("There isn't enough space on the phone for the new version.", "На телефоне не хватает места для новой версии.")
            PackageInstaller.STATUS_FAILURE_BLOCKED -> tr("The phone doesn't let the new version be installed: its protection or a rule set on it forbids that.", "Телефон не даёт установить новую версию: это запрещает его защита или заданное на нём правило.")
            else -> tr("Android couldn't install the new version. Try once more.", "Android не смог установить новую версию. Попробуйте ещё раз.")
        }
    }
}
