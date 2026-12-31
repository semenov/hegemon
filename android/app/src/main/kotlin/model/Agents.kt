package ai.semenov.hegemon

import androidx.compose.ui.graphics.Color
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.doubleOrNull
import java.util.Date
import kotlin.math.max
import kotlin.math.roundToInt

/** The agents' programs. */
enum class Engine(val tag: String, val title: String) {
    Claude("claude", "Claude"), Codex("codex", "Codex"), OpenCode("opencode", "OpenCode"), Antigravity("antigravity", "Antigravity");
    val program get() = if (this == Claude) "Claude Code" else title
    /** The subscriptions its work is counted under. */
    val pools get() = when (this) { Claude -> listOf("Claude"); Codex -> listOf("Codex"); OpenCode -> listOf("OpenCode Go"); Antigravity -> listOf("Antigravity · gemini", "Antigravity · others") }
    companion object {
        fun of(tag: String?) = entries.firstOrNull { it.tag == tag }
        /** Whose a subscription is. */
        fun paying(pool: String) = if (pool == "OpenRouter") OpenCode /* until Dec 31 */ else entries.firstOrNull { pool in it.pools }
        /** Whose a model is, by its value. */
        fun running(model: String) = when (model.substringBefore(':', "")) { "or", "go" -> OpenCode; "cx" -> Codex; "ag" -> Antigravity; else -> Claude }
        /** Said wherever Antigravity can be picked (docs/engines.md). */
        val googleKeeps get() = tr("Google keeps these conversations, its people may read them, and they're used to improve its products. Better not for private code.",
            "Google хранит эти разговоры, их могут читать его сотрудники, и по ним улучшают его продукты. Для закрытого кода лучше не брать.")
    }
}

/** An agent as the computer found it, with what's used of its limits: a pool for each limit of its own (Antigravity has two). */
class Agent(val engine: Engine, val state: String, val metered: Boolean, val pools: List<List<LimitWindow>>, /** The subscription, by its own name. */ val plan: String? = null, /** When it has to be signed in to anew, unix ms. */ private val signInEnds: Double? = null,
    /** What to type for it in a terminal there. */ val program: String? = null) {
    val ready get() = state == "ready"
    fun at(now: Long) = Agent(engine, state, metered, pools.map { p -> p.map { it.at(now) } }, plan, signInEnds, program)
    /** Its sign-in ends in days: by which day. It may end up to three days before the one named. */
    fun endsSoon(now: Long) = signInEnds?.toLong()?.takeIf { ready && it - now < 6 * 86400_000L }

    @Serializable private data class Sent(val id: String, val state: String = "unknown", val metered: Boolean = false, val plan: String? = null, @SerialName("signin_ends") val signInEnds: Double? = null, val program: String? = null)

    companion object {
        /** All four, in one order; one the computer hasn't told of is "unknown". */
        fun all(rest: Map<String, JsonElement>): List<Agent> {
            val said = (rest["agents"] as? JsonArray).readRows(Sent.serializer()).associateBy { it.id }
            val windows = (rest["forecast"] as? JsonArray).readRows(LimitWindow.serializer()).groupBy { it.pool }
            return Engine.entries.map { e ->
                val a = said[e.tag]; val metered = a?.metered == true
                Agent(e, a?.state ?: "unknown", metered, if (metered) emptyList() else e.pools.mapNotNull { windows[it] ?: untold(it, rest).ifEmpty { null } }, a?.plan?.ifEmpty { null }, a?.signInEnds, a?.program)
            }
        }

        /** While the computer has no forecast: only what's used and when it resets, as each agent told it. */
        private fun untold(pool: String, rest: Map<String, JsonElement>): List<LimitWindow> {
            fun of(key: String) = ((rest[key] as? JsonObject)?.get("windows") as? JsonArray).readRows(LimitWindow.serializer())
            return when (pool) {
                "Claude" -> ((rest["limits"] as? JsonObject)?.get("unifiedWindows") as? JsonObject).orEmpty().toSortedMap().mapNotNull { (k, w) ->
                    val used = ((w as? JsonObject)?.get("utilization") as? JsonPrimitive)?.doubleOrNull ?: return@mapNotNull null
                    if (k != "five_hour" && !k.startsWith("seven_day")) return@mapNotNull null
                    LimitWindow(pool, k.substringAfter("seven_day_", "").ifEmpty { null }, used, (w["resetsAt"] as? JsonPrimitive)?.doubleOrNull, if (k == "five_hour") 300 else 10080)
                }
                "Codex" -> of("codex")
                "OpenCode Go" -> of("go")
                else -> of("antigravity").filter { pool == "Antigravity · " + (it.group ?: "gemini") }.map { it.copy(group = null) }
            }
        }
    }
}

/** A window of a subscription's limit with the computer's forecast (docs/protocol.md, Limits; UsageForecast in UsageView.swift). Times in unix seconds. */
@Serializable data class LimitWindow(val pool: String = "", val group: String? = null, val used: Double = 0.0, val resets: Double? = null, val minutes: Int? = null, val state: String? = null, val ends: Double? = null, val lately: Double? = null,
    val slower: Boolean = false, val old: Double? = null, /** The ceiling for tasks, in percent. */ val cap: Int? = null, /** When it was measured. */ @SerialName("at") val measured: Double = 0.0) {
    /** As it is now, if nothing was heard since: the computer sends it only when it changes. */
    fun at(now: Long): LimitWindow {
        val t = now / 1000.0
        val s = if (resets != null && resets > 0 && resets <= t) "over" else if (used >= 1) "full" else if (state != null && old != null && t > old) "stale" else if (state == "held" && ends != null && ends <= t) "paced" else state
        return if (s == state) this else copy(state = s, ends = null, lately = null, slower = false)
    }
    /** Null once it has reset: the number was the old window's. */
    val known get() = used.takeIf { state != "over" }
    val short get() = (minutes ?: 300) < 24 * 60
    /** Everybody's, not one model's own. */
    val common get() = group.isNullOrEmpty()
    val resetsAt get() = resets?.takeIf { it > 0 }?.let { (it * 1000).toLong() }
    val unused get() = state == "unused" || state == "over" || state == null && used <= 0

    /** How much it asks to be looked at: 4 used up, 3 ends too early, 2 may end, 1 is close. */
    val trouble get() = when (state) { "full" -> 4; "short" -> if (slower) 2 else 3; "tight" -> if (lately == null) 1 else 2; else -> if (lately == null) 0 else 2 }
    /** There's enough till the reset, also where only because the tasks are held back. */
    val lasts get() = state == "lasts" || state == "held" || state == "paced" || state == "stops" || state == "capped"
    val color get() = if (trouble >= 3) Theme.attention else if (trouble > 0 || state == "capped") Theme.yellow else Theme.accent
    /** Without a forecast a ring alone has to warn. */
    val ring get() = if (trouble > 0 || lasts) color else if (used >= 0.8) Theme.attention else if (short && used >= 0.5) Theme.yellow else Theme.accent

    val name: String get() {
        val long = when (minutes) { 300 -> tr("5 hours", "5 часов"); 1440 -> tr("Day", "День"); 10080 -> tr("Week", "Неделя"); 43200 -> tr("Month", "Месяц"); else -> null }
        return listOfNotNull(long, group?.ifEmpty { null }).joinToString(" · ").ifEmpty { tr("Limit", "Лимит") }
    }
    /** For a small place. */
    val tag: String get() = ((minutes ?: 0) / 1440).let { if (it == 7) tr("wk", "нед.") else if (it >= 28) tr("mo", "мес.") else tr("$it d", "$it дн") }
}

/** A ring: how much is used of an agent's session, or of a longer window that would stop it sooner. */
class Gauge(val engine: Engine, val parts: List<Part>, val metered: Boolean = false) {
    class Part(val of: LimitWindow?, val color: Color = of?.ring ?: Theme.accent) {
        val used get() = of?.known
        /** Which window it is, when it isn't the session. */
        val tag get() = of?.takeIf { !it.short }?.tag
        companion object {
            fun of(windows: List<LimitWindow>): Part {
                val all = windows.filter { it.common }; val session = all.find { it.short }; val long = all.filter { !it.short && it.known != null }.maxByOrNull { it.used }
                return Part(if (long != null && (session == null || long.used >= 0.8 && long.used > (session.known ?: 0.0))) long else session?.takeIf { it.known != null })
            }
        }
    }
    val worst get() = parts.maxByOrNull { it.used ?: -1.0 }
    val color get() = (worst?.takeIf { it.used != null }?.color ?: Theme.muted).let { if (it == Theme.accent) Theme.text else it }
    val inside get() = if (metered) "API" else worst?.used?.let { "${(it * 100).roundToInt()}" } ?: "—"

    companion object {
        /** `a`: its windows as they are now. */
        fun of(a: Agent) = Gauge(a.engine, a.pools.map(Part::of).ifEmpty { listOf(Part(null)) }, a.metered)
    }
}

/** The usage card on the main screen: a ring for each agent that's ready; with fewer than four, words beside them (AgentsPanel in Agents.swift). */
class UsageCard(agents: List<Agent>, private val now: Long) {
    class Line(val text: String, val color: Color = Theme.muted, /** At the right end. */ val value: String? = null)
    class Cell(val gauge: Gauge?, val title: String?, val lines: List<Line>)

    private val ready = agents.filter { it.ready }.map { it.at(now) }
    /** Connected to the computer, but can't work yet. */
    val out = agents.filter { it.state in listOf("signed_out", "no_plan", "closed") }.map { it.engine.program }
    val gauges = ready.map(Gauge::of)
    /** Empty with four: they have the rings and their names alone. */
    val cells: List<Cell> = if (ready.size >= 4 || ready.isEmpty()) emptyList() else if (ready.size == 1) only(ready[0], gauges[0]) else gauges.zip(ready) { g, a -> cell(g, a, ready.size < 3) }

    /** Whether the limits last, in two or three words. */
    val verdict: Pair<String, Color> = run {
        fun at(vararg level: Int) = ready.filter { a -> a.pools.flatten().maxOfOrNull { it.trouble }?.let { it in level } == true }.map { it.engine.title }
        fun who(names: List<String>) = names.singleOrNull() ?: "${names.size}"
        val full = at(4); val short = at(3); val may = at(1, 2)
        val v = if (full.isNotEmpty()) tr("Used up: ", "Закончился: ") + who(full) to Theme.attention
            else if (short.isNotEmpty()) tr("Won't last: ", "Не хватит: ") + who(short) to Theme.attention
            else if (may.isNotEmpty()) tr("Barely lasts: ", "Впритык: ") + who(may) to Theme.yellow
            else (if (ready.any { a -> a.pools.flatten().any { it.lasts } }) tr("Limits will last", "Лимитов хватит") else "") to Theme.muted
        // An only agent's name has no place at the rings, they are its windows
        val name = ready.singleOrNull()?.engine?.title
        if (name == null || name in v.first) v else (if (v.first.isEmpty()) name else name + ": " + v.first.replaceFirstChar { it.lowercase() }) to v.second
    }

    private fun only(a: Agent, g: Gauge): List<Cell> {
        if (g.metered) return listOf(Cell(g, tr("Paid by use", "Оплата по расходу"), listOf(Line(tr("An API key, without a plan's limits", "Ключ API, без лимитов подписки")))))
        if (a.pools.size > 1) return a.pools.map { p -> Gauge.Part.of(p).let { Cell(Gauge(a.engine, listOf(it)), if (p[0].pool.endsWith("others")) "Claude / GPT" else "Gemini", about(it, p)) } }
        // A model's own week only when it's what won't last: the head speaks of it then
        val windows = a.pools.firstOrNull().orEmpty().filter { it.common || it.trouble > 0 }.sortedBy { it.minutes ?: 0 }.take(3)
        if (windows.isEmpty()) return listOf(Cell(g, tr("Limits not known yet", "Лимиты пока неизвестны"), if (a.engine == Engine.OpenCode) emptyList() else listOf(Line(tr("They come with its first answers", "Появятся с первыми ответами")))))
        return windows.map { w ->
            val lines = listOfNotNull(reset(w), ends(w) ?: left(w))
            Cell(Gauge(a.engine, listOf(Gauge.Part(w))), w.name, if (windows.size > 2) listOfNotNull(ends(w) ?: lines.firstOrNull()) else lines)
        }
    }

    private fun cell(g: Gauge, a: Agent, few: Boolean) = Cell(g, g.engine.title, when {
        g.metered -> listOf(Line(tr("paid by use", "по расходу")))
        g.parts.size > 1 && few -> listOf("Gemini", "Claude").zip(g.parts) { name, p -> Line(name + " " + (p.used?.let(::percent) ?: "—"), if (p.color == Theme.accent) Theme.muted else p.color) }
        else -> g.worst!!.let { p -> about(p, a.pools.find { it.any { w -> w == p.of } } ?: a.pools.firstOrNull().orEmpty()) }
    })

    private fun tint(w: LimitWindow) = if (w.trouble > 0) w.color else Theme.muted
    private fun brief(w: LimitWindow) = Line(w.name + " " + percent(w.used), tint(w))
    private fun day(at: Long) = Language.date("dMMM", Date(at))
    private fun moment(at: Long, w: LimitWindow) = if (w.short || Times.isToday(at)) Times.clock(at) else day(at)

    /** When the ring's window resets, and how much of the one that isn't in the ring is used. */
    private fun about(p: Gauge.Part, windows: List<LimitWindow>): List<Line> {
        val other = windows.filter { it != p.of && it.known != null && (it.common || it.trouble > 0) }.maxWithOrNull(compareBy({ it.trouble }, { it.used }))
        val w = p.of ?: return listOf(other?.let(::brief) ?: Line(tr("not known yet", "пока неизвестно")))
        return listOfNotNull(if (w.short) reset(w) else Line(w.name + (w.resetsAt?.let { tr(", till ", ", до ") + day(it) } ?: "")), other?.let(::brief))
    }

    private fun reset(w: LimitWindow) = if (w.state == "over") Line(tr("has reset", "сбросился")) else if (w.unused && w.short) Line(tr("not being used", "не тратится"))
        else w.resetsAt?.let { Line(tr("resets ", "сброс ") + moment(it, w)) }

    /** When it runs out, if that's before the reset. */
    private fun ends(w: LimitWindow): Line? {
        if (w.state == "full") return null
        val at = (if (w.state == "short") w.ends else w.lately)?.let { (it * 1000).toLong() }
        if (at != null) return Line(tr("runs out ", "кончится ") + if (at - now < 60_000) tr("any minute", "вот-вот") else "~" + moment(at, w), tint(w))
        return if (w.state == "tight") Line(tr("barely lasts", "впритык"), tint(w)) else null
    }

    private fun left(w: LimitWindow): Line? {
        val at = w.resetsAt ?: return null; val m = (at - now) / 60_000; val days = (m / 1440.0).roundToInt()
        if (w.state == "over" || w.unused && w.short || m <= 0) return null
        return Line(if (m < 60) tr("in $m min", "через $m мин") else if (m < 1440) tr("in ${m / 60} h ${m % 60} min", "через ${m / 60} ч ${m % 60} мин") else if (m < 2880) tr("in ${m / 60} h", "через ${m / 60} ч")
            else tr("in $days days", "через " + many(days, "день", "дня", "дней")))
    }

    companion object { fun percent(x: Double) = (max(0.0, x) * 100).let { if (it > 0 && it < 1) "<1%" else "${it.roundToInt()}%" } }
}
