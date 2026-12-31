package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import androidx.compose.ui.graphics.Color
import java.time.ZoneId
import java.util.Date
import java.util.Locale
import kotlin.math.max
import kotlin.math.roundToLong
import kotlinx.serialization.Serializable

// What the agents use, and whether their limits last (UsageView.swift, PaceCard.swift; docs/token-usage.md, docs/pace.md).

/** `known`: how many of the `n` calls told that number. */
@Serializable data class UsageRow(val name: String = "", val n: Int = 0, val values: Map<String, Double> = emptyMap(), val known: Map<String, Int> = emptyMap()) {
    private fun money(key: String) = key == "usd" || key == "estimate"
    private fun said(key: String, plain: (Double) -> String): String {
        val x = values[key] ?: return "—"
        return (if (!money(key) && known[key] != n) "≥ " else "") + if (money(key)) Amount.usd(x) else plain(x)
    }
    fun compact(key: String) = said(key, Amount::compact)
    fun exact(key: String) = said(key, Amount::exact)
}

@Serializable data class UsageReport(val since: Double = 0.0, /** Some records were lost. */ val gap: Boolean = false, val more: Boolean = false, val total: UsageRow = UsageRow(), val service: UsageRow? = null, val rows: List<UsageRow> = emptyList())

object Amount {
    private fun decimal(x: Double) = String.format(Locale.ROOT, "%.1f", x).removeSuffix(".0").let { tr(it, it.replace('.', ',')) }

    /** 850, 1.2K, 317K, 1.2M, 125M, 1.2B. */
    fun compact(x: Double): String {
        val n = max(0.0, x)
        val thousand = tr("K", "\u00A0тыс."); val million = tr("M", "\u00A0млн"); val billion = tr("B", "\u00A0млрд")
        return if (n < 1_000) "${n.roundToLong()}" else if (n < 9_950) decimal(n / 1e3) + thousand else if (n < 999_500) "${(n / 1e3).roundToLong()}" + thousand
            else if (n < 99_950_000) decimal(n / 1e6) + million else if (n < 999_500_000) "${(n / 1e6).roundToLong()}" + million else decimal(n / 1e9) + billion
    }

    /** By threes, with a narrow space that no line breaks at. */
    fun exact(x: Double) = "${max(0.0, x).roundToLong()}".reversed().chunked(3).joinToString("\u202F").reversed()
    fun usd(x: Double) = if (x == 0.0) "$0.00" else if (x < 0.0001) "< $0.0001" else String.format(Locale.ROOT, if (x < 0.01) "$%.4f" else "$%.2f", x)
    fun share(part: Double, total: Double) = if (total <= 0 || part <= 0) "0%" else UsageCard.percent(part / total)
}

/** What's asked for: the usage of `name` of `axis`, or with "" all there is, over the last days, 0 for all of them. */
object Usage {
    val periods = listOf(1, 7, 30, 0)
    fun path(by: String, days: Int, axis: String = "", name: String = "", offset: Int = 0) = "/api/tasks/usage?by=$by&days=$days&offset=$offset&tz=${encoded(ZoneId.systemDefault().id)}" + if (axis.isEmpty()) "" else "&$axis=${encoded(name)}"

    /** What a page of one shows. */
    fun parts(axis: String) = when (axis) {
        "pool" -> listOf("model", "project")
        "project" -> listOf("task", "model", "purpose")
        "task" -> listOf("model", "purpose")
        "model" -> listOf("project", "task")
        else -> listOf("pool", "purpose", "chat")
    }

    fun heading(axis: String) = when (axis) {
        "model" -> tr("Models", "Модели")
        "project" -> tr("Projects", "Проекты")
        "task" -> tr("Tasks", "Задачи")
        "chat" -> tr("Chats", "Чаты")
        "purpose" -> tr("Purpose", "Назначение")
        else -> tr("Subscriptions", "Подписки")
    }
    fun period(days: Int) = when (days) { 1 -> tr("Today", "Сегодня"); 7 -> tr("7 days", "7 дней"); 30 -> tr("30 days", "30 дней"); else -> tr("All time", "Всё время") }

    /** A subscription where its agent is named already. */
    fun group(pool: String) = when (pool) { "Antigravity · others" -> "Claude / GPT"; "Antigravity · gemini" -> "Gemini"; else -> pool }

    fun label(axis: String, value: String, list: ListState?, models: Models): String = if (value == "@none") when (axis) {
        "task" -> tr("Chats, not tasks", "Чаты, не задачи")
        "chat" -> tr("Not from a chat", "Не из чатов")
        else -> tr("Unspecified", "Не указано")
    } else when (axis) {
        "project" -> if (value == "@hq") General.name else if (value == "@topics") tr("Topics", "Темы") else value
        "chat" -> list?.row(value)?.let { ServerText.message(it.title).ifEmpty { it.project } } ?: list?.tasks?.rows?.firstOrNull { it.room == value }?.key?.let { "◆ $it" } ?: value.take(8)
        "task" -> list?.tasks?.rows?.firstOrNull { it.key == value }?.title?.ifEmpty { null } ?: value
        "model" -> models.all.firstOrNull { m -> m.resolvedModel == value || m.value.endsWith(":$value") || m.levels?.any { it.model?.endsWith(":$value") == true } == true }.let { (if (it?.value == "default") it.note else it?.displayName) ?: value }
        "pool" -> if (value.startsWith("Antigravity · ")) "Antigravity · " + group(value) else value
        "purpose" -> when (value) {
            "check" -> tr("Service · pending questions", "Служебные · проверка вопросов")
            "resume" -> tr("Service · resuming", "Служебные · возобновление")
            "events", "tasks" -> tr("Service · task events", "Служебные · события задач")
            "script" -> tr("Service · scripts", "Служебные · скрипты")
            "name" -> tr("Service · project names", "Служебные · названия проектов")
            "title" -> tr("Service · topic titles", "Служебные · заголовки тем")
            "description" -> tr("Service · descriptions", "Служебные · описания")
            "compact" -> tr("Service · compaction", "Служебные · сжатие")
            "gate" -> tr("Service · permissions", "Служебные · разрешения")
            "ask" -> tr("Service · requests from chats", "Служебные · запросы из чатов")
            "news" -> tr("Service · replies from chats", "Служебные · ответы из чатов")
            "task" -> tr("Task work", "Работа над задачами")
            "topic" -> tr("Topics", "Темы")
            else -> tr("Chat", "Переписка")
        }
        else -> value
    }
}

// The computer's forecast in words

private fun time(seconds: Double) = Times.moment((seconds * 1000).toLong())
private fun hour(seconds: Double) = time((seconds / 3600).roundToLong() * 3600.0)
private fun span(seconds: Double): String {
    val hours = (seconds / 3600).roundToLong(); val days = (seconds / 86400).roundToLong().toInt()
    return if ((seconds / 60).roundToLong() < 60) (seconds / 60).roundToLong().let { tr("$it min", "$it мин") } else if (hours < 48) tr("$hours h", "$hours ч") else tr("$days days", many(days, "день", "дня", "дней"))
}

/** Its name where there's room, over a bar. */
val LimitWindow.title: String get() {
    val days = (minutes ?: 0) / 1440
    val s = if (short) max(1, ((minutes ?: 300) / 60.0).roundToLong().toInt()).let { tr("$it-hour limit", "Лимит на " + many(it, "час", "часа", "часов")) }
        // OpenCode Go's longest is the billing month, Codex's a plain number of days
        else if (days == 7) tr("This week", "Эта неделя") else if (days > 7 && pool == "OpenCode Go") tr("This month", "Этот месяц") else tr("$days days", many(days, "день", "дня", "дней"))
    return s + if (common) "" else ", " + group!!.replaceFirstChar { it.uppercase() }
}

fun LimitWindow.words(now: Long): String {
    val resets = resets ?: 0.0; val at = if (resets > 0) time(resets) else ""; val end = ends ?: resets; val pace = lately?.let { hour(it).let { t -> tr("At the pace of the last day it runs out around $t", "В темпе последних суток закончится около $t") } }
    return when (state) {
        "full" -> if (at.isEmpty()) tr("Used up", "Закончился") else tr("Used up, resets $at", "Закончился, сброс $at")
        "short" -> {
            val left = end - now / 1000.0
            // To the hour, or ten minutes when it's soon: it isn't known better
            val step = if (left < 5 * 3600) 600.0 else 3600.0; val about = time((end / step).roundToLong() * step)
            (if (left < 60) tr("Runs out any minute", "Вот-вот закончится") else tr("Runs out around $about, ${span(resets - end)} before it resets", "Закончится около $about, за ${span(resets - end)} до сброса")) +
                if (slower) tr(". At the pace of the last day it lasts", ". В темпе последних суток хватит") else ""
        }
        "tight" -> pace ?: tr("Just about lasts until it resets $at", "Хватит впритык до сброса $at")
        "lasts" -> pace ?: tr("Lasts until it resets $at", "Хватит до сброса $at")
        "held" -> tr("New tasks wait till about ${time(end)}: it's used faster than evenly", "Новые задачи ждут примерно до ${time(end)}: лимит тратится быстрее ровного темпа")
        "paced" -> tr("Tasks are held back so that it lasts until it resets $at", "Задачи придерживаются, чтобы хватило до сброса $at")
        "stops" -> tr("At this pace tasks pause at ${cap ?: 100}% around ${hour(end)}, the rest is for chats", "В этом темпе задачи встанут на ${cap ?: 100}% около ${hour(end)}, остальное для чатов")
        "capped" -> tr("Tasks have reached ${cap ?: 100}% and wait for the reset $at. Chats go on", "Задачи дошли до ${cap ?: 100}% и ждут сброса $at. Чаты работают")
        "unused" -> tr("Not being used", "Не тратится")
        "early" -> tr("Too early to say, resets $at", "Рано судить, сброс $at")
        "stale" -> tr("Measured ${time(measured)}, too old for a forecast", "Замер ${time(measured)}, для прогноза устарел")
        "over" -> tr("Has reset, not measured since", "Сбросился, нового замера нет")
        else -> if (at.isEmpty()) "" else tr("Resets $at", "Сброс $at")
    }
}

private fun inTime(at: Long, now: Long): String { val m = (at - now) / 60_000
    return if (m <= 0) "" else if (m < 60) tr(" · in $m min", " · через $m мин") else tr(" · in ${m / 60} h ${m % 60} min", " · через ${m / 60} ч ${m % 60} мин") }

/** When it resets, in a line of its own, where `words` leave it out. */
fun LimitWindow.reset(now: Long): String? {
    val at = resetsAt?.takeIf { state != "over" && !(state == "unused" && short) /* the 5 hours haven't begun */ } ?: return null
    if (state in setOf(null, "full", "early", "unknown", "paced", "capped") || (state == "lasts" || state == "tight") && lately == null) return null
    val hour = if (Times.is24()) "Hmm" else "hmm"
    return if (short) tr("Resets at ", "Сброс в ") + Times.clock(at) + inTime(at, now) else tr("Resets ", "Сброс: ") + Language.date((if (at - now < 6 * 86400_000L) "EEEE" else "dMMMM") + hour, Date(at))
}
/** How long till then, after the words that name the reset themselves. */
fun LimitWindow.soon(now: Long) = if (reset(now) == null && short && state != "over" && state != "unused") resetsAt?.let { inTime(it, now) }.orEmpty() else ""

/** "5 hours 7%, resets 03:50": in a line with others. */
val LimitWindow.brief: String get() {
    val used = known ?: return "$name —"
    val at = resets?.takeIf { used > 0 && it > 0 }?.let(::time)
    return name + " " + UsageCard.percent(used) + if (at == null) "" else tr(", resets $at", ", сброс $at")
}

/** The window of a subscription to show: with the most trouble, else the longest that's being spent. */
val List<LimitWindow>.main get() = maxWithOrNull(compareBy({ it.trouble }, { if (it.unused) 0 else 1 }, { it.minutes ?: 0 }))
val List<LimitWindow>.idle get() = all { it.unused }

/** The agents on the usage page: in which order, and in a line whether their limits last (AgentsOverview in Agents.swift). `all`: as they are now. */
class AgentsNow(all: List<Agent>) {
    val here = all.filter { it.state != "absent" }.sortedBy(::order)
    val absent = all.filter { it.state == "absent" }
    private val ready = here.filter { it.ready }
    /** They've been looked for. */
    val known = ready.isNotEmpty() || all.none { it.state == "unknown" }

    /** First who has to be signed in, then by the limits' trouble, then who only lacks a subscription: that may be on purpose. */
    private fun order(a: Agent) = when (a.state) { "signed_out", "closed" -> 0; "ready" -> 10 - (a.pools.flatten().maxOfOrNull { it.trouble } ?: 0); else -> 20 }

    val verdict: Pair<String, Color> get() {
        if (ready.isEmpty()) return tr("No agent can work yet", "Пока ни один агент не может работать") to Theme.attention
        val main = ready.flatMap { it.pools }.mapNotNull { it.main }
        fun names(level: IntRange) = main.filter { it.trouble in level }.joinToString { Usage.label("pool", it.pool, null, Models(null)) }
        val full = names(4..4); val short = names(3..3); val may = names(1..2)
        return if (full.isNotEmpty()) tr("Used up: $full", "Лимит закончился: $full") to Theme.attention
            else if (short.isNotEmpty()) tr("Won't last until the reset: $short", "Не хватит до сброса: $short") to Theme.attention
            else if (may.isNotEmpty()) tr("May not last until the reset: $may", "Может не хватить до сброса: $may") to Theme.yellow
            else (if (main.any { it.lasts }) tr("The limits will last", "Лимитов хватит") else tr("Agents", "Агенты")) to Theme.text
    }
}

// How much of it the tasks may use

/** `even`: new ones wait while more is used than the time passed allows. `cap`: the percent of the week or month at which they stand; 0, none. */
@Serializable data class TaskPace(val even: Boolean = false, val cap: Int? = null) {
    val ceiling get() = cap?.takeIf { it in 1..99 }
    companion object {
        fun steps(now: Int?) = (listOf(100, 90, 80, 70, 60, 50, 40, 30, 20, 10) + listOfNotNull(now)).distinct().sortedDescending()
        fun name(n: Int) = if (n == 100) tr("None", "Нет") else "$n%"
        /** What the percent is of; null where there's no week or month to go by. */
        fun of(windows: List<LimitWindow>): String? {
            val days = windows.map { (it.minutes ?: 0) / 1440 }; val week = days.any { it in 2..27 }; val month = days.any { it >= 28 }
            return if (week && month) tr("the week and the month", "недели и месяца") else if (week) tr("the week", "недели") else if (month) tr("the month", "месяца") else null
        }
    }
}

/** Why a new task waits though there's enough left of the limit: it's used faster than evenly. `until`: about when new ones go on; without it they begin one at a time. */
@Immutable @Serializable data class PaceWait(val until: Double? = null, val used: Int? = null, val due: Int? = null, val days: Int? = null, val turn: Boolean = false) {
    private val till get() = until?.let { Times.moment(it.toLong()) }
    /** Beside a task's badge. */
    val short get() = till?.let { tr("waits till about $it", "ждёт примерно до $it") } ?: tr("one at a time", "начинаются по одной")
    val words: String get() {
        val till = till ?: return tr("The limit is being used a little faster than evenly, so new tasks start one at a time, the projects in turn.", "Лимит тратится чуть быстрее, чем нужно для ровного темпа. Новые задачи начинаются по одной, проекты по очереди.")
        return (if (used != null && due != null) tr("$used% is used, at an even pace it would be $due%. ", "Потрачено $used%, при ровном темпе было бы $due%. ") else "") +
            tr("New tasks go on by themselves at about $till.", "Новые задачи пойдут сами примерно в это время: $till.")
    }
}

// What to do in a terminal there with an agent that can't work yet (AgentCard in Agents.swift)

/** A new Mac's PATH doesn't have the folder the agents' installers put them into. */
val Agent.signIn: String get() {
    val linux = Computer.linux
    val line = when (engine) {
        Engine.Claude -> "claude auth login"
        Engine.Codex -> if (linux) "codex login --device-auth" else "codex login"
        Engine.OpenCode -> if (linux) "opencode auth login opencode" else "opencode auth login"
        Engine.Antigravity -> if (linux) "agy login --no-browser" else "agy"
    }
    return if (program == null) line else (listOf(program) + line.split(' ').drop(1)).joinToString(" ")
}
/** Without a browser there. */
val Engine.signInHow get() = when (this) {
    Engine.Claude -> tr("The command shows a link: open it on any device, sign in, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите и вставьте код со страницы обратно в терминал.")
    Engine.Codex -> tr("The command shows a link and a code: open the link on any device and type the code there. Sign-in by a code may first have to be allowed in ChatGPT's security settings.", "Команда покажет ссылку и код: откройте ссылку на любом устройстве и введите там код. Сначала вход по коду, возможно, придётся разрешить в настройках безопасности ChatGPT.")
    Engine.OpenCode -> tr("For the Go subscription pick OpenCode account: it shows a link, open it on any device and sign in.", "Для подписки Go выберите OpenCode account: команда покажет ссылку, откройте её на любом устройстве и войдите.")
    Engine.Antigravity -> tr("The command shows a link: open it on any device, sign in with Google, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите в Google и вставьте код со страницы обратно в терминал.")
}
val Engine.about get() = when (this) {
    Engine.Claude -> tr("Anthropic's agent, on a Claude subscription.", "Агент Anthropic, по подписке Claude.")
    Engine.Codex -> tr("OpenAI's agent, on a ChatGPT plan.", "Агент OpenAI, по подписке ChatGPT.")
    Engine.OpenCode -> tr("An open agent with many models, on the OpenCode Go subscription.", "Открытый агент со многими моделями, по подписке OpenCode Go.")
    Engine.Antigravity -> tr("Google's agent, with a Google account.", "Агент Google, с аккаунтом Google.")
}
/** The command, and the page that tells how. */
val Engine.install get() = when (this) {
    Engine.Claude -> "curl -fsSL https://claude.ai/install.sh | bash" to "https://code.claude.com/docs/en/setup"
    Engine.Codex -> "curl -fsSL https://chatgpt.com/codex/install.sh | sh" to "https://learn.chatgpt.com/docs/codex/cli"
    Engine.OpenCode -> "curl -fsSL https://opencode.ai/v2/install | bash" to "https://opencode.ai/docs/"
    Engine.Antigravity -> "curl -fsSL https://antigravity.google/cli/install.sh | bash" to "https://antigravity.google/download"
}
