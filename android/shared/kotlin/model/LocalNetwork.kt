package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/**
 * The network at home, and the system's leave to go into it. Android 16 and older need none, 17 neither while the app is made for 36 (`targetSdk`); made
 * for 37 it has to ask. Then nothing goes there before we've said why (views/LocalNetwork.kt) and they tapped Continue, as on the iPhone.
 */
class LocalNetwork(private val disk: Disk? = null, /** The permission that's wanted here and isn't given. */ private val missing: () -> String? = { null }) {
    /** The Wi-Fi or cable the phone is in, whatever it is to the system; another each time. */
    var network by mutableStateOf<Any?>(null); private set
    /** What to ask the system for, null if we may. */
    var wants by mutableStateOf(missing()); private set
    /** Continue was tapped once. */
    var asked by mutableStateOf(disk?.askedNear == true); private set

    /** Where we may go now. Read from any thread. */
    @Volatile var open: Any? = null; private set
    var changed: () -> Unit = {}
    /** A debug build started with `--ez byRelay true`: tools/android-connection.py tries the relay's way. */
    var shut = false
        set(yes) { field = yes; look() }

    /** On the main thread. */
    fun now(network: Any?) { this.network = network; look() }
    /** Whether it's allowed may change in the system's settings, while the app isn't in front. */
    fun look() {
        wants = missing()
        val now = network.takeIf { wants == null && !shut }
        if (now == open) return
        open = now
        changed()
    }
    /** The system's question was answered, whichever way. */
    fun answered() { if (!asked) { asked = true; disk?.askedNear = true }; look() }

    /** Whether to say why, and then ask: this computer can be reached directly, and we haven't yet. */
    fun offers(d: DirectInfo?) = wants != null && !asked && network != null && d?.fit != null
}
