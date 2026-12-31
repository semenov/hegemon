package ai.semenov.hegemon

import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject
import java.time.Instant

// What the main screen and the settings ask of the computer. Nothing is changed here before it's done there: the change comes with the list, half a
// second later, and the computer's own changes are counted on what it last sent.

/** A name in a path. */
fun encoded(s: String) = buildString { for (b in s.toByteArray()) { val c = (b.toInt() and 0xFF).toChar(); if (c in 'a'..'z' || c in 'A'..'Z' || c in '0'..'9' || c in "-_.~") append(c) else append("%%%02X".format(c.code)) } }

private fun project(name: String) = "/api/projects/" + encoded(name)
private suspend fun Store.projectCall(method: String, path: String, body: JsonObject? = null, timeout: Long = 20_000) { call(method, path, body, timeout); loadProjects() }

fun Store.pin(e: Entry, on: Boolean) = act { projectCall("POST", (e.chat?.let { "/api/chats/${it.id}" } ?: project(e.name)) + "/pin", buildJsonObject { put("pinned", on) }) }
fun Store.archive(e: Entry, on: Boolean) = act { projectCall("POST", (e.chat?.let { "/api/chats/${it.id}" } ?: project(e.name)) + "/archive", buildJsonObject { put("archived", on) }) }
fun Store.renameProject(name: String, to: String) = act { projectCall("POST", project(name) + "/rename", buildJsonObject { put("name", to) }, 40_000) }
fun Store.deleteProject(name: String) = act { val chat = projects?.firstOrNull { it.name == name }?.chat; projectCall("DELETE", project(name), timeout = 60_000); chat?.let(::forgetUnsent) }
fun Store.describe(name: String): Job = act { if (consent.ask(Engine.Claude)) projectCall("POST", project(name) + "/describe", timeout = 150_000) } // Claude writes it
suspend fun Store.folder(name: String): FolderInfo? = try { call("GET", project(name) + "/folder", timeout = 30_000).read(FolderInfo.serializer()) } catch (_: RelayError) { null } catch (_: ServerError) { null }

fun Store.retitle(topic: String, to: String) = act { call("PATCH", "/api/chats/$topic", buildJsonObject { put("title", to.trim()) }) }
fun Store.deleteTopic(id: String) = act { call("DELETE", "/api/chats/$id?trash=1", timeout = 60_000); forgetUnsent(id) }
/** The old ones too, by the title and by what was said. Null if it couldn't be asked. */
suspend fun Store.findTopics(q: String): List<ChatRow>? = try { call("GET", "/api/topics?q=" + encoded(q)).readRows(ChatRow.serializer()) } catch (_: RelayError) { null } catch (_: ServerError) { null }

suspend fun Store.devices(): DeviceList? = call("GET", "/api/devices").read(DeviceList.serializer())
fun Store.renameDevice(id: String, to: String) = act { call("PATCH", "/api/devices/$id", buildJsonObject { put("name", to) }) }
fun Store.removeDevice(id: String) = act { call("DELETE", "/api/devices/$id") }

/** What new chats start on. */
fun Store.setStart(p: ModelPick) = act { call("PATCH", "/api/settings", buildJsonObject { put("model", p.model); put("effort", p.effort) }) }

/** Asks all the agents anew: what came of it is in the list. */
suspend fun Store.lookForAgents() { try { call("POST", "/api/agents", timeout = 60_000) } catch (_: RelayError) {} catch (_: ServerError) {} }
/** How much of its limits an agent's tasks may use. The other agents' stay as another device may have set them. */
fun Store.setPace(e: Engine, p: TaskPace) = act { call("PATCH", "/api/settings", buildJsonObject { putJsonObject("pace") { putJsonObject(e.tag) { put("even", p.even); put("cap", p.ceiling ?: 0) } } }) }

/** A code of this computer for one more device, and whether somebody has come by it. It lives as long as its page, also while the phone is turned. */
class AddingDevice(private val store: Store) {
    var code by mutableStateOf<NewCode?>(null); private set
    var error by mutableStateOf<String?>(null); private set
    /** Who came. */
    var added by mutableStateOf<String?>(null); private set
    private var known: Set<String>? = null
    private var until = 0L
    private var job: Job? = null

    /** Seconds the code still works. */
    val left get() = maxOf(0, until - SystemClock.elapsedRealtime()) / 1000

    init { make() }

    fun make() {
        val old = code?.id
        code = null; error = null
        job?.cancel()
        job = store.act {
            try {
                if (old != null) drop(old)
                if (known == null) known = devices()?.devices?.mapTo(HashSet()) { it.id }
                val c = call("POST", "/api/pairing").read(NewCode.serializer()) ?: throw RelayError.Protocol("no code")
                // By the phone's clock only if that's possible: one that's wrong doesn't make the code wrong
                val by = instant(c.until).toEpochMilli() - System.currentTimeMillis()
                until = SystemClock.elapsedRealtime() + if (by in 1..life) by else life
                code = c
            } catch (e: RelayError) { error = e.shown; return@act } catch (e: ServerError) { error = e.shown; return@act }
            while (added == null) {
                delay(2_000)
                try { devices()?.devices?.find { it.id !in known.orEmpty() }?.let { added = it.name } } catch (_: RelayError) {} catch (_: ServerError) {}
            }
        }
    }

    /** A code nobody looks at any more shouldn't work. */
    fun end() {
        job?.cancel()
        val id = code?.id.takeIf { added == null } ?: return
        store.act { drop(id) }
    }

    private suspend fun Store.drop(id: String) { try { call("DELETE", "/api/pairing/$id") } catch (_: RelayError) {} catch (_: ServerError) {} }

    private companion object { const val life = 10 * 60_000L }
}

/** Sends the letter that signs the computer in; null signs it out. */
suspend fun Store.account(mail: String?) { call(if (mail != null) "POST" else "DELETE", "/api/account", mail?.let { buildJsonObject { put("mail", it); put("lang", if (Language.russian) "ru" else "en") } }, 40_000) }
/** Asked anew of Hegemon's server: what the computer remembers may be an hour old. */
suspend fun Store.freshAccount(): DeviceList.Account? = call("GET", "/api/account", timeout = 40_000).read(DeviceList.Account.serializer())
/** Deletes the email from Hegemon's server, with all its computers. */
suspend fun Store.eraseAccount(mail: String) { call("POST", "/api/account/erase", buildJsonObject { put("mail", mail) }, 40_000) }
