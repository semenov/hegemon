package ai.semenov.hegemon

import java.io.ByteArrayOutputStream
import kotlin.math.log10

/** A speech model in memory. All of it on one thread, never the main one; the tests give another. */
interface Ears { fun begin(): Hearing; fun close() }
/** One dictation at it. */
interface Hearing {
    /** More sound, 16 kHz, mono, 16-bit little-endian; with `last`, what fills no step too. */
    fun hear(pcm: ByteArray, last: Boolean)
    /** A step of silence, to see how fast this phone is. */
    fun silence()
    val text: String
    /** Milliseconds a step took (640 ms of sound), without the first, which is slower; null while there are too few. */
    val pace: Int?
    fun close()
}

/** While nobody speaks near the microphone, the sound doesn't go to the model (VoiceGate.swift). */
class VoiceGate {
    private var buf = ByteArray(0)
    /** Of all the sound, where `buf` begins, how far it was looked at, and how far it was given. */
    private var base = 0; private var at = 0; private var sent = 0
    private var quiet = TAIL; private var opened = false

    fun feed(chunk: ByteArray, last: Boolean): ByteArray {
        buf += chunk
        val out = ByteArrayOutputStream(); val end = base + buf.size
        fun give(from: Int, to: Int) = out.write(buf, from - base, to - from)
        while (at < end) {
            var to = at + FRAME
            if (to > end) { if (!last) break; to = end }
            if (at >= CLICK && loudness(buf, at - base, to - base) >= LEVEL) { opened = true; quiet = 0; give(maxOf(sent, at - LEAD), to); sent = to }
            else {
                quiet++
                if (quiet <= TAIL && opened) { give(sent, to); sent = to } else if (opened && !last && quiet <= TAIL + HUSH) out.write(ByteArray(FRAME))
            }
            at = to
        }
        if (last && !opened) return out.also { it.write(buf) }.toByteArray() // too quiet all through: let the model say
        // Before a voice was heard a minute of it may still be needed, after that only the lead
        val from = if (opened) maxOf(sent, at - LEAD) else if (buf.size > 2 * MINUTE) end - MINUTE else base
        if (from > base) { buf = buf.copyOfRange(from - base, buf.size); base = from }
        return out.toByteArray()
    }

    companion object {
        /** 0.1 s, in bytes; the first 0.2 s are the click of the button. */
        private const val FRAME = 3200; private const val CLICK = 2 * FRAME; private const val LEAD = 3 * FRAME
        /** Frames after a voice that still go, and those of pure silence after them. */
        private const val TAIL = 8; private const val HUSH = 10
        private const val LEVEL = -50.0
        private const val MINUTE = 60 * Dictation.BYTES
        fun loudness(b: ByteArray, from: Int, to: Int): Double {
            val n = (to - from) / 2; if (n <= 0) return -120.0
            var sum = 0.0
            for (i in 0 until n) { val v = ((b[from + 2 * i].toInt() and 0xff) or (b[from + 2 * i + 1].toInt() shl 8)) / 32768.0; sum += v * v }
            return 10 * log10(sum / n + 1e-12)
        }
    }
}
