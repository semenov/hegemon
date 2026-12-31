package ai.semenov.hegemon

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.JsonObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

/** What's written here: on its way, not sent, after the app was ended, answers to questions. Nothing of it is lost, and nothing goes twice. */
@OptIn(ExperimentalCoroutinesApi::class)
class WritingTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    /** The card before the first words to an agent (Consent). */
    private var asksConsent = false
    private lateinit var world: World
    private var engine = "claude"
    /** What the computer has of the chat. */
    private var items = """{"id":"t1","kind":"text","state":"done","text":"Now?\n\n- → Yes\n- → No","question":"Now?","replies":["Yes","No"],"tail":"Now?\n\n- → Yes\n- → No"},{"id":"a1","kind":"ask","state":"pending","request_id":"r1","tool":"Bash","input":{"command":"ls"}}"""
    private val messages get() = far.asked("/api/chats/a/messages").map { it.obj("body")!! }
    private var takes: ((JsonObject) -> Pair<Int, String>?)? = null

    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? = when (m.text("path")) {
        "/chats" -> 200 to "{}".also { w.say("""{"t":"list","rev":1,"chats":[{"id":"a","engine":"$engine"}],"start":{"engine":"$engine"}}""") }
        "/chats/a" -> 200 to "{}".also { if (m.text("method") == "SUB" && m.obj("body")!!.long("after") == 0L) w.say("""{"t":"snap","chat":"a","seq":5,"items":[$items],"state":{},"meta":{"id":"a","engine":"$engine","project":"p","holds":true,"questions":[{"id":"t1","text":"Now?","replies":["Yes","No"]}]},"earlier":2}""") }
        "/api/projects" -> 200 to "[]"
        else -> takes?.invoke(m) ?: (200 to """{"ok":true,"id":"new"}""")
    }
    private fun test(body: suspend TestScope.(Store) -> Unit) = runTest {
        far.answer = ::serve
        Disk(folder.root).save(Disk.Computers(listOf(far.paired), far.id))
        app(body)
    }
    /** So much later by the clock on the wall. */
    private var later = 0L
    /** The app from its start to its end, which comes without a word. */
    private suspend fun TestScope.app(body: suspend TestScope.(Store) -> Unit) {
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + SupervisorJob()); val d = StandardTestDispatcher(testScheduler)
        world = World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, asksConsent = asksConsent, now = { currentTime + later })
        val all = Computers(world) { "Anna's phone" }
        try { all.start(); wait(); body(all.current!!) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun TestScope.opened(s: Store) = s.chat("a").also { s.enter(it); it.model.seen = true; it.front = true; wait() }
    private fun OpenChat.type(s: String) { field.state.setTextAndPlaceCursorAtEnd(s); field.typed() }
    private fun files(what: String) = folder.root.resolve(what).walkTopDown().filter { it.extension == "json" }.map { it.readText() }.toList()
    private val OpenChat.last get() = model.boxes.last().item

    @Test fun aMessageOnItsWay() = test { s ->
        val c = opened(s)
        assertTrue(c.model.loaded); assertEquals(1, far.asked("/api/chats/a/read").size)
        c.type("Paint it"); wait()
        assertTrue(files("drafts").single().contains("Paint it"))
        takes = { m -> if (m.text("path")!!.endsWith("messages")) { assertTrue("on the disk before it goes", files("outbox").single().contains("Paint it")); null.also { silent = true } } else null }
        c.send()
        assertEquals("sending", c.last.state); assertEquals("", c.field.text)
        wait()
        assertTrue(files("drafts").isEmpty())
        val id = messages.single().text("client_id")!!
        assertEquals("shown under the question", "t1", messages.single().text("shown"))
        far.wires.last().say("""{"t":"evs","chat":"a","events":[{"seq":6,"op":"put","item":{"id":"u-$id","kind":"user","state":"sent","text":"Paint it"}}]}"""); wait()
        assertEquals("u-$id", c.last.id); assertEquals(3, c.model.boxes.size)
        assertTrue(files("outbox").isEmpty())
    }
    private var silent = false

    @Test fun notSentAndSentAgain() = test { s ->
        val c = opened(s)
        takes = { m -> if (m.text("path")!!.endsWith("messages")) 500 to """{"error":"full"}""" else null }
        c.type("Paint it"); c.send(); wait()
        assertEquals("failed", c.last.state); assertEquals("full", c.last.error); assertTrue(c.canSendAgain(c.last))
        // The app is ended, and there's no connection at the next start: it's there all the same
        far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks()
        app { s2 ->
            val again = opened(s2)
            assertFalse(again.model.loaded); assertEquals("Paint it", again.last.text); assertEquals("failed", again.last.state)
            far.online = true; far.refuses = null; takes = null; wait(10_000)
            assertEquals("after the rest", listOf("t1", "a1", again.last.id), again.model.boxes.map { it.id })
            again.sendAgain(again.last); wait()
            assertEquals(1, messages.map { it.text("client_id") }.distinct().size)
            assertTrue(files("outbox").isEmpty())
            wait(3_000) // the computer had it before what's in the chat: the whole is asked for, and it isn't in it
            assertEquals(listOf("t1", "a1"), again.model.boxes.map { it.id })
        }
    }

    /** It got there, and the app was ended before it heard of it. */
    @Test fun endedOnTheWay() = test { s ->
        val c = opened(s)
        far.answer = { w, m -> if (m.text("path")!!.endsWith("messages")) null else serve(w, m) }
        c.type("Paint it"); c.send(); wait()
        val id = messages.single().text("client_id")
        app { s2 ->
            val again = s2.chat("a")
            assertEquals("sending", again.last.state)
            items += ""","x":0},{"id":"u-$id","kind":"user","state":"sent","text":"Paint it"}""".removePrefix(""","x":0}""")
            s2.enter(again); wait()
            assertEquals(listOf("t1", "a1", "u-$id"), again.model.boxes.map { it.id })
            assertTrue(files("outbox").isEmpty())
        }
    }

    /** No connection: they wait and say so, and go by themselves once it's back, each once and in their order; also after a new start. */
    @Test fun theyGoByThemselves() = test { s ->
        val c = opened(s)
        fun words() = messages.map { it.text("text") }
        takes = { m -> if (m.text("path")!!.endsWith("messages")) null.also { far.wires.last().breaks(); far.refuses = { it.breaks() } } else 200 to "{}" }
        far.answer = { w, m -> if (m.text("path")!!.endsWith("messages")) takes?.invoke(m) else serve(w, m) }
        c.type("One"); c.send(); wait(); c.type("Two"); c.send(); wait(9_000)
        assertEquals(listOf("sending", "sending"), c.model.boxes.takeLast(2).map { it.item.state }); assertTrue(c.model.boxes.takeLast(2).all { c.waits(it.item) })
        assertEquals("one at a time", listOf("One"), words()); assertFalse(s.notSent("a"))
        val back = { far.refuses = null; far.answer = { w, m -> serve(w, m) }; takes = null }
        back(); wait(4_000)
        assertEquals(listOf("One", "One", "Two"), words()); assertEquals(2, messages.map { it.text("client_id") }.distinct().size); assertTrue(files("outbox").isEmpty())
        // And with the app ended while they wait
        far.wires.last().breaks(); far.refuses = { it.breaks() }
        c.type("Three"); c.send(); wait(1); c.type("Four"); c.send(); wait(5_000); assertEquals(3, messages.size)
        app { s2 ->
            val again = opened(s2); assertTrue(again.model.boxes.takeLast(2).all { again.waits(it.item) }); wait(60_000)
            back(); wait(4_000)
            assertEquals("the first app is still there too, unlike on a phone", listOf("Three", "Four"), words().drop(3).distinct()); assertTrue(files("outbox").isEmpty())
        }
    }

    /** After ten minutes the words may be out of date: then it's for the person to say. */
    @Test fun oldOnesDoNotGo() = test { s ->
        val c = opened(s)
        far.wires.last().breaks(); far.refuses = { it.breaks() }
        c.type("Paint it"); c.send(); wait(590_000); assertEquals("sending", c.last.state)
        wait(15_000); assertEquals("failed", c.last.state); assertTrue(s.notSent("a"))
        far.refuses = null; wait(20_000); assertTrue(messages.isEmpty())
        c.sendAgain(c.last); wait(); assertEquals(1, messages.size); assertTrue(files("outbox").isEmpty())
    }

    /** A secret's value isn't on the disk: after a new start it's for the person to attach it again. While the app lives, it goes with the message. */
    @Test fun aSecretDoesNotGoAfterANewStart() = test { s ->
        val c = opened(s)
        far.wires.last().breaks(); far.refuses = { it.breaks() }
        s.sayIn("a", c.field.also { it.type("Use it"); it.addSecret("abc") }) {}; wait(9_000); assertTrue(c.waits(c.last))
        app { s2 -> val again = opened(s2); assertEquals("failed", again.last.state); assertTrue(again.lost(again.last) != null) }
        far.refuses = null; wait(4_000); assertEquals(1, messages.size); assertTrue(messages.single().toString().contains("abc"))
    }
    private fun Field.type(s: String) { state.setTextAndPlaceCursorAtEnd(s); typed() }

    /** The system wakes us: each is tried, though nobody looks and there's no subscription. */
    @Test fun theyGoWhenWoken() = test { s ->
        val c = opened(s); var asked = 0; world.outbox.waits = { asked++ }
        far.wires.last().breaks(); far.refuses = { it.breaks() }
        c.type("Paint it"); c.send(); wait(9_000); assertTrue(asked > 0)
        s.pause(); far.refuses = null; wait(120_000); assertTrue(messages.isEmpty())
        world.scope.launch { world.outbox.resume(s) }; wait(); assertEquals(1, messages.size); assertTrue(files("outbox").isEmpty())
    }

    @Test fun aRemovedOneStaysAway() = test { s ->
        val c = opened(s)
        takes = { m -> if (m.text("path")!!.endsWith("messages")) 500 to """{"error":"full"}""" else null }
        c.type("Paint it"); c.send(); wait(); c.remove(c.last); wait()
        assertEquals("a1", c.last.id); assertTrue(files("outbox").isEmpty())
    }

    @Test fun answersToQuestions() = test { s ->
        val c = opened(s); val q = c.model.boxes[0]; val ask = c.model.boxes[1].item
        takes = { m -> if (m.text("path")!!.let { it.endsWith("messages") || it.endsWith("answer") || it.endsWith("question") }) 409 to """{"error":"no"}""" else null }
        c.reply(q, "Yes"); assertTrue(q.id in c.model.answeredHere); wait()
        assertEquals("t1", messages.single().text("answers")); assertFalse("its buttons are back", q.id in c.model.answeredHere)
        c.answer(ask, true, null); assertEquals(Answering.Sending, c.model.answering["a1"]); wait()
        assertEquals("it still waits", "pending", c.model.item("a1")!!.state); assertEquals(Answering.Failed("no"), c.model.answering["a1"])
        c.putAway(q); wait(); assertFalse(q.id in c.model.answeredHere); assertEquals("no", s.problem)
        takes = null
        c.answer(ask, false, mapOf("Which?" to "This")); wait()
        val body = far.asked("/api/chats/a/answer").last().obj("body")!!
        assertEquals("r1", body.text("request_id")); assertEquals("This", body.obj("answers")!!.text("Which?")); assertEquals(Answering.Taken, c.model.answering["a1"])
        far.wires.last().say("""{"t":"evs","chat":"a","events":[{"seq":6,"op":"put","item":{"id":"a1","kind":"ask","state":"answered","answer":"This","request_id":"r1"}}]}"""); wait()
        assertEquals("answered", c.model.item("a1")!!.state); assertTrue(c.model.answering.isEmpty())
    }

    /** Nothing of the person's goes to an agent before they've agreed, and what they typed stays. */
    @Test fun nothingWithoutConsent() { asksConsent = true; test { s ->
        val c = opened(s); val q = c.model.boxes[0]; val ask = c.model.boxes[1].item; val consent = s.consent
        c.send(); wait(); assertNull("nothing is typed", consent.asking)
        c.type("Paint it"); c.send(); wait()
        assertEquals(Engine.Claude, consent.asking); assertEquals("Paint it", c.field.text)
        consent.answer(false); wait()
        assertNull(consent.asking); assertEquals("Paint it", c.field.text); assertEquals(2, c.model.boxes.size); assertTrue(files("outbox").isEmpty())
        c.reply(q, "Yes"); wait(); assertFalse("its buttons stay", q.id in c.model.answeredHere); consent.answer(false); wait()
        c.answer(ask, false, mapOf("Which?" to "This")); wait(); assertNull(c.model.answering["a1"]); consent.answer(false); wait()
        s.describe("p"); wait(); assertEquals(Engine.Claude, consent.asking); consent.answer(false); wait()
        assertTrue(messages.isEmpty() && far.asked("/api/chats/a/answer").isEmpty() && far.asked("/api/projects/p/describe").isEmpty())
        // Allow and Stop have nothing of the person's in them
        c.answer(ask, true, null); c.stop(); wait()
        assertNull(consent.asking); assertEquals(1, far.asked("/api/chats/a/answer").size); assertEquals(1, far.asked("/api/chats/a/interrupt").size)
        // Asked for twice while the card is there, it goes once
        c.send(); c.send(); wait(); consent.answer(true); wait()
        assertEquals(listOf("Paint it"), messages.map { it.text("text") }); assertEquals("", c.field.text)
        assertFalse("each for itself", consent.has(Engine.Codex))
        app { s2 -> assertTrue("kept", s2.consent.has(Engine.Claude)); s2.consent.takeBack(Engine.Claude) }
        app { s2 -> assertFalse("taken back", s2.consent.has(Engine.Claude)) }
    } }

    @Test fun aNewChatAsksForItsAgent() { asksConsent = true; engine = "codex"; test { s ->
        s.consent.answer(true); assertFalse("there was no card", s.consent.has(Engine.Codex))
        val b = s.beginning(Route.Draft("garden")); wait()
        b.field.state.setTextAndPlaceCursorAtEnd("A pond"); b.send(); wait()
        assertEquals(Engine.Codex, s.consent.asking); assertFalse(b.sending); assertTrue(far.asked("/api/chats").isEmpty())
        s.consent.answer(true); wait(); assertEquals("new", b.made)
        // What didn't go asks again once the consent is taken back
        val c = opened(s); takes = { m -> if (m.text("path")!!.endsWith("messages")) 500 to """{"error":"full"}""" else null }
        c.type("Paint it"); c.send(); wait(); val n = messages.size
        s.consent.takeBack(Engine.Codex); c.sendAgain(c.last); wait()
        assertEquals(Engine.Codex, s.consent.asking); assertEquals(n, messages.size); assertEquals("failed", c.last.state)
        s.consent.answer(true); wait(); assertEquals(n + 1, messages.size)
    } }

    @Test fun theDraftOutlivesTheApp() = test { s ->
        val c = opened(s)
        c.type("Pai"); c.type("Paint"); c.type("Paint it"); wait()
        app { s2 -> val again = s2.chat("a"); wait(); assertEquals("Paint it", again.field.text); again.type(""); wait(); assertTrue(files("drafts").isEmpty()) }
    }

    @Test fun whatDoesNotFitIsAskedForWhole() = test { s ->
        val c = opened(s); val n = far.asked("/chats/a").size
        far.wires.last().say("""{"t":"evs","chat":"a","events":[{"seq":7,"op":"todos+","todos_new":{"n":9}}]}"""); wait()
        assertEquals(listOf(0L), far.asked("/chats/a").drop(n).map { it.obj("body")!!.long("after") })
        assertEquals(5L, c.after)
        // Turned: the page goes and comes back, and nothing is asked for anew
        s.leave(c); wait(1_000); s.enter(s.chat("a")); wait(60_000)
        assertEquals(n + 1, far.asked("/chats/a").size)
        s.leave(c); wait(31_000)
        assertEquals("UNSUB", far.asked("/chats/a").last().text("method")); assertNull(s.opened("a"))
    }

    /** The chat is made, only nobody heard of it here: the same words go under the same number, others under another. */
    @Test fun aChatIsNotMadeTwice() = test { s ->
        val what = Route.Draft("garden"); val b = s.beginning(what); wait()
        takes = { m -> if (m.text("path") == "/api/chats") 500 to """{"error":"full"}""" else null }
        fun number() = far.asked("/api/chats").last().obj("body")!!.text("client_id")
        b.field.state.setTextAndPlaceCursorAtEnd("A pond"); b.send(); wait()
        assertEquals("full", b.error); assertEquals("A pond", b.field.text); val first = number()
        app { s2 ->
            val again = s2.beginning(what); wait(); assertEquals("A pond", again.field.text)
            again.send(); wait(); assertEquals(first, number())
            takes = null
            again.field.state.setTextAndPlaceCursorAtEnd("A pond and a bridge"); again.send(); wait()
            assertNotEquals(first, number()); assertEquals("new", again.made); assertEquals("", again.field.text); assertTrue(files("drafts").isEmpty())
        }
    }

    /** The chat was asked to start a site, and it isn't known whether it heard: pressed again, also after a new start, it's the same request, for a day. */
    @Test fun askedTheSameAgain() = test { s ->
        val at = Route.Site(chat = "a", url = "http://localhost:5173/"); val no: (JsonObject) -> Pair<Int, String>? = { m -> if (m.text("path")!!.endsWith("messages")) 500 to """{"error":"full"}""" else null }
        fun TestScope.press(s: Store): String { val n = messages.size; val site = Site(s, at); site.askChat(); wait(); assertEquals(n + 1, messages.size); assertEquals(takes == null, site.phase == Site.Phase.Asked); return messages.last().text("client_id")!! }
        takes = no
        val first = press(s); assertEquals(first, press(s))
        app { s2 -> assertEquals(first, press(s2)); s2.answerTask("a", "T1", "Yes"); wait() }
        later = 86_400_000
        app { s3 -> val next = press(s3); assertNotEquals(first, next); takes = null; assertEquals(next, press(s3)); assertTrue(files("tried").isEmpty()); assertNotEquals("heard: another request", next, press(s3)) }
    }
}
