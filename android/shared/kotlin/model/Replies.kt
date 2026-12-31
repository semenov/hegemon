package ai.semenov.hegemon

import androidx.compose.runtime.Immutable

/**
 * The end of an answer that asks something with ready answers: what comes before, its question, the answers. Of one that's done the computer says it
 * (Item.question, replies, tail); only while the words still come it's looked for here, so that the arrows don't flash by.
 */
@Immutable data class Closing(val rest: String, val question: String?, val replies: List<String>) {
    companion object {
        /** Of an answer that's done; null if it asks nothing. */
        fun of(item: Item): Closing? {
            val text = item.text.orEmpty()
            return Closing(item.tail?.takeIf { text.endsWith(it) }?.let { text.dropLast(it.length).trim() } ?: text, item.question, item.replies ?: return null)
        }

        /** Of one that's being written: a closing list whose every item starts with an arrow, as the server's splitReplies. */
        fun of(text: String): Closing? {
            var rest = text.trimEnd(); val out = ArrayDeque<String>(); var found = false
            while (rest.isNotEmpty()) {
                val start = rest.lastIndexOf('\n') + 1; val line = rest.substring(start).trim()
                if (line.isEmpty() || line[0] !in "-*•") break
                val item = line.trimStart('-', '*', '•').trim()
                if (item.startsWith('→')) { found = true; QuestionPicture.reply(item.drop(1).trim()).let { if (it.isNotEmpty()) out.addFirst(it) } }
                else if (item.isNotEmpty() || found) break // a bare "-" at the end is one being written
                rest = rest.substring(0, start).trimEnd()
            }
            if (!found || "\n$rest".split("\n```").size % 2 == 0) { // inside a code block it's an example
                val old = block(text) ?: return null
                rest = old.first; out.clear(); out.addAll(old.second)
            }
            val cut = rest.lastIndexOf("\n\n"); val q = rest.substring(if (cut < 0) 0 else cut + 2).trim()
            val prose = q.isNotEmpty() && Markdown.parse(q).let { it.size == 1 && it[0] is Block.Paragraph }
            return if (prose) Closing(if (cut < 0) "" else rest.substring(0, cut), q, out.toList()) else Closing(rest, null, out.toList())
        }

        /** A closing ```replies block, the format until Dec 22: in old chats. */
        private fun block(text: String): Pair<String, List<String>>? {
            val at = text.lastIndexOf("```replies")
            if (at < 0 || at > 0 && text[at - 1] != '\n') return null
            val inside = text.substring(at + 10); val end = inside.indexOf("```")
            if (end >= 0 && inside.substring(end + 3).isNotBlank()) return null
            return text.substring(0, at).trim() to (if (end < 0) inside else inside.take(end)).lines().map { QuestionPicture.reply(it.trim(' ', '-', '*', '•')) }.filter { it.isNotEmpty() }
        }

        /** A bullet with nothing after it yet isn't shown: it may be the first reply's. */
        fun withoutBareBullet(text: String) = if (text.endsWith("\n-")) text.dropLast(2) else if (text.endsWith("\n- ")) text.dropLast(3) else text
    }
}
