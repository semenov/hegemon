package ai.semenov.hegemon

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
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

/** Tasks and the inbox: how the lists are laid out, what a page says, and what's asked of the computer. */
@OptIn(ExperimentalCoroutinesApi::class)
class TasksTest {
    private fun t(id: String, stage: String, chat: String = "a", project: String = "atlas", room: String? = null, done: Double? = null, running: Boolean = stage == "running") =
        Todo(id, "hgm-$id", "Task $id", stage = stage, chat = chat, project = project, room = room, done = done, running = running)
    private fun List<TaskLine>.words() = map { l -> when (l) { is TaskLine.Title -> "${l.stage.tag} ${l.n}"; is TaskLine.Of -> "of ${l.project}"; is TaskLine.One -> l.task.id; is TaskLine.Shared -> l.tasks.joinToString("+") { it.id }; is TaskLine.Today -> "today ${l.n}"; is TaskLine.More -> "more ${l.n}" } }

    @Test fun allProjects() {
        val now = System.currentTimeMillis().toDouble()
        val all = listOf(t("n1", "new", "b", "steno"), t("r1", "running", room = "x"), t("n2", "new"), t("q", "needs_you"), t("r2", "running", room = "x"), t("w", "waiting"), t("n3", "new", "b", "steno")) + (1..7).map { t("d$it", "done", done = now) } + t("old", "done", done = now - 3 * 86_400_000)
        assertEquals("needs_you 1,q,running 1,r1+r2,waiting 1,w,new 3,of atlas,n2,of steno,n1,n3,today 7,d1,d2,d3,d4,d5,more 7", TaskLine.everywhere(all, now.toLong()).words().joinToString(","))
        assertEquals("new 1,of atlas,n2,today 0", TaskLine.everywhere(listOf(all[2]), now.toLong(), before = true).words().joinToString(",")) // the way to the history
        assertEquals("new 1,of atlas,n2", TaskLine.everywhere(listOf(all[2]), now.toLong()).words().joinToString(","))
        val keys = TaskLine.everywhere(all, now.toLong()).map { it.key }; assertEquals(keys.size, keys.toSet().size)
    }

    @Test fun order() {
        val all = listOf(t("r", "running"), t("a", "new"), t("w", "waiting", running = false), t("b", "new"), t("c", "new"), t("q", "needs_you"))
        // The one that waits stays where it is in the computer's one queue
        assertEquals("r,c,w,a,b,q", moved(all, "c", Move.First)!!.joinToString(","))
        assertEquals("r,b,w,a,c,q", moved(all, "b", Move.Up)!!.joinToString(","))
        assertNull(moved(all, "a", Move.Up)); assertNull(moved(all, "c", Move.Down)); assertNull(moved(all, "r", Move.First))
    }

    @Test fun commentsOfATask() {
        val e = { kind: String, at: Int, text: String?, who: String? -> Todo.Event(kind, at.toDouble(), text, who = who) }
        val x = t("a", "needs_you").copy(events = listOf(e("added", 1, "", null), e("started", 2, "codex", null), e("step", 3, "one", null), e("step", 4, "two", null), e("asked", 6, "Red?", null)), thread = listOf(e("asked", 6, "Red?", null), e("said", 5, "Why?", null)))
        val all = x.ownComments
        assertEquals("event,event,step,step,say,ask", all.joinToString(",") { it.kind })
        assertEquals("codex", all[2].by.engine); assertEquals("user", all[4].by.kind); assertEquals(6, all.map { it.id }.toSet().size)
        val rows = Remark.rows(all).filter { it !is Remark.Day }
        assertEquals(5, rows.size); assertEquals(2, (rows[2] as Remark.Steps).all.size)
    }

    @Test fun whatChanged() = assertEquals(listOf(false to "costs 100", true to "costs 150", true to "no digging"), changedLines("Water it\n\ncosts 100", "Water it\ncosts 150\n\nno digging"))

    @Test fun pages() {
        val home = listOf(Route.Home, Route.Tasks(), Route.Task("a", "1"))
        assertEquals(home + Route.Chat("a"), Pages.onto(home, Route.Chat("a")))
        // The same task by its number, from its chat: back there, not over itself
        assertEquals(listOf(Route.Home, Route.Tasks(), Route.Task("a", "1", "hgm-1")), Pages.onto(home + Route.Chat("a"), Route.Task("a", "1", "hgm-1")))
    }

    // With a computer

    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    private val ask = """{"id":"q/a/t1","kind":"question","need":"decide","at":5,"chat":"a","project":"atlas","item":"t1","question":"Buy it?","replies":["Yes","No"],"by":{"kind":"chat","name":"atlas"}}"""
    private var asksConsent = false
    private var takes: (JsonObject) -> Pair<Int, String>? = { null }
    private fun list(rev: Int, open: String) = """{"t":"list","rev":$rev,"chats":[{"id":"a","project":"atlas"}],"inbox":{"open":[$open]}}"""

    private fun test(body: suspend TestScope.(Store) -> Unit) = runTest {
        far.answer = { w, m -> when (m.text("path")) { "/chats" -> 200 to "{}".also { w.say(list(1, ask)) }; "/api/projects" -> 200 to "[]"; else -> takes(m) ?: (200 to """{"ok":true}""") } }
        Disk(folder.root).save(Disk.Computers(listOf(far.paired), far.id))
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + SupervisorJob()); val d = StandardTestDispatcher(testScheduler)
        val all = Computers(World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, asksConsent = asksConsent)) { "Anna's phone" }
        try { all.start(); wait(); body(all.current!!) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 200) { advanceTimeBy(ms); runCurrent() }

    @Test fun answeredFromTheInbox() = test { s ->
        val e = s.waiting.single(); assertEquals("atlas", e.place); assertEquals(Route.Waiting("q/a/t1"), e.route)
        // It leaves at once, and is back if the computer didn't take it
        takes = { m -> if (m.text("path") == "/api/chats/a/messages") 409 to """{"error":"Not now"}""" else null }
        s.answer(e, "Yes"); assertTrue(s.waiting.isEmpty()); wait()
        assertEquals(1, s.waiting.size); assertTrue(s.problem != null)
        takes = { null }; s.problem = null
        s.answer(e, "Yes"); wait()
        assertTrue(s.waiting.isEmpty())
        val sent = far.asked("/api/chats/a/messages").last().obj("body")!!
        assertEquals("Yes", sent.text("text")); assertEquals("t1", sent.text("answers")); assertTrue(sent.text("client_id")!!.isNotEmpty())
        // Out of the list, it isn't remembered as answered any more
        far.wires.last().say(list(2, "")); wait(); assertTrue(s.closedHere.isEmpty()); assertNull(s.problem)
    }

    @Test fun nothingWithoutConsent() { asksConsent = true; test { s ->
        val e = s.waiting.single(); val consent = s.consent; val t = s.fetched.task("a", "T1"); wait()
        fun no() { wait(); assertEquals(Engine.Claude, consent.asking); consent.answer(false); wait() }
        s.answer(e, "Yes"); no(); assertEquals("it stays", 1, s.waiting.size)
        t.field.mention("How long?"); t.say(); no(); assertTrue(t.field.text.contains("How long?")); assertFalse(t.sending)
        s.answerTask("a", "T1", "Yes"); no(); s.startTask("a", "T1"); no()
        assertTrue(listOf("messages", "saytodo", "answertodo", "starttodo").all { far.asked("/api/chats/a/$it").isEmpty() })
        s.cancelTask("a", "T1", ""); wait(); assertNull(consent.asking); assertEquals(1, far.asked("/api/chats/a/canceltodo").size)
        s.answer(e, "Yes"); wait(); consent.answer(true); wait()
        assertTrue(s.waiting.isEmpty()); assertEquals(1, far.asked("/api/chats/a/messages").size)
    } }

    @Test fun historyByPages() = test { s ->
        fun rows(vararg n: Int) = n.joinToString(",") { """{"id":"$it","title":"T$it","stage":"done","done":$it}""" }
        var first = rows(9, 8); var asked = 0
        takes = { m -> val p = m.text("path")!!; if (!p.startsWith("/api/tasks/history")) null else { asked++; 200 to if (p.endsWith("after=")) """{"tasks":[$first],"next":"8"}""" else """{"tasks":[${rows(7)}],"next":""}""" } }
        val done = s.fetched.done
        done.fresh(); wait(); done.more(); done.more(); wait()
        assertEquals("9,8,7", done.rows.joinToString(",") { it.id }); assertNull(done.next); assertEquals("one page at a time", 2, asked)
        // One more is finished: what was read further down stays
        first = rows(10, 9, 8); done.fresh(); wait()
        assertEquals("10,9,8,7", done.rows.joinToString(",") { it.id }); assertNull(done.next)
        takes = { m -> if (m.text("path")!!.startsWith("/api/tasks/history")) 500 to """{"error":"broken"}""" else null }
        done.fresh("x"); wait()
        assertEquals("[] false true", "${done.rows} ${done.loaded} ${done.problem != null}")
    }

    @Test fun theChartsDayStaysTillTheNextComes() = test { s ->
        takes = { m -> val p = m.text("path")!!; if (!p.startsWith("/api/tasks/history")) null else if (p.contains("before=5&")) 200 to """{"tasks":[{"id":"4","stage":"done","done":4}],"next":""}""" else 200 to """{"tasks":[{"id":"9","stage":"done","done":9}],"next":"9"}""" }
        val done = s.fetched.done
        done.fresh(DoneAsk().query); wait(); assertEquals("9", done.rows.single().id)
        done.fresh(DoneAsk(before = 5).query); assertEquals("no blink", "9", done.rows.single().id); assertNull("nothing to go on with meanwhile", done.next)
        wait(); assertEquals("4", done.rows.single().id)
    }

    @Test fun aCommentStaysTillItsTaken() = test { s ->
        val t = s.fetched.task("a", "T1"); wait()
        t.field.mention("How long?")
        takes = { m -> if (m.text("path") == "/api/chats/a/saytodo") 500 to """{"error":"broken"}""" else null }
        t.say(); wait(); assertTrue(t.field.text.contains("How long?")); assertFalse(t.sending)
        takes = { m -> if (m.text("path")!!.startsWith("/api/chats/a/comments")) 200 to """{"comments":[{"id":"c1","kind":"say","text":"How long?","by":{"kind":"user"}}]}""" else null }
        t.say(); wait()
        assertEquals("", t.field.text); assertTrue(t.said)
        val sent = far.asked("/api/chats/a/saytodo").map { it.obj("body")!! }
        assertEquals("the same number, so it can't go twice", sent[0].text("client_id"), sent[1].text("client_id")); assertEquals("T1", sent[1].text("id"))
        assertEquals("c1", t.comments(t("T1", "running")).single().id)
        assertTrue(folder.root.resolve("drafts").walkTopDown().none { it.isFile })
    }
}
