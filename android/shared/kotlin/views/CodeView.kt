package ai.semenov.hegemon

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.selection.rememberSelectionState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.Clipboard
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextIndent
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.flow.first

/** A file's text, or a change of one: numbered lines, colored, wrapped with the rest of a long line under its beginning; what's selected may go over any number of lines (CodePage.swift). `lines`: those a link led to, gone to once and lit; null also while they aren't here yet. */
@Composable fun CodeView(sheet: CodeSheet, state: LazyListState = rememberLazyListState(), more: (() -> Unit)? = null, room: Dp = 0.dp, write: ((from: Int, to: Int) -> Unit)? = null, lines: Lines? = null) {
    val density = LocalDensity.current; val measurer = rememberTextMeasurer(64); val font = code(12, color = Theme.text.copy(alpha = 0.92f)).airy(1.45f); val little = code(10)
    val char = remember(density) { measurer.measure("0", font).size.width }; val figure = remember(density) { measurer.measure("0", little).size.width }
    val signs = sheet.diff; val numbers = with(density) { figure * sheet.digits + 7.dp.toPx() }; val gutter = with(density) { (numbers + (if (signs) 20 else 12).dp.toPx()).toDp() }
    // The place that's read stays when the file has changed under it
    var shown by remember { mutableStateOf(sheet) }
    LaunchedEffect(sheet) { val old = shown; shown = sheet; val at = state.firstVisibleItemIndex; if (old !== sheet && at > 0) { val to = sheet.moved(at, old); if (to != at) state.scrollToItem(to, state.firstVisibleItemScrollOffset) } }
    // The first of them comes a quarter down the screen; until then nothing is drawn, or the file's beginning would flash
    val lit = remember(sheet, lines) { lines?.let(sheet::rows) }; var led by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(lit != null) { if (lit != null && !led) { val high = snapshotFlow { state.layoutInfo.viewportSize.height }.first { it > 0 }; state.scrollToItem(lit.first, -high / 4); led = true } }
    val asks by rememberUpdatedState(more)
    LaunchedEffect(sheet, more != null) { if (more != null) snapshotFlow { (state.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0) > sheet.lines.size - 120 }.collect { if (it) asks?.invoke() } }

    // What's selected says itself which lines it's of: each piece keeps the mark its line has
    val picked = rememberSelectionState()
    fun pieces() = picked.selectedTexts.filter { it.isNotEmpty() }.mapNotNull { s -> s.getStringAnnotations(ROW, 0, s.length).firstOrNull()?.let { it.item.toInt() to s.text } }.sortedBy { it.first }
    fun about() { val p = pieces(); if (p.isNotEmpty()) { picked.clear(); write?.invoke(p.first().first, p.last().first) } }
    // Compose copies them in a row, with nothing between
    val board = LocalClipboard.current
    val copying = remember(board, sheet) { object : Clipboard by board {
        override suspend fun setClipEntry(clipEntry: ClipEntry?) { val p = pieces(); board.setClipEntry(if (clipEntry == null || p.size < 2) clipEntry else clipOf(sheet.copied(p.first().first, p.first().second, p.last().first, p.last().second))) }
    } }
    CompositionLocalProvider(LocalClipboard provides copying) { Selecting(picked, Modifier.fillMaxSize(), if (write == null) null else tr("Write about it", "Написать об этом"), ::about) { LazyColumn(Modifier.fillMaxSize().graphicsLayer { alpha = if (lit != null && !led) 0f else 1f }, state, PaddingValues(top = 8.dp, bottom = 24.dp + room + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding())) {
        itemsIndexed(sheet.lines) { n, l ->
            val laid = remember { arrayOfNulls<TextLayoutResult>(1) }
            val of = when (l.diff) { DiffKind.Added -> FileState.Added.color; DiffKind.Removed -> FileState.Deleted.color; else -> null }
            val style = font.copy(textIndent = TextIndent(restLine = with(density) { (char * (l.indent + 2)).toFloat().toSp() }), color = if (l.diff == DiffKind.Gap) Theme.muted else font.color)
            Text(remember(l, n) { buildAnnotatedString { pushStringAnnotation(ROW, "$n"); append(l.shown) } }, Modifier.fillMaxWidth().drawBehind {
                val ground = of?.copy(alpha = 0.13f) ?: if (lit != null && n in lit) Theme.accent.copy(alpha = 0.16f) else if (l.diff == null || l.diff == DiffKind.Same) null else Theme.raised
                if (ground != null) drawRect(ground)
                val line = laid[0]?.takeIf { it.lineCount > 0 }?.let { it.getLineBaseline(0) } ?: 0f; val left = gutter.toPx()
                fun word(s: String, x: (Int) -> Float, color: Color) { val m = measurer.measure(s, little); drawText(m, color, Offset(x(m.size.width), line - m.firstBaseline)) }
                if (l.number != null) word("${l.number}", { numbers - it }, (l.state?.color ?: of)?.copy(alpha = 0.75f) ?: Theme.faint)
                when (l.diff) { DiffKind.Added -> "+"; DiffKind.Removed -> "\u2212"; DiffKind.Gap -> "\u22EF"; else -> null }?.let { s -> word(s, { numbers + 6.dp.toPx() }, of ?: Theme.muted) }
                l.state?.let { drawRect(it.color.copy(alpha = 0.8f), Offset(left - 8.dp.toPx(), 0f), Size(2.5.dp.toPx(), size.height)) }
                val cut = Size(9.dp.toPx(), 2.dp.toPx())
                if (l.cutAbove) drawRect(FileState.Deleted.color.copy(alpha = 0.9f), Offset(left - 12.dp.toPx(), 0f), cut)
                if (l.cutBelow) drawRect(FileState.Deleted.color.copy(alpha = 0.9f), Offset(left - 12.dp.toPx(), size.height - cut.height), cut)
            }.padding(start = gutter, end = 10.dp), style = style, onTextLayout = { laid[0] = it })
        }
    } } }
}

private const val ROW = "row"
