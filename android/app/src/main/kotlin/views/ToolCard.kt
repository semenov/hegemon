package ai.semenov.hegemon

import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.serialization.json.Json

/** A step of the agent's: one line, all of it on a tap. */
@Composable fun ToolCard(box: ItemBox, chat: ChatModel) {
    val item = box.item; val info = remember(item, Language.russian) { ToolInfo.of(item) }
    var open by rememberSaveable { mutableStateOf(false) }
    val running = item.state == "running" || item.bg?.running == true
    // Open by themselves: the plan, and an agent at work. A file being written isn't: its card counts the lines.
    val live = item.tool == "TodoWrite" || (item.tool == "Task" || item.tool == "Agent") && running
    val said = if (open) tr("Unfolded", "Развёрнуто") else tr("Folded", "Свёрнуто")
    Card(Modifier.animateContentSize().semantics { stateDescription = said }, 14, open = { open = !open }) {
        Row(Modifier.padding(horizontal = 10.dp, vertical = 9.dp), Arrangement.spacedBy(11.dp), Alignment.CenterVertically) {
            Box(Modifier.size(30.dp).background(Theme.raised, RoundedCornerShape(8.dp)), Alignment.Center) {
                Sign(info.glyph, 13, if (item.bg?.failed == true || item.state == "error" || item.state == "denied") Theme.red else if (item.state == "interrupted") Theme.muted else Theme.accent)
            }
            Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
                Text(info.title, style = (if (info.code) code(13, color = Theme.text) else ui(15, FontWeight.Medium, Theme.text)).airy(1.25f), maxLines = if (info.code) 2 else Int.MAX_VALUE, overflow = TextOverflow.Ellipsis)
                if (!info.detail.isNullOrEmpty()) Text(info.detail.substringBefore('\n'), style = code(12, color = Theme.muted), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            }
            Status(item, running)
        }
        if (item.pictures > 0) PictureStrip(item.id, item.pictures, Modifier.padding(start = 10.dp, end = 10.dp, bottom = 10.dp))
        if (open || live) Column(Modifier.padding(start = 10.dp, end = 10.dp, bottom = 10.dp), Arrangement.spacedBy(8.dp)) { Details(item, chat, running) }
    }
}

@Composable private fun Status(item: Item, running: Boolean) = Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
    item.bg?.let { bg ->
        val words = if (bg.running) null else if (bg.status == "killed" || bg.status == "stopped") tr("stopped", "остановлено") else if (bg.failed) bg.exitCode?.let { tr("exit $it", "код $it") } ?: tr("failed", "ошибка") else null
        if (bg.running || words != null) Box(Modifier.background(Theme.raised, CircleShape).padding(horizontal = 7.dp, vertical = 2.5.dp)) {
            if (words == null) Sign(Glyph.Timer, 12, Theme.accent.copy(alpha = 0.85f), label = tr("In the background", "В фоне"))
            else Text(words, style = ui(12, FontWeight.Medium, if (bg.failed) Theme.red.copy(alpha = 0.9f) else Theme.faint), softWrap = false)
        }
    }
    val ms = if (running) item.at?.let { now(1000) - it }?.takeIf { it >= 3000 } else item.durationMs?.takeIf { it >= 1000 && item.state != "streaming" }
    if (ms != null) Text(if (ms < 60_000) tr("${ms / 1000}s", "${ms / 1000} с") else (if (running) Times.running(ms) else Times.duration(ms)), style = ui(12.5, FontWeight.Medium, Theme.faint).figures, softWrap = false)
    val bg = item.bg?.takeIf { !it.running && item.state == "done" }
    when {
        running || bg == null && item.state == "streaming" -> Beacon(Beacon.Working, 7.dp)
        bg?.failed == true || bg == null && item.state == "error" -> Sign(Glyph.Warning, 12, Theme.red, label = tr("Error", "Ошибка"))
        if (bg != null) bg.status == "completed" else item.state == "done" -> Sign(Glyph.Check, 12, Theme.green.copy(alpha = 0.85f), label = tr("Done", "Готово"))
        bg == null && item.state == "denied" -> Sign(Glyph.Hand, 12, Theme.red, label = tr("Not allowed", "Не разрешено"))
        else -> Sign(Glyph.Stop, 12, Theme.muted, label = tr("Stopped", "Остановлена"))
    }
}

private val pretty = Json { prettyPrint = true; prettyPrintIndent = "  " }

@Composable private fun Details(item: Item, chat: ChatModel, running: Boolean) {
    val input = remember(item.input, item.inputRaw) { item.given }
    val result = item.result.orEmpty(); val color = if (item.state == "error") Theme.red else Theme.text.copy(alpha = 0.85f)
    @Composable fun Result(limit: Int, tail: Boolean = false) { if (result.isNotEmpty()) Output(result, limit, color, tail) }
    when (item.tool) {
        "Bash" -> {
            Output("$ " + input.str("command"), 12, Theme.codeText)
            // Of a command in the background the end is what matters (the exit code)
            if (result.isNotEmpty()) Result(30, item.bg != null)
            else if (item.bg?.running == true) Text(tr("Runs in the background; its output comes here when it ends.", "Работает в фоне; вывод появится здесь, когда закончится."), style = ui(13.5, color = Theme.faint).airy())
        }
        "Edit", "MultiEdit" -> {
            val lang = Syntax.forPath(input.str("file_path"))
            if (item.tool == "Edit") Changes(input.str("old_string"), input.str("new_string"), lang) else input.all("edits").forEach { Changes(it.str("old_string"), it.str("new_string"), lang) }
            if (item.state == "error") Result(8)
        }
        "Write" -> Output(input.str("content"), 40, Theme.text.copy(alpha = 0.9f), item.state == "streaming", Syntax.forPath(input.str("file_path")))
        "TodoWrite" -> Column(Modifier.padding(start = 4.dp), Arrangement.spacedBy(7.dp)) {
            for (t in input.all("todos")) Row(horizontalArrangement = Arrangement.spacedBy(9.dp)) {
                val done = t.str("status") == "completed"; val now = t.str("status") == "in_progress"
                Sign(if (done) Glyph.Check else if (now) Glyph.Dotted else Glyph.Circle, 14, if (done) Theme.green else if (now) Theme.accent else Theme.faint, Modifier.padding(top = 2.dp),
                    if (done) tr("Done", "Готово") else if (now) tr("In progress", "В работе") else null)
                Text(if (now) t.str("activeForm").ifEmpty { t.str("content") } else t.str("content"), style = ui(15, if (now) FontWeight.Medium else FontWeight.Normal, if (done) Theme.muted else Theme.text)
                    .airy(1.3f).copy(textDecoration = if (done) TextDecoration.LineThrough else null))
            }
        }
        "Task", "Agent" -> {
            AgentSteps(chat.children(item.toolId))
            item.bg?.takeIf { it.running }?.let { bg ->
                val steps = bg.steps ?: 0; val tokens = bg.tokens ?: 0
                val words = listOfNotNull(if (steps > 0) tr(if (steps == 1) "1 step" else "$steps steps", many(steps, "шаг", "шага", "шагов")) else null,
                    if (tokens > 0) (if (tokens >= 1000) "${tokens / 1000}k" else "$tokens") + tr(" tokens", " токенов") else null)
                if (words.isNotEmpty()) Text(words.joinToString(" · "), style = ui(13, color = Theme.faint))
            }
            if (!running && result.isNotEmpty()) Blocks(result)
        }
        "Read", "Grep", "Glob", "WebFetch", "WebSearch", "web_search" -> Result(24)
        else -> {
            if (!input.isNullOrEmpty()) Output(remember(input) { pretty.encodeToString(kotlinx.serialization.json.JsonObject.serializer(), input) }, 20, Theme.muted)
            Result(24)
        }
    }
}

private val ground = Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp)).background(Theme.codeBg)

/** Output or code, cut to a few lines until asked for more; `tail`: its end is what matters. */
@Composable fun Output(text: String, limit: Int, color: Color, tail: Boolean = false, lang: Syntax.Lang? = null) {
    var all by rememberSaveable { mutableStateOf(false) }
    val lines = remember(text) { text.trimEnd('\n').split('\n') }; val cut = !all && lines.size > limit
    val shown = remember(text, cut, lang) {
        val s = (if (!cut) lines else if (tail) lines.takeLast(limit) else lines.take(limit)).joinToString("\n") { it.take(2000) } // a file without line breaks isn't laid out whole
        if (lang != null) CodePieces.whole(s, lang) else s.split('\n').chunked(40) { AnnotatedString(it.joinToString("\n")) }
    }
    Column(ground) {
        CodeLines(shown, 12f, Modifier.padding(10.dp), color)
        if (cut) Text(tr("Show all ${lines.size} lines", "Показать все строки: ${lines.size}"), Modifier.clickable { all = true }.padding(horizontal = 10.dp, vertical = 10.dp), style = ui(13, FontWeight.Medium, Theme.accent))
    }
}

@Composable private fun Changes(old: String, new: String, lang: Syntax.Lang?) {
    val rows = remember(old, new) { diff(old, new).take(80) }
    Box(ground.horizontalScroll(rememberScrollState())) {
        Column(Modifier.padding(vertical = 8.dp).width(IntrinsicSize.Max)) {
            for ((sign, line) in rows) {
                val hue = if (sign > 0) Theme.green else Theme.red; val style = code(12, color = if (sign == 0) Theme.muted else Theme.text)
                Row(Modifier.fillMaxWidth().background(if (sign == 0) Color.Transparent else hue.copy(alpha = 0.13f)).padding(horizontal = 10.dp, vertical = 1.5.dp), Arrangement.spacedBy(8.dp)) {
                    Text(if (sign == 0) " " else if (sign > 0) "+" else "−", style = style.copy(color = hue))
                    Text(remember(line, lang) { if (sign == 0 || lang == null) AnnotatedString(line) else CodePieces.whole(line, lang).firstOrNull() ?: AnnotatedString("") }, style = style, softWrap = false)
                }
            }
        }
    }
}

/** A subagent's steps, the newest last. */
@Composable private fun AgentSteps(children: List<ItemBox>) {
    val steps = children.filterIndexed { i, c -> !c.item.isUnknown || i == 0 || !children[i - 1].item.isUnknown }
    if (steps.isEmpty()) return
    Column(ground.padding(10.dp), Arrangement.spacedBy(5.dp)) {
        if (steps.size > 6) Text(tr("${steps.size - 6} earlier steps", "Шагов раньше: ${steps.size - 6}"), style = ui(12, color = Theme.faint))
        for (c in steps.takeLast(6)) Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            val info = remember(c.item, Language.russian) { ToolInfo.of(c.item) }; val odd = c.item.isUnknown
            Sign(if (odd) Glyph.Unknown else info.glyph, 11, Theme.muted, Modifier.padding(top = 2.dp))
            Text(if (odd) unknown(1) else info.title, Modifier.weight(1f), style = ui(13, color = Theme.text.copy(alpha = 0.85f)).airy(1.3f))
            if (c.item.state == "running") Beacon(Beacon.Working, 5.dp)
        }
    }
}
