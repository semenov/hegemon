package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.IOException
import java.text.Normalizer
import java.util.Date
import java.util.UUID

// The secrets kept on the computer, and those on cards in a chat (Secrets.swift, SecretCards.swift; docs/secrets-push.md, docs/android-secrets.md). The list
// is names; a value comes one at a time, once the owner has shown they're here, and lives in what shows it: never on the disk, in the log or a notification.

/** One that goes with a message; `shared`: for all projects. Its `toString` is no value: it may get into an error's words. */
class Hidden(val value: String, val shared: Boolean = false) { override fun toString() = "a secret" }

@Immutable @Serializable data class SecretRow(
    val id: String, /** As the agents call it; null till one has named it. */ val name: String? = null, /** For all projects. */ val shared: Boolean = false,
    /** Whose it is, as its chat has it; null with `title` alone: that folder is no project any more. */ val project: String? = null, val title: String? = null,
    /** Unix ms. */ val created: Double = 0.0,
) { val added get() = Language.date("dMMMM", Date(created.toLong())).let { tr("added $it", "добавлено $it") } }

/** What a person calls a secret, as an agent can: it's a variable in a command's environment. */
object SecretName {
    private val cyrillic = HashMap<Char, String>().apply {
        "абвгдеёжзийклмнопрстуфхцчшщыэюяіїєґўј".zip("ABVGDEEZZIJKLMNOPRSTUFHCCSSYEUAIIEGUJ").forEach { (c, l) -> put(c, "$l") } // as iOS has them, without the marks
        put('ъ', ""); put('ь', ""); put('ß', "SS"); put('æ', "AE"); put('œ', "OE"); put('ø', "O"); put('ł', "L"); put('đ', "D"); put('ı', "I")
    }
    /** "" for nothing that can be a name. What has letters, but none we know in Latin (Japanese, Korean), gets a name all the same, always the same one. */
    fun of(typed: String): String {
        val out = StringBuilder()
        for (c in typed.lowercase().flatMap { c -> cyrillic[c]?.toList() ?: Normalizer.normalize("$c", Normalizer.Form.NFD).filter { Character.getType(it) != Character.NON_SPACING_MARK.toInt() }.uppercase().toList() }) {
            if (c in 'A'..'Z' || c in '0'..'9') out.append(c) else if (c != '\'' && out.isNotEmpty() && out.last() != '_') out.append('_')
        }
        if (out.firstOrNull()?.isDigit() == true) out.insert(0, '_')
        val name = out.take(64).trimEnd('_').toString()
        return if (name.isEmpty() && typed.any { it.isLetter() }) "SECRET_" + Crypto.sha(typed.trim().toByteArray()).take(2).joinToString("") { "%02X".format(it) } else name
    }
}

/** A secret on a card (backend/secret_cards.go): one the agent gives, or one it asks for. */
@Immutable @Serializable data class SecretOnCard(
    /** give or ask */ val kind: String = "", val name: String = "", /** give: a file on the computer. */ val path: String? = null, val size: Long? = null,
    /** ask: the agent proposes it for all projects. */ val shared: Boolean = false, /** ask: given. */ val state: String? = null,
) {
    val asks get() = kind == "ask"
    val isFile get() = path != null
    val known get() = name.isNotEmpty() && (kind == "give" || kind == "ask")
    companion object { fun of(e: JsonElement?): SecretOnCard? = (e as? JsonObject)?.read(serializer())?.takeIf { it.known } }
}
val Item.secretCard: SecretOnCard? get() = if (kind == "notice") SecretOnCard.of((input as? JsonObject)?.get("secret")) else null

/** What a card holds. */
sealed interface Held { class Words(val value: String) : Held; class File(val name: String, val data: ByteArray) : Held }

/** The last part of a file's name, whatever came: it's a name on this device too. */
fun fileName(name: String) = name.replace('\\', '/').trimEnd('/').substringAfterLast('/').replace('\u0000', '-').takeLast(120).let { if (it.isEmpty() || it == "." || it == "..") "file" else it }

val Store.keepsSecrets get() = server?.can("secrets") == true
suspend fun Store.secrets(): List<SecretRow> = (call("GET", "/api/secrets") as? JsonObject)?.get("secrets").readRows(SecretRow.serializer())
suspend fun Store.secretValue(id: String): String = (call("GET", "/api/secrets/" + encoded(id)) as? JsonObject)?.text("value") ?: throw RelayError.Protocol("no value")
/** `project` "": for all of them. */
suspend fun Store.addSecret(value: String, name: String, project: String) { call("POST", "/api/secrets", buildJsonObject { put("value", value); put("name", name); put("project", project) }) }
suspend fun Store.changeSecret(id: String, name: String? = null, project: String? = null) { call("PATCH", "/api/secrets/" + encoded(id), buildJsonObject { if (name != null) put("name", name); if (project != null) put("project", project) }) }
suspend fun Store.deleteSecret(id: String) { call("DELETE", "/api/secrets/" + encoded(id)) }
/** What the card of that item holds. */
suspend fun Store.given(chat: String, item: String): Held {
    val r = call("GET", "/api/chats/$chat/secret?item=" + encoded(item), timeout = 60_000) as? JsonObject
    r?.bytes("data")?.let { return Held.File(fileName(r.text("name").orEmpty()), it) }
    return Held.Words(r?.text("value") ?: throw RelayError.Protocol("no value"))
}

/** The screen "Secrets": its parts, the first of them with the page's own. */
class SecretGroup(val title: String, val rows: List<SecretRow>) {
    companion object {
        /** `project`: a chat's project or topic; null: from the settings or the chat over all projects. */
        fun of(all: List<SecretRow>, project: String?): List<SecretGroup> {
            val shared = SecretGroup(tr("For all projects", "Для всех проектов"), all.filter { it.shared }); val own = all.filter { !it.shared }
            if (project != null) return listOf(SecretGroup(if (project.startsWith("topic/")) tr("This topic", "Эта тема") else tr("This project", "Этот проект"), own.filter { it.project == project }), shared)
            return listOf(shared) + own.groupBy { it.project ?: ("/" + it.title.orEmpty()) }.map { (k, rows) -> SecretGroup(rows[0].title ?: k, rows) }.sortedBy { it.title.lowercase() }
        }
    }
}

/**
 * A key on its way to the agent that asked for it, the same one on its card in the chat, in the inbox and on the task's page. Here, in memory, till the computer
 * has it: a phone that's turned or a card that's scrolled away loses nothing, and what may have arrived goes again under the same ID.
 */
class KeyGift(private val store: Store, /** Of the inbox. */ val entry: String, shared: Boolean) {
    var value by mutableStateOf("")
    var shared by mutableStateOf(shared)
    var going by mutableStateOf(false); private set
    var done by mutableStateOf(false); private set
    var error by mutableStateOf<String?>(null)
    private var tried: Pair<String, String>? = null

    /** `hears`: whose consent it needs. `began`: it's on its way, or (false) didn't get there after all. */
    fun give(hears: Engine, everywhere: Boolean, began: (Boolean) -> Unit = {}) {
        if (value.isBlank() || going) return
        store.agreed(hears) {
            if (value.isBlank() || going) return@agreed
            val v = value.trim(); val all = shared || everywhere
            // Another key after a failure is another try
            val id = tried?.takeIf { it.first == "$all $v" }?.second ?: UUID.randomUUID().toString().also { tried = "$all $v" to it }
            going = true; error = null; store.closedHere += entry; began(true)
            store.act {
                try {
                    holding { call("POST", "/api/secrets/given", buildJsonObject { put("entry", entry); put("value", v); put("shared", all); put("client_id", id) }, 40_000) }
                    done = true; value = ""; tried = null
                } catch (e: IOException) { error = e.shown; closedHere -= entry; began(false) } finally { going = false }
            }
        }
    }
}
