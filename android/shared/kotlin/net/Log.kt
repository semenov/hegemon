package ai.semenov.hegemon

/** What the connection did lately: whether the socket dropped, a request was repeated, or the computer was slow. Never what was in a message. */
object Log {
    class Line(val at: Long, val text: String)

    private const val limit = 300
    private val kept = ArrayDeque<Line>()

    /** Where it goes besides: `adb logcat -s hegemon`. */
    @Volatile var also: (String) -> Unit = {}

    fun add(text: String) {
        also(text)
        synchronized(kept) {
            kept.addLast(Line(System.currentTimeMillis(), text))
            if (kept.size > limit) kept.removeFirst()
        }
    }

    val lines: List<Line> get() = synchronized(kept) { kept.toList() }
}

/** An error for the log: what kind it is, not its text, which may quote what was read. */
val Throwable.brief: String get() = if (this is RelayError) logged else javaClass.simpleName
