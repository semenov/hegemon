package ai.semenov.hegemon

import kotlin.math.abs

/** What was said and isn't text yet. In pieces: one array that doubles itself would need three times the memory for a moment. */
class Sound {
    private val pieces = ArrayDeque<ByteArray>()
    var size = 0; private set
    fun add(b: ByteArray) { if (b.isNotEmpty()) { pieces += b; size += b.size } }
    fun part(from: Int, to: Int): ByteArray {
        val out = ByteArray(to - from); var at = 0
        for (p in pieces) {
            val a = maxOf(from, at); val b = minOf(to, at + p.size)
            if (a < b) p.copyInto(out, a - from, a - at, b - at)
            at += p.size
            if (at >= to) break
        }
        return out
    }
    /** Its beginning isn't needed any more. */
    fun drop(n: Int) {
        var left = n
        while (left > 0) { val p = pieces.removeFirst(); if (p.size > left) pieces.addFirst(p.copyOfRange(left, p.size)); left -= minOf(left, p.size) }
        size -= n
    }
}

/**
 * A long dictation is heard in parts (DictationParts.swift): the computer takes an hour of sound at most (backend/hearing.go, hearMost), and a phone's memory may
 * hold less. After `most` bytes a part ends at the first pause, or `slack` later in any case; its text stays, its sound goes, and the next one begins.
 */
class DictationParts(private val most: Int, private val slack: Int) {
    /** What the parts before this one came to. */
    private var text = ""
    /** Where the part now going ends; null: not yet. */
    var cut: Int? = null; private set
    private var looked = 0

    /** `all` is the sound of this part and what has been said since; `handed`: so much of it is heard already, so it can't end before that. */
    fun look(all: Sound, handed: Int) {
        if (cut != null || all.size < most + PIECE) return
        looked = maxOf(looked, most)
        while (looked + PIECE <= minOf(all.size, most + slack)) {
            if (quiet(all.part(looked, looked + PIECE))) { cut = maxOf(looked + PIECE / 2, handed); return }
            looked += PIECE
        }
        if (all.size >= most + slack) cut = maxOf(most + slack, handed)
    }
    /** The part is over, with this text. */
    fun next(heard: String, all: Sound) { text = with(heard); all.drop(cut ?: 0); cut = null; looked = 0 }
    fun with(heard: String) = listOf(text, heard).filter { it.isNotEmpty() }.joinToString(" ")

    private fun quiet(b: ByteArray): Boolean { var sum = 0L; for (i in 0 until b.size - 1 step 2) sum += abs((b[i].toInt() and 255) or (b[i + 1].toInt() shl 8)); return sum / (b.size / 2) < 200 }

    companion object {
        private const val MINUTE = 60 * Dictation.BYTES
        /** 0.3 s. */
        private const val PIECE = Dictation.BYTES * 3 / 10
        /** `kept`: how much sound the phone may hold at once. Half of it is left for what's said while the computer doesn't answer. */
        fun of(kept: Int) = DictationParts(minOf(50 * MINUTE, kept / 4 * 2), minOf(5 * MINUTE, kept / 20 * 2))
    }
}
