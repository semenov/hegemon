package ai.semenov.hegemon

import android.Manifest
import android.app.Application
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.content.res.Configuration
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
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
import java.io.File

class HegemonApp : Application() {
    /** All that isn't a screen: it outlives them, so a phone that's turned loses nothing. */
    lateinit var computers: Computers; private set
    lateinit var notes: Notes; private set
    lateinit var world: World; private set
    lateinit var taking: Taking; private set

    private val phone by lazy { ThisPhone(this) }

    /** How many pages of ours are on the screen: "Share" has one of its own, and going over from it the next comes before the last has gone. */
    private var pages = 0
    fun front(on: Boolean) { pages += if (on) 1 else -1; if (on && pages == 1) { computers.local.look(); computers.start(); notes.look() } else if (pages == 0) computers.pause(); world.speech.own.away = pages == 0; if (on && pages == 1) world.update.back() }

    override fun onCreate() {
        super.onCreate()
        Language.start(this)
        Times.is24 = { DateFormat.is24HourFormat(this) }
        // In a release too, once asked for over the cable: adb shell setprop log.tag.hegemon DEBUG; nothing private is in it
        if (BuildConfig.DEBUG || android.util.Log.isLoggable("hegemon", android.util.Log.DEBUG)) Log.also = { android.util.Log.i("hegemon", it) }
        val network = getSystemService(ConnectivityManager::class.java)
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
        val keys = SealedKeys(noBackupFilesDir.resolve("keys"))
        val disk = Disk(noBackupFilesDir)
        val local = LocalNetwork(disk) { nearPermission()?.takeIf { checkSelfPermission(it) != PackageManager.PERMISSION_GRANTED } }
        notes = Notes(this, disk, keys)
        world = World(OkNet(local) { network.activeNetwork != null }, keys, disk, scope, SystemClock::elapsedRealtime, told = notes, local = local, mic = { Microphone(this) }, phone = phone, passed = cacheDir.resolve("passed"), asksConsent = !(BuildConfig.DEBUG && Build.HARDWARE in listOf("ranchu", "goldfish")), installer = ThisInstaller(this))
        world.outbox.waits = { ShareJob.ask(this) }
        world.speech.own.away = true // until a page comes: Android may have started us for a job alone
        taking = Taking(this, world)
        computers = Computers(world) {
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
        // Wi-Fi or a cable, also while the phone goes out by mobile: a computer at home can be reached there without the internet
        local.changed = { computers.nearChanged() }
        network.registerNetworkCallback(NetworkRequest.Builder().addTransportType(NetworkCapabilities.TRANSPORT_WIFI).addTransportType(NetworkCapabilities.TRANSPORT_ETHERNET).build(), object : ConnectivityManager.NetworkCallback() {
            private val there = ArrayList<Network>()
            override fun onAvailable(now: Network) { if (now !in there) there += now; tell() }
            override fun onLost(gone: Network) { there -= gone; tell() }
            private fun tell() { val first = there.firstOrNull(); scope.launch { local.now(first) } } // the one it was in stays
        })
    }

    /** What the system wants before an app goes into the local network: from Android 17 on, if the app is made for it. Then the manifest has to have it too. */
    private fun nearPermission() = when {
        Build.VERSION.SDK_INT >= 37 && applicationInfo.targetSdkVersion >= 37 -> "android.permission.ACCESS_LOCAL_NETWORK"
        BuildConfig.DEBUG && asksNear -> Manifest.permission.NEARBY_WIFI_DEVICES
        else -> null
    }
    /** A debug build started with `--ez asksNear true`: Android 16 can be told to keep an app out already (tools/android-direct.py). */
    var asksNear = false
        set(yes) { field = yes; computers.local.look() }

    /** Out of sight Android gives no app the microphone: what was said is heard to the end. */
    fun leaves() { world.dictating?.finish() }
    /** A debug build hears this instead (tools/android-dictation.py). */
    fun hears(file: String) { world.mic = { FileMic(File(file)) } }

    /** A debug build takes this phone for one with so many MB, or so slow (tools/android-dictation.py). */
    fun weak(memory: Int, step: Int) { phone.givenMemory = memory; phone.givenStep = step }

    /** On the emulator the card would be in the way of every check; one started with `--ez asksConsent true` is as a phone (tools/android-consent.py). */
    fun asksConsent(on: Boolean) { world.consent.asks = on }
    val consent get() = world.consent
    /** A debug build may put a newer debug one in its place, too (tools/android-update.py). */
    fun updates() { Update.byItself = true }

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
        // The first picture is the list as it was, not an empty page with "Connecting": Android's own with the icon stays till it's read, a moment (at most half a second)
        val page = window.decorView
        page.viewTreeObserver.addOnPreDrawListener(object : android.view.ViewTreeObserver.OnPreDrawListener {
            private val began by lazy { android.os.SystemClock.uptimeMillis() } // when all is laid out and could be drawn
            override fun onPreDraw() = (computers.current?.looked != false || android.os.SystemClock.uptimeMillis() - began > 500).also { if (it) page.viewTreeObserver.removeOnPreDrawListener(this) else page.postInvalidateOnAnimation() }
        })
        setContent { Look { Root(computers); ConsentCard((application as HegemonApp).consent) } }
    }

    override fun onNewIntent(intent: Intent) { super.onNewIntent(intent); take(intent) }

    private fun take(intent: Intent) {
        if (BuildConfig.DEBUG) { // tools/android-connection.py
            intent.getStringExtra("relay")?.let(Relay::address)?.let { Relay.forCodes = it }
            if (intent.getBooleanExtra("checkList", false)) Store.checks = true
            intent.getStringExtra("pushAddress")?.let(notes::pretend) // tools/android-push.py
            intent.getStringExtra("dictateFile")?.let((application as HegemonApp)::hears) // tools/android-dictation.py
            if (intent.hasExtra("speechMemory")) (application as HegemonApp).weak(intent.getIntExtra("speechMemory", 0), intent.getIntExtra("speechStep", 0))
            if (intent.hasExtra("dictateHeld")) FileMic.heldBy = intent.getBooleanExtra("dictateHeld", false)
            if (intent.getBooleanExtra("byRelay", false)) computers.local.shut = true
            if (intent.hasExtra("asksConsent")) (application as HegemonApp).asksConsent(intent.getBooleanExtra("asksConsent", true))
            if (intent.getBooleanExtra("updates", false)) (application as HegemonApp).updates()
            if (intent.getBooleanExtra("asksNear", false)) (application as HegemonApp).asksNear = true
            intent.getStringExtra("page")?.let(Pages::ask) // tools/android-sizes.py
            // A phone with a PIN that nobody is there to unlock: like an alarm clock's, this page is seen over the lock, which stays (docs/android.md, On a real phone)
            if (intent.getBooleanExtra("overLock", false)) { setShowWhenLocked(true); setTurnScreenOn(true); window.addFlags(android.view.WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON) }
        }
        Notes.tapped(intent)?.let { (computer, place) -> computers.arrive(computer, place) }
        if (intent.action == Intent.ACTION_VIEW) intent.dataString?.let(PairLink::of)?.let(computers.tying::opened)
    }

    override fun onStart() { super.onStart(); (application as HegemonApp).front(true) }
    override fun onStop() { super.onStop(); if (!isChangingConfigurations) (application as HegemonApp).leaves(); (application as HegemonApp).front(false) }
}
