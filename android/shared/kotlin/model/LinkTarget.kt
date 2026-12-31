package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.Serializable

/** Lines of a file, from 1, both ends in. */
@Immutable @Serializable data class Lines(val from: Int, val to: Int = from)

/**
 * Where a Markdown link or picture leads: the file or address, and the place after the closing bracket. The server has the same rule
 * (link_target.go), and so has the iPhone: what's asked for has to be what the server finds in the text. All read protocol/links.json in their tests.
 */
internal class LinkTarget private constructor(val src: String, val end: Int) {
    companion object {
        private const val BLANK = " \t\r\n"
        private const val MARKS = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
        private val title = Regex("[ \\t]+(?:\"[^\"]*\"|'[^']*')$")
        private val file = Regex("\\.[A-Za-z0-9]{1,10}(?:#L\\d+(?:-L?\\d+)?|:\\d+(?:-\\d+)?(?::\\d+)?)?$")
        private val place = Regex("^(?:/|~/|\\.\\.?/|file:/)")

        /** As the server has it (`lineSuffix`, sendfile.go). */
        private val line = Regex("(?:#L(\\d+)(?:-L?(\\d+))?|:(\\d+)(?:-(\\d+))?(?::\\d+)?)$")
        private fun decoded(src: String) = if ('%' in src) try { java.net.URLDecoder.decode(src.replace("+", "%2B"), "UTF-8") } catch (_: IllegalArgumentException) { src } else src

        /** The lines a link to a file means: main.go:12, :12:3 (the column is left out), :12-20, #L12, #L12-L20. */
        fun lines(src: String): Lines? {
            val g = line.find(decoded(src))?.groupValues ?: return null
            val from = (g[1] + g[3]).toIntOrNull()?.takeIf { it > 0 } ?: return null; val to = (g[2] + g[4]).toIntOrNull()?.takeIf { it > 0 } ?: from
            return Lines(minOf(from, to), maxOf(from, to))
        }

        /** The name of the file it means, for people. */
        fun name(src: String): String = decoded(src).replace(line, "").substringBefore('#').substringAfterLast('/')

        /**
         * Reads what follows "](", from there on. First as CommonMark has it: in <...>, or without spaces and with its brackets in pairs, and a
         * title after it. Else a path written as it is: agents write /Users/x/Library/Application Support/a.png so.
         */
        fun read(s: String, from: Int): LinkTarget? {
            val a = skip(s, from)
            if (s.getOrNull(a) == '<') {
                var j = a + 1
                while (j < s.length && s[j] != '\n') {
                    if (s[j] == '>') { val src = unescaped(s.substring(a + 1, j), false); return if (src.isEmpty()) null else closed(s, j + 1)?.let { LinkTarget(src, it) } }
                    if (s[j] == '\\') j++
                    j++
                }
                return null
            }
            var depth = 0; var j = a
            while (j < s.length && s[j] !in BLANK) {
                if (s[j] == '\\' && j + 1 < s.length && s[j + 1] in MARKS) j++ else if (s[j] == '(') depth++ else if (s[j] == ')' && --depth < 0) break
                j++
            }
            if (j > a && depth <= 0) closed(s, j)?.let { return LinkTarget(unescaped(s.substring(a, j), false), it) }
            return asIs(s, from)
        }

        /** Up to the bracket that closes the link, or, if those in the name have no pair, the first one after a file's extension. */
        private fun asIs(s: String, from: Int): LinkTarget? {
            var end = s.indexOf('\n', from).let { if (it < 0) s.length else it }
            s.indexOf("](", from).let { if (it in 0..<end) end = it } // the next link
            var depth = 0; var loose: LinkTarget? = null; var i = from
            while (i < end) {
                when (s[i]) {
                    '\\' -> i++
                    '(' -> depth++
                    ')' -> {
                        depth--
                        val src = unescaped(s.substring(from, i).trim { it in BLANK }.replace(title, "").trim { it in BLANK }, true)
                        val named = file.containsMatchIn(src) && ("://" !in src || src.startsWith("file:/"))
                        if (depth < 0) return if (named || place.containsMatchIn(src)) LinkTarget(src, i + 1) else loose
                        if (named && loose == null) loose = LinkTarget(src, i + 1)
                    }
                }
                i++
            }
            return loose
        }

        private fun skip(s: String, from: Int): Int { var i = from; while (i < s.length && s[i] in BLANK) i++; return i }

        /** After what may stand behind a target: a title and the closing bracket. */
        private fun closed(s: String, at: Int): Int? {
            var i = skip(s, at)
            if (i > at && i < s.length && (s[i] == '"' || s[i] == '\'')) { val e = s.indexOf(s[i], i + 1); if (e < 0) return null; i = skip(s, e + 1) }
            return if (s.getOrNull(i) == ')') i + 1 else null
        }

        /** Without the backslashes; `spaces`: before a space too, as a shell has it. */
        private fun unescaped(s: String, spaces: Boolean): String {
            if ('\\' !in s) return s
            val out = StringBuilder(); var i = 0
            while (i < s.length) { if (s[i] == '\\' && i + 1 < s.length && (s[i + 1] in MARKS || spaces && s[i + 1] == ' ')) i++; out.append(s[i]); i++ }
            return out.toString()
        }
    }
}
