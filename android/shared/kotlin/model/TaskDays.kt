package ai.semenov.hegemon

import androidx.compose.runtime.mutableStateMapOf
import java.io.IOException
import java.time.DayOfWeek
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeParseException
import java.time.temporal.ChronoUnit
import java.time.temporal.TemporalAdjusters
import java.time.temporal.WeekFields
import java.util.Date
import java.util.Locale
import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// How many tasks were done, by days, weeks and months, and how they went (DoneChart.swift, DoneStats.swift). The computer counts, over all of them.

/** What pages ask for by its address: shown as it was the last time until the answer comes. */
class Answers<T>(private val store: Store, private val type: DeserializationStrategy<T>) {
    private val all = mutableStateMapOf<String, T>()
    operator fun get(path: String): T? = all[path]
    /** What's wrong, if it didn't come. */
    suspend fun ask(path: String): String? = try { all[path] = store.call("GET", path, timeout = 40_000).read(type) ?: return tr("The computer's answer couldn't be read.", "Не удалось прочитать ответ компьютера."); null } catch (e: IOException) { e.shown }
}

@Serializable data class TaskDays(val days: List<Day> = emptyList()) {
    /** `day`: "2026-12-24", from 5:00 to 5:00. */
    @Serializable data class Day(val day: String = "", val n: Int = 0, val projects: Map<String, Int> = emptyMap())
    /** Every project with finished tasks, the most first. */
    val projects: List<String> get() = sum(days.map { it.projects }).entries.sortedWith(compareBy({ -it.value }, { it.key.lowercase() })).map { it.key }

    companion object {
        fun path(q: String = "") = "/api/tasks/days?tz=${encoded(ZoneId.systemDefault().id)}&q=${encoded(q)}"
        fun date(s: String): LocalDate? = try { LocalDate.parse(s) } catch (_: DateTimeParseException) { null }
        fun sum(all: List<Map<String, Int>>): Map<String, Int> = HashMap<String, Int>().also { m -> for (x in all) for ((k, n) in x) m[k] = (m[k] ?: 0) + n }
        /** The day begins at five. */
        fun of(at: Long): LocalDate = Instant.ofEpochMilli(at).atZone(ZoneId.systemDefault()).minusHours(5).toLocalDate()
        fun words(template: String, d: LocalDate) = Language.date(template, Date.from(d.atTime(12, 0).atZone(ZoneId.systemDefault()).toInstant()))
    }
}

/** A bar of the chart: a day, a week or a month, by its first day. */
class DoneBar(val start: LocalDate, val n: Int)
enum class DoneScale {
    Days, Weeks, Months;
    val title get() = when (this) { Days -> tr("Days", "Дни"); Weeks -> tr("Weeks", "Недели"); Months -> tr("Months", "Месяцы") }
}

/** The computer's days on this device's calendar: every day has its place, those with nothing done too. `project`: only its tasks. */
class DoneDays(all: TaskDays, project: String?, now: Long, private val monday: DayOfWeek = WeekFields.of(Locale.getDefault()).firstDayOfWeek) {
    private val days = all.days.mapNotNull { d -> TaskDays.date(d.day)?.let { it to d } }.toMap()
    private val counts = days.mapValues { (_, d) -> if (project == null) d.n else d.projects[project] ?: 0 }.filterValues { it > 0 }
    val today = TaskDays.of(now)
    private val earliest = counts.keys.minOrNull() ?: today

    fun start(d: LocalDate, s: DoneScale): LocalDate = when (s) { DoneScale.Days -> d; DoneScale.Weeks -> d.with(TemporalAdjusters.previousOrSame(monday)); DoneScale.Months -> d.withDayOfMonth(1) }
    private fun step(d: LocalDate, s: DoneScale, n: Long) = when (s) { DoneScale.Days -> d.plusDays(n); DoneScale.Weeks -> d.plusWeeks(n); DoneScale.Months -> d.plusMonths(n) }

    /** The bar with the first task: what's before it is only there to fill the width. */
    fun first(s: DoneScale) = start(earliest, s)
    /** From the first task, or further back to fill the screen, up to now. */
    fun bars(s: DoneScale): List<DoneBar> {
        val sums = HashMap<LocalDate, Int>(); for ((d, n) in counts) { val at = start(d, s); sums[at] = (sums[at] ?: 0) + n }
        val from = first(s); val now = start(today, s)
        val out = ArrayList<DoneBar>()
        while (true) { val at = step(now, s, -out.size.toLong()); if (at < from && out.size >= LEAST) break; out += DoneBar(at, sums[at] ?: 0) }
        return out.reversed()
    }

    fun count(d: LocalDate) = counts[d] ?: 0
    /** When a bar's time ends: at 5:00 after its last day. */
    fun end(d: LocalDate, s: DoneScale) = step(d, s, 1).atTime(5, 0).atZone(ZoneId.systemDefault()).toInstant().toEpochMilli()
    val week get() = (0L..6L).sumOf { count(today.minusDays(it)) }
    val total get() = counts.values.sum()
    /** A bar's projects; null: the one going on now. Of all projects, also when only one is shown. */
    fun projects(d: LocalDate?, s: DoneScale): Map<String, Int> { val at = d ?: start(today, s); return TaskDays.sum(days.filterKeys { start(it, s) == at }.values.map { it.projects }) }
    /** The last two weeks, `n` finished in the day going on: that the list tells, the days are asked for more seldom. */
    fun lately(n: Int) = (13L downTo 1L).map { count(today.minusDays(it)) } + n

    // Words

    /** Below a bar: "Thu" and "24"; a week's first day, "21" and "Dec"; "Dec" and the year. */
    fun label(d: LocalDate, s: DoneScale) = when (s) {
        DoneScale.Days -> TaskDays.words("EEE", d) to "${d.dayOfMonth}"
        DoneScale.Weeks -> "${d.dayOfMonth}" to TaskDays.words("LLL", d)
        DoneScale.Months -> TaskDays.words("LLL", d) to "${d.year}"
    }
    fun name(d: LocalDate, s: DoneScale): String {
        val now = d == start(today, s)
        return when (s) {
            DoneScale.Days -> { val day = TaskDays.words("dMMMM", d)
                if (now) tr("Today, $day", "Сегодня, $day") else if (ChronoUnit.DAYS.between(d, today) == 1L) tr("Yesterday, $day", "Вчера, $day") else TaskDays.words("EEEEdMMMM", d).capital }
            DoneScale.Weeks -> { val last = d.plusDays(6); val from = TaskDays.words("dMMMM", d); val to = TaskDays.words("dMMMM", last)
                val days = if (d.month == last.month) tr("$from – ${last.dayOfMonth}", "${d.dayOfMonth}–$to") else "$from – $to"
                if (now) tr("This week, $days", "Эта неделя, $days") else days }
            DoneScale.Months -> TaskDays.words("LLLLy", d).let { if (now) tr("This month, $it", "Этот месяц, $it") else it.capital }
        }
    }
    private val String.capital get() = replaceFirstChar { it.uppercase() }
    private companion object { const val LEAST = 40 }
}

/** How the tasks go. Times in ms; what would say what's usual is 0 or missing while too few are done. */
@Serializable data class TaskStats(val since: String = "", val done: Int = 0, val total: Double = 0.0, val queue: Double = 0.0, val work: Double = 0.0, val low: Double = 0.0, val high: Double = 0.0,
    val weeks: List<Week> = emptyList(), val parts: Parts? = null, @SerialName("merge_since") val mergeSince: String? = null, val agents: Double = 0.0, val clock: Double = 0.0, val most: Int = 0,
    @SerialName("best_done") val bestDone: Best? = null, @SerialName("best_hours") val bestHours: Best? = null, val longest: Best? = null, val asked: Int = 0, val broke: Int = 0, val reopened: Int = 0,
    val projects: List<Row> = emptyList(), val models: List<Row> = emptyList()) {
    @Serializable data class Week(val week: String = "", val n: Int = 0, val total: Double = 0.0)
    @Serializable data class Parts(val queue: Double = 0.0, val work: Double = 0.0, val merge: Double = 0.0, val you: Double = 0.0, val other: Double = 0.0)
    @Serializable data class Best(val n: Double = 0.0, val day: String = "")
    @Serializable data class Row(val name: String = "", val n: Int = 0, val work: Double = 0.0)

    companion object {
        /** As on the computer: with fewer nothing is said of what's usual. */
        const val enough = 10
        fun path(days: Int) = "/api/tasks/stats?tz=${encoded(ZoneId.systemDefault().id)}&days=$days&week=${WeekFields.of(Locale.getDefault()).firstDayOfWeek.value % 7}"
    }
}
