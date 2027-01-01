package ai.semenov.hegemon

/**
 * Types a text out evenly while newer versions of it keep coming (Typing in DictationPanel.swift): a bunch takes about the time until the next one, so the letters never stop and never burst.
 * What has been seen is never dimmed again: the last letters of the version before go on coming up where they were, while the new ones start from nothing. Times in seconds.
 */
class Typing(text: String) {
    private var count = text.length
    private var from = count + EDGE
    /** Of the version before: how long it was, and how far it had come by `start`. */
    private var oldCount = count; private var oldFrom = from
    private var start = 0.0; private var rate = 1.0; private var bunch = 0.35

    private fun typed(now: Double) = minOf(count + EDGE, from + maxOf(0.0, now - start) * rate)
    fun runs(now: Double) = typed(now) < count + EDGE

    /** A new version: what was typed stays typed (corrected in place), the rest follows. */
    fun take(text: String, now: Double, instantly: Boolean = false) {
        val gap = now - start; if (gap < 1.5) bunch = (bunch * 0.7 + gap * 0.3).coerceIn(0.3, 0.7) // longer: a pause
        val done = typed(now)
        oldFrom = done; oldCount = count; count = text.length
        val all = count + EDGE
        from = if (instantly) all else minOf(done, minOf(oldCount, count).toDouble())
        start = now; rate = maxOf(24.0, (all - from) / bunch)
    }

    /** How much of a letter is seen, 0 to 1. */
    fun seen(i: Int, now: Double): Float {
        if (i >= count) return 0f
        val n = typed(now)
        return (((if (i < oldCount) maxOf(n, oldFrom + n - from) else n) - i) / EDGE).coerceIn(0.0, 1.0).toFloat()
    }
    /** All the letters before this one are there. */
    fun solid(now: Double): Int { var i = count; while (i > 0 && count - i < 400 && seen(i - 1, now) < 1f) i--; return i }

    companion object { /** The newest letters come up softly, over this many. */ private const val EDGE = 4.0 }
}
