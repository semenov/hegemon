package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp

/** One color for a state everywhere. */
val Stage.color get() = when (this) { Stage.NeedsYou -> Theme.attention; Stage.Running, Stage.Done -> Theme.accent; Stage.Waiting -> Theme.violet; Stage.New -> Theme.link; Stage.Cancelled -> Theme.muted }
val Stage.glyph get() = when (this) { Stage.NeedsYou -> Glyph.Alert; Stage.Running -> Glyph.Dotted; Stage.Done -> Glyph.Check; Stage.Waiting -> Glyph.Hourglass; Stage.New -> Glyph.Circle; Stage.Cancelled -> Glyph.Cross }

/** Of a task in the chat: as it is now, or as it was if it's no longer in the list. */
@Composable fun ChatTask(item: Item, chat: ChatModel) {
    val was = item.todo ?: return; val live = chat.task(was.id); val taps = LocalTaps.current
    val gone = when (item.state) { "deleted" -> tr("Deleted", "Удалена"); "chat" -> tr("Started in the chat", "Начата в чате"); else -> null }
    TaskCard(live ?: was, gone, if (live == null && !item.state.isNullOrEmpty()) null else { { taps.task(live ?: was) } })
}

/** A task's card, the same everywhere (TaskCard.swift): a colored edge for the state, the title on top; state, time and number on a quiet line below. */
@Composable fun TaskCard(task: Todo, gone: String? = null, open: (() -> Unit)? = null) {
    val tint = if (gone != null) Theme.faint else if (task.isUndone) Theme.muted else task.standing.color
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).drawBehind { drawRect(tint, size = Size(4.dp.toPx(), size.height)) }.clickable(open != null) { open?.invoke() }
        .padding(start = 18.dp, end = 14.dp, top = 12.dp, bottom = 12.dp), Arrangement.spacedBy(4.dp)) {
        val color = if (task.status == Stage.Cancelled) Theme.muted else Theme.text
        if (task.title != null) Marked(task.title, ui(16, FontWeight.SemiBold, color).airy(1.25f), max = 2)
        else if (task.text.isNotEmpty()) Marked(remember(task) { task.plainText }, ui(16, FontWeight.Medium, color).airy(1.25f), max = 3)
        val needs = task.status == Stage.NeedsYou
        detail(task)?.let { (name, words) ->
            Text(buildAnnotatedString {
                if (name != null) withStyle(SpanStyle(fontWeight = FontWeight.SemiBold)) { append("$name: ") }
                append(styled(Inline.marks(words.take(400)), 14f, "", null))
            }, style = ui(14, color = if (needs) Theme.attention else Theme.muted).airy(1.3f), maxLines = if (needs) 2 else 1, overflow = TextOverflow.Ellipsis)
        }
        // The order is one for the person and the agent: whose doing it is, is seen where it's looked at
        if (gone == null && task.status == Stage.New && task.place != null) Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Sign(Glyph.Order, 11.5, Theme.muted, Modifier.padding(top = 2.dp))
            Marked(listOf(task.moved, Markdown.plain(task.place.why.orEmpty())).filter { it.isNotEmpty() }.joinToString(": "), ui(13.5, color = Theme.muted).airy(1.3f), max = 2)
        }
        if (gone == null) Runs(task)
        Meta(task, gone, tint)
    }
}

/** What it left running. */
@Composable private fun Runs(task: Todo) {
    val long = task.long.takeIf { task.status == Stage.New || task.status == Stage.Running }.orEmpty(); val all = long.ifEmpty { task.background.takeIf { task.status == Stage.Running }.orEmpty() }
    val first = all.firstOrNull() ?: return
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
        Sign(Glyph.Timer, 12, Theme.accent)
        Text(first.name + (all.size - 1).let { if (it > 0) tr(" and $it more", " и ещё $it") else "" }, Modifier.weight(1f, false), style = ui(13.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
        first.start?.let { Text(Times.running(maxOf(0, now(1000) - it.toLong())), style = ui(13, color = Theme.faint).figures, softWrap = false) }
    }
    if (long.isNotEmpty() && !first.last.isNullOrEmpty()) Text(first.last, Modifier.padding(start = 20.dp), style = code(12, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
}

/** The one thing that matters now, and what it is. */
private fun detail(t: Todo): Pair<String?, String>? {
    t.skippedWords?.let { return if (t.failed) null to Markdown.plain(it) else tr("Question", "Вопрос") to Markdown.plain(t.questionWords ?: it) }
    if (t.status == Stage.Cancelled) return t.result?.ifEmpty { null }?.let { tr("Why", "Почему") to Markdown.plain(it) }
    if (t.lost != null && t.status == Stage.New) return null to tr("Continues the cancelled ${t.lost.key}", "Продолжала отменённую ${t.lost.key}")
    if (!t.result.isNullOrEmpty()) return tr("Result", "Результат") to Markdown.plain(t.result)
    if (t.status == Stage.New) t.asker?.let { return tr("${it.project} asks", "${it.project} спрашивает") to Markdown.plain(it.asks.orEmpty()) }
    if (t.isParked) t.waitsFor?.let { return null to it }
    if (t.toMerge) return null to t.mergeWords
    if (t.status == Stage.New && t.continues != null) return tr("Continues", "Продолжает") to Markdown.plain(t.continues.name)
    if (t.status == Stage.Running) t.steps.lastOrNull()?.let { return tr("Now", "Сейчас") to Markdown.plain(it.text) }
    return null
}

/** The state as a badge, then quietly when; the number at the end, on a line of its own where there's no room. */
@OptIn(ExperimentalLayoutApi::class)
@Composable private fun Meta(task: Todo, gone: String?, tint: Color) = FlowRow(Modifier.fillMaxWidth().padding(top = 3.dp), Arrangement.spacedBy(8.dp), Arrangement.spacedBy(5.dp), itemVerticalAlignment = Alignment.CenterVertically) {
    val color = if (gone != null) Theme.muted else tint
    Row(Modifier.background(color.copy(alpha = 0.16f), CircleShape).padding(horizontal = 8.dp, vertical = 3.dp), Arrangement.spacedBy(4.dp), Alignment.CenterVertically) {
        if (gone == null) Sign(if (task.isUndone) Glyph.Back else task.standing.glyph, 10.5, color)
        Text(gone ?: task.stateName, style = ui(12.5, FontWeight.SemiBold, color))
    }
    val time = task.time(if (task.status == Stage.Running && gone == null) now(60_000) else System.currentTimeMillis())
    val rest = listOfNotNull(task.waiting.takeIf { gone == null }, time.ifEmpty { null }).joinToString(" · ")
    if (rest.isNotEmpty()) Text(rest, style = ui(13, color = Theme.faint))
    if (gone == null && task.doer != Engine.Claude) Text(task.agentAndMoney, style = ui(13, color = Theme.muted))
    if (gone == null && task.readonly) Sign(Glyph.Eye, 12, Theme.faint, label = tr("Changes no files", "Не меняет файлы"))
    task.attached.words?.let { Sign(Glyph.Clip, 12, Theme.faint, label = tr("Attached: $it", "Прикреплено: $it")) }
    if (task.key != null) Row(Modifier.weight(1f), Arrangement.End) { TaskNumber(task.key, 12.75) }
}
