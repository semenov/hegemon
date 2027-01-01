package ai.semenov.hegemon

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** The words of a dictation as they're typed out: what has been seen never goes back. */
class TypingTest {
    @Test fun whatIsSeenStaysSeen() {
        val said = listOf("", "Купить", "Купить новые шины", "Купить новые шины для гор", "Купить новые шины для городского велосипеда.")
        for (every in listOf(0.05, 0.2, 0.64)) { // sooner than the last bunch is typed, too
            val t = Typing(""); var now = 100.0; val most = FloatArray(80); var had = 0
            for (s in said) {
                // The new version may be on the screen for a frame before the typing hears of it
                for (i in had until s.length) assertEquals(0f, t.seen(i, now))
                t.take(s, now); had = s.length
                val until = now + every
                while (now < until) { for (i in s.indices) t.seen(i, now).let { assertTrue("$every: letter $i of «$s»: ${most[i]} → $it", it >= most[i] - 0.001f); most[i] = it }; now += 1 / 90.0 }
            }
            now += 2
            assertTrue(!t.runs(now)); assertEquals(said.last().length, t.solid(now))
        }
    }
    @Test fun aBunchTakesItsTimeAndACorrectionNone() {
        val t = Typing("Раз два"); assertEquals(7, t.solid(0.0)); assertTrue(!t.runs(0.0)) // turned in the middle: all of it is there
        t.take("Раз два три", 10.0); assertEquals(7, t.solid(10.0)); assertEquals(0f, t.seen(7, 10.0)); assertTrue(t.runs(10.1)); assertTrue(!t.runs(10.8))
        t.take("Раз, да три", 11.0); assertEquals(11, t.solid(11.0))
        t.take("Раз", 12.0); assertEquals(3, t.solid(12.0)); assertEquals(0f, t.seen(3, 12.0))
        t.take("Раз два три", 13.0, instantly = true); assertEquals(11, t.solid(13.0))
    }
}
