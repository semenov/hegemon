package ai.semenov.hegemon

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.google.android.gms.common.ConnectionResult
import com.google.android.gms.common.GoogleApiAvailabilityLight
import com.google.firebase.FirebaseApp
import com.google.firebase.FirebaseOptions
import com.google.firebase.messaging.FirebaseMessaging
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import kotlinx.serialization.Serializable
import java.security.GeneralSecurityException

/** The page on top, and where a notification leads: a chat, a task's page or one of the inbox; none of them is the list. */
data class Place(val chat: String? = null, val task: String? = null, val entry: String? = null) {
    val nowhere get() = this == Place()

    /** What the note is about is on this page: as the server has it (backend/looking.go). */
    fun shows(n: PushNote) = when {
        entry != null -> entry == n.entry
        task != null -> task == n.task
        else -> chat != null && chat == n.chat
    }
}

/** What a notification says, encrypted by the computer (backend/push.go) for this phone alone. */
@Serializable data class PushNote(val title: String, val body: String, val chat: String = "", val task: String = "", val entry: String = "",
    /** "1": an answer that asks for nothing. */ val done: String = "") {
    val place get() = Place(chat.ifEmpty { null }, task.ifEmpty { null }, entry.ifEmpty { null })
}

/** Where this device's notifications go; an empty token, nowhere: they aren't allowed here. */
data class PushAddress(val token: String, val lang: String)

/** What a computer's store needs of the notifications; the tests have none. */
interface Told {
    /** Null: there's nothing to tell the computer yet. */
    fun address(): PushAddress? = null
    /** That page is on the screen: what stands in the shade about it goes. */
    fun seen(computer: String, place: Place) {}
    /** What waits there now; what was answered elsewhere goes from the shade. */
    fun waits(computer: String, entries: Set<String>) {}
    /** It's not tied any more. */
    fun forget(computer: String) {}
}

/**
 * Notifications, through Google (docs/android.md, Notifications). They come as data, so nothing is shown until this has opened the box: also when the app
 * wasn't running, on a locked phone. Every one that comes is shown, or Google would hold back the next ones: so the server is told what's on the
 * screen (`Store.pages`) and sends nothing about that.
 */
class Notes(private val app: Application, private val disk: Disk, private val keys: Keys) : Told {
    private val manager = app.getSystemService(NotificationManager::class.java)
    private val prefs = app.getSharedPreferences("notifications", Application.MODE_PRIVATE)
    /** The computer on the screen and its page; asked on Firebase's thread. */
    var onScreen: () -> Pair<String, Place>? = { null }
    /** On the main thread: the address is known, or another. */
    var addressChanged: () -> Unit = {}

    private var token: String? = null
    private var google = false
    var allowed by mutableStateOf(manager.areNotificationsEnabled()); private set
    /** The phone has no Google services, so nothing can come. */
    val missing: Boolean by lazy { GoogleApiAvailabilityLight.getInstance().isGooglePlayServicesAvailable(app) in setOf(ConnectionResult.SERVICE_MISSING, ConnectionResult.SERVICE_INVALID, ConnectionResult.SERVICE_DISABLED) }
    private var answered by mutableStateOf(prefs.getBoolean("asked", false))
    private var late by mutableStateOf(Late.of(prefs.getString("late", null)))

    /** With the app, before anything can come. */
    fun start() {
        channels()
        // From Firebase's google-services.json by app/build.gradle.kts; none in a build from before the project was made, or in somebody else's
        if (BuildConfig.GOOGLE_APP.isNotEmpty()) {
            FirebaseApp.initializeApp(app, FirebaseOptions.Builder().setProjectId(BuildConfig.GOOGLE_PROJECT).setApplicationId(BuildConfig.GOOGLE_APP)
                .setApiKey(BuildConfig.GOOGLE_KEY).setGcmSenderId(BuildConfig.GOOGLE_SENDER).build())
            google = true
        }
    }

    /** The app comes to the front: they may have been allowed or forbidden meanwhile, in the system's settings. */
    fun look() {
        channels() // in the language of now
        allowed = manager.areNotificationsEnabled()
        if (!allowed) return addressChanged()
        if (BuildConfig.DEBUG && token == null) token = prefs.getString("pretend", null)
        if (google && token == null) FirebaseMessaging.getInstance().token.addOnCompleteListener { if (it.isSuccessful) given(it.result) else Log.add("push: no address: ${it.exception?.brief}") }
        else addressChanged()
    }

    /** On the main thread. */
    fun given(address: String) {
        if (address == token) return
        Log.add("push: an address")
        token = address
        addressChanged()
    }

    override fun address(): PushAddress? = if (!allowed) PushAddress("", Language.tongue.code) else token?.let { PushAddress(it, Language.tongue.code) }

    // The question, and what goes wrong

    enum class Card { Ask, NoGoogle, Late }

    /** What's to be said over the list. `said`: something was written to an agent already; before, nobody knows what there'd be to hear of. `can`: the relay sends such. */
    fun card(said: Boolean, can: Boolean): Card? = when {
        !said || !can || !google && token == null -> null
        missing -> if (answered) null else Card.NoGoogle
        !allowed -> if (!answered && Build.VERSION.SDK_INT >= 33) Card.Ask else null
        late.toTell -> Card.Late
        else -> null
    }

    /** The question was answered, or the note read: it doesn't come again. */
    fun done(card: Card) {
        if (card == Card.Late) { late = late.told(); keep() } else { answered = true; prefs.edit().putBoolean("asked", true).apply() }
        look()
    }
    /** A debug build with a pretend Google (tools/android-push.py): the real one isn't asked for an address, also when Android has started the app anew. */
    fun pretend(address: String) { prefs.edit().putString("pretend", address).apply(); given(address) }
    private fun keep() = prefs.edit().putString("late", late.toString()).apply()

    // Showing

    private enum class Channel(val id: String, val importance: Int) {
        Questions("questions", NotificationManager.IMPORTANCE_HIGH), Done("done", NotificationManager.IMPORTANCE_DEFAULT), Quiet("quiet", NotificationManager.IMPORTANCE_LOW);
        val title get() = when (this) { Questions -> tr("Questions", "Вопросы"); Done -> tr("When it's done", "Когда готово"); Quiet -> tr("Quiet", "Тихие") }
        val text get() = when (this) {
            Questions -> tr("An agent waits for you, or the work stopped.", "Агент ждёт вас, или работа остановилась.")
            Done -> tr("An answer is ready.", "Ответ готов.")
            Quiet -> tr("A task is done, or an agent has answered in a talk about it.", "Задача сделана, или агент ответил в разговоре о ней.")
        }
    }

    /** The person silences each by itself, in the system's settings. */
    private fun channels() = manager.createNotificationChannels(Channel.entries.map { c -> NotificationChannel(c.id, c.title, c.importance).apply { description = c.text } })

    /** A message from Google, on a thread of Firebase's; there are some seconds for it, so no network here. */
    fun came(data: Map<String, String>, sent: Long, high: Boolean, lowered: Boolean) {
        if (lowered) Log.add("push: Google has lowered its priority")
        noteTime(sent, high)
        val mac = data["mac"]
        val all = disk.computers().all
        val from = all.find { it.id == mac } ?: return Log.add("push: from a computer this phone isn't tied to")
        val note = open(data["box"].orEmpty(), from)
        if (note != null && onScreen()?.let { (shown, page) -> shown == from.id && page.shows(note) } == true) return // it came just as the page was opened
        val channel = when { data["quiet"] == "1" -> Channel.Quiet; note?.done == "1" -> Channel.Done; else -> Channel.Questions }
        show(note ?: PushNote("Lunokod", tr("New message", "Новое сообщение")), from, data["collapse"], channel, sent, several = all.size > 1)
    }

    private fun open(box: String, from: Paired): PushNote? = try {
        keys.get(from.id)?.let { own -> Crypto.openPush(box, from.id, Crypto.pushKey(own, from.key.base64())).encodeToByteArray().json()?.read(PushNote.serializer()) }
    } catch (e: GeneralSecurityException) { null.also { Log.add("push: can't be opened: ${e.brief}") } } catch (e: IllegalArgumentException) { null.also { Log.add("push: can't be opened: ${e.brief}") } }

    /** Google's word that it had too many for this phone while it was off, and threw them away. */
    fun lost() = show(PushNote("Lunokod", tr("There are new messages", "Есть новые сообщения")), null, "lost", Channel.Done, System.currentTimeMillis(), false)

    private fun show(n: PushNote, from: Paired?, collapse: String?, channel: Channel, sent: Long, several: Boolean) {
        channels()
        // A later one about the same chat or task replaces the last
        val tag = "${from?.id}/${collapse ?: SystemClock.elapsedRealtimeNanos()}"
        val tap = Intent(app, MainActivity::class.java).setAction(open).setData(Uri.fromParts("note", tag, null)).setFlags(Intent.FLAG_ACTIVITY_NEW_TASK).putExtra("mac", from?.id).putExtras(n.place.bundle())
        // A group of its own: Android 16 puts two without one under a heading, a tap on which only opens the app, and the computer's name isn't seen
        manager.notify(tag, 1, Notification.Builder(app, channel.id).setGroup(tag).setSmallIcon(R.drawable.icon_note).setColor(0xFF5CF2CF.toInt())
            .setContentTitle(n.title).setContentText(n.body).setStyle(Notification.BigTextStyle().bigText(n.body)).setWhen(sent).setShowWhen(true)
            .setSubText(if (several) from?.name else null).setAutoCancel(true).setCategory(if (channel == Channel.Quiet) Notification.CATEGORY_STATUS else Notification.CATEGORY_MESSAGE)
            .setContentIntent(PendingIntent.getActivity(app, 0, tap, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT))
            .addExtras(n.place.bundle().apply { putString("mac", from?.id) }).build())
    }

    // Taking away

    private fun drop(computer: String, which: (Place, Long) -> Boolean) {
        for (s in manager.activeNotifications) {
            val e = s.notification.extras
            if (e.getString("mac") == computer && which(e.place(), s.postTime)) manager.cancel(s.tag, s.id)
        }
    }

    override fun seen(computer: String, place: Place) {
        // The chat's page has its tasks' notes in it too
        if (!place.nowhere) drop(computer) { p, _ -> place.shows(PushNote("", "", p.chat.orEmpty(), p.task.orEmpty(), p.entry.orEmpty())) }
    }

    /** The list may be a moment behind a note, hence the 20 s. */
    override fun waits(computer: String, entries: Set<String>) = drop(computer) { p, at -> p.entry != null && p.entry !in entries && System.currentTimeMillis() - at > 20_000 }

    /** A computer that's forgotten has nothing more to say. */
    override fun forget(computer: String) = drop(computer) { _, _ -> true }

    // In time?

    private fun noteTime(sent: Long, high: Boolean) {
        val now = System.currentTimeMillis()
        // Only what Google sends at once counts, and only what came to a phone that was on all the while
        if (!high || sent <= 0 || SystemClock.elapsedRealtime() < now - sent) return
        val next = synchronized(this) { late.came(sent, now).also { late = it; keep() } }
        if (next.toTell) Log.add("push: they come late")
    }

    companion object {
        const val open = "ai.semenov.hegemon.NOTE"
        /** Before 13 nobody has to be asked. */
        val permission = if (Build.VERSION.SDK_INT >= 33) Manifest.permission.POST_NOTIFICATIONS else null

        /** Where a tapped one leads; null: it isn't one. */
        fun tapped(intent: Intent): Pair<String, Place>? = if (intent.action != open) null else intent.getStringExtra("mac")?.let { it to (intent.extras?.place() ?: Place()) }

        private fun Place.bundle() = Bundle().also { b -> chat?.let { b.putString("chat", it) }; task?.let { b.putString("task", it) }; entry?.let { b.putString("entry", it) } }
        fun Bundle.place() = Place(getString("chat"), getString("task"), getString("entry"))
    }
}

/**
 * Whether this phone's maker holds notifications back while the app isn't used. How long one took is counted from the quickest of the last ones, so that a
 * phone's clock which is wrong changes nothing. A single late one may have come out of a tunnel: it's said after the second within a week.
 */
data class Late(private val took: List<Long> = emptyList(), private val times: List<Long> = emptyList(), private val told: Long = 0) {
    val toTell get() = times.size >= 2 && times.last() > told

    fun came(sent: Long, now: Long): Late {
        val t = now - sent
        val late = took.isNotEmpty() && t - took.min() > 5 * minute
        val recent = times.filter { now - it in 0..7 * 24 * 60 * minute }
        // Several at once were held back once
        return copy(took = (took + t).takeLast(10), times = if (late && recent.none { now - it < 60 * minute }) (recent + now).takeLast(5) else recent)
    }
    fun told() = copy(told = times.lastOrNull() ?: told)

    override fun toString() = listOf(took, times, listOf(told)).joinToString(";") { it.joinToString(",") }

    companion object {
        private const val minute = 60_000L
        fun of(s: String?): Late {
            val p = s?.split(";")?.map { it.split(",").mapNotNull(String::toLongOrNull) } ?: return Late()
            return if (p.size == 3) Late(p[0], p[1], p[2].firstOrNull() ?: 0) else Late()
        }

        /** Where it's switched on, by who made the phone (dontkillmyapp.com). The names there differ a little from version to version. */
        fun advice(maker: String): String = when (maker.lowercase()) {
            "samsung" -> tr("In the phone's settings open Battery, then the limits for apps in the background, and add Lunokod to those that never sleep.",
                "В настройках телефона откройте «Батарея», затем ограничения для приложений в фоне и добавьте Lunokod к тем, что никогда не засыпают.")
            "xiaomi", "redmi", "poco" -> tr("In the app's settings switch on Autostart, and under Battery saver choose No restrictions.",
                "В настройках приложения включите «Автозапуск», а в «Контроле активности» выберите «Нет ограничений».")
            "huawei", "honor" -> tr("In the phone's settings, under Battery, open App launch, switch Lunokod to manual and leave all three switches on.",
                "В настройках телефона, в разделе «Батарея», откройте «Запуск приложений», переведите Lunokod на ручное управление и оставьте включёнными все три переключателя.")
            "oneplus", "oppo", "realme", "vivo", "iqoo" -> tr("In the app's settings open the battery usage and allow it to work in the background and to start by itself.",
                "В настройках приложения откройте расход батареи и разрешите ему работать в фоне и запускаться самому.")
            // HiOS and XOS; the names as Phone Master itself has them
            "tecno", "infinix", "itel", "tecno mobile limited", "infinix mobility limited" -> tr("Open Phone Master, then Auto-start Management, and allow it for Lunokod.",
                "Откройте «Phone Master», в нём «Управление автозапуском» и разрешите его для Lunokod.")
            else -> tr("In the app's settings open Battery and choose Unrestricted.", "В настройках приложения откройте «Батарея» и выберите режим без ограничений.")
        }
    }
}

/** Firebase calls it, starting the app if it isn't running. */
class NoteService : FirebaseMessagingService() {
    private val notes get() = (application as HegemonApp).notes

    override fun onMessageReceived(m: RemoteMessage) =
        notes.came(m.data, m.sentTime, high = m.originalPriority == RemoteMessage.PRIORITY_HIGH, lowered = m.originalPriority == RemoteMessage.PRIORITY_HIGH && m.priority != RemoteMessage.PRIORITY_HIGH)
    override fun onNewToken(token: String) { mainExecutor.execute { notes.given(token) } }
    override fun onDeletedMessages() = notes.lost()
}
