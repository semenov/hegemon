package ai.semenov.hegemon

import android.os.SystemClock
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.listSaver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.snapshots.SnapshotStateMap
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.Measurable
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlin.math.min
import kotlinx.coroutines.flow.first
import kotlinx.serialization.json.JsonElement

// Questions and permissions (AskCard.swift, QuestionCard.swift). What a tap on them does, whoever shows the chat says (`Taps`).

/** A question an answer ends with. `Coming`: being written, or its turn goes on, so nothing can be pressed yet. `Gone`: by itself, while it's looked at. */
enum class Stand { Coming, Open, Gone, Settled }

/** Null: it's past, and is ordinary words of the answer. */
fun stand(box: ItemBox, chat: ChatModel): Stand? {
    if (!chat.meta.holds) return null
    val last = chat.isLastWord(box)
    return when {
        box.item.settled != null -> if (last) Stand.Settled else null
        !box.streaming && chat.open(box) != null -> Stand.Open
        box.id in chat.answeredHere -> null
        box.id in chat.gone -> Stand.Gone
        last && (box.streaming || chat.state.works) -> Stand.Coming
        else -> null
    }
}

@Composable fun Question(box: ItemBox, chat: ChatModel) {
    val end = box.closing ?: return; val stand = stand(box, chat); val taps = LocalTaps.current
    if (stand == null) { end.question?.let { BlockView(Block.Paragraph(Words(it))) }; return }
    val open = stand == Stand.Open
    // A tap meant for what was there before doesn't count
    val now = chat.open(box)?.pictures; var had by remember { mutableStateOf(emptyList<QuestionPicture>()) }; val pictures = now ?: had // also once it's gone by itself
    SideEffect { if (now != null) had = now }
    val since = remember(open, end.replies, pictures) { SystemClock.uptimeMillis() }
    Card(round = 18, edge = if (open) Theme.attention.copy(alpha = 0.45f) else Theme.line) {
        Column(Modifier.padding(14.dp), Arrangement.spacedBy(12.dp)) {
            Row {
                Rich(remember(end.question) { Words(end.question ?: tr("Your answer?", "Что ответить?")) }, ui(17, FontWeight.Medium, Theme.text).airy(), Modifier.weight(1f).beside(Theme.aurora), box::fade)
                if (open) {
                    val words = tr("Leave the question unanswered", "Оставить вопрос без ответа")
                    Box(Modifier.clip(CircleShape).clickable(role = Role.Button) { taps.drop(box) }.size(40.dp).semantics { contentDescription = words }, Alignment.TopEnd) { Sign(Glyph.Cross, 12.5, Theme.faint) }
                }
            }
            val entry = "q/${chat.id}/${box.id}"
            SharedPictures(entry, pictures.filter { it.reply.isEmpty() && !it.inText })
            if (end.replies.isNotEmpty()) PictureReplies(entry, pictures, end.replies, open) { if (SystemClock.uptimeMillis() - since > 600) taps.reply(box, it) }
            val said = when (stand) { Stand.Settled -> tr("Answered in the task", "Отвечено в задаче"); Stand.Gone -> tr("Not waiting for an answer any more", "Ответ больше не нужен"); else -> null }
            if (said != null) Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) { Sign(if (stand == Stand.Settled) Glyph.Check else Glyph.Minus, 13, Theme.muted); Text(said, style = ui(13.5, color = Theme.muted)) }
            // From the first moment, though it can be pressed only once the question is open: nothing moves for it
            else Discuss(box.item, if (open) taps.about(box.item) else null, open)
        }
    }
}

/** Under what waits for the person: asks about it first, or shows what was said. */
@Composable private fun Discuss(item: Item, entry: InboxEntry?, on: Boolean = true) {
    val taps = LocalTaps.current; val n = entry?.comments ?: 0
    Row(Modifier.clip(CircleShape).clickable(on, role = Role.Button) { taps.entry(item) }.heightIn(min = 40.dp).padding(end = 12.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
        val color = if (on) Theme.violet else Theme.faint; val style = ui(13.5, FontWeight.Medium, color)
        Sign(Glyph.Bubble, 12.5, color)
        if (entry?.busy == true) Text(tr("Being answered", "Вам отвечают"), Modifier.shimmer(), style = style)
        else Text(if (n > 0) tr(if (n == 1) "1 comment" else "$n comments", many(n, "комментарий", "комментария", "комментариев")) else tr("Ask about it", "Спросить подробнее"), style = style)
        Sign(Glyph.Right, 10.5, Theme.faint)
    }
}

private val edge = Brush.linearGradient(listOf(Theme.accent.copy(alpha = 0.45f), Theme.violet.copy(alpha = 0.45f)))
private val dimmed = Brush.linearGradient(listOf(Theme.accent.copy(alpha = 0.12f), Theme.violet.copy(alpha = 0.12f)))

/** Ready answers, the same wherever a question is. */
@Composable fun Replies(all: List<String>, on: Boolean = true, send: (String) -> Unit) = Grid {
    for (r in all) {
        val shape = RoundedCornerShape(16.dp)
        Box(Modifier.clip(shape).background(Theme.raised).border(1.dp, if (on) edge else dimmed, shape).clickable(on, role = Role.Button) { send(r) }.heightIn(min = 48.dp).padding(horizontal = 8.dp, vertical = 9.dp), Alignment.Center) {
            Text(r, style = ui(14.5, FontWeight.Medium, if (on) Theme.text else Theme.faint).airy(1.25f), textAlign = TextAlign.Center)
        }
    }
}

/**
 * In as little height as they can be read in, over the whole width: one row if each fits in a line; two or three that don't, side by side in two lines;
 * four, two by two; what's longer still, one under another. No word is broken for it, and never two and one under them: that looked uneven to the user.
 */
@Composable fun Grid(content: @Composable () -> Unit) = Layout(content) { v, limits ->
    val gap = 8.dp.roundToPx(); val width = limits.maxWidth; val n = v.size
    val own = v.map { it.maxIntrinsicWidth(Constraints.Infinity) + 1 }; val one = v.maxOfOrNull { it.maxIntrinsicHeight(Constraints.Infinity) } ?: 0
    fun share(k: Int) = (width - gap * (k - 1)) / k
    fun tall(m: Measurable, w: Int) = m.maxIntrinsicHeight(w)
    val lines: List<List<Pair<Int, Int>>> = run { // of each its index and width
        val room = width - gap * (n - 1)
        if (n == 0) return@run emptyList()
        if (own.sum() <= room) { val w = share(n); val alike = own.all { it <= w }; val more = (room - own.sum()) / n; return@run listOf(own.mapIndexed { i, o -> i to if (alike) w else o + more }) }
        val k = if (n > 3) 2 else n; val part = share(k)
        // As high as two lines at most, with the longest word whole
        if (k > 1 && v.all { it.minIntrinsicWidth(Constraints.Infinity) <= part && tall(it, part) < maxOf(one * 1.8f, one + 24.sp.toPx()) }) return@run v.indices.chunked(k).map { l -> l.map { it to share(l.size) } }
        v.indices.map { listOf(it to width) }
    }
    val placed = lines.map { l -> val h = l.maxOf { (i, w) -> tall(v[i], w) }; l.map { (i, w) -> v[i].measure(Constraints.fixed(w, h)) } }
    layout(width, placed.sumOf { it[0].height } + gap * maxOf(0, placed.size - 1)) {
        var y = 0
        for (l in placed) { var x = 0; for (p in l) { p.placeRelative(x, y); x += p.width + gap }; y += l[0].height + gap }
    }
}

/** A step that waits for a yes, or the agent's questions with their options; then what came of it. */
@Composable fun AskCard(item: Item, chat: ChatModel) {
    val asks = item.asksNow; val taps = LocalTaps.current
    val way = if (asks) chat.answering[item.id] else null; val waits = way == Answering.Sending || way == Answering.Taken
    Card(round = 18, edge = if (asks) Theme.attention.copy(alpha = 0.6f) else Theme.line) {
        Column(Modifier.padding(14.dp), Arrangement.spacedBy(14.dp)) {
            if (item.tool == "AskUserQuestion") Questions(item, asks, !waits) else Permission(item, chat, asks, !waits) { taps.answer(item, it, null) }
            if (waits) Text(tr("Sending the answer…", "Отправляю ответ…"), style = ui(14, color = Theme.muted))
            else if (way is Answering.Failed) Text(tr("The answer wasn't sent: ", "Ответ не отправлен: ") + way.why, style = ui(14, color = Theme.red).airy())
            if (asks && !waits) taps.about(item)?.let { Discuss(item, it) }
            if (!asks) {
                val (glyph, words, color) = when (item.state) {
                    "answered" -> Triple(Glyph.Check, item.answer ?: tr("Answered", "Есть ответ"), Theme.green)
                    "allowed" -> Triple(Glyph.Check, tr("Allowed", "Разрешено"), Theme.green)
                    "denied" -> Triple(Glyph.Hand, tr("Not allowed", "Не разрешено"), Theme.red)
                    else -> Triple(Glyph.Minus, tr("No longer needed", "Уже не нужно"), Theme.muted)
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) { Sign(glyph, 15, color, Modifier.padding(top = 1.dp)); Text(words, style = ui(15, FontWeight.Medium, color).airy()) }
            }
        }
    }
}

@Composable private fun Permission(item: Item, chat: ChatModel, asks: Boolean, on: Boolean, answer: (Boolean) -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
    val info = remember(item, Language.tongue) { ToolInfo.of(item) }; val claude = chat.meta.agent == Engine.Claude
    Text(chat.meta.agent.title + tr(" wants to: ", " просит разрешения: ") + info.title.replaceFirstChar { it.lowercase() }, style = ui(16, FontWeight.SemiBold, Theme.text).airy())
    (info.detail ?: if (claude) item.text else null)?.let { if (it.isNotEmpty()) Output(it, 10, Theme.codeText) }
    if (!claude && !item.text.isNullOrEmpty()) Row(horizontalArrangement = Arrangement.spacedBy(7.dp)) { Sign(Glyph.Shield, 14, Theme.muted, Modifier.padding(top = 1.dp)); Text(ServerText.show(item.text), style = ui(14, color = Theme.muted).airy()) }
    if (asks) Grid {
        Press(tr("Don't allow", "Не разрешать"), false, on = on) { answer(false) }
        Press(tr("Allow", "Разрешить"), true, on = on) { answer(true) }
    }
}

private val chosen = listSaver<SnapshotStateMap<String, Set<String>>, String>({ m -> m.flatMap { (k, v) -> v.flatMap { listOf(k, it) } } }, { l -> mutableStateMapOf<String, Set<String>>().apply { for ((k, v) in l.chunked(2)) this[k] = this[k].orEmpty() + v } })
private val written = listSaver<SnapshotStateMap<String, String>, String>({ m -> m.flatMap { listOf(it.key, it.value) } }, { l -> mutableStateMapOf<String, String>().apply { for ((k, v) in l.chunked(2)) this[k] = v } })

@Composable private fun Questions(item: Item, asks: Boolean, free: Boolean) {
    val all = item.input.all("questions"); val taps = LocalTaps.current
    // What's chosen and written outlives the card's leaving the screen, and Android's ending the app
    val picked = rememberSaveable(item.id, saver = chosen) { mutableStateMapOf() }; val other = rememberSaveable(item.id, saver = written) { mutableStateMapOf() }
    fun key(q: JsonElement) = q.str("question")
    val several = all.size > 1 || all.any { it.yes("multiSelect") }
    fun send() = taps.answer(item, true, all.associate { q -> key(q) to (other[key(q)]?.ifBlank { null } ?: picked[key(q)].orEmpty().sorted().joinToString(", ")) })
    for (q in all) Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        val k = key(q); val multi = q.yes("multiSelect")
        Text(k, style = ui(17, FontWeight.SemiBold, Theme.text).airy())
        if (asks) {
            val shape = RoundedCornerShape(12.dp)
            for (o in q.all("options")) {
                val label = o.str("label"); val on = label in picked[k].orEmpty()
                Row(Modifier.fillMaxWidth().clip(shape).background(if (on) Theme.accent.copy(alpha = 0.14f) else Theme.raised).border(1.dp, if (on) Theme.accent.copy(alpha = 0.6f) else Color.Transparent, shape)
                    .clickable(free, role = if (multi) Role.Checkbox else Role.Button) {
                        other.remove(k)
                        picked[k] = if (!multi) setOf(label) else if (on) picked[k].orEmpty() - label else picked[k].orEmpty() + label
                        if (!several) send()
                    }.heightIn(min = 48.dp).padding(12.dp), Arrangement.spacedBy(10.dp)) {
                    if (multi) Sign(if (on) Glyph.Check else Glyph.Circle, 15, if (on) Theme.accent else Theme.faint, label = if (on) tr("Chosen", "Выбрано") else null)
                    Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                        Text(label, style = ui(16, FontWeight.Medium, Theme.text).airy(1.25f))
                        if (o.str("description").isNotEmpty()) Text(o.str("description"), style = ui(13.5, color = Theme.muted).airy())
                    }
                }
            }
            val typed = other[k].orEmpty()
            BasicTextField(typed, { other[k] = it; if (it.isNotEmpty()) picked.remove(k) }, Modifier.fillMaxWidth(), enabled = free, textStyle = ui(15, color = Theme.text), cursorBrush = SolidColor(Theme.accent),
                keyboardOptions = KeyboardOptions(imeAction = if (several) ImeAction.Default else ImeAction.Send), keyboardActions = KeyboardActions(onSend = { if (typed.isNotBlank()) send() }),
                decorationBox = { field -> Row(Modifier.background(Theme.raised, shape).heightIn(min = 48.dp).padding(start = 12.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                    Box(Modifier.weight(1f)) { if (typed.isEmpty()) Text(tr("Something else…", "Другое…"), style = ui(15, color = Theme.faint)); field() }
                    if (!several && typed.isNotBlank()) { val words = tr("Send", "Отправить"); Box(Modifier.clip(CircleShape).background(Theme.aurora).clickable(free, role = Role.Button) { send() }.size(40.dp).semantics { contentDescription = words }, Alignment.Center) { Sign(Glyph.ArrowUp, 14, Theme.ground) } }
                } })
        }
    }
    if (asks && several) Press(tr("Send answers", "Отправить ответы"), true, Modifier.fillMaxWidth(), free && all.all { !picked[key(it)].isNullOrEmpty() || !other[key(it)].isNullOrBlank() }) { send() }
}
