package ai.semenov.hegemon

import java.util.Collections
import java.util.concurrent.ConcurrentHashMap

/**
 * The computer's own words (errors, notices, why the tasks stopped) come in English; `backend/russian.json`, which the server uses for its
 * notifications too, has them in Russian, `backend/words/server-<language>.json` in the others, "*" for what varies. What isn't there (the agent's words,
 * a program's error) stays as it is. As ServerText in Language.swift, russian.go and languages.go: `backend/russian_test.go` has the cases for all.
 */
object ServerText {
    private class Pattern(val parts: List<String>, val said: String)
    /** `pieces` and `shapes`: names of commands, put together from pieces, only for `title`. */
    private class Table(val exact: Map<String, String>, val patterns: List<Pattern>, val pieces: Map<String, String>, val shapes: List<Pattern>)

    /** In the files of the other languages a command's name begins with this. */
    private const val PIECE = "▸ "

    private val tables = ConcurrentHashMap<Tongue, Table>()
    private fun table(t: Tongue) = tables.getOrPut(t) {
        val all = Wordbook.read(if (t == Tongue.Russian) "russian.json" else "server-${t.code}.json").orEmpty().map { (k, v) ->
            var n = 0 // the Russian "*" are in the same order as in English
            k.replace("{app}", APP_NAME) to (if (t == Tongue.Russian && '*' in k) v.replace(Regex("\\*")) { "{${++n}}" } else v.replace("{app}", APP_NAME))
        }
        val (named, plain) = all.partition { it.first.startsWith(PIECE) }
        val pieces = named.map { it.first.removePrefix(PIECE) to it.second }
        // The most said first: "Renamed to *, in *" before "Renamed to *".
        fun patterns(of: List<Pair<String, String>>) = of.filter { '*' in it.first }.map { Pattern(it.first.split("*"), it.second) }
            .sortedWith(compareByDescending<Pattern> { p -> p.parts.sumOf { it.length } }.thenByDescending { it.parts[0] })
        Table(plain.filter { '*' !in it.first }.toMap(), patterns(plain), pieces.filter { '*' !in it.first }.toMap(), patterns(pieces))
    }
    private val known = Collections.synchronizedMap(object : LinkedHashMap<String, String>(64, 0.75f, true) {
        override fun removeEldestEntry(eldest: Map.Entry<String, String>) = size > 500
    })

    fun show(s: String) = Language.tongue.let { if (it == Tongue.English) s else say(s, it) }

    /** One of the server's own texts, whatever the language. */
    fun knows(s: String) = s in table(Tongue.Russian).exact

    /** A message in the chat from the app itself ("Go on."): only a text known whole, since the user's and the agent's words come the same way. */
    fun message(s: String) = Language.tongue.let { if (it == Tongue.English) s else table(it).exact[s] ?: s }

    fun russian(s: String) = say(s, Tongue.Russian)

    fun say(s: String, t: Tongue): String {
        val all = table(t)
        all.exact[s]?.let { return it }
        if (s.length >= 2000) return s
        return known[t.code + s] ?: (matched(s, all.patterns, t) { say(it, t) } ?: before(s, t) ?: s).also { known[t.code + s] = it }
    }

    /** The app was called Hegemon until Dec 31, in what was saved then too. */
    private fun before(s: String, t: Tongue): String? {
        val now = s.replace("Hegemon", APP_NAME)
        return if (now == s) null else say(now, t).takeIf { it != now }
    }

    /**
     * What the server has put into Russian by itself (`title_ru`, `activity_ru`): its Russian, or the same in another language by the English. No
     * Russian: they're the agent's words, or the same in every language.
     */
    fun own(s: String, russian: String?): String {
        val t = Language.tongue
        if (russian.isNullOrEmpty() || t == Tongue.English) return s
        if (t == Tongue.Russian) return russian
        return say(s, t).let { if (it == s) title(s, t) else it }
    }

    /** The name of a command, "Edit chat.go with a script, run tests" (command_title.go), put together again from its pieces. As in Language.swift. */
    fun title(s: String, t: Tongue): String {
        val all = table(t)
        fun one(s: String): String {
            val big = s.replaceFirstChar { it.uppercase() }
            (all.pieces[big] ?: matched(big, all.shapes, t, ::one))?.let { return it }
            // What's done, and to what: "Read a.go" is "Lesen: a.go", in every language alike.
            var verb = big
            while (' ' in verb) {
                verb = verb.substringBeforeLast(' ')
                all.pieces[verb]?.let { return it + (if (t == Tongue.French) "\u00A0: " else ": ") + big.substring(verb.length + 1) }
            }
            return s
        }
        // A comma stands between two commands, and between the objects of one: "Read a.go, b.go".
        val at = comma.find(s) ?: return one(s)
        val second = s.substring(at.range.last + 1); val said = one(second)
        if (said == second) return one(s)
        val small = t == Tongue.French || t == Tongue.Spanish || t == Tongue.Portuguese
        return one(s.take(at.range.first)) + (if (t == Tongue.Japanese) "、" else ", ") + if (small) said.replaceFirstChar { it.lowercase() } else said
    }
    private val comma = Regex(", (?=[a-z]+( |$))")

    /** Each "*" is what stands there, translated too if it's known. */
    private fun matched(s: String, patterns: List<Pattern>, t: Tongue, inside: (String) -> String) =
        patterns.firstNotNullOfOrNull { p -> Wordbook.cut(s, p.parts)?.let { Wordbook.fill(p.said, it.map(inside), t) } }
}
