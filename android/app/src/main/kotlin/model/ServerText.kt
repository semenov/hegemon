package ai.semenov.hegemon

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import java.util.Collections

/**
 * The computer's own words (errors, notices, why the tasks stopped) come in English; `backend/russian.json`, which the server uses for its
 * notifications too, has them in Russian, "*" for what varies. What isn't there (the agent's words, a program's error) stays as it is.
 * As ServerText in Language.swift and russian.go: `backend/russian_test.go` has the cases for all three.
 */
object ServerText {
    private class Pattern(val parts: List<String>, val russian: List<String>)

    /** Where the table is read from, when the first text needs it. */
    lateinit var source: () -> String

    private val table by lazy {
        val all = Json.parseToJsonElement(source()).jsonObject.mapValues { it.value.jsonPrimitive.content }
        // The most said first: "Renamed to *, in *" before "Renamed to *".
        val patterns = all.filterKeys { '*' in it }.map { Pattern(it.key.split("*"), it.value.split("*")) }
            .sortedWith(compareByDescending<Pattern> { p -> p.parts.sumOf { it.length } }.thenByDescending { it.parts[0] })
        all.filterKeys { '*' !in it } to patterns
    }
    private val known = Collections.synchronizedMap(object : LinkedHashMap<String, String>(64, 0.75f, true) {
        override fun removeEldestEntry(eldest: Map.Entry<String, String>) = size > 500
    })

    fun show(s: String) = if (Language.russian) russian(s) else s

    /** One of the server's own texts, whatever the language. */
    fun knows(s: String) = s in table.first

    /** A message in the chat from the app itself ("Go on."): only a text known whole, since the user's and the agent's words come the same way. */
    fun message(s: String) = if (Language.russian) table.first[s] ?: s else s

    fun russian(s: String): String {
        table.first[s]?.let { return it }
        if (s.length >= 2000) return s
        return known[s] ?: (table.second.firstNotNullOfOrNull { matched(s, it) } ?: s).also { known[s] = it }
    }

    /** Each "*" is what stands there, put into Russian too if it's known. */
    private fun matched(s: String, p: Pattern): String? {
        if (!s.startsWith(p.parts[0])) return null
        var rest = s.substring(p.parts[0].length)
        val out = StringBuilder(p.russian[0])
        for (i in 1..<p.parts.size) {
            val part = p.parts[i]
            val end = if (i < p.parts.size - 1) rest.indexOf(part) else if (rest.endsWith(part)) rest.length - part.length else -1
            if (end <= 0) return null
            out.append(russian(rest.substring(0, end))).append(p.russian[i])
            rest = rest.substring(end + part.length)
        }
        return out.toString()
    }
}
