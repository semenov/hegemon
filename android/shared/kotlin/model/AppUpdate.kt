package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.security.MessageDigest
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** The system's part of an update; the tests give another. */
interface Installer {
    /** What's released for this device: its name in the list, and the list, beside which its signature lies if there's one to check. */
    val name: String get() = "hegemon-android"
    val list: String get() = "android.txt"
    val ending: String get() = "apk"
    /** Whether the list is ours. Android looks at whose the app itself is, so there the list has no signature. */
    val signed: Boolean get() = false
    fun trusts(list: ByteArray, signature: String): Boolean = false
    /** How much room it all takes, by the file's size: Android makes a copy of its own. */
    fun takes(size: Long): Long = size * 2
    /** Why the last one isn't here though it was installed. Said once. */
    fun trouble(): String? = null
    fun room(at: File): Long = Long.MAX_VALUE
    /** It's this very app, later than the one here, and signed with the same key. Android looks at that too, but says it badly. */
    fun fits(apk: File): Boolean = false
    /** The person has let Lunokod install apps. */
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

    init { world.scope.launch {
        val (here, trouble) = withContext(world.io) { whole() to installer.trouble() }
        if (state == State.None) { if (trouble != null) state = State.Failed(trouble) else if (here != null) state = State.Ready(here.first) }
    } }

    /** What's here whole and later than this app; the rest, that of the last update too, goes. */
    private fun whole(): Pair<String, File>? {
        val all = dir.listFiles().orEmpty().mapNotNull { f -> named.matchEntire(f.name)?.let { it.groupValues[1] to f } }.filter { AppVersion.later(it.first, AppVersion.number) }
        val best = all.filter { it.second.name.endsWith("." + installer.ending) }.maxWithOrNull { a, b -> if (AppVersion.later(a.first, b.first)) 1 else if (AppVersion.later(b.first, a.first)) -1 else 0 }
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
        val said = small("$at/latest/${installer.list}")
        if (installer.signed && said.isNotEmpty() && !withContext(world.io) { installer.trusts(said, small("$at/latest/${installer.list}.sig").decodeToString()) }) { Log.add("update: the list isn't signed"); throw Failed(tr("This version isn't signed with Lunokod's key, so it wasn't installed.", "Эта версия не подписана ключом Lunokod, поэтому она не установлена.")) }
        val r = Regex("""^${installer.name} $line""", RegexOption.MULTILINE).find(said.decodeToString())?.destructured?.let { (v, sha, size) -> Release(v, sha, size.toLong()) }?.takeIf { it.size < MOST && AppVersion.later(it.version, AppVersion.number) }
            ?: throw Failed(tr("There's no newer version to download yet. Try again later.", "Новой версии для загрузки пока нет. Попробуйте позже."))
        val name = "${r.version}-${r.sha.take(16)}"; val part = File(dir, "$name.part"); val file = File(dir, "$name.${installer.ending}")
        if (withContext(world.io) { whole() }?.second == file) return r.version to file
        var got = withContext(world.io) { dir.mkdirs(); if (part.length() > r.size) part.delete(); part.length() }
        val lacks = installer.takes(r.size) - got + SPARE - withContext(world.io) { installer.room(dir) }
        if (lacks > 0) throw Failed((lacks / 1_000_000 + 1).let { tr("Not enough space: $it MB more is needed.", "Не хватает места: нужно освободить ещё $it МБ.") })
        var tries = 0
        while (got < r.size) {
            val before = got
            val status = try { world.net.read("$at/${r.version}/${installer.name}.${installer.ending}", null, before) { status, s ->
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

    /** A list or its signature; empty if there's none. */
    private suspend fun small(url: String): ByteArray = world.net.read(url, null, 0) { status, s -> if (status == 200) {
        val some = ByteArray(10_000); var n = 0; while (n < some.size) { val k = s.read(some, n, some.size - n); if (k < 0) break; n += k }
        some.copyOf(n)
    } else if (status == 404) ByteArray(0) else null } ?: throw RelayError.NoRelay()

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
        val line = """(\d{1,3}\.\d{1,3}\.\d{1,3}) ([0-9a-f]{64}) (\d{1,10})\b"""
        val named = Regex("""(\d+\.\d+\.\d+)-[0-9a-f]{16}\.(apk|tar\.gz|part)""")
        const val MOST = 500_000_000L; const val SPARE = 50_000_000L
    }
}

