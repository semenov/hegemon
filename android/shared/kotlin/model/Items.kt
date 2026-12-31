package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.Transient
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import java.time.DateTimeException
import java.time.OffsetDateTime
import java.util.UUID

// What a chat is made of, as the computer sends it (docs/protocol.md, Types). Only the fields something here shows; an unknown one is passed over.
// Compose skips what gets an equal value, hence @Immutable: these never change, a change is another one in their place.

/** One thing in a conversation. */
@Immutable @Serializable data class Item(
    val id: String, val kind: String, val text: String? = null, val state: String? = null, val ts: String? = null,
    val images: List<String>? = null, val files: List<FileRef>? = null, val secrets: List<String>? = null,
    val role: String? = null, val from: String? = null, val by: Author? = null, val news: List<NewsLine>? = null, val re: String? = null,
    val tool: String? = null, @SerialName("tool_id") val toolId: String? = null, val input: JsonElement? = null, @SerialName("input_raw") val inputRaw: String? = null,
    val title: String? = null, @SerialName("title_ru") val titleRu: String? = null, val result: String? = null, val pictures: Int = 0, val bg: Background? = null,
    val parent: String? = null, val fold: String? = null,
    @SerialName("request_id") val requestId: String? = null, val answer: String? = null,
    @SerialName("duration_ms") val durationMs: Long? = null, @SerialName("cost_usd") val costUsd: Double? = null, val turns: Int? = null,
    val error: String? = null, val signin: String? = null, val until: Double? = null, val about: String? = null,
    /** A limit broke the answer off; the chat goes on by itself at `goesOn`, in unix seconds. */ val limit: Boolean = false, @SerialName("goes_on") val goesOn: Double? = null,
    /** The server's end broke the answer off; a tap has it go on. */ val cut: Boolean = false,
    /** The agent hasn't read it, and the computer can take it back. */ val takeable: Boolean = false,
    val summary: String? = null, val auto: Boolean = false, val chat: String? = null, val todo: Todo? = null,
    val question: String? = null, val replies: List<String>? = null, val tail: String? = null, val settled: String? = null,
) {
    /** When, in unix ms; null for none (0001-01-01). */
    @Transient val at: Long? = ts?.let(::moment)

    /** A task's question to this chat. */
    val asksChat get() = kind == "user" && role == "question"
    val isNews get() = kind == "user" && role == "news"
    /** What the app says to an agent by itself, to have it go on. */
    val isNudge get() = kind == "user" && role == "nudge"
    /** Whatever isn't the person's: another agent's words, a program's. A role from after this app too. */
    val isLetter get() = kind == "user" && role != null && role != "user" && !isNews && !isNudge
    val quiet get() = kind == "turn" && state == "quiet"
    /** It waits for a yes or an answer; one the agent no longer waits over holds till it's decided. */
    val asksNow get() = state == "pending" || state == "held"
    /** Of a kind from after this app, or one it couldn't read. A new kind comes here with its look in `Feed`. */
    val isUnknown get() = kind !in known
    /** The computer knows it by its `id`. */
    val hasId get() = !id.startsWith(NO_ID)
    /** The tool's own JSON, also while it's being written. */
    val given: JsonObject? get() = input as? JsonObject ?: PartialJson.read(inputRaw)

    companion object {
        private val known = setOf("user", "text", "thinking", "tool", "ask", "notice", "turn", "compact", "fresh", "task")
        private const val NO_ID = "unreadable-"

        /** An item, whatever came: of one that can't be read, what can be. */
        fun read(e: JsonElement): Item {
            try { return wire.decodeFromJsonElement(serializer(), e) } catch (_: IllegalArgumentException) {}
            val o = e as? JsonObject
            fun text(k: String) = (o?.get(k) as? JsonPrimitive)?.takeIf { it.isString }?.contentOrNull
            val quiet = text("kind") == "turn" && text("state") == "quiet"
            return Item(text("id") ?: (NO_ID + UUID.randomUUID()), if (quiet) "turn" else "unreadable", text("text"), if (quiet) "quiet" else null, text("ts"),
                parent = text("parent"), fold = text("fold"))
        }
    }
}

fun moment(s: String): Long? = try { OffsetDateTime.parse(s).toInstant().toEpochMilli().takeIf { it > 0 } } catch (_: DateTimeException) { null }

@Immutable @Serializable data class FileRef(val name: String, val size: Long = 0)

/** What a tool left running: running, then completed, failed, killed (the agent stopped it) or stopped (the agent itself went away). */
@Immutable @Serializable data class Background(val task: String = "", val status: String = "", val type: String? = null, val summary: String? = null, val tokens: Int? = null, val steps: Int? = null) {
    val running get() = status == "running"
    /** From the summary, "… completed (exit code 0)". */
    val exitCode get() = summary?.substringAfter("exit code ", "")?.takeWhile { it.isDigit() || it == '-' }?.toIntOrNull()
    val failed get() = status == "failed" || (exitCode ?: 0) != 0
}

/** One of what runs in the background now, from the chat's state. */
@Immutable @Serializable data class BgTask(val task: String = "", val type: String = "", val description: String? = null, val start: Double? = null, val last: String? = null, /** Of a task's long command: what it does once that's over. */ val then: String? = null) {
    val name get() = description?.ifEmpty { null } ?: if (type == "agent") tr("Agent", "Агент") else tr("Command", "Команда")
}

/** One task's part of the news. */
@Immutable @Serializable data class NewsLine(val what: String, val key: String? = null, val title: String? = null, val project: String? = null, val how: String? = null, val text: String? = null)

/** Who wrote it; the server tells it, never the text itself. */
@Immutable @Serializable data class Author(val kind: String, val name: String? = null, val engine: String? = null, val key: String? = null) {
    /** "You", "Claude", "hegemon project chat"; `here`: the project whose page it is, not to be named again. */
    fun words(here: String? = null): String {
        val there = name?.takeIf { it.isNotEmpty() && it != here }
        val agent = (Engine.of(engine) ?: Engine.Claude).title
        return when (kind) {
            "user" -> tr("You", "Вы")
            "agent" -> tr("$agent in the task", "$agent в задаче")
            "topic" -> agent
            "chat" -> there?.let { tr("$it project chat", "Чат проекта $it") } ?: tr("Project chat", "Чат проекта")
            "hq" -> tr("General chat", "Общий чат")
            "task" -> key?.let { tr("Task $it", "Задача $it") } ?: tr("Another task", "Другая задача")
            "project" -> there?.let { tr("Agent of $it", "Агент из $it") } ?: tr("Another project", "Другой проект")
            "program" -> there?.let { tr("Program $it", "Программа $it") } ?: tr("A program", "Программа")
            "app" -> "Lunokod"
            else -> tr("Author not known", "Автор неизвестен")
        }
    }
}

@Immutable @Serializable data class ChatState(
    val status: String = "idle", val activity: String? = null, @SerialName("activity_ru") val activityRu: String? = null, @SerialName("turn_start") val turnStart: String? = null,
    val compacting: Boolean = false, val own: Boolean = false, val background: List<BgTask> = emptyList(),
) {
    val busy get() = status != "idle"
    /** It's at work for the person: only then the chat's end says so, and the chat goes along. */
    val works get() = busy && !own
    val words get() = activity?.ifEmpty { null }?.let { ServerText.own(it, activityRu) }
    @Transient val turnAt: Long? = turnStart?.let(::moment)
}

/** A question the person hasn't answered; `id` is the item that ends with it. */
@Immutable @Serializable data class OpenQuestion(val id: String, val text: String = "", val replies: List<String> = emptyList(), val pictures: List<QuestionPicture> = emptyList())

@Immutable @Serializable data class ChatMeta(
    val id: String = "", val project: String = "", val title: String = "", val engine: String? = null, val model: String? = null, @SerialName("model_id") val modelId: String? = null, val effort: String? = null,
    val questions: List<OpenQuestion> = emptyList(), val holds: Boolean = false, @SerialName("context_tokens") val contextTokens: Int? = null,
    /** The project's queue of tasks, and its own rules for them. */ val auto: Queue? = null, @SerialName("task_rules") val taskRules: String = "",
) {
    val agent get() = (Engine.of(engine) ?: Engine.Claude)
    /** The chat over all the projects. */
    val general get() = project.isEmpty()
    val name get() = if (general) tr("General chat", "Общий чат") else if (project.startsWith("topic/")) ServerText.message(title) else project
}

/** An object that's still being written: what has come of it, with what's open closed. */
object PartialJson {
    fun read(raw: String?): JsonObject? {
        if (raw.isNullOrEmpty()) return null
        parse(raw)?.let { return it }
        val stack = ArrayDeque<Char>()
        var inString = false; var escaped = false
        for (c in raw) {
            if (inString) { if (escaped) escaped = false else if (c == '\\') escaped = true else if (c == '"') inString = false; continue }
            when (c) { '"' -> inString = true; '{' -> stack.addLast('}'); '[' -> stack.addLast(']'); '}', ']' -> stack.removeLastOrNull() }
        }
        var s = raw
        if (escaped) s = s.dropLast(1)
        if (inString) s = s.replace(Regex("\\\\u[0-9a-fA-F]{0,3}$"), "") + '"' // a letter cut in its middle
        val t = s.trimEnd()
        if (t.endsWith(',')) s = t.dropLast(1) else if (t.endsWith(':')) s = "$t null"
        return parse(s + stack.reversed().joinToString(""))
    }
    private fun parse(s: String) = try { wire.parseToJsonElement(s) as? JsonObject } catch (_: IllegalArgumentException) { null }
}

/** Of a tool's input: "" where there's no such text. */
fun JsonElement?.str(key: String) = ((this as? JsonObject)?.get(key) as? JsonPrimitive)?.takeIf { it.isString }?.content.orEmpty()
fun JsonElement?.yes(key: String) = ((this as? JsonObject)?.get(key) as? JsonPrimitive)?.contentOrNull == "true"
fun JsonElement?.all(key: String): List<JsonElement> = ((this as? JsonObject)?.get(key) as? JsonArray).orEmpty()
