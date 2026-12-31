package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.IOException
import java.time.Instant

/** A message written here that the computer hasn't said it has: on its way, or not sent (`error`). */
@Serializable data class Unsent(
    /** The `client_id`, the same however often it's sent: the computer takes it once. */ val id: String,
    val computer: String, val chat: String, val text: String, val at: Long,
    /** The question it was written under, or whose button it is (`tapped`), and that question's words when it was no longer in sight. */
    val question: String? = null, val tapped: Boolean = false, val re: String? = null, val error: String? = null,
) {
    val local get() = LOCAL + id
    val item get() = Item(local, "user", text, if (error == null) "sending" else "failed", Instant.ofEpochMilli(at).toString(), re = re, error = error)
}

/**
 * What was written and isn't there yet, of all the chats (Outbox.swift; docs/chat-ui.md, Not sent). On the disk before it's sent: Android ends an app
 * without a word. Nothing is sent again by itself: hours later the words may be out of date.
 */
class Outbox(private val world: World) {
    /** What was on its way when the app was ended may have got there: the chat says so when it comes. */
    var all by mutableStateOf(world.disk.unsent().sortedBy { it.at }.map { if (it.error == null) it.copy(error = tr("Not sent", "Не отправлено")) else it }); private set

    operator fun get(id: String) = all.firstOrNull { it.id == id }
    fun of(computer: String, chat: String) = all.filter { it.chat == chat && it.computer == computer }
    fun failed(computer: String, chat: String) = all.any { it.chat == chat && it.computer == computer && it.error != null }

    /** `kept`: the message is safe, so what it was made of may go. */
    fun send(m: Unsent, store: Store, kept: () -> Unit = {}) { all = all + m; deliver(m, store, false, kept) }

    /** The same one once more; it goes to the end, where the computer puts it too. */
    fun again(id: String, store: Store): Unsent? {
        val m = this[id]?.takeIf { it.error != null }?.copy(error = null, at = System.currentTimeMillis()) ?: return null
        all = all.filter { it.id != id } + m
        deliver(m, store, true) {}
        return m
    }

    private fun deliver(m: Unsent, store: Store, again: Boolean, kept: () -> Unit) { world.scope.launch {
        val safe = withContext(world.writing) { world.disk.keep(m) }
        if (safe) kept()
        try {
            store.call("POST", "/api/chats/${m.chat}/messages", buildJsonObject {
                put("text", m.text); put("client_id", m.id)
                if (m.question != null) put(if (m.tapped) "answers" else "shown", m.question)
            }, 40_000)
            if (!safe) kept()
            got(m.id)
            store.opened(m.chat)?.taken(m)
            // It had got there the first time, and what's here of the chat doesn't have it: nothing more will come of it
            if (again) { delay(2_000); store.opened(m.chat)?.missed(m) }
        } catch (e: IOException) { failed(m, e.shown, store) } catch (e: CancellationException) {
            currentCoroutineContext().ensureActive()
            failed(m, RelayError.Lost().text, store) // the computer was tied anew meanwhile, and its old connection ended
        }
    } }

    private suspend fun failed(m: Unsent, why: String, store: Store) {
        if (this[m.id] == null) return // only the answer was lost: the chat has it
        val now = m.copy(error = why)
        all = all.map { if (it.id == m.id) now else it }
        store.opened(m.chat)?.notSent(now)
        withContext(world.writing) { world.disk.keep(now) }
    }

    /** The computer has it, or it isn't wanted any more. */
    fun got(id: String) = drop { it.id == id }
    fun forget(computer: String, chat: String? = null) = drop { it.computer == computer && (chat == null || it.chat == chat) }
    private fun drop(which: (Unsent) -> Boolean) {
        val gone = all.filter(which).ifEmpty { return }
        all = all - gone.toSet()
        world.scope.launch(world.writing) { gone.forEach { world.disk.dropUnsent(it.id) } }
    }
}

/** What's typed and not sent. `tried`: it was sent from a page that makes a chat, under this `client_id`; the same words go under it again, so that a chat whose making only the computer heard of isn't made twice. */
@Serializable data class Draft(val text: String = "", val tried: String? = null)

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
