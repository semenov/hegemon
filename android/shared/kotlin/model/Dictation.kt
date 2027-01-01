package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.util.UUID

/**
 * One field's dictation (Dictation.swift): the microphone's sound goes piece by piece to this phone's own model or to the computer (Speech), and each
 * answer has the text so far. The sound stays here until its final text, which for a long one comes in parts (DictationParts), so a lost connection or a server started anew loses nothing; it's never written to the disk. It belongs to the
 * field, not to the screen: a phone that's turned goes on listening.
 */
class Dictation(private val world: World, private val store: Store, private val field: Field) {
    enum class Phase { Idle, Starting, Recording, Finishing }

    var phase by mutableStateOf(Phase.Idle); private set
    val active get() = phase != Phase.Idle
    /** How loud it is now, 0 to 1. Read it only while drawing: it changes twenty times a second. */
    var level by mutableFloatStateOf(0f); private set
    /** The text so far. */
    var heard by mutableStateOf(""); private set
    /** What's in the way of the sound: a call or another app has the microphone. It goes on by itself. */
    var cut by mutableStateOf(false); private set
    /** The computer doesn't answer just now; what's said is kept here and goes there later. */
    var waiting by mutableStateOf(false); private set
    /** The model is being taken into memory, here or there. */
    var preparing by mutableStateOf(false); private set
    /** It couldn't be recognized; all of the sound is still here (`again`, `leave`). `stuckWhy`: the computer's word. */
    var stuck by mutableStateOf(false); private set
    var stuckWhy by mutableStateOf<String?>(null); private set
    var error by mutableStateOf<String?>(null)
    /** By the world's clock. */
    var startedAt by mutableStateOf(0L); private set
    /** Where the words go. */
    var splice by mutableStateOf(Splice()); private set
    /** It has just begun and put Send where the microphone was tapped: a second quick tap is meant for neither. */
    val fresh get() = active && world.clock() - tappedAt < 700
    fun seconds() = ((world.clock() - startedAt) / 1000).coerceAtLeast(0)

    private var tappedAt = 0L
    /** What the first words waited for, in ms after the tap: the log says it once for each dictation. */
    private val marks = LinkedHashMap<String, Long>()
    private fun mark(what: String) { if (what !in marks) marks[what] = world.clock() - tappedAt }
    private var mic: Mic? = null
    private var sound = Sound()
    private var parts = DictationParts.of(world.mostSound)
    private var session = ""
    private var job: Job? = null
    /** The microphone is closed, and all it heard is in `sound`. */
    private var allIn = false
    /** Why the microphone is gone, until the text is there. */
    private var broken: String? = null
    private var word: CompletableDeferred<Boolean>? = null
    private var then: (() -> Unit)? = null
    /** The computer has something of it. */
    private var told = false

    /** The microphone may be used by now. `from`, `to`: what's selected in the field, or the cursor; null is the end. */
    fun start(from: Int? = null, to: Int? = from) {
        if (active) return
        splice = Splice.of(field.text, from, to)
        heard = ""; error = null; sound = Sound(); parts = DictationParts.of(world.mostSound); allIn = false; tappedAt = world.clock(); startedAt = tappedAt; marks.clear()
        session = UUID.randomUUID().toString(); told = false
        phase = Phase.Starting
        world.dictating = this
        job = world.scope.launch {
            launch { recognize() } // at once, with nothing yet: the model is taken into memory meanwhile
            launch { delay(400); preparing = heard.isEmpty() && !answered }
            val m = world.mic(); mic = m
            try { withContext(world.io) { m.open() } } catch (e: MicTrouble) { return@launch fail(e.text) }
            if (phase != Phase.Starting) return@launch
            startedAt = world.clock(); phase = Phase.Recording; mark("microphone")
            listen()
        }
    }
    private var answered = false

    /** Stops the microphone and waits for the final text; `send` comes after it, if all went well. */
    fun finish(send: (() -> Unit)? = null) {
        if (send != null) then = send
        if (phase == Phase.Starting) return cancel()
        if (phase != Phase.Recording) return
        phase = Phase.Finishing
        cut = false; level = 0f
        world.scope.launch { close() }
    }
    private suspend fun close() {
        val m = mic ?: return; val all = sound
        withContext(world.io + NonCancellable) { m.close() }
        all.add(m.take())
        if (all === sound) { mic = null; allIn = true }
    }

    /** These came back into the field: what's being said doesn't take their place. */
    fun precede(words: String) { if (active && words.isNotBlank()) splice = splice.after(words) }

    /** Drops what was said. */
    fun cancel() {
        if (!active) return
        drop()
        over()
        field.typed()
    }
    private fun drop() { val id = session; if (told) store.quietly { call("DELETE", "/api/hearing/$id") } }

    private fun over() {
        mic?.let { m -> world.scope.launch(world.io) { m.close() } }
        mic = null; phase = Phase.Idle; level = 0f; cut = false; waiting = false; preparing = false; answered = false
        stuck = false; stuckWhy = null; broken = null; word = null; then = null; sound = Sound()
        if (world.dictating === this) world.dictating = null
        job?.cancel() // the last thing: it may be this very one
    }

    private fun end(text: String) {
        val why = broken; val next = then
        if (why != null) error = if (text.isEmpty()) why else why + " " + tr("What you said before that is in the text field.", "Сказанное до этого осталось в поле ввода.")
        val words = splice
        over()
        field.said(text, words)
        if (why == null) next?.invoke()
    }
    private fun fail(why: String) { Log.add("dictation: $why"); error = why; val t = heard; val s = splice; drop(); over(); field.said(t, s) }

    // The microphone

    /** Until Stop. On Android whoever has the microphone instead of us (a call, the assistant) leaves ours open and mute; one that breaks is opened anew. */
    private suspend fun listen() {
        var since: Long? = null; var tried = 0L
        while (phase == Phase.Recording) {
            delay(TICK)
            if (phase != Phase.Recording) return
            val m = mic ?: return; val now = world.clock(); val came = m.take()
            if (!m.held && !m.broken && (since == null || came.isNotEmpty())) {
                if (since != null) { sound.add(ByteArray(BYTES / 2)); since = null; cut = false; Log.add("microphone: goes on") } // half a second: a word broken off and the next one don't become one
                sound.add(came); level = level * 0.5f + m.level * 0.5f
                if (sound.size >= world.mostSound) return broke(if (DESK) tr("Recording stopped: no more sound can be held until what you said has become text.", "Запись остановлена: пока сказанное не стало текстом, больше звука не удержать.") else tr("Recording stopped: the phone can't hold more sound until what you said has become text.", "Запись остановлена: пока сказанное не стало текстом, больше звука телефон не удержит."))
                continue
            }
            sound.add(came)
            if (since == null) { since = now; tried = 0; Log.add(if (m.held) "microphone: taken away" else "microphone: no sound") }
            level = 0f
            if (m.held) cut = true
            if (now - since > if (m.held) PATIENCE else EFFORT) return broke(tr("The recording was cut off by a call or another app and couldn't go on.", "Запись прервал звонок или другое приложение, и продолжить её не удалось."))
            if (m.broken && now - tried >= 1_000) {
                if (tried != 0L) cut = true // one that's back at once is told to nobody
                tried = now
                val next = world.mic()
                withContext(world.io) { m.close(); try { next.open() } catch (e: MicTrouble) { Log.add("microphone: ${e.message}") } }
                if (phase == Phase.Recording && mic === m) mic = next else withContext(world.io + NonCancellable) { next.close() }
            }
        }
    }
    /** It's gone for good: what it heard until then is still recognized to the end, and the reason is said with the text. */
    private fun broke(why: String) { Log.add("dictation: $why"); if (sound.size == 0) return fail(why); broken = why; finish() }

    // Who recognizes it

    /** Here or by the computer; one that can't leaves it to the other, which hears all of it from the start. */
    private suspend fun recognize() {
        var here = world.speech.here(store)
        while (if (here) hear() else talk()) { here = !here; Log.add("dictation: goes on ${if (here) "here" else "by the computer"}") }
    }
    /** What's understood so far. Heard again from the start, it's shorter than what's shown until it has caught up. */
    private fun shows(part: String) { val text = parts.with(part); answered = true; preparing = false; if (heard.isEmpty() && text.isNotEmpty() && "words" !in marks) { mark("words"); Log.add("dictation: after the tap, ms: " + marks.entries.joinToString { "${it.key} ${it.value}" }) }; if (text.length >= heard.length && text != heard) { heard = text; field.typed() } }
    /** The person is asked, and the sound stays. True: all of it once more. */
    private suspend fun asked(why: String?): Boolean {
        waiting = false
        Log.add("dictation: stuck")
        if (phase != Phase.Finishing) { phase = Phase.Finishing; cut = false; level = 0f; close() }
        val answer = CompletableDeferred<Boolean>()
        word = answer; stuckWhy = why; stuck = true
        val again = answer.await()
        stuck = false; stuckWhy = null
        if (!again) end(heard)
        return again
    }
    private val done get() = phase == Phase.Finishing && allIn
    /** Up to where this part goes, and whether that's its end. */
    private fun reach(handed: Int): Pair<Int, Boolean> { parts.look(sound, handed); return parts.cut?.let { it to true } ?: (sound.size to done) }
    /** This part's final text. True: another one has begun. */
    private fun partOver(text: String): Boolean {
        if (parts.cut == null) { end(parts.with(text)); return false }
        shows(text); parts.next(text, sound); session = UUID.randomUUID().toString()
        Log.add("dictation: the next part"); return true
    }

    /** On this phone, nothing leaves it. A failure begins from the start with the model loaded anew, the second one is said. */
    private suspend fun hear(): Boolean {
        val own = world.speech.own; var failures = 0; var voice = world.speech.kept.voice
        while (true) {
            try {
                val text = own.using { h ->
                    val gate = VoiceGate(voice); var at = 0; mark("model")
                    while (true) {
                        while (!done && sound.size - at < STEP) delay(TICK)
                        val (all, whole) = reach(at); val to = minOf(all, at + MOUTHFUL); val last = whole && to == all
                        val piece = sound.part(at, to); at = to
                        val voiced = withContext(world.work) { gate.feed(piece, last) }; if (voiced.isNotEmpty()) mark("voice")
                        val text = own.feed(h, voiced, last)
                        if (last) { Log.add("dictation: ${gate.summary}"); gate.voice?.let { voice = it; world.speech.spoke(it) }; return@using text }
                        shows(text)
                    }
                    @Suppress("UNREACHABLE_CODE") ""
                }
                if (partOver(text)) { failures = 0; continue }
                return false
            } catch (e: CancellationException) { throw e } catch (e: Exception) {
                Log.add("dictation: here: ${e.brief}")
                if (++failures < 2) continue
            }
            failures = 0
            if (!asked(null)) return false
        }
    }

    // The computer

    @Serializable private data class Heard(val text: String = "", val have: Int = 0, val final: Boolean = false)

    /** True: this phone is to go on with it. One request at a time, each with all that was said since the last: on a slow connection they're fewer and longer. What's there is what the answer says. */
    private suspend fun talk(): Boolean {
        val speech = world.speech; val model = speech.model; val languages = speech.languages(model).joinToString("-")
        var handed = 0; var failures = 0; var lost: Long? = null; var warm = true
        told = true
        while (true) {
            while (!warm && !done && sound.size - handed < STEP) delay(TICK)
            warm = false
            val (all, whole) = reach(handed); val to = minOf(all, handed + BITE); val last = whole && to == all
            val why: String? = try {
                val piece = sound.part(handed, to)
                val body = withContext(world.work) { buildJsonObject { put("model", model); put("language", languages); put("offset", handed); put("audio", piece.base64()); put("final", last) } }
                val r = store.call("POST", "/api/hearing/$session", body, 40_000).read(Heard.serializer()) ?: throw RelayError.Protocol("no text")
                lost = null; waiting = false
                if (r.final) { if (!partOver(r.text)) return false; handed = 0; failures = 0; continue }
                failures = if (r.have > handed || piece.isEmpty()) 0 else failures + 1
                handed = minOf(r.have, sound.size)
                shows(r.text)
                if (failures <= 3) continue
                null
            } catch (e: ServerError) {
                Log.add("dictation: the computer: ${e.message}")
                failures++; waiting = false; lost = null
                if (e.code == "not_found") handed = 0 // started anew
                if (e.code == "no_model") speech.gone(store) else if (failures < if (e.code == "not_found") 3 else 2) { delay(200); continue }
                e.shown
            } catch (e: RelayError) {
                val since = lost ?: world.clock(); lost = since
                if (speech.spare && world.clock() - since >= 2_000) { waiting = false; return true }
                waiting = true
                if (e.passes && !(phase == Phase.Finishing && world.clock() - since > 12_000)) { delay(1_000); warm = sound.size == 0; continue }
                e.shown
            }
            if (speech.spare) { waiting = false; return true }
            lost = null; failures = 0
            if (!asked(why)) return false
        }
    }
    /** After it failed: all of it once more, or what was understood until then. */
    fun again() { word?.complete(true) }
    fun leave() { then = null; word?.complete(false) }

    companion object {
        /** 16 kHz, mono, 16 bits: bytes a second. */
        const val BYTES = 32_000
        private const val TICK = 50L
        /** What goes at least, 0.15 s of it, and at most. */
        private const val STEP = 4_800
        private const val BITE = 10 * BYTES
        /** Here, after the time the model took to load: the words don't come all at once: a step of the model. */
        private const val MOUTHFUL = BYTES * 16 / 25
        /** How long somebody else may have the microphone: nobody expects to be recorded again after a long call. And how long it's tried when nobody has it. */
        private const val PATIENCE = 120_000L
        private const val EFFORT = 10_000L
        /** How much sound that isn't text yet is held: a third of what the app may have in memory, and a phone may give as little as 192 MB; two hours at most. */
        fun most(memory: Long) = minOf(7_200L * BYTES, memory / 3).toInt() / 2 * 2
    }
}
