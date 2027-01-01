package app.lunokod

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
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream

/** What goes with a message, the model, and what other apps share. */
@OptIn(ExperimentalCoroutinesApi::class)
class AttachTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    private var asksConsent = false
    private var takes: ((JsonObject) -> Pair<Int, String>?)? = null
    private val disk get() = Disk(folder.root)
    private val models = """[{"value":"claude-opus-5-6","displayName":"Opus 5.6","levels":[{"id":"low"},{"id":"high"}],"level":"high"},{"value":"claude-sonnet-5-6","displayName":"Sonnet 5.6","levels":[{"id":"low"},{"id":"high"}],"level":"high"}]"""

    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? = when (m.text("path")) {
        "/chats" -> 200 to "{}".also { w.say("""{"t":"list","rev":1,"chats":[{"id":"a","project":"p"}]}""") }
        "/chats/a" -> 200 to "{}".also { if (m.text("method") == "SUB") w.say("""{"t":"snap","chat":"a","seq":5,"items":[],"state":{},"meta":{"id":"a","project":"p","model":"claude-opus-5-6","effort":"high"}}""") }
        "/api/projects" -> 200 to """[{"name":"p"},{"name":"garden"}]"""
        "/api/models" -> 200 to models
        "/api/uploads" -> takes?.invoke(m) ?: (200 to """{"id":"b1","url":"https://x/b1","token":"t"}""")
        else -> takes?.invoke(m) ?: (200 to """{"ok":true,"id":"new"}""")
    }
    private fun test(body: suspend TestScope.(Store) -> Unit) = runTest { far.answer = ::serve; disk.save(Disk.Computers(listOf(far.paired), far.id)); app { body(it.current!!) } }
    private suspend fun TestScope.app(body: suspend TestScope.(Computers) -> Unit) {
        val d = StandardTestDispatcher(testScheduler); val scope = CoroutineScope(d + SupervisorJob())
        world = World(far, pocket, disk, scope, { currentTime }, d, d, line = { d }, asksConsent = asksConsent)
        val all = Computers(world) { "Anna's phone" }
        try { all.start(); wait(); body(all) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun TestScope.opened(s: Store) = s.chat("a").also { s.enter(it); wait() }
    @Test fun roomForAPicture() {
        assertEquals(216 to 482, Room(216, cover = true).size(705, 1572)); assertEquals(97 to 216, Room(216).size(705, 1572)); assertEquals(50 to 20, Room(216, cover = true).size(50, 20))
        assertEquals(4096 to 41, Room(216, cover = true).size(40_000, 400)) // a strip doesn't take all the memory
        assertEquals(1, Room.halvings(705, 1572, 216 to 482)); assertEquals(2, Room.halvings(864, 1928, 216 to 482)); assertEquals(0, Room.halvings(300, 300, 216 to 216))
        assertEquals(3, Room.halvings(12_000, 9_000, 216 to 162).also { n -> assertTrue((216L shl n) * (162L shl n) <= 9_000_000) }.coerceAtMost(3))
    }

    private fun picture(bytes: String = "jpeg") = Enclosure(disk.enclose { it.write(bytes.toByteArray()) }, size = bytes.length.toLong(), thumb = "AAAA")
    private fun file(bytes: ByteArray = "pdf".toByteArray()) = Enclosure(disk.enclose { it.write(bytes) }, "Plan.pdf", bytes.size.toLong())
    private val lying get() = folder.root.resolve("enclosed").listFiles().orEmpty().size
    private fun written() = folder.root.walkTopDown().filter { it.isFile }.map { it.readText(Charsets.ISO_8859_1) }.toList()
    private fun bodies(path: String) = far.asked(path).map { it.obj("body")!! }
    private fun JsonObject.rows(key: String) = list(key)!!.map { it as JsonObject }
    private fun JsonObject.flag(key: String) = this[key].toString() == "true"
    private lateinit var world: World
    private val post = "/api/chats/a/messages"

    @Test fun aSentPictureComesOnce() = test { s ->
        takes = { m -> if (m.text("path")!!.contains("/image?")) 200 to """{"data":"${"sharp".toByteArray().base64()}","media_type":"image/jpeg"}""" else null }
        val c = opened(s); val path = "/api/chats/a/image?item=u-1&n=0&small=1"; val got = ArrayList<String>()
        repeat(2) { launch { got += String(c.sent("u-1", 0)) }; wait() }
        assertEquals(listOf("sharp", "sharp"), got); assertEquals(1, far.asked(path).size)
        folder.root.resolve("pictures").walk().filter { it.isFile }.forEach { assertTrue(it.setLastModified(System.currentTimeMillis() + 60_000)) } // the clock was set back since
        disk.keepPicture(far.id, "b", ByteArray(8), most = 10) // the limit: what's been there longest goes
        assertNull(disk.picture(far.id, "a/u-1/0")); assertEquals(8, disk.picture(far.id, "b")!!.size)
        disk.forget(far.id); assertNull(disk.picture(far.id, "b"))
    }

    @Test fun sealedPieceByPiece() {
        val key = Crypto.bytes(32)
        for (n in listOf(0, 1, 63, 64, 65_536, 65_537, 300_001)) {
            val b = ByteArray(n) { (it * 7).toByte() }; val out = ByteArrayOutputStream()
            Crypto.seal(ByteArrayInputStream(b), out, key)
            assertEquals(n + Crypto.sealing, out.size()); assertArrayEquals(b, Crypto.open(out.toByteArray(), key))
        }
    }

    @Test fun allOfItGoes() = test { s ->
        val c = opened(s); val whole = ByteArray(100_000) { it.toByte() }
        c.field.add(picture()); c.field.add(file(whole)); c.field.addSecret("s3cret-value"); wait()
        c.send(); wait()
        val m = bodies(post).single(); val p = m.rows("images").single(); val f = m.rows("files").single()
        assertEquals("jpeg", String(p.bytes("data")!!)); assertEquals("image/jpeg", p.text("media_type")); assertEquals("AAAA", p.text("thumb"))
        assertEquals("b1", f.text("blob")); assertEquals("Plan.pdf", f.text("name"))
        assertArrayEquals("only sealed", whole, Crypto.open(far.files["https://x/b1"]!!, f.bytes("key")!!))
        assertTrue(m["secrets"].toString().contains("s3cret-value"))
        assertTrue(c.field.nothing); assertEquals("nothing stays here", 0, lying)
    }

    /** Under a task and under a question: until the computer has it, all of it stays in the field. */
    @Test fun aCommentWithThem() = test { s ->
        val t = s.fetched.task("a", "T1"); wait(); val said = "/api/chats/a/saytodo"
        t.field.add(picture()); t.field.add(file()); t.field.addSecret("s3cret-value"); wait()
        takes = { m -> if (m.text("path") == said) 500 to """{"error":"broken"}""" else null }
        t.say(); wait()
        assertEquals(2, t.field.enclosed.size); assertEquals(1, t.field.secrets.size); assertEquals(2, lying); assertFalse(t.sending); assertFalse(t.said)
        assertTrue(written().none { "s3cret-value" in it })
        takes = null; t.say(); wait()
        val (first, m) = bodies(said); assertEquals("the same number", first.text("client_id"), m.text("client_id"))
        assertEquals("T1", m.text("id")); assertEquals("", m.text("text")); assertEquals("jpeg", String(m.rows("images").single().bytes("data")!!))
        assertEquals("Plan.pdf", m.rows("files").single().text("name")); assertTrue(m["secrets"].toString().contains("s3cret-value"))
        assertTrue(t.field.nothing); assertTrue(t.said); assertEquals("nothing stays here", 0, lying)

        takes = { m -> if (m.text("path")!!.startsWith("/api/inbox/entry")) 200 to """{"entry":{"id":"q/a/i1","chat":"a","item":"i1","kind":"question"},"comments":[]}""" else null }
        val e = s.fetched.entry("q/a/i1"); e.load(); e.field.add(picture()); wait(); e.say(); wait()
        val q = bodies("/api/chats/a/comment").single(); assertEquals("i1", q.text("question")); assertEquals(1, q.rows("images").size); assertTrue(e.field.nothing); assertEquals(0, lying)
    }

    @Test fun noMoreThanFour() = test { s ->
        val c = opened(s); repeat(5) { c.field.add(picture()) }; wait()
        assertEquals(4, c.field.enclosed.size); assertEquals(Enclosure.tooMany, c.field.trouble); assertEquals(4, lying)
        c.field.remove(c.field.enclosed[0]); wait(); assertEquals(3, lying); assertEquals(1, c.field.room)
    }

    @Test fun theDraftKeepsThemAndNoSecret() = test { s ->
        val c = opened(s); c.field.add(picture()); c.field.addSecret("s3cret-value"); wait()
        assertTrue(written().none { "s3cret-value" in it })
        app { val again = it.current!!.chat("a"); wait(); assertEquals(1, again.field.enclosed.size); assertTrue(again.field.secrets.isEmpty()) }
    }

    /** Not sent, and the app was ended: the pictures are here, the secret isn't, so it goes back to be attached again. */
    @Test fun aLostSecret() = test { s ->
        val c = opened(s); takes = { m -> if (m.text("path") == post) 500 to """{"error":"full"}""" else null }
        c.field.state.setTextAndPlaceCursorAtEnd("Use it"); c.field.add(picture()); c.field.addSecret("s3cret-value"); c.send(); wait()
        assertNull("here it's still known", c.lost(c.model.boxes.last().item)); assertTrue(written().none { "s3cret-value" in it }); assertEquals(1, lying)
        app {
            val again = opened(it.current!!); val item = again.model.boxes.last().item; val n = far.asked(post).size
            assertTrue(again.lost(item) != null); again.sendAgain(item); wait(); assertEquals("not without it", n, far.asked(post).size)
            again.toField(item); wait()
            assertEquals("Use it", again.field.text); assertEquals(1, again.field.enclosed.size); assertEquals(1, lying); assertTrue(again.model.boxes.isEmpty())
        }
    }

    @Test fun whatNobodyHasGoes() = test { s ->
        val c = opened(s); c.field.add(picture()); wait(); file()
        folder.root.resolve("enclosed").listFiles()!!.forEach { it.setLastModified(1_000) }
        disk.sweepEnclosed(10_000_000); assertEquals(1, lying)
    }

    @Test fun theModel() = test { s ->
        val c = opened(s); wait(); assertEquals("Opus 5.6", s.models.label("claude-opus-5-6")); assertEquals(ModelPick("claude-opus-5-6", "high"), c.pick)
        takes = { m -> if (m.text("method") == "PATCH") 500 to """{"error":"no"}""" else null }
        c.setModel(ModelPick("claude-sonnet-5-6", "low")); assertEquals("shown at once", "claude-sonnet-5-6", c.pick.model); wait()
        assertEquals("not changed, and it says so", "claude-opus-5-6", c.pick.model); assertTrue(s.problem.orEmpty().contains("no")); assertTrue(bodies("/api/chats/a").last().flag("go_on"))
        takes = null; c.setModel(ModelPick("claude-opus-5-6", "low")); wait()
        assertEquals(ModelPick("claude-opus-5-6", "low"), c.pick); assertNull(c.comingModel); assertFalse(bodies("/api/chats/a").last().flag("go_on"))
        assertEquals(listOf("Flash", "Opus", "Default"), listOf("DeepSeek V4.1 Flash", "Opus 5.6", "Default").map(Models::short))
    }

    private fun shared(place: SharePlace, with: List<Enclosure> = emptyList()) = Unsent("n1", far.id, place.chat.orEmpty(), "Look", 1, enclosed = with, place = place)
    private val toP = SharePlace(SharePlace.Kind.Project, "a", "p", "p")

    @Test fun sharedGoesByItself() = test { s ->
        far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks(); wait()
        val box = world.outbox; var woken = 0; box.waits = { woken++ }; var end: Outbox.End? = null
        backgroundScope.launch { end = box.share(shared(toP, listOf(picture())), s) }; wait(130_000)
        assertTrue("$end", end is Outbox.End.Later); assertEquals(1, woken); assertEquals(1, s.shared.size)
        // The app is ended; the system starts it for the job alone
        app { all ->
            far.online = true; far.refuses = null
            var done = false; backgroundScope.launch { done = all.sendShared() }; wait(60_000)
            assertTrue(done); assertEquals("once", listOf("n1"), bodies(post).map { it.text("client_id") }.distinct()); assertTrue(all.current!!.shared.isEmpty()); assertEquals(0, lying)
        }
    }

    @Test fun sharedAndRefused() = test { s ->
        takes = { m -> if (m.text("path") == post) 409 to """{"error":"archived"}""" else null }
        val end = world.outbox.share(shared(toP), s); wait()
        assertEquals("archived", (end as Outbox.End.Refused).why); assertEquals("archived", s.shared.single().error)
        s.shareAgain(s.shared.single(), SharePlace.newTopic); wait()
        assertEquals("Look", bodies("/api/topics").single().text("text")); assertTrue(s.shared.isEmpty())
    }

    @Test fun nothingWithoutConsent() { asksConsent = true; test { s ->
        // It waited for the computer, and the consent was taken back meanwhile
        far.online = false; far.refuses = { it.breaks() }; far.wires.last().breaks(); wait()
        backgroundScope.launch { world.outbox.share(shared(toP), s) }; wait(130_000); assertNull(s.shared.single().error)
        far.online = true; far.refuses = null; backgroundScope.launch { world.outbox.resume(s) }; wait(60_000)
        assertEquals(ConsentWords.no(Engine.Claude), s.shared.single().error); assertTrue(bodies(post).isEmpty()); assertNull(s.consent.asking)
        s.shareAgain(s.shared.single()); wait(); assertEquals(Engine.Claude, s.consent.asking); s.consent.answer(false); wait(); assertTrue(bodies(post).isEmpty())
        s.shareAgain(s.shared.single()); wait(); s.consent.answer(true); wait(); assertEquals(1, bodies(post).size); assertTrue(s.shared.isEmpty())
        // Another agent gets the whole conversation
        val c = opened(s); c.setModel(ModelPick("cx:gpt-6-luna")); wait()
        assertEquals(Engine.Codex, s.consent.asking); assertEquals("claude-opus-5-6", c.pick.model); s.consent.answer(false); wait(); assertTrue(bodies("/api/chats/a").isEmpty())
        c.setModel(ModelPick("cx:gpt-6-luna")); wait(); s.consent.answer(true); wait(); assertEquals("cx:gpt-6-luna", c.pick.model)
    } }

    @Test fun sharedToWhereNoChatIs() = test { s ->
        world.outbox.share(shared(SharePlace(SharePlace.Kind.Project, null, "garden", "garden")), s)
        assertEquals("garden", bodies("/api/chats").single().text("project"))
        // The chat was deleted meanwhile, the project is there
        takes = { m -> if (m.text("path") == post) 404 to """{"error":"no such chat"}""" else null }
        assertEquals(Outbox.End.Sent, world.outbox.share(shared(toP), s)); assertEquals("p", bodies("/api/chats").last().text("project"))
        assertEquals(listOf(SharePlace.Kind.NewTopic, SharePlace.Kind.Project, SharePlace.Kind.Project), SharePlace.all(s.list, s.projects)!!.map { it.kind })
    }

    @Test fun whatIsSharedAsWords() {
        assertEquals("Look\n\n> one\n>\n> two", ShareText.message("Look ", "one\n\ntwo"))
        assertEquals("Look\n\nTitle\nhttps://a.b/c", ShareText.message("Look", "Title\nhttps://a.b/c")); assertEquals("one", ShareText.message("", "one"))
        assertEquals("Title\nhttps://a.b", ShareText.join("Title", "https://a.b")); assertEquals("Title https://a.b", ShareText.join("Title", "Title https://a.b"))
    }
}
