package ai.semenov.hegemon

import androidx.compose.foundation.ContextMenuState
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.ScrollState
import androidx.compose.foundation.ScrollbarStyle
import androidx.compose.foundation.VerticalScrollbar
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.rememberScrollbarAdapter
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.TextContextMenu
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.text.selection.SelectionState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.awt.awtEventOrNull
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEvent
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isAltPressed
import androidx.compose.ui.input.key.isCtrlPressed
import androidx.compose.ui.input.key.isMetaPressed
import androidx.compose.ui.input.key.isShiftPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.PointerEventType
import androidx.compose.ui.input.pointer.changedToDown
import androidx.compose.ui.input.pointer.isSecondaryPressed
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.onLongClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntRect
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.round
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.window.Popup
import androidx.compose.ui.window.PopupPositionProvider
import androidx.compose.ui.window.PopupProperties

// How one works on a computer: a mouse, a keyboard, a large screen. Android has the same names in app/src/main/kotlin/system/Hands.kt, for a finger. docs/linux-app.md

/** Whether one works here with a mouse, a keyboard and a large screen. */
internal const val DESK = true

// The mouse

/** Where the mouse was pressed last, in the window's pixels: a menu opens there. */
private var pressed = IntOffset.Zero

/** Around all there is in the window: hears where the mouse is pressed. */
internal fun Modifier.mouse() = pointerInput(Unit) {
    awaitPointerEventScope { while (true) {
        val e = awaitPointerEvent(PointerEventPass.Initial)
        if (e.type != PointerEventType.Press) continue
        e.changes.firstOrNull()?.let { pressed = it.position.round() }
    } }
}

/** Whether something is selected in the text around: the right button is about that then. */
private val LocalPicked = compositionLocalOf<() -> Boolean> { { false } }

/** The right button on something. */
@Composable private fun Modifier.rightButton(does: (() -> Unit)?): Modifier {
    if (does == null) return this
    val now by rememberUpdatedState(does); val picked by rememberUpdatedState(LocalPicked.current)
    return pointerInput(Unit) { awaitEachGesture {
        val e = awaitPointerEvent()
        if (e.type == PointerEventType.Press && e.buttons.isSecondaryPressed && e.changes.all { it.changedToDown() } && !picked()) { e.changes.forEach { it.consume() }; now() }
    } }.semantics { onLongClick(tr("Actions", "Действия")) { now(); true } }
}
/** A click, and what the right button opens. */
@Composable internal fun Modifier.tapped(hold: (() -> Unit)?, @Suppress("unused") label: String? = null, on: Boolean = true, role: Role? = null, tap: () -> Unit) = rightButton(hold.takeIf { on }).clickable(on, role = role, onClick = tap)
/** Only the right button: the left one selects the text. */
@Composable fun Modifier.hold(does: (() -> Unit)?): Modifier = rightButton(does)

/** What can be done with a thing, where the mouse is. */
@Composable internal fun Menu(close: () -> Unit, content: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit) {
    val at = remember { pressed }; val gap = with(LocalDensity.current) { 8.dp.roundToPx() }; Covers()
    val place = remember(at) { object : PopupPositionProvider {
        override fun calculatePosition(anchorBounds: IntRect, windowSize: IntSize, layoutDirection: LayoutDirection, popupContentSize: IntSize): IntOffset {
            // Beside the mouse, on the side where there's room
            fun one(at: Int, size: Int, all: Int) = (if (at + size + gap <= all) at else if (at - size >= gap) at - size else all - size - gap).coerceAtLeast(gap)
            return IntOffset(one(at.x + 1, popupContentSize.width, windowSize.width), one(at.y + 1, popupContentSize.height, windowSize.height))
        }
    } }
    Popup(place, close, PopupProperties(focusable = true)) {
        val shape = RoundedCornerShape(12.dp)
        CompositionLocalProvider(LocalSmall provides true, LocalPicked provides { false }) {
            Column(Modifier.shadow(16.dp, shape).clip(shape).background(Theme.raised).border(1.dp, Theme.line, shape).width(IntrinsicSize.Max).widthIn(min = 190.dp, max = 420.dp).heightIn(max = screenHigh() - 16.dp).verticalScroll(rememberScrollState()).padding(vertical = 5.dp)) {
                content { then -> close(); then() }
            }
        }
    }
}

/** What opens over a page: a card in the middle. Its cross, Escape and a click beside it close it. */
@Composable internal fun Rising(close: () -> Unit, most: Dp, ground: Color, @Suppress("unused") whole: Boolean = true, /** Closes it from inside. */ gone: () -> Unit = close, content: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit) {
    Covers()
    Dialog(close, DialogProperties(usePlatformDefaultWidth = false)) {
        val shape = RoundedCornerShape(22.dp)
        CompositionLocalProvider(LocalPicked provides { false }) { Column(Modifier.padding(16.dp).widthIn(max = most.coerceAtMost(720.dp)).fillMaxWidth().heightIn(max = screenHigh() * 0.92f).clip(shape).background(ground).border(1.dp, Theme.line, shape)) {
            Row(Modifier.fillMaxWidth().padding(top = 4.dp, end = 4.dp), Arrangement.End) { IconPress(Glyph.Cross, tr("Close", "Закрыть"), size = 14, press = close) }
            content { then -> gone(); then() }
        } }
    }
}

/** How far one has scrolled, to be dragged too. `room`: what lies over the page above and below. */
@Composable internal fun BoxScope.Scrolls(state: ScrollableState, room: PaddingValues = PaddingValues()) {
    val adapter = when (state) { is LazyListState -> rememberScrollbarAdapter(state); is ScrollState -> rememberScrollbarAdapter(state); else -> return }
    VerticalScrollbar(adapter, Modifier.align(Alignment.CenterEnd).fillMaxHeight().padding(room).padding(2.dp), style = bar)
}
private val bar = ScrollbarStyle(48.dp, 7.dp, RoundedCornerShape(4.dp), 200, Color.White.copy(alpha = 0.14f), Color.White.copy(alpha = 0.34f))

// Selecting

/** One more thing for the menu of what's selected. */
private val LocalMore = compositionLocalOf<Pair<String, () -> Unit>?> { null }

@Composable internal fun Selecting(state: SelectionState, modifier: Modifier, words: String?, does: () -> Unit, content: @Composable () -> Unit) {
    val picked = remember(state) { { state.selectedTexts.any { it.isNotEmpty() } } }
    CompositionLocalProvider(LocalMore provides words?.let { it to does }, LocalPicked provides picked) { SelectionContainer(state, modifier, content) }
}

/** The menu of a text, where the mouse is: Compose has one too, white and in its own words. */
@OptIn(ExperimentalFoundationApi::class)
internal object TextMenu : TextContextMenu {
    @Composable override fun Area(textManager: TextContextMenu.TextManager, state: ContextMenuState, content: @Composable () -> Unit) {
        var open by remember { mutableStateOf(false) }; val more = LocalMore.current; val m by rememberUpdatedState(textManager)
        fun all() = listOf(tr("Cut", "Вырезать") to m.cut, tr("Copy", "Скопировать") to m.copy, tr("Paste", "Вставить") to m.paste, tr("Select all", "Выделить всё") to m.selectAll).filter { it.second?.enabled == true }
        Box(Modifier.pointerInput(Unit) { awaitEachGesture {
            val e = awaitPointerEvent()
            if (e.type == PointerEventType.Press && e.buttons.isSecondaryPressed && e.changes.all { it.changedToDown() } && all().isNotEmpty()) { e.changes.forEach { it.consume() }; open = true }
        } }, propagateMinConstraints = true) {
            content()
            if (open) Menu({ open = false }) { leave ->
                val glyphs = listOf(Glyph.Cross, Glyph.Copy, Glyph.Into, Glyph.Select); val names = listOf(tr("Cut", "Вырезать"), tr("Copy", "Скопировать"), tr("Paste", "Вставить"), tr("Select all", "Выделить всё"))
                for ((name, does) in remember { all() }) Choice(glyphs[names.indexOf(name).coerceAtLeast(0)], name) { leave { does?.execute?.invoke() } }
                if (more != null && m.copy?.enabled == true && m.paste == null) Choice(Glyph.Bubble, more.first) { leave(more.second) }
            }
        }
    }
}

// The keyboard

/** The window's keys (docs/linux-app.md, The keys): who wants them, the last that came first. */
internal object Hears {
    class One(val keys: Set<Key>, val bare: Boolean, var does: (Key) -> Unit)
    val all = ArrayList<One>()
    class Box(val state: TextFieldState, val focus: () -> Unit) { fun put(s: String) = state.edit { val at = selection; replace(at.min, at.max, s); selection = androidx.compose.ui.text.TextRange(at.min + s.length) } }
    var box: Box? = null
    /** How many panels, menus and questions are open. */
    var covers = 0
    var back: (() -> Unit)? = null
    var quit: () -> Unit = {}

    /** The last key was a shortcut: the letter Java says after it (Ctrl and a comma make a comma) isn't for the field that has just come. */
    private var taken = false

    /** Before whatever has the keyboard. */
    fun first(e: KeyEvent): Boolean {
        // With Ctrl held a Russian layout types its letter all the same: Ctrl+V pasted and left an "м"
        e.awtEventOrNull?.takeIf { it.id == java.awt.event.KeyEvent.KEY_TYPED }?.let { return taken || it.isControlDown && !it.isAltDown && !it.isAltGraphDown }
        if (e.type == KeyEventType.KeyDown) { taken = false; taken = shortcut(e); return taken }
        return false
    }
    private fun shortcut(e: KeyEvent): Boolean {
        if (e.isAltPressed || e.isMetaPressed || e.isShiftPressed) return false
        val key = e.latin
        if (e.isCtrlPressed && key == Key.Q) { quit(); return true }
        if (covers > 0) return false
        val one = all.lastOrNull { it.bare != e.isCtrlPressed && key in it.keys } ?: return false
        one.does(key); return true
    }
    /** What nobody wanted: a letter typed while the chat was clicked goes into the box. */
    fun last(e: KeyEvent): Boolean {
        val typed = e.awtEventOrNull ?: return false; val pastes = covers == 0 && e.pastes
        if (pastes && Drops.last?.paste() == true) { box?.focus?.invoke(); return true } // a task's comment takes files too, with no box here
        val b = box ?: return false
        if (pastes) { Shell(null).pasted()?.let(b::put); b.focus(); return true }
        if (covers > 0 || typed.id != java.awt.event.KeyEvent.KEY_TYPED || typed.isControlDown || typed.isAltDown || typed.isMetaDown || typed.keyChar.isISOControl() || typed.keyChar == java.awt.event.KeyEvent.CHAR_UNDEFINED) return false
        b.put(typed.keyChar.toString())
        b.focus(); return true
    }
}

/** The key by its place, whatever letters are on: with a Russian layout alone Java says the letter. */
internal val KeyEvent.latin: Key get() {
    val typed = awtEventOrNull ?: return key
    val i = cyrillic.indexOf((typed.extendedKeyCode - 0x1000000).toChar().lowercaseChar()); return if (typed.extendedKeyCode < 0x1000000 || i < 0) key else places[i]
}
private const val cyrillic = "йтакбьвм"
private val places = listOf(Key.Q, Key.N, Key.F, Key.K, Key.Comma, Key.M, Key.D, Key.V)

@Composable internal fun OnKeys(keys: List<Key>, bare: Boolean = false, does: (Key) -> Unit) {
    val now by rememberUpdatedState(does)
    DisposableEffect(Unit) { val one = Hears.One(keys.toSet(), bare) { now(it) }; Hears.all += one; onDispose { Hears.all -= one } }
}
/** The mouse's button on its side. */
@Composable internal fun BackButton(does: () -> Unit) { val now by rememberUpdatedState(does); DisposableEffect(Unit) { val one = { now() }; Hears.back = one; onDispose { if (Hears.back === one) Hears.back = null } } }
@Composable internal fun TypedInto(field: TextFieldState, on: Boolean, focus: () -> Unit) = DisposableEffect(field, on) {
    val box = if (on) Hears.Box(field, focus) else null; if (box != null) Hears.box = box
    onDispose { if (box != null && Hears.box === box) Hears.box = null }
}
@Composable internal fun Covers() = DisposableEffect(Unit) { Hears.covers++; onDispose { Hears.covers-- } }

/** Return sends, with Shift or Alt it's a new line. What an input method is still making out of keys is its own. */
internal fun Modifier.returnSends(field: TextFieldState, send: () -> Unit) = onPreviewKeyEvent { e ->
    if (e.key != Key.Enter && e.key != Key.NumPadEnter || field.composition != null || e.isShiftPressed) return@onPreviewKeyEvent false
    if (e.type == KeyEventType.KeyDown) { if (e.isAltPressed) field.edit { val at = selection; replace(at.min, at.max, "\n"); selection = androidx.compose.ui.text.TextRange(at.min + 1) } else send() }
    true
}

/** In the settings: the keys there are. */
@Composable internal fun ShortcutsRow() {
    var open by remember { mutableStateOf(false) }
    Between(); Opens(tr("Keyboard shortcuts", "Сочетания клавиш"), "") { open = true }
    if (open) Panel({ open = false }) {
        Text(tr("Keyboard shortcuts", "Сочетания клавиш"), Modifier.padding(horizontal = 22.dp).padding(bottom = 10.dp), style = ui(19, FontWeight.SemiBold))
        val shift = "Shift"
        for ((keys, what) in listOf(
            "Enter" to tr("Send", "Отправить"), "$shift + Enter" to tr("New line", "Новая строка"),
            "Ctrl + N" to tr("New project or topic", "Новый проект или тема"), "Ctrl + 1…9" to tr("Chats in the list, in order", "Чаты списка по порядку"), "Ctrl + 0" to General.name,
            "Ctrl + K" to tr("Find in the list", "Найти в списке"), "Ctrl + F" to tr("Find in the chat", "Найти в чате"), *(if (HEARS) arrayOf("Ctrl + D" to tr("Dictate, and stop", "Диктовать и закончить")) else emptyArray()), "Page Up, Page Down" to tr("Scroll the chat", "Листать чат"),
            "Escape" to tr("Close or go back", "Закрыть или вернуться"), "Ctrl + ," to tr("Settings", "Настройки"), "Ctrl + Q" to tr("Quit", "Выйти"))) Row(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 6.dp), Arrangement.spacedBy(16.dp), Alignment.CenterVertically) {
                Text(what, Modifier.weight(1f), style = ui(15)); Text(keys, Modifier.clip(RoundedCornerShape(8.dp)).background(Theme.raised).padding(horizontal = 9.dp, vertical = 4.dp), style = ui(13.5, FontWeight.Medium, Theme.muted))
            }
    }
}
