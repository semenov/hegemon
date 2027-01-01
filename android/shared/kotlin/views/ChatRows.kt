package ai.semenov.hegemon

import androidx.compose.foundation.text.selection.DisableSelection
import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay

/** One item in one piece: everything but an answer's words, which the feed draws block by block. */
@Composable fun ItemRow(row: ChatModel.Row, chat: ChatModel) {
    val item = row.item; val box = row.box
    when (item.kind) {
        "user" -> if (item.isNews) NewsCard(box, chat) else if (item.isNudge) Nudge(item) else if (item.isLetter) TalkCard(box, chat) else UserBubble(item, chat)
        "text" -> Answer(box, chat)
        "thinking" -> Thinking(row.run)
        "tool" -> ToolCard(box, chat)
        "ask" -> AskCard(item, chat)
        "notice" -> { val card = remember(item.input) { item.secretCard }; if (card != null) SecretCard(box, card, chat) else Notice(item) }
        "compact" -> if (item.auto) AutoCompact(item, chat.meta.agent.title) else Compact(item, chat.meta.agent.title)
        "fresh" -> Fresh(item)
        "task" -> ChatTask(item, chat)
        "turn" -> TurnEnd(item) { chat.answer(box) }
        else -> Unknown(row.run)
    }
}

/** An answer in one piece, in a sheet. */
@Composable private fun Answer(box: ItemBox, chat: ChatModel) = Column {
    box.parts.forEachIndexed { i, p -> BlockView(p.block, Modifier.padding(top = gap(box.parts.getOrNull(i - 1)?.block, p.block).dp), fade = if (i == box.parts.lastIndex) box::fade else { { 0 } }) }
    box.closing?.question?.let { q -> BlockView(Block.Paragraph(Words(q)), Modifier.padding(top = if (box.parts.isEmpty()) 0.dp else 12.dp)) }
}

fun unknown(n: Int) = if (n == 1) tr("This message isn’t supported by this version of the app.", "Это сообщение не поддерживается этой версией приложения.")
    else tr("$n messages here aren’t supported by this version of the app.", many(n, "сообщение", "сообщения", "сообщений") + (if (n % 10 == 1 && n % 100 != 11) " здесь не поддерживается" else " здесь не поддерживаются") + " этой версией приложения.")

/** In place of what this app can't show: what of it has words of its own, and under them all that the app is too old for it. */
@Composable private fun Unknown(run: List<ItemBox>) = Column(Modifier.fillMaxWidth()) {
    var open by rememberSaveable { mutableStateOf(false) }
    for (b in run) if (b.text.isNotBlank()) Column(Modifier.padding(bottom = 10.dp)) { b.parts.forEachIndexed { i, p -> BlockView(p.block, Modifier.padding(top = gap(b.parts.getOrNull(i - 1)?.block, p.block).dp)) } }
    Row(Modifier.clickable { open = !open }.padding(vertical = 4.dp), Arrangement.spacedBy(8.dp)) {
        Sign(Glyph.Unknown, 12, Theme.muted, Modifier.padding(top = 2.dp))
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(unknown(run.size), style = ui(13.5, color = Theme.muted).airy())
            if (open) Text(tr("Install the new version of Lunokod from where you got this one.", "Установите новую версию Lunokod оттуда же, откуда ставили эту."), style = ui(13.5, color = Theme.muted).airy())
            else Text(tr("Update the app", "Обновите приложение"), style = ui(13.5, FontWeight.Medium, Theme.link))
        }
    }
}

private val bubble = Modifier.clip(RoundedCornerShape(20.dp)).background(Theme.userBubble)

@Composable private fun UserBubble(item: Item, chat: ChatModel) = Box(Modifier.fillMaxWidth().padding(start = 48.dp).alpha(if (item.state == "sending") 0.75f else 1f), Alignment.TopEnd) {
    Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        val from = item.from; val by = item.by
        if (from != null && by != null) Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
            AuthorSign(by)
            Text(by.words(chat.meta.name), style = ui(13.5, FontWeight.SemiBold, by.color), maxLines = 2)
        } else if (from != null) Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
            Sign(Glyph.Into, 12, Theme.violet)
            Text(ServerText.show(from), style = ui(12.5, FontWeight.Medium, Theme.violet))
        }
        // What it answers is no longer right above it
        item.re?.let { Rich(remember(it) { Words(it) }, ui(13.5, color = Theme.muted).airy(), Modifier.beside(Theme.aurora, 10.dp), max = 2) }
        if (!item.images.isNullOrEmpty()) Thumbs(item.id, item.images)
        for (f in item.files.orEmpty()) Attachment(Glyph.Doc, Theme.violet, f.name, LocalShell.current.size(f.size))
        for (s in item.secrets.orEmpty()) Attachment(Glyph.Key, Theme.accent, tr("Secret", "Секрет"), chat.meta.agent.title.let { tr("Hidden from $it", "Скрыт от $it") })
        val text = item.text.orEmpty()
        if (text.isNotEmpty()) Box(bubble.hold(LocalHold.current).padding(horizontal = 14.dp, vertical = 10.dp)) {
            val known = if (from == null) text else ServerText.message(text)
            if (from != null && known == text) Blocks(text) // an agent's, from another chat or task
            else SaidWords(known)
        }
        when (item.state) {
            "sending" -> if (LocalOpenChat.current?.waits(item) == true) Row(horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                Sign(Glyph.Clock, 12, Theme.muted, Modifier.padding(top = 1.dp))
                Text(tr("No connection. It will go by itself.", "Нет связи. Отправится само."), style = small)
            }.also { NotSent(item) } else Text(tr("Sending…", "Отправляется…"), style = small)
            "queued" -> {
                val open = LocalOpenChat.current; val back = open != null && open.canTakeBack(item); val going = open != null && item.id in open.taking
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    Queued(chat, Modifier.weight(1f, false))
                    if (back || going) Text(if (going) tr("Taking back…", "Забираем…") else tr("Take back", "Забрать"), Modifier.clip(CircleShape).clickable(!going, role = Role.Button) { open.takeBack(item) }.heightIn(min = 44.dp).wrapContentHeight().padding(horizontal = 8.dp),
                        style = ui(13, FontWeight.Medium, if (going) Theme.muted else Theme.link))
                }
                open?.notTaken?.get(item.id)?.let { Text(it, style = ui(12, color = Theme.muted).airy()) }
            }
            "failed" -> Row(horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                Sign(Glyph.Alert, 12, Theme.red, Modifier.padding(top = 1.dp))
                Text(item.error?.let(ServerText::show) ?: tr("Not sent", "Не отправлено"), style = ui(12, color = Theme.red))
            }.also { NotSent(item) }
            else -> item.at?.let { DisableSelection { Text(Times.clock(it), style = small) } }
        }
    }
}
@Composable fun Queued(chat: ChatModel, modifier: Modifier = Modifier) = Text(chat.meta.agent.title.let { tr("Queued, $it will read it next", "В очереди, $it прочтёт следующим") }, modifier, style = small)

@Composable private fun Attachment(glyph: Glyph, color: Color, name: String, more: String) = Row(bubble.padding(horizontal = 14.dp, vertical = 10.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
    Sign(glyph, 17, color)
    Column {
        Text(name, style = ui(15, FontWeight.Medium, Theme.text), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
        Text(more, style = ui(12, color = Theme.muted))
    }
}

/** What the agent thought, in its own words: they say where the work is, so their start is seen, and the rest on a tap. */
@Composable private fun Thinking(run: List<ItemBox>) {
    var open by rememberSaveable { mutableStateOf(false) }; var more by remember { mutableStateOf(false) }
    // A quiet line, not an answer: the marks of code and bold only get in the way
    val text = run.map { it.words.trim() }.filter { it.isNotEmpty() }.joinToString("\n\n").replace("`", "").replace("**", "")
    Row(Modifier.fillMaxWidth().then(if (more || open) Modifier.tapped(LocalHold.current) { open = !open } else Modifier.hold(LocalHold.current)).animateContentSize(), Arrangement.spacedBy(8.dp)) {
        Sign(Glyph.Spark, 12, Theme.muted, Modifier.padding(top = 3.dp))
        if (text.isEmpty()) Text(tr("Thought for ", "Думал ") + Times.duration(run.sumOf { it.item.durationMs ?: 0 }), style = ui(14, FontWeight.Medium, Theme.muted)) else {
            Text(text, Modifier.weight(1f), style = ui(14.5, color = Theme.muted).airy(), maxLines = if (open) Int.MAX_VALUE else 3, overflow = TextOverflow.Ellipsis, onTextLayout = { if (!open) more = it.hasVisualOverflow })
            if (more || open) Sign(if (open) Glyph.Down else Glyph.Right, 10, Theme.muted, Modifier.padding(top = 4.dp))
        }
    }
}

@Composable private fun Notice(item: Item) {
    val taps = LocalTaps.current; val words = ServerText.show(item.text.orEmpty()); val to = item.chat; val about = item.summary
    when {
        item.state == "important" -> Card(round = 18, edge = Theme.accent.copy(alpha = 0.35f), open = { taps.entry(item) }) {
            Row(Modifier.padding(14.dp), Arrangement.spacedBy(11.dp)) {
                Sign(Glyph.Info, 16, Theme.accent)
                Column(Modifier.weight(1f), Arrangement.spacedBy(4.dp)) {
                    Text(tr("Important", "Важное"), style = ui(12.5, FontWeight.SemiBold, Theme.accent))
                    Marked(remember(item.text) { Markdown.plain(item.text.orEmpty()) }, ui(15.5, FontWeight.Medium, Theme.text).airy())
                    item.input.str("happened").let { if (it.isNotEmpty()) Marked(Markdown.plain(it), ui(14, color = Theme.muted).airy(), max = 3) }
                }
                Sign(Glyph.Right, 11, Theme.faint)
            }
        }
        // A topic begun from a message: which, and the way there
        to != null && about != null -> Column(Modifier.fillMaxWidth().clickable { taps.chat(to) }.beside(SolidColor(Theme.violet), 13.dp), Arrangement.spacedBy(6.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) { Text(words, style = ui(13, FontWeight.Medium, Theme.violet)); Sign(Glyph.Right, 10, Theme.muted) }
            Text(about.replace("`", "").replace("**", ""), style = ui(14.5, color = Theme.muted).airy(), maxLines = 5, overflow = TextOverflow.Ellipsis)
        }
        // A task moved to another project's chat
        to != null -> Box(Modifier.fillMaxWidth(), Alignment.Center) {
            Row(Modifier.clip(RoundedCornerShape(20.dp)).background(Theme.surface).clickable { taps.chat(to) }.padding(horizontal = 14.dp, vertical = 9.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
                Sign(Glyph.Out, 12, Theme.violet)
                Text(words, Modifier.weight(1f, false), style = ui(14, FontWeight.Medium, Theme.violet).airy(), maxLines = 2, overflow = TextOverflow.Ellipsis)
                Sign(Glyph.Right, 10, Theme.muted)
            }
        }
        else -> { val bad = item.state == "error"; Quiet(if (bad) Glyph.Warning else Glyph.Info, words, if (bad) Theme.red else Theme.muted, if (bad) Arrangement.Start else Arrangement.Center) }
    }
}

/** A line said aside. */
@Composable private fun Quiet(glyph: Glyph, words: String, color: Color, place: Arrangement.Horizontal = Arrangement.Center) = Row(Modifier.fillMaxWidth().hold(LocalHold.current), place) {
    Sign(glyph, 12, color, Modifier.padding(top = 2.dp, end = 8.dp))
    Rich(remember(words) { Words.plain(words) }, ui(13.5, color = color).airy())
}

/** "After a restart · Go on.": the app's word to the agent. */
@Composable private fun Nudge(item: Item) = Quiet(Glyph.Again, (if (item.from == "Tasks") tr("From the app", "От приложения") else ServerText.show(item.from.orEmpty())) + " · " + ServerText.show(item.text.orEmpty()), Theme.muted)

/** Under an answer: when it ended, how long it took, what it cost, and all of it to copy. Or why it broke off. */
@Composable private fun TurnEnd(item: Item, answer: () -> String) {
    if (!item.error.isNullOrEmpty()) Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        // The agent says it in English, whatever the app speaks; when it's back is said below
        val ours = ServerText.show(item.error); val why = if (item.limit && item.until != null && ours == item.error) tr("The agent's limit is used up", "Лимит агента исчерпан") else ours
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Sign(Glyph.Warning, 13, Theme.red, Modifier.padding(top = 1.dp))
            Text(signedOut(item.signin, item.error)?.signedOutWords ?: why, style = ui(13, color = Theme.red).airy())
        }
        val open = LocalOpenChat.current; val on = item.goesOn
        if (on != null) {
            Text(Times.goesOn((on * 1000).toLong(), item.until != null, now(60_000)), style = ui(13.5, color = Theme.muted).airy())
            if (open != null) Text(tr("Don't go on", "Не продолжать"), Modifier.clip(CircleShape).clickable(!open.stopsWaiting, role = Role.Button, onClick = open::dontGoOn).heightIn(min = 44.dp).wrapContentHeight().padding(end = 20.dp).alpha(if (open.stopsWaiting) 0.5f else 1f), style = ui(13.5, FontWeight.SemiBold, Theme.link))
        } else item.until?.let { Text(Times.back((it * 1000).toLong(), now(60_000)), style = ui(13, color = Theme.muted).airy()) }
        if (open != null && open.model.wasCut(item)) Box(Modifier.padding(top = 8.dp).clip(CircleShape).background(Theme.raised).clickable(role = Role.Button, onClick = open::goOnCut).heightIn(min = 44.dp).padding(horizontal = 16.dp, vertical = 8.dp), Alignment.Center) {
            Text(tr("Go on", "Продолжить"), style = ui(15, FontWeight.SemiBold))
        }
        if (open != null && open.model.canContinue(item)) Box(Modifier.padding(top = 8.dp)) { open.Moves() }
    } else if ((item.durationMs ?: 0) > 0) Row(verticalAlignment = Alignment.CenterVertically) {
        val context = LocalShell.current; var copied by remember { mutableStateOf(false) }
        Text(listOfNotNull(item.at?.let(Times::clock), Times.duration(item.durationMs!!), item.costUsd?.takeIf { it >= 0.00005 }?.let(::dollars)).joinToString(" · "), Modifier.weight(1f, false), style = small)
        // As large as a finger, but the line is no higher for it
        val words = tr("Copy answer", "Скопировать ответ")
        Box(Modifier.clip(CircleShape).clickable(role = Role.Button) { answer().let { if (it.isNotEmpty()) { context.copy(it); copied = true } } }.size(48.dp, 36.dp).semantics { contentDescription = words }, Alignment.Center) {
            Sign(if (copied) Glyph.Check else Glyph.Copy, 12, if (copied) Theme.accent else Theme.faint)
        }
        if (copied) LaunchedEffect(Unit) { delay(1500); copied = false }
    }
}

/** The light at the end of the conversation while the agent works. */
@Composable fun Working(state: ChatState) = Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
    Beacon(if (state.status == "waiting") Beacon.Waiting else Beacon.Working, 8.dp)
    Text(state.words ?: when (state.status) {
        "thinking" -> tr("Thinking", "Думает"); "writing" -> tr("Writing", "Пишет"); "waiting" -> tr("Waiting for you", "Ждёт вас"); else -> tr("Working", "Работает")
    }, Modifier.weight(1f), style = ui(14, FontWeight.Medium, Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
    state.turnAt?.let { Text(Times.running(maxOf(0, now(1000) - it)), style = small) }
}

/** The turn is over, the work isn't: a line for each thing left running, with the last it wrote. */
@Composable fun BackgroundLines(all: List<BgTask>) = Card(edge = Color.Transparent) {
    Column(Modifier.padding(horizontal = 14.dp, vertical = 11.dp), Arrangement.spacedBy(12.dp)) {
        for (t in all) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            val agent = t.type == "agent"
            Sign(if (agent) Glyph.People else Glyph.Timer, 13, Theme.accent, Modifier.padding(top = 2.dp))
            Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(t.name, Modifier.weight(1f).alignByBaseline(), style = ui(14.5, FontWeight.Medium, Theme.text), maxLines = 1, overflow = TextOverflow.Ellipsis)
                    t.start?.let { Text(Times.running(maxOf(0, now(1000) - it.toLong())), Modifier.alignByBaseline(), style = small) }
                }
                Text(t.last?.ifEmpty { null } ?: if (agent) tr("Started", "Запущен") else tr("No output yet", "Вывода пока нет"), style = if (agent) ui(12.5, color = Theme.muted) else code(11.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}

// Where the conversation begins anew

/** What was said above the last such place, folded. */
@Composable fun EarlierRow(count: Int, busy: Boolean, open: () -> Unit) = Box(Modifier.fillMaxWidth(), Alignment.Center) {
    Row(Modifier.clip(CircleShape).background(Theme.surface).clickable(!busy, onClick = open).padding(horizontal = 16.dp, vertical = 11.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        if (busy) Beacon(Beacon.Working, 6.dp) else Sign(Glyph.Up, 12, Theme.muted)
        Text(tr("Earlier conversation · $count messages", "Разговор раньше · " + many(count, "сообщение", "сообщения", "сообщений")), style = ui(14, FontWeight.Medium, Theme.muted))
    }
}

@Composable private fun Ruled(glyph: Glyph, words: String, line: Color, bright: Boolean) = Row(verticalAlignment = Alignment.CenterVertically) {
    Box(Modifier.weight(1f).height(1.dp).background(line))
    Sign(glyph, 12, Theme.violet, Modifier.padding(start = 10.dp, end = 6.dp))
    Text(words, Modifier.padding(end = 10.dp), style = ui(13.5, if (bright) FontWeight.SemiBold else FontWeight.Medium, if (bright) Theme.text else Theme.muted))
    Box(Modifier.weight(1f).height(1.dp).background(line))
}

/** A new session: the agent remembers nothing above it. */
@Composable private fun Fresh(item: Item) = Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(4.dp), Alignment.CenterHorizontally) {
    val task = item.text?.takeIf { it.startsWith("Back to the task: ") }?.drop(18)
    Ruled(if (task == null) Glyph.Spark else Glyph.Back, if (task == null) tr("New conversation", "Новый разговор") else tr("Back to a task", "Назад к задаче"), Theme.violet.copy(alpha = 0.35f), true)
    val center = small.airy().copy(textAlign = TextAlign.Center)
    Text(task ?: tr("It starts fresh, it remembers nothing above", "Начинает заново и не помнит того, что выше"), style = center, maxLines = if (task == null) 9 else 2, overflow = TextOverflow.Ellipsis)
    val n = item.turns ?: 0
    if (n > 0) Text(tr("The conversation above: ", "Разговор выше: ") + (item.costUsd?.takeIf { it > 0 }?.let { dollars(it) + " · " } ?: "") + tr(if (n == 1) "1 answer" else "$n answers", many(n, "ответ", "ответа", "ответов")), style = center)
}

private val sizes = { item: Item -> item.text?.substringAfter(": ", "")?.ifEmpty { null }?.let { it.replace(" tokens", tr(" tokens", " токенов")) } }
@Composable private fun Unfold(open: Boolean, turn: () -> Unit) = Text(if (open) tr("Hide", "Скрыть") else tr("Show the summary", "Показать пересказ"), Modifier.clip(CircleShape).clickable(onClick = turn).padding(horizontal = 12.dp, vertical = 10.dp), style = ui(13, FontWeight.Medium, Theme.violet))

/** The chat compacted itself between two answers; the conversation above stays as it was. */
@Composable private fun AutoCompact(item: Item, agent: String) = Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(4.dp), Alignment.CenterHorizontally) {
    var open by rememberSaveable { mutableStateOf(false) }
    Ruled(Glyph.Squeeze, tr("Compacted", "Разговор сжат"), Theme.line, false)
    Text(sizes(item) ?: tr("$agent remembers it in short", "$agent помнит его вкратце"), style = small)
    if (!item.summary.isNullOrEmpty()) {
        Unfold(open) { open = !open }
        if (open) Card(edge = Color.Transparent) { Blocks(item.summary, Modifier.padding(14.dp)) }
    }
}

/** The person had it compacted: what the agent remembers of what came before. */
@Composable private fun Compact(item: Item, agent: String) = Card(edge = Theme.violet.copy(alpha = 0.35f)) {
    var open by rememberSaveable { mutableStateOf(false) }
    Column(Modifier.padding(14.dp), Arrangement.spacedBy(3.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            Sign(Glyph.Squeeze, 13, Theme.violet)
            Text(tr("What $agent remembers", "Что помнит $agent"), style = ui(15, FontWeight.SemiBold, Theme.text))
        }
        sizes(item)?.let { Text(tr("Compacted $it", "Сжат: " + it), style = small) }
        if (item.summary.isNullOrEmpty()) Text(trc("$agent compacted the conversation; its summary isn't on the Mac.", "$agent сжал разговор; пересказа на Маке нет."), Modifier.padding(top = 7.dp), style = ui(14, color = Theme.muted).airy())
        else {
            if (open) Blocks(item.summary, Modifier.padding(top = 7.dp)) else Text(remember(item) { Markdown.preview(item.summary) }, Modifier.padding(top = 7.dp), style = ui(14, color = Theme.muted).airy(), maxLines = 3, overflow = TextOverflow.Ellipsis)
            Box(Modifier.offset((-12).dp)) { Unfold(open) { open = !open } }
        }
    }
}
