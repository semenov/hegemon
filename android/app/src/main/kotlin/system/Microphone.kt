package ai.semenov.hegemon

import android.annotation.SuppressLint
import android.content.Context
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioFormat
import android.media.AudioManager
import android.media.AudioRecord
import android.media.MediaRecorder
import android.os.Process
import android.os.SystemClock
import java.io.ByteArrayOutputStream
import kotlin.concurrent.thread

class Microphone(context: Context) : Mic {
    private val audio = context.getSystemService(AudioManager::class.java)
    private val data = ByteArrayOutputStream()
    private var record: AudioRecord? = null
    private var reading: Thread? = null
    @Volatile private var on = false
    @Volatile private var failed = false
    @Volatile private var last = 0L
    @Volatile override var level = 0f; private set
    @Volatile override var held = false; private set
    override val broken get() = failed || on && SystemClock.elapsedRealtime() - last > 1_500
    /** Music and a voice that's reading stop meanwhile, and go on after. */
    private val quiet = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_EXCLUSIVE)
        .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_ASSISTANT).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build()).build()

    override fun take(): ByteArray = synchronized(data) { data.toByteArray().also { data.reset() } }

    @Synchronized override fun open() {
        val began = SystemClock.elapsedRealtime()
        // Made for recognition: no loudness evened out, nothing filtered. The phone's own microphone, also with a Bluetooth headset on: through that a voice comes as on a telephone.
        val (source, r) = listOf(MediaRecorder.AudioSource.VOICE_RECOGNITION, MediaRecorder.AudioSource.MIC).firstNotNullOfOrNull { s -> begun(s)?.let { s to it } }
            ?: run { failed = true; throw MicTrouble(tr("The microphone didn't turn on. Another app may have it: close that one and try once more.", "Микрофон не включился. Возможно, он занят другим приложением: закройте его и попробуйте ещё раз."), "didn't open") }
        audio.requestAudioFocus(quiet)
        record = r; last = SystemClock.elapsedRealtime(); on = true
        Log.add("microphone: source $source, open in ${last - began} ms")
        reading = thread(name = "microphone") { read(r) }
    }

    @SuppressLint("MissingPermission") // asked for before a dictation (views/Dictating.kt)
    private fun begun(source: Int): AudioRecord? {
        val least = AudioRecord.getMinBufferSize(Mic.RATE, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT)
        var r: AudioRecord? = null
        try {
            r = AudioRecord(source, Mic.RATE, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT, maxOf(least * 2, Dictation.BYTES)) // a second, so that a phone that's busy loses nothing
            if (r.state == AudioRecord.STATE_INITIALIZED) { r.startRecording(); if (r.recordingState == AudioRecord.RECORDSTATE_RECORDING) return r }
            Log.add("microphone: source $source doesn't start")
        } catch (e: RuntimeException) { Log.add("microphone: source $source: ${e.brief}") } // no leave any more, or a phone that doesn't know the source
        r?.release()
        return null
    }

    private fun read(r: AudioRecord) {
        Process.setThreadPriority(Process.THREAD_PRIORITY_URGENT_AUDIO)
        val some = ByteArray(Dictation.BYTES / 20); var n = 0
        while (on) {
            // Asked, not only waited for: a call that's on already when we begin changes nothing afterwards
            if (n++ % 4 == 0) held = try { r.activeRecordingConfiguration?.isClientSilenced == true } catch (_: RuntimeException) { false }
            val got = r.read(some, 0, some.size)
            if (got < 0) { if (on) { Log.add("microphone: error $got"); failed = true }; return }
            if (got == 0) { Thread.sleep(10); continue }
            last = SystemClock.elapsedRealtime()
            if (held) continue // only silence
            level = Mic.loud(some, got)
            synchronized(data) { data.write(some, 0, got) }
        }
    }

    @Synchronized override fun close() {
        val r = record ?: return
        record = null; on = false
        reading?.join(300) // the last words' piece
        try { r.stop() } catch (_: IllegalStateException) {}
        reading?.join(1_000)
        r.release()
        audio.abandonAudioFocusRequest(quiet)
    }

}

