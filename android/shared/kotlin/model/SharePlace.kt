package ai.semenov.hegemon

import kotlinx.serialization.Serializable
import java.time.Instant

// "Share" in other apps (docs/share.md; ShareQueue.swift): where what was shared can go, and what it is as a message.

@Serializable data class SharePlace(val kind: Kind, val chat: String? = null, /** A project's name. */ val project: String? = null, val title: String = "",
    /** The agent that hears it there, by its tag, as it was when it was sent. */ val agent: String? = null) {
    @Serializable enum class Kind { Project, Topic, NewTopic, General }
    val id get() = "$kind|" + (project ?: chat.orEmpty())
    val name get() = when (kind) { Kind.NewTopic -> tr("New topic", "Новая тема"); Kind.General -> General.name; else -> title }

    companion object {
        val newTopic = SharePlace(Kind.NewTopic)

        /** The latest first; a new topic before all. Null while the computer's list was never here. */
        fun all(list: ListState?, projects: List<Project>?): List<SharePlace>? {
            if (list == null) return null
            val chats = list.chats.rows; val talked = chats.mapTo(HashSet()) { it.project }
            val out = chats.filter { !it.general && !it.archived }.map { SharePlace(Kind.Project, it.id, it.project, it.name) to it.at } +
                projects.orEmpty().filter { it.name !in talked && !it.archived }.map { SharePlace(Kind.Project, null, it.name, it.name) to it.active } +
                list.topics.rows.map { SharePlace(Kind.Topic, it.id, null, it.name) to it.at } +
                listOfNotNull(list.general?.let { SharePlace(Kind.General, it.id) to it.at })
            return listOf(newTopic) + out.sortedByDescending<Pair<SharePlace, Instant>, Instant> { it.second }.map { it.first }
        }
    }
}

object ShareText {
    /** Longer than this it goes as a file: nobody reads it in a chat. */
    const val LONGEST = 20_000

    /** The person's own words first. What they shared stands quoted below them, so that nobody takes it for theirs; alone it stays as it is. */
    fun message(words: String, shared: String): String {
        val w = words.trim(); val s = shared.trim()
        if (w.isEmpty() || s.isEmpty()) return w + s
        val lines = s.lines()
        if (lines.size <= 2 && Regex("[A-Za-z][A-Za-z0-9+.-]*:\\S+").matches(lines.last())) return "$w\n\n$s" // a link, with its page's title
        return "$w\n\n" + lines.joinToString("\n") { if (it.isEmpty()) ">" else "> $it" }
    }

    /** One text of what an app gives: a page's title and its address, each once. */
    fun join(subject: String?, text: String?): String {
        val a = subject?.trim().orEmpty(); val b = text?.trim().orEmpty()
        return if (a.isEmpty() || a in b) b else if (b.isEmpty() || b in a) a else "$a\n$b"
    }
}
