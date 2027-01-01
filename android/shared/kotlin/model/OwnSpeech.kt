package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.security.MessageDigest

/** What the phone itself can do for speech; the tests give another. */
interface Phone {
    /** The library is there for its processor. */
    val able: Boolean get() = false
    /** All it has, in bytes, by Android's word: a phone of 8 GB says some 7.5. */
    val memory: Long get() = 0
    /** Less than this is too little for the model and all else there is. A phone sold with 6 GB says some 5.5; the model takes half a gigabyte, and one of 4 GB ends other apps for that, and then us. */
    val least: Long get() = 5_200_000_000L
    fun room(at: File): Long = Long.MAX_VALUE
    /** What the model is made of. */
    val parts: List<OwnSpeech.Part> get() = OwnSpeech.parts
    fun open(model: File): Ears = throw IOException("no speech here")
    /** The loading is to go on also when the app is out of sight, or was ended. */
    fun later() {}
}

/** GigaAM v4 on this phone: its files on their way here, the model in memory, and whether the phone manages (VoiceModel.swift, SpeechPlace.swift; docs/android-dictation.md). */
class OwnSpeech(private val world: World, private val speech: Speech) {
    enum class Trouble { Memory, Slow }
    class Part(val name: String, val size: Long, val sha: String)

    private val parts = world.phone.parts
    private val size = parts.sumOf { it.size }
    private val home = File(world.disk.speechModels, VERSION)
    private val fresh = File(world.disk.speechModels, "$VERSION.new")
    var model by mutableStateOf(SpeechModel(Speech.OWN, Speech.NAME, "For Russian with English words and technical terms in it. The lightest one, runs on the phone too.",
        "Для русской речи с английскими словами и техническими терминами. Самая лёгкая, работает и на телефоне.", languages, state = if (home.isDirectory) "ready" else "absent", size = size)); private set
    val coming = Coming(world)
    /** What this phone's owner speaks, by the first of the system's languages. */
    val speaks get() = Language.spoken.firstOrNull().let { it == null || it in languages }

    init {
        val k = speech.kept
        if (k.trying) { Log.add("speech: the app ended while it was dictating"); speech.keep(k.copy(trying = false, strained = k.strained + 1)) }
    }

    /** Why it doesn't manage: found out here, not guessed by the phone's name. */
    val trouble get() = if (world.phone.memory < world.phone.least || speech.kept.strained >= 2) Trouble.Memory else if ((speech.kept.pace ?: 0) > SLOW) Trouble.Slow else null
    val troubleText get() = if (trouble == Trouble.Memory) if (DESK) tr("This computer has too little memory for speech recognition.", "Этому компьютеру не хватает памяти для распознавания речи.") else tr("This phone has too little memory for speech recognition.", "Этому телефону не хватает памяти для распознавания речи.")
        else if (DESK) tr("This computer recognizes speech too slowly.", "Этот компьютер распознаёт речь слишком медленно.") else tr("This phone recognizes speech too slowly.", "Этот телефон распознаёт речь слишком медленно.")

    // The loading

    private class Failed(val why: String) : Exception(why)
    private var going: Job? = null
    /** Who says where it's from. */
    private var by: Store? = null
    @Volatile private var got = 0L

    fun load(store: Store) { speech.keep(speech.kept.copy(wanted = true)); go(store); world.phone.later() }
    /** After a break: with a connection, or by Android's word that there's a network. */
    fun goOn(store: Store?) { if (store != null && going?.isActive == true) by = store; if (speech.kept.wanted && !model.ready && going?.isActive != true) go(store) }
    /** Until it's here or can't be. True: it's to be gone on with. */
    suspend fun wait(): Boolean { going?.join(); return speech.kept.wanted }

    private fun go(store: Store?) {
        by = store ?: by
        if (going?.isActive == true) return
        coming.begin(); got = 0
        model = model.copy(state = "loading", done = 0, why = null)
        going = world.scope.launch {
            val shows = launch { while (true) { model = model.copy(done = got); if (got > 0) coming.at(got); delay(300) } }
            try {
                for (p in parts) fetch(p)
                shows.cancel(); model = model.copy(state = "preparing", done = size)
                withContext(world.io) { settle() }
                speech.keep(speech.kept.copy(wanted = false, url = null, token = null))
                Log.add("speech: the model is here")
                // How fast this phone is, before anybody speaks. If that fails, the first dictation says so
                try { using { h -> withContext(line) { repeat(6) { h.silence() } } } } catch (e: CancellationException) { throw e } catch (e: Exception) { Log.add("speech: couldn't be tried: ${e.brief}") }
                model = model.copy(state = "ready")
            } catch (e: Failed) {
                Log.add("speech: the loading failed")
                speech.keep(speech.kept.copy(wanted = false)); model = model.copy(state = "failed", why = e.why)
            } finally { shows.cancel() }
        }
    }

    private suspend fun fetch(p: Part) {
        val file = File(fresh, p.name); val before = parts.takeWhile { it !== p }.sumOf { it.size }; var tries = 0
        while (true) {
            val has = withContext(world.io) { fresh.mkdirs(); file.length() }
            got = before + has
            if (has >= p.size) return
            val lacks = size - got + SPARE - withContext(world.io) { world.phone.room(world.disk.speechModels) }
            if (lacks > 0) throw Failed((lacks / 1_000_000 + 1).let { tr("Not enough space: $it MB more is needed.", "Не хватает места: нужно освободить ещё $it МБ.") })
            val from = speech.kept.url; val token = speech.kept.token
            val status = if (from == null || token == null) { if (address()) continue; 0 } else try { world.net.read("$from$VERSION/${p.name}", token, has) { status, s ->
                if (status == 206 || status == 200) FileOutputStream(file, status == 206).use { out ->
                    // Never more than there should be: what else comes is somebody else's
                    val some = ByteArray(1 shl 16); var at = if (status == 206) has else 0
                    while (at < p.size) { val n = s.read(some, 0, minOf(some.size.toLong(), p.size - at).toInt()); if (n < 0) break; out.write(some, 0, n); at += n; got = before + at }
                    out.fd.sync()
                }
                status
            } } catch (e: RelayError) { Log.add("speech: the loading broke off (${e.brief})"); 0 }
            if (status == 401 || status == 403) speech.keep(speech.kept.copy(url = null, token = null))
            if (status == 404 || status == 416) throw Failed(tr("The download broke off. What's here already stays.", "Загрузка прервалась. То, что уже скачано, сохранится."))
            val now = withContext(world.io) { file.length() }
            if (now >= p.size) continue
            if (now > has) tries = 0
            delay(minOf(1_000L shl tries++.coerceAtMost(5), 30_000))
        }
    }
    /** The computer says where the model is, and gives leave for a day. */
    private suspend fun address(): Boolean {
        val s = by ?: return false
        try {
            val r = s.call("GET", "/api/speech") as? JsonObject; val url = r?.text("url"); val token = r?.text("token")
            if (url == null || token == null) throw Failed(Update.cannot(s.server))
            speech.keep(speech.kept.copy(url = url, token = token)); return true
        } catch (_: RelayError) { return false } catch (e: ServerError) { throw Failed(e.shown) }
    }
    /** Whole and what it should be, or not at all: the folder has its name only then. */
    private fun settle() {
        for (p in parts) {
            val d = MessageDigest.getInstance("SHA-256"); val f = File(fresh, p.name)
            f.inputStream().use { s -> val some = ByteArray(1 shl 16); while (true) { val n = s.read(some); if (n < 0) break; d.update(some, 0, n) } }
            if (d.digest().joinToString("") { "%02x".format(it) } != p.sha) { f.delete(); Log.add("speech: ${p.name} came damaged"); throw Failed(tr("The download came damaged. Try once more.", "Файл скачался с ошибкой. Попробуйте ещё раз.")) }
        }
        home.deleteRecursively()
        if (!fresh.renameTo(home)) throw Failed(tr("The download broke off. What's here already stays.", "Загрузка прервалась. То, что уже скачано, сохранится."))
        world.disk.speechModels.listFiles()?.forEach { if (it != home) it.deleteRecursively() } // one from before
    }

    /** Stops the loading, or removes the model; nothing of it stays. */
    fun remove() {
        speech.keep(speech.kept.copy(wanted = false, url = null, token = null, pace = null, strained = 0))
        val was = going; going = null; model = model.copy(state = "absent", done = 0, why = null)
        world.scope.launch {
            was?.cancelAndJoin(); model = model.copy(state = "absent", done = 0, why = null)
            release(); withContext(world.io) { home.deleteRecursively(); fresh.deleteRecursively() }
            if (going?.isActive == true) going?.cancelAndJoin() // begun anew meanwhile, over what has just been deleted
            if (speech.kept.wanted) go(null)
        }
    }

    // At work

    private val line = world.line()
    /** On `line` only. */
    private var ears: Ears? = null
    private var users = 0
    private var resting: Job? = null
    /** Nobody sees the app: the model's memory is given back as soon as nobody needs it. */
    var away = false
        set(yes) { field = yes; if (yes && users == 0) world.scope.launch { release() } }

    /** One dictation at the model, which is taken into memory if it isn't there. What the block does with it, it does by `feed`. */
    suspend fun <T> using(work: suspend (Hearing) -> T): T {
        users++; resting?.cancel()
        var h: Hearing? = null; var fine = false
        try {
            // On the disk before the memory is taken: the app may be ended for it
            speech.keep(speech.kept.copy(trying = true)); withContext(world.writing) {}
            withContext(line) { h = (ears ?: world.clock().let { t -> world.phone.open(home).also { ears = it; Log.add("speech: the model is in memory after ${world.clock() - t} ms") } }).begin() }
            return work(h!!).also { fine = true }
        } catch (e: CancellationException) { fine = true; throw e } finally {
            withContext(NonCancellable) {
                val pace = withContext(line) { val p = h?.pace; h?.close(); if (!fine) { ears?.close(); ears = null }; p } // one that failed is loaded anew
                users--
                val k = speech.kept
                speech.keep(k.copy(trying = users > 0, strained = if (fine) 0 else k.strained, pace = pace ?: k.pace))
                if (pace != null) Log.add("speech: a step takes $pace ms")
                if (users == 0) { if (away) release() else resting = world.scope.launch { delay(REST); release() } }
            }
        }
    }
    /** The person closes the app, in the middle of a dictation too: that's no sign of too little memory. */
    fun leaves() = speech.keep(speech.kept.copy(trying = false))
    suspend fun feed(h: Hearing, pcm: ByteArray, last: Boolean): String = withContext(line) { if (pcm.isNotEmpty() || last) h.hear(pcm, last); h.text }
    private suspend fun release() = withContext(NonCancellable + line) { if (users == 0) { ears?.close(); ears = null } }

    companion object {
        /** The folder's name on the relay; what's under it never changes. The files as backend/hearing_files.go has them. */
        const val VERSION = "gigaam-v4-rnnt-640-int8"
        val parts = listOf(
            Part("LICENSE", 1061, "d02ed0afc408cb4ed5eb34b233096ad8c3db8b6751cd9385276a6725dbf92925"),
            Part("tokens.e2e.txt", 9982, "4af4f59269ff664ea6a55838b12fa0cb5e07bd5e019202b4d38b3fbc9275e923"),
            Part("v4_rnnt_640ms_e2e_decoder.onnx", 4599971, "9d670e5d65660991c9b4bc634ebbbb1833b7ae2e591bcdf02b64087742fc9012"),
            Part("v4_rnnt_640ms_e2e_joint.onnx", 2712939, "2562c6928dddd340910e8fec75094417d7cbadea7dcea7d4df99892397a19cff"),
            Part("v4_rnnt_640ms_stream_frontend.onnx", 3228803, "ace0f495c4f57cf8c09e1c961e7b811693b26066627bd7e2dddb46548fe2a570"),
            Part("v4_rnnt_640ms_stream_step.int8.onnx", 241144602, "c0eb2185b884ceaef5f0ab79d01f6032591577f1aabbf04b85e7e157436ed69c"),
        )
        val languages = listOf("ru", "en")
        /** A step is 640 ms of sound. One that takes longer than this leaves too little for the rest of the phone, and warm it gets slower. */
        private const val SLOW = 400
        private const val SPARE = 100_000_000L
        private const val REST = 600_000L
    }
}

