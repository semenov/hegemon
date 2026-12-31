package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.Serializable
import java.util.Date

/** Pictures, files and secrets by their number and names. */
@Immutable @Serializable data class Attached(val pictures: Int = 0, val files: List<FileRef> = emptyList(), val secrets: Int = 0) {
    /** "2 pictures · notes.txt" */
    val words: String? get() = buildList {
        if (pictures > 0) add(tr(if (pictures == 1) "1 picture" else "$pictures pictures", many(pictures, "картинка", "картинки", "картинок")))
        files.forEach { add(it.name) }
        if (secrets > 0) add(tr(if (secrets == 1) "a secret" else "$secrets secrets", many(secrets, "секрет", "секрета", "секретов")))
    }.joinToString(" · ").ifEmpty { null }
}

/** The other end of a link between tasks and chats of projects. */
@Immutable @Serializable data class LinkedTask(val kind: String = "", val project: String = "", val key: String? = null, val title: String? = null, val now: String? = null, val asks: String? = null) {
    /** When it answers this one's question. */
    val answers get() = when (now) {
        "answering", "waits" -> tr("answers now", "отвечает сейчас")
        "running" -> tr("it's being done and answers as it goes", "она в работе, ответит по ходу дела")
        "you" -> tr("answers once you've answered it", "ответит, как только вы ответите ей")
        "place" -> tr("answers as soon as a place is free there", "ответит, как только там освободится место")
        "alone" -> tr("answers as soon as the other tasks there end", "ответит, как только там закончатся другие задачи")
        "one" -> tr("answers after the task that goes alone there", "ответит после задачи, которая идёт там одна")
        "hold", "held" -> tr("answers once you let the tasks there go", "ответит, когда вы отпустите задачи там")
        "queued", "folder", "merging" -> tr("answers in its turn", "ответит в свою очередь")
        else -> null
    }
}

/** How a task stands, as the computer says it: lists and counts go by it alone. */
enum class Stage(val tag: String) { New("new"), Running("running"), Waiting("waiting"), NeedsYou("needs_you"), Done("done"), Cancelled("cancelled") }

/** A task, the same in a chat, in the list of all projects, in the history (docs/protocol.md, Task). `chat` and `project` only outside its chat. */
@Immutable @Serializable data class Todo(
    val id: String, val key: String? = null, val title: String? = null, val text: String = "", val created: Double? = null, val stage: String = "",
    val auto: Boolean = false, val go: Boolean = false, val running: Boolean = false, val sent: Boolean = false, val readonly: Boolean = false,
    val model: String = "", val effort: String? = null, /** The model was named for it. */ val chosen: Boolean = false, val engine: String? = null, val cost: Double? = null, val by: String? = null, val events: List<Event>? = null,
    val pictures: Int = 0, val files: List<FileRef> = emptyList(), val secrets: Int = 0,
    val until: Double? = null, val spare: Int? = null, val cap: Int? = null, val pace: PaceWait? = null, val merge: String? = null, val background: List<BgTask> = emptyList(), val long: List<BgTask> = emptyList(), val keeps: String? = null,
    val skipped: String? = null, val failed: Boolean = false, val signin: String? = null, val question: String? = null, val answer: String? = null, val enclosed: Attached? = null,
    val steps: List<Step> = emptyList(), val result: String? = null, val done: Double? = null, val undone: Double? = null,
    val began: Double? = null, val usual: List<Int>? = null, val place: Place? = null,
    val parked: Boolean = false, val relay: String? = null, val awaits: List<LinkedTask> = emptyList(), val next: List<LinkedTask> = emptyList(), val answering: Answering? = null,
    val waits: String? = null, val continues: Named? = null, val lost: Named? = null, val behind: Named? = null, val finished: Double? = null, val stands: String? = null, val with: List<String> = emptyList(),
    val chat: String = "", val project: String = "", val room: String? = null, val replies: List<String> = emptyList(), val alone: Boolean = false,
    val limit: Boolean = false, val follows: Boolean = false, val ready: Boolean = false, val left: String? = null, val undoing: Undoing? = null, val things: List<ThingLine> = emptyList(), val made: List<MadeThing> = emptyList(),
    val talking: Answering? = null, val thread: List<Event>? = null, val work: Work? = null,
    /** Of one found by a search: the words around what was looked for. */ val found: String? = null,
) {
    @Immutable @Serializable data class Event(val kind: String = "", val at: Double = 0.0, val text: String? = null, val with: Attached? = null, val who: String? = null, val place: String? = null, val by: Author? = null, val was: String? = null)
    @Immutable @Serializable data class Step(val text: String = "", val at: Double = 0.0)
    @Immutable @Serializable data class Place(val by: String? = null, val to: String? = null, val why: String? = null)
    @Immutable @Serializable data class Named(val key: String = "", val name: String = "", val gone: Boolean = false)
    /** Its changes are to go out of the project, or back into it. */
    @Immutable @Serializable data class Undoing(val back: Boolean = false, val agent: Boolean = false, val why: String? = null) { val waits get() = !agent && why == null }
    /** What its goes came to: `session`, there's a talk to open. */
    @Immutable @Serializable data class Work(val parts: List<Part> = emptyList(), val session: Boolean = false)
    /** A repository's commits; with `branch`, those left on it. `more` older ones aren't here. */
    @Immutable @Serializable data class Part(val repo: String? = null, val branch: String? = null, val commits: List<Commit> = emptyList(), val more: Int = 0)
    @Immutable @Serializable data class Commit(val hash: String = "", val subject: String = "")
    @Serializable class Answering { override fun equals(other: Any?) = other is Answering; override fun hashCode() = 0 }

    /** One from after this app: as done if it has ended, else as being done. */
    val standing get() = Stage.entries.firstOrNull { it.tag == stage } ?: if (done != null) Stage.Done else Stage.Running
    /** The same without `Waiting`: whether an agent is at it, or it can still be begun. */
    val status get() = if (standing == Stage.Waiting) (if (running) Stage.Running else Stage.New) else standing

    val doer get() = Engine.of(engine) ?: Engine.Claude
    val agentAndMoney get() = if ((cost ?: 0.0) > 0) doer.title + " · " + dollars(cost!!) else doer.title
    /** What a row calls it. */
    val name get() = title?.ifEmpty { null } ?: plainText.lineSequence().firstOrNull { it.isNotBlank() }?.trim().orEmpty()
    /** An agent is at it. */
    val going get() = stage == "running" || stage == "waiting" && running

    val attached get() = Attached(pictures, files, secrets)
    val answered get() = answer != null || enclosed != null
    val isUndone get() = status == Stage.Done && (undone ?: 0.0) > 0
    val isParked get() = parked && status == Stage.New && !go && !answered
    /** Only the merge is left of it. */
    val toMerge get() = (finished ?: 0.0) > 0 && status == Stage.New && !answered
    val goesOn get() = status == Stage.New && !isParked && sent && (go || answered || auto) && waits == null
    val waitsForRun get() = long.isNotEmpty() && (isParked || running && keeps != null)
    /** A limit is waited out in the middle of it. */
    val isLater get() = running && (until ?: 0.0) > System.currentTimeMillis()
    val asker get() = awaits.firstOrNull { !it.asks.isNullOrEmpty() }

    /** An agent wrote its text, so it's Markdown; the person's own is shown as typed. */
    val isMarkdown get() = !by.isNullOrEmpty() || events?.any { it.kind == "edited" } == true
    val plainText get() = if (isMarkdown) Markdown.plain(text) else text
    val skippedWords get() = skipped?.let { if (failed || it == "It needs you") ServerText.show(it) else it }
    val questionWords get() = question?.let { if (it == skipped) skippedWords ?: it else it }

    val pausedTill: String? get() = if (spare == null) null else laterTill
    /** Being done, and waiting for its agent's limit, wholly used up or not: till when. */
    val laterTill: String? get() {
        if (!running || !limit || until == null) return null
        val at = until.toLong()
        return (if (Times.isToday(at)) "" else Language.date("dMMM", Date(at)) + ", ") + Times.clock(at)
    }

    /** Its state in words. */
    val stateName: String get() {
        if (waitsForRun && (status == Stage.New || status == Stage.Running)) return tr("Long process running", "Идёт долгий процесс")
        return when (status) {
            Stage.NeedsYou -> if (failed) tr("Didn't go through", "Не получилось") else tr("Needs you", "Ждёт вас")
            Stage.Running -> if (isLater) pausedTill?.let { tr("Paused till $it", "Пауза до $it") } ?: tr("Goes on later", "Продолжится позже")
                else if (merge == "waits") tr("Waits to merge", "Ждёт слияния") else if (merge == "now") tr("Merging", "Сливается") else tr("In progress", "В работе")
            Stage.Done -> if (isUndone) tr("Undone", "Изменения убраны") else tr("Done", "Готово")
            Stage.Cancelled -> tr("Cancelled", "Отменена")
            else -> if (toMerge) tr("Waits to merge", "Ждёт слияния") else if (isParked) tr("Waits", "Ждёт") else if (goesOn) tr("In line", "В очереди")
                else if (!sent) tr("Not started", "Не начата") else if (waits != null) tr("Waits", "Ждёт") else tr("Stopped", "Остановлена")
        }
    }

    /** "Waits for homebase: Split the domain" */
    val waitsFor: String? get() {
        if (relay != null) next.firstOrNull()?.let { n -> return tr("Waits for an answer from ${n.project}", "Ждёт ответа от ${n.project}") + (n.answers?.let { ": $it" } ?: "") }
        if (awaits.isEmpty()) return null
        return tr("Waits for ", "Ждёт ") + awaits.joinToString("; ") { listOfNotNull(it.project, it.title).joinToString(": ") }
    }

    /** One that's finished and put aside: after which it's merged. */
    val mergeWords: String get() = behind?.let { tr("Finished, merged after ${it.key}", "Готова, вольётся после ${it.key}") } ?: (tr("Finished. ", "Готова. ") + when {
        stands == "hold" -> tr("It's merged once you let the project's tasks go.", "Вольётся, когда вы отпустите задачи проекта.")
        !auto && !go -> tr("It's merged once you start it.", "Вольётся, когда вы её запустите.")
        else -> tr("It's merged by itself as soon as a place is free.", "Вольётся сама, как только освободится место.")
    })

    /** What an open one waits for, if not just its turn. */
    val waiting: String? get() {
        if (status != Stage.New) return null
        if (answering != null) return tr("answers now", "отвечает сейчас")
        if (isParked || toMerge) return null
        when (stands) {
            "place" -> return tr("once a place is free", "когда освободится место")
            "alone" -> return tr("goes alone, once the others are done", "идёт одна, когда закончатся другие")
            "one" -> return tr("after the one that goes alone", "после той, что идёт одна")
            "hold" -> return tr("the tasks are on hold", "задачи на паузе")
            "busy" -> return tr("the computer is overloaded", "компьютер перегружен")
        }
        if (!go && pace != null) return pace.short
        if (!go && cap != null) return tr("the ceiling is reached", "потолок достигнут")
        if (answered) return tr("answered, goes next", "с ответом, следующая")
        if (waits != null) return if (continues == null) tr("after the one it continues", "после той, что продолжает") else null
        return if (go) tr("starts next", "следующая") else if (!auto) tr("you start it", "вручную") else null
    }

    /** Who put it where it is in the list. */
    val moved get() = moved(place?.by, place?.to)

    /** How long it's worked on for one being done; else since when it's there, and whose it is. */
    fun time(now: Long): String {
        if (status == Stage.Running) {
            val worked = began?.let { now - it.toLong() } ?: return ""
            val usual = usual?.takeIf { it.size == 2 }?.let { Times.range(it[0], it[1]) } ?: return Times.span(worked)
            val words = tr("usually $usual", "обычно $usual")
            return if (worked < 60_000) words else Times.span(worked) + " · " + words
        }
        return listOfNotNull((done ?: created)?.let { Times.ago(it.toLong(), now) }, Engine.of(by)?.title.takeIf { status == Stage.New }?.let { tr("by $it", "от $it") },
            if (status == Stage.New && by == "script") tr("script", "скрипт") else null).joinToString(" · ")
    }
}

fun dollars(c: Double) = String.format(java.util.Locale.ROOT, if (c >= 0.01) "$%.2f" else "$%.4f", c)
