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
    fun atWork(tasks: List<Todo>) = busy && !(status == "working" && activity != null && tasks.any { t -> activity == t.title || t.title == null && (t.text.isEmpty() || activity.startsWith(t.text.take(20))) })
}

/** What the chat over all the projects is called: the one place. */
object General {
    val name get() = tr("General chat", "Общий чат")
    val over get() = tr("About all projects", "Про все проекты")
    val about get() = tr("What’s going on and what waits for you, work for any project, a new idea", "Что идёт и что ждёт вас, дело для любого проекта, новая идея")
}

/** One thing that happened (Feed.swift). */
@Serializable data class FeedRow(val id: String = "", val at: Double = 0.0, val kind: String = "", val text: String? = null, val who: String? = null, val began: Boolean = false, val again: Boolean = false,
    val chat: String? = null, val project: String = "", val task: String? = null, val key: String? = null, val title: String? = null) {
    val name get() = if (kind == "project") project else title.orEmpty()
    /** Everyday things, beside those that ended or need the person. */
    val quiet get() = kind in setOf("added", "started", "answered", "reopened", "cancelled", "restored", "undone", "returned")

    fun what(waits: Boolean): String = when (kind) {
        "added" -> (Engine.of(text)?.let { tr("New task from ${it.title}", "Новая задача от ${it.title}") } ?: who?.let { tr("New task from “$it”", "Новая задача от «$it»") }
            ?: if (text == "hq") tr("New task from the general chat", "Новая задача из общего чата") else tr("New task", "Новая задача")) + if (began) tr(", begun at once", ", сразу в работе") else ""
        "started" -> if (again) tr("At work again", "Снова в работе") else tr("Begun", "Началась")
        "asked" -> if (waits) tr("Needs you", "Ждёт вас") else tr("Asked you", "Спросила вас")
        "failed" -> tr("Didn't go through", "Не получилось")
        "answered" -> tr("You answered", "Вы ответили")
        "done" -> tr("Done", "Готово")
        "reopened" -> tr("Taken up again", "Снова в работе")
        "cancelled" -> cancelled(who)
        "restored" -> tr("Returned to work", "Возвращена в работу")
        "undone", "returned" -> undoneWords(kind == "returned", tr("The agent", "Агент"), who == null)
        "project" -> tr("New project in Hegemon", "Новый проект в Hegemon")
        else -> ""
    }
    /** What was asked, answered or done. */
    val words: String? get() = text?.ifEmpty { null }?.let { when (kind) { "asked", "done", "cancelled" -> Markdown.plain(it); "failed" -> Markdown.plain(ServerText.show(it)); "answered" -> it; else -> null } }
}

/** What a new chat starts on. */
@Serializable data class StartsOn(val model: String = "", val engine: String? = null, val effort: String? = null, /** What's wrong with the settings' choice. */ val why: String? = null)
/** Kept on the computer, the same for every device. `model` "": nothing was chosen. */
@Serializable data class ServerSettings(val model: String = "", val effort: String? = null, /** How much of a subscription tasks may use, by agent. */ val pace: Map<String, TaskPace>? = null)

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
        val tasks = Rows(Todo.serializer(), true, emptyList())
    }
}

/** The list as the computer last sent it. It never changes itself: a change makes the next one. */
class ListState private constructor(val rev: Long, val chats: Rows<ChatRow>, val topics: Rows<ChatRow>, val tasks: Rows<Todo>, /** Everything else in it, by its key. */ val rest: Map<String, JsonElement>) {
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
    /** When something was last closed in it, as the computer says. */
    val closedAt: JsonElement? = (rest["inbox"] as? JsonObject)?.get("history")
    val latest = rest["feed"]?.read(FeedRow.serializer())
    val start = rest["start"]?.read(StartsOn.serializer())
    val settings = rest["settings"]?.read(ServerSettings.serializer())
    val switched = rest["switched"]?.read(Switched.serializer()) ?: Switched()
    /** What one can go over to at a limit; null from a computer that doesn't say. */
    val moves = (rest["moves"] as? JsonArray)?.readRows(Taker.serializer())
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
