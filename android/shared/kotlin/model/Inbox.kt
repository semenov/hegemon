package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The parts of a question, for somebody who has read nothing else. */
@Immutable @Serializable data class Brief(val happened: String = "", val need: String = "", val then: String = "", val advice: String = "",
    /** A key to paste in place of an answer, or a secret for the person (Secrets.kt). */ val secret: SecretOnCard? = null) {
    val card get() = secret?.takeIf { it.known }
}

/** A picture of a question; `reply`: the ready answer it stands for, none: the whole question's (QuestionPicture.swift). The computer keeps a small one too. */
@Immutable @Serializable data class QuestionPicture(val id: String, val alt: String = "", val reply: String = "", val w: Int = 1, val h: Int = 1, @SerialName("in_text") val inText: Boolean = false) {
    val name get() = reply.ifEmpty { alt }
    val shape get() = w.coerceAtLeast(1).toFloat() / h.coerceAtLeast(1)

    companion object {
        private val start = Regex("""!\[([^]]*)]\(""")
        /** A ready answer without its picture; one that's only a picture is called as that is (the server's replyOf). */
        fun reply(raw: String): String { val (text, alt) = taken(raw); return if (alt == null) raw else text.split(' ', '\t', '\n').filter { it.isNotEmpty() }.joinToString(" ").ifEmpty { alt } }
        /** A text without its pictures. */
        fun without(text: String) = taken(text).first.trim()

        private fun taken(raw: String): Pair<String, String?> {
            val out = StringBuilder(); var at = 0; var alt: String? = null
            while (true) {
                val m = start.find(raw, at) ?: break; val to = LinkTarget.read(raw, m.range.last + 1)
                if (to == null) { out.append(raw, at, m.range.last + 1); at = m.range.last + 1; continue }
                if (alt == null) alt = m.groupValues[1].trim()
                out.append(raw, at, m.range.first); at = to.end
            }
            return out.append(raw, at, raw.length).toString() to alt
        }
    }
}

/** What waits for the person, or is told to them, from any of the projects (Inbox.swift; docs/protocol.md, Inbox entry). `kind`: question, ask, task, stopped, notice, signin. */
@Immutable @Serializable data class InboxEntry(
    val id: String, val kind: String = "", val need: String = "decide", val at: Double = 0.0, val chat: String = "", val project: String = "", @SerialName("project_ru") val projectRu: String? = null,
    val item: String? = null, val task: String? = null, val key: String? = null, val title: String? = null, val failed: Boolean = false,
    val question: String = "", @SerialName("question_ru") val questionRu: String? = null, val replies: List<String> = emptyList(), val brief: Brief? = null, val pictures: List<QuestionPicture> = emptyList(), val command: String? = null, val signin: String? = null,
    val by: Author = Author("unknown"), val comments: Int = 0, /** A comment is being answered. */ val busy: Boolean = false,
    val closed: Double? = null, val how: String? = null, val answer: String? = null, val who: Author? = null, val why: String? = null, @SerialName("why_ru") val whyRu: String? = null,
) {
    private fun own(en: String, ru: String?) = ServerText.own(en, ru)
    val asks get() = own(question, questionRu)
    /** The chat over all isn't a project. */
    val place get() = if (project.isEmpty()) General.name else own(project, projectRu)
    /** It wants something; a notice is only to be read. */
    val waits get() = need != "know" && closed == null

    /** What's needed, in two words. */
    val needs get() = when (need) {
        "allow" -> tr("Allow or not", "Нужно разрешение")
        "do" -> tr("To do by hand", "Нужно сделать вам")
        "know" -> tr("To know", "Просто знать")
        else -> if (failed) tr("Didn't go through", "Не получилось") else tr("To decide", "Нужно решение")
    }

    /** How it ended. */
    val ended: String? get() {
        if (closed == null) return null
        val said = answer.orEmpty().trim(); val reason = why?.let { own(it, whyRu) }.orEmpty()
        return when (how) {
            "allowed" -> tr("You allowed it", "Вы разрешили")
            "denied" -> tr("You didn't allow it", "Вы не разрешили")
            "answered" -> if (who != null) tr("Answered by ${who.words()}", "Ответ дал ${who.words()}") + (if (said.isEmpty()) "" else ": $said") else if (said.isEmpty()) tr("You answered", "Вы ответили") else tr("You: $said", "Вы: $said")
            "dropped" -> tr("You put it away", "Вы сняли вопрос")
            "read" -> tr("Read", "Прочитано")
            "taken" -> tr("Taken back by the agent", "Агент снял вопрос") + (if (reason.isEmpty()) "" else ": $reason")
            else -> reason.ifEmpty { tr("Not needed any more", "Больше не нужно") }
        }
    }

    companion object {
        /** The entry of an item of a chat; a task's has another. */
        fun id(chat: String, item: Item) = (when (item.kind) { "ask" -> "a"; "notice" -> if (item.secretCard?.asks == true) "q" else "n"; else -> "q" }) + "/$chat/${item.id}"
    }
}

/** An entry with all that belongs to it: GET /api/inbox/entry. */
@Immutable class EntryWhole(val entry: InboxEntry, val item: Item?, val comments: List<Comment>)
