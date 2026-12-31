package ai.semenov.hegemon

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import java.util.Collections
import java.util.concurrent.ConcurrentHashMap

/** The languages the interface speaks, by their codes; `label` is its own word for itself. As Tongue in Phrase.swift. */
enum class Tongue(val code: String, val label: String) {
    English("en", "English"), Russian("ru", "Русский"), German("de", "Deutsch"), French("fr", "Français"), Spanish("es", "Español"),
    Portuguese("pt-BR", "Português (Brasil)"), Japanese("ja", "日本語"), Korean("ko", "한국어");

    /** "1 file" or "2 files": in French and Portuguese nothing at all is one too. */
    fun isOne(n: Double) = if (this == French || this == Portuguese) n < 2 else n == 1.0
    val decimalComma get() = this == Russian || this == German || this == French || this == Spanish || this == Portuguese

    companion object {
        /** Those whose words are here: English, Russian, and each with a file of them. */
        val ready by lazy { entries.filter { it == English || it == Russian || Wordbook.read("app-${it.code}.json") != null } }

        /** Of the languages one has picked ("de", "pt-BR"), in their order, the first that we speak. */
        fun first(languages: List<String>) = languages.firstNotNullOfOrNull { l -> ready.firstOrNull { it.code.substringBefore('-') == l.substringBefore('-') } } ?: English
    }
}

/** The name of the app as the translations say it, "{app}" there. The one place for them. */
const val APP_NAME = "Hegemon"

/**
 * The app's own texts in the languages that aren't in the code (docs/language.md): backend/words/app-<language>.json by the English text, one set of
 * files with the iPhone's app. Kotlin gives `tr` the text with everything already put in, so one with something in it is found by its shape.
 */
class Wordbook(private val tongue: Tongue, all: Map<String, String>) {
    private class Shape(val parts: List<String>, val said: String)

    private val said = HashMap<String, String>()
    /** The same English for two different things: by the Russian, which has two words for them. "Closed ‹Закрытые›" in the file. */
    private val apart = HashMap<String, HashMap<String, String>>()
    private val shapes: List<Shape>
    private val known = Collections.synchronizedMap(object : LinkedHashMap<String, String>(64, 0.75f, true) {
        override fun removeEldestEntry(eldest: Map.Entry<String, String>) = size > 1000
    })

    init {
        val shaped = ArrayList<Shape>()
        for ((k, v) in all) {
            val key = k.replace("{app}", APP_NAME); val value = v.replace("{app}", APP_NAME); val at = key.lastIndexOf(" ‹")
            if (key.endsWith("›") && at > 0) apart.getOrPut(key.take(at)) { HashMap() }[key.substring(at + 2, key.length - 1)] = value
            else if (hole.containsMatchIn(key)) shaped += Shape(key.split(hole), value)
            else said[key] = value
        }
        // The most said first: "{1} files in {2}" before "{1} files".
        shapes = shaped.sortedWith(compareByDescending<Shape> { p -> p.parts.sumOf { it.length } }.thenByDescending { it.parts[0] })
    }

    fun say(english: String, russian: String): String {
        val key = if ('\n' in english) flat(english) else english
        apart[key]?.get(russian)?.let { return it }
        said[key]?.let { return it }
        return known[key] ?: (shapes.firstNotNullOfOrNull { s -> cut(key, s.parts)?.let { fill(s.said, it, tongue) } } ?: english).also { known[key] = it }
    }

    companion object {
        private val hole = Regex("\\{\\d+\\}")
        private val filled = Regex("\\{(\\d+)(?:\\|([^|}]*)\\|([^|}]*))?\\}")
        private val kept = ConcurrentHashMap<Tongue, Wordbook>()

        /** Where the files are read from, null for one that isn't there. */
        var source: (String) -> String? = { null }
        fun read(name: String): Map<String, String>? = source(name)?.let { s -> Json.parseToJsonElement(s).jsonObject.mapValues { it.value.jsonPrimitive.content } }
        fun of(t: Tongue) = kept.getOrPut(t) { Wordbook(t, read("app-${t.code}.json").orEmpty()) }

        /** Lines of a long text as the files have them in their keys: without the empty ones and the indents. */
        fun flat(s: String) = s.lines().map { it.trim() }.filter { it.isNotEmpty() }.joinToString("\n")

        /** What stands between the parts of a text, if it's made of them. */
        fun cut(s: String, parts: List<String>): List<String>? {
            if (!s.startsWith(parts[0])) return null
            var at = parts[0].length
            return List(parts.size - 1) {
                val part = parts[it + 1]
                val end = if (it < parts.size - 2) s.indexOf(part, at) else if (s.endsWith(part)) s.length - part.length else -1
                if (end <= at) return null
                s.substring(at, end).also { at = end + part.length }
            }
        }

        /** "{2} von {1}": what's put in by its number; "{1|Datei|Dateien}": a word in its number, by what stands in {1}. */
        fun fill(said: String, parts: List<String>, t: Tongue) = filled.replace(said) { m ->
            val part = parts.getOrNull(m.groupValues[1].toInt() - 1)
            if (part == null) m.value else if ('|' !in m.value) part
            else if (part.replace(',', '.').toDoubleOrNull()?.let(t::isOne) == true) m.groupValues[2] else m.groupValues[3]
        }
    }
}
