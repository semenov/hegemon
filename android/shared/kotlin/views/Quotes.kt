package ai.semenov.hegemon

import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.contextmenu.builder.item
import androidx.compose.foundation.text.contextmenu.data.TextContextMenuKeys
import androidx.compose.foundation.text.contextmenu.modifier.appendTextContextMenuComponents
import androidx.compose.foundation.text.contextmenu.modifier.filterTextContextMenuComponents
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.text.selection.SelectionState
import androidx.compose.foundation.text.selection.rememberSelectionState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.onLongClick
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first

/** Where a reply to a place in this text goes; null where there's nobody to reply to. */
val LocalReply = compositionLocalOf<((Quote) -> Unit)?> { null }

/** Text to select in, across its paragraphs, with "Reply" in its menu where that goes somewhere. */
@Composable fun Selectable(content: @Composable () -> Unit) {
    val reply = LocalReply.current; val state = rememberSelectionState()
    SelectionContainer(state, if (reply == null) Modifier else Modifier.selectionItem(tr("Reply", "Ответить")) { state.quote()?.let { state.clear(); reply(it) } }, content)
}

/** One more thing in the menu of what's selected. It comes last, and in Russian what the phone's own apps add (Translate, Read aloud) would push it under the three dots: they aren't there. */
@OptIn(androidx.compose.foundation.ExperimentalFoundationApi::class)
@Composable fun Modifier.selectionItem(words: String, does: () -> Unit): Modifier {
    val now by rememberUpdatedState(does)
    return filterTextContextMenuComponents { it.key == TextContextMenuKeys.CopyKey || it.key == TextContextMenuKeys.SelectAllKey || it.key == words }.appendTextContextMenuComponents { item(words, words) { now(); close() } }
}

/** The mark on code to select, so that what's picked in it alone is quoted as code. */
const val BLOCK = "block"
private fun SelectionState.quote(): Quote? {
    val all = selectedTexts.filter { it.text.isNotEmpty() }; val one = all.singleOrNull()
    return if (one != null && one.text.isNotBlank() && one.getStringAnnotations(BLOCK, 0, one.length).isNotEmpty()) Quote.code(one.text.trim('\n')) else Quote.words(all.joinToString("\n") { it.text.trimEnd('\n') })
}

/** A quote as it looks in the field and in the message sent. */
@Composable fun QuoteView(q: Quote, lines: Int, modifier: Modifier = Modifier) = Column(modifier.beside(SolidColor(Theme.violet), 11.dp), Arrangement.spacedBy(3.dp)) {
    val site = q.site; val c = if (site == null) q.code else null; val name = code(12, color = Theme.violet).copy(fontWeight = FontWeight.Medium); val said = code(12, color = Theme.muted)
    if (site != null) {
        Text(site.first, style = name, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
        Text(site.second, style = said, maxLines = if (lines > 5) 8 else 1, overflow = if (lines > 5) TextOverflow.Ellipsis else TextOverflow.StartEllipsis)
        if (lines > 5) Text(q.body.split("\n")[3], style = said)
    } else if (c != null) {
        c.place?.let { Text(it, style = name, maxLines = 1, overflow = TextOverflow.StartEllipsis) }
        Text(c.text, style = said, maxLines = lines, overflow = TextOverflow.Ellipsis)
    } else Text(q.body, style = ui(14.5, color = Theme.muted).airy(), maxLines = lines, overflow = TextOverflow.Ellipsis)
}

/** The quotes over the words, in the field. */
@Composable fun QuotesOver(field: Field, fixed: Boolean) = Column(Modifier.fillMaxWidth().then(if (field.quotes.size > 3) Modifier.heightIn(max = 190.dp).verticalScroll(rememberScrollState()) else Modifier).padding(start = 10.dp, top = 8.dp, bottom = 4.dp), Arrangement.spacedBy(4.dp)) {
    for (q in field.quotes) Row(verticalAlignment = Alignment.Top) {
        QuoteView(q, if (field.quotes.size > 1) 2 else 3, Modifier.weight(1f).padding(vertical = 4.dp))
        if (!fixed) IconPress(Glyph.Cross, tr("Remove the quote", "Убрать цитату"), size = 12) { field.unquote(q) }
    }
}

/** The person's words with what they answer over them; a long quote opens by a tap. */
@Composable fun SaidWords(text: String) {
    val (quotes, words) = remember(text) { Quote.split(text) }; var whole by rememberSaveable { mutableStateOf(false) }
    @Composable fun Words(s: String) = Rich(remember(s) { Words.plain(s) }, ui(16.5, color = Theme.text).airy())
    if (quotes.isEmpty()) return Words(text)
    Column(verticalArrangement = Arrangement.spacedBy(9.dp)) {
        for (q in quotes) QuoteView(q, if (whole) 400 else 5, Modifier.combinedClickable(onLongClick = LocalHold.current) { whole = !whole })
        if (words.isNotEmpty()) Words(words)
    }
}

/**
 * Over a page with code: the field, once lines are picked there to write about, or something unsent is left from before (WritesAbout). It comes over the
 * page's end, and `room` says how high it stands there, so that what's under it can be scrolled out.
 */
@Composable fun WritesAbout(field: Field, words: String, sent: Int, went: String, send: () -> Unit, sending: Boolean = false, content: @Composable BoxScope.(room: Dp) -> Unit) = Box(Modifier.fillMaxSize().imePadding()) {
    val density = LocalDensity.current; var high by remember { mutableIntStateOf(0) }; val on = !field.empty; var said by remember { mutableStateOf(false) }
    content(if (on) with(density) { high.toDp() } else 0.dp)
    if (on) Box(Modifier.align(Alignment.BottomCenter).onSizeChanged { high = it.height }) { Composer(field, listOf(words), send, sending = sending) }
    val known = remember { intArrayOf(sent) }
    LaunchedEffect(sent) { if (sent != known[0]) { known[0] = sent; said = true; delay(2_500); said = false } }
    if (said) Box(Modifier.align(Alignment.BottomCenter)) { PageNote(Glyph.Check, went) }
}
