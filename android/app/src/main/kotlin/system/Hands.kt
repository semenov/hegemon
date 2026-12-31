package ai.semenov.hegemon

import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.text.selection.SelectionState
import androidx.compose.foundation.text.contextmenu.data.TextContextMenuKeys
import androidx.compose.foundation.text.contextmenu.builder.item
import androidx.compose.foundation.text.contextmenu.modifier.appendTextContextMenuComponents
import androidx.compose.foundation.text.contextmenu.modifier.filterTextContextMenuComponents
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.onLongClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Dp
import kotlinx.coroutines.launch

// How one works with a phone: by touch. The window on a computer has the same names in desktop/src/main/kotlin/system/Hands.kt, for a mouse and a keyboard. docs/linux-app.md

/** Whether one works here with a mouse, a keyboard and a large screen. */
internal const val DESK = false

/** What opens from below over a page; back, a tap beside it and a pull down close it. `leave` closes it from inside, sliding, and then does what was asked. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable internal fun Rising(close: () -> Unit, most: Dp, ground: Color, whole: Boolean = true, /** Closes it from inside. */ gone: () -> Unit = close, content: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit) {
    val state = rememberModalBottomSheetState(skipPartiallyExpanded = whole); val scope = rememberCoroutineScope()
    ModalBottomSheet(close, sheetState = state, sheetMaxWidth = most, containerColor = ground) { content { then -> scope.launch { state.hide() }.invokeOnCompletion { gone(); then() } } }
}
/** What can be done with the thing held. */
@Composable internal fun Menu(close: () -> Unit, content: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit) = Panel(close, content)

/** A tap, and what holding it down opens. */
@Composable internal fun Modifier.tapped(hold: (() -> Unit)?, label: String? = null, on: Boolean = true, role: Role? = null, tap: () -> Unit) = combinedClickable(on, role = role, onLongClickLabel = label, onLongClick = hold, onClick = tap)

/** Asks for the message's menu; for TalkBack an action by name. */
@Composable fun Modifier.hold(does: (() -> Unit)?): Modifier = if (does == null) this else
    pointerInput(does) { detectTapGestures(onLongPress = { does() }) }.semantics { onLongClick(tr("Actions", "Действия")) { does(); true } }

/** Text to select in, with one more thing in the menu of what's selected. */
@Composable internal fun Selecting(state: SelectionState, modifier: Modifier, words: String?, does: () -> Unit, content: @Composable () -> Unit) =
    SelectionContainer(state, if (words == null) modifier else modifier.selectionItem(words, does), content)
/** It comes last, and in Russian what the phone's own apps add (Translate, Read aloud) would push it under the three dots: they aren't there. */
@OptIn(androidx.compose.foundation.ExperimentalFoundationApi::class)
@Composable private fun Modifier.selectionItem(words: String, does: () -> Unit): Modifier {
    val now by rememberUpdatedState(does)
    return filterTextContextMenuComponents { it.key == TextContextMenuKeys.CopyKey || it.key == TextContextMenuKeys.SelectAllKey || it.key == words }.appendTextContextMenuComponents { item(words, words) { now(); close() } }
}

// A phone has none of these

/** Ctrl and one of these keys; `bare`: without Ctrl. */
@Composable internal fun OnKeys(@Suppress("unused") keys: List<Key>, @Suppress("unused") bare: Boolean = false, @Suppress("unused") does: (Key) -> Unit) {}
/** The mouse's button on its side. */
@Composable internal fun BackButton(@Suppress("unused") does: () -> Unit) {}
/** Letters typed while nothing has the keyboard go into this field. */
@Composable internal fun TypedInto(@Suppress("unused") field: TextFieldState, @Suppress("unused") on: Boolean, @Suppress("unused") focus: () -> Unit) {}
/** Return in a field sends. */
internal fun Modifier.returnSends(@Suppress("unused") field: TextFieldState, @Suppress("unused") send: () -> Unit) = this
/** While this is on the screen, what's under it hears no keys. */
@Composable internal fun Covers() {}
@Composable internal fun BoxScope.Scrolls(@Suppress("unused") state: ScrollableState, @Suppress("unused") room: PaddingValues = PaddingValues()) {}
/** In the settings: the keys there are. */
@Composable internal fun ShortcutsRow() {}
