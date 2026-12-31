package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import androidx.compose.ui.text.AnnotatedString

/** What stands at a line of a change; `Gap`: what's between two pieces, `Note`: git's own word. */
enum class DiffKind { Same, Added, Removed, Gap, Note }

/** A line of a file as it's drawn, or a piece of one that's too long. */
@Immutable class CodeLine(
    val text: AnnotatedString, /** None for a piece that isn't the line's beginning, and for what isn't a line of the file. */ val number: Int?,
    /** By how many letters it's indented: what doesn't fit goes on two further. */
    val indent: Int, val state: FileState? = null, /** Lines were taken out before it, after it. */ val cutAbove: Boolean = false, val cutBelow: Boolean = false, val diff: DiffKind? = null,
    /** The line as it is in the file, where that's something else: with its tabs. */ val raw: String? = null,
) {
    /** Without its end of line: a text that ends with one gets an empty line below, and cut to its height it can't be selected in (Compose 1.12). */
    val shown get() = if (text.text.endsWith('\n')) text.subSequence(0, text.length - 1) else text
}

/** A file's text ready to be drawn (CodePage.swift), made off the main thread: one of thousands of lines takes a moment. */
@Immutable class CodeSheet private constructor(val lines: List<CodeLine>, /** How many lines, as an editor counts them: the end of the last one begins none. */ val count: Int, /** Of the numbers' column. */ val digits: Int) {
    val diff get() = lines.firstOrNull()?.diff != null

    /** What's selected from one line to another below it, as it stands in the file. */
    fun copied(from: Int, first: String, to: Int, last: String): String = first + (if (lines[from].text.text.endsWith('\n')) "\n" else "") + lines.subList(from + 1, to).joinToString("") { it.text.text } + last

    /** Where lines of the file stand here, with all the pieces of a long one; past the end it's the last one. */
    fun rows(l: Lines): IntRange {
        val a = lines.indexOfLast { it.number != null && it.number <= l.from }.coerceAtLeast(0); val after = lines.indexOfFirst { it.number != null && it.number > l.to }
        return a..(if (after < 0) lines.lastIndex else maxOf(a, after - 1))
    }

    /** Where a line of the old one is in this one: what's before and after the change stays itself. */
    fun moved(line: Int, from: CodeSheet): Int {
        val a = from.lines; val b = lines; val most = minOf(a.size, b.size)
        var head = 0; while (head < most && a[head].text.text == b[head].text.text) head++
        if (line < head) return line
        var tail = 0; while (tail < most - head && a[a.size - 1 - tail].text.text == b[b.size - 1 - tail].text.text) tail++
        return (if (line >= a.size - tail) line + b.size - a.size else line).coerceIn(0, maxOf(0, b.size - 1))
    }

    companion object {
        /** Of one color: some megabytes of a log, or minified code in lines of thousands of letters. */
        private const val COLORED = 2_000_000
        /** A line's piece, some 45 rows on a phone. */
        const val LONGEST = 2000

        fun of(text: String, lang: Syntax.Lang?, marks: List<LineMark> = emptyList(), digits: Int = 0): CodeSheet {
            val at = HashMap<Int, FileState>(); val cuts = HashSet<Int>()
            for (m in marks) if (m.state == FileState.Deleted) cuts += m.from else for (n in m.from..<m.from + maxOf(1, m.lines)) at[n] = m.state
            val spans = if (lang == null || text.length > COLORED) emptyList() else Syntax.spans(text, lang).filter { it.kind != Syntax.Kind.Plain }
            val rows = text.removeSuffix("\n").split('\n'); val out = ArrayList<CodeLine>(rows.size); var from = 0; val s = intArrayOf(0)
            rows.forEachIndexed { i, r -> lay(out, r, i + 1, colors(spans, s, from, from + r.length), at[i + 1], i == 0 && 0 in cuts, i + 1 in cuts, null); from += r.length + 1 }
            return CodeSheet(out, rows.size, maxOf(3, digits, rows.size.toString().length))
        }

        /** Of a change: what each line is, and its number. `spans`: its colors, counted in `text`. */
        fun of(text: String, spans: List<Syntax.Span>, diff: List<Pair<DiffKind, Int?>>): CodeSheet {
            val rows = text.split('\n'); val out = ArrayList<CodeLine>(rows.size); var from = 0; val s = intArrayOf(0); val colored = spans.filter { it.kind != Syntax.Kind.Plain }
            rows.forEachIndexed { i, r -> val (kind, n) = diff.getOrNull(i) ?: (DiffKind.Same to null); lay(out, r, n, colors(colored, s, from, from + r.length), null, false, false, kind); from += r.length + 1 }
            return CodeSheet(out, rows.size, maxOf(2, diff.maxOfOrNull { it.second ?: 0 }.toString().length))
        }

        /** Those of the spans that lie in a line, counted from its beginning. `s`: where the line before had got to. */
        private fun colors(spans: List<Syntax.Span>, s: IntArray, a: Int, b: Int): List<AnnotatedString.Range<androidx.compose.ui.text.SpanStyle>> {
            while (s[0] < spans.size && spans[s[0]].to <= a) s[0]++
            var i = s[0]; val out = ArrayList<AnnotatedString.Range<androidx.compose.ui.text.SpanStyle>>()
            while (i < spans.size && spans[i].from < b) { val sp = spans[i++]; out += AnnotatedString.Range(sp.kind.style, maxOf(sp.from, a) - a, minOf(sp.to, b) - a) }
            return out
        }

        /** Tabs are four letters wide here, and a line of thousands of letters (minified code) is cut into pieces: each is laid out only when it's seen. */
        private fun lay(out: ArrayList<CodeLine>, raw: String, number: Int?, colors: List<AnnotatedString.Range<androidx.compose.ui.text.SpanStyle>>, state: FileState?, above: Boolean, below: Boolean, diff: DiffKind?) {
            var row = raw.removeSuffix("\r"); var spans = colors; val own = row.takeIf { '\t' in it }
            if ('\t' in row) {
                val at = IntArray(row.length + 1); val b = StringBuilder()
                row.forEachIndexed { i, c -> at[i] = b.length; if (c == '\t') repeat(4 - b.length % 4) { b.append(' ') } else b.append(c) }
                at[row.length] = b.length
                spans = colors.map { AnnotatedString.Range(it.item, at[it.start.coerceAtMost(row.length)], at[it.end.coerceAtMost(row.length)]) }; row = b.toString()
            }
            val indent = row.indexOfFirst { it != ' ' }.let { if (it < 0) 0 else it }.coerceAtMost(16)
            var a = 0
            do {
                var b = minOf(row.length, a + LONGEST); if (b < row.length && row[b].isLowSurrogate()) b--
                val last = b == row.length
                val here = if (a == 0 && last) spans.filter { it.start < it.end && it.end <= b } else spans.filter { it.start < b && it.end > a }.map { AnnotatedString.Range(it.item, maxOf(it.start, a) - a, minOf(it.end, b) - a) }
                // Its own end of line: a selection over several of them is copied as it stands in the file
                out += CodeLine(AnnotatedString(row.substring(a, b) + if (last) "\n" else "", here), if (a == 0) number else null, indent, state, above && a == 0, below && last, diff, own.takeIf { a == 0 })
                a = b
            } while (a < row.length)
        }
    }
}
