package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Something under a question or a task: said, or happened (docs/protocol.md, Comment). `kind`: say, ask, report, failed, edit, event, step. */
@Immutable @Serializable data class Comment(
    val id: String, val at: Double = 0.0, val by: Author = Author("unknown"), val kind: String = "say", val text: String? = null, @SerialName("text_ru") val textRu: String? = null, val was: String? = null,
    val with: Attached? = null, val state: String? = null, /** Handed on by a chat. */ val passed: Boolean = false, /** It decided the matter. */ val decided: Boolean = false, val event: Todo.Event? = null,
) {
    val words get() = (if (Language.russian) textRu?.ifEmpty { null } ?: text else text).orEmpty()
    val isTalk get() = kind != "event" && kind != "step"
    /** The agent's report, question or trouble, one of which stands whole on top of a task's page. */
    val reports get() = kind == "ask" || kind == "report" || kind == "failed"
}

/** A row of the comments. What the agent logged on the way is one row till it's asked for. */
sealed class Remark(val key: String, val at: Long) {
    class One(val c: Comment) : Remark("comment ${c.id}", c.at.toLong())
    class Steps(val all: List<Comment>) : Remark("steps ${all[0].id}", all[0].at.toLong())
    class Day(at: Long) : Remark("day $at", at)

    companion object {
        /** With the days between them; today's only after earlier ones. */
        fun rows(all: List<Comment>): List<Remark> {
            val joined = ArrayList<Remark>()
            for (c in all.distinctBy { it.id }) {
                val last = joined.lastOrNull()
                if (c.kind != "step") joined += One(c) else if (last is Steps) joined[joined.lastIndex] = Steps(last.all + c) else joined += Steps(listOf(c))
            }
            var day: Long? = null
            return joined.flatMap { r -> val new = day?.let { !Times.sameDay(it, r.at) } ?: !Times.isToday(r.at); day = r.at; if (new) listOf(Day(r.at), r) else listOf(r) }
        }
    }
}

/** The comments as the task itself has them, until the computer has sent its own: the same IDs, in the same order (backend/comments.go). */
val Todo.ownComments: List<Comment> get() {
    // What was said since the last report comes apart from the rest
    val talk = thread.orEmpty().filter { it.kind !in setOf("asked", "failed", "done") }
    val all = ((events ?: steps.map { Todo.Event("step", it.at, it.text) }) + talk).sortedBy { it.at }
    var engine = all.firstOrNull { it.kind == "started" }?.text
    return all.mapIndexed { i, e ->
        if (e.kind == "started") engine = e.text
        val doer = Author("agent", engine = Engine.of(engine)?.let { engine } ?: "claude"); val person = Author("user"); val unknown = Author("unknown")
        val manager = if (e.who == null) person else Author(if (e.who == "hq") "hq" else "chat")
        val (kind, by) = when (e.kind) {
            "said" -> "say" to person
            "answered" -> "say" to unknown
            "replied" -> "say" to doer
            "passed" -> "say" to Author("project", e.who)
            "asked" -> "ask" to doer
            "done" -> "report" to doer
            "failed" -> "failed" to Author("app")
            "step" -> "step" to doer
            "edited" -> "edit" to unknown
            "added" -> "event" to when (e.text) { "chat", "hq" -> Author(e.text); "script" -> Author("program", e.who); null, "" -> person; else -> doer }
            "moved", "line", "freed", "stopped", "cancelled", "restored" -> "event" to manager
            "undone", "returned" -> "event" to if (e.who == null) person else doer
            "started", "needs", "inquired", "waits", "runs" -> "event" to doer
            "sorted" -> "event" to Author("chat")
            else -> "event" to Author("app")
        }
        Comment("$i-" + e.at.toLong().toString(36), e.at, e.by ?: by, kind, if (kind == "event") null else if (kind == "failed") ServerText.show(e.text.orEmpty()) else e.text, was = e.was, with = e.with, event = e.takeIf { kind == "event" })
    }
}

/** What happened to the task, in a line of its comments. */
fun Todo.eventWords(e: Todo.Event, by: Author, here: String): String {
    val who = (Engine.of(by.engine) ?: doer).title; val project = tr("“${e.who.orEmpty()}”", "«${e.who.orEmpty()}»")
    val words = Markdown.plain(e.text.orEmpty().let { if (e.kind in setOf("merged", "failed", "joined", "heard", "silent")) ServerText.show(it) else it })
    fun with(s: String) = if (words.isEmpty()) s else "$s: $words"
    return when (e.kind) {
        "added" -> if (e.text == "script") tr("Sent by the program $project", "Прислала программа $project") else if (e.who != null) tr("Asked for by a task of $project", "Попросила задача из $project")
            else Engine.of(e.text)?.let { tr("Added by ${it.title}", "Добавил ${it.title}") } ?: if (by.kind == "user") tr("You added it", "Вы добавили") else tr("Added by: ${by.words(here)}", "Добавил: ${by.words(here)}")
        "started" -> tr("$who started", "$who начал")
        "silent" -> tr("$who didn't answer: $words", "$who не ответил: $words")
        "needs" -> tr("$who asked $project for a task: $words", "$who попросил $project о задаче: $words")
        "inquired" -> tr("$who to $project: $words", "$who для $project: $words")
        "heard" -> tr("From $project: $words", "Из $project: $words")
        "waits" -> if (words.isEmpty()) tr("Waits for an answer from $project", "Ждёт ответа: $project") else tr("Waits for $project: $words", "Ждёт $project: $words")
        "line" -> if (e.who == "hq") tr("Moved in line from the general chat: $words", "Место в очереди изменил общий чат: $words") else tr("The project chat moved it in line: $words", "Чат проекта изменил место в очереди: $words")
        "runs" -> tr("Runs by itself: $words", "Запущено отдельно: $words")
        "ran" -> when (e.who) {
            "done" -> tr("Ended: $words", "Закончилось: $words")
            "failed" -> tr("Failed: $words", "Не получилось: $words")
            "stopped" -> tr("Stopped: $words", "Остановлено: $words")
            "lost" -> tr("Cut off: $words", "Прервалось: $words")
            else -> tr("Still runs, $who looks at it: $words", "Ещё идёт, $who смотрит: $words")
        }
        "ready" -> tr("Finished, to be merged after $words", "Работа готова, вольётся после $words")
        "agreed" -> tr("You agreed to: $words", "Вы согласились: $words")
        "done" -> tr("Done", "Готово")
        "reopened" -> tr("Taken up again", "Снова в работе")
        "cancelled" -> with(cancelled(e.who))
        "restored" -> when (e.who) {
            null, "" -> tr("You returned it to work", "Вы вернули в работу")
            "hq" -> tr("Returned to work from the general chat", "Возвращена в работу из общего чата")
            else -> tr("Returned to work from the project chat", "Возвращена в работу из чата проекта")
        }
        "undone", "returned" -> undoneWords(e.kind == "returned", who, e.who == null) + (if (words.isEmpty()) "" else " · $words")
        "chat" -> tr("Started in the chat", "Начата в чате")
        "stopped" -> when (e.who) {
            null -> tr("You stopped it", "Вы остановили")
            "hq" -> tr("Stopped from the general chat: $words", "Остановлена из общего чата: $words")
            else -> tr("Stopped by the project chat: $words", "Остановил чат проекта: $words")
        }
        "moved" -> with(moved(e.who, e.place, whole = true))
        "freed" -> tr("The project chat ended a hung process: $words", "Чат проекта завершил зависший процесс: $words")
        "sorted" -> when (e.who) { // what the project's chat made of its report (backend/ledger.go)
            "added" -> tr("The project chat read the report and added $words", "Чат проекта разобрал отчёт, завёл $words")
            "later" -> tr("The project chat read the report and put off: $words", "Чат проекта разобрал отчёт, отложил: $words")
            "said" -> tr("The project chat read the report: $words", "Чат проекта разобрал отчёт: $words")
            else -> tr("The project chat read the report", "Чат проекта разобрал отчёт")
        }
        else -> words // merged, joined, and what's from after this app
    }
}

/** Who cancelled it: nobody named is the person; the project's chat, the one over all, or the task it was being done for. */
fun cancelled(by: String?) = when (by) {
    null, "" -> tr("You cancelled it", "Вы отменили")
    "chat" -> tr("Cancelled from the project chat", "Отменена из чата проекта")
    "hq" -> tr("Cancelled from the general chat", "Отменена из общего чата")
    else -> tr("Cancelled along with $by, which had asked for it", "Отменена вместе с $by, которая о ней просила")
}
fun undoneWords(back: Boolean, who: String, person: Boolean) = when {
    person -> if (back) tr("You brought its changes back", "Вы вернули её изменения в проект") else tr("You undid its changes", "Вы убрали её изменения из проекта")
    else -> if (back) tr("$who brought its changes back", "$who вернул её изменения в проект") else tr("$who undid its changes", "$who убрал её изменения из проекта")
}
/** Put elsewhere in the list by an agent. `whole`: with the other task's number. */
fun moved(by: String?, place: String?, whole: Boolean = false): String {
    val hq = by == "hq"; val key = place?.substringAfter(' ', "")?.takeIf { whole && it.isNotEmpty() }
    val to = place?.substringBefore(' ')
    return when {
        to == "first" -> if (hq) tr("Put first from the general chat", "Поставлена первой из общего чата") else tr("The project chat put it first", "Чат проекта поставил первой")
        to == "last" -> if (hq) tr("Put last from the general chat", "Поставлена в конец из общего чата") else tr("The project chat put it last", "Чат проекта поставил в конец")
        to == "before" && key != null -> if (hq) tr("Put before $key from the general chat", "Поставлена перед $key из общего чата") else tr("The project chat put it before $key", "Чат проекта поставил перед $key")
        to == "after" && key != null -> if (hq) tr("Put after $key from the general chat", "Поставлена после $key из общего чата") else tr("The project chat put it after $key", "Чат проекта поставил после $key")
        else -> if (hq) tr("Moved from the general chat", "Передвинута из общего чата") else tr("The project chat moved it", "Чат проекта передвинул")
    }
}

/** Of a text that was changed the lines that went (false) and came (true), where they stood. */
fun changedLines(was: String, now: String): List<Pair<Boolean, String>> {
    fun split(s: String) = s.lines().map { it.trim() }.filter { it.isNotEmpty() }.take(600)
    val a = split(was); val b = split(now)
    val same = Array(a.size + 1) { IntArray(b.size + 1) }
    for (i in a.indices.reversed()) for (j in b.indices.reversed()) same[i][j] = if (a[i] == b[j]) same[i + 1][j + 1] + 1 else maxOf(same[i + 1][j], same[i][j + 1])
    return buildList {
        var i = 0; var j = 0
        while (i < a.size || j < b.size) when {
            i < a.size && j < b.size && a[i] == b[j] -> { i++; j++ }
            i < a.size && (j == b.size || same[i + 1][j] >= same[i][j + 1]) -> add(false to a[i++])
            else -> add(true to b[j++])
        }
    }
}
