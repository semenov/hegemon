package ai.semenov.hegemon

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NotesTest {
    private val minute = 60_000L
    private val hour = 60 * minute

    @Test fun lateOnesAreSaidOfOnlyWhenItComesAgain() {
        var l = Late().came(0, 300)
        assertFalse(l.toTell)
        l = l.came(hour, hour + 20 * minute) // a tunnel perhaps
        assertFalse(l.toTell)
        l = l.came(hour, hour + 21 * minute) // held back together with the one before
        assertFalse(l.toTell)
        l = l.came(5 * hour, 6 * hour)
        assertTrue(l.toTell)
        assertEquals(l, Late.of(l.toString()))
        l = l.told()
        assertFalse(l.toTell)
        assertTrue(l.came(24 * hour, 25 * hour).toTell)
    }

    @Test fun aWrongClockIsNoLateness() {
        for (off in listOf(-26 * hour, 26 * hour)) {
            var l = Late()
            for (i in 1..12L) l = l.came(i * 3 * hour, i * 3 * hour + off + 400 * i)
            assertFalse(l.toTell)
            for (i in 13..14L) l = l.came(i * 3 * hour, i * 3 * hour + off + 10 * minute)
            assertTrue(l.toTell)
        }
    }

    @Test fun longAgoCountsNoMore() {
        val l = Late().came(0, 1).came(hour, hour + 10 * minute).came(24 * 9 * hour, 24 * 9 * hour + 10 * minute)
        assertFalse(l.toTell)
        assertEquals(Late(), Late.of("rubbish"))
    }

    /** As the server's: TestNoPushAboutTheScreen. */
    @Test fun whatThePageShows() {
        val note = PushNote("a", "b", chat = "c1", task = "t1", entry = "t/c1/t1")
        assertTrue(Place(chat = "c1").shows(note))
        assertTrue(Place(task = "t1").shows(note))
        assertTrue(Place(entry = "t/c1/t1").shows(note))
        assertFalse(Place(task = "t2").shows(note))
        assertFalse(Place(chat = "c2").shows(note))
        assertFalse(Place().shows(PushNote("a", "b")))
        assertFalse(Place(task = "t1").shows(PushNote("a", "b", chat = "c1")))
    }

    @Test fun aTapLeadsToThePage() {
        assertEquals(Route.Task("c", "t"), Place("c", "t", "e").route)
        assertEquals(Route.Waiting("e"), Place("c", null, "e").route)
        assertEquals(Route.Chat("c"), Place("c").route)
        assertEquals(null, Place().route)
        for (r in listOf(Route.Task("c", "t"), Route.Waiting("e"), Route.Chat("c"))) assertTrue(r.place.shows(PushNote("", "", "c", "t", "e")))
        assertFalse(Route.Home.place.shows(PushNote("", "")))
    }
}
