package ai.semenov.hegemon

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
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
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.core.graphics.scale
import java.time.LocalDate
import java.util.Locale
import kotlin.math.min
import kotlin.math.roundToInt
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import okhttp3.Request

// Behind the lists of tasks: every finished one, by the day, with the chart over them; how they go; what they use (DoneHistory.swift, DoneChart.swift, DoneStats.swift).

/** The days with finished tasks, for the small bars: asked for once a day, in between only today changes, and that the list tells. */
@Composable fun Store.daysNow(now: Long): TaskDays? {
    val day = TaskDays.of(now); val online = connection == Connection.Online
    LaunchedEffect(this, day, online) { if (online && fetched.daysOf != day && fetched.days.ask(TaskDays.path()) == null) fetched.daysOf = day }
    return fetched.days[TaskDays.path()]
}

/** Two weeks in small bars, today's the bright one, no numbers: the way to the history. */
@Composable fun LatelyBars(days: List<Int>, modifier: Modifier, space: Dp = 3.dp) = Canvas(modifier) {
    val most = maxOf(1, days.max()); val gap = space.toPx(); val w = (size.width - gap * (days.size - 1)) / days.size
    days.forEachIndexed { i, n ->
        val h = if (n == 0) 2.dp.toPx() else maxOf(3.dp.toPx(), size.height * n / most)
        drawRoundRect(if (n == 0) Theme.faint.copy(alpha = 0.6f) else Theme.accent.copy(alpha = if (i == days.lastIndex) 1f else 0.45f), Offset(i * (w + gap), size.height - h), Size(w, h), CornerRadius(minOf(3.dp.toPx(), size.height / 10, h / 2)))
    }
}

private enum class DoneTab { Tasks, Stats, Usage;
    val title get() = when (this) { Tasks -> tr("Tasks", "Задачи"); Stats -> tr("Statistics", "Статистика"); Usage -> tr("Usage", "Расход") }
}

@Composable fun DonePage(store: Store, back: () -> Unit, go: (Route) -> Unit) {
    var tab by rememberSaveable { mutableStateOf(DoneTab.Tasks) }
    val tabs: @Composable () -> Unit = { ChoiceBar(if (store.server?.can("usage") == true || tab == DoneTab.Usage) DoneTab.entries else listOf(DoneTab.Tasks, DoneTab.Stats), tab, { it.title }, Modifier.wide().padding(horizontal = 16.dp).padding(bottom = 8.dp)) { tab = it } }
    val title = if (tab == DoneTab.Usage) tr("Agents and usage", "Агенты и расход") else tr("Done tasks", "Сделанные задачи")
    // Each half as it was left, with what was searched for and how far down it was
    val kept = rememberSaveableStateHolder()
    kept.SaveableStateProvider(tab) { when (tab) {
        DoneTab.Tasks -> DoneTasks(store, title, tabs, back, go)
        DoneTab.Stats -> Page(title, back, tabs) { StatsParts(store) }
        DoneTab.Usage -> Page(title, back, tabs) { UsageParts(store, go) }
    } }
}

/** A bar of the chart leads to its day: the list goes on from there, so nothing between has to be fetched. */
@Composable private fun DoneTasks(store: Store, title: String, tabs: @Composable () -> Unit, back: () -> Unit, go: (Route) -> Unit) {
    val done = store.fetched.done; val query = rememberTextFieldState(); val q = query.text.toString().trim(); val state = rememberLazyListState(); val now by minute()
    var project by rememberSaveable { mutableStateOf<String?>(null) }; var scale by rememberSaveable { mutableStateOf(DoneScale.Days) }
    /** The picked bar; null: the one going on now, also once the next day begins. */
    var picked by rememberSaveable { mutableStateOf<LocalDate?>(null) }
    val ends = store.list?.tasks?.rows.orEmpty().filter { it.done != null }.map { it.id }; var held by remember { mutableStateOf<Todo?>(null) }; val online = store.connection == Connection.Online
    val all = store.fetched.days[TaskDays.path()] ?: TaskDays(); val hits = if (q.isEmpty()) null else store.fetched.days[TaskDays.path(q)]
    val days = remember(hits, all, project, now) { DoneDays(hits ?: all, project, now) }
    val ask = DoneAsk(q, project, if (q.isEmpty()) picked?.let { days.end(it, scale) } else null).query; var typed by remember { mutableStateOf(q) }
    LaunchedEffect(ask, ends, online) {
        if (done.q != ask) { if (typed != q) { delay(200); state.scrollToItem(0) }; typed = q; done.fresh(ask) } else if (!done.loaded || state.firstVisibleItemIndex == 0) done.fresh(ask)
        launch { store.fetched.days.ask(TaskDays.path()) }; if (q.isNotEmpty()) launch { store.fetched.days.ask(TaskDays.path(q)) }
    }
    ListPage(title, back, state, over = { tabs(); SearchField(query, tr("Words or hgm-…", "Слова или hgm-…")) }) {
        if (all.days.isNotEmpty()) {
            if (q.isEmpty()) item(" chart") { DoneChart(days, scale, picked, { scale = it; picked = null }) { picked = it } }
            val names = all.projects
            if (names.size > 1) item(" projects") {
                val found = if (q.isEmpty()) days.projects(picked, scale) else TaskDays.sum(hits?.days.orEmpty().map { it.projects })
                LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    item(" all") { Chip(tr("All", "Все"), found.values.sum(), Theme.text, project == null) { project = null } }
                    items(names, { it }) { n -> Chip(n, found[n] ?: 0, Theme.violet, project == n) { project = if (project == n) null else n } }
                }
            }
        }
        // Those cancelled that day are here too, and not counted
        byDay(done.rows, { it.done ?: 0.0 }, { it.id }, Theme.accent, { d -> maxOf(days.count(d), done.rows.count { it.status == Stage.Done && TaskDays.of((it.done ?: 0.0).toLong()) == d }) }) { t ->
            TaskCard(t, project = t.project.takeIf { store.several && project == null && it.isNotEmpty() }, hold = { held = t }) { store.openTask(t, go) }
        }
        if (done.rows.isEmpty()) when {
            !done.loaded -> nothing(null, done.problem, done.problem == null)
            q.isNotEmpty() -> nothing(tr("Nothing found", "Ничего не нашлось"), tr("It looks in the names, texts, reports and numbers of done tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам сделанных задач."))
            all.days.isEmpty() -> nothing(tr("Nothing done yet", "Сделанных задач пока нет"), tr("Once a task is done, it's here.", "Когда задача будет сделана, она появится здесь."))
        }
        older(done)
    }
    held?.let { h -> TaskMenu(h, h.chat, store, close = { held = null }, gone = { done.fresh(done.q) }) }
}

@Composable private fun Chip(name: String, n: Int?, color: Color, on: Boolean, press: () -> Unit) =
    Row(Modifier.clip(CircleShape).background(if (on) Color.White.copy(alpha = 0.16f) else Theme.raised).selectable(on, role = Role.Tab, onClick = press).heightIn(min = 42.dp).padding(horizontal = 14.dp), Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
        Text(name, style = ui(14, FontWeight.Medium, color), maxLines = 1)
        if (n != null) Text("$n", style = ui(13, color = if (n == 0) Theme.faint else Theme.muted).figures)
    }

// The chart

@Composable private fun DoneChart(days: DoneDays, scale: DoneScale, picked: LocalDate?, turn: (DoneScale) -> Unit, pick: (LocalDate?) -> Unit) {
    val bars = remember(days, scale) { days.bars(scale) }; val bar = bars.firstOrNull { it.start == picked } ?: bars.last()
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).padding(vertical = 12.dp), Arrangement.spacedBy(12.dp)) {
        ChoiceBar(DoneScale.entries, scale, { it.title }, Modifier.padding(horizontal = 12.dp), Theme.ground.copy(alpha = 0.6f), turn)
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), Arrangement.spacedBy(12.dp), Alignment.Bottom) {
            Column(Modifier.weight(1f)) { Text("${bar.n}", style = ui(38, FontWeight.SemiBold)); Text(days.name(bar.start, scale), style = ui(14.5, color = Theme.muted)) }
            // The latest bar may have slid far away
            if (picked != null) Box(Modifier.clip(CircleShape).background(Color.White.copy(alpha = 0.1f)).clickable(role = Role.Button) { pick(null) }.heightIn(min = 40.dp).padding(horizontal = 14.dp), Alignment.Center) { Text(tr("To today", "К сегодня"), style = ui(13.5, FontWeight.Medium)) }
            else Column(horizontalAlignment = Alignment.End) {
                Text(tr("${days.week} in 7 days", "${days.week} за 7 дней"), style = quiet(13).figures); Text(tr("${days.total} in all", "${days.total} всего"), style = quiet(13).figures)
            }
        }
        Bounded { key(scale) { Bars(bars, bar.start, days, scale) { pick(if (it == bars.last().start) null else it) } } } // each scale begins at its latest
    }
}

/** The bars fill the width, and slide when there are more. Each has its number, so there's no axis. */
@Composable private fun Bars(bars: List<DoneBar>, picked: LocalDate, days: DoneDays, scale: DoneScale, pick: (LocalDate) -> Unit) = BoxWithConstraints(Modifier.fillMaxWidth()) {
    val inner = maxWidth - 20.dp; val fit = maxOf(1, (inner / 46.dp).toInt()) // whole ones, so none is cut at the left
    val first = days.first(scale); val shown = remember(bars, fit) { bars.takeLast(maxOf(fit, bars.count { it.start >= first })).reversed() }
    val most = maxOf(1, bars.maxOf { it.n }); val state = rememberLazyListState(); val last = bars.last().start
    LaunchedEffect(picked == last) { if (picked == last && state.firstVisibleItemIndex > 0) state.animateScrollToItem(0) }
    LazyRow(state = state, reverseLayout = true, contentPadding = PaddingValues(horizontal = 10.dp)) { items(shown, { it.start.toString() }) { b ->
        val on = b.start == picked; val (top, under) = days.label(b.start, scale); val said = "${days.name(b.start, scale)}: ${b.n}"; val h = if (b.n == 0) 2.dp else maxOf(4.dp, 96.dp * b.n / most)
        Column(Modifier.width(inner / fit).selectable(on, interactionSource = null, indication = null, role = Role.Button) { pick(b.start) }.clearAndSetSemantics { contentDescription = said; selected = on; onClick { pick(b.start); true } }, horizontalAlignment = Alignment.CenterHorizontally) {
            Spacer(Modifier.height(96.dp - h))
            Text(if (b.n == 0) " " else "${b.n}", Modifier.padding(bottom = 4.dp), style = ui(12.5, if (on) FontWeight.SemiBold else FontWeight.Normal, if (on) Theme.text else Theme.muted), maxLines = 1)
            Bar(h, b.n > 0, on)
            Text(top, Modifier.padding(top = 7.dp), style = ui(11.5, color = if (on) Theme.text else Theme.muted), maxLines = 1)
            Text(under, style = ui(11.5, color = if (on) Theme.muted else Theme.faint), maxLines = 1)
        }
    } }
}
@Composable private fun Bar(h: Dp, some: Boolean, on: Boolean) = Box(Modifier.size(22.dp, h).clip(RoundedCornerShape(topStart = 4.dp, topEnd = 4.dp)).background(if (some) Theme.accent.copy(alpha = if (on) 1f else 0.45f) else Theme.faint.copy(alpha = 0.6f)))

// The statistics

private fun day(s: String, template: String = "dMMMM") = TaskDays.date(s)?.let { TaskDays.words(template, it) } ?: s

/** How long the tasks take, where the time goes, the agents' hours, how many needed the person, by project and by model. */
@Composable private fun StatsParts(store: Store) {
    var period by rememberSaveable { mutableIntStateOf(7) }; var problem by remember { mutableStateOf<String?>(null) }
    val path = TaskStats.path(period); val s = store.fetched.stats[path]; val online = store.connection == Connection.Online; val done = store.list?.tasks?.rows.orEmpty().filter { it.stage == "done" }.map { it.id }
    LaunchedEffect(path, done, online) { problem = null; problem = store.fetched.stats.ask(path) }
    Row(Modifier.horizontalScroll(rememberScrollState()), Arrangement.spacedBy(8.dp)) { for (p in listOf(7, 30, 0)) Chip(Usage.period(p), null, if (p == period) Theme.text else Theme.muted, p == period) { period = p } }
    if (s == null || s.since.isEmpty()) return Box(Modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 60.dp), Alignment.Center) {
        val words = if (s != null) tr("Once tasks are done, it's here how they went.", "Когда будут сделанные задачи, здесь будет видно, как они шли.") else problem
        if (words == null) Waiting() else Text(words, style = quiet(14.5), textAlign = TextAlign.Center)
    }
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Fine(tr(if (s.done == 1) "1 task done" else "${s.done} tasks done", many(s.done, "задача сделана", "задачи сделано", "задач сделано")) + " · " + day(s.since).let { tr("counted since $it", "считается с $it") }, modifier = Modifier.padding(horizontal = 4.dp))
        Lasts(s)
        s.parts?.let { Goes(it, s.mergeSince) }
        if (s.agents > 0) Work(s)
        if (s.done > 0) {
            Alone(s)
            Most(tr("By project", "По проектам"), s.projects, Theme.violet)
            Most(tr("By model", "По моделям"), s.models, Theme.text, tr("Harder tasks go to stronger models, so this isn't a race.", "Сильным моделям достаются задачи труднее, так что это не соревнование."))
        }
    }
}

@Composable private fun Titled(title: String, right: String? = null, content: @Composable ColumnScope.() -> Unit) = Plate(Modifier.padding(horizontal = 16.dp, vertical = 14.dp)) { Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    // Under each other when the letters are large
    FlowRow(Modifier.fillMaxWidth(), Arrangement.SpaceBetween) { Text(title, Modifier.semantics { heading() }, style = ui(15.5, FontWeight.SemiBold)); if (right != null) Text(right, style = ui(13, color = Theme.muted)) }
    content()
} }
@Composable private fun Numbers(vararg all: Pair<String, String>) = Bounded { Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) { for ((value, name) in all) Column(Modifier.weight(1f).semantics(mergeDescendants = true) {}, Arrangement.spacedBy(2.dp)) {
    Text(value, style = ui(24, FontWeight.SemiBold), maxLines = 1); Text(name, style = ui(13, color = Theme.muted))
} } }
@Composable private fun Line(name: String, value: String, color: Color = Theme.text) = Ends(Modifier.semantics(mergeDescendants = true) {}, { Text(value, style = ui(14.5, FontWeight.SemiBold, color).figures) }) { Text(name, style = ui(14.5)) }

@Composable private fun Lasts(s: TaskStats) = Titled(tr("How long a task takes", "Сколько занимает задача")) {
    if (s.parts == null && s.work == 0.0) return@Titled Fine(tr("Too few tasks to say: it takes ${TaskStats.enough}.", "Задач пока мало, чтобы судить: нужно ${TaskStats.enough}."))
    fun span(ms: Double, known: Boolean) = if (known) Times.span(ms.toLong()) else "—"
    Numbers(span(s.total, s.parts != null) to tr("request to done", "от просьбы до готового"), span(s.queue, s.parts != null) to tr("in the queue", "в очереди"), span(s.work, s.work > 0) to tr("work", "работа"))
    if (s.weeks.count { it.total > 0 } > 1) Weeks(s.weeks.takeLast(8))
    fun minutes(ms: Double) = maxOf(1, (ms / 60000).roundToInt())
    val usual = minutes(s.low).let { Times.range(it, maxOf(it + 1, minutes(s.high))) }
    Fine(tr("Medians: half the tasks take less.", "Это медианы: половина задач занимает меньше.") + if (s.work > 0) " " + tr("Half of them are worked on for $usual.", "Работа над половиной из них идёт $usual.") else "")
}

/** From the request to done, week by week, of all the time whatever the period. The unit is in the title: with it the numbers run into each other. */
@Composable private fun Weeks(weeks: List<TaskStats.Week>) = Column(Modifier.padding(top = 4.dp), Arrangement.spacedBy(8.dp)) {
    val most = weeks.maxOf { it.total }; val long = most >= 99.5 * 60000
    fun value(ms: Double) = if (long) String.format(Locale.ROOT, "%.1f", ms / 3600_000).let { tr(it, it.replace('.', ',')) } else "${maxOf(1, (ms / 60000).roundToInt())}"
    Text(if (long) tr("Request to done, by week, hours", "От просьбы до готового по неделям, ч") else tr("Request to done, by week, minutes", "От просьбы до готового по неделям, мин"), style = ui(13, color = Theme.muted))
    Bounded { Row(verticalAlignment = Alignment.Bottom) { weeks.forEachIndexed { i, w ->
        val on = i == weeks.lastIndex; val said = day(w.week).let { tr("Week of $it", "Неделя с $it") } + ": " + if (w.total > 0) Times.span(w.total.toLong()) else tr("too few tasks", "мало задач")
        Column(Modifier.weight(1f).clearAndSetSemantics { contentDescription = said }, horizontalAlignment = Alignment.CenterHorizontally) {
            Text(if (w.total > 0) value(w.total) else "—", Modifier.padding(bottom = 4.dp), style = ui(12, if (on) FontWeight.SemiBold else FontWeight.Normal, if (on) Theme.text else Theme.muted), maxLines = 1)
            Bar(if (w.total > 0) maxOf(4.dp, 64.dp * (w.total / most).toFloat()) else 2.dp, w.total > 0, on)
            Text(day(w.week, "d"), Modifier.padding(top = 7.dp), style = ui(11.5, color = if (on) Theme.text else Theme.muted), maxLines = 1)
            Text(day(w.week, "LLL"), style = ui(11.5, color = if (on) Theme.muted else Theme.faint), maxLines = 1)
        }
    } } }
}

@Composable private fun Goes(p: TaskStats.Parts, since: String?) = Titled(tr("Where the time goes", "Куда уходит время")) {
    val parts = listOf(Triple(tr("In the queue", "В очереди"), p.queue, Theme.link), Triple(tr("Work", "Работа"), p.work, Theme.accent), Triple(tr("Waiting to merge", "Ждёт слияния"), p.merge, Theme.violet),
        Triple(tr("Waiting for you", "Ждёт вас"), p.you, Theme.attention), Triple(tr("Limits and other waits", "Лимиты и другие ожидания"), p.other, Theme.muted)).filter { it.second > 0 }
    val all = maxOf(1.0, parts.sumOf { it.second })
    // The thin ones are kept wide enough to see
    Row(Modifier.fillMaxWidth().height(16.dp), Arrangement.spacedBy(2.dp)) { for ((_, ms, color) in parts) Box(Modifier.weight(maxOf(0.013, ms / all).toFloat()).fillMaxHeight().clip(RoundedCornerShape(3.dp)).background(color)) }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) { for ((name, ms, color) in parts) Row(horizontalArrangement = Arrangement.spacedBy(9.dp), verticalAlignment = Alignment.CenterVertically) {
        val share = (100 * ms / all).roundToInt()
        Box(Modifier.size(10.dp).clip(RoundedCornerShape(3.dp)).background(color)); Line(name, if (share < 1) "<1%" else "$share%")
    } }
    if (since != null) Fine(day(since).let { tr("Waiting to merge is counted since $it; before that it's in the work.", "Ожидание слияния считается с $it, раньше оно входило в работу.") })
}

@Composable private fun Work(s: TaskStats) = Titled(tr("Agents at work", "Работа агентов")) {
    Numbers(Times.span(s.agents.toLong()) to tr("of work", "работы"), Times.span(s.clock.toLong()) to tr("on the clock", "по часам"), "${s.most}" to tr("at once at most", "максимум сразу"))
    HorizontalDivider(color = Theme.line)
    @Composable fun Record(name: String, b: TaskStats.Best?, value: (Double) -> String) { if (b != null) Ends(Modifier.semantics(mergeDescendants = true) {}, {
        Text(value(b.n), style = ui(14.5, FontWeight.SemiBold).figures); Text(day(b.day, "dMMM"), Modifier.widthIn(min = 66.dp), style = ui(14.5, color = Theme.muted), textAlign = TextAlign.End) }) { Text(name, style = ui(14.5)) } }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Record(tr("Most done in a day", "Больше всего за день"), s.bestDone) { "${it.toInt()}" }
        Record(tr("Most hours in a day", "Больше всего часов за день"), s.bestHours) { Times.span(it.toLong()) }
        Record(tr("The longest task", "Самая долгая задача"), s.longest) { Times.span(it.toLong()) }
    }
}

@Composable private fun Alone(s: TaskStats) = Titled(tr("On their own", "Самостоятельность")) {
    if (s.done >= TaskStats.enough) {
        val share = (s.done - s.asked).toDouble() / s.done
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.CenterVertically) { Text("${(100 * share).roundToInt()}%", style = ui(24, FontWeight.SemiBold)); Text(tr("done without a question to you", "сделаны без вопросов к вам"), style = ui(14, color = Theme.muted)) }
        Meter(share, Theme.accent, 8.dp)
    }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) { for ((name, n) in listOf(tr("Asked you", "Спрашивали вас") to s.asked, tr("Broke off", "Срывались") to s.broke, tr("Came back for more", "Возвращались на доработку") to s.reopened)) Line(name, "$n", if (n == 0) Theme.muted else Theme.text) }
}

@Composable private fun Most(title: String, all: List<TaskStats.Row>, color: Color, more: String? = null) = Titled(title, tr("done · usual work", "сделано · обычно работы")) {
    var whole by rememberSaveable { mutableStateOf(false) }; val shown = if (whole || all.size <= 7) all else all.take(6); val most = maxOf(1, all.firstOrNull()?.n ?: 1)
    Bounded { Column(verticalArrangement = Arrangement.spacedBy(8.dp)) { for (r in shown) Row(Modifier.semantics(mergeDescendants = true) {}, Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Text(r.name, Modifier.width(128.dp), style = ui(14.5, color = color), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
        Box(Modifier.weight(1f)) { Box(Modifier.fillMaxWidth(maxOf(0.04f, r.n.toFloat() / most)).height(8.dp).clip(RoundedCornerShape(3.dp)).background(Theme.accent.copy(alpha = 0.45f))) }
        Text("${r.n}", style = ui(14.5, FontWeight.SemiBold).figures)
        Text(if (r.work > 0) Times.span(r.work.toLong()) else "—", Modifier.widthIn(min = 58.dp), style = ui(14.5, color = if (r.work > 0) Theme.muted else Theme.faint), textAlign = TextAlign.End, maxLines = 1)
    } } }
    if (shown.size < all.size) Box(Modifier.fillMaxWidth().clickable(role = Role.Button) { whole = true }.heightIn(min = 40.dp), Alignment.CenterStart) { Text(tr("Show all ${all.size}", "Показать все ${all.size}"), style = ui(14, FontWeight.Medium, Theme.link)) }
    listOfNotNull(if (all.any { it.n < TaskStats.enough }) tr("No time where fewer than ${TaskStats.enough} are done.", "Где сделано меньше ${TaskStats.enough}, времени нет.") else null, more).joinToString(" ").ifEmpty { null }?.let { Fine(it) }
}
