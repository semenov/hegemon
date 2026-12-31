package ai.semenov.hegemon

import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** The list beside the chat, on a computer's screen. */
class BesideTest {
    private val a = Route.Chat("a"); private val b = Route.Chat("b"); private val home = Route.Home

    @Test fun fromTheList() {
        assertEquals(listOf(home, b), Pages.aside(listOf(home, a, Route.Search("a")), b)) // a chat takes the place of all
        assertEquals(listOf(home, a, Route.Settings), Pages.aside(listOf(home, a), Route.Settings)) // the rest lies over the chat
        assertEquals(listOf(home, a, Route.Inbox), Pages.aside(listOf(home, a, Route.Settings, Route.Devices), Route.Inbox))
        assertEquals(listOf(home, Route.Inbox), Pages.aside(listOf(home, Route.Settings), Route.Inbox))
        assertEquals(listOf(home, Route.Settings), Pages.aside(listOf(home), Route.Settings))
    }

    @Test fun leaving() {
        val open = listOf(a, Route.Settings, Route.Devices)
        assertEquals(listOf(Leaving.Stays, Leaving.Close, Leaving.Back), open.map { Leaving.of(open, it) })
        assertEquals(Leaving.Close, Leaving.of(listOf(Route.Settings), Route.Settings))
    }

    @Test fun columns() {
        assertEquals(310.dp, listWide(760.dp)); assertEquals(390.dp, listWide(2000.dp))
        assertFalse(tasksFit(920.dp, false)); assertTrue(tasksFit(920.dp, true)) // no flicker at the edge
        assertEquals(340.dp, tasksWide(940.dp)); assertEquals(420.dp, tasksWide(2000.dp))
    }
}
