package ai.semenov.hegemon

import java.text.SimpleDateFormat
import java.time.DayOfWeek
import java.time.LocalDate
import java.util.Locale
import java.util.TimeZone
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/** What the limits' forecast says, amounts, the tasks' pace, and the chart of finished tasks. */
class UsageTest {
    private val zone = TimeZone.getDefault()
    private val write = Language.write
    @Before fun english() { Language.write = { t, at -> SimpleDateFormat(mapOf("dMMMM" to "MMMM d", "Hmm" to "HH:mm")[t] ?: t, Locale.ENGLISH).format(at) }; TimeZone.setDefault(TimeZone.getTimeZone("Europe/Berlin")); Language.set(Language.Choice.English, system = false) }
    @After fun back() { Language.write = write; TimeZone.setDefault(zone); Language.set(Language.Choice.System, system = false) }

    private val now = System.currentTimeMillis(); private val s = now / 1000.0
    private fun week(state: String?, used: Double = 0.4, ends: Double? = null, lately: Double? = null, slower: Boolean = false, cap: Int? = null, pool: String = "Claude") =
        LimitWindow(pool, null, used, s + 3 * 86400, 10080, state, ends, lately, slower, null, cap, s)

    @Test fun amounts() {
        assertEquals("850 1.2K 317K 1M 1.2M 125M 1.2B", listOf(850.0, 1_240.0, 317_000.0, 999_600.0, 1_240_000.0, 125e6, 1.2e9).joinToString(" ", transform = Amount::compact))
        assertEquals("1\u202F234\u202F567", Amount.exact(1_234_567.0)); assertEquals("12", Amount.exact(12.0))
        assertEquals("$0.00, < $0.0001, $0.0050, $12.35", listOf(0.0, 0.00001, 0.005, 12.349).joinToString(transform = Amount::usd))
        val r = UsageRow("x", 5, mapOf("total" to 1500.0, "usd" to 2.0), mapOf("total" to 4))
        assertEquals("≥ 1.5K", r.compact("total")); assertEquals("$2.00", r.compact("usd")); assertEquals("—", r.compact("input"))
        Language.set(Language.Choice.Russian, system = false); assertEquals("1,2\u00A0млн", Amount.compact(1_240_000.0))
    }

    @Test fun forecast() {
        assertTrue(week("lasts").words(now).startsWith("Lasts until it resets ")); assertTrue(week("lasts", lately = s + 86400).words(now).startsWith("At the pace of the last day"))
        assertTrue(week("short", ends = s + 86400).words(now).endsWith(", 48 h before it resets") || week("short", ends = s + 86400).words(now).endsWith(", 2 days before it resets"))
        assertTrue(week("short", ends = s + 20).words(now).startsWith("Runs out any minute")); assertTrue(week("short", ends = s + 86400, slower = true).words(now).endsWith("At the pace of the last day it lasts"))
        assertTrue(week("capped", cap = 80).words(now).startsWith("Tasks have reached 80%")); assertTrue(week("stops", ends = s + 86400, cap = 60).words(now).contains("pause at 60%"))
        // Words that name the reset leave no line for it
        assertNull(week("lasts").reset(now)); assertTrue(week("short", ends = s + 86400).reset(now)!!.startsWith("Resets "))
        val five = LimitWindow("Claude", null, 0.2, s + 90 * 60 + 5, 300, "short", s + 3600)
        assertTrue(five.reset(now)!!.endsWith(" · in 1 h 30 min")); assertEquals("5-hour limit", five.title); assertEquals("This week", week(null).title)
        assertEquals("over", five.at(now + 2 * 3600_000L).state); assertNull(five.at(now + 2 * 3600_000L).known)
        assertEquals("a hold that has passed", "paced", week("held", ends = s + 60).at(now + 61_000).state)
    }

    @Test fun whoFirst() {
        fun a(e: Engine, state: String, vararg w: LimitWindow) = Agent(e, state, false, if (w.isEmpty()) emptyList() else listOf(w.toList()))
        val all = AgentsNow(listOf(a(Engine.Claude, "ready", week("lasts")), a(Engine.Codex, "ready", week("short", ends = s + 60, pool = "Codex")), a(Engine.OpenCode, "signed_out"), a(Engine.Antigravity, "absent")))
        assertEquals(listOf(Engine.OpenCode, Engine.Codex, Engine.Claude), all.here.map { it.engine }); assertEquals(1, all.absent.size)
        assertEquals("Won't last until the reset: Codex", all.verdict.first)
        assertEquals("The limits will last", AgentsNow(listOf(a(Engine.Claude, "ready", week("held", ends = s + 60)))).verdict.first)
        assertFalse(AgentsNow(Engine.entries.map { a(it, "unknown") }).known)
        assertEquals("the one with trouble, not the longest", 300, listOf(week("lasts"), LimitWindow("Claude", minutes = 300, state = "full")).main?.minutes)
    }

    @Test fun pace() {
        assertNull(TaskPace(cap = 100).ceiling); assertNull(TaskPace(cap = 0).ceiling); assertEquals(75, TaskPace(cap = 75).ceiling)
        assertEquals(listOf(100, 90, 80, 75, 70), TaskPace.steps(75).take(5)); assertEquals("the week", TaskPace.of(listOf(week(null)))); assertNull(TaskPace.of(listOf(LimitWindow(minutes = 300))))
        assertEquals("one at a time", PaceWait(turn = true).short)
        val w = PaceWait(until = now + 3600_000.0, used = 50, due = 40)
        assertTrue(w.words.startsWith("50% is used, at an even pace it would be 40%. New tasks go on")); assertTrue(w.short.startsWith("waits till about "))
    }

    @Test fun chart() {
        fun at(day: String, hour: Int) = LocalDate.parse(day).atTime(hour, 0).atZone(TimeZone.getDefault().toZoneId()).toInstant().toEpochMilli()
        assertEquals("the day begins at five", LocalDate.parse("2026-12-23"), TaskDays.of(at("2026-12-24", 4)))
        val all = TaskDays(listOf(TaskDays.Day("2026-12-24", 3, mapOf("a" to 2, "b" to 1)), TaskDays.Day("2026-12-23", 4, mapOf("b" to 4)), TaskDays.Day("2026-11-30", 1, mapOf("a" to 1)), TaskDays.Day("odd", 9)))
        val d = DoneDays(all, null, at("2026-12-24", 12), DayOfWeek.MONDAY)
        val days = d.bars(DoneScale.Days); assertEquals(40, days.size); assertEquals("4 3", days.takeLast(2).joinToString(" ") { "${it.n}" })
        val weeks = d.bars(DoneScale.Weeks); assertEquals("2026-12-21 7", weeks.last().let { "${it.start} ${it.n}" }); assertEquals(1, weeks[weeks.size - 4].n)
        assertEquals("1 7", d.bars(DoneScale.Months).takeLast(2).joinToString(" ") { "${it.n}" })
        assertEquals(7, d.week); assertEquals(8, d.total); assertEquals(listOf("b", "a"), all.projects)
        assertEquals("today comes from the list", listOf(4, 5), d.lately(5).takeLast(2)); assertEquals(14, d.lately(5).size)
        assertEquals(at("2026-12-25", 5), d.end(LocalDate.parse("2026-12-24"), DoneScale.Days)); assertEquals(at("2026-12-28", 5), d.end(LocalDate.parse("2026-12-21"), DoneScale.Weeks))
        assertEquals(mapOf("a" to 2, "b" to 5), d.projects(null, DoneScale.Weeks))
        assertEquals("only one project's", 3, DoneDays(all, "a", at("2026-12-24", 12)).total)
        assertEquals("Today, December 24", d.name(LocalDate.parse("2026-12-24"), DoneScale.Days)); assertEquals("This week, December 21 – 27", d.name(LocalDate.parse("2026-12-21"), DoneScale.Weeks))
        assertEquals("q=a+b&project=&before=5".replace("+", encoded(" ")), DoneAsk("a b", null, 5).query)
    }
}
