package ai.semenov.hegemon

import androidx.compose.foundation.layout.size
import androidx.compose.runtime.getValue
import kotlinx.coroutines.flow.first

/**
 * A place that's answered: words of a message, or lines of a file (Quotes.swift). In what's sent, and in the draft, it's plain Markdown before the person's
 * words (lines with "> "), so nothing but the field and the bubble has to know of it (docs/chat-ui.md, Replying to a place). `body`: without the "> ".
 */
data class Quote(val body: String) {
    /** The code in it and where it stands ("ios/App.swift:12-14"), if it's code. */
    val code: Code? get() {
        var lines = body.split("\n"); var place: String? = null
        if (lines.size > 2 && lines[0].startsWith("`") && Markdown.Fence.of(lines[0]) == null) { place = lines[0].replace("`", ""); lines = lines.drop(1) }
        if (lines.size < 2 || Markdown.Fence.of(lines[0])?.ends(lines.last()) != true) return null
        return Code(place, lines.subList(1, lines.size - 1).joinToString("\n"))
    }
    data class Code(val place: String?, val text: String)

    /** A place of a site: its address and the element (SitePlace). */
    val site: Pair<String, String>? get() {
        val lines = body.split("\n"); if (lines.size != 5 || !lines[2].endsWith("```html")) return null
        val p = lines[0].split("`"); return if (p.size == 5 && p[0].isEmpty() && p[2] == " · " && p[4].isEmpty()) p[1] to p[3] else null
    }

    private val marked get() = body.split("\n").joinToString("\n") { if (it.isEmpty()) ">" else "> $it" }

    companion object {
        fun code(code: String, lang: String = "", place: String? = null, note: String = ""): Quote {
            val fence = "`".repeat(maxOf(3, (Regex("`+").findAll(code).maxOfOrNull { it.value.length } ?: 0) + 1))
            return Quote((place?.let { "`$it`" + (if (note.isEmpty()) "" else " ($note)") + "\n" } ?: "") + fence + lang + "\n" + code + "\n" + fence)
        }
        /** Selected words; null for nothing but space. */
        fun words(s: String) = s.replace('\u2028', '\n').replace("\uFFFC", "").trim().ifEmpty { null }?.let(::Quote)

        fun join(quotes: List<Quote>, words: String) = if (quotes.isEmpty()) words else quotes.joinToString("\n\n") { it.marked } + if (words.isEmpty()) "" else "\n\n" + words

        /** The quotes a text begins with, and the rest. Only when `join` gives the very same text: nothing typed changes by being read. */
        fun split(text: String): Pair<List<Quote>, String> {
            val none = emptyList<Quote>() to text
            if (!text.startsWith(">")) return none
            val lines = text.split("\n"); val out = ArrayList<Quote>(); var i = 0
            while (i < lines.size && lines[i].startsWith(">")) {
                val body = ArrayList<String>()
                while (i < lines.size && lines[i].startsWith(">")) { body += lines[i].drop(if (lines[i].startsWith("> ")) 2 else 1); i++ }
                out += Quote(body.joinToString("\n"))
                if (i == lines.size) break
                if (lines[i].isNotEmpty()) return none
                i++
            }
            val words = lines.drop(i).joinToString("\n")
            return if (join(out, words) == text) out to words else none
        }
    }
}

/** Lines of a file to be written about: the whole ones among `lines` that these touch, with their numbers. Of a change: with + and −, and nothing for a gap between its pieces. */
fun CodeSheet.quote(path: String, from: Int, to: Int): Quote? {
    fun ends(i: Int) = lines[i].text.text.endsWith('\n')
    if (from !in lines.indices || to !in from..lines.lastIndex) return null
    var a = from; while (a > 0 && !ends(a - 1)) a--
    var b = to; while (b < lines.lastIndex && !ends(b)) b++
    class Whole(val first: CodeLine, val text: String) { val isCode get() = first.diff != DiffKind.Gap && first.diff != DiffKind.Note }
    val all = ArrayList<Whole>(); var at = a
    while (at <= b) { val s = StringBuilder(); val first = lines[at]; do { s.append(lines[at].text.text); at++ } while (at <= b && !ends(at - 1)); all += Whole(first, first.raw ?: s.toString().removeSuffix("\n")) }
    val picked = all.dropWhile { !it.isCode }.dropLastWhile { !it.isCode }
    if (picked.isEmpty()) return null
    val changed = picked.any { it.first.diff == DiffKind.Added || it.first.diff == DiffKind.Removed }
    // As much as shows the place: the agent has the file itself
    val out = ArrayList<String>(); var room = 8000; var cut = false
    for (l in picked) {
        if (out.size >= 200 || room <= 0) { cut = true; break }
        var s = l.text; if (s.length > room) { s = s.take(room); cut = true }
        room -= s.length + 1
        out += if (!changed) (if (l.isCode) s else "…") else when (l.first.diff) { DiffKind.Added -> "+$s"; DiffKind.Removed -> "-$s"; DiffKind.Gap, DiffKind.Note -> "@@"; else -> " $s" }
    }
    if (cut) out += "…"
    if (out.all { it.isBlank() }) return null
    val there = picked.filter { it.first.diff != DiffKind.Removed && it.isCode }.mapNotNull { it.first.number }; val gone = there.isEmpty()
    val numbers = there.ifEmpty { picked.mapNotNull { it.first.number } }.ifEmpty { return null }
    val place = path + ":" + numbers.first() + if (numbers.last() > numbers.first()) "-" + numbers.last() else ""
    return Quote.code(out.joinToString("\n"), if (changed) "diff" else path.substringAfterLast('/').substringAfterLast('.', "").lowercase(), place, if (gone) tr("taken out, by the old numbers", "убрано, номера прежние") else "")
}
