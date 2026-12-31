package ai.semenov.hegemon

import java.io.File
import java.io.IOException
import kotlin.math.abs

/** Where the sound comes from, 16 kHz, mono, 16-bit little-endian; the tests give another. Opened once and closed once, both off the main thread. */
interface Mic {
    /** Throws `MicTrouble`. */
    fun open()
    fun close()
    /** What was heard since the last call. */
    fun take(): ByteArray
    val level: Float
    /** Somebody else has it: ours is open and mute. */
    val held: Boolean
    /** It gives nothing any more, or couldn't be opened. */
    val broken: Boolean

    companion object {
        const val RATE = 16_000
        fun loud(b: ByteArray, n: Int): Float {
            var peak = 0
            for (i in 0 until n - 1 step 2) peak = maxOf(peak, abs((b[i].toInt() and 0xff) or (b[i + 1].toInt() shl 8)))
            return (peak / 12_000f).coerceAtMost(1f)
        }
    }
}
class MicTrouble(val text: String, what: String) : IOException(what)

/** A recording in place of the microphone, at its pace and then silence: a debug build started with `--es dictateFile` (tools/android-dictation.py). */
class FileMic(private val file: File) : Mic {
    private var from = 0L
    private var given = 0
    private var pcm = ByteArray(0)
    override var level = 0f; private set
    override val held get() = heldBy
    override val broken = false
    override fun open() { pcm = try { file.readBytes().drop(44).toByteArray() } catch (e: IOException) { throw MicTrouble("no file", e.brief) }; from = elapsed() }
    override fun close() { from = 0 }
    override fun take(): ByteArray {
        if (from == 0L) return ByteArray(0)
        val to = ((elapsed() - from) * Dictation.BYTES / 1000).toInt() / 2 * 2; val b = ByteArray(to - given)
        if (given < pcm.size) pcm.copyInto(b, 0, given, minOf(to, pcm.size))
        given = to
        if (held) return ByteArray(0)
        level = Mic.loud(b, b.size)
        return b
    }
    companion object { /** A call plays it has the microphone. */ @Volatile var heldBy = false }
}
