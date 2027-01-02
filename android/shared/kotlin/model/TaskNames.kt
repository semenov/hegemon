package app.lunokod

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject

/**
 * What the computer's tasks are called, by key (backend/task_names.go): in a text the title stands in place of the number, "◆ Dark icon". Those
 * told once are kept on the device, and only what's new is asked for; over them the list's, which has each change first.
 */
class TaskNames(val told: Map<String, String> = emptyMap(), /** Up to when, by the computer's clock. */ val at: Long = 0) {
    fun with(answer: JsonObject): TaskNames {
        val new = answer.obj("names")?.entries.orEmpty().mapNotNull { (k, v) -> (v as? JsonPrimitive)?.takeIf { it.isString }?.let { k to it.content } }
        return TaskNames(told + new, answer.long("at") ?: at)
    }
    fun without(key: String) = TaskNames(told - key, at)
    fun all(listed: List<Todo>): Map<String, String> = told + listed.mapNotNull { t -> t.key?.let { it to short(t.name) } }
    val json get() = buildJsonObject { put("at", at); putJsonObject("names") { for ((k, v) in told) put(k, v) } }

    companion object {
        /** As the server's: a title is a few words, whatever somebody has written there. */
        fun short(name: String): String { val s = name.trim().split(Regex("\\s+")).joinToString(" "); return if (s.length > 80) s.take(79).trimEnd { it.isHighSurrogate() } + "…" else s }
    }
}
