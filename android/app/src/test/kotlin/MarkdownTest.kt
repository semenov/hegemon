package app.lunokod

import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonObject
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

/** An agent's Markdown taken apart, as on the iPhone (AnswerTests.swift). */
class MarkdownTest {
    @After fun back() { Known.projects(emptyList()); Known.tasks = emptyMap() }

    @Test fun bothKindsOfNumbers() {
        assertEquals(listOf(Link.Task("t-k7f3xq"), Link.Task("hgm-abcdef")), Inline.marks("See T-k7f3xq and hgm-abcdef, not t-shirts, t-mobile, a/t-k7f3xq, t-k7f3xq9, sch-k7f3xq, w-k7f3xq").mapNotNull { it.link })
    }
    @Test fun aTitleForANumber() {
        val told = TaskNames().with(wire.parseToJsonElement("""{"names":{"t-k7f3xq":"Dark icon","hgm-abcdef":"Old"},"at":5}""") as kotlinx.serialization.json.JsonObject)
        assertEquals(5L, told.at); assertEquals(told.told, TaskNames().with(told.json).told)
        Known.tasks = told.without("hgm-abcdef").told
        val shown = styled(Inline.marks("After t-k7f3xq goes hgm-abcdef."), 17f, "", null)
        assertEquals("After ◆\u00a0Dark icon goes ◆hgm\u2011abcdef.", shown.text)
        assertEquals("After t-k7f3xq goes ◆hgm\u2011abcdef.", shown.written())
        assertEquals(80, TaskNames.short("я".repeat(200)).length)
    }
    private fun p(s: String) = Block.Paragraph(Words(s))
    private fun li(s: String, marker: String = "•", indent: Int = 0) = Block.Entry(marker, Words(s), indent)
    private fun code(lang: String, s: String, open: Boolean = false) = Block.Code(lang, s, open)
    private fun row(vararg s: String) = s.map { Words(it) }

    @Test fun lists() {
        assertEquals(listOf(p("Changed:"), li("one goes on"), li("inner", "•", 1), li("two"), li("first", "1."), li("second", "2."), li("to do", "☐"), li("done", "☑")),
            Markdown.parse("Changed:\n- one\n  goes on\n  - inner\n* two\n\n1. first\n2) second\n\n- [ ] to do\n- [x] done"))
        assertEquals(listOf(p("-5 degrees\n2026. A year\n-")), Markdown.parse("-5 degrees\n2026. A year\n-"))
    }
    @Test fun tables() {
        assertEquals(listOf(Block.Table(listOf(row("a", "b"), row("1", ""), row("`x | y`", "2"))), p("After")), Markdown.parse("| a | b |\n|:--|--:|\n| 1 | |\n| `x \\| y` | 2\nAfter"))
        assertEquals("no line under its head", listOf(p("| a | b |\n| 1 | 2 |")), Markdown.parse("| a | b |\n| 1 | 2 |"))
    }
    @Test fun codeBlocks() {
        assertEquals(listOf(p("Run:"), code("sh", "# a\n\nls"), p("Then")), Markdown.parse("Run:\n```sh\n# a\n\nls\n```\nThen"))
        assertEquals("still being written", listOf(code("swift", "let a", true)), Markdown.parse("```swift\nlet a"))
        assertEquals("one inside another", listOf(code("md", "```sh\nls\n```"), p("End")), Markdown.parse("````md\n```sh\nls\n```\n````\nEnd"))
        assertEquals(listOf(code("", "```")), Markdown.parse("~~~\n```\n~~~"))
        assertEquals("code in a line", listOf(p("```ls -l``` lists\nmore")), Markdown.parse("```ls -l``` lists\nmore"))
        assertEquals(listOf(li("Build:", "1."), code("sh", "cd x\n  make"), li("Look", "2.")), Markdown.parse("1. Build:\n   ```sh\n   cd x\n     make\n   ```\n2. Look"))
    }
    @Test fun others() {
        assertEquals(listOf(Block.Heading(1, Words("Head")), p("#no"), Block.Rule, Block.Quote(listOf(p("said"), li("in it"))), Block.Picture("a gate", "my gate.png")),
            Markdown.parse("# Head\n#no\n---\n> said\n> - in it\n![a gate](<my gate.png>)"))
        assertEquals(emptyList<Block>(), Markdown.parse(""))
        assertEquals("Gate: It shuts. • a • b", Markdown.plain("## Gate\n\nIt **shuts**.\n\n- a\n- `b`"))
    }

    /** What an answer looks like at each letter of it, written on, is what it'd be read anew. */
    @Test fun writtenOnIsAsReadAnew() {
        val all = listOf(File("src/demo/assets/words.md").readText(), "a\n\n````md\n```sh\n\nls\n```\n````\n\nEnd", "1. x\n   ```\n   y\n\n   z\n   ```\n2. w\n\n```ls``` in\n\n~~~\n```\n\n~~~\nq", "| a | b |\n|--|--|\n| `x \\| y` | 2 |\n\n> q\n> - w\n\n\n---")
        for (text in all) { val w = Written(); for (n in 0..text.length) { val s = text.take(n); assertEquals("«${s.takeLast(60)}»", Markdown.parse(s), w.parse(s)) } }
        val w = Written(); w.parse("one\n\ntwo\n\nthree"); assertEquals("another text", Markdown.parse("one\n\nfour"), w.parse("one\n\nfour"))
    }

    private fun looks(s: String) = Inline.read(s).joinToString("|") { r -> (if (r.bold) "b" else "") + (if (r.italic) "i" else "") + (if (r.code) "c" else "") + (if (r.strike) "s" else "") + (if (r.link != null) "l" else "") + ":" + r.text }
    @Test fun inline() {
        for ((s, want) in listOf("a **b** c" to ":a |b:b|: c", "***x***" to "bi:x", "**a *b* c**" to "b:a |bi:b|b: c", "snake_case_name" to ":snake_case_name", "2 * 3 * 4" to ":2 * 3 * 4", "~~no~~" to "s:no",
            "`a **b**`" to "c:a **b**", "**half" to ":**half", "[a `b`](x.md) z" to "l:a |cl:b|: z", "\\*a\\*" to ":*a*", "a &lt; b" to ":a < b", "`` a`b ``" to "c:a`b", "[x](a(b).md)" to "l:x", "[no] (x)" to ":[no] (x)")) assertEquals(s, want, looks(s))
        assertEquals(Link.File("x.md"), Inline.read("[a](x.md)")[0].link); assertEquals(Link.Web("https://a.b/c"), Inline.read("<https://a.b/c>")[0].link)
    }
    @Test fun ours() {
        Known.projects(listOf("Garden", "my-shop"))
        fun links(s: String) = Inline.read(s).mapNotNull { it.link }
        assertEquals(listOf(Link.Task("hgm-a1b2c3"), Link.Project("Garden", true), Link.Project("my-shop", false)), links("HGM-a1b2c3 in #garden, `my-shop`, #nobody, a/hgm-a1b2c3"))
        assertEquals(listOf(Link.Site("http://localhost:5173/x")), links("Open localhost:5173/x."))
        assertEquals(listOf(Run("see "), Run("https://a.b/c?d=(e)", link = Link.Web("https://a.b/c?d=(e)")), Run(", **so**")), Inline.marks("see https://a.b/c?d=(e), **so**"))
    }

    /** protocol/replies.json, which the server's and the iPhone's tests hold too. */
    @Test fun readyAnswers() {
        val all = wire.parseToJsonElement(File(System.getProperty("protocol"), "replies.json").readText()).jsonObject.all("cases")
        assertEquals(15, all.size)
        for (c in all) {
            val got = Closing.of(c.str("text")); val body = got?.let { listOfNotNull(it.rest.ifEmpty { null }, it.question).joinToString("\n\n") } ?: c.str("text")
            assertEquals(c.str("text"), c.str("body"), body); assertEquals(c.all("replies").map { (it as JsonPrimitive).content }, got?.replies.orEmpty())
        }
    }
    /** protocol/links.json: a link and a picture lead where the server finds them, however the path is written. */
    @Test fun linkTargets() {
        val all = wire.parseToJsonElement(File(System.getProperty("protocol"), "links.json").readText()).jsonObject.all("cases")
        assertTrue(all.size >= 30)
        for (c in all) {
            val written = c.str("written"); val src = c.str("src").ifEmpty { null }
            assertEquals(written, listOf(if (src != null) Block.Picture("it", src) else p("![it]($written)")), Markdown.parse("![it]($written)"))
            val runs = Inline.plain("See [it]($written) and (that)")
            assertEquals(written, listOfNotNull(src?.let { Link.of(it) }), runs.mapNotNull { it.link })
            if (src != null && !src.startsWith("http")) assertEquals(written, Link.File(src), Link.of(src))
            if (src != null) assertEquals(written, "See it and (that)", runs.joinToString("") { it.text })
        }
        for (web in listOf("mailto:a@b.co", "tel:123", "x.y:z", "https://example.org/a.go:12")) assertEquals(Link.Web(web), Link.of(web))
        assertEquals("See [i](/a b/c (1).md)", ItemBox.wholeLink("See [it](/a b/c (1).md) now", 5))
    }
    /** The line a link names, and the file's name without it (testLinesOfALink on the iPhone). */
    @Test fun linesOfALink() {
        for ((src, lines) in listOf("src/main.go:12" to Lines(12), "main.go:12:3" to Lines(12), "/a b/main.go:12-20" to Lines(12, 20), "main.go:20-12" to Lines(12, 20), "main.go#L12" to Lines(12), "main.go#L12-L20" to Lines(12, 20),
            "main.go#L12-20" to Lines(12, 20), "a%20b/main.go#L7" to Lines(7))) { assertEquals(src, lines, LinkTarget.lines(src)); assertEquals(src, "main.go", LinkTarget.name(src)) }
        for (src in listOf("main.go", "main.go:0", "notes.md#part", "main.go:99999999999999999999", "v1.2/file")) assertNull(src, LinkTarget.lines(src))
        assertEquals("notes.md", LinkTarget.name("a/notes.md#part"))
        val sheet = CodeSheet.of("a\n" + "b".repeat(CodeSheet.LONGEST * 2 + 5) + "\nc\nd\n", null)
        assertEquals(0..0, sheet.rows(Lines(1))); assertEquals(1..3, sheet.rows(Lines(2))); assertEquals(1..4, sheet.rows(Lines(2, 3))); assertEquals(5..5, sheet.rows(Lines(4, 9))); assertEquals(5..5, sheet.rows(Lines(70)))
    }
    @Test fun aLinkComesWhole() {
        val t = "See [the gate](https://a.b/c) now"
        assertEquals("See ", ItemBox.wholeLink(t, 4)); assertEquals("See [th](https://a.b/c)", ItemBox.wholeLink(t, 6)); assertEquals("See [the gate](https://a.b/c)", ItemBox.wholeLink(t, 20)); assertEquals(t, ItemBox.wholeLink(t, t.length))
    }
    @Test fun widthsOfColumns() {
        assertArrayEquals(intArrayOf(50, 250), columns(intArrayOf(50, 900), intArrayOf(40, 80), 300))
        assertArrayEquals(intArrayOf(180, 120), columns(intArrayOf(200, 900), intArrayOf(180, 80), 300))
    }
    @Test fun colorsKeepTheLetters() {
        val text = "fun a() { // no\n  val s = \"x\\\"y\" /* b\n c */ + 12\n}\n" + "x = 1\n".repeat(100)
        for (l in listOf("kotlin", "python", "sh", "json", "nothing")) {
            assertEquals(text.trimEnd('\n'), CodePieces.whole(text, Syntax.lang(l)).joinToString("\n") { it.text }.trimEnd('\n'))
            val g = CodePieces(Syntax.lang(l)); var last = ""
            for (n in 0..200) { last = g.grow(text.take(n)).joinToString("\n") { it.text } }
            assertEquals(text.take(200).trimEnd('\n'), last.trimEnd('\n'))
        }
        assertNull(Syntax.lang("nothing"))
    }
    @Test fun webAddresses() {
        assertNull(WebPicture.of("shots/a.png")); assertNull(WebPicture.of("file:///a.png")); assertEquals("a.b", WebPicture.of("https://a.b/c.png")?.host)
        assertEquals("xn--80ak6aa92e.com", WebPicture.of("https://аррӏе.com/x.png")?.host)
    }
}
