package ai.semenov.hegemon

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

/** The examples in protocol/, which the server's and the iPhone's tests hold too: what the computer sends is shown as it means it. */
class ChatTest {
    private fun example(name: String) = wire.parseToJsonElement(File(System.getProperty("protocol"), "$name.json").readText()).jsonObject
    private fun push(name: String) = ChatPush.read(example(name)["message"]!!.jsonObject)!!
    private fun shows(name: String) = example(name)["shows"]!!.jsonObject
    private fun JsonObject.strings(key: String) = all(key).map { (it as JsonPrimitive).content }
    private fun chat() = ChatModel("chat-1").also { it.seen = true; assertTrue(it.apply(push("chat"))) }
    private fun kind(it: Item) = if (it.kind != "user") it.kind else if (it.isNews) "news" else if (it.isNudge) "nudge" else if (it.asksChat) "question" else if (it.isLetter) "letter" else "user"
    private fun ChatModel.item(id: String) = boxes.firstOrNull { it.id == id }?.item
    private fun read(s: String) = ChatPush.read(wire.parseToJsonElement(s).jsonObject)!!

    @Test fun aChatWhole() {
        val c = chat(); val s = shows("chat")
        assertEquals(s.all("rows").map { it.str("id") to it.str("as") }, c.visible.map { it.item.id to kind(it.item) })
        assertEquals(listOf("z-1"), c.boxes.filter { it.item.isUnknown }.map { it.id })
        assertEquals(s["cards"]!!.jsonObject.mapValues { (_, v) -> v.jsonArray.map { (it as JsonPrimitive).content } },
            c.exchanges.associate { x -> x.question.id to x.inside.map { it.id } } + c.newsTurns.associate { x -> x.news.id to x.inside.map { it.id } })
        assertEquals(listOf(Exchange.Stand.Answered), c.exchanges.map { it.stand })
        val asks = s["asks"]!!.jsonObject
        assertEquals(asks.keys, c.boxes.filter { it.item.replies != null }.map { it.id }.toSet())
        for ((id, a) in asks) assertEquals(Closing(a.str("rest"), a.str("question"), a.jsonObject.strings("replies")), c.boxes.first { it.id == id }.closing)
        val tasks = s["tasks"]!!.jsonObject; val all = c.todos.rows + c.done.rows
        assertEquals(tasks.keys, all.map { it.id }.toSet())
        for (t in all) { val x = tasks[t.id]!!; assertEquals(listOf(x.str("stage"), x.str("engine"), x.str("question")), listOf(t.standing.tag, t.doer.tag, t.question.orEmpty())) }
        assertEquals(Engine.Claude, c.meta.agent); assertTrue(c.state.busy)
    }

    @Test fun whatFollows() {
        val c = chat(); val s = shows("events")
        assertTrue(c.apply(push("events")))
        assertEquals((s["last_seq"] as JsonPrimitive).content.toLong(), c.seq)
        for ((id, v) in s["changed"]!!.jsonObject) assertEquals((v as JsonPrimitive).content, c.item(id)?.state)
        for ((id, v) in s["texts"]!!.jsonObject) assertEquals((v as JsonPrimitive).content, c.boxes.first { it.id == id }.text)
        for (id in s.strings("gone")) assertNull(c.item(id))
        assertEquals(s.strings("go"), c.todos.rows.filter { it.go }.map { it.id })
        assertEquals(s.str("status"), c.state.status); assertEquals(s.str("title"), c.meta.title)
        // Twice is as once; a change that doesn't fit asks for the whole
        assertTrue(c.apply(push("events"))); assertEquals("The old paint is gone.", c.boxes.first { it.id == "t-3" }.text)
        assertFalse(c.apply(read("""{"t":"evs","chat":"chat-1","events":[{"seq":2000,"op":"todos+","todos_new":{"n":9}}]}""")))
    }

    @Test fun rowsOfTheFeed() {
        val c = chat(); val feed = Feed(c)
        assertEquals(" earlier", feed.lines.first().key); assertEquals(14, (feed.lines.first() as Line.Earlier).count) // 12 on the computer, 2 folded here
        assertEquals("f-1", feed.lines.first { it is Line.Whole }.key)
        feed.unfolded = true
        assertEquals(12, (feed.lines.first() as Line.Earlier).count)
        assertEquals(listOf("t-1#0", "t-1#1", "t-1?"), feed.lines.filter { it.item?.id == "t-1" }.map { it.key })
        assertEquals("no key twice", feed.lines.size, feed.lines.map { it.key }.toSet().size)
    }

    @Test fun ownMessages() {
        val c = chat()
        c.add(Item("local-9", "user", "Hello", "sending"))
        assertTrue(c.apply(push("chat"))); assertEquals("a chat that comes whole keeps it", "local-9", c.boxes.last().id)
        c.apply(read("""{"t":"evs","chat":"chat-1","events":[{"seq":1001,"op":"put","item":{"id":"u-9","kind":"user","text":"Hello","state":"sent"}}]}"""))
        assertEquals("u-9", c.boxes.last().id); assertNull(c.item("local-9"))
        c.apply(push("chat")); assertNull("it's the computer's now", c.item("local-9"))
    }

    @Test fun whatIsBroken() {
        val c = ChatModel("x"); c.apply(read("""{"t":"snap","chat":"x","seq":1,"items":[{"id":"a","kind":"text","text":["no"]},{"kind":"text","text":"without a number"},7,{"id":"b","kind":"turn","state":"quiet","cost_usd":"much"}],"todos":[{"id":1,"steps":"none"}],"meta":[],"state":null}"""))
        assertEquals(4, c.boxes.size); assertEquals(1, c.visible.size) // three in one line, a quiet turn has none
        assertNull(ChatPush.read(wire.parseToJsonElement("""{"t":"list"}""").jsonObject))
    }

    @Test fun anAnswerGrows() {
        val c = ChatModel("x"); c.seen = true; c.apply(read("""{"t":"snap","chat":"x","seq":1,"items":[],"state":{"status":"running"}}"""))
        val text = "Начало **важное** и [ссылка](https://example.com/long/path).\n\n- раз\n- два 👨‍👩‍👧 семья\n\nЗакрыть?\n\n- → Да\n- → Нет"
        c.apply(read("""{"t":"evs","chat":"x","events":[{"seq":2,"op":"put","item":{"id":"a","kind":"text","state":"streaming","text":""}}]}"""))
        val box = c.boxes.single(); box.append("text", text, true)
        var steps = 0; val first = ArrayList<Part>()
        while (box.revealing) {
            c.reveal(0.016, true)
            val words = box.parts.joinToString("\n") { it.block.toString() } + box.closing?.question.orEmpty()
            assertFalse(words, "https" in words && "ссылка" !in words && "](" !in words); assertFalse(words, "→" in words)
            box.parts.firstOrNull()?.let { if (it !in first) first += it }
            assertTrue(++steps < 2000)
        }
        assertEquals("the first paragraph stays the same one", 1, first.size)
        assertEquals(Closing("Начало **важное** и [ссылка](https://example.com/long/path).\n\n- раз\n- два 👨‍👩‍👧 семья", "Закрыть?", listOf("Да", "Нет")), box.closing)
        assertEquals(3, box.parts.size); assertTrue(box.asks)
    }

    @Test fun nothingMovesForWhatNobodyWaitsFor() {
        val c = ChatModel("x"); c.seen = true
        fun put(seq: Int, item: String) = c.apply(read("""{"t":"evs","chat":"x","events":[{"seq":$seq,"op":"put","item":$item}]}"""))
        put(1, """{"id":"n","kind":"notice","text":"x"}"""); assertEquals(1, c.unasked)
        c.apply(read("""{"t":"evs","chat":"x","events":[{"seq":2,"op":"state","state":{"status":"running"}}]}"""))
        put(3, """{"id":"a","kind":"text","text":"x"}"""); assertEquals(1, c.unasked)
        c.apply(read("""{"t":"evs","chat":"x","events":[{"seq":4,"op":"state","state":{"status":"running","own":true}}]}"""))
        put(5, """{"id":"b","kind":"text","text":"x"}"""); assertEquals(2, c.unasked)
    }

    @Test fun steps() {
        fun info(tool: String, input: String, state: String = "done") = ToolInfo.of(Item("a", "tool", tool = tool, inputRaw = input, state = state)).let { it.title to it.detail }
        assertEquals("make" to null, info("Bash", """{"command":"cd /x/y && make"}"""))
        assertEquals("Build" to "make", info("Bash", """{"command":"# first\nmake","description":"Build"}"""))
        assertEquals("Edit gate.go" to "gate/gate.go · 2 lines", info("Edit", """{"file_path":"/Users/me/Dev/garden/gate/gate.go","new_string":"a\nb"}"""))
        assertEquals("Writing gate.go" to "2 lines", info("Write", """{"file_path":"/a/gate.go","content":"one\ntw""", "streaming"))
        assertEquals("garden · water" to null, info("mcp__garden__water", "{}"))
        assertEquals(listOf(0 to "a", -1 to "b", 1 to "c", 0 to "d"), diff("a\nb\nd", "a\nc\nd"))
    }

    @Test fun paceOfAPhone() {
        val p = Pace(); var now = 1L
        fun run(frames: Int, ms: Int) = (1..frames).count { now += ms * 1_000_000L; p.step(now) != null }
        run(300, 16); assertEquals(0, p.level); assertTrue(p.fade)
        run(1, 200); assertEquals("one late frame is nothing", 0, p.level)
        run(20, 40); assertTrue(p.level >= 1); assertFalse(p.fade)
        run(60, 40); assertEquals(3, p.level); assertEquals(10, run(40, 16))
        run(3000, 16); assertEquals(0, p.level)
    }

    @Test fun theSpring() {
        for (dt in listOf(1 / 120f, 1 / 60f, 0.05f)) {
            var left = 600f; var v = 0f; var t = 0f
            while (t < 1.2f) { val (by, speed) = End.spring(left, v, dt); assertTrue(by >= 0 && by <= left); left -= by; v = speed; t += dt }
            assertTrue("$dt: $left", left < 1f)
        }
    }
}
