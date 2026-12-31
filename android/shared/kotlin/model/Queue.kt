package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import java.util.Date
import java.util.Locale
import kotlin.math.roundToInt
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The time, with the day unless it's today: "14:05", "27 Dec, 14:05". */
fun Times.moment(at: Long) = (if (isToday(at)) "" else Language.date("dMMM", Date(at)) + ", ") + clock(at)

/** A project's queue of tasks, done with nobody asked (docs/protocol.md, Queue). */
@Immutable @Serializable data class Queue(
    val on: Boolean = false, /** It stopped by itself. */ val why: String? = null, val jobs: List<Job>? = null, @SerialName("at_once") val atOnce: Int? = null, /** Why only one goes at a time. */ val serial: String? = null,
    val few: Few? = null, val until: Double? = null, /** So much of the limit is left, in percent, and kept for the chats. */ val spare: Int? = null, /** The ceiling for tasks it has reached. */ val cap: Int? = null, val pace: PaceWait? = null, /** The next one waits for this, left running in the chat. */ val behind: String? = null, val hold: Hold? = null,
) {
    @Immutable @Serializable data class Job(val task: String = "")
    @Immutable @Serializable data class Few(val why: String = "", val task: String = "")
    /** The server is about to go over to a new version; the tasks start again by `until` at the latest. */
    @Immutable @Serializable data class Hold(val until: Double = 0.0)

    val together get() = atOnce ?: 1
    fun held(now: Long = System.currentTimeMillis()) = on && hold != null && hold.until > now

    /** Why fewer go than were set. A limit and a restart are said under Auto-start. */
    fun fewWords(todos: List<Todo>): String? {
        val t = todos.firstOrNull { it.id == few?.task }?.takeIf { together > 1 } ?: return null
        val it = t.key ?: tr("“${t.name}”", "«${t.name}»")
        return when (few?.why) {
            "alone" -> tr("$it goes alone. The others start after it.", "$it идёт одна. Остальные начнутся после неё.")
            "next" -> tr("Next is $it, and it goes alone: it starts when nothing else is being done.", "Следующая $it, она идёт одна: начнётся, когда закончатся те, что в работе.")
            else -> null
        }
    }

    /** What happens now, under the switch. */
    fun note(todos: List<Todo>, now: Long = System.currentTimeMillis()): String {
        if (on && pace != null && (pace.until == null || pace.until > now)) return pace.words
        if (on && until != null && until > now) {
            val till = Times.moment(until.toLong())
            return if (cap != null) atCeiling(cap, null, till)
                else if (spare != null) tr("$spare% of the agent's limit is left, kept for your chats. They go on by themselves at $till.", "Осталось $spare% лимита агента, они для ваших чатов. Пойдут дальше сами: $till.")
                else if (jobs != null) tr("The agent's limit is used up. They go on by themselves at $till.", "Лимит агента исчерпан. Пойдут дальше сами: $till.")
                else tr("Waiting until $till, then they go on.", "Ждут до $till, потом пойдут дальше.")
        }
        if (on) todos.firstOrNull { it.isLater && it.laterTill != null }?.let { t -> val a = t.doer.title; val till = t.laterTill!! // it keeps its place, so no other is next
            return if (t.spare == null) tr("The agent's limit is used up. They go on by themselves at $till.", "Лимит агента исчерпан. Пойдут дальше сами: $till.")
                else if (t.cap != null) atCeiling(t.cap, a, till) else tr("${t.spare}% of the $a limit is left, kept for your chats. Its tasks go on by themselves at $till.", "Осталось ${t.spare}% лимита $a, они для ваших чатов. Его задачи пойдут дальше сами: $till.") }
        if (behind != null) return tr("The next one waits for what runs in the chat: $behind", "Следующая ждёт того, что работает в чате: ${ServerText.show(behind)}")
        if (held(now)) return holding
        if (on) return if (together > 1) tr("They start by themselves.", "Запускаются сами.")
            else tr("They start by themselves, one after another.", "Запускаются сами, по одной.") + (if (jobs == null) "" else tr(" Those that change no files go beside them.", " Те, что не меняют файлы, идут рядом."))
        if (why != null) return tr("Stopped: $why", "Остановлены: ${ServerText.show(why)}")
        return tr("On hold. You start each one yourself.", "На паузе. Каждую запускаете вы.")
    }

    companion object {
        /** The ceiling for tasks is reached: why they stand, and till when. */
        private fun atCeiling(cap: Int, agent: String?, till: String): String { val a = agent?.let { "$it " }.orEmpty(); val b = agent?.let { " $it" }.orEmpty()
            return tr("Tasks have used the $cap% of the ${a}limit you left them. They go on by themselves at $till.", "Задачи дошли до вашего потолка: $cap% лимита$b. Пойдут дальше сами: $till.") }
        val holding get() = tr("Lunokod is restarting onto a new version. The next ones start right after, in a minute at most.", "Lunokod переходит на новую версию. Следующие начнутся сразу после этого, самое большее через минуту.")
    }
}

/** Something there's only one of (`hegemon use`), or room on the computer, that a task's command holds or waits for, while anybody waits. */
@Immutable @Serializable data class ThingLine(val name: String = "", /** Who has it, then who waits, in their order. */ val rows: List<Row> = emptyList(), val room: Boolean = false, val lacks: Lacks? = null) {
    @Immutable @Serializable data class Lacks(val what: String = "", val need: Double? = null, val free: Double? = null)
    @Immutable @Serializable data class Row(val id: String = "", val me: Boolean = false, val holds: Boolean = false, val since: Double? = null, val project: String? = null, val title: String? = null, val cmd: String? = null, val by: String? = null, val why: String? = null) {
        val who get() = title?.ifEmpty { null } ?: cmd?.ifEmpty { null } ?: tr("A command", "Команда")
        val moved get() = when (by) {
            null -> null
            "merge" -> tr("Goes first: the other tasks can't merge until it's done", "Идёт первой: пока она не закончит, другие задачи не могут слиться")
            "deploy" -> tr("Goes first: the others can't install theirs until it's done", "Идёт первой: пока она не закончит, другие не могут установить своё")
            else -> (if (by == "hq") tr("Moved from the general chat", "Место изменил общий чат") else tr("Moved by the project chat", "Место изменил чат проекта")) + (if (why.isNullOrEmpty()) "" else ": " + Markdown.plain(why))
        }
        fun state(now: Long): String {
            val s = if (holds) tr("at work", "работает") else tr("waits", "ждёт"); val m = since?.let { (now - it.toLong()) / 60_000 } ?: 0
            return if (m < 1) s else s + " " + if (m < 60) tr("$m min", "$m мин") else tr("${m / 60} h ${m % 60} min", "${m / 60} ч ${m % 60} мин")
        }
    }
    val holder get() = rows.firstOrNull { it.holds }
    val waiting get() = rows.filter { !it.holds }
    /** Of this task's first command there, from 1; null if it only holds the thing. */
    val place get() = if (holder?.me == true) null else (waiting.indexOfFirst { it.me } + 1).takeIf { it > 0 }

    val title get() = if (!room) tr("In line for $name", "Очередь на $name") else when (lacks?.what) {
        "memory" -> tr("Waits for memory: needs ${size(lacks.need)}, ${size(lacks.free)} free", "Ждёт памяти: нужно ${size(lacks.need)}, свободно ${size(lacks.free)}")
        "disk" -> tr("Waits for disk space: needs ${size(lacks.need)}, ${size(lacks.free)} free", "Ждёт места на диске: нужно ${size(lacks.need)}, свободно ${size(lacks.free)}")
        "cpu" -> tr("Waits: the processors are overloaded", "Ждёт: процессор перегружен")
        else -> tr("Waits for room on the computer", "Ждёт, пока на компьютере освободится место")
    }
    /** On a card. */
    val words: String get() {
        if (room) return title
        val n = waiting.size; val p = place ?: return tr("Uses $name, $n waiting", "Занимает $name, в очереди: $n")
        return tr("In line for $name: $p of $n", "Очередь на $name: $p-е место из $n") + (holder?.let { tr(", now “${it.who}”", ", сейчас «${it.who}»") } ?: "")
    }
    private fun size(n: Double?): String {
        val gb = (n ?: 0.0) / 1_073_741_824; val s = if (gb >= 10 || gb == gb.roundToInt().toDouble()) "${gb.roundToInt()}" else String.format(Locale.ROOT, "%.1f", gb)
        return Language.decimal(s).let { tr("$it GB", "$it ГБ") }
    }
}

/** What a task has made outside its project: a container, a simulator, a server left running. */
@Immutable @Serializable data class MadeThing(val kind: String = "", val id: String = "", val name: String? = null, val state: String? = null, val why: String? = null, val trouble: String? = null) {
    val isGone get() = state == "gone" || state == "removed"
    val title: String get() {
        val own = name?.ifEmpty { null } ?: id
        val what = when (kind) {
            "container" -> tr("container", "контейнер"); "image" -> tr("image", "образ"); "volume" -> tr("volume", "том"); "network" -> tr("network", "сеть")
            "simulator" -> tr("simulator", "симулятор"); "vm" -> tr("virtual machine", "виртуальная машина"); "process" -> tr("process", "процесс"); else -> ""
        }
        return if (what.isEmpty()) own else "$what $own"
    }
    /** Why it's still there, or what becomes of it. */
    fun stands(over: Boolean) = when {
        kind == "elsewhere" -> tr("Not on this computer: Lunokod doesn't remove it", "Не на этом компьютере: Lunokod сам не удаляет")
        state == "kept" -> tr("Stays: ", "Оставлено: ") + Markdown.plain(why.orEmpty())
        state == "used" -> tr("Stays: it was used after the task", "Оставлено: им пользовались после задачи")
        state == "other" -> tr("There's something else under this name now, it stays", "Под этим именем теперь другое, его не трогаем")
        state != null -> tr("Stays", "Оставлено")
        trouble != null -> tr("Couldn't be removed yet: ", "Пока не удалось убрать: ") + trouble
        over -> tr("Will be removed by itself once nobody needs it", "Уберётся само, когда станет не нужно")
        else -> tr("There while the task goes on", "Есть, пока задача идёт")
    }
}
