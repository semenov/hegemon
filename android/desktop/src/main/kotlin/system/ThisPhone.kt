package ai.semenov.hegemon

import java.io.File
import java.io.IOException

/** What this computer can do for speech by itself, with the same files and the same code as an Android phone (Giga.kt). Used where the server is on another computer (`Speech.same`). */
class ThisPhone : Phone {
    override val able = OS.here == OS.Linux && System.getProperty("os.arch") in listOf("amd64", "x86_64", "aarch64")
    override val memory by lazy { try { File("/proc/meminfo").useLines { l -> l.first { it.startsWith("MemTotal:") }.filter(Char::isDigit).toLong() * 1024 } } catch (e: IOException) { Log.add("memory: ${e.brief}"); 0 } }
    /** A computer sold with 4 GB says some 3.8, and it doesn't end programs as a phone does: it has where to put what nobody uses. */
    override val least get() = 3_000_000_000L
    override fun room(at: File): Long { at.mkdirs(); return at.usableSpace }
    override fun open(model: File): Ears = try { Giga(model) } catch (e: LinkageError) { throw IOException("the library", e) }
}
