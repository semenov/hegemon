package ai.semenov.hegemon

import kotlinx.serialization.json.jsonObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** What docs/android-chat.md tells of: quotes, the search in a chat, a place of a site, a limit's end, signing an agent in, another agent. */
class ChatMoreTest {
    private fun item(s: String) = wire.decodeFromString(Item.serializer(), s)
    private fun chat(vararg items: String, meta: ChatMeta = ChatMeta("c", "atlas")) = ChatModel("c").also { c -> c.piece(items.map { ItemBox(item(it), true) }, meta, c.todos, c.done, 0, 0) }

    @Test fun quotes() {
        val a = Quote.words("  one\n\ntwo\uFFFC ")!!; val b = Quote.code("let a = 1", "swift", "ios/App.swift:12")
        assertEquals("> one\n>\n> two\n\n> `ios/App.swift:12`\n> ```swift\n> let a = 1\n> ```\n\nWhy?", Quote.join(listOf(a, b), "Why?"))
        for (words in listOf("Why?", "", "a\n\n> b", "\nx")) assertEquals(listOf(a, b) to words, Quote.split(Quote.join(listOf(a, b), words)))
        // Nothing typed changes by being read
        for (s in listOf("> a\nb", ">a\n\nb", "a > b", ">  a\n\n\n")) { val (q, w) = Quote.split(s); assertEquals(s, Quote.join(q, w)) }
        assertEquals("ios/App.swift:12" to "let a = 1", b.code!!.let { it.place to it.text }); assertNull(a.code); assertNull(Quote.words(" \n "))
        assertEquals("a ``` in it", Quote.code("a ``` in it").code!!.text); assertTrue(Quote.code("a ``` in it").body.startsWith("````"))
    }

    @Test fun linesOfAFile() {
        val s = CodeSheet.of("a\n\tb\n" + "x".repeat(4100) + "\nd", null)
        assertEquals("`x/a.kt:1-2`\n```kt\na\n\tb\n```", s.quote("x/a.kt", 0, 1)!!.body)
        val long = s.lines.indexOfFirst { it.number == 3 } + 1
        assertNull("a piece of a long line", s.lines[long].number)
        val q = s.quote("x/a.kt", long, long)!!; assertEquals("x/a.kt:3", q.code!!.place); assertEquals(4100, q.code!!.text.length)
        assertEquals("b\nx", s.copied(1, "b", 2, "x")); assertEquals("a\n    b\n", s.copied(0, "a", 2, "")); assertEquals("a", s.lines[0].shown.text)
        assertNull(s.quote("x", 0, 99)); assertNull(CodeSheet.of("\n\n", null).quote("x", 0, 1))
    }

    @Test fun wordsOfASearch() {
        fun at(q: String, s: String) = SearchWords(q).places(s).map { s.substring(it) }
        assertEquals(listOf("Зелёный буй"), at("зеленый  буй", "Зелёный буй и буй")); assertEquals(listOf("буй", "зелён"), at("зелен буй", "буй зелёный"))
        assertEquals(emptyList<String>(), at("", "a")); assertEquals(emptyList<String>(), at("b", "a"))
    }

    @Test fun aPieceOfAChat() {
        val c = chat("""{"id":"a","kind":"text","text":"1"}""", """{"id":"b","kind":"text","text":"2"}""")
        c.after(listOf(ItemBox(item("""{"id":"b","kind":"text"}"""), true), ItemBox(item("""{"id":"d","kind":"text"}"""), true)), 3)
        assertEquals("a,b,d", c.boxes.joinToString(",") { it.id }); assertEquals(3, c.later)
    }

    @Test fun afterALimit() {
        val now = 1_798_700_000_000
        assertEquals("Goes on by itself any moment now", Times.goesOn(now, true, now))
        val limit = """{"id":"t","kind":"turn","error":"limit","limit":true}"""
        val c = chat("""{"id":"u","kind":"user","text":"a","state":"sent"}""", limit); assertTrue(c.canContinue(c.boxes.last().item)); assertFalse(c.brokeOffSignedOut)
        val d = chat(limit, """{"id":"u","kind":"user","text":"a","state":"sent"}"""); assertFalse("something has been said since", d.canContinue(d.boxes.first().item))
        assertTrue(chat("""{"id":"t","kind":"turn","error":"x","signin":"codex"}""").brokeOffSignedOut)
    }

    @Test fun signedOutOf() {
        assertEquals(Engine.Codex, signedOut("codex", null)); assertEquals(Engine.Claude, signedOut(null, "Claude is signed out: run it")); assertEquals(Engine.OpenCode, signedOut(null, "OpenCode Go isn't connected on this Mac"))
        assertNull(signedOut(null, "It broke")); assertNull(signedOut(null, null))
    }

    @Test fun signingIn() {
        fun s(kind: String, state: String, browser: Boolean = false) = AgentSetup("codex", kind, state, browser = browser)
        fun both(state: String, setup: AgentSetup? = null, way: String? = "app", renewing: Boolean = false, trouble: Boolean = false) = Connecting.now(state, renewing, trouble, setup, way) to Connecting.next(state, renewing, trouble, setup, way)
        assertEquals(Connecting.Now.Looking to "install", both("absent")); assertEquals(Connecting.Now.Installing to null, both("absent", s("install", "working")))
        assertEquals(Connecting.Now.Looking to "signin", both("signed_out", s("install", "done"))); assertEquals(Connecting.Now.Signing to null, both("signed_out", s("signin", "working")))
        assertEquals(Connecting.Now.Code to null, both("signed_out", s("signin", "open"))); assertEquals(Connecting.Now.Browser to null, both("signed_out", s("signin", "open", true)))
        assertEquals(Connecting.Now.Ready to null, both("ready", s("signin", "done"))); assertEquals("its sign-in ends soon", Connecting.Now.Looking to "signin", both("ready", renewing = true))
        assertEquals("only at the computer", Connecting.Now.Elsewhere to null, both("signed_out", way = "here")); assertEquals(Connecting.Now.Failed to null, both("signed_out", s("signin", "failed")))
        assertEquals(Connecting.Now.Failed to null, both("absent", trouble = true)); assertEquals(Connecting.Now.NoPlan to null, both("no_plan")); assertEquals(Connecting.Now.Closed to null, both("closed"))
        assertEquals("the way isn't known yet", Connecting.Now.Looking to null, both("signed_out", way = null))
    }

    @Test fun anotherAgent() {
        val l = ListState.of(wire.parseToJsonElement("""{"chats":[],"moves":[{"engine":"","model":"opus","name":"Claude"},{"engine":"codex","model":"cx:gpt-6-luna","name":"Codex","low":true},{"engine":"antigravity","model":"ag:x","name":"Antigravity"}]}""").jsonObject)!!
        assertEquals("Codex,Antigravity", l.moves(Engine.Claude).joinToString(",") { it.name }); assertEquals("Antigravity", l.taskMoves(Engine.Claude).joinToString(",") { it.name }); assertEquals("Claude,Antigravity", l.moves(Engine.Codex).joinToString(",") { it.name })
        val t = Todo("a", stage = "running", model = "opus", running = true); val on = ModelPick("opus"); val m = Models(null)
        assertNull(SwitchAsk.of(t, ModelPick("cx:gpt-6-luna"), on, m, Switched())); assertNotNull("what Google keeps, once", SwitchAsk.of(t, ModelPick("ag:x"), on, m, Switched())); assertNull(SwitchAsk.of(t, ModelPick("ag:x"), on, m, Switched(google = true)))
        assertNotNull("its background ends", SwitchAsk.of(t.copy(background = listOf(BgTask("b"))), ModelPick("cx:gpt-6-luna"), on, m, Switched())); assertNull(SwitchAsk.of(t.copy(background = listOf(BgTask("b"))), ModelPick("sonnet"), on, m, Switched()))
    }

    @Test fun aPlaceOfASite() {
        val p = SitePlace("http://localhost:5173/a`b", "main > h1", "<h1>```\nHi</h1>", SitePlace.Box(1.4, 2.0, 100.0, 20.0), 412.0, 800.0, 2.6, 412.0)
        assertEquals("http://localhost:5173/a'b" to "main > h1", p.quote.site); assertEquals(5, p.quote.body.split("\n").size); assertTrue(p.quote.body.contains("100×20 at 1, 2"))
        assertEquals(listOf(p.quote) to "Bigger", Quote.split(Quote.join(listOf(p.quote), "Bigger")))
        assertEquals("dist/a b+.html", SitePlace.address("http://localhost:4000/dist/a%20b+.html", true)); assertEquals("http://localhost:4000/x", SitePlace.address("http://localhost:4000/x", false))
    }

    @Test fun aQueuedOne() { assertTrue(item("""{"id":"u","kind":"user","text":"a","state":"sent","takeable":true}""").takeable) }
}
