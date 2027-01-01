package ai.semenov.hegemon

import java.io.ByteArrayOutputStream
import java.util.Locale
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

/**
 * While nobody speaks near the microphone, the sound doesn't go to the model (VoiceGate.swift). Microphones of Android phones differ by 20 dB and more,
 * so the line isn't one number as on the iPhone: it goes by the speaker's own voice, in this dictation and, until it's heard, in those before
 * (`known`). Measured on recordings: docs/android-dictation.md, What isn't the speaker's voice.
 */
class VoiceGate(private val known: Double? = null) {
    private var buf = ByteArray(0)
    /** Of all the sound, where `buf` begins, how far it was looked at, and how far it was given. */
    private var base = 0; private var at = 0; private var sent = 0
    private var quiet = TAIL; private var opened = false
    /** The loudness of the frames that were a voice, the last half a minute of them, round and round. */
    private val loud = DoubleArray(300); private var heard = 0
    /** Frames the remembered voice says are too quiet, before any other came, and where the first is. */
    private var doubted = 0; private var doubt = 0
    /** How loud the speaker is, in dB, by the louder of their frames; null while too little was heard. */
    var voice: Double? = null; private set
    /** For the log: frames in all, those a voice, and those between the iPhone's line and ours, with the loudest of them. */
    private var frames = 0; private var dropped = 0; private var loudest = -120.0
    val summary get() = "${voice?.let { "%.0f".format(Locale.ROOT, it) } ?: "?"} dB, line ${"%.0f".format(Locale.ROOT, line())}, voice $heard of $frames, left out $dropped up to ${"%.0f".format(Locale.ROOT, loudest)}"

    private fun line(): Double = voice?.let(::under) ?: known?.takeIf { doubted < DOUBT }?.let { under(it - if (it - BELOW > LEVEL) SPARE else 0.0) } ?: LEVEL
    private fun under(v: Double) = if (v - BELOW > LEVEL) v - BELOW else minOf(LEVEL, v - LOW)
    private fun learn(db: Double) { loud[heard++ % loud.size] = db; if (heard >= ENOUGH) { val n = minOf(heard, loud.size); voice = loud.copyOf(n).also { it.sort() }[n * 9 / 10] } }

    fun feed(chunk: ByteArray, last: Boolean): ByteArray {
        buf += chunk
        val out = ByteArrayOutputStream(); val end = base + buf.size
        fun give(from: Int, to: Int) = out.write(buf, from - base, to - from)
        while (at < end) {
            var to = at + FRAME
            if (to > end) { if (!last) break; to = end }
            val db = if (at >= CLICK) loudness(buf, at - base, to - base) else -120.0
            var from = at - LEAD; frames++
            if (!opened && db >= LEVEL && db < line()) {
                if (doubted++ == 0) doubt = at
                if (doubted == DOUBT) from = doubt - LEAD // so long it may well be the speaker, quieter than usual: all of it goes
            }
            if (db >= line()) { opened = true; quiet = 0; learn(db); give(maxOf(sent, from, base), to); sent = to }
            else {
                if (db >= LEVEL) { dropped++; loudest = maxOf(loudest, db) }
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
        /** The iPhone's line, where ours begins. Above it ours goes so far below the voice; under it, for a quiet microphone, so far. */
        private const val LEVEL = -50.0; private const val BELOW = 22.0; private const val LOW = 18.0
        /** Further below a voice that's only remembered, and after so many frames (3 s) it isn't believed. */
        private const val SPARE = 3.0; private const val DOUBT = 30
        /** Frames after which the voice is known. */
        private const val ENOUGH = 20
        private const val MINUTE = 60 * Dictation.BYTES
        fun loudness(b: ByteArray, from: Int, to: Int): Double {
            val n = (to - from) / 2; if (n <= 0) return -120.0
            var sum = 0.0
            for (i in 0 until n) { val v = ((b[from + 2 * i].toInt() and 0xff) or (b[from + 2 * i + 1].toInt() shl 8)) / 32768.0; sum += v * v }
            return 10 * log10(sum / n + 1e-12)
        }
    }
}
