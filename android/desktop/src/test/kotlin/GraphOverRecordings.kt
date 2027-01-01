package ai.semenov.hegemon

import org.junit.Assert.assertEquals
import org.junit.Assume.assumeTrue
import org.junit.Test
import java.io.File
import kotlin.random.Random

/** Our graph of the encoder against the one in the model's file, over real recordings: the same words? Only by hand (docs/android-dictation.md): GATE_WAVS, GATE_MODEL, GATE_OUT, GATE_COUNT, as for GateOverRecordings. */
class GraphOverRecordings {
    @Test fun compare() {
        val from = System.getenv("GATE_WAVS"); assumeTrue(from != null)
        val all = File(from!!).walk().filter { it.extension == "wav" && it.length() in 320_000..1_600_000 }.sorted().toList().shuffled(Random(7)).take((System.getenv("GATE_COUNT") ?: "40").toInt())
        val out = File(System.getenv("GATE_OUT")).apply { writeText("") }; val home = File(System.getenv("GATE_MODEL")); var words = 0; var same = 0
        fun timed(what: String, graph: Boolean): Giga { val t = System.nanoTime(); return Giga(home, graph).also { out.appendText("$what: loaded in ${(System.nanoTime() - t) / 1_000_000} ms\n") } }
        timed("the first, for the library", false).close()
        val old = timed("its own", false); val new = timed("ours", true); var a = 0L; var b = 0L
        for (f in all) {
            val pcm = f.readBytes().let { it.copyOfRange(44, it.size / 2 * 2) }
            fun text(g: Giga) = g.begin().let { h -> h.hear(pcm, true); h.text.also { h.close() } }
            val t = System.nanoTime(); val x = text(old); val u = System.nanoTime(); val y = text(new); a += u - t; b += System.nanoTime() - u
            words += x.split(' ').size; if (x == y) same++ else { val (p, q) = x.split(' ') to y.split(' '); out.appendText("- ${(p - q.toSet()).joinToString(" ")} | ${(q - p.toSet()).joinToString(" ")}\n") }
        }
        out.appendText("$same of ${all.size} the same to the letter, $words words; ms: its own ${a / 1_000_000}, ours ${b / 1_000_000}\n"); old.close(); new.close()
        assertEquals("to the letter", all.size, same)
    }
}
