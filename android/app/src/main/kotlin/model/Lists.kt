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
import kotlinx.serialization.json.intOrNull
import java.time.Instant
import java.time.OffsetDateTime
import java.time.format.DateTimeParseException

/** A chat's row in the list. More of its fields are in docs/protocol.md, Chat; they come here when something shows them. */
@Serializable data class ChatRow(
    val id: String, val project: String = "", val title: String = "", val updated: String? = null, val status: String = "idle", val engine: String? = null,
    val activity: String? = null, @SerialName("activity_ru") val activityRu: String? = null, val preview: String? = null,
    val waiting: Boolean = false, val unread: Boolean = false, val archived: Boolean = false, val pinned: Boolean = false, @SerialName("need_you") val needYou: Int = 0,
    val todos: Int = 0, val background: Int = 0, @SerialName("topic_of") val topicOf: String? = null,
) {
    /** A status that isn't known is busy too. */
    val busy get() = status != "idle"
    val doing get() = if (Language.russian) activityRu ?: activity else activity
    /** The chat over all the projects. */
    val general get() = project.isEmpty()
    val topic get() = project.startsWith("topic/")
    val name get() = if (general) General.name else if (topic) ServerText.message(title) /* "New topic" */ else project
    val at: Instant get() = updated?.let(::instant) ?: Instant.MIN

    /** The chat's own turn, not a task's: the computer calls a chat with a running task "working" on its title. */
    fun atWork(tasks: List<TaskRow>) = busy && !(status == "working" && activity != null && tasks.any { t -> activity == t.title || t.title == null && (t.text.isEmpty() || activity.startsWith(t.text.take(20))) })
}

/** What the chat over all the projects is called: the one place. */
object General {
    val name get() = tr("General chat", "Общий чат")
    val over get() = tr("About all projects", "Про все проекты")
    val about get() = tr("What’s going on and what waits for you, work for any project, a new idea", "Что идёт и что ждёт вас, дело для любого проекта, новая идея")
}

/** A task's row in the list, what's needed to count and name them. */
@Serializable data class TaskRow(val id: String, val chat: String = "", val project: String = "", val stage: String = "running", val key: String? = null, val title: String? = null, val text: String = "",
    val running: Boolean = false, val room: String? = null, val done: Double? = null) {
    val name get() = title?.ifEmpty { null } ?: text.lineSequence().firstOrNull { it.isNotBlank() }?.trim().orEmpty()
    /** An agent is at it. */
    val going get() = stage == "running" || stage == "waiting" && running
}

/** What waits for the person, or is told to them (Inbox.swift). */
@Serializable data class InboxEntry(val id: String, val kind: String = "", val need: String = "decide", val at: Double = 0.0, val chat: String = "", val project: String = "", @SerialName("project_ru") val projectRu: String? = null,
    val task: String? = null, val failed: Boolean = false, val question: String = "", @SerialName("question_ru") val questionRu: String? = null, val command: String? = null, val closed: Double? = null) {
    val asks get() = if (Language.russian) questionRu?.ifEmpty { null } ?: question else question
    val place get() = if (project.isEmpty()) General.name else if (Language.russian) projectRu?.ifEmpty { null } ?: project else project
    val waits get() = need != "know" && closed == null
    /** What's needed, in two words. */
    val needs get() = when (need) {
        "allow" -> tr("Allow or not", "Нужно разрешение")
        "do" -> tr("To do by hand", "Нужно сделать вам")
        "know" -> tr("To know", "Просто знать")
        else -> if (failed) tr("Didn't go through", "Не получилось") else tr("To decide", "Нужно решение")
    }
}

/** The latest thing that happened. */
@Serializable data class FeedRow(val at: Double = 0.0, val kind: String = "", val project: String = "", val title: String? = null) {
    val name get() = if (kind == "project") project else title.orEmpty()
}

/** What a new chat starts on. */
@Serializable data class StartsOn(val model: String = "", val engine: String? = null, val effort: String? = null, /** What's wrong with the settings' choice. */ val why: String? = null)
/** Kept on the computer, the same for every device. `model` "": nothing was chosen. */
@Serializable data class ServerSettings(val model: String = "", val effort: String? = null)

@Serializable data class Project(
    val name: String, val description: String? = null, val modified: String? = null, @SerialName("last_chat") val lastChat: String? = null,
    val chat: String? = null, val archived: Boolean = false, val pinned: Boolean = false, val connected: String? = null,
    /** Where it lies: only of one connected from elsewhere. */ val path: String? = null, /** What's wrong with its folder. */ val folder: String? = null,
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

    // Read here, off the main thread: a new list is only made there
    val inbox: List<InboxEntry> = (rest["inbox"] as? JsonObject)?.get("open").readRows(InboxEntry.serializer())
    val waiting = inbox.filter { it.waits }
    val latest = rest["feed"]?.read(FeedRow.serializer())
    val start = rest["start"]?.read(StartsOn.serializer())
    val settings = rest["settings"]?.read(ServerSettings.serializer())
    val switched = rest["switched"]?.read(Switched.serializer()) ?: Switched()
    val olderTopics = (rest["older_topics"] as? JsonPrimitive)?.intOrNull ?: 0
    val agents = Agent.all(rest)
    val general = chats.rows.find { it.general }

    fun row(id: String) = chats.rows.find { it.id == id } ?: topics.rows.find { it.id == id }

    /** As one message, for the disk, or to compare two. */
    val json get() = JsonObject(rest + mapOf("chats" to chats.json, "topics" to topics.json, "tasks" to tasks.json))

    /** What waits in the inbox, by its IDs; null from a computer that says nothing of it. */
    val waits: Set<String>? = (rest["inbox"] as? JsonObject)?.list("open")?.mapNotNullTo(HashSet()) { (it as? JsonObject)?.text("id") }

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
