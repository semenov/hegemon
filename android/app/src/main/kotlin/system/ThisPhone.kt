package ai.semenov.hegemon

import android.app.ActivityManager
import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import android.os.Build
import android.os.Process
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException

class ThisPhone(private val context: Context) : Phone {
    override val able = Process.is64Bit() && "arm64-v8a" in Build.SUPPORTED_64_BIT_ABIS
    /** A debug build's, by `--ei speechMemory` (MB) and `speechStep` (ms): the emulator has 2 GB, and is as fast as the Mac. */
    var givenMemory = 0; var givenStep = 0
    private val own by lazy { context.getSystemService(ActivityManager::class.java).let { a -> if (a.isLowRamDevice) 0 else ActivityManager.MemoryInfo().also(a::getMemoryInfo).totalMem } }
    override val memory get() = if (givenMemory > 0) givenMemory * 1_000_000L else own
    override fun room(at: File): Long { at.mkdirs(); return at.usableSpace }
    override fun open(model: File): Ears {
        val e = try { Giga(model) } catch (e: LinkageError) { throw IOException("the library", e) }
        if (!BuildConfig.DEBUG) return e
        return object : Ears by e { override fun begin(): Hearing = e.begin().let { h -> object : Hearing by h { override val pace get() = h.pace?.let { if (givenStep > 0) givenStep else it } } } }
    }
    override fun later() = SpeechJob.ask(context)
}

/** Android keeps the app going while the model comes, and starts it again for that once there's a network. */
class SpeechJob : JobService() {
    private var going: Job? = null
    override fun onStartJob(p: JobParameters): Boolean {
        val own = (application as HegemonApp).world.speech.own
        going = (application as HegemonApp).world.scope.launch { own.goOn(null); jobFinished(p, own.wait()) }
        return true
    }
    override fun onStopJob(p: JobParameters): Boolean { going?.cancel(); return (application as HegemonApp).world.speech.kept.wanted }

    companion object {
        fun ask(context: Context) {
            context.getSystemService(JobScheduler::class.java).schedule(JobInfo.Builder(2, ComponentName(context, SpeechJob::class.java)).setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setBackoffCriteria(30_000, JobInfo.BACKOFF_POLICY_LINEAR).build())
        }
    }
}
