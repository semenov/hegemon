package ai.semenov.hegemon

import android.app.Application
import android.content.Context
import android.content.Intent
import android.content.res.Configuration
import android.net.ConnectivityManager
import android.net.Network
import android.os.Build
import android.os.Bundle
import android.os.SystemClock
import android.provider.Settings
import android.text.format.DateFormat
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

class HegemonApp : Application() {
    /** All that isn't a screen: it outlives them, so a phone that's turned loses nothing. */
    lateinit var computers: Computers; private set
    lateinit var notes: Notes; private set

    override fun onCreate() {
        super.onCreate()
        Language.start(this)
        Times.is24 = { DateFormat.is24HourFormat(this) }
        ServerText.source = { assets.open("russian.json").bufferedReader().use { it.readText() } }
        if (BuildConfig.DEBUG) Log.also = { android.util.Log.i("hegemon", it) }
        val network = getSystemService(ConnectivityManager::class.java)
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
        val keys = SealedKeys(noBackupFilesDir.resolve("keys"))
        val disk = Disk(noBackupFilesDir)
        notes = Notes(this, disk, keys)
        computers = Computers(World(OkNet { network.activeNetwork != null }, keys, disk, scope, SystemClock::elapsedRealtime, told = notes)) {
            (Settings.Global.getString(contentResolver, Settings.Global.DEVICE_NAME)?.trim()?.ifEmpty { null } ?: Build.MODEL).take(40)
        }
        notes.onScreen = { computers.onScreen }
        notes.addressChanged = computers::addressChanged
        notes.start()
        network.registerDefaultNetworkCallback(object : ConnectivityManager.NetworkCallback() {
            private var last: Network? = network.activeNetwork
            override fun onAvailable(now: Network) {
                if (now == last) return // the one there was when the app started
                Log.add(if (last == null) "a network" else "another network")
                last = now
                scope.launch { computers.networkChanged() }
            }
            override fun onLost(gone: Network) { if (gone == last) { last = null; Log.add("no network"); scope.launch { computers.networkChanged() } } }
        })
    }

    /** The system's language may change while the app lives, ours too, in the system's settings. */
    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        Language.look(this)
    }
}

class MainActivity : ComponentActivity() {
    private val computers get() = (application as HegemonApp).computers
    private val notes get() = (application as HegemonApp).notes

    /** What Android draws itself (Copy, Paste) speaks our language too. */
    override fun attachBaseContext(base: Context) = super.attachBaseContext(Language.dress(base))

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val clear = SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
        enableEdgeToEdge(clear, clear)
        // Built anew, or opened from the list of recent apps, it gets the link it was once opened with again.
        if (savedInstanceState == null && intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY == 0) take(intent)
        setContent { Look { Root(computers) } }
    }

    override fun onNewIntent(intent: Intent) { super.onNewIntent(intent); take(intent) }

    private fun take(intent: Intent) {
        if (BuildConfig.DEBUG) { // tools/android-connection.py
            intent.getStringExtra("relay")?.let(Relay::address)?.let { Relay.forCodes = it }
            if (intent.getBooleanExtra("checkList", false)) Store.checks = true
            intent.getStringExtra("pushAddress")?.let(notes::given) // tools/android-push.py
        }
        Notes.tapped(intent)?.let { (computer, place) -> computers.arrive(computer, place) }
        if (intent.action == Intent.ACTION_VIEW) intent.dataString?.let(PairLink::of)?.let(computers.tying::opened)
    }

    override fun onStart() { super.onStart(); computers.start(); notes.look() }
    override fun onStop() { super.onStop(); computers.pause() }
}
