package ai.semenov.hegemon

import androidx.compose.runtime.Immutable

/** A paragraph's words, or a cell's: read once, off the main thread if it's for an old message (`Block.prepare`). */
@Immutable class Words private constructor(val source: String, private val plain: Boolean) {
    constructor(source: String) : this(source, false)
    val runs: List<Run> by lazy { if (plain) Inline.marks(source) else Inline.read(source) }
    override fun equals(other: Any?) = other is Words && other.source == source && other.plain == plain
    override fun hashCode() = source.hashCode()
    override fun toString() = source
    /** Those that aren't Markdown: as they were typed, with web addresses, tasks and projects to tap. */
    companion object { fun plain(source: String) = Words(source, true) }
}

/** What an answer is made of. Each is drawn by itself, so one that stays equal isn't drawn again (docs/android.md, A growing answer). */
@Immutable sealed interface Block {
    data class Paragraph(val words: Words) : Block
    data class Heading(val level: Int, val words: Words) : Block
    /** One entry of a list; a block of its own, so that a list too grows only at its end. */
    data class Entry(val marker: String, val words: Words, val indent: Int) : Block
    data class Quote(val inner: List<Block>) : Block
    data class Code(val lang: String, val code: String, val open: Boolean) : Block {
        /** Colored whole; only for one that's closed. */
        val pieces by lazy { CodePieces.whole(code, Syntax.lang(lang)) }
    }
    data class Table(val rows: List<List<Words>>) : Block
    data object Rule : Block
    /** A picture on a line of its own: `![alt](src)`. */
    data class Picture(val alt: String, val src: String) : Block

    /** Does now what would else be done as it's drawn. */
    fun prepare() {
        when (this) {
            is Paragraph -> words.runs
            is Heading -> words.runs
            is Entry -> words.runs
            is Quote -> inner.forEach { it.prepare() }
            is Code -> if (!open) pieces
            is Table -> rows.forEach { r -> r.forEach { it.runs } }
            else -> {}
        }
    }
}

/**
 * Markdown as agents write it: the same rules as `MD` in Markdown.swift. Tolerant of what's half written, since it's drawn while it comes:
 * an open code fence is code up to the end, a mark without its pair is a letter.
 */
object Markdown {
    fun parse(text: String): List<Block> {
        val out = ArrayList<Block>(); val para = ArrayList<String>()
        val lines = text.split('\n')
        fun flush() { if (para.isNotEmpty()) { out += Block.Paragraph(Words(para.joinToString("\n"))); para.clear() } }
        var i = 0
        while (i < lines.size) {
            val line = lines[i]; val t = line.blankTrim()
            val fence = Fence.of(t)
            if (fence != null) {
                flush()
                val code = ArrayList<String>(); var closed = false; val indent = line.indexOf(fence.marks)
                i++
                while (i < lines.size) { if (fence.ends(lines[i].blankTrim())) { closed = true; break }; code += lines[i++] }
                out += Block.Code(fence.lang, left(code.joinToString("\n"), indent), !closed)
                i++
                continue
            }
            if (t.isEmpty()) { flush(); i++; continue }
            val alone = heading(t) ?: picture(t) ?: if (t == "---" || t == "***" || t == "___") Block.Rule else null
            if (alone != null) { flush(); out += alone; i++; continue }
            if (t.startsWith('>')) {
                flush()
                val q = ArrayList<String>()
                while (i < lines.size) { val l = lines[i].blankTrim(); if (!l.startsWith('>')) break; q += l.drop(1).blankTrim(); i++ }
                out += Block.Quote(parse(q.joinToString("\n")))
                continue
            }
            if (t.startsWith('|') && i + 1 < lines.size && isTableRule(lines[i + 1])) {
                flush()
                val rows = arrayListOf(cells(t))
                i += 2
                while (i < lines.size) { val l = lines[i].blankTrim(); if (!l.startsWith('|')) break; rows += cells(l); i++ }
                out += Block.Table(rows)
                continue
            }
            val first = entry(line)
            if (first != null) {
                flush()
                var e: Block.Entry = first
                i++
                while (i < lines.size) {
                    val next = entry(lines[i]); val more = lines[i].blankTrim()
                    if (next != null) { out += e; e = next }
                    else if (more.isNotEmpty() && lines[i].startsWith("  ") && Fence.of(more) == null) e = e.copy(words = Words(e.words.source + " " + more))
                    else break
                    i++
                }
                out += e
                continue
            }
            para += line
            i++
        }
        flush()
        return out
    }

    /**
     * The line a code block begins with, and which one ends it: the same marks, no fewer, and nothing after them. So a block of four may have one of
     * three in it, and "```ls```" alone on a line is no block.
     */
    internal class Fence private constructor(val marks: String, val lang: String) {
        fun ends(t: String) = t.startsWith(marks) && t.all { it == marks[0] }
        companion object {
            fun of(t: String): Fence? {
                val c = t.firstOrNull()
                if (c != '`' && c != '~') return null
                val n = t.indexOfFirst { it != c }.let { if (it < 0) t.length else it }; val lang = t.drop(n).blankTrim()
                return if (n >= 3 && (c == '~' || '`' !in lang)) Fence(t.take(n), lang) else null
            }
        }
    }
    internal fun String.blankTrim() = trim { it == ' ' || it == '\t' || it == '\r' }

    /** The code of a block that stands inside a list, without the list's own indent. */
    internal fun left(code: String, indent: Int) = if (indent == 0) code else code.split('\n').joinToString("\n") { l -> l.drop(minOf(indent, l.length - l.trimStart(' ').length)) }

    private fun heading(t: String): Block? {
        val level = t.takeWhile { it == '#' }.length
        return if (level in 1..6 && t.getOrNull(level) == ' ') Block.Heading(level, Words(t.drop(level + 1))) else null
    }

    /** `![alt](src)`, `![alt](<src with spaces>)`, with an optional "title", alone on the line. */
    private fun picture(t: String): Block? {
        if (!t.startsWith("![") || !t.endsWith(")")) return null
        val mid = t.indexOf("](").takeIf { it > 0 } ?: return null
        val alt = t.substring(2, mid)
        val inner = t.substring(mid + 2, t.length - 1).blankTrim()
        if (']' in alt || inner.isEmpty()) return null
        val src = if (inner.startsWith('<') && '>' in inner) inner.substring(1, inner.indexOf('>')) else inner.takeWhile { !it.isWhitespace() }.also { if (')' in it) return null }
        return if (src.isEmpty()) null else Block.Picture(alt, src)
    }

    private fun entry(line: String): Block.Entry? {
        val indent = line.takeWhile { it == ' ' }.length / 2; val t = line.blankTrim()
        if (t.length >= 2 && t[0] in "-*+" && t[1] == ' ') {
            val s = t.drop(2)
            return when {
                s.startsWith("[ ] ") -> Block.Entry("☐", Words(s.drop(4)), indent)
                s.startsWith("[x] ", ignoreCase = true) -> Block.Entry("☑", Words(s.drop(4)), indent)
                else -> Block.Entry("•", Words(s), indent)
            }
        }
        val digits = t.takeWhile { it in '0'..'9' }
        if (digits.length !in 1..3 || t.length < digits.length + 2 || t[digits.length] !in ".)" || t[digits.length + 1] != ' ') return null
        return Block.Entry("$digits.", Words(t.drop(digits.length + 2)), indent)
    }

    private fun isTableRule(line: String) = line.blankTrim().let { t -> t.startsWith('|') && '-' in t && t.all { it in "|-: " } }
    /** "\|" is a stroke in a cell, not the end of it. */
    private fun cells(row: String) = row.removePrefix("|").let { if (it.endsWith("\\|")) it else it.removeSuffix("|") }.split(stroke).map { Words(it.replace("\\|", "|").blankTrim()) }
    private val stroke = Regex("(?<!\\\\)\\|")

    /** In one line, without the marks: for a card or a row. Only the start of a long one. */
    fun plain(s: String): String {
        val cut = s.length > 700
        var out = plain(parse(if (cut) s.take(700) + "…" else s))
        // Cut off in the middle, here or on the computer: a mark may have lost its pair.
        if (cut || s.endsWith("…") || s.startsWith("…")) out = out.replace("**", "").replace("`", "")
        return out
    }
    private val spaces = Regex("\\s+")
    private fun line(w: Words) = Words(w.source.trim().replace(spaces, " ")).runs.joinToString("") { it.text }
    private fun plain(blocks: List<Block>): String = blocks.mapIndexed { i, b ->
        when (b) {
            is Block.Paragraph -> line(b.words)
            // On a line with what follows, a heading needs an end.
            is Block.Heading -> line(b.words).let { if (i < blocks.lastIndex && it.lastOrNull()?.isLetterOrDigit() == true) "$it:" else it }
            is Block.Entry -> b.marker + " " + line(b.words)
            is Block.Quote -> plain(b.inner)
            is Block.Code -> b.code.trim().replace(spaces, " ")
            is Block.Table -> b.rows.joinToString("; ") { r -> r.map(::line).filter { it.isNotEmpty() }.joinToString(" · ") }
            is Block.Picture -> b.alt.ifEmpty { b.src.substringAfterLast('/') }
            Block.Rule -> ""
        }
    }.filter { it.isNotEmpty() }.joinToString(" ")

    /** A few lines of it as words: no numbers of lists, no marks. */
    fun preview(s: String) = s.lineSequence().map { it.trim().replace("**", "").replace("`", "").replace(marker, "") }.filter { it.isNotEmpty() }.joinToString(" ")
    private val marker = Regex("^(\\d+\\.|-)\\s*")
}

/**
 * An answer as it grows. An empty line outside a code block ends whatever was before it, so what's above the last one is parsed once, and a long
 * code block isn't gone through anew for each letter. Always the same blocks as `Markdown.parse` of the whole (MarkdownTest holds that).
 */
class Written {
    private var text = ""
    private var done = ArrayList<Block>()
    /** What's before this place is in `done`. */
    private var head = 0
    /** The line the look for ends of blocks has come to. */
    private var line = 0
    /** Of a code block that's open since `head`: how it began and where its code does. */
    private var fence: Markdown.Fence? = null
    private var code = 0
    private var indent = 0
    private var blocks: List<Block> = emptyList()

    fun parse(new: String): List<Block> {
        if (new == text) return blocks
        if (!new.startsWith(text)) { done = ArrayList(); head = 0; line = 0; fence = null }
        text = new
        while (true) {
            val nl = new.indexOf('\n', line)
            if (nl < 0) break
            val t = with(Markdown) { new.substring(line, nl).blankTrim() }
            val f = fence
            if (f != null) {
                if (f.ends(t)) { done += Block.Code(f.lang, Markdown.left(new.substring(code, maxOf(code, line - 1)), indent), false); fence = null; head = nl + 1 }
            } else if (Markdown.Fence.of(t)?.also { fence = it } != null) {
                done += Markdown.parse(new.substring(head, line))
                code = nl + 1; indent = new.indexOf(t[0], line) - line; head = line
            } else if (t.isEmpty()) {
                done += Markdown.parse(new.substring(head, line)); head = nl + 1
            }
            line = nl + 1
        }
        val f = fence
        val rest = if (f == null) Markdown.parse(new.substring(head)) else {
            // The last line may be the fence's end already, without its line break
            val closed = f.ends(with(Markdown) { new.substring(line).blankTrim() })
            listOf(Block.Code(f.lang, Markdown.left(if (closed) new.substring(code, maxOf(code, line - 1)) else new.substring(code), indent), !closed))
        }
        blocks = done + rest
        return blocks
    }
}

/** A stretch of a text that looks the same all along. */
@Immutable data class Run(val text: String, val look: Int = 0, val link: Link? = null) {
    val bold get() = look and BOLD != 0
    val italic get() = look and ITALIC != 0
    val code get() = look and CODE != 0
    val strike get() = look and STRIKE != 0
    companion object { const val BOLD = 1; const val ITALIC = 2; const val CODE = 4; const val STRIKE = 8 }
}

/** Where a tap leads. */
@Immutable sealed interface Link {
    data class Web(val url: String) : Link
    /** Something a project shows on the computer: `http://localhost:5173/`. */
    data class Site(val url: String) : Link
    /** A file on the computer, exactly as the answer has it. */
    data class File(val src: String) : Link
    data class Task(val key: String) : Link
    /** `hash`: the text has its # already. */
    data class Project(val name: String, val hash: Boolean) : Link

    companion object {
        private val scheme = Regex("^([a-zA-Z][a-zA-Z0-9+.-]*):.*", RegexOption.DOT_MATCHES_ALL)
        private val local = Regex("^https?://(?:[^/@]*@)?(localhost|127\\.0\\.0\\.1|0\\.0\\.0\\.0|\\[::1])(?=[:/?#]|$)", RegexOption.IGNORE_CASE)
        fun of(src: String): Link {
            val s = scheme.matchEntire(src)?.groupValues?.get(1)?.lowercase()
            if (s == null || s == "file") return File(src)
            val m = local.find(src) ?: return Web(src)
            return Site(src.substringBefore(':').lowercase() + "://localhost" + src.substring(m.range.last + 1))
        }
    }
}

/** The projects of the computer on the screen, for `#name`: whoever has the list tells it here. */
object Known { @Volatile var projects: Map<String, String> = emptyMap(); fun projects(names: List<String>) { projects = names.associateBy { it.lowercase() } } }

/** Bold, italic, struck out, `code`, links, as CommonMark has them; then what's ours: tasks' numbers, #projects, local addresses. */
object Inline {
    fun read(s: String): List<Run> = marked(join(nodes(s, null, 0)))

    /** Without what's ours, for a text to select in: the letters are those that were written. */
    fun plain(s: String): List<Run> = join(nodes(s, null, 0))

    /** What's ours in a text that isn't Markdown. */
    fun marks(s: String): List<Run> {
        val out = ArrayList<Run>(); var at = 0
        for (m in web.findAll(s)) {
            val url = m.value.trimEnd('.', ',', ':', ';', '!', '?', '…', '"', '\'').let { if (it.endsWith(')') && '(' !in it) it.dropLast(1) else it }
            if (m.range.first > at) out += Run(s.substring(at, m.range.first))
            out += Run(url, link = Link.of(url)); at = m.range.first + url.length
        }
        if (at < s.length) out += Run(s.substring(at))
        return marked(out)
    }
    private val web = Regex("\\bhttps?://[^\\s<>«»]+", RegexOption.IGNORE_CASE)

    private class Node(val text: String, val link: Link?, val base: Int, val mark: Char = ' ', var count: Int = 0, val opens: Boolean = false, val closes: Boolean = false) {
        var look = base
        val size = count
        /** Marks that found no pair: letters. */
        var left = 0
        /** What's between a pair can't pair with something outside it any more. */
        fun close() { left += count; count = 0 }
        val shown get() = if (size == 0) text else mark.toString().repeat(count + left)
    }

    private const val PUNCTUATION = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
    private fun isPunct(c: Char) = c in PUNCTUATION || !c.isLetterOrDigit() && !c.isWhitespace() && !c.isSurrogate()

    private fun nodes(s: String, link: Link?, base: Int): List<Node> {
        val out = ArrayList<Node>(); val text = StringBuilder()
        fun flush() { if (text.isNotEmpty()) { out += Node(text.toString(), link, base); text.clear() } }
        var i = 0
        while (i < s.length) {
            val c = s[i]
            when {
                c == '\\' && i + 1 < s.length && s[i + 1] in PUNCTUATION -> { text.append(s[i + 1]); i += 2 }
                c == '`' -> {
                    val n = s.run(i); val end = codeEnd(s, i, n)
                    if (end < 0) { text.append(s, i, i + n); i += n } else {
                        flush()
                        var code = s.substring(i + n, end).replace('\n', ' ')
                        if (code.length > 2 && code.first() == ' ' && code.last() == ' ' && code.isNotBlank()) code = code.substring(1, code.length - 1)
                        out += Node(code, link, base or Run.CODE)
                        i = end + n
                    }
                }
                c == '[' || c == '!' && s.getOrNull(i + 1) == '[' -> {
                    val picture = c == '!'; val l = if (link == null) linkAt(s, if (picture) i + 1 else i) else null
                    if (l == null) { text.append(c); i++ } else {
                        flush()
                        val (label, src, end) = l
                        if (picture) out += Node(label, null, base) else out += nodes(label, Link.of(src), base)
                        i = end
                    }
                }
                c == '<' -> {
                    val end = s.indexOf('>', i); val inner = if (end > 0) s.substring(i + 1, end) else ""
                    if (link == null && auto.matches(inner)) { flush(); out += Node(inner, Link.of(inner), base); i = end + 1 } else { text.append(c); i++ }
                }
                c == '&' -> { val e = entities.entries.firstOrNull { s.startsWith(it.key, i) }; text.append(e?.value ?: "&"); i += e?.key?.length ?: 1 }
                c == '*' || c == '_' || c == '~' -> {
                    val n = s.run(i); val before = s.getOrNull(i - 1) ?: ' '; val after = s.getOrNull(i + n) ?: ' '
                    val left = !after.isWhitespace() && (!isPunct(after) || before.isWhitespace() || isPunct(before))
                    val right = !before.isWhitespace() && (!isPunct(before) || after.isWhitespace() || isPunct(after))
                    if (c == '~' && n > 2 || !left && !right) text.append(s, i, i + n) else {
                        flush()
                        out += Node("", link, base, c, n, if (c == '_') left && (!right || isPunct(before)) else left, if (c == '_') right && (!left || isPunct(after)) else right)
                    }
                    i += n
                }
                else -> { text.append(c); i++ }
            }
        }
        flush()
        pair(out)
        return out
    }

    private val auto = Regex("(?:https?|mailto|ftp):[^\\s<>]+", RegexOption.IGNORE_CASE)
    private val entities = mapOf("&amp;" to "&", "&lt;" to "<", "&gt;" to ">", "&quot;" to "\"", "&#39;" to "'", "&nbsp;" to "\u00A0")
    private fun String.run(from: Int): Int { var j = from; while (j < length && this[j] == this[from]) j++; return j - from }

    /** Where the same number of ticks comes again; -1 if it doesn't. */
    private fun codeEnd(s: String, from: Int, n: Int): Int {
        var j = from + n
        while (j < s.length) { if (s[j] == '`') { val k = s.run(j); if (k == n) return j; j += k } else j++ }
        return -1
    }

    /** `[label](src "title")` at a bracket: the label, the address and where it ends. */
    private fun linkAt(s: String, from: Int): Triple<String, String, Int>? {
        var deep = 0; var i = from
        while (true) {
            when (s.getOrNull(i) ?: return null) {
                '\\' -> i++
                '`' -> { val n = s.run(i); val e = codeEnd(s, i, n); i = if (e < 0) i + n - 1 else e + n - 1 }
                '[' -> deep++
                ']' -> if (--deep == 0) break
            }
            i++
        }
        if (s.getOrNull(i + 1) != '(') return null
        val label = s.substring(from + 1, i)
        i += 2
        while (s.getOrNull(i)?.isWhitespace() == true) i++
        val src: String
        if (s.getOrNull(i) == '<') {
            val e = s.indexOf('>', i); if (e < 0 || '\n' in s.substring(i, e)) return null
            src = s.substring(i + 1, e); i = e + 1
        } else {
            val a = i; var open = 0
            while (i < s.length && !s[i].isWhitespace()) { if (s[i] == '(') open++; if (s[i] == ')' && --open < 0) break; if (s[i] == '\\') i++; i++ }
            src = s.substring(a, minOf(i, s.length)).replace(escaped, "$1")
        }
        while (s.getOrNull(i)?.isWhitespace() == true) i++
        val q = s.getOrNull(i)
        if (q == '"' || q == '\'') { val e = s.indexOf(q, i + 1); if (e < 0) return null; i = e + 1; while (s.getOrNull(i)?.isWhitespace() == true) i++ }
        return if (s.getOrNull(i) == ')' && label.isNotEmpty()) Triple(label, src, i + 1) else null
    }
    private val escaped = Regex("\\\\([!-/:-@\\[-`{-~])")

    /** CommonMark's rule for * and _: each end looks back for the nearest beginning of its kind. */
    private fun pair(all: List<Node>) {
        var c = 0
        while (c < all.size) {
            val end = all[c]
            if (end.size == 0 || !end.closes || end.count == 0) { c++; continue }
            var o = c - 1
            while (o >= 0) {
                val n = all[o]
                if (n.mark == end.mark && n.size > 0 && n.opens && n.count > 0 && (if (end.mark == '~') n.count == end.count
                    else !((n.closes || end.opens) && (n.size + end.size) % 3 == 0 && (n.size % 3 != 0 || end.size % 3 != 0)))) break
                o--
            }
            if (o < 0) { c++; continue }
            val begin = all[o]
            val n = if (end.mark == '~') end.count else if (begin.count >= 2 && end.count >= 2) 2 else 1
            val look = if (end.mark == '~') Run.STRIKE else if (n == 2) Run.BOLD else Run.ITALIC
            for (k in o + 1..<c) { all[k].look = all[k].look or look; all[k].close() }
            begin.count -= n; end.count -= n
        }
    }

    private fun join(all: List<Node>): List<Run> {
        val out = ArrayList<Run>()
        for (n in all) {
            val t = n.shown
            if (t.isEmpty()) continue
            val last = out.lastOrNull()
            if (last != null && last.look == n.look && last.link == n.link && !last.code) out[out.lastIndex] = last.copy(text = last.text + t) else out += Run(t, n.look, n.link)
        }
        return out
    }

    // What's ours

    /** As the server's keyRe: not inside a path or base64. */
    private val key = Regex("(?:^|[^\\w/+=-])(hgm-[a-z0-9]{6})\\b", RegexOption.IGNORE_CASE)
    private val hash = Regex("(?:^|[^\\p{L}\\p{N}_/+=#-])(#([\\p{L}\\p{N}][\\p{L}\\p{N}._-]{0,63}))")
    private val site = Regex("(?<![\\w/.@:-])(?:https?://)?(?:localhost|127\\.0\\.0\\.1|0\\.0\\.0\\.0|\\[::1]):\\d{2,5}(?:/[^\\s<>\"'`|)\\]}«»]*)?", RegexOption.IGNORE_CASE)

    private fun marked(runs: List<Run>): List<Run> {
        val known = Known.projects
        val text = runs.joinToString("") { it.text }
        val places = ArrayList<Pair<IntRange, Link>>()
        if ("localhost" in text || "0.0." in text || "[::1]" in text) for (m in site.findAll(text)) {
            val t = m.value.trimEnd('.', ',', ':', ';', '!', '?', '…')
            (Link.of(if (t.startsWith("http", true)) t else "http://$t") as? Link.Site)?.let { places += m.range.first..<m.range.first + t.length to it }
        }
        if (text.contains("hgm-", true)) for (m in key.findAll(text)) m.groups[1]!!.let { places += it.range to Link.Task(it.value.lowercase()) }
        if (known.isNotEmpty() && '#' in text) for (m in hash.findAll(text)) {
            val r = m.groups[1]!!.range; var name = m.groupValues[2]
            while (name.isNotEmpty() && name.lowercase() !in known && name.last() in ".-_") name = name.dropLast(1)
            val next = text.getOrNull(r.first + 1 + name.length)
            if (next != null && (next.isLetterOrDigit() || next in "_-/")) continue
            known[name.lowercase()]?.let { places += r.first..r.first + name.length to Link.Project(it, true) }
        }
        if (places.isEmpty() && (known.isEmpty() || runs.none { it.code })) return runs
        places.sortBy { it.first.first }
        val out = ArrayList<Run>(); var at = 0
        for (r in runs) {
            val end = at + r.text.length
            val project = if (r.code && r.link == null && r.text.length > 1) known[r.text.lowercase()] else null
            val mine = if (r.link != null) emptyList() else places.filter { (p, _) -> p.first >= at && p.last < end && (!r.code || p.first == at && p.last == end - 1) }
            if (project != null && mine.isEmpty()) out += Run(r.text, r.look and Run.CODE.inv(), Link.Project(project, false))
            else {
                var from = at
                for ((p, l) in mine) {
                    if (p.first < from) continue
                    if (p.first > from) out += r.copy(text = text.substring(from, p.first))
                    out += Run(text.substring(p.first, p.last + 1), if (l is Link.Site) r.look else r.look and Run.CODE.inv(), l)
                    from = p.last + 1
                }
                if (from < end) out += r.copy(text = text.substring(from, end))
            }
            at = end
        }
        return out
    }
}
