package ai.semenov.hegemon

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant
import java.time.ZonedDateTime

class HomeTest {
    private val now = Instant.parse("2026-03-20T12:00:00Z")
    private fun ago(days: Long) = now.minusSeconds(days * 86_400).toString()
    private fun chat(p: String, days: Long, pinned: Boolean = false, archived: Boolean = false, preview: String? = null) = ChatRow("c-$p", p, p, ago(days), pinned = pinned, archived = archived, preview = preview)
    private fun names(e: List<Entry>) = e.map { it.name }

    @Test fun places() {
        val h = Home(listOf(ChatRow("g", "", updated = ago(0)), chat("old", 30), chat("late", 1), chat("pinned", 40, pinned = true), chat("done", 2, archived = true)),
            listOf(Project("late", modified = ago(0)), Project("files", modified = ago(0)), Project("joined", connected = ago(3), modified = ago(90)), Project("done")), now)
        assertEquals(listOf("pinned", "late", "joined"), names(h.recent)) // files changed without a word aren't recent
        assertEquals(listOf("files", "old"), names(h.rest))
        assertEquals(listOf("done"), names(h.archived))
        assertEquals(6, h.total); assertFalse(h.few)
        assertTrue(Home(listOf(ChatRow("g", "")), listOf(Project("one")), now).few)
    }

    @Test fun search() {
        val h = Home(listOf(chat("garden", 3), chat("big-garden", 2), chat("mygarden", 1), chat("shed", 1, preview = "The garden is dry"), chat("gardens", 0, archived = true)), listOf(Project("roof", description = "Over the Garden"), Project("car")), now)
        assertEquals(listOf("garden", "gardens", "big-garden", "mygarden", "roof", "shed"), names(h.find(" Garden ")))
        assertTrue(h.find("arden is").isEmpty())
        assertTrue(wordStarts("покрасить калитку", "калит")); assertFalse(wordStarts("покрасить", "красить"))
    }

    @Test fun projectNames() {
        assertEquals("my-new_app.2", ProjectName.slug("  My New_App.2! "))
        assertFalse(ProjectName.valid(ProjectName.slug("Сад"))); assertFalse(ProjectName.valid("-a")); assertTrue(ProjectName.valid("a"))
        assertTrue(ProjectName.validFree("Мой сад")); assertFalse(ProjectName.validFree("a/b") || ProjectName.validFree(" ") || ProjectName.validFree("~x"))
        assertEquals("a%20%D0%B1%2F", encoded("a б/"))
    }

    @Test fun tasks() {
        val five = ZonedDateTime.parse("2026-03-20T04:59:00Z")
        assertEquals("2026-03-19T05:00:00Z", Instant.ofEpochMilli(Home.dayStart(five)).toString())
        assertEquals("2026-03-20T05:00:00Z", Instant.ofEpochMilli(Home.dayStart(five.plusMinutes(1))).toString())
        fun t(id: String, room: String? = null) = Todo(id, chat = "c", running = room != null, room = room)
        assertEquals(listOf(2, 1, 1), Home.works(listOf(t("a", "r"), t("b"), t("d", "r"), t("e"))).map { it.size })
        // A chat whose title is its task's isn't at work itself
        val c = ChatRow("c", "p", status = "working", activity = "Paint")
        assertFalse(c.atWork(listOf(Todo("a", title = "Paint")))); assertTrue(c.atWork(emptyList())); assertTrue(c.copy(activity = null).atWork(listOf(Todo("a", title = "Paint"))))
    }

    @Test fun whatTheListHoldsBesideTheRows() {
        val l = ListState.of(example("list").obj("message")!!)!!
        assertEquals(listOf("q-1"), l.waiting.filter { it.task == "todo-ask" }.map { it.id })
        assertTrue(l.inbox.any { it.waits })
        assertEquals("claude", l.start?.engine)
        assertNull(l.general); assertEquals("Shed", l.row("chat-2")?.name)
    }

    // Without dates: Android writes those, and it isn't here
    private fun card(rest: String, at: Long = 1_000_000_000) = UsageCard(ListState.of(parse("""{"rev":1,"chats":[],$rest}"""))!!.agents, at)

    @Test fun usage() {
        val none = card(""""agents":[{"id":"claude","state":"signed_out"}]""")
        assertTrue(none.gauges.isEmpty()); assertEquals(listOf("Claude Code"), none.out)
        val one = card(""""agents":[{"id":"claude","state":"ready"}],"forecast":[{"pool":"Claude","used":0.42,"minutes":300,"state":"lasts"},{"pool":"Claude","used":0.9,"minutes":10080,"state":"short"}]""")
        assertEquals(1, one.gauges.size); assertEquals(Theme.attention, one.verdict.second)
        // The time it was reset at has passed: what was used before says nothing now
        assertNull(card(""""agents":[{"id":"claude","state":"ready"}],"forecast":[{"pool":"Claude","used":1,"minutes":300,"resets":1000}]""").gauges[0].worst?.used)
        // No forecast yet: as each agent told it, not Claude's odd windows
        val raw = card(""""agents":[{"id":"claude","state":"ready"},{"id":"antigravity","state":"ready"}],"forecast":[],"limits":{"unifiedWindows":{"five_hour":{"utilization":0.38},"seven_day":{"utilization":0.21},"overage":{"utilization":1}}},"antigravity":{"windows":[{"used":0.2,"minutes":300,"group":"gemini"},{"used":0.6,"minutes":300,"group":"others"}]}""")
        assertEquals(listOf("38%", "60%"), raw.gauges.map { it.inside }); assertEquals(2, raw.gauges[1].parts.size)
        assertEquals("<1%", UsageCard.percent(0.004)); assertEquals("100%", UsageCard.percent(1.0))
    }

    /** The statistics have a model's id. */
    @Test fun modelNames() {
        val m = Models(listOf(ModelInfo("default", "claude-opus-5-6", "Default"), ModelInfo("cx:gpt-6.2-sol", displayName = "GPT-6.2 Sol")))
        assertEquals(listOf("Opus 5.6", "Haiku 5.5", "GPT-6.2 Sol", "none"), listOf("claude-opus-5-6", "claude-haiku-5-5", "cx:gpt-6.2-sol", "none").map(m::named))
    }
}
