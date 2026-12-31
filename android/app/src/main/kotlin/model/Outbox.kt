package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.IOException
import java.time.Instant
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

/** A message written here that the computer hasn't said it has: on its way, or not sent (`error`). */
@Serializable data class Unsent(
    /** The `client_id`, the same however often it's sent: the computer takes it once. */ val id: String,
    val computer: String, val chat: String, val text: String, val at: Long,
    /** The question it was written under, or whose button it is (`tapped`), and that question's words when it was no longer in sight. */
    val question: String? = null, val tapped: Boolean = false, val re: String? = null, val error: String? = null,
    val enclosed: List<Enclosure> = emptyList(), /** How many went with it; their values are never written here. */ val secrets: Int = 0,
    /** It was shared from another app, and goes by itself until the computer has it or says no. The chat may not be there yet. */ val place: SharePlace? = null,
) {
    val local get() = LOCAL + id
    val item get() = Item(local, "user", text, if (error == null) "sending" else "failed", Instant.ofEpochMilli(at).toString(), re = re, error = error,
        images = enclosed.mapNotNull { it.thumb }.ifEmpty { null }, files = enclosed.filter { !it.picture }.map { it.ref }.ifEmpty { null }, secrets = List(secrets) { "$it" }.ifEmpty { null })
    /** What it is, in a line. */
    val brief get() = text.replace('\n', ' ').ifEmpty { enclosed.filter { !it.picture }.joinToString { it.name } }
        .ifEmpty { enclosed.size.let { tr(if (it == 1) "Picture" else "$it pictures", if (it == 1) "Картинка" else many(it, "картинка", "картинки", "картинок")) } }
}

/**
 * What was written and isn't there yet, of all the chats (Outbox.swift; docs/chat-ui.md, Not sent). On the disk before it's sent: Android ends an app
 * without a word. Nothing is sent again by itself: hours later the words may be out of date. But for what was shared from another app: the person has gone
 * on there, and the words are about what was shared, not about where a chat stood (docs/share.md).
 */
class Outbox(private val world: World) {
    /** What was on its way when the app was ended may have got there: the chat says so when it comes. */
    var all by mutableStateOf(world.disk.unsent().sortedBy { it.at }.map { if (it.error == null && it.place == null) it.copy(error = tr("Not sent", "Не отправлено")) else it }); private set
    /** The secrets' values, by the message, while the app lives. */
    private val values = HashMap<String, List<String>>()
    /** The same of what the computer has, until its agent has read it: taken back without them, a message would be poorer. */
    private val lately = HashMap<String, List<String>>()
    fun hidden(id: String) = lately[id].orEmpty()
    fun keepHidden(id: String, all: List<String>) { lately[id] = all }
    fun wasRead(id: String) { lately -= id }
    /** Those being sent now. */
    private val going = HashSet<String>()
    /** Something shared has to wait: the system is asked to wake us once there's a network. */
    var waits: () -> Unit = {}

    operator fun get(id: String) = all.firstOrNull { it.id == id }
    fun of(computer: String, chat: String) = all.filter { it.chat == chat && it.computer == computer }
    fun failed(computer: String, chat: String) = all.any { it.chat == chat && it.computer == computer && it.error != null }
    fun secrets(m: Unsent) = values[m.id].orEmpty()
    /** Not all of it is here any more, so it can't go as it is. */
    fun lostSecrets(m: Unsent) = m.secrets > secrets(m).size
    fun lostFiles(m: Unsent) = m.enclosed.any { !world.disk.enclosed(it.id).exists() }

    /** `kept`: the message is safe, so what it was made of may go. */
    fun send(m: Unsent, store: Store, secrets: List<String> = emptyList(), kept: () -> Unit = {}) {
        all = all + m
        if (secrets.isNotEmpty()) values[m.id] = secrets
        world.scope.launch { go(m, store, false, kept) }
    }

    /** The same one once more; it goes to the end, where the computer puts it too. `to`: what was shared goes elsewhere. */
    fun again(id: String, store: Store, to: SharePlace? = null): Unsent? {
        val was = this[id]?.takeIf { it.error != null && !lostSecrets(it) && !lostFiles(it) } ?: return null; val place = to ?: was.place
        val m = was.copy(error = null, at = System.currentTimeMillis(), place = place, chat = if (to == null) was.chat else to.chat.orEmpty())
        all = all.filter { it.id != id } + m
        world.scope.launch { go(m, store, true) {} }
        return m
    }

    // What was shared

    /** How a try ended. */
    sealed interface End { data object Sent : End; class Later(val why: RelayError) : End; class Refused(val why: String) : End }
    suspend fun share(m: Unsent, store: Store): End { all = all + m; return go(m, store, false) {} }
    /** What still waits for this computer goes. */
    suspend fun resume(store: Store) { for (m in all.filter { it.place != null && it.error == null && it.computer == store.computer.id }) if (m.id !in going && this[m.id] != null) {
        val e = store.hears(m.place!!)
        if (world.consent.has(e)) go(m, store, true) {} else refuse(m, ConsentWords.no(e), store) // taken back since; "Send again" asks
    } }
    val waiting get() = all.any { it.place != null && it.error == null }

    private suspend fun go(m: Unsent, store: Store, again: Boolean, kept: () -> Unit): End {
        going += m.id
        try {
            val safe = withContext(world.writing) { world.disk.keep(m) }
            if (safe) kept()
            store.holding { post(m, store) }
            if (!safe) kept()
            secrets(m).let { if (it.isNotEmpty()) lately[m.id] = it }
            got(m.id)
            store.opened(m.chat)?.taken(m)
            // It had got there the first time, and what's here of the chat doesn't have it: nothing more will come of it
            if (again) world.scope.launch { delay(2_000); store.opened(m.chat)?.missed(m) }
            return End.Sent
        } catch (e: IOException) { return failed(m, e, store) } catch (e: CancellationException) {
            currentCoroutineContext().ensureActive()
            return failed(m, RelayError.Lost(), store) // the computer was tied anew meanwhile, and its old connection ended
        } finally { going -= m.id }
    }

    private suspend fun post(m: Unsent, store: Store) {
        val body = JsonObject(buildJsonObject {
            put("text", m.text); put("client_id", m.id)
            if (m.question != null) put(if (m.tapped) "answers" else "shown", m.question)
        } + store.enclosed(m.enclosed, secrets(m)))
        val wait = Store.patience(m.enclosed); val to = m.place
        if (to?.kind == SharePlace.Kind.NewTopic) { store.call("POST", "/api/topics", body, wait); return }
        if (m.chat.isNotEmpty()) try { store.call("POST", "/api/chats/${m.chat}/messages", body, wait); return } catch (e: ServerError) {
            // The project's chat was deleted; the project may be there, and gets a new one
            if (to == null || to.kind == SharePlace.Kind.Topic || e.status != 404) throw e
        }
        store.call("POST", "/api/chats", JsonObject(body + ("project" to JsonPrimitive(if (to?.kind == SharePlace.Kind.General) "*planning" else to?.project.orEmpty()))), wait)
    }

    private suspend fun failed(m: Unsent, e: IOException, store: Store): End {
        if (this[m.id] == null) return End.Sent // only the answer was lost: the chat has it
        if (m.place != null && e is RelayError && e.passes) { waits(); return End.Later(e) }
        return refuse(m, e.shown, store)
    }
    private suspend fun refuse(m: Unsent, why: String, store: Store): End {
        val now = m.copy(error = why)
        all = all.map { if (it.id == m.id) now else it }
        store.opened(m.chat)?.notSent(now)
        withContext(world.writing) { world.disk.keep(now) }
        return End.Refused(why)
    }

    /** The computer has it, or it isn't wanted any more. */
    fun got(id: String) = drop { it.id == id }
    /** It goes back to where it was written, with what's attached. */
    fun back(id: String) = drop(false) { it.id == id }
    fun forget(computer: String, chat: String? = null) = drop { it.computer == computer && (chat == null || it.chat == chat) }
    private fun drop(all: Boolean = true, which: (Unsent) -> Boolean) {
        val gone = this.all.filter(which).ifEmpty { return }
        this.all = this.all - gone.toSet()
        gone.forEach { values.remove(it.id) }
        world.scope.launch(world.writing) { gone.forEach { world.disk.dropUnsent(it.id); if (all) world.disk.dropEnclosed(it.enclosed) } }
    }
}

/** What's typed and not sent. `tried`: it was sent from a page that makes a chat, under this `client_id`; the same words go under it again, so that a chat whose making only the computer heard of isn't made twice. */
@Serializable data class Draft(val text: String = "", val tried: String? = null, val enclosed: List<Enclosure> = emptyList(), /** The model picked for a chat that isn't there yet. */ val pick: ModelPick? = null)

/** The drafts on the disk, at every change: not when the app is left, which Android may not let it know of. */
class Drafts(private val world: World) {
    private val changed = LinkedHashMap<Pair<String, String>, Draft>()
    private var writing = false

    suspend fun of(computer: String, box: String): Draft = changed[computer to box] ?: withContext(world.writing) { world.disk.draft(computer, box) } ?: Draft()

    fun keep(computer: String, box: String, d: Draft) {
        changed[computer to box] = d
        if (writing) return
        writing = true
        world.scope.launch {
            // However fast one types, only the latest is written
            while (changed.isNotEmpty()) {
                val now = changed.toMap()
                withContext(world.writing) { for ((k, v) in now) world.disk.keepDraft(k.first, k.second, v) }
                for ((k, v) in now) changed.remove(k, v)
            }
            writing = false
        }
    }
}
