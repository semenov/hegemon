package ai.semenov.hegemon

import ai.onnxruntime.OnnxTensor
import ai.onnxruntime.OrtEnvironment
import ai.onnxruntime.OrtSession
import java.io.ByteArrayOutputStream
import java.io.File
import java.nio.FloatBuffer
import java.nio.LongBuffer
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.ln
import kotlin.math.log10
import kotlin.math.pow
import kotlin.math.sin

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
 * GigaAM v4 (Sber, MIT) in ONNX, INT8, 640 ms ahead: voice/giga.go in Kotlin, step for step, with the same files. The sound's spectrum is ours, then 64
 * frames of it at once go through the encoder, and a greedy decoder writes the words. What's written is never taken back.
 */
class Giga(dir: File) : Ears {
    private val env = OrtEnvironment.getEnvironment()
    private val words = File(dir, "tokens.e2e.txt").readLines().map { it.substringBefore(' ') }
    private val sessions = ArrayList<OrtSession>()
    private val front: OrtSession; private val step: OrtSession; private val dec: OrtSession; private val joint: OrtSession

    init {
        check(words.size >= BLANK) { "${words.size} words in the vocabulary" }
        fun open(name: String) = OrtSession.SessionOptions().use { o ->
            o.setIntraOpNumThreads((Runtime.getRuntime().availableProcessors() / 2).coerceIn(1, 4)); o.setInterOpNumThreads(1)
            o.setOptimizationLevel(OrtSession.SessionOptions.OptLevel.ALL_OPT)
            o.addConfigEntry("session.intra_op.allow_spinning", "0") // between two steps it would warm the phone for nothing
            env.createSession(File(dir, "v4_rnnt_640ms_$name.onnx").path, o).also { sessions += it }
        }
        try { front = open("stream_frontend"); step = open("stream_step.int8"); dec = open("e2e_decoder"); joint = open("e2e_joint") } catch (e: Throwable) { close(); throw e }
    }
    override fun close() { sessions.forEach { it.close() }; sessions.clear() }
    override fun begin(): Hearing = Said()

    private fun floats(a: FloatArray, vararg shape: Long) = OnnxTensor.createTensor(env, FloatBuffer.wrap(a), shape)
    private fun zeros(vararg shape: Long) = floats(FloatArray(shape.fold(1L, Long::times).toInt()), *shape)
    private fun ints(v: Long, vararg shape: Long = longArrayOf(1)) = OnnxTensor.createTensor(env, LongBuffer.wrap(longArrayOf(v)), shape)
    private fun OrtSession.Result.tensor(name: String) = get(name).get() as OnnxTensor
    private fun OrtSession.Result.long(name: String) = tensor(name).longBuffer.get(0)
    private fun OrtSession.Result.floats(name: String) = tensor(name).floatBuffer.let { b -> FloatArray(b.remaining()).also(b::get) }

    private inner class Said : Hearing {
        private var wave = FloatArray(0)
        private val mel = ArrayDeque<FloatArray>()
        private val tokens = ArrayList<Int>()
        private var place = 0L; private var full = 0L
        /** What goes from a step into the next stays in the library's memory: `kept` owns it, the first ones and then the last step's answers. */
        private var fronts = FRONTS.map { zeros(*it) }; private var frontKept: AutoCloseable = all(fronts)
        private var caches = List(CACHES) { zeros(*cache(it)) }; private var cacheKept: AutoCloseable = all(caches)
        private var h = zeros(1, 1, HIDDEN); private var c = zeros(1, 1, HIDDEN); private var decKept: AutoCloseable = all(listOf(h, c))
        /** The decoder's word on what's written so far. */
        private var pred: OnnxTensor? = null
        private var steps = 0; private var spent = 0L

        init { try { wrote(BLANK) } catch (e: Throwable) { close(); throw e } }

        private fun all(l: List<OnnxTensor>) = AutoCloseable { l.forEach { it.close() } }
        override fun close() { frontKept.close(); cacheKept.close(); decKept.close(); pred?.close() }

        private fun wrote(token: Int) {
            val r = ints(token.toLong(), 1, 1).use { x -> dec.run(mapOf("x" to x, "hi" to h, "ci" to c)) }
            decKept.close(); decKept = r; h = r.tensor("ho"); c = r.tensor("co")
            pred?.close(); pred = null; pred = floats(r.floats("dec"), 1, HIDDEN, 1)
        }

        override fun hear(pcm: ByteArray, last: Boolean) {
            val had = wave.size; val x = wave.copyOf(had + pcm.size / 2)
            for (i in 0 until pcm.size / 2) x[had + i] = ((pcm[2 * i].toInt() and 0xff) or (pcm[2 * i + 1].toInt() shl 8)) / 32768f
            var at = 0
            while (at + WINDOW <= x.size) { mel.addLast(spectrum.frame(x, at)); at += HOP }
            wave = x.copyOfRange(minOf(at, x.size), x.size)
            while (mel.size >= CHUNK || last && mel.isNotEmpty()) next(List(minOf(CHUNK, mel.size)) { mel.removeFirst() })
        }
        override fun silence() = next(List(CHUNK) { FloatArray(MELS) })

        private fun next(mel: List<FloatArray>) {
            val began = System.nanoTime()
            val x = FloatArray(MELS * CHUNK)
            for ((t, f) in mel.withIndex()) for (b in 0 until MELS) x[b * CHUNK + t] = f[b]
            val lent = ArrayList<AutoCloseable>()
            fun <T : AutoCloseable> T.lent() = also { lent += it }
            try {
                val r = front.run(HashMap<String, OnnxTensor>().apply {
                    put("features", floats(x, 1, MELS.toLong(), CHUNK.toLong()).lent()); put("feature_lengths", ints(mel.size.toLong()).lent()); fronts.forEachIndexed { i, t -> put("front_$i", t) }
                })
                frontKept.close(); frontKept = r; fronts = List(FRONTS.size) { r.tensor("next_front_$it") }
                val s = step.run(HashMap<String, OnnxTensor>().apply {
                    put("features", r.tensor("pre_encoded")); put("feature_lengths", r.tensor("encoded_lengths"))
                    put("position", ints(place).lent()); put("cache_valid", ints(full).lent()); caches.forEachIndexed { i, t -> put("cache_$i", t) }
                })
                cacheKept.close(); cacheKept = s; caches = List(CACHES) { s.tensor("next_cache_$it") }
                place = s.long("next_position"); full = s.long("next_cache_valid")
                write(s.floats("encoded"), s.tensor("encoded").info.shape[2].toInt(), s.long("encoded_lengths").toInt())
            } finally { lent.forEach { it.close() } }
            if (steps++ > 0) spent += System.nanoTime() - began
        }

        /** The greedy decoder: at each moment of the sound the likeliest token, until that's "nothing more here". */
        private fun write(enc: FloatArray, width: Int, frames: Int) {
            val one = FloatArray(ENCODED)
            for (t in 0 until minOf(frames, width)) {
                for (d in 0 until ENCODED) one[d] = enc[d * width + t]
                floats(one, 1, ENCODED.toLong(), 1).use { e ->
                    for (n in 0 until MOST) {
                        val p = joint.run(mapOf("enc" to e, "dec" to pred!!)).use { it.floats("joint") }
                        var best = 0
                        for (i in p.indices) if (p[i] > p[best]) best = i
                        if (best == BLANK) break
                        tokens += best; wrote(best)
                    }
                }
            }
        }

        override val text get() = written(words, tokens)
        override val pace get() = if (steps < 4) null else (spent / (steps - 1) / 1_000_000).toInt()
    }

    companion object {
        private const val WINDOW = 320; private const val HOP = 160; private const val MELS = 64; private const val BINS = WINDOW / 2 + 1
        /** Frames of the spectrum in a step: 640 ms. */
        private const val CHUNK = 64
        private const val HIDDEN = 320L; private const val ENCODED = 768; private const val BLANK = 1024; private const val CACHES = 54
        /** Tokens in one moment of the sound. */
        private const val MOST = 10
        private val FRONTS = listOf(longArrayOf(1, 1, 2, 64), longArrayOf(1, 16, 1, 64), longArrayOf(1, 32, 1, 31), longArrayOf(1, 64, 2, 15))
        /** Four layers with a convolution, eleven in the middle without, four more. */
        private fun cache(i: Int) = when { i in 16..37 -> longArrayOf(1, 16, 1024); (if (i >= 38) i - 38 else i) % 4 == 3 -> longArrayOf(1, 768, 2); else -> longArrayOf(1, 32, 768) }

        fun written(words: List<String>, tokens: List<Int>): String {
            val b = ByteArrayOutputStream()
            for (t in tokens) {
                val w = words[t]
                val byte = if (w.length == 6 && w.startsWith("<0x")) w.substring(3, 5).toIntOrNull(16) else null
                if (byte != null) b.write(byte) else if (!(w.length > 2 && w.startsWith("<") && w.endsWith(">"))) b.write(w.toByteArray())
            }
            return b.toString("UTF-8").replace("\uFFFD", "").replace('▁', ' ').split(' ', '\n', '\t').filter { it.isNotEmpty() }.joinToString(" ")
        }

        private val spectrum by lazy { Spectrum() }
    }

    /** Hann's window, the power of each frequency, 64 bands of the mel scale (HTK's) from 0 to 8 kHz. */
    private class Spectrum {
        private val re = Array(BINS) { FloatArray(WINDOW) }; private val im = Array(BINS) { FloatArray(WINDOW) }; private val bands = Array(MELS) { FloatArray(BINS) }
        init {
            for (k in 0 until BINS) for (n in 0 until WINDOW) {
                val w = 0.5 - 0.5 * cos(2 * PI * n / WINDOW); val a = 2 * PI * (k * n % WINDOW) / WINDOW
                re[k][n] = (w * cos(a)).toFloat(); im[k][n] = (-w * sin(a)).toFloat()
            }
            val top = 2595 * log10(1 + 8000.0 / 700); val at = DoubleArray(MELS + 2) { 700 * (10.0.pow(top * it / (MELS + 1) / 2595) - 1) }
            for (b in 0 until MELS) for (k in 0 until BINS) {
                val f = k * 16000.0 / WINDOW
                bands[b][k] = minOf((f - at[b]) / (at[b + 1] - at[b]), (at[b + 2] - f) / (at[b + 2] - at[b + 1])).coerceAtLeast(0.0).toFloat()
            }
        }
        fun frame(x: FloatArray, from: Int): FloatArray {
            val p = FloatArray(BINS) { k ->
                val c = re[k]; val s = im[k]; var a = 0f; var b = 0f
                for (n in 0 until WINDOW) { val v = x[from + n]; a += v * c[n]; b += v * s[n] }
                a * a + b * b
            }
            return FloatArray(MELS) { b -> val w = bands[b]; var e = 0f; for (k in 0 until BINS) e += w[k] * p[k]; ln(e.coerceIn(1e-9f, 1e9f).toDouble()).toFloat() }
        }
    }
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
