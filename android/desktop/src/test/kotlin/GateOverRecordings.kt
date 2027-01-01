package ai.semenov.hegemon

import org.junit.Assume.assumeTrue
import org.junit.Test
import java.io.ByteArrayOutputStream
import java.io.File
import java.util.concurrent.Callable
import java.util.concurrent.Executors
import kotlin.math.log10
import kotlin.math.pow
import kotlin.random.Random

/**
 * What the gate costs in words, over real recordings with the real model, and how much of a film in the room it lets through. Only by hand
 * (docs/android-dictation.md): GATE_WAVS (a folder of 16 kHz wavs), GATE_MODEL, GATE_FILM (a wav), GATE_OUT (a file for the numbers), GATE_COUNT, GATE_GAIN (dB).
 */
class GateOverRecordings {
    private fun pcm(f: File) = f.readBytes().let { b -> var i = 12; while (String(b, i, 4, Charsets.ISO_8859_1) != "data") i += 8 + (0..3).sumOf { (b[i + 4 + it].toInt() and 255) shl (8 * it) }; b.copyOfRange(i + 8, b.size / 2 * 2) }
    private fun samples(b: ByteArray) = DoubleArray(b.size / 2) { ((b[2 * it].toInt() and 255) or (b[2 * it + 1].toInt() shl 8)).toDouble() }
    private fun bytes(s: DoubleArray) = ByteArray(s.size * 2) { i -> (s[i / 2].coerceIn(-32768.0, 32767.0).toInt() shr (8 * (i % 2))).toByte() }
    private fun levels(b: ByteArray) = (0 until b.size / 3200).map { VoiceGate.loudness(b, it * 3200, (it + 1) * 3200) }
    private fun top(l: List<Double>) = l.filter { it >= -50 }.sorted().let { if (it.size < 20) null else it[it.size * 9 / 10] }
    /** The iPhone's: one line for all. */
    private fun fixed(b: ByteArray): ByteArray {
        val l = levels(b); val go = BooleanArray(l.size); val pure = BooleanArray(l.size); var quiet = 8; var opened = false
        for ((i, x) in l.withIndex()) if (i >= 2 && x >= -50) { for (k in maxOf(0, i - 3)..i) go[k] = true; quiet = 0; opened = true } else if (++quiet <= 8 && opened) go[i] = true else if (opened && quiet <= 18) pure[i] = true
        if (!opened) return b
        return ByteArrayOutputStream().also { o -> for (i in l.indices) if (go[i]) o.write(b, i * 3200, 3200) else if (pure[i]) o.write(ByteArray(3200)) }.toByteArray()
    }
    private fun ours(b: ByteArray, known: Double?) = ByteArrayOutputStream().also { o -> val g = VoiceGate(known); for (at in b.indices step 4800) { val to = minOf(at + 4800, b.size); o.write(g.feed(b.copyOfRange(at, to), to == b.size)) } }.toByteArray()
    private fun words(s: String) = s.lowercase().replace('ё', 'е').split(Regex("[^\\p{L}\\p{N}]+")).filter { it.isNotEmpty() }
    private fun apart(a: List<String>, b: List<String>): Int { var row = IntArray(b.size + 1) { it }; for (i in a.indices) { val next = IntArray(b.size + 1); next[0] = i + 1; for (j in b.indices) next[j + 1] = minOf(row[j + 1] + 1, next[j] + 1, row[j] + if (a[i] == b[j]) 0 else 1); row = next }; return row[b.size] }

    @Test fun compare() {
        val from = System.getenv("GATE_WAVS"); assumeTrue(from != null)
        val film = samples(pcm(File(System.getenv("GATE_FILM")))); val gain = (System.getenv("GATE_GAIN") ?: "12").toDouble(); val count = (System.getenv("GATE_COUNT") ?: "40").toInt()
        val loudFilm = top(levels(bytes(film)))!!; val filmWords = words(System.getenv("GATE_FILM_WORDS") ?: "").toSet()
        val all = File(from!!).walk().filter { it.extension == "wav" && it.length() in 320_000..1_600_000 }.sorted().toList().shuffled(Random(4)).filter { top(levels(pcm(it))) != null }.take(count)
        val out = File(System.getenv("GATE_OUT")).apply { writeText("") }; val sums = sortedMapOf<String, IntArray>(); var done = 0
        val pool = Executors.newFixedThreadPool(2)
        try { val model = Giga(File(System.getenv("GATE_MODEL"))); pool.invokeAll(all.map { f -> Callable {
            val s = samples(pcm(f)); val v = top(levels(bytes(s)))!!; val up = 10.0.pow(gain / 20); val under = 10.0.pow((v - 28 - loudFilm) / 20)
            val plain = bytes(s); val loud = bytes(DoubleArray(s.size) { s[it] * up }); val mixed = bytes(DoubleArray(s.size) { (s[it] + film[it % film.size] * under) * up })
            fun text(b: ByteArray) = model.begin().let { h -> try { for (at in 0 until b.size step 64_000) h.hear(b.copyOfRange(at, minOf(at + 64_000, b.size)), at + 64_000 >= b.size); words(h.text) } finally { h.close() } }
            val first = text(fixed(plain))
            val rows = mapOf("1 louder, one line" to fixed(loud), "2 louder, ours" to ours(loud, v + gain), "3 film, one line" to fixed(mixed), "4 film, ours" to ours(mixed, v + gain), "5 film, ours, voice not known" to ours(mixed, null), "6 as it is, ours" to ours(plain, v)).mapValues { (_, b) -> text(b) to b.size }
            synchronized(out) {
                for ((k, r) in rows) sums.getOrPut(k) { IntArray(5) }.let { it[0] += first.size; it[1] += apart(first, r.first); it[2] += r.first.size; it[3] += r.first.count { w -> w in filmWords } - first.count { w -> w in filmWords }; it[4] += r.second / 32_000 }
                out.appendText("${++done}/${all.size}\n"); if (done % 10 == 0 || done == all.size) out.appendText(sums.entries.joinToString("\n", postfix = "\n") { (k, n) -> "$k: of ${n[0]} words other ${n[1]}, all ${n[2]}, the film's ${n[3]}, seconds heard ${n[4]}" })
            }
        } }).forEach { it.get() }; model.close() } finally { pool.shutdown() }
    }
}
