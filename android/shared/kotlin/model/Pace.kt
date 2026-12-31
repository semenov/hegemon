package ai.semenov.hegemon

/**
 * How often a growing answer is drawn. A phone that manages it draws at each frame, the newest letters coming in softly; one that's late with its frames
 * goes without the softness, then draws at every second frame, then at every fourth: the words come as fast as ever, and scrolling stays smooth.
 */
class Pace {
    var level = 0; private set
    val fade get() = level == 0
    private var last = 0L
    private var drawn = 0L
    private var frame = 0
    private var late = 0.0
    private var good = 0
    /** How many good frames it takes to try the better level again: more each time that turned out too much. */
    private var trust = 240

    /** At a frame's time in ns: seconds since the words last grew if they're to grow now, else null. */
    fun step(now: Long): Double? {
        if (last == 0L) { last = now; drawn = now; return null }
        val took = now - last
        last = now
        val slow = took > LATE
        late = late * 0.92 + if (slow) 0.08 else 0.0
        good = if (slow) 0 else good + 1
        if (late > 0.35 && level < 3) { level++; late = 0.0; good = 0 }
        else if (good >= trust && level > 0) { level--; good = 0; trust = minOf(trust * 2, 4000) }
        frame++
        if (level >= 2 && frame % (if (level == 2) 2 else 4) != 0) return null
        return ((now - drawn) / 1e9).also { drawn = now }
    }
    private companion object { const val LATE = 25_000_000L } // a frame of 60 a second was missed; 120 isn't asked of anybody
}
