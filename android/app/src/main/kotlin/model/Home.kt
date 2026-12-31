package ai.semenov.hegemon

import java.time.Duration
import java.time.Instant
import java.time.LocalTime
import java.time.ZoneId
import java.time.ZonedDateTime

/** A row of the main list: a project with its chat, or one that has none yet. */
class Entry(val chat: ChatRow?, val project: Project?) {
    val id = chat?.id ?: ("p:" + project!!.name)
    val name get() = chat?.name ?: project!!.name
    /** The name the computer knows the project by. */
    val folder get() = project?.name ?: chat!!.project
    val pinned = chat?.pinned ?: project!!.pinned
    val archived = chat?.archived ?: project!!.archived
    /** What the list goes by, the time the row shows: a chat's last word; without one, when the files changed. */
    val active: Instant = chat?.at ?: project!!.active
    /** Whether anything was said there lately; a folder connected just now is wanted at hand too. */
    val spoken: Instant = chat?.at ?: project!!.connected?.let(::instant) ?: Instant.MIN

    /**
     * How well it matches a search, best first: the name starts with it, a word of the name does, the name has it, a word of the description starts with
     * it, a word of the last message does. Null: not at all.
     */
    fun rank(q: String): Int? {
        val n = name.lowercase()
        return when {
            n.startsWith(q) -> 0
            wordStarts(n, q) -> 1
            q in n -> 2
            wordStarts(project?.description.orEmpty().lowercase(), q) -> 3
            wordStarts(chat?.preview.orEmpty().lowercase(), q) -> 4
            else -> null
        }
    }
}

/** Whether a word in the text starts with q; a word is what stands after anything that's no letter or digit. */
fun wordStarts(text: String, q: String): Boolean {
    var i = text.indexOf(q)
    while (i >= 0) { if (i == 0 || !text[i - 1].isLetterOrDigit()) return true; i = text.indexOf(q, i + 1) }
    return false
}

/** The main screen's projects, put in their places (ChatListView in ListViews.swift). */
class Home(chats: List<ChatRow>, projects: List<Project>, now: Instant = Instant.now()) {
    val all: List<Entry>
    /** The pinned, and those with something new in the last 14 days. */
    val recent: List<Entry>
    val rest: List<Entry>
    val archived: List<Entry>
    /** How many there are, archived ones too: with one or none there's nothing to choose among or look for (docs/few-projects.md). */
    val total: Int
    val few get() = total < 2

    init {
        val named = projects.associateBy { it.name }; val talked = chats.mapTo(HashSet()) { it.project }
        all = chats.filter { !it.general }.map { Entry(it, named[it.project]) } + projects.filter { it.name !in talked }.map { Entry(null, it) }
        total = all.mapTo(HashSet()) { it.folder }.size
        val late = compareByDescending<Entry> { it.active }; val cut = now - Duration.ofDays(14)
        val (old, live) = all.partition { it.archived }
        val (near, far) = live.partition { it.pinned || it.spoken > cut }
        recent = near.sortedWith(compareByDescending<Entry> { it.pinned }.then(late)); rest = far.sortedWith(late); archived = old.sortedWith(late)
    }

    /** Names first, then descriptions and last messages; archived ones after the rest at each level; then the latest. */
    fun find(query: String): List<Entry> {
        val q = query.trim().lowercase()
        return all.mapNotNull { e -> e.rank(q)?.let { e to it } }.sortedWith(compareBy<Pair<Entry, Int>> { it.second }.thenBy { it.first.archived }.thenByDescending { it.first.active }).map { it.first }
    }

    companion object {
        /** The day begins at five: at midnight the evening's work is still today's. */
        fun dayStart(now: ZonedDateTime = ZonedDateTime.now()): Long {
            val five = now.with(LocalTime.of(5, 0))
            return (if (five > now) five.minusDays(1) else five).toInstant().toEpochMilli()
        }
        fun doneToday(tasks: List<TaskRow>, now: Long) = dayStart(Instant.ofEpochMilli(now).atZone(ZoneId.systemDefault())).let { from -> tasks.count { it.stage == "done" && (it.done ?: 0.0) >= from } }

        /** Those done in one session are one piece of work. */
        fun works(tasks: List<TaskRow>): List<List<TaskRow>> = tasks.groupBy { if (it.running && it.room != null) "room " + it.room else it.chat + "/" + it.id }.values.toList()
    }
}

/** A project's name as the computer takes it. */
object ProjectName {
    private val whole = Regex("[a-z0-9][a-z0-9._-]{0,63}")
    fun slug(s: String) = s.lowercase().split(' ').filter { it.isNotEmpty() }.joinToString("-").filter { it in 'a'..'z' || it in '0'..'9' || it in "-_." }
    fun valid(s: String) = whole.matches(s)
    /** Of a connected folder: only its name in Hegemon, so any words will do. */
    fun validFree(s: String) = s.trim().let { it.isNotEmpty() && it.length <= 64 && '/' !in it && it[0] !in ".-*~+" }
}
