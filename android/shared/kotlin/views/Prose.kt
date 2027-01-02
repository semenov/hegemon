package app.lunokod

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withLink
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** Where taps in a chat lead. Whoever shows the chat says it; here nothing knows of a connection or of other screens. */
class Taps(val link: (item: String, Link) -> Unit = { _, _ -> }, val task: (Todo) -> Unit = {}, val chat: (String) -> Unit = {}, val reply: (ItemBox, String) -> Unit = { _, _ -> },
    val drop: (ItemBox) -> Unit = {}, val answer: (Item, allow: Boolean, answers: Map<String, String>?) -> Unit = { _, _, _ -> },
    val entry: (Item) -> Unit = {}, /** What the inbox has of an item that waits. */ val about: (Item) -> InboxEntry? = { null }, val earlier: (placing: (put: () -> Unit) -> Unit) -> Unit = {})
val LocalTaps = staticCompositionLocalOf { Taps() }
/** The item whose words are drawn: a file or a picture in them is asked for by it. */
val LocalItem = compositionLocalOf { "" }
/** What a long press on a message does. */
val LocalHold = compositionLocalOf<(() -> Unit)?> { null }

/** 5 dp between the lines at our 19 sp, as on the iPhone. */
private fun lines(high: Float, trim: LineHeightStyle.Trim = LineHeightStyle.Trim.Both) = TextStyle(lineHeight = high.em, lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, trim))
val prose = ui(17).merge(lines(1.46f))
/** Words in bubbles, cards and rows. */
fun TextStyle.airy(high: Float = 1.36f) = merge(lines(high))

/** Runs as Compose draws them. `size` is the text's own, as in `ui`: code is a little smaller, a task's number has its diamond. */
fun styled(runs: List<Run>, size: Float, item: String, tap: ((String, Link) -> Unit)?): AnnotatedString = buildAnnotatedString {
    for (r in runs) {
        val weight = if (r.bold) FontWeight.Bold else null; val slant = if (r.italic) FontStyle.Italic else null; val struck = if (r.strike) TextDecoration.LineThrough else null
        val link = r.link
        fun AnnotatedString.Builder.put(style: SpanStyle?, body: AnnotatedString.Builder.() -> Unit) {
            val styled: AnnotatedString.Builder.() -> Unit = { if (style == null) body() else withStyle(style) { body() } }
            if (link == null || tap == null) styled() else withLink(LinkAnnotation.Clickable(link.toString(), TextLinkStyles()) { tap(item, link) }) { styled() }
        }
        when {
            link is Link.Task -> put(SpanStyle(Theme.violet)) { taskKey(r.text, size) }
            link is Link.Project -> put(SpanStyle(Theme.violet, fontWeight = if (r.bold) FontWeight.SemiBold else FontWeight.Medium)) {
                withStyle(SpanStyle(Theme.violet.copy(alpha = 0.65f))) { append("#") }
                append((if (link.hash) r.text.drop(1) else r.text).replace("-", "-\u2060")) // no line ends in it
            }
            r.code -> put(code(size - 2.5f, color = if (link == null) Theme.codeText else Theme.link).toSpanStyle().copy(background = Theme.raised, fontWeight = weight, textDecoration = if (link == null) struck else TextDecoration.Underline)) {
                if (link == null) pushStringAnnotation(CODE, r.text)
                append(r.text)
                if (link == null) pop()
            }
            else -> put(if (r.look == 0 && link == null) null else SpanStyle(if (link == null) Color.Unspecified else Theme.link, fontWeight = weight, fontStyle = slant,
                textDecoration = if (link == null) struck else TextDecoration.Underline)) { append(r.text) }
        }
    }
}
private const val CODE = "code"

/** A task in a text, the same everywhere: ◆ and its title, or its number while nobody here knows that one. What's copied has the number (`written`). */
fun AnnotatedString.Builder.taskKey(key: String, size: Float) {
    val name = Known.tasks[key.lowercase()] ?: return taskNumber(key, size)
    pushStringAnnotation(TASK, key.lowercase())
    // The diamond stays with the first word, the title goes on in the next line as the words around it do
    withStyle(ui(size, FontWeight.Medium, Theme.violet).toSpanStyle()) { append("◆\u00a0"); append(name) }
    pop()
}
private const val TASK = "task"
/** The text as it was written: the tasks' numbers where their titles are shown. */
fun AnnotatedString.written(): String = buildString {
    var from = 0
    for (a in getStringAnnotations(TASK, 0, this@written.length).sortedBy { it.start }) { append(this@written.text, from, a.start); append(a.item); from = a.end }
    append(this@written.text, from, this@written.length)
}
val AnnotatedString.namesTasks get() = getStringAnnotations(TASK, 0, length).isNotEmpty()

/** ◆ t-k7f3xq */
fun AnnotatedString.Builder.taskNumber(key: String, size: Float) {
    withStyle(code(size * 0.945f).toSpanStyle().copy(letterSpacing = 0.22.em)) { append("◆") }
    withStyle(code(size * 0.9f).toSpanStyle()) { append(key.lowercase().replace('-', '\u2011')) }
}

/** The newest letters come in softly: the last ones nearly clear, those before them more and more there. In steps, a span for each letter is dear. */
private fun AnnotatedString.fading(over: Int, color: Color): AnnotatedString {
    val n = minOf(over, length)
    if (n < 2) return this
    val steps = minOf(8, n)
    return AnnotatedString.Builder(this).apply {
        for (i in 0..<steps) {
            val t = (i + 1f) / steps
            addStyle(SpanStyle(color.copy(alpha = color.alpha * (0.08f + 0.92f * (1 - t * t * (3 - 2 * t))))), length - n + n * i / steps, length - n + n * (i + 1) / steps)
        }
    }.toAnnotatedString()
}

/** A text with links and `code`; a tap on `code` copies all of it. With a mouse one selects in it instead: a tap that's listened for would be in the way. */
@Composable fun Rich(words: Words, style: TextStyle, modifier: Modifier = Modifier, fade: () -> Int = { 0 }, max: Int = Int.MAX_VALUE) {
    val taps = LocalTaps.current; val item = LocalItem.current; val hold = LocalHold.current; val context = LocalShell.current; val known = Known.projects; val named = Known.tasks
    val looked = LocalSearch.current
    val text = remember(words, taps, item, known, named, style, looked) { styled(words.runs, style.fontSize.value / Fonts.scale, item, taps.link).marked(looked) }
    val coming = fade()
    val layout = remember { arrayOfNulls<TextLayoutResult>(1) }
    val tap = if (DESK || words.runs.none { it.code && it.link == null }) Modifier else Modifier.pointerInput(text, hold) {
        detectTapGestures(onLongPress = hold?.let { { _ -> it() } }, onTap = { at ->
            val l = layout[0] ?: return@detectTapGestures
            val i = l.getOffsetForPosition(at)
            if (l.multiParagraph.getLineForVerticalPosition(at.y).let { line -> at.x <= l.getLineRight(line) }) text.getStringAnnotations(CODE, i, i).firstOrNull()?.let { context.copy(it.item) }
        })
    }
    Text(if (coming > 0) text.fading(coming, style.color.takeIf { it != Color.Unspecified } ?: Theme.text) else text, modifier.then(tap), style = style, maxLines = max, overflow = TextOverflow.Ellipsis, onTextLayout = { layout[0] = it })
}

/** Room above a block, by what stands before it. */
fun gap(prev: Block?, block: Block): Int = when {
    prev == null -> 0
    block is Block.Entry && prev is Block.Entry -> 6
    block is Block.Heading -> 18
    prev is Block.Heading -> 8
    else -> 12
}

/** One block of an answer. `dim`: inside a quote. */
@Composable fun BlockView(block: Block, modifier: Modifier = Modifier, dim: Boolean = false, fade: () -> Int = { 0 }) {
    val color = if (dim) Theme.text.copy(alpha = 0.8f) else Theme.text
    when (block) {
        is Block.Paragraph -> Rich(block.words, prose.copy(color = color), modifier, fade)
        is Block.Heading -> Rich(block.words, ui(if (block.level == 1) 23 else if (block.level == 2) 20 else 18, FontWeight.SemiBold, color).airy(1.3f), modifier.semantics { heading() }, fade)
        is Block.Entry -> Row(modifier.padding(start = (block.indent * 22).dp)) {
            val done = block.marker == "☑"; val numbered = block.marker.endsWith('.')
            Box(Modifier.width(with(LocalDensity.current) { (if (numbered) 26 else 20).sp.toDp() })) {
                when (block.marker) {
                    "•" -> Dot()
                    "☐", "☑" -> Sign(if (done) Glyph.Check else Glyph.Circle, 13, if (done) Theme.green else Theme.accent, Modifier.padding(top = 4.dp), if (done) tr("Done", "Готово") else null)
                    else -> Text(block.marker, style = ui(16, FontWeight.SemiBold, Theme.accent).merge(TextStyle(lineHeight = prose.fontSize * 1.46f, lineHeightStyle = prose.lineHeightStyle)), softWrap = false)
                }
            }
            Rich(block.words, prose.copy(color = if (done) Theme.muted else color, textDecoration = if (done) TextDecoration.LineThrough else null), Modifier.weight(1f), fade)
        }
        is Block.Quote -> Blocks(block.inner, modifier.beside(SolidColor(Theme.violet.copy(alpha = 0.55f))), dim = true, fade = fade)
        is Block.Code -> CodeBlock(block, modifier)
        is Block.Table -> TableView(block.rows, modifier)
        is Block.Picture -> AnswerPicture(block.alt, block.src, modifier)
        Block.Rule -> Box(modifier.fillMaxWidth().padding(vertical = 8.dp).height(1.dp).background(Theme.line))
    }
}

/** A bar along the left edge: a quote's, a question's. */
fun Modifier.beside(brush: Brush, room: Dp = 14.dp) = drawBehind { val w = 3.dp.toPx(); drawRoundRect(brush, Offset.Zero, Size(w, size.height), CornerRadius(w / 2)) }.padding(start = room)

/** The list's mark, in the middle of the small letters of the first line. */
@Composable private fun Dot() = Text("●", Modifier.padding(top = with(LocalDensity.current) { 5.5.sp.toDp() }), style = ui(8.5, color = Theme.accent).merge(TextStyle(lineHeight = prose.fontSize * 1.3f, lineHeightStyle = prose.lineHeightStyle)), softWrap = false)

/** Blocks under each other, where they aren't rows of the chat themselves: in cards and sheets. */
@Composable fun Blocks(blocks: List<Block>, modifier: Modifier = Modifier, dim: Boolean = false, fade: () -> Int = { 0 }) = Column(modifier) {
    blocks.forEachIndexed { i, b -> BlockView(b, Modifier.padding(top = gap(blocks.getOrNull(i - 1), b).dp), dim, if (i == blocks.lastIndex) fade else { { 0 } }) }
}
@Composable fun Blocks(text: String, modifier: Modifier = Modifier) = Blocks(remember(text) { Markdown.parse(text) }, modifier)

private val corner = RoundedCornerShape(12.dp)

@Composable private fun CodeBlock(block: Block.Code, modifier: Modifier) = Column(modifier.fillMaxWidth().clip(corner).background(Theme.codeBg).border(1.dp, Theme.line, corner)) {
    val context = LocalShell.current
    Row(Modifier.padding(start = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(block.lang.ifEmpty { tr("code", "код") }, Modifier.weight(1f), style = ui(12, FontWeight.Medium, Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
        Row(Modifier.clip(corner).clickable { context.copy(block.code) }.padding(horizontal = 12.dp, vertical = 9.dp), Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
            Sign(Glyph.Copy, 11, Theme.muted)
            Text(tr("Copy", "Скопировать"), style = ui(12, FontWeight.Medium, Theme.muted))
        }
    }
    Box(Modifier.fillMaxWidth().height(1.dp).background(Theme.line))
    val lang = remember(block.lang) { Syntax.lang(block.lang) }
    val growing = remember { CodePieces(lang) }
    // While it's written its last lines are colored as they come; then once more whole, aside. An old one came ready.
    var was by remember { mutableStateOf<List<AnnotatedString>?>(null) }
    val pieces = if (block.open) growing.grow(block.code).also { was = it } else {
        val first = was
        if (first == null) block.pieces else produceState(remember(block) { growing.grow(block.code) }, block) { value = withContext(Dispatchers.Default) { block.pieces } }.value
    }
    CodeLines(pieces, 13f, Modifier.padding(12.dp))
}

/** Code or output, never wrapped: it goes sideways. */
@Composable fun CodeLines(pieces: List<AnnotatedString>, size: Float, modifier: Modifier = Modifier, color: Color = Syntax.Kind.Plain.color) =
    Column(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).then(modifier)) {
        val looked = LocalSearch.current
        for (p in pieces) Text(if (looked == null) p else remember(p, looked) { p.marked(looked) }, style = code(size, color = color).merge(lines(1.5f, LineHeightStyle.Trim.None)), softWrap = false)
    }

/** Plain text with the tasks' numbers and the projects' names in it marked, but no links: in a card that has a tap of its own. */
@Composable fun Marked(text: String, style: TextStyle, modifier: Modifier = Modifier, max: Int = Int.MAX_VALUE) {
    val size = style.fontSize.value / Fonts.scale; val known = Known.projects; val named = Known.tasks
    Text(remember(text, size, known, named) { styled(Inline.marks(text), size, "", null) }, modifier, style = style, maxLines = max, overflow = TextOverflow.Ellipsis)
}
@Composable fun TaskName(key: String, size: Number, modifier: Modifier = Modifier) { val named = Known.tasks
    Text(remember(key, size, named) { buildAnnotatedString { taskKey(key, size.toFloat()) } }, modifier, style = ui(size, color = Theme.violet), maxLines = 2, overflow = TextOverflow.Ellipsis) }
/** Only on the task's own page. */
@Composable fun TaskNumber(key: String, size: Number, modifier: Modifier = Modifier) =
    Text(remember(key, size) { buildAnnotatedString { taskNumber(key, size.toFloat()) } }, modifier, style = ui(size, color = Theme.violet), softWrap = false)

/** What tells of a task leads to it, where its title is there already. */
@Composable fun Leads(key: String?, content: @Composable () -> Unit) {
    if (key == null) return content()
    val taps = LocalTaps.current; val item = LocalItem.current
    Row(Modifier.clickable(role = Role.Button) { taps.link(item, Link.Task(key)) }, Arrangement.spacedBy(8.dp), Alignment.CenterVertically) { Box(Modifier.weight(1f, false)) { content() }; Sign(Glyph.Right, 11, Theme.faint) }
}

@Composable fun Gap(high: Int) = Spacer(Modifier.height(high.dp))
