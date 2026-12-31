package ai.semenov.hegemon

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.core.content.IntentCompat
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import java.util.UUID

/** Lunokod in another app's "Share" (docs/share.md): one page over that app, in the same process as ours, so with the same connection and the same messages that wait. */
class ShareActivity : ComponentActivity() {
    private val app get() = application as HegemonApp
    private val sharing: Sharing by viewModels()

    override fun attachBaseContext(base: Context) = super.attachBaseContext(Language.dress(base))

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val clear = SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
        enableEdgeToEdge(clear, clear)
        // Built anew by Android after it had closed us, with the same intent: what was sent from here isn't offered once more
        if (savedInstanceState?.getBoolean(USED) == true && !sharing.begun) return finish()
        sharing.begin(app, intent)
        setContent { Look { SharePage(app.computers, sharing) { finish() }; ConsentCard(app.consent) } }
    }
    override fun onSaveInstanceState(out: Bundle) { super.onSaveInstanceState(out); out.putBoolean(USED, sharing.stage != Sharing.Stage.Writing) }
    override fun onStart() { super.onStart(); app.front(true) }
    override fun onStop() { super.onStop(); app.front(false) }

    private companion object { const val USED = "used" }
}

/** What's being shared. It outlives the phone's being turned; closed before it was sent, what was copied here goes. */
class Sharing : ViewModel() {
    sealed interface Stage { data object Writing : Stage; data object Sending : Stage; data object Sent : Stage; class Later(val why: String) : Stage }

    val words = TextFieldState()
    var stage by mutableStateOf<Stage>(Stage.Writing); private set
    var text by mutableStateOf(""); private set
    val enclosed = mutableStateListOf<Enclosure>()
    var loading by mutableStateOf(true); private set
    /** What of it can't go. */
    var left by mutableStateOf<String?>(null); private set
    /** Why the computer didn't take it. */
    var problem by mutableStateOf<String?>(null); private set
    val nothing get() = text.isEmpty() && enclosed.isEmpty()

    private var app: HegemonApp? = null
    val begun get() = app != null
    private var reading: Job? = null
    private var closed = false
    /** The card about the agent's company is over the page. */
    private var asking = false

    fun begin(app: HegemonApp, intent: Intent) {
        if (this.app != null) return
        this.app = app
        val streams = if (intent.action == Intent.ACTION_SEND_MULTIPLE) IntentCompat.getParcelableArrayListExtra(intent, Intent.EXTRA_STREAM, Uri::class.java).orEmpty().filterNotNull()
            else listOfNotNull(IntentCompat.getParcelableExtra(intent, Intent.EXTRA_STREAM, Uri::class.java))
        // A file's caption and a page's title come so; a file's name as the subject would say it twice
        val said = ShareText.join(if (streams.isEmpty()) intent.getCharSequenceExtra(Intent.EXTRA_SUBJECT)?.toString() ?: intent.getStringExtra(Intent.EXTRA_SUBJECT) else null, intent.getCharSequenceExtra(Intent.EXTRA_TEXT)?.toString())
        reading = app.world.scope.launch {
            val big = ArrayList<String>(); var lost = 0
            suspend fun take(t: Taking.Took) = when (t) { is Taking.Took.Got -> add(t.it); is Taking.Took.TooBig -> big += t.name; Taking.Took.Nothing -> lost++ }
            for (u in streams) {
                val picture = enclosed.count { it.picture } < Enclosure.PICTURES && (app.contentResolver.runCatching { getType(u) }.getOrNull() ?: intent.type).orEmpty().startsWith("image/")
                // One that can't be shown here goes as it is
                val t = if (picture) app.taking.picture(u) else Taking.Took.Nothing
                take(if (t is Taking.Took.Got) t else app.taking.file(u))
            }
            if (said.length > ShareText.LONGEST) take(app.taking.text(said)) else text = said
            left = listOfNotNull(Enclosure.tooBig(big).takeIf { big.isNotEmpty() }, tr("Couldn't read: $lost", "Не удалось прочитать: $lost").takeIf { lost > 0 && !nothing }).joinToString("\n").ifEmpty { null }
            loading = false
        }
    }
    private fun add(e: Enclosure) { if (closed) app?.world?.dropEnclosed(listOf(e)) else enclosed += e }
    fun remove(e: Enclosure) { enclosed.remove(e); app?.world?.dropEnclosed(listOf(e)) }

    fun send(store: Store, place: SharePlace) {
        val world = app?.world ?: return
        if (stage != Stage.Writing || loading || asking) return
        val e = store.hears(place)
        if (world.consent.has(e)) return go(world, store, place.copy(agent = e.tag))
        asking = true
        world.scope.launch { val yes = world.consent.ask(e); asking = false; if (yes && !closed) go(world, store, place.copy(agent = e.tag)) }
    }
    private fun go(world: World, store: Store, place: SharePlace) {
        val m = Unsent(UUID.randomUUID().toString(), store.computer.id, place.chat.orEmpty(), ShareText.message(words.text.toString(), text), System.currentTimeMillis(), enclosed = enclosed.toList(), place = place)
        stage = Stage.Sending; problem = null
        // Not this page's: it goes on when the page is closed
        world.scope.launch {
            when (val end = world.outbox.share(m, store)) {
                Outbox.End.Sent -> stage = Stage.Sent
                is Outbox.End.Later -> stage = Stage.Later(if (end.why is RelayError.NoInternet) tr("No internet now. It will go by itself once there is.", "Сейчас нет интернета. Уйдёт само, когда он появится.")
                    else tr("The computer doesn't answer now. It will go by itself later.", "Компьютер сейчас не отвечает. Уйдёт само, позже."))
                // It's still on the screen here; with the page gone it waits over the list
                is Outbox.End.Refused -> if (!closed) { world.outbox.back(m.id); problem = end.why; stage = Stage.Writing }
            }
        }
    }

    override fun onCleared() {
        closed = true
        if (asking) app?.world?.consent?.answer(false)
        reading?.cancel()
        if (stage == Stage.Writing) app?.world?.dropEnclosed(enclosed.toList())
    }
}

/** The system wakes us for what was shared and couldn't go: once there's a network, and again, ever more rarely, while the computer sleeps. */
class ShareJob : JobService() {
    private var going: Job? = null
    override fun onStartJob(p: JobParameters): Boolean {
        val app = application as HegemonApp
        going = app.world.scope.launch { jobFinished(p, !app.computers.sendShared()) }
        return true
    }
    override fun onStopJob(p: JobParameters): Boolean { going?.cancel(); return true }

    companion object {
        fun ask(context: Context) {
            val jobs = context.getSystemService(JobScheduler::class.java)
            if (jobs.getPendingJob(1) == null) jobs.schedule(JobInfo.Builder(1, ComponentName(context, ShareJob::class.java)).setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setMinimumLatency(20_000).setBackoffCriteria(60_000, JobInfo.BACKOFF_POLICY_EXPONENTIAL).build())
        }
    }
}
