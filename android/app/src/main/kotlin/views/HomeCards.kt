package ai.semenov.hegemon

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.layout.layout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.coerceIn
import androidx.compose.ui.unit.dp
import javax.crypto.Mac
import kotlin.math.min

// The cards over the projects: what's used of the agents' limits, what waits for the person, the tasks. Each is the way to its page.

private val TextStyle.tabular get() = copy(fontFeatureSettings = "tnum")
private fun Modifier.press(does: () -> Unit) = clickable(role = Role.Button, onClick = does)

@Composable private fun HomeCard(content: @Composable ColumnScope.() -> Unit) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised), content = content)

/** A card's title: a tile with an icon, the words, how things are, an arrow. */
@Composable private fun Head(glyph: Glyph, title: String, tint: Color, note: String, color: Color = Theme.muted, modifier: Modifier = Modifier) =
    Row(modifier.fillMaxWidth().heightIn(min = 48.dp).padding(horizontal = 12.dp, vertical = 6.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Box(Modifier.clip(RoundedCornerShape(9.dp)).background(tint.copy(alpha = 0.15f)).padding(7.dp)) { Sign(glyph, 13.5, tint) }
        Ends(Modifier.weight(1f), { Text(note, style = ui(13.5, FontWeight.Medium, color), maxLines = 2, overflow = TextOverflow.Ellipsis) }, keeps = true) { Text(title, style = ui(17, FontWeight.SemiBold)) }
        Box(Modifier.clip(CircleShape).background(Theme.text.copy(alpha = 0.1f)).padding(7.dp)) { Sign(Glyph.Right, 11.5, Theme.text) }
    }

// The agents

@Composable fun AgentsCard(agents: List<Agent>, now: Long, open: () -> Unit) = HomeCard {
    val c = remember(agents, now, Language.tongue) { UsageCard(agents, now) }
    if (c.gauges.isEmpty()) return@HomeCard Row(Modifier.fillMaxWidth().press(open).padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
            Text(tr("Connect an agent", "Подключите агента"), style = ui(15.5, FontWeight.SemiBold))
            Text(if (c.out.isEmpty()) trc("Claude Code, Codex, OpenCode or Antigravity: it does the work on your Mac.", "Claude Code, Codex, OpenCode или Antigravity: он и работает на вашем Маке.")
                else trc("On your Mac, but can't work yet: ", "Есть на Маке, но пока не работает: ") + c.out.joinToString(), style = quiet(13))
        }
        Box(Modifier.clip(CircleShape).background(Theme.accent).padding(8.dp)) { Sign(Glyph.Right, 11.5, Theme.ground) }
    }
    Column(Modifier.press(open)) {
        Head(Glyph.Bars, tr("Usage", "Расход"), Theme.accent, c.verdict.first, c.verdict.second)
        // With the system's large text the cells go one under another, each with the card's width
        val tall = LocalDensity.current.fontScale >= 1.3f; val inside = Modifier.fillMaxWidth().padding(start = 8.dp, end = 8.dp, top = 2.dp, bottom = 12.dp)
        when {
            c.cells.isEmpty() -> Column(inside, Arrangement.spacedBy(8.dp)) { for (some in c.gauges.chunked(if (tall) 2 else c.gauges.size)) Row { for (g in some) Column(Modifier.weight(1f), Arrangement.spacedBy(4.dp), Alignment.CenterHorizontally) {
                Ring(g, 44.dp)
                Text(g.engine.title + (g.worst?.tag?.let { " $it" } ?: ""), style = ui(12, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
            } } }
            tall -> Column(inside.padding(horizontal = 6.dp), Arrangement.spacedBy(10.dp)) { for (x in c.cells) Beside(x, Modifier.fillMaxWidth()) }
            c.cells.size > 2 -> Row(inside) { for (x in c.cells) Column(Modifier.weight(1f).padding(horizontal = 3.dp), Arrangement.spacedBy(4.dp), Alignment.CenterHorizontally) { x.gauge?.let { Ring(it, 44.dp) }; CellWords(x, 13, 1) } }
            else -> Row(inside.padding(horizontal = 6.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) { for (x in c.cells) Beside(x, Modifier.weight(1f)) }
        }
    }
}

@Composable private fun Beside(x: UsageCard.Cell, modifier: Modifier) = Row(modifier, Arrangement.spacedBy(11.dp), Alignment.CenterVertically) {
    x.gauge?.let { Ring(it, 50.dp) }
    Column(Modifier.weight(1f), Arrangement.spacedBy(1.dp)) { CellWords(x, 14.5, 2) }
}

@Composable private fun CellWords(x: UsageCard.Cell, size: Number, lines: Int) {
    x.title?.let { Text(it, style = ui(size, FontWeight.Medium), maxLines = 1, overflow = TextOverflow.Ellipsis) }
    for (l in x.lines.take(if (x.gauge == null) 3 else lines)) Row {
        Text(l.text, if (l.value != null) Modifier.weight(1f) else Modifier, style = ui(12.5, color = l.color), maxLines = 1, overflow = TextOverflow.Ellipsis)
        l.value?.let { Text(it, style = ui(12.5).tabular) }
    }
}

/** How much is used, as a ring with the percent in it; two limits counted apart are two rings, one in the other. */
@Composable private fun Ring(g: Gauge, base: Dp) {
    val d = LocalDensity.current; val size = base * d.fontScale.coerceIn(1f, 1.6f); val two = g.parts.size > 1
    val said = g.engine.title + ": " + if (g.metered) tr("paid by use", "оплата по расходу") else if (g.worst?.used == null) tr("limits not known yet", "лимиты пока неизвестны") else tr("${g.inside}% used", "потрачено ${g.inside}%")
    Box(Modifier.size(size).clearAndSetSemantics { contentDescription = said }, Alignment.Center) {
        Canvas(Modifier.size(size)) {
            val line = this.size.width * 0.085f
            fun arc(inset: Float, part: Float, color: Color, wide: Float = line) = drawArc(color, -90f, 360f * part, false, Offset(inset, inset), Size(this.size.width - 2 * inset, this.size.height - 2 * inset), style = Stroke(wide, cap = StrokeCap.Round))
            if (g.metered) arc(line / 2, 1f, Theme.muted.copy(alpha = 0.5f), line * 0.6f)
            else g.parts.forEachIndexed { i, p ->
                val inset = line / 2 + i * (line + 1.2.dp.toPx())
                arc(inset, 1f, Theme.text.copy(alpha = 0.13f))
                p.used?.takeIf { it > 0 }?.let { arc(inset, it.toFloat().coerceIn(0.02f, 1f), p.color) }
            }
        }
        // By the ring's size, which grows itself
        androidx.compose.runtime.CompositionLocalProvider(LocalDensity provides Density(d.density, 1f)) {
            Text(g.inside, style = ui(size.value * (if (two) 0.25f else 0.28f) / if (g.inside.length > 3) 1.25f else 1f, FontWeight.SemiBold, g.color).tabular, maxLines = 1)
        }
    }
}

// What waits for the person

fun InboxEntry.glyph() = when (need) { "allow" -> Glyph.Unlock; "do" -> Glyph.Hand; "know" -> Glyph.Info; else -> if (failed) Glyph.Warning else Glyph.Ask }

@Composable fun InboxCard(rows: List<InboxEntry>, all: () -> Unit, open: (InboxEntry) -> Unit) = HomeCard {
    val label = tr("Inbox: ${rows.size}", "Входящие: ${rows.size}")
    Row(Modifier.fillMaxWidth().press(all).heightIn(min = 48.dp).padding(horizontal = 16.dp).clearAndSetSemantics { contentDescription = label }, Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Text(tr("Inbox", "Входящие"), style = ui(17, FontWeight.SemiBold))
        Box(Modifier.clip(CircleShape).background(Theme.attention).widthIn(min = 22.dp).padding(horizontal = 6.dp, vertical = 1.dp), Alignment.Center) { Text("${rows.size}", style = ui(14, FontWeight.Bold, Theme.ground).tabular) }
        if (LocalDensity.current.fontScale > 1.5f) Box(Modifier.weight(1f)) else Text(tr("All", "Все"), Modifier.weight(1f), style = ui(13.5, FontWeight.Medium), textAlign = TextAlign.End) // no room beside the count: the arrow says it
        Sign(Glyph.Right, 11, Theme.muted)
    }
    rows.take(most).forEach { e ->
        Between(); Row(Modifier.fillMaxWidth().press { open(e) }.padding(horizontal = 16.dp, vertical = 10.dp), Arrangement.spacedBy(11.dp)) {
            Sign(e.glyph(), 14, Theme.attention, Modifier.padding(top = 3.dp))
            Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(plainLine(e.asks), style = ui(15), maxLines = 2, overflow = TextOverflow.Ellipsis)
                e.command?.ifEmpty { null }?.let { Text(it, style = code(12, color = Theme.codeText), maxLines = 1, overflow = TextOverflow.Ellipsis) }
                Text(two(e.place, Theme.violet, " · " + e.needs, Theme.muted), style = ui(12.5), maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
    if (rows.size > most) Text((rows.size - most).let { tr("$it more", "и ещё $it") }, Modifier.fillMaxWidth().press(all).padding(horizontal = 16.dp, vertical = 10.dp), style = ui(13, color = Theme.muted))
}
private const val most = 3

// The tasks

@Composable fun TasksCard(tasks: List<Todo>, latest: FeedRow?, days: TaskDays?, now: Long, go: (Route) -> Unit) = HomeCard {
    Head(Glyph.Checklist, tr("Tasks", "Задачи"), Theme.violet, tr("All", "Все"), modifier = Modifier.press { go(Route.Tasks()) })
    val tall = LocalDensity.current.fontScale >= 1.3f // the words under the numbers were broken by letters: then one under another
    Counts(tall) { cell ->
        fun n(stage: String) = tasks.count { it.stage == stage }
        val waiting = n("waiting")
        Count(cell, n("needs_you"), tr("Needs you", "Ждёт вас"), Theme.attention) { go(Route.Tasks("needs_you")) }
        Count(cell, Home.works(tasks.filter { it.stage == "running" }).size, tr("In progress", "В работе"), Theme.accent) { go(Route.Tasks("running")) }
        if (waiting > 0) Count(cell, waiting, tr("Waiting", "В ожидании"), Theme.violet) { go(Route.Tasks("waiting")) }
        Count(cell, n("new"), tr("Not started", "Не начаты"), Theme.link) { go(Route.Tasks("new")) }
    }
    val done = Home.doneToday(tasks, now)
    Between(); Row(Modifier.fillMaxWidth().press { go(Route.Done) }.heightIn(min = 48.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
        Text("$done", style = ui(18, FontWeight.SemiBold, if (done == 0) Theme.faint else Theme.accent).tabular)
        Text(tr("done today", "готово сегодня"), Modifier.weight(1f), style = ui(13.5, color = Theme.muted))
        if (days != null && !tall) LatelyBars(remember(days, now, done) { DoneDays(days, null, now).lately(done) }, Modifier.width(118.dp).height(24.dp))
        Sign(Glyph.Right, 11, Theme.muted)
    }
    if (latest != null) { Between(); Row(Modifier.fillMaxWidth().press { go(Route.Feed) }.heightIn(min = 48.dp).padding(horizontal = 16.dp), Arrangement.spacedBy(9.dp), Alignment.CenterVertically) {
        Text(tr("Activity", "Лента"), style = ui(13.5, color = Theme.muted))
        FeedMark(latest.kind)
        Text(plainLine(latest.name), Modifier.weight(1f), style = ui(14), maxLines = 1, overflow = TextOverflow.Ellipsis)
        if (!tall) Text(Times.clock(latest.at.toLong()), style = ui(12.5, color = Theme.faint).tabular)
        Sign(Glyph.Right, 11, Theme.muted)
    } }
}

@Composable private fun Counts(tall: Boolean, content: @Composable (Modifier?) -> Unit) = if (tall) Column(Modifier.fillMaxWidth().padding(horizontal = 14.dp)) { content(null) } else Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp)) { content(Modifier.weight(1f)) }
/** `cell`: its place in a row; without one it's a line by itself. */
@Composable private fun Count(cell: Modifier?, n: Int, name: String, color: Color, open: () -> Unit) =
    if (cell == null) Row(Modifier.fillMaxWidth().press(open).heightIn(min = 48.dp).clearAndSetSemantics { contentDescription = "$name: $n" }, Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Text("$n", Modifier.widthIn(min = 30.dp), style = ui(20, FontWeight.SemiBold, if (n == 0) Theme.faint else color).tabular); Text(name, style = ui(14, color = Theme.muted))
    } else Column(cell.clip(RoundedCornerShape(10.dp)).press(open).padding(horizontal = 2.dp, vertical = 6.dp).clearAndSetSemantics { contentDescription = "$name: $n" }, horizontalAlignment = Alignment.CenterHorizontally) {
        Text("$n", style = ui(22, FontWeight.SemiBold, if (n == 0) Theme.faint else color).tabular)
        Text(name, style = ui(12.5, color = Theme.muted), textAlign = TextAlign.Center, maxLines = 2)
    }

/** `strong`: what matters now is filled. */
@Composable fun FeedMark(kind: String, strong: Boolean = kind == "asked" || kind == "failed" || kind == "done", size: Number = 9) {
    val (glyph, color) = when (kind) {
        "asked" -> Glyph.Ask to Theme.attention
        "failed" -> Glyph.Warning to Theme.attention
        "added" -> Glyph.Plus to Theme.link
        "answered" -> Glyph.Bubble to Theme.link
        "project" -> Glyph.Folder to Theme.violet
        "cancelled" -> Glyph.Cross to Theme.muted
        "undone" -> Glyph.Back to Theme.muted
        "started" -> Glyph.Play to Theme.accent
        "done" -> Glyph.Check to Theme.accent
        else -> Glyph.Dot to Theme.accent
    }
    Box(Modifier.clip(CircleShape).background(if (strong) color else color.copy(alpha = 0.14f)).padding(5.dp)) { Sign(glyph, size, if (strong) Theme.ground else color) }
}
