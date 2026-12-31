package ai.semenov.hegemon

import android.os.SystemClock
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.flow.first

// Comments under a question or a task, and the parts their pages share (Comments.swift, Authors.swift, TaskPage.swift).

/** What's pressed on a page, flat as the tasks' cards. */
@Composable fun Modifier.pageCard(open: (() -> Unit)? = null) = fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).then(if (open != null) Modifier.clickable(role = Role.Button, onClick = open) else Modifier).padding(horizontal = 12.dp, vertical = 10.dp)

/** The small sign and the name in a line, with the time after it. `what`: before the name. */
@OptIn(ExperimentalLayoutApi::class)
@Composable fun AuthorLine(by: Author, here: String?, at: Long, what: String? = null) = Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
    AuthorSign(by)
    FlowRow(horizontalArrangement = Arrangement.spacedBy(7.dp)) {
        Text(two(what?.let { "$it " }.orEmpty(), Theme.muted, by.words(here), by.color), style = ui(13.5, FontWeight.Medium))
        Text(Times.moment(at), style = ui(12.5, color = Theme.faint).figures)
    }
}

private const val LINES = 4
/** A long text folded to a few lines: only where at least as much again is hidden, so that "Show all" always opens something. `whole`: as it's shown unfolded. */
@Composable fun Folded(text: String, style: TextStyle, folds: Boolean = true, whole: @Composable () -> Unit) {
    if (!folds || text.length <= 120 && text.count { it == '\n' } < LINES * 2 - 1) return whole()
    var open by rememberSaveable { mutableStateOf(false) }; val measurer = rememberTextMeasurer(1)
    BoxWithConstraints(Modifier.fillMaxWidth()) {
        val wide = constraints.maxWidth
        val long = text.length > 1200 || remember(text, wide, style) { measurer.measure(text, style, constraints = Constraints(maxWidth = wide)).lineCount >= LINES * 2 }
        Column {
            if (long && !open) Marked(text, style, Modifier.clickable { open = true }, max = LINES) else whole()
            if (long) Text(if (open) tr("Hide", "Скрыть") else tr("Show all", "Показать целиком"), Modifier.clip(CircleShape).clickable(role = Role.Button) { open = !open }.heightIn(min = 40.dp).wrapContentHeight().padding(end = 16.dp), style = ui(13, FontWeight.Medium, Theme.accent))
        }
    }
}

/** `above`: the comment that stands whole on the page's top, here a line. `answering`: whose answer is on its way. `open`: it waits for a decision. */
fun LazyListScope.comments(rows: List<Remark>, here: String?, task: Todo?, above: String?, answering: Author?, open: Boolean) {
    val talk = rows.count { it is Remark.One && it.c.isTalk }
    item(" comments") { Column(Modifier.padding(top = 8.dp, bottom = 14.dp)) {
        HorizontalDivider(color = Theme.line)
        Row(Modifier.padding(top = 14.dp), Arrangement.spacedBy(6.dp), Alignment.Bottom) {
            Text(tr("Comments", "Комментарии"), Modifier.semantics { heading() }, style = ui(17, FontWeight.SemiBold))
            if (talk > 0) Text("$talk", style = ui(14, color = Theme.muted).figures)
        }
    } }
    items(rows, { it.key }, { it::class }) { r -> when (r) {
        is Remark.Day -> Text(Times.label(r.at), Modifier.padding(top = 4.dp, bottom = 10.dp).semantics { heading() }, style = ui(12.5, FontWeight.Medium, Theme.muted))
        is Remark.Steps -> StepRows(r.all, here)
        is Remark.One -> if (r.c.kind == "event" || r.c.id == above) EventRow(r.c, here, task, r.c.id == above) else CommentRow(r.c, here)
    } }
    if (answering != null) item(" answering") { Row(Modifier.padding(bottom = 14.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        AuthorSign(answering, 28)
        Text(two(answering.words(here) + " ", answering.color, tr("is writing an answer", "пишет ответ"), Theme.muted), Modifier.shimmer(), style = ui(14, FontWeight.Medium))
    } }
    else if (rows.isEmpty()) item(" none") { Text(if (open) tr("Ask anything about it here. The question stays open till you decide.", "Здесь можно спросить о чём угодно. Вопрос останется открытым, пока вы не решите.") else tr("No comments", "Комментариев нет"), style = quiet(14.5)) }
}
/** How many rows `comments` puts after its last one. */
fun after(answering: Author?) = if (answering != null) 1 else 0

private val side = 28.dp

@Composable private fun StepRows(all: List<Comment>, here: String?) = Column(Modifier.padding(bottom = 14.dp), Arrangement.spacedBy(9.dp)) {
    var open by rememberSaveable { mutableStateOf(false) }; val last = all.last(); val who = Engine.of(last.by.engine)?.title ?: last.by.words(here); val n = all.size
    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp)).clickable(role = Role.Button) { open = !open }.heightIn(min = 40.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Box(Modifier.width(side), Alignment.Center) { Sign(if (open) Glyph.Down else Glyph.Right, 10.5, Theme.muted) }
        Text(tr(if (n == 1) "1 step of $who" else "$n steps of $who", "$who: " + many(n, "шаг", "шага", "шагов")), Modifier.weight(1f), style = ui(13.5, FontWeight.Medium, Theme.muted))
        Text(Times.clock(last.at.toLong()), style = small)
    }
    for (c in if (open) all else listOf(last)) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Spot(Theme.accent.copy(alpha = 0.7f))
        val words = remember(c.text) { Markdown.plain(c.words) }; val style = ui(14.5, color = Theme.muted).airy(1.3f)
        Box(Modifier.weight(1f)) { Folded(words, style) { Rich(remember(words) { Words.plain(words) }, style) } }
        if (open) Text(Times.clock(c.at.toLong()), style = small)
    }
}

/** A dot in the middle of the first line. */
@Composable private fun Spot(color: Color) = Box(Modifier.width(side).height(with(LocalDensity.current) { 20.sp.toDp() }), Alignment.Center) { Box(Modifier.size(6.dp).background(color, CircleShape)) }

/** Something that happened, in a quiet line; or a report that stands whole on the page's top. */
@Composable private fun EventRow(c: Comment, here: String?, task: Todo?, above: Boolean) = Row(Modifier.fillMaxWidth().padding(bottom = 12.dp), Arrangement.spacedBy(10.dp)) {
    val who = c.by.words(here)
    val words = if (above) when (c.kind) {
        "ask" -> tr("$who: asks you, the question is above", "$who: задал вопрос, он вверху страницы")
        "report" -> tr("$who: the report is above", "$who: отчёт вверху страницы")
        else -> tr("$who: what went wrong is above", "$who: что пошло не так, написано вверху")
    } else if (c.event != null && task != null) task.eventWords(c.event, c.by, here.orEmpty()) else c.words
    Spot(if (above) c.by.color else when (c.event?.kind) {
        "started", "reopened", "ready", "merged", "done", "runs", "ran" -> Theme.accent
        "failed" -> Theme.attention
        "added", "agreed", "restored" -> Theme.link
        else -> Theme.faint
    })
    Rich(remember(words) { Words.plain(words) }, ui(14, color = Theme.muted).airy(1.3f), Modifier.weight(1f))
    Text(Times.clock(c.at.toLong()), style = small)
}

/** Something said: whose, when, the words. */
@Composable private fun CommentRow(c: Comment, here: String?) = Row(Modifier.fillMaxWidth().padding(bottom = 18.dp), Arrangement.spacedBy(10.dp)) {
    AuthorSign(c.by, 28)
    Column(Modifier.weight(1f).padding(top = 4.dp), Arrangement.spacedBy(5.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(c.by.words(here), Modifier.weight(1f, false).alignByBaseline(), style = ui(14.5, FontWeight.SemiBold, c.by.color)); Text(Times.clock(c.at.toLong()), Modifier.alignByBaseline(), style = small)
        }
        // What the words are, when they aren't just words
        when (c.kind) {
            "ask" -> tr("Asks you", "Спрашивает вас") to Theme.attention
            "report" -> tr("Report", "Отчёт") to Theme.accent
            "failed" -> tr("Didn't go through", "Не получилось") to Theme.attention
            "edit" -> tr("Changed the task's text", "Изменил текст задачи") to Theme.muted
            else -> if (c.decided) tr("Decision", "Решение") to Theme.accent else if (c.passed) tr("Handed on to the task", "Передано в задачу") to Theme.muted else null
        }?.let { (words, color) -> Text(words, style = ui(13, FontWeight.Medium, color)) }
        val words = c.words; val own = c.by.kind == "user" && !c.passed
        if (c.kind == "edit") WasNow(c.was, words)
        else if (words.isNotEmpty()) SelectionContainer { Folded(remember(words) { if (own) words else Markdown.plain(words) }, ui(16).airy(), c.by.kind != "user" && words.length > 1500) { if (own) Rich(remember(words) { Words.plain(words) }, ui(16.5).airy()) else Blocks(words) } }
        c.with?.words?.let { Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Clip, 12, Theme.muted); Text(it, style = ui(13, color = Theme.muted)) } }
        when (c.state) {
            "sending", "queued" -> Text(tr("On its way", "Отправляется"), style = small)
            "failed" -> Text(tr("Not sent", "Не отправлено"), style = ui(12, color = Theme.red))
        }
    }
}

/** What of a text went and what came: only the lines that changed, all of it by a tap. */
@Composable private fun WasNow(was: String?, now: String) {
    val style = ui(14.5, color = Theme.muted).airy(1.3f)
    if (was.isNullOrEmpty()) return Folded(remember(now) { Markdown.plain(now) }, style) { Blocks(now) }
    var whole by rememberSaveable { mutableStateOf(false) }; val all = remember(was, now) { changedLines(was, now) }
    Column(verticalArrangement = Arrangement.spacedBy(7.dp)) {
        for ((new, line) in if (whole) all else all.take(6)) {
            val label = (if (new) tr("Now: ", "Стало: ") else tr("Was: ", "Было: ")) + line
            Row(Modifier.clearAndSetSemantics { contentDescription = label }, Arrangement.spacedBy(8.dp)) {
                Text(if (new) "+" else "−", style = code(14, color = if (new) Theme.green else Theme.red))
                Text(remember(line) { Markdown.plain(line) }, style = if (new) style.copy(color = Theme.text) else style.copy(textDecoration = TextDecoration.LineThrough), maxLines = if (whole) Int.MAX_VALUE else 3, overflow = TextOverflow.Ellipsis)
            }
        }
        if (all.size > 6 || all.any { it.second.length > 150 }) Text(if (whole) tr("Hide", "Скрыть") else tr("Show all changes", "Показать все изменения"), Modifier.clip(CircleShape).clickable(role = Role.Button) { whole = !whole }.heightIn(min = 40.dp).wrapContentHeight().padding(end = 16.dp), style = ui(13, FontWeight.Medium, Theme.accent))
    }
}

/** A question's words, larger, with the bar beside them. */
@Composable fun Asked(text: String) = Rich(remember(text) { Words(text) }, ui(17, FontWeight.Medium).airy(), Modifier.fillMaxWidth().beside(Theme.aurora))

/** For taps meant for what was there a moment ago: they don't count. */
@Composable fun <T> settled(of: Any?, does: (T) -> Unit): (T) -> Unit {
    val since = remember(of) { SystemClock.uptimeMillis() }
    return { if (SystemClock.uptimeMillis() - since > 600) does(it) }
}

/** What was just said here goes to the top, with the answer to it under it. `last`: the last word; `at`: how many rows are after it, to the page's end. */
@Composable fun GoesToSaid(list: LazyListState, last: Comment?, at: Int, said: Boolean, answered: () -> Unit) {
    val now by rememberUpdatedState(at)
    LaunchedEffect(last?.id) {
        if (last == null || !said) return@LaunchedEffect
        if (last.by.kind != "user") answered()
        withFrameNanos {}; withFrameNanos {} // the list has the row only then
        list.animateScrollToItem(maxOf(0, list.layoutInfo.totalItemsCount - 1 - now))
    }
}
