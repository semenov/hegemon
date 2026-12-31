package ai.semenov.hegemon

import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import java.time.Instant
import java.time.OffsetDateTime
import java.time.format.DateTimeParseException

/** A chat's row in the list. More of its fields are in docs/protocol.md, Chat; they come here when something shows them. */
@Serializable data class ChatRow(
    val id: String, val project: String = "", val title: String = "", val updated: String? = null, val status: String = "idle", val engine: String? = null,
    val activity: String? = null, @SerialName("activity_ru") val activityRu: String? = null, val preview: String? = null,
    val waiting: Boolean = false, val unread: Boolean = false, val archived: Boolean = false, val pinned: Boolean = false, @SerialName("need_you") val needYou: Int = 0,
) {
    /** A status that isn't known is busy too. */
    val busy get() = status != "idle"
    val doing get() = if (Language.russian) activityRu ?: activity else activity
}

/** A task's row in the list, only what's needed to count them. */
@Serializable data class TaskRow(val id: String, val chat: String = "", val project: String = "", val stage: String = "running")

@Serializable data class Project(
    val name: String, val description: String? = null, val modified: String? = null, @SerialName("last_chat") val lastChat: String? = null,
    val chat: String? = null, val archived: Boolean = false, val pinned: Boolean = false, val connected: String? = null,
) {
    /** When anything last happened there: its chat, or its files. */
    val active: Instant get() = listOfNotNull(modified, lastChat, connected).maxOfOrNull(::instant) ?: Instant.MIN
    /** "Empty project" is the computer's word, not an agent's. */
    val about get() = if (description == "Empty project") tr("Empty project", "Пустой проект") else description
}

/** An RFC 3339 time; one that can't be read is the oldest there is. */
fun instant(s: String): Instant = try { OffsetDateTime.parse(s).toInstant() } catch (_: DateTimeParseException) { Instant.MIN }

/**
 * A row as it came, and what the app could read of it. One that can't be read isn't shown but keeps its place here: the changes count the rows and
 * name places among them.
 */
class Sent<T>(val id: String?, val json: JsonElement, val row: T?)

/** The rows of one kind, and how they change (docs/protocol.md, The list). */
class Rows<T> private constructor(private val type: DeserializationStrategy<T>, private val withChat: Boolean, val all: List<Sent<T>>) {
    val rows: List<T> = all.mapNotNull { it.row }
    val json get() = JsonArray(all.map { it.json })

    private fun sent(e: JsonElement): Sent<T> {
        val o = e as? JsonObject
        val id = (o?.get("id") as? JsonPrimitive)?.contentOrNull
        return Sent(if (withChat && id != null) o.text("chat").orEmpty() + "/" + id else id, e, e.read(type))
    }

    fun whole(e: JsonElement?) = Rows(type, withChat, (e as? JsonArray)?.map(::sent).orEmpty())

    /** Null if the change doesn't fit: then the whole has to come again. */
    fun changed(change: JsonObject): Rows<T>? {
        val set = change.list("set").orEmpty().map { ((it as? JsonObject)?.int("at") ?: return null) to sent(it["row"] ?: return null) }
        val out = change.list("gone").orEmpty().mapNotNull { (it as? JsonPrimitive)?.contentOrNull }.toSet() + set.mapNotNull { it.second.id }
        val now = all.filterTo(ArrayList(all.size + set.size)) { it.id !in out }
        for ((at, row) in set) { if (at !in 0..now.size) return null; now.add(at, row) }
        return if (now.size == change.int("n")) Rows(type, withChat, now) else null
    }

    companion object {
        val chats = Rows(ChatRow.serializer(), false, emptyList())
        val tasks = Rows(TaskRow.serializer(), true, emptyList())
    }
}

/** The list as the computer last sent it. It never changes itself: a change makes the next one. */
class ListState private constructor(val rev: Long, val chats: Rows<ChatRow>, val topics: Rows<ChatRow>, val tasks: Rows<TaskRow>, /** Everything else in it, by its key. */ val rest: Map<String, JsonElement>) {
    /** After a `list+`; null if it doesn't follow this one or doesn't fit. */
    fun changed(m: JsonObject): ListState? {
        if (m.long("from") != rev) return null
        fun <T> Rows<T>.next(key: String) = when (val c = m[key]) { null -> this; is JsonObject -> changed(c); else -> null }
        return ListState(m.long("rev") ?: return null, chats.next("chats") ?: return null, topics.next("topics") ?: return null, tasks.next("tasks") ?: return null,
            // A null says that it's gone, no word that it's as it was
            (rest + m.filterKeys { it !in own }).filterValues { it !is JsonNull })
    }

    /** As one message, for the disk, or to compare two. */
    val json get() = JsonObject(rest + mapOf("chats" to chats.json, "topics" to topics.json, "tasks" to tasks.json))

    val attention: Attention get() {
        val live = chats.rows.filter { !it.archived } + topics.rows
        return Attention(live.count { it.waiting } + tasks.rows.count { it.stage == "needs_you" }, live.count { it.unread && !it.waiting }, live.count { it.busy && !it.waiting })
    }

    companion object {
        private val own = setOf("t", "from", "rev", "chats", "topics", "tasks")
        /** Null if there are no chats in it: then it's no list. */
        fun of(m: JsonObject): ListState? {
            if (m.list("chats") == null) return null
            return ListState(m.long("rev") ?: -1, Rows.chats.whole(m["chats"]), Rows.chats.whole(m["topics"]), Rows.tasks.whole(m["tasks"]), m.filter { (k, v) -> k !in own && v !is JsonNull })
        }
    }
}
