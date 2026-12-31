package ai.semenov.hegemon

import androidx.compose.foundation.text.selection.DisableSelection
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp

// What isn't written to the person: agents among themselves, and the app's news of the tasks to the chat (AgentTalk.swift, NewsCard.swift). One quiet
// card each, with all that came of it behind a tap.

private val faded = Theme.surface.copy(alpha = 0.55f)
private val inside = Modifier.padding(horizontal = 14.dp, vertical = 11.dp)

private val asked = Regex("Question from task (hgm-\\w+) of (.*)")
/** "Task ◆ hgm-j2q7pg asked the chat", with its project if that's another one; what others sent says itself whose it is. */
private fun title(it: Item, chat: ChatModel, size: Float): AnnotatedString {
    val m = asked.matchEntire(it.from.orEmpty()).takeIf { _ -> it.asksChat }
    return buildAnnotatedString {
        if (m == null) { withStyle(SpanStyle(Theme.violet)) { append(ServerText.show(it.from.orEmpty())) }; return@buildAnnotatedString }
        val of = m.groupValues[2]
        append(tr("Task ", "Задача "))
        withStyle(SpanStyle(Theme.violet)) { taskKey(m.groupValues[1], size) }
        if (of != chat.meta.name && of != chat.meta.project) append(tr(" of $of", " («$of»)"))
        append(tr(" asked the chat", " спросила чат"))
    }
}

@Composable fun TalkCard(box: ItemBox, chat: ChatModel) {
    var open by rememberSaveable { mutableStateOf(false) }
    val item = box.item; val x = if (item.asksChat) chat.exchanges.firstOrNull { it.question === box } else null
    Card(ground = faded, open = { open = true }) {
        Column(inside, Arrangement.spacedBy(7.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
                if (item.by != null) AuthorSign(item.by) else Sign(if (x == null) Glyph.Into else Glyph.Both, 11.5, Theme.violet)
                Text(remember(item, chat.meta, Language.tongue) { title(item, chat, 13.5f) }, Modifier.weight(1f), style = ui(13.5, FontWeight.Medium, Theme.text).airy(1.25f))
                Sign(Glyph.Right, 10.5, Theme.faint)
            }
            Marked(remember(item.text) { Markdown.preview(item.text.orEmpty()) }, ui(14.5, color = Theme.muted).airy(), max = 2)
            val quiet = ui(12.5, FontWeight.Medium, Theme.muted).figures
            when (x?.stand) {
                Exchange.Stand.Answering -> Text(tr("The chat is answering it", "Чат отвечает ей"), Modifier.shimmer(), style = quiet)
                Exchange.Stand.Answered -> Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                    Sign(Glyph.Check, 10.5, Theme.muted)
                    Text(tr("The chat answered it", "Чат ей ответил") + (x.over?.let { " · " + Times.clock(it) } ?: ""), style = quiet)
                }
                Exchange.Stand.Silent -> Text(tr("The chat didn't answer it", "Чат ей не ответил"), style = quiet)
                Exchange.Stand.Joined -> Text(tr("Answered along with your message, below", "Ответ вместе с ответом вам, ниже"), style = quiet) // the person wrote meanwhile
                null -> if (item.state == "queued") Queued(chat) else item.at?.let { DisableSelection { Text(Times.clock(it), style = small) } }
            }
        }
    }
    if (open) Sheet({ open = false }) {
        val from = item.from.orEmpty()
        Text(title(item, chat, 17f), style = ui(17, FontWeight.Medium, Theme.text).airy(1.25f))
        Text(when {
            x != null -> tr("The agents talk here: nothing is asked of you", "Это разговор агентов: от вас ничего не нужно")
            from.startsWith("The command ") || from == "News of the commands" -> tr("The app says how the task's command goes", "Приложение сообщает, как идёт команда задачи")
            from.startsWith("Message from ") || from == "Messages from programs" -> tr("Written by a program, not by you", "Написала программа, а не вы")
            else -> tr("Written by another agent, not by you", "Написал другой агент, а не вы")
        }, Modifier.padding(top = 5.dp), style = ui(13, color = Theme.muted).airy())
        if (x != null) Heading(tr("Question", "Вопрос"), item.at)
        CompositionLocalProvider(LocalItem provides box.id) { Blocks(box.text, Modifier.padding(top = if (x == null) 18.dp else 8.dp)) }
        if (x != null) {
            val rows = chat.rows(x.inside); val answer = rows.lastOrNull { it.item.kind == "text" }
            Rows(rows, chat, answer)
            if (x.stand == Exchange.Stand.Answering) Column(Modifier.padding(top = 16.dp)) { Working(chat.state) }
        }
    }
}

@Composable private fun Heading(words: String, at: Long?) = Row(Modifier.padding(top = 24.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
    Text(words, style = ui(13.5, FontWeight.SemiBold, Theme.violet))
    if (at != null) DisableSelection { Text(Times.clock(at), style = small) }
}

/** What's folded into a card, in its sheet. */
@Composable private fun Rows(rows: List<ChatModel.Row>, chat: ChatModel, answer: ChatModel.Row?) = rows.forEachIndexed { i, r ->
    if (r === answer) Heading(tr("Answer", "Ответ"), null)
    CompositionLocalProvider(LocalItem provides r.box.id) {
        Column(Modifier.padding(top = (if (r === answer) 8 else if (i == 0) 18 else Feed.room(r.item, rows[i - 1].item)).dp)) { ItemRow(r, chat) }
    }
}

@Composable fun NewsCard(box: ItemBox, chat: ChatModel) {
    var open by rememberSaveable { mutableStateOf(false) }
    val item = box.item; val x = chat.newsTurns.firstOrNull { it.news === box } ?: NewsTurn(box, item.news.orEmpty(), emptyList(), false)
    val manager = Author(if (chat.meta.general) "hq" else "chat").words()
    Card(ground = faded, open = { open = true }) {
        Column(inside, Arrangement.spacedBy(8.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
                if (item.by == null) Sign(Glyph.Checklist, 11.5, Theme.muted) else { AuthorSign(item.by); Text(item.by.words(chat.meta.name), style = ui(12.5, FontWeight.SemiBold, item.by.color), softWrap = false) }
                Text(newsTitle(item), Modifier.weight(1f), style = ui(12.5, FontWeight.Medium, Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
                item.at?.let { DisableSelection { Text(Times.clock(it), style = small) } }
                Sign(Glyph.Right, 10.5, Theme.faint)
            }
            if (item.news == null) Marked(Markdown.preview(item.text.orEmpty()), ui(14.5, color = Theme.text).airy(), max = 3)
            for (l in x.lines.take(3)) NewsRow(l)
            if (x.lines.size > 3) Text((x.lines.size - 3).let { tr("and $it more", "и ещё $it") }, style = ui(12.5, color = Theme.muted))
            val quiet = ui(12.5, FontWeight.Medium, Theme.muted); val last = x.steps.lastOrNull(); val more = x.steps.size - 1
            if (x.working) Text(tr("$manager is on it", "$manager занимается этим"), Modifier.shimmer(), style = quiet)
            else if (last != null) Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Sign(Glyph.Into, 10.5, Theme.muted, Modifier.padding(top = 2.dp))
                Text(manager + ": " + ToolInfo.of(last.item).title + if (more > 0) tr(" and $more more", " и ещё $more") else "", style = quiet.airy(1.3f), maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
    }
    if (open) Sheet({ open = false }) {
        Text(newsTitle(item), style = ui(17, FontWeight.Medium, Theme.text))
        Text(tr("The app told the chat of this by itself", "Приложение само сообщило об этом чату"), Modifier.padding(top = 5.dp), style = ui(13, color = Theme.muted).airy())
        item.news?.forEachIndexed { i, l ->
            Column(Modifier.padding(top = if (i == 0) 20.dp else 14.dp), Arrangement.spacedBy(5.dp)) {
                NewsRow(l)
                l.key?.let { Rich(remember(it) { Words(it) }, ui(13.5), Modifier.padding(start = 22.dp)) }
                if (!l.text.isNullOrEmpty()) Blocks(l.text, Modifier.padding(start = 22.dp))
            }
        } ?: Blocks(box.text, Modifier.padding(top = 18.dp))
        val rows = chat.rows(x.inside)
        if (rows.isNotEmpty()) { Heading(if (chat.meta.general) tr("What the general chat did", "Что сделал общий чат") else tr("What the project chat did", "Что сделал чат проекта"), null); Rows(rows, chat, null) }
        if (x.working) Column(Modifier.padding(top = 16.dp)) { Working(chat.state) }
    }
}

private fun newsTitle(it: Item): String {
    val n = it.news.orEmpty()
    return if (n.any { l -> l.what == "given" || l.what == "apart" }) tr("News from the projects", "Новости из проектов")
        else if (n.size == 1 && n[0].key != null) tr("News of a task", "Новость задачи") else tr("News of the tasks", "Новости задач")
}

/** "✓ Call beside a download · done" */
@Composable private fun NewsRow(l: NewsLine) = Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
    val (glyph, color) = look(l)
    Sign(glyph, 10.5, color, Modifier.padding(top = 4.dp))
    Text(buildAnnotatedString {
        val happened = happened(l); val title = l.title.orEmpty()
        if (title.isEmpty()) append(happened.orEmpty()) else {
            append((l.project?.let { "$it: " } ?: "") + title)
            if (happened != null) withStyle(SpanStyle(Theme.muted)) { append("\u00A0· $happened") }
        }
    }, style = ui(14.5, color = Theme.text).airy(1.3f), maxLines = 2, overflow = TextOverflow.Ellipsis)
}

private fun look(l: NewsLine): Pair<Glyph, Color> = when (if (l.what == "given") l.how.orEmpty() else l.what) {
    "done" -> Glyph.Check to Theme.accent
    "asks", "talked", "blocked", "paused" -> Glyph.Alert to Theme.attention
    "failed", "gone", "halted" -> Glyph.Warning to Theme.red
    "started", "goes on", "joined", "restored", "let go" -> Glyph.Play to Theme.accent
    "stopped", "held" -> Glyph.Pause to Theme.muted
    "cancelled" -> Glyph.Cross to Theme.muted
    "undone" -> Glyph.Back to Theme.muted
    "returned" -> Glyph.Forth to Theme.accent
    "waits", "limit", "apart", "late", "quiet", "holds", "due" -> Glyph.Hourglass to Theme.muted
    "said", "refused" -> Glyph.Terminal to Theme.muted
    else -> Glyph.Dot to Theme.muted
}

/** What happened, after the task's title. */
private fun happened(l: NewsLine): String? = when (l.what) {
    "added" -> tr("new on the list", "новая в списке")
    "started" -> tr("started", "началась")
    "goes on" -> tr("goes on", "продолжается")
    "joined" -> tr("started, along with another", "началась вместе с другой")
    "left" -> tr("back on the list", "вернулась в список")
    "answered" -> tr("you answered in it", "вы ответили в ней")
    "done" -> tr("done", "готова")
    "asks", "talked" -> tr("needs you", "ждёт вас")
    "failed" -> tr("didn't go through", "не получилась")
    "holds" -> tr("holds up others", "задерживает другие")
    "stopped" -> trc("stopped", "остановлена")
    "quiet" -> tr("its command has gone quiet", "её команда замолчала")
    "cancelled" -> tr("cancelled", "отменена")
    "restored" -> tr("to be done after all", "снова в работе")
    "undone" -> tr("its changes undone", "изменения убраны")
    "returned" -> tr("its changes are back", "изменения возвращены")
    "waits" -> tr("waits", "ждёт")
    "others" -> tr("in touch with another project", "на связи с другим проектом")
    "held" -> tr("The tasks are on hold", "Задачи на паузе")
    "let go" -> tr("The tasks go on", "Задачи идут дальше")
    "halted" -> tr("The tasks stopped", "Задачи остановились")
    "limit" -> tr("The tasks wait for a limit", "Задачи ждут лимита")
    "apart" -> tr("nothing yet", "пока нет вестей")
    "due" -> tr("was put off till now", "отложено до этого времени")
    "given" -> when (l.how) {
        "done" -> tr("done", "готова")
        "asks" -> tr("asks something", "спрашивает")
        "blocked", "held", "paused" -> tr("needs you", "ждёт вас")
        "cancelled" -> tr("cancelled", "отменена")
        "late" -> tr("nothing yet", "пока нет вестей")
        null, "" -> null
        else -> tr("didn't go through", "не получилась")
    }
    else -> null
}
