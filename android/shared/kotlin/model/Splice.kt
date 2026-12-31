package ai.semenov.hegemon

/**
 * Where dictated words go in the text that's already there (Splice.swift, with its tests): at the cursor, or in place of what's selected. The model
 * doesn't know the text around, so in the middle of a sentence its capital and its full stop are tidied away.
 * Android gives no dictionary that says whether a word is a name, as the iPhone's does: here every Russian one gets its small letter.
 */
data class Splice(val before: String = "", val after: String = "", private val tidy: Boolean = false) {
    /** What was heard, as it reads in this place. */
    fun fit(said: String): String {
        if (!tidy || said.isEmpty()) return said
        var s = said
        val first = s.takeWhile { it.isLetter() }
        // Not "США", and English ones stay: Claude, Xcode
        if (midSentence && first.isNotEmpty() && first[0].isUpperCase() && cyrillic(first[0]) && (first.length == 1 || first != first.uppercase())) s = first.lowercase() + s.drop(first.length)
        val next = after.firstOrNull { it != ' ' && it != '\t' }
        if (next != null && next != '\n' && (!next.isUpperCase() || midSentence && !cyrillic(next)) && s.endsWith(".") && !s.endsWith("..")) s = s.dropLast(1)
        return s
    }

    /** The words go on a sentence begun before them. */
    private val midSentence get() = before.lastOrNull { it != ' ' && it != '\t' }.let { it != null && it != '\n' && it !in ".!?…" }

    /** Words that came back into the field meanwhile (a message taken back) stand before all that's in it. */
    fun after(words: String) = copy(before = words + "\n\n" + before)

    /** Between the text before and the words, and between the words and the text after. */
    val gapBefore get() = before.lastOrNull().let { if (it == null || it.isWhitespace() || tidy && it in "([{«“\"") "" else " " }
    val gapAfter get() = after.firstOrNull().let { if (it == null || it.isWhitespace() || it in ".,!?;:…)]}»”") "" else " " }

    /** All of it with the words, and where they end. */
    fun text(fitted: String): Pair<String, Int> = (before + gapBefore + fitted).let { it + gapAfter + after to it.length }

    companion object {
        private fun cyrillic(c: Char) = c in '\u0400'..'\u04FF'
        /** `from` and `to` null: the end. */
        fun of(text: String, from: Int? = null, to: Int? = from): Splice {
            if (from == null || to == null || from !in 0..to || to > text.length) return Splice(text)
            return Splice(text.take(from), text.drop(to), from != to || to < text.length)
        }
    }
}
