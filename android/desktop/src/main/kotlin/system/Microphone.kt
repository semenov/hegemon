package ai.semenov.hegemon

import java.io.ByteArrayOutputStream
import java.io.IOException
import java.io.InputStream
import javax.sound.sampled.AudioFormat
import javax.sound.sampled.AudioSystem
import javax.sound.sampled.DataLine
import javax.sound.sampled.LineUnavailableException
import javax.sound.sampled.TargetDataLine
import kotlin.concurrent.thread

/**
 * The microphone chosen in the desktop's sound settings. PipeWire and PulseAudio give it to `parec`, which most desktops have; without that, through ALSA by
 * Java's own way, where "default" leads to them too if their plugin is there, and else to the card itself.
 */
class Microphone : Mic {
    /** Where the sound comes from: reads as many bytes as asked, or fewer at the end; closing it ends the reading. */
    private class Way(val name: String, val read: (ByteArray) -> Int, val close: () -> Unit)

    private val data = ByteArrayOutputStream()
    private var way: Way? = null
    private var reading: Thread? = null
    @Volatile private var on = false
    @Volatile private var failed = false
    @Volatile private var last = 0L
    @Volatile override var level = 0f; private set
    /** Several programs hear a microphone at once here. */
    override val held get() = false
    override val broken get() = failed || on && elapsed() - last > 1_500

    override fun take(): ByteArray = synchronized(data) { data.toByteArray().also { data.reset() } }

    @Synchronized override fun open() {
        val began = elapsed()
        for (make in listOf(::byServer, ::byJava)) {
            val w = make() ?: continue
            // It's only there once it gives sound: a server without a microphone opens and says nothing
            val first = ByteArray(PIECE); var got = -1
            val t = thread(name = "microphone", isDaemon = true) { got = w.read(first) }
            t.join(2_000)
            if (t.isAlive || got <= 0) { Log.add("microphone: ${w.name} gives nothing"); w.close(); continue }
            heard(first, got); way = w; on = true
            Log.add("microphone: ${w.name}, open in ${last - began} ms")
            reading = thread(name = "microphone", isDaemon = true) { read(w) }
            return
        }
        failed = true
        throw MicTrouble(tr("The microphone didn't turn on. Check that it's connected and chosen in the system's sound settings.", "Микрофон не включился. Проверьте, что он подключён и выбран в настройках звука системы."), "didn't open")
    }

    private fun byServer(): Way? {
        val p = try { ProcessBuilder("parec", "--raw", "--format=s16le", "--rate=${Mic.RATE}", "--channels=1", "--latency-msec=50", "--client-name=Lunokod", "--stream-name=Lunokod").redirectError(ProcessBuilder.Redirect.DISCARD).start() } catch (_: IOException) { return null }
        val sound: InputStream = p.inputStream
        return Way("parec", { b -> try { sound.readNBytes(b, 0, b.size) } catch (_: IOException) { -1 } }) { p.destroy() }
    }

    private fun byJava(): Way? {
        val format = AudioFormat(Mic.RATE.toFloat(), 16, 1, true, false)
        val line = try { (AudioSystem.getLine(DataLine.Info(TargetDataLine::class.java, format)) as TargetDataLine).apply { open(format, Dictation.BYTES); start() } }
            catch (e: LineUnavailableException) { Log.add("microphone: ALSA: ${e.brief}"); return null } catch (e: IllegalArgumentException) { Log.add("microphone: ALSA: ${e.brief}"); return null } catch (e: LinkageError) { Log.add("microphone: ALSA: ${e.javaClass.simpleName}"); return null }
        return Way("ALSA", { b -> line.read(b, 0, b.size) }) { line.stop(); line.close() }
    }

    private fun heard(b: ByteArray, n: Int) { last = elapsed(); level = Mic.loud(b, n); synchronized(data) { data.write(b, 0, n) } }
    private fun read(w: Way) {
        val some = ByteArray(PIECE)
        while (on) {
            val got = w.read(some)
            if (got > 0) heard(some, got)
            if (got < some.size) { if (on) { Log.add("microphone: ${w.name} ended"); failed = true }; return } // the server went, or the microphone with it
        }
    }

    @Synchronized override fun close() {
        val w = way ?: return
        way = null
        Thread.sleep(60) // the last words are still on their way
        on = false; w.close(); reading?.join(1_000)
    }

    /** 50 ms. */
    private companion object { const val PIECE = Dictation.BYTES / 20 }
}
