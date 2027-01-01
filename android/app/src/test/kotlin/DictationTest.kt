package ai.semenov.hegemon

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.ByteArrayOutputStream

/** Dictation through the computer: nothing that was said is lost or goes twice, whatever happens to the connection, the server and the microphone. */
@OptIn(ExperimentalCoroutinesApi::class)
class DictationTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }

    /** Gives a second of sound a second, every sample with its own number. */
    private inner class Pretended(val clock: () -> Long) : Mic {
        var from = -1L; var given = 0; var closed = false
        override val level = 0.5f
        override var held = false
        override var broken = false
        override fun open() { if (opens.removeFirstOrNull() == false) { broken = true; throw MicTrouble("no microphone", "none") }; from = clock(); mics += this }
        override fun close() { if (!closed) rest = take(); closed = true }
        private var rest = ByteArray(0)
        override fun take(): ByteArray {
            if (closed) return rest.also { rest = ByteArray(0) }
            if (from < 0 || broken) return ByteArray(0)
            val to = ((clock() - from) * 16).toInt(); val b = ByteArray((to - given) * 2) { i -> ((given + i / 2) shr (8 * (i % 2))).toByte() }
            given = to
            return if (held) ByteArray(0) else b
        }
    }
    private val mics = ArrayList<Pretended>()
    private val opens = ArrayDeque<Boolean>()

    /** What the computer has heard, by dictation. A word for each second. */
    private val has = LinkedHashMap<String, ByteArrayOutputStream>()
    private var models = """[{"id":"gigaam-v4","name":"GigaAM v4","languages":["ru","en"],"state":"ready","size":292000000},{"id":"multi","name":"Multi","languages":["de","fr"],"several":true,"state":"absent","size":847000000}]"""
    private var instead: ((JsonObject) -> Pair<Int, String>?)? = null
    private fun words(n: Int) = (1..n / 32_000).joinToString(" ") { "word$it" }
    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? {
        val path = m.text("path")!!
        return when {
            path == "/chats" -> 200 to "{}".also { w.say("""{"t":"list","rev":1,"chats":[{"id":"a"}]}""") }
            path == "/chats/a" -> 200 to "{}".also { if (m.text("method") == "SUB") w.say("""{"t":"snap","chat":"a","seq":5,"items":[],"state":{},"meta":{"id":"a","project":"p"}}""") }
            path == "/api/projects" -> 200 to "[]"
            path == "/api/version" -> 200 to """{"api":16,"can":["worked_out","hearing","hearing_models"]}"""
            path == "/api/speech" -> 200 to """{"url":"https://r/v1/model/","token":"$leave"}"""
            path == "/api/hearing" -> 200 to """{"models":$models}"""
            path.startsWith("/api/hearing/") && m.text("method") == "POST" -> instead?.invoke(m) ?: hear(path, m.obj("body")!!)
            else -> 200 to """{"ok":true}"""
        }
    }
    private fun hear(id: String, b: JsonObject): Pair<Int, String> {
        val from = b.int("offset")!!; val audio = b.bytes("audio")!!; val had = has.getOrPut(id) { if (from > 0) return 404 to """{"code":"not_found","error":"This dictation has ended"}"""; ByteArrayOutputStream() }
        assertTrue("a gap in the sound", from <= had.size())
        if (from + audio.size > had.size()) had.write(audio, had.size() - from, from + audio.size - had.size())
        val final = (b["final"] as JsonPrimitive).booleanOrNull == true
        return 200 to """{"text":"${words(had.size())}${if (final) "." else ""}","have":${had.size()},"final":$final}"""
    }
    private val pieces get() = far.asked.filter { it.text("path")!!.startsWith("/api/hearing/") && it.text("method") == "POST" }.map { it.obj("body")!! }
    /** All of the sound, in its order, none of it twice. */
    private fun whole(b: ByteArray, seconds: IntRange) { assertTrue("${b.size / 32_000} s", b.size / 32_000 in seconds); assertArrayEquals(ByteArray(b.size) { i -> ((i / 2) shr (8 * (i % 2))).toByte() }, b) }

    private fun test(most: Int = Dictation.most(1L shl 30), phone: Phone = object : Phone {}, body: suspend TestScope.(Store, OpenChat) -> Unit) = runTest {
        far.answer = ::serve
        Disk(folder.root).save(Disk.Computers(listOf(far.paired), far.id))
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + SupervisorJob()); val d = StandardTestDispatcher(testScheduler)
        val world = World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, mic = { Pretended { currentTime } }, mostSound = most, asksConsent = false, phone = phone)
        val all = Computers(world) { "Anna's phone" }
        try { all.start(); wait(); val s = all.current!!; val c = s.chat("a"); s.enter(c); wait(); body(s, c) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun drafts() = folder.root.resolve("drafts").walkTopDown().filter { it.extension == "json" }.joinToString { it.readText() }

    // On the phone itself

    private var leave = "t"
    private val files = mapOf("a.txt" to ByteArray(10) { 1 }, "b.onnx" to ByteArray(3_000) { it.toByte() })
    /** Hears a word in each second, and says what it was given. */
    private inner class Able(override val memory: Long = 7_500_000_000, var takes: Int? = 100) : Phone {
        override val able = true
        override val parts = files.map { (n, b) -> OwnSpeech.Part(n, b.size.toLong(), java.security.MessageDigest.getInstance("SHA-256").digest(b).joinToString("") { "%02x".format(it) }) }
        var space = 1L shl 40; var fails = 0; var opened = 0; var closed = 0; var over = 0; val heard = ArrayList<ByteArrayOutputStream>()
        override fun room(at: java.io.File) = space
        override fun open(model: java.io.File): Ears = object : Ears {
            init { opened++; assertTrue(model.resolve("b.onnx").length() == 3_000L) }
            override fun close() { closed++ }
            override fun begin() = object : Hearing {
                val all = ByteArrayOutputStream().also { heard += it }; var end = false
                override fun hear(pcm: ByteArray, last: Boolean) { if (fails > 0 && all.size() > 32_000) { fails--; throw IllegalStateException("broke") }; all.write(pcm); end = last }
                override fun silence() {}
                override val text get() = words(all.size()) + if (end) "." else ""
                override val pace get() = takes
                override fun close() { over++ }
            }
        }
    }
    private fun shelve() { for ((n, b) in files) far.shelf["https://r/v1/model/${OwnSpeech.VERSION}/$n"] = b }
    private fun put() { val d = folder.root.resolve("speech/${OwnSpeech.VERSION}").apply { mkdirs() }; for ((n, b) in files) d.resolve(n).writeBytes(b) }
    private val byComputer get() = far.asked.any { it.text("path")!!.startsWith("/api/hearing/") }

    @Test fun loadedAndHeardHere() { shelve(); val phone = Able(); test(phone = phone) { s, c ->
        val own = s.speech.own; far.gives = 1_000
        assertEquals(SpeechAsk.Fetch, s.speech.before(s)); own.load(s); wait(500); assertEquals(SpeechAsk.Loading, s.speech.before(s)); wait(10_000)
        assertEquals("goes on where it broke off", listOf("a.txt" to 0L, "b.onnx" to 0L, "b.onnx" to 1_000L, "b.onnx" to 2_000L), far.reads)
        assertEquals("ready", own.model.state); assertEquals(100, s.speech.kept.pace); assertFalse(s.speech.kept.wanted); assertNull(s.speech.kept.token); assertEquals(SpeechAsk.Go, s.speech.before(s))
        far.online = false; far.wires.forEach { it.close() }; wait(100)
        val d = c.field.dictation; d.start(); wait(2_600); assertEquals("without the network", "word1 word2", d.heard); assertFalse(d.waiting)
        wait(600); d.finish(); wait(500); assertEquals("word1 word2 word3.", c.field.text); assertFalse(byComputer); assertFalse(s.speech.kept.trying)
        assertEquals("every session is closed", phone.heard.size, phone.over); assertEquals("in memory for the next one", 1 to 0, phone.opened to phone.closed)
        wait(700_000); assertEquals("and not for ever", 1, phone.closed)
    } }

    @Test fun damagedAndNoRoom() { shelve(); val phone = Able(); test(phone = phone) { s, _ ->
        val own = s.speech.own; val url = far.shelf.keys.first { it.endsWith("onnx") }
        far.shelf[url] = ByteArray(3_000); own.load(s); wait(3_000)
        assertEquals("failed", own.model.state); assertTrue(own.model.why!!.contains("damaged")); assertFalse(folder.root.resolve("speech/${OwnSpeech.VERSION}").exists()); assertEquals(0, phone.opened)
        far.shelf[url] = files.getValue("b.onnx"); far.reads.clear(); own.load(s); wait(3_000)
        assertEquals("only the damaged one anew", listOf("b.onnx" to 0L), far.reads); assertEquals("ready", own.model.state)
        own.remove(); wait(); assertEquals("absent", own.model.state); assertEquals(0, folder.root.resolve("speech").listFiles()!!.size); assertEquals(1, phone.closed)
        phone.space = 5_000_000; own.load(s); wait(1_000); assertTrue(own.model.why, own.model.why!!.contains("96 MB more"))
    } }

    @Test fun aLeaveThatRanOutAndAStop() { shelve(); test(phone = Able()) { s, _ ->
        val own = s.speech.own; leave = "old"; own.load(s); wait(2_500); assertEquals("loading", own.model.state)
        leave = "t"; wait(20_000); assertEquals("ready", own.model.state)
        own.remove(); wait(); far.gives = 100; own.load(s); wait(1_500); own.remove(); wait(); val n = far.reads.size; wait(60_000)
        assertEquals("absent", own.model.state); assertEquals("nothing goes on", n, far.reads.size); assertEquals(0, folder.root.resolve("speech").listFiles()!!.size)
    } }

    @Test fun goesOnAfterTheAppWasEnded() { shelve(); Disk(folder.root).saveSpeech(Speech.Kept(wanted = true, url = "https://r/v1/model/", token = "t")); test(phone = Able()) { s, _ -> wait(3_000); assertEquals("ready", s.speech.own.model.state) } }

    @Test fun failsOnceAndTwice() { put(); val phone = Able(); test(phone = phone) { _, c ->
        val d = c.field.dictation; phone.fails = 1; d.start(); wait(3_600); assertEquals("word1 word2 word3", d.heard); assertFalse(d.stuck); assertEquals("loaded anew", 2, phone.opened)
        d.cancel(); wait(); phone.fails = 2; d.start(); wait(5_000); assertTrue(d.stuck); assertNull(d.stuckWhy)
        d.again(); wait(500); assertFalse(d.active); assertEquals("the microphone stopped there, and all it heard is in the text", "word1.", c.field.text); assertEquals(phone.heard.size, phone.over)
    } }

    @Test fun aWeakPhone() { shelve(); test(phone = Able(memory = 3_800_000_000)) { s, c ->
        assertEquals(SpeechAsk.Weak, s.speech.before(s)); assertEquals(OwnSpeech.Trouble.Memory, s.speech.own.trouble)
        s.speech.choose(Speech.Place.Computer); assertEquals(SpeechAsk.Go, s.speech.before(s)); c.field.dictation.start(); wait(1_200); assertTrue(byComputer); c.field.dictation.cancel()
        s.speech.choose(Speech.Place.Phone); assertEquals("chosen all the same", SpeechAsk.Fetch, s.speech.before(s))
    } }

    @Test fun aSlowPhone() { put(); val phone = Able(takes = 900); test(phone = phone) { s, c ->
        val d = c.field.dictation; d.start(); wait(1_200); d.finish(); wait(500); assertFalse(byComputer)
        assertEquals(OwnSpeech.Trouble.Slow, s.speech.own.trouble); assertEquals(SpeechAsk.Weak, s.speech.before(s))
        s.speech.choose(Speech.Place.Phone); phone.takes = 90; d.start(); wait(1_200); d.finish(); wait(500); assertNull("faster now", s.speech.own.trouble)
    } }

    @Test fun endedInTheMiddleTwice() { put(); Disk(folder.root).saveSpeech(Speech.Kept(trying = true, strained = 1)); test(phone = Able()) { s, _ -> assertEquals(OwnSpeech.Trouble.Memory, s.speech.own.trouble); assertEquals(SpeechAsk.Weak, s.speech.before(s)) } }

    @Test fun oneWhoHasTheComputerKeepsIt() { shelve(); Disk(folder.root).saveSpeech(Speech.Kept(agreed = true)); test(phone = Able()) { s, _ -> assertEquals(SpeechAsk.Go, s.speech.before(s)); assertEquals(Speech.Place.Computer, s.speech.ownPlace(s)) } }

    @Test fun thePhoneStepsInForTheComputer() { put(); Disk(folder.root).saveSpeech(Speech.Kept(agreed = true)); test(phone = Able()) { s, c ->
        val d = c.field.dictation; d.start(); wait(1_500); assertTrue(byComputer); assertEquals("word1", d.heard)
        far.online = false; far.wires.forEach { it.close() }; wait(8_000); assertTrue(d.heard, d.heard.startsWith("word1 word2 word3")); assertFalse(d.waiting)
        d.finish(); wait(1_000); assertFalse(d.active); assertTrue(c.field.text.endsWith("."))
    } }

    @Test fun theGate() {
        fun tone(ms: Int, loud: Int) = ByteArray(ms * 32) { i -> val v = if (i / 2 % 32 < 16) loud else -loud; (v shr (8 * (i % 2))).toByte() }
        fun through(b: ByteArray, by: Int) = VoiceGate().let { g -> val o = ByteArrayOutputStream(); var at = 0; while (true) { val to = minOf(at + by, b.size); o.write(g.feed(b.copyOfRange(at, to), to == b.size)); at = to; if (at == b.size) break }; o.toByteArray() }
        val said = tone(1_000, 3_000); val hush = tone(5_000, 10)
        assertArrayEquals("too quiet all through: all of it", hush, through(hush, 4_800))
        val one = through(hush + said + hush, 4_800)
        assertEquals("the lead, the voice, its tail and a second of pure silence", (300 + 1_000 + 800 + 1_000) * 32, one.size); assertArrayEquals(said, one.copyOfRange(9_600, 9_600 + said.size))
        assertArrayEquals("whatever the pieces", one, through(hush + said + hush, 77_776))
        val two = through(tone(200_000, 10) + said, 4_800); assertEquals("after a long silence too", (300 + 1_000) * 32, two.size); assertArrayEquals(said, two.copyOfRange(9_600, two.size))
        assertArrayEquals("the click isn't a voice", tone(150, 9_000), through(tone(150, 9_000), 4_800))
    }
    /** The film in the room is 30 dB below the speaker, whatever the phone makes of both. */
    @Test fun theGateGoesByTheVoice() {
        fun tone(ms: Int, db: Int) = (32768 * Math.pow(10.0, db / 20.0)).toInt().let { loud -> ByteArray(ms * 32) { i -> val v = if (i / 2 % 32 < 16) loud else -loud; (v shr (8 * (i % 2))).toByte() } }
        fun through(g: VoiceGate, b: ByteArray): ByteArray { val o = ByteArrayOutputStream(); for (at in b.indices step 4_800) { val to = minOf(at + 4_800, b.size); o.write(g.feed(b.copyOfRange(at, to), to == b.size)) }; return o.toByteArray() }
        fun ms(b: ByteArray) = b.size / 32
        val hush = tone(300, -80)
        for (more in listOf(-12, 0, 12, 20)) {
            val g = VoiceGate(); val film = tone(5_000, -65 + more); val said = tone(3_000, -35 + more)
            assertEquals("the film after the voice, $more", 3_300 + 800 + 1_000 + 300 + 3_000, ms(through(g, hush + said + film + said))); assertEquals(-35.0 + more, g.voice!!, 0.5)
            assertEquals("quieter words of the same voice, $more", 300 + 3_000 + 2_000 + 3_000, ms(through(VoiceGate(), hush + said + tone(2_000, -51 + more) + said)))
        }
        val film = tone(2_000, -45); val said = tone(1_000, -15)
        assertEquals("not known yet: it stays", 3_300, ms(through(VoiceGate(), hush + film + said)))
        assertEquals("known from before: only the lead of it", 1_300, ms(through(VoiceGate(-15.0), hush + film + said)))
        assertEquals("quieter than ever, for long: all of it", 5_300, ms(through(VoiceGate(-15.0), hush + tone(5_000, -45))))
        assertEquals("quieter than ever, and short: all of it at the end", 2_300, ms(through(VoiceGate(-15.0), hush + film)))
    }
    @Test fun theVoiceIsRemembered() { put(); val disk = Disk(folder.root); disk.saveSpeech(Speech.Kept(voice = -20.0)); test(phone = Able()) { s, _ -> s.speech.spoke(-30.0); wait(200); assertEquals(-23.0, disk.speech()!!.voice!!, 0.01) } }
    @Test fun bytesInTheWords() { assertEquals("Да, €5 x", Giga.written(listOf("▁Да", ",", "▁", "<0xE2>", "<0x82>", "<0xAC>", "5", "<unk>", "▁x"), (0..8).toList())) }

    @After fun back() { Language.spoken = emptyList() }

    @Test fun wordsComeAsOneSpeaks() = test { _, c ->
        val d = c.field.dictation
        d.start(); wait(2_500)
        assertEquals(Dictation.Phase.Recording, d.phase); assertEquals("word1 word2", d.heard); assertEquals("", c.field.text)
        assertTrue("kept as it comes", drafts().contains("word1 word2"))
        wait(700); d.finish(); wait(500)
        assertFalse(d.active); assertEquals("word1 word2 word3.", c.field.text); assertNull(d.error); assertTrue(mics.single().closed)
        whole(has.values.single().toByteArray(), 3..3)
        assertEquals("the first one warms it up", "", pieces.first().text("audio")); assertEquals("gigaam-v4", pieces.first().text("model"))
    }

    @Test fun sentRightAway() = test { _, c ->
        c.field.state.setTextAndPlaceCursorAtEnd("Look:")
        c.field.dictation.start(); wait(1_200); c.field.dictation.finish(c::send); wait(500)
        assertEquals("Look: word1.", far.asked("/api/chats/a/messages").single().obj("body")!!.text("text")); assertEquals("", c.field.text)
    }

    /** A message taken back meanwhile stands before what's said. */
    @Test fun somethingCameBack() = test { _, c ->
        c.field.dictation.start(); wait(1_500)
        c.field.putBack(Field.Taken("Taken back", emptyList(), emptyList())); wait()
        assertTrue(drafts().contains("Taken back") && drafts().contains("word1"))
        c.field.dictation.finish(); wait(500)
        assertEquals("Taken back\n\nword1.", c.field.text)
    }

    @Test fun dropped() = test { _, c ->
        c.field.state.setTextAndPlaceCursorAtEnd("Was here"); c.field.typed()
        c.field.dictation.start(); wait(1_500); c.field.dictation.cancel(); wait()
        assertEquals("Was here", c.field.text); assertFalse(drafts().contains("word1")); assertTrue(mics.single().closed)
        assertEquals("DELETE", far.asked.last { it.text("path")!!.startsWith("/api/hearing/") }.text("method"))
        c.field.dictation.start(); wait(1_100); assertEquals("a new one hears nothing of the old", "word1", c.field.dictation.heard)
    }

    /** The network is gone for a while, then the server is started anew and has forgotten it. */
    @Test fun nothingIsLost() = test { _, c ->
        val d = c.field.dictation
        d.start(); wait(2_000)
        far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks(); wait(8_000)
        assertTrue(d.waiting); assertEquals(Dictation.Phase.Recording, d.phase)
        far.online = true; far.refuses = null; has.clear(); wait(12_000)
        assertFalse(d.waiting)
        d.finish(); wait(2_000)
        assertFalse(d.active); assertEquals(1, has.size); whole(has.values.single().toByteArray(), 21..22); assertTrue(c.field.text.startsWith("word1 word2") && c.field.text.endsWith("."))
        assertTrue("ten seconds at once at most", pieces.maxOf { it.bytes("audio")!!.size } <= 320_000)
    }

    @Test fun theComputerCannot() = test { s, c ->
        val d = c.field.dictation; instead = { 503 to """{"error":"Speech recognition failed on the computer"}""" }
        s.speech.refresh(s); d.start(); wait(3_000)
        assertTrue(d.stuck); assertEquals("Speech recognition failed on the computer", d.stuckWhy); assertTrue(mics.single().closed)
        val n = mics.single().given
        instead = null; d.again(); wait(1_000)
        assertFalse(d.active); assertEquals(n * 2, has.values.single().size())
        // Or it's left as it is
        d.start(); wait(1_500); instead = { 409 to """{"code":"no_model","error":"The speech model isn't on the computer"}""" }; wait(1_000)
        assertTrue(d.stuck); assertEquals("absent", s.speech.state(s)!!.state); d.leave(); wait()
        assertFalse(d.active); assertTrue(c.field.text.contains("word1"))
    }

    @Test fun stoppedWithoutAConnection() = test { _, c ->
        val d = c.field.dictation; d.start(); wait(1_500); far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks()
        wait(500); d.finish(c::send); wait(40_000)
        assertTrue(d.stuck); assertTrue(far.asked("/api/chats/a/messages").isEmpty())
        far.online = true; far.refuses = null; d.again(); wait(5_000)
        assertFalse(d.active); assertEquals("sent, as was asked", 1, far.asked("/api/chats/a/messages").size)
    }

    /** A call: the microphone is open and mute. */
    @Test fun aCall() = test { _, c ->
        val d = c.field.dictation; d.start(); wait(1_000); mics[0].held = true; wait(30_000)
        assertTrue(d.cut); assertEquals(Dictation.Phase.Recording, d.phase)
        mics[0].held = false; wait(1_000)
        assertFalse(d.cut); assertEquals(1, mics.size)
        val had = has.values.single().size(); assertTrue("two seconds and the half between: $had", had in 70_000..82_000)
        mics[0].held = true; wait(121_000)
        assertFalse(d.active); assertNotNull(d.error); assertTrue(d.error!!.contains("text field")); assertTrue(c.field.text.startsWith("word1"))
    }

    @Test fun theMicrophoneBreaks() = test { _, c ->
        val d = c.field.dictation; d.start(); wait(1_000); mics[0].broken = true; wait(300)
        assertFalse("back at once: nobody is told", d.cut); assertEquals(2, mics.size); assertTrue(mics[0].closed); wait(1_000); assertTrue(has.values.single().size() > 70_000)
        repeat(20) { opens += false }; mics[1].broken = true; wait(2_500); assertTrue(d.cut); wait(9_000)
        assertFalse(d.active); assertNotNull(d.error); assertTrue(c.field.text.startsWith("word1"))
        opens.clear(); opens += false; d.start(); wait(); assertFalse(d.active); assertEquals("no microphone", d.error)
    }

    /** The sound that isn't text yet fills the memory: said, and all of it is in the text once the computer is back. */
    @Test fun notLongerThanTheMemory() = test(most = 96_000) { _, c ->
        val d = c.field.dictation; d.start(); wait(500); far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks(); wait(3_500)
        assertEquals(Dictation.Phase.Finishing, d.phase); far.online = true; far.refuses = null; wait(6_000)
        assertFalse(d.active); assertTrue(d.error!!.contains("Recording stopped") && d.error!!.contains("text field")); whole(joined(), 3..3)
    }

    private fun joined() = has.values.fold(ByteArray(0)) { a, b -> a + b.toByteArray() }
    /** Longer than the computer takes at once, and than the memory holds: heard in parts, nothing lost between them. */
    @Test fun longInParts() = test(most = 20 * 32_000) { _, c ->
        val d = c.field.dictation; d.start(); wait(25_000); assertTrue("goes on", d.phase == Dictation.Phase.Recording && has.size == 3)
        val before = d.heard; far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks(); wait(5_000); assertEquals(before, d.heard); far.online = true; far.refuses = null
        wait(10_000); d.finish(); wait(2_000)
        assertFalse(d.active); assertNull(d.error); whole(joined(), 40..41); assertTrue(has.values.all { it.size() <= 13 * 32_000 })
        assertEquals("each part's text once", has.values.joinToString(" ") { words(it.size()) + "." }, c.field.text)
    }
    @Test fun longInPartsHere() { put(); val phone = Able(); test(most = 20 * 32_000, phone = phone) { _, c ->
        val d = c.field.dictation; d.start(); wait(15_000); phone.fails = 1; wait(10_000); d.finish(); wait(1_000)
        assertFalse(d.active); assertNull(d.error); assertFalse(byComputer); assertEquals(phone.heard.size, phone.over)
        assertEquals("of the one that broke only its part anew", "word1 word2", c.field.text.substringBefore(" word3")); assertEquals(3, c.field.text.count { it == '.' })
    } }
    @Test fun whereAPartEnds() {
        fun tone(s: Double, loud: Int) = ByteArray((s * 32_000).toInt()) { i -> val v = if (i / 2 % 40 < 20) loud else -loud; (v shr (8 * (i % 2))).toByte() }
        fun sound(vararg b: ByteArray) = Sound().also { s -> b.forEach(s::add) }
        fun parts() = DictationParts(320_000, 160_000)
        val all = sound(tone(12.0, 3_000), tone(1.0, 5), tone(1.0, 3_000)); val was = all.part(0, all.size); val p = parts(); p.look(all, 0); val cut = p.cut!!
        assertTrue("in the pause: $cut", cut in 384_000..416_000 && cut % 2 == 0); p.next("one", all); assertArrayEquals(was.copyOfRange(cut, was.size), all.part(0, all.size)); assertEquals("one two", p.with("two")); assertEquals("one", p.with(""))
        val early = parts(); early.look(sound(tone(14.9, 3_000)), 0); assertNull(early.cut)
        val none = parts(); none.look(sound(tone(16.0, 3_000)), 0); assertEquals("without a pause", 480_000, none.cut)
        val late = parts(); late.look(sound(tone(12.0, 3_000), tone(1.0, 5)), 414_000); assertEquals("heard already", 414_000, late.cut)
    }

    @Test fun whatIsAskedBefore() = test { s, _ ->
        val speech = s.speech
        assertEquals(SpeechAsk.Consent, speech.before(s)); speech.agree(s); val n = far.asked("/api/hearing").size
        assertEquals(SpeechAsk.Go, speech.before(s)); assertEquals("the first words wait for nobody", n, far.asked("/api/hearing").size)
        Language.spoken = listOf("de", "en"); assertEquals("de", (speech.before(s) as SpeechAsk.Suited).language)
        speech.pick("multi"); assertEquals("multi", (speech.before(s) as SpeechAsk.Download).model.id)
        models = models.replace("absent", "loading"); speech.refresh(s); assertEquals(SpeechAsk.Loading, speech.before(s))
        speech.speak(listOf("de", "fr"), "multi"); wait()
        val kept = Disk(folder.root).speech()!!
        assertEquals("multi", kept.model); assertTrue(kept.agreed); assertEquals(listOf("de", "fr"), kept.languages["multi"]); assertEquals(2, kept.said.values.single().size)
    }

    @Test fun whereTheWordsGo() {
        fun put(text: String, said: String, from: Int?, to: Int? = from) = Splice.of(text, from, to).let { it.text(it.fit(said)) }
        assertEquals("Said." to 5, put("", "Said.", null))
        assertEquals("Look: Said." to 11, put("Look:", "Said.", 5))
        assertEquals("Купить молоко и хлеб" to 13, put("Купить и хлеб", "Молоко.", 6))
        assertEquals("Поехать в США завтра" to 13, put("Поехать в завтра", "США.", 9))
        assertEquals("Ask Claude about it" to 10, put("Ask him about it", "Claude.", 4, 7))
        assertEquals("Первое. Второе. Третье." to 15, put("Первое. Третье.", "Второе.", 7))
    }
}
