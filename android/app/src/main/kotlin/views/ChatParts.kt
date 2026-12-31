package ai.semenov.hegemon

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay

// What several rows of the chat are made of.

/** The time, looked at again `every` so many ms. */
@Composable fun now(every: Long): Long = produceState(System.currentTimeMillis(), every) { while (true) { delay(every - System.currentTimeMillis() % every); value = System.currentTimeMillis() } }.value

/** Figures of one width: a counter doesn't tremble. */
val TextStyle.figures get() = copy(fontFeatureSettings = "tnum")
val small = ui(12, color = Theme.faint).figures

/** A light that goes over words while what they say goes on. */
@Composable fun Modifier.shimmer(): Modifier {
    val at = rememberInfiniteTransition().animateFloat(-0.6f, 1.6f, infiniteRepeatable(tween(1600, easing = LinearEasing)))
    return graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }.drawWithContent {
        drawContent()
        val x = at.value * size.width; val half = size.width * 0.3f
        drawRect(Brush.linearGradient(listOf(Color.Transparent, Theme.text, Color.Transparent), Offset(x - half, 0f), Offset(x + half, 0f)), blendMode = BlendMode.SrcAtop)
    }
}

/** A card of the chat. `quiet`: what isn't written to the person. A long press does what it does on the message. */
@Composable fun Card(modifier: Modifier = Modifier, round: Int = 16, ground: Color = Theme.surface, edge: Color = Theme.line, open: (() -> Unit)? = null, content: @Composable ColumnScope.() -> Unit) {
    val shape = RoundedCornerShape(round.dp); val hold = LocalHold.current
    Column(modifier.fillMaxWidth().clip(shape).background(ground).border(1.dp, edge, shape).then(if (open == null) Modifier.hold(hold) else Modifier.combinedClickable(onLongClick = hold, onLongClickLabel = tr("Actions", "Действия"), onClick = open)), content = content)
}

@Composable fun AuthorSign(by: Author, size: Int = 21) = Box(Modifier.size(with(LocalDensity.current) { (size * Fonts.scale).sp.toDp() }).background(by.color.copy(alpha = 0.16f), CircleShape), Alignment.Center) { Sign(by.glyph, size * 0.45f, by.color) }
/** Yours blue, the doer's mint, those who manage violet; the rest grey. */
val Author.color get() = when (kind) { "user" -> Theme.link; "agent", "topic" -> Theme.accent; "chat", "hq", "task", "project" -> Theme.violet; else -> Theme.muted }
val Author.glyph get() = when (kind) {
    "user" -> Glyph.Person; "agent" -> Glyph.Hammer; "topic" -> Glyph.Spark; "chat" -> Glyph.Speaks; "hq" -> Glyph.Hall; "task" -> Glyph.Checklist
    "project" -> Glyph.Folder; "program" -> Glyph.Terminal; "app" -> Glyph.Gear; else -> Glyph.Unknown
}

/** What opens over the chat from below; back, a tap beside it and a pull down close it. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable fun Sheet(close: () -> Unit, whole: Boolean = false, content: @Composable ColumnScope.() -> Unit) =
    ModalBottomSheet(close, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = whole), sheetMaxWidth = 860.dp, containerColor = Theme.ground) {
        Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(start = 20.dp, end = 20.dp, bottom = 28.dp).navigationBarsPadding(), content = content)
    }

/** What a long press on a message offers. `text`: its Markdown. */
@Composable fun MessageMenu(select: () -> Unit, copy: () -> Unit, close: () -> Unit) = Sheet(close, true) {
    @Composable fun Choice(glyph: Glyph, words: String, does: () -> Unit) = Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).clickable(role = Role.Button) { close(); does() }.heightIn(min = 52.dp).padding(horizontal = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        Sign(glyph, 16, Theme.muted)
        Text(words, Modifier.padding(start = 16.dp), style = ui(16, FontWeight.Medium, Theme.text))
    }
    Choice(Glyph.Copy, tr("Copy", "Скопировать"), copy)
    Choice(Glyph.Select, tr("Select text", "Выделить текст"), select)
}

/** The message's words to select in, across its paragraphs: in the feed each is a text of its own, and a long press is for the menu. */
@Composable fun SelectSheet(text: String, close: () -> Unit) = Sheet(close, true) {
    val reply = LocalReply.current
    CompositionLocalProvider(LocalReply provides reply?.let { r -> { q -> close(); r(q) } }) { Selectable { SelectText(text) } }
}

@Composable private fun SelectText(text: String) = Column {
    val blocks = Markdown.parse(text)
    @Composable fun One(b: Block, prev: Block?) {
        val top = Modifier.padding(top = gap(prev, b).dp)
        when (b) {
            is Block.Paragraph -> Text(styled(Inline.plain(b.words.source), 17f, "", null), top, style = prose)
            is Block.Heading -> Text(styled(Inline.plain(b.words.source), 19f, "", null), top, style = ui(19, FontWeight.SemiBold).airy())
            is Block.Entry -> Text(styled(listOf(Run(b.marker + " ")) + Inline.plain(b.words.source), 17f, "", null), top.padding(start = (b.indent * 22).dp), style = prose)
            is Block.Quote -> b.inner.forEachIndexed { i, q -> One(q, b.inner.getOrNull(i - 1) ?: prev) }
            is Block.Code -> Text(buildAnnotatedString { pushStringAnnotation(BLOCK, ""); append(b.code) }, top, style = code(13, color = Theme.codeText).airy(1.5f))
            is Block.Table -> Text(b.rows.joinToString("\n") { r -> r.joinToString("  ·  ") { c -> c.runs.joinToString("") { it.text } } }, top, style = ui(15).airy())
            is Block.Picture -> Text(b.alt.ifEmpty { b.src }, top, style = ui(15, color = Theme.muted))
            Block.Rule -> {}
        }
    }
    blocks.forEachIndexed { i, b -> One(b, blocks.getOrNull(i - 1)) }
}

/** The main thing to press, and what's beside it. */
@Composable fun Press(words: String, main: Boolean, modifier: Modifier = Modifier, on: Boolean = true, does: () -> Unit) {
    val shape = RoundedCornerShape(14.dp)
    Box(modifier.clip(shape).then(if (main && on) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)).clickable(on, role = Role.Button, onClick = does).heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 11.dp), Alignment.Center) {
        Text(words, style = ui(15.5, FontWeight.SemiBold, if (!on) Theme.faint else if (main) Theme.ground else Theme.text).airy(1.2f))
    }
}

/** No line of the chat is wider than can be read. */
val readable = Modifier.widthIn(max = 760.dp)
