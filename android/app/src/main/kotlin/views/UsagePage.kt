package ai.semenov.hegemon

import androidx.compose.ui.unit.sp
import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.coerceIn
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import java.util.Date
import javax.crypto.Mac
import kotlin.math.min
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// The agents and what they use (UsageView.swift, Agents.swift, PaceCard.swift; docs/android-usage.md): does every agent work and will its limits last, and what
// they go on. All the rest is a page deeper, UsageOfPage.

/** A few choices in a row, one picked. */
@Composable fun <T> ChoiceBar(all: List<T>, picked: T, name: (T) -> String, modifier: Modifier = Modifier, fill: Color = Theme.raised, pick: (T) -> Unit) = Bounded {
    Row(modifier.fillMaxWidth().clip(CircleShape).background(fill).padding(3.dp).selectableGroup(), Arrangement.spacedBy(4.dp)) { for (x in all) {
        val on = x == picked
        Box(Modifier.weight(1f).clip(CircleShape).background(if (on) Color.White.copy(alpha = 0.12f) else Color.Transparent).selectable(on, role = Role.Tab) { pick(x) }.heightIn(min = 42.dp).padding(horizontal = 6.dp), Alignment.Center) {
            BasicText(name(x), style = ui(14, FontWeight.Medium, if (on) Theme.text else Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis, autoSize = TextAutoSize.StepBased(10.sp, 14.sp, 0.5.sp))
        }
    } }
}

/** What's picked, as a word that opens the others. `label`: what it's about, for one who listens. */
@Composable fun <T> Pick(all: List<T>, picked: T, name: (T) -> String, label: String, pick: (T) -> Unit) = Box {
    var open by remember { mutableStateOf(false) }
    Row(Modifier.clip(CircleShape).clickable(role = Role.DropdownList) { open = true }.semantics { contentDescription = label }.heightIn(min = 48.dp).padding(horizontal = 8.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
        Text(name(picked), style = ui(15, FontWeight.Medium, Theme.accent)); Sign(Glyph.Down, 10, Theme.accent)
    }
    DropdownMenu(open, { open = false }, shape = RoundedCornerShape(16.dp), containerColor = Theme.raised) { for (x in all) DropdownMenuItem({ Text(name(x), style = ui(16)) }, { open = false; pick(x) },
        trailingIcon = if (x == picked) ({ Sign(Glyph.Check, 14, Theme.accent) }) else null) }
}

/** `mark`: where the tasks stop, 0..1. */
@Composable fun Meter(value: Double, color: Color, height: Dp = 6.dp, mark: Double? = null) = Canvas(Modifier.fillMaxWidth().height(height)) {
    val r = CornerRadius(size.height / 2)
    drawRoundRect(Theme.text.copy(alpha = 0.08f), cornerRadius = r)
    if (value > 0) drawRoundRect(color, size = Size(maxOf(size.height, size.width * value.toFloat().coerceAtMost(1f)), size.height), cornerRadius = r)
    if (mark != null) { // over the bar, and apart from its color
        val x = size.width * mark.toFloat().coerceIn(0f, 1f); val out = 4.dp.toPx(); val w = 2.dp.toPx(); val gap = 1.5.dp.toPx()
        drawRect(Theme.raised, Offset(x - w / 2 - gap, 0f), Size(w + 2 * gap, size.height))
        drawRoundRect(Theme.text, Offset(x - w / 2, -out), Size(w, size.height + 2 * out), CornerRadius(w / 2))
    }
}
private fun LimitWindow.tint() = if (trouble > 0) color else Theme.muted
private val LimitWindow.mark get() = cap?.let { it / 100.0 }
@Composable private fun Plain(text: String) = Text(text, style = quiet(14))
@Composable private fun Group(title: String, modifier: Modifier = Modifier, color: Color = Theme.text) = Text(title, modifier.padding(horizontal = 4.dp).semantics { heading() }, style = ui(19, FontWeight.SemiBold, color))

@Composable fun UsagePage(store: Store, back: () -> Unit, go: (Route) -> Unit) = Page(tr("Agents and usage", "Агенты и расход"), back) { UsageParts(store, go) }

/** What the page has, also behind the finished tasks. */
@Composable fun UsageParts(store: Store, go: (Route) -> Unit) {
    var days by rememberSaveable { mutableIntStateOf(7) }; var axis by rememberSaveable { mutableStateOf("project") }
    var asking by remember { mutableStateOf(false) }; var problem by remember { mutableStateOf<String?>(null) }; var asked by remember { mutableIntStateOf(0) }
    val path = Usage.path(axis, days); val report = store.fetched.usage[path]; val online = store.connection == Connection.Online; val counts = store.server?.can("usage") == true
    // Some limits are measured only every few hours by themselves; and one may be back from signing in elsewhere
    val life = LocalLifecycleOwner.current.lifecycle
    LaunchedEffect(online, asked, life) { if (online) life.repeatOnLifecycle(Lifecycle.State.STARTED) { asking = true; try { store.lookForAgents() } finally { asking = false } } }
    LaunchedEffect(path, online, counts, asking) { if (online && counts && !asking || report == null && counts) problem = store.fetched.usage.ask(path) }
    problem?.let { Text(it, Modifier.padding(horizontal = 4.dp), style = quiet(14).copy(color = Theme.attention)) }
    val now by minute(); val agents = store.list?.agents
    if (agents == null) { Box(Modifier.fillMaxWidth().padding(32.dp), Alignment.Center) { Waiting() }; return }
    val all = remember(agents, now) { AgentsNow(agents.map { it.at(now) }) }
    var door by rememberSaveable { mutableStateOf<String?>(null) }; Door(store, door) { door = it }
    Overview(all, now, asking && online, { asked++ }, if (store.setsUpAgents) ({ door = it.tag }) else null) { go(Route.UsageOf("pool", it, days)) }
    if (report == null) { if (problem == null && counts && all.known) Box(Modifier.fillMaxWidth().padding(32.dp), Alignment.Center) { Waiting() } }
    else if (report.total.n > 0 || agents.any { it.ready }) Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Group(tr("What it goes on", "На что уходит"), Modifier.weight(1f))
            Pick(Usage.periods, days, Usage::period, tr("Period", "Период")) { days = it }
        }
        ChoiceBar(listOf("project", "task", "model"), axis, Usage::heading) { axis = it }
        Plate { if (report.total.n == 0) Text(tr("Nothing in this time", "За это время ничего"), Modifier.padding(16.dp), style = quiet(14)) else {
            Ends(Modifier.padding(start = 16.dp, end = 16.dp, top = 13.dp, bottom = 3.dp), { Text(report.total.compact("total") + tr(" tokens", " токенов"), style = quiet(14).figures) }) { Text(tr("Total", "Всего"), style = quiet(14)) }
            UsageRows(store, axis, report, { Usage.path(axis, days, offset = it) }) { go(Route.UsageOf(axis, it, days)) }
            Between()
            Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { go(Route.UsageOf("", "", days)) }.heightIn(min = 48.dp).padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(tr("More details", "Подробнее"), Modifier.weight(1f), style = ui(14.5, FontWeight.Medium)); Sign(Glyph.Right, 11, Theme.faint)
            }
        } }
    }
}

// The agents

@Composable private fun Overview(all: AgentsNow, now: Long, asking: Boolean, ask: () -> Unit, connect: ((Engine) -> Unit)?, open: (pool: String) -> Unit) {
    var adding by rememberSaveable { mutableStateOf(false) }
    if (!all.known) return Box(Modifier.fillMaxWidth().padding(32.dp), Alignment.Center) { Waiting() }
    if (all.here.isEmpty()) return Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Group(tr("Connect an agent", "Подключите агента"))
        Text(trc("They do the work on your Mac. One is enough to begin.", "Они работают на вашем Маке. Для начала хватит одного."), Modifier.padding(horizontal = 4.dp), style = quiet(14))
        for (a in all.absent) Plate { AgentCard(a, connect) }
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        val (verdict, color) = all.verdict
        Group(verdict, color = color)
        Plate { all.here.forEachIndexed { i, a -> if (i > 0) Between(); if (a.ready) AgentRow(a, now) { open(a.pools.firstOrNull()?.first()?.pool ?: a.engine.pools[0]) } else AgentCard(a, connect) } }
        Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp), Arrangement.SpaceBetween, Alignment.CenterVertically) {
            @Composable fun Small(text: String, press: () -> Unit) = Box(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = press).heightIn(min = 48.dp).padding(horizontal = 4.dp), Alignment.Center) { Text(text, style = ui(14, FontWeight.Medium, Theme.accent)) }
            if (all.absent.isNotEmpty()) Small(tr("Add an agent", "Добавить агента")) { adding = true } else Spacer(Modifier)
            if (asking) Box(Modifier.heightIn(min = 48.dp), Alignment.Center) { Waiting() } else Small(tr("Check again", "Проверить снова"), ask)
        }
    }
    if (adding) Panel({ adding = false }) {
        Column(Modifier.padding(horizontal = 16.dp).padding(bottom = 8.dp), Arrangement.spacedBy(14.dp)) {
            Text(tr("Add an agent", "Добавить агента"), Modifier.padding(horizontal = 6.dp).semantics { heading() }, style = ui(22, FontWeight.SemiBold))
            for (a in all.absent) Plate { AgentCard(a, connect?.let { c -> { e -> adding = false; c(e) } }) }
        }
    }
}

private val Agent.planName get() = plan?.replaceFirstChar { it.uppercase() }

@Composable private fun AgentRow(a: Agent, now: Long, open: () -> Unit) = Column(Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = open).semantics(mergeDescendants = true) {}.padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(8.dp)) {
    @Composable fun RowScope.Share(w: LimitWindow) { Text(w.name, Modifier.alignByBaseline(), style = ui(14, color = Theme.muted)); Text(UsageCard.percent(w.used), Modifier.alignByBaseline(), style = ui(15.5, FontWeight.SemiBold).figures) }
    fun List<LimitWindow>.decides() = if (idle) null else main
    fun idle(all: List<LimitWindow>) = if (all.isEmpty()) tr("Limits are known after its next answer", "Лимиты станут известны после следующего ответа")
        else if (all.any { it.state == "over" }) tr("Has reset, not measured since", "Сбросился, нового замера нет") else tr("Not being used", "Не тратится")
    val one = a.pools.singleOrNull()?.decides()
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Ends(Modifier.weight(1f), { one?.let { Share(it) } }) { Box(Modifier.size(7.dp).clip(CircleShape).background(Theme.accent).semantics { contentDescription = tr("Connected", "Подключён") }); Text(rich { append(a.engine.program); a.planName?.let { withStyle(ui(14, color = Theme.muted).toSpanStyle()) { append("  $it") } } }, style = ui(15.5, FontWeight.SemiBold)) }
        Sign(Glyph.Right, 11, Theme.faint)
    }
    a.endsSoon(now)?.let { val day = Language.date("dMMMM", Date(it)); Fine(tr("Sign in again soon: this one ends by $day", "Скоро нужен новый вход: этот закончится не позже $day"), Theme.attention) }
    if (a.metered) return@Column Fine(tr("Paid by use, with an API key", "Оплата по расходу, по ключу API"))
    if (a.pools.isEmpty()) Fine(idle(emptyList()))
    for (p in a.pools) {
        val w = p.decides()
        if (a.pools.size > 1) Ends(end = { if (w != null) Share(w) else Fine(idle(p)) }) { Text(Usage.group(p[0].pool), style = ui(14, FontWeight.Medium, Theme.muted)) }
        if (w == null) { if (a.pools.size == 1) Fine(idle(p)); continue }
        Meter(w.used, w.color, mark = w.mark)
        Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Fine(w.words(now), w.tint())
            val rest = p.filter { it != w }
            if (rest.isNotEmpty()) Text(rich { rest.forEachIndexed { i, x -> if (i > 0) append(" · "); withStyle(SpanStyle(x.tint())) { append(x.brief) } } }, style = quiet(13))
        }
    }
}
private fun rich(write: AnnotatedString.Builder.() -> Unit) = AnnotatedString.Builder().apply(write).toAnnotatedString()

/** An agent that can't work yet, and what to do in a terminal there: the iPhone's app does it for one (docs/android-usage.md). */
@Composable private fun AgentCard(a: Agent, connect: ((Engine) -> Unit)?) = Column(Modifier.fillMaxWidth().padding(16.dp), Arrangement.spacedBy(16.dp)) {
    val web = LocalUriHandler.current; val e = a.engine; val linux = Computer.linux
    val (word, color) = when (a.state) {
        "signed_out" -> tr("Sign in needed", "Нужен вход") to Theme.attention
        "no_plan" -> tr("No subscription", "Нет подписки") to Theme.attention
        "closed" -> tr("Closed", "Доступ закрыт") to Theme.red
        "absent" -> tr("Not installed", "Не установлен") to Theme.muted
        else -> tr("Not known", "Неизвестно") to Theme.muted
    }
    Ends(end = { Text(word, style = ui(13.5, FontWeight.Medium, color)) }) { Text(e.program, style = ui(17, FontWeight.SemiBold)) }
    @Composable fun Step(text: String, command: String) = Column(verticalArrangement = Arrangement.spacedBy(8.dp)) { Plain(text); Command(command) }
    @Composable fun Go(words: String) = QuietButton(words, Theme.accent, Modifier.background(Theme.accent.copy(alpha = 0.14f), RoundedCornerShape(14.dp))) { connect?.invoke(e) }
    if (connect != null && a.state in listOf("signed_out", "no_plan", "absent")) {
        if (a.state == "absent") { Plain(e.about); if (e == Engine.Antigravity) Plain(Engine.googleKeeps) }
        Go(if (a.state == "absent") tr("Install", "Установить") else if (a.state == "no_plan") tr("What to do", "Что сделать") else tr("Sign in", "Войти"))
    } else when (a.state) {
        "signed_out" -> { Step(if (linux) tr("Sign in: run this in a terminal on the computer.", "Войдите: выполните это в терминале на компьютере.") else tr("Sign in: run this in Terminal on the Mac.", "Войдите: выполните это в Терминале на Маке."), a.signIn); if (linux) Plain(e.signInHow) }
        "no_plan" -> Plain(tr("Signed in, but without the OpenCode Go subscription, which Lunokod works through.", "Вход есть, но нет подписки OpenCode Go, через которую работает Lunokod."))
        "closed" -> Plain(tr("Google has closed Antigravity to this account. Its words are in the chat where it happened.", "Google закрыл этому аккаунту доступ к Antigravity. Его слова есть в том чате, где это случилось."))
        "absent" -> {
            Plain(e.about); val (command, page) = e.install
            Step(if (linux) tr("Install: run this in a terminal on the computer.", "Установите: выполните это в терминале на компьютере.") else tr("Install: run this in Terminal on the Mac.", "Установите: выполните это в Терминале на Маке."), command)
            Text(tr("How to install", "Как установить"), Modifier.clickable(role = Role.Button) { try { web.openUri(page) } catch (_: IllegalArgumentException) {} }.heightIn(min = 32.dp), style = ui(14, FontWeight.Medium, Theme.link))
            if (e == Engine.Antigravity) Plain(Engine.googleKeeps)
        }
        else -> Plain(tr("It hasn't answered yet.", "Пока не ответил."))
    }
}

// What it goes on

/** The largest five, and all of them when asked. What belongs to none of them is always there, last and apart. `path`: of the rows from that one on. */
@Composable private fun UsageRows(store: Store, axis: String, first: UsageReport, path: (offset: Int) -> String, open: ((String) -> Unit)? = null) {
    val key = path(0); var all by rememberSaveable(key) { mutableStateOf(false) }; var pages by rememberSaveable(key) { mutableStateOf(emptyList<String>()) }; val scope = rememberCoroutineScope()
    val further = pages.mapNotNull { store.fetched.usage[it] }
    val rows = (first.rows + further.flatMap { it.rows }).filter { it.name != "@none" }.distinctBy { it.name }; val rest = first.rows.firstOrNull { it.name == "@none" }
    val total = first.total.values["total"] ?: 0.0
    @Composable fun Entry(r: UsageRow) {
        val x = r.values["total"] ?: 0.0; val none = r.name == "@none"; val color = if (none) Theme.muted else if (axis == "project") Theme.violet else Theme.text
        Column(Modifier.fillMaxWidth().then(if (open != null) Modifier.clickable(role = Role.Button) { open(r.name) } else Modifier).semantics(mergeDescendants = true) {}.padding(horizontal = 16.dp, vertical = 9.dp), Arrangement.spacedBy(6.dp)) {
            Ends(end = { Text(r.compact("total"), style = ui(14.5, color = Theme.muted).figures); Text(Amount.share(x, total), Modifier.widthIn(min = 44.dp), style = ui(14.5, FontWeight.SemiBold).figures, textAlign = TextAlign.End) }) {
                Text(plainLine(Usage.label(axis, r.name, store.list, store.models)), style = ui(14.5, color = color), maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
            Meter(if (total > 0) x / total else 0.0, if (color == Theme.text) Theme.accent.copy(alpha = 0.75f) else color, 4.dp)
        }
    }
    Column(Modifier.padding(bottom = 4.dp)) {
        for (r in if (all) rows else rows.take(FEW)) Entry(r)
        if (!all && rows.size > FEW || all && (further.lastOrNull() ?: first).more) Box(Modifier.fillMaxWidth().clickable(role = Role.Button) {
            if (!all) all = true else path(rows.size).let { p -> scope.launch { if (store.fetched.usage.ask(p) == null) pages = (pages + p).distinct() } }
        }.heightIn(min = 48.dp).padding(horizontal = 16.dp), Alignment.CenterStart) { Text(if (all) tr("Show more", "Показать ещё") else tr("Show all", "Показать все"), style = ui(14, FontWeight.Medium, Theme.accent)) }
        if (rest != null) { if (rows.isNotEmpty()) Box(Modifier.padding(vertical = 4.dp)) { Between() }; Entry(rest) }
    }
}
private const val FEW = 5

// A page deeper

/** One subscription, project, task or model; with an empty axis everything there is. */
@Composable fun UsageOfPage(store: Store, r: Route.UsageOf, back: () -> Unit) {
    // Another subscription of the same agent, where it has two
    var name by rememberSaveable { mutableStateOf(r.name) }; var problem by remember { mutableStateOf<String?>(null) }
    val engine = if (r.axis == "pool") Engine.paying(name) else null; val now by minute(); val counts = store.server?.can("usage") == true; val online = store.connection == Connection.Online
    val parts = Usage.parts(r.axis); val paths = parts.map { Usage.path(it, r.days, r.axis, name) }
    LaunchedEffect(name, counts, online) { if (counts) { problem = null; for (p in paths) { problem = store.fetched.usage.ask(p); if (problem != null) break } } }
    Page(if (r.axis.isEmpty()) tr("Usage in detail", "Расход подробно") else engine?.program ?: plainLine(Usage.label(r.axis, name, store.list, store.models)), back) {
        val agent = engine?.let { e -> store.list?.agents?.find { it.engine == e } }?.at(now)
        if (agent != null) Pool(store, agent, name, now) { name = it }
        problem?.let { Text(it, style = quiet(14).copy(color = Theme.attention)) }
        val any = store.fetched.usage[paths[0]]
        if (any == null) { if (problem == null && counts) Box(Modifier.fillMaxWidth().padding(32.dp), Alignment.Center) { Waiting() }; return@Page }
        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(Usage.period(r.days), Modifier.padding(horizontal = 4.dp).semantics { heading() }, style = ui(17, FontWeight.SemiBold))
            if (any.total.n == 0) Plain(tr("Nothing went through Lunokod in this time", "Через Lunokod за это время ничего не шло")) else Sums(any, r.axis.isEmpty())
        }
        if (any.total.n > 0) parts.forEachIndexed { i, axis -> store.fetched.usage[paths[i]]?.let { p -> Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(Usage.heading(axis), Modifier.padding(horizontal = 4.dp).semantics { heading() }, style = ui(15.5, FontWeight.SemiBold))
            Plate(Modifier.padding(top = 5.dp)) { UsageRows(store, axis, p, { Usage.path(axis, r.days, r.axis, name, it) }) }
        } } }
    }
}

/** A subscription's agent, its limits, and how much of them the tasks may use. */
@Composable private fun Pool(store: Store, a: Agent, pool: String, now: Long, turn: (String) -> Unit) {
    val there = listOfNotNull(tr("Connected on ${store.computer.name}", "Подключён на ${store.computer.name}"), a.planName).joinToString(" · ")
    val windows = a.pools.firstOrNull { it[0].pool == pool }.orEmpty(); val pools = a.engine.pools.filter { p -> !p.endsWith("others") || a.pools.any { it[0].pool == p } }
    if (a.ready || pools.size > 1) Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (a.ready) Plain(there)
        if (pools.size > 1 && pool in pools) ChoiceBar(pools, pool, Usage::group, pick = turn)
    }
    if (pool == "OpenRouter") return Plain(tr("What was paid there until Dec 31. Lunokod doesn't use OpenRouter any more.", "Это оплачено до 31 декабря. Больше Lunokod через OpenRouter не работает."))
    if (a.metered) return Plain(tr("Works with an API key and is paid by use: there are no limits to show.", "Работает по ключу API с оплатой по расходу: лимитов нет."))
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Plate(Modifier.padding(16.dp)) { Column(verticalArrangement = Arrangement.spacedBy(18.dp)) {
            for (w in windows) LimitBar(w, now)
            if (windows.isEmpty()) { Text(tr("Limit", "Лимит"), style = ui(15, FontWeight.Medium)); Fine(tr("Known after ${a.engine.title}'s next answer", "Станет известно после следующего ответа ${a.engine.title}")) }
        } }
        Fine(tr("The percent comes from the provider and counts use outside Lunokod too. The forecast takes the average pace since the last reset. Below are only Lunokod's tokens; models use the limit up at different rates.",
            "Процент сообщает сам сервис, в нём и расход вне Lunokod. Прогноз считается по среднему темпу с последнего сброса. Ниже только токены Lunokod; разные модели тратят лимит с разной скоростью."), modifier = Modifier.padding(horizontal = 4.dp))
    }
    PaceCard(store, a.engine, windows)
}

/** A window of a limit: how much is used, will it last, when it resets. */
@Composable private fun LimitBar(w: LimitWindow, now: Long) = Column(Modifier.semantics(mergeDescendants = true) {}, Arrangement.spacedBy(8.dp)) {
    Ends(end = { Text(w.known?.let { UsageCard.percent(it) + tr(" used", " потрачено") } ?: "—", style = ui(14, color = Theme.muted).figures) }) { Text(w.title, style = ui(15, FontWeight.Medium)) }
    Meter(w.known ?: 0.0, w.color, mark = w.mark)
    Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
        w.words(now).ifEmpty { null }?.let { Fine(it + w.soon(now), w.tint()) }
        w.reset(now)?.let { Fine(it) }
        if (w.cap != null && w.state != "stops" && w.state != "capped") Fine(tr("The mark is the ceiling for tasks, ${w.cap}%", "Отметка: потолок для задач, ${w.cap}%"))
    }
}

/** At once or evenly over the week, and a ceiling. All projects have it together. Only where there's a week or a month to go by. */
@Composable private fun PaceCard(store: Store, e: Engine, windows: List<LimitWindow>) {
    val all = store.list?.settings?.pace ?: return; val of = TaskPace.of(windows) ?: return
    // It moves at once; the computer's word, half a second later, holds
    var asked by remember { mutableStateOf<Pair<TaskPace, Job>?>(null) }
    LaunchedEffect(asked) { asked?.let { it.second.join(); delay(1_500); asked = null } }
    val p = asked?.first ?: all[e.tag] ?: TaskPace()
    fun set(to: TaskPace) { asked = to to store.setPace(e, to) }
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(tr("The limit for tasks", "Лимит для задач"), Modifier.padding(horizontal = 4.dp).semantics { heading() }, style = ui(17, FontWeight.SemiBold))
        Plate(Modifier.padding(16.dp)) {
            Text(tr("When to start them", "Когда начинать"), style = ui(15, FontWeight.Medium))
            ChoiceBar(listOf(false, true), p.even, { if (it) tr("Evenly", "Равномерно") else tr("At once", "Сразу") }, Modifier.padding(vertical = 8.dp), Theme.ground) { set(p.copy(even = it)) }
            Fine(if (p.even) tr("The limit is spread out until its reset. When it's being used faster, new tasks wait; those begun are finished.", "Лимит растягивается до сброса. Если он тратится быстрее, новые задачи ждут, начатые доделываются.")
                else tr("Tasks go without waiting, until the limit is nearly used up.", "Задачи идут без ожидания, пока лимит почти не кончится."))
            Row(Modifier.fillMaxWidth().padding(top = 10.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(tr("Ceiling for tasks", "Потолок для задач"), Modifier.weight(1f), style = ui(15, FontWeight.Medium))
                Pick(TaskPace.steps(p.ceiling), p.ceiling ?: 100, TaskPace::name, tr("Ceiling for tasks", "Потолок для задач")) { set(p.copy(cap = it.takeIf { n -> n < 100 })) }
            }
            Fine(p.ceiling?.let { tr("When $it% of $of is used, tasks pause until the reset. The rest is left for chats and whatever else you use it for. All use counts, outside Lunokod too.",
                "Когда потрачено $it% $of, задачи встают на паузу до сброса. Остальное остаётся на чаты и другие дела. Считается весь расход, и вне Lunokod тоже.") }
                ?: tr("Leaves a part of the limit for chats and whatever else you use it for.", "Оставляет часть лимита на чаты и другие дела."))
        }
        Fine(tr("This is for the tasks of all projects together. Chats never wait, and an urgent task can be started at once on its page.", "Это для задач всех проектов вместе. Чаты не ждут никогда, а срочную задачу можно начать сразу на её странице.") +
            if (e == Engine.Antigravity) tr(" Gemini and Claude / GPT are counted apart, each by the same rule.", " Gemini и Claude / GPT считаются отдельно, правило у них одно.") else "", modifier = Modifier.padding(horizontal = 4.dp))
    }
}

/** What the tokens are made of, and the money where it's known. */
@Composable private fun Sums(r: UsageReport, whole: Boolean) = Plate(Modifier.padding(16.dp)) { Column(verticalArrangement = Arrangement.spacedBy(9.dp)) {
    @Composable fun Line(name: String, value: String) = Ends(Modifier.semantics(mergeDescendants = true) {}, { Text(value, style = ui(14).figures) }) { Text(name, style = quiet(14)) }
    val v = r.total.values; val input = v["input"] ?: 0.0; val cache = minOf(input, (v["read"] ?: 0.0) + (v["write"] ?: 0.0))
    Line(tr("Tokens", "Токенов"), r.total.compact("total"))
    Line(tr("Read anew", "Прочитано заново"), Amount.compact(input - cache))
    Line(tr("Read from the cache or saved there", "Из кэша и в кэш"), Amount.compact(cache))
    Line(tr("Written by the model", "Написано моделью"), r.total.compact("output"))
    r.service?.values?.get("total")?.takeIf { it > 0 }?.let { Line(tr("Lunokod's own calls", "Служебные вызовы Lunokod"), Amount.compact(it)) }
    if ((v["estimate"] ?: 0.0) > 0) Line(tr("Claude at API prices", "Claude по ценам API"), r.total.compact("estimate"))
    if ((v["usd"] ?: 0.0) > 0) Line(tr("Paid through OpenRouter", "Оплачено через OpenRouter"), r.total.compact("usd"))
    if (whole && r.since > 0) Line(tr("Counted since", "Учёт ведётся с"), Times.moment(r.since.toLong()))
    if (r.total.known["total"] != r.total.n) Fine(tr("Some calls have no token counts", "Для части вызовов нет числа токенов"), Theme.yellow)
    if (r.gap) Fine(tr("Some records are missing", "Часть записей потеряна"), Theme.yellow)
} }
