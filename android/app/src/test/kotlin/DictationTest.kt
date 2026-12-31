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
    private val has = HashMap<String, ByteArrayOutputStream>()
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

    private fun test(most: Int = Dictation.most(1L shl 30), body: suspend TestScope.(Store, OpenChat) -> Unit) = runTest {
        far.answer = ::serve
        Disk(folder.root).save(Disk.Computers(listOf(far.paired), far.id))
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + SupervisorJob()); val d = StandardTestDispatcher(testScheduler)
        val world = World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, mic = { Pretended { currentTime } }, mostSound = most, asksConsent = false)
        val all = Computers(world) { "Anna's phone" }
        try { all.start(); wait(); val s = all.current!!; val c = s.chat("a"); s.enter(c); wait(); body(s, c) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun drafts() = folder.root.resolve("drafts").walkTopDown().filter { it.extension == "json" }.joinToString { it.readText() }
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

    @Test fun notLongerThanTheMemory() = test(most = 96_000) { _, c ->
        c.field.dictation.start(); wait(4_000)
        assertFalse(c.field.dictation.active); assertTrue(c.field.text.startsWith("word1 word2 word3")); assertNotNull(c.field.dictation.error)
    }

    @Test fun whatIsAskedBefore() = test { s, _ ->
        val speech = s.speech
        assertEquals(SpeechAsk.Consent, speech.before(s)); speech.agree(); val n = far.asked("/api/hearing").size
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
