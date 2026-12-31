package ai.semenov.hegemon

import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.FirstBaseline
import androidx.compose.ui.layout.AlignmentLine
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.produceState
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import kotlin.math.min
import kotlinx.coroutines.delay

/** What `code` stands between backticks in a text of ours; an agent's Markdown is drawn by the chat. */
fun withCode(text: String): AnnotatedString = buildAnnotatedString {
    text.split('`').forEachIndexed { i, part -> if (i % 2 == 0) append(part) else withStyle(SpanStyle(fontFamily = Fonts.mono, color = Theme.codeText)) { append(part) } }
}

/** The main thing to press on a screen: the only place for the gradient. What can't be pressed yet is gray: dark words on a dimmed gradient couldn't be read. */
@Composable fun MainButton(text: String, modifier: Modifier = Modifier, enabled: Boolean = true, press: () -> Unit) =
    Pressed(modifier.clip(RoundedCornerShape(14.dp)).then(if (enabled) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)), enabled, press) { Text(text, style = ui(16, FontWeight.SemiBold, if (enabled) Theme.ground else Theme.muted), textAlign = TextAlign.Center) }

@Composable fun QuietButton(text: String, modifier: Modifier = Modifier, press: () -> Unit) = QuietButton(text, Theme.text, modifier, press = press)
@Composable fun QuietButton(text: String, color: Color, modifier: Modifier = Modifier, enabled: Boolean = true, press: () -> Unit) =
    Pressed(modifier.clip(RoundedCornerShape(14.dp)).background(Theme.raised), enabled, press) { Text(text, style = ui(16, FontWeight.Medium, color), textAlign = TextAlign.Center) }

@Composable private fun Pressed(modifier: Modifier, enabled: Boolean, press: () -> Unit, content: @Composable BoxScope.() -> Unit) =
    Box(modifier.fillMaxWidth().clickable(enabled, role = Role.Button, onClick = press).heightIn(min = 50.dp).padding(horizontal = 12.dp, vertical = 10.dp), Alignment.Center, content = content)

/** A question over everything. */
@Composable fun Alert(close: () -> Unit, yes: @Composable () -> Unit, no: (@Composable () -> Unit)? = null, title: (@Composable () -> Unit)? = null, text: (@Composable () -> Unit)? = null) {
    Covers(); AlertDialog(close, yes, dismissButton = no, title = title, text = text, containerColor = Theme.raised)
}

/** A yes or a no. */
@Composable fun Ask(title: String, text: String, yes: String, dangerous: Boolean, say: (Boolean) -> Unit) =
    Alert({ say(false) }, { TextButton({ say(true) }) { Text(yes, style = ui(15.5, FontWeight.SemiBold, if (dangerous) Theme.red else Theme.accent)) } },
        no = { TextButton({ say(false) }) { Text(tr("Cancel", "Отмена"), style = ui(15.5, FontWeight.Medium, Theme.text)) } },
        title = { Text(title, style = ui(19, FontWeight.SemiBold)) },
        text = if (text.isEmpty()) null else ({ Text(text, Modifier.verticalScroll(rememberScrollState()), style = ui(15, color = Theme.muted)) }))

/** Something that didn't work. */
@Composable fun Said(title: String, text: String, close: () -> Unit) =
    Alert(close, { TextButton(close) { Text("OK", style = ui(15.5, FontWeight.SemiBold, Theme.accent)) } },
        title = { Text(title, style = ui(19, FontWeight.SemiBold)) }, text = { Text(text, Modifier.verticalScroll(rememberScrollState()), style = ui(15, color = Theme.muted)) })

/** Another name for something. `say` gets null for a no. */
@Composable fun Rename(now: String, note: String? = null, plain: Boolean = false, good: (String) -> Boolean = { it.isNotBlank() }, say: (String?) -> Unit) {
    val name = rememberTextFieldState(now); val focus = remember { FocusRequester() }
    val ok = good(name.text.toString())
    LaunchedEffect(Unit) { focus.requestFocus() }
    Alert({ say(null) }, { TextButton({ say(name.text.toString()) }, enabled = ok) { Text(tr("Rename", "Переименовать"), style = ui(15.5, FontWeight.SemiBold, if (ok) Theme.accent else Theme.faint)) } },
        no = { TextButton({ say(null) }) { Text(tr("Cancel", "Отмена"), style = ui(15.5, FontWeight.Medium, Theme.text)) } },
        title = { Text(tr("Rename", "Переименовать"), style = ui(19, FontWeight.SemiBold)) },
        text = { Column(Modifier.verticalScroll(rememberScrollState()), Arrangement.spacedBy(14.dp)) {
            if (note != null) Text(note, style = ui(15, color = Theme.muted))
            OutlinedTextField(name, Modifier.fillMaxWidth().focusRequester(focus), textStyle = ui(17, color = Theme.text), lineLimits = TextFieldLineLimits.SingleLine,
                keyboardOptions = KeyboardOptions(if (plain) KeyboardCapitalization.None else KeyboardCapitalization.Sentences, autoCorrectEnabled = !plain), onKeyboardAction = { if (ok) say(name.text.toString()) })
        } })
}

/** What opens over a page (`Rising`): a menu, something to choose or to read. */
@Composable fun Panel(close: () -> Unit, content: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit) = Rising(close, 640.dp, Theme.surface) { leave ->
    Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = 12.dp)) { content(leave) }
}

/** In a menu beside the mouse, where a row needn't be as large as a finger. */
val LocalSmall = staticCompositionLocalOf { false }

/** A line of a panel's menu. */
@Composable fun Choice(glyph: Glyph, text: String, color: Color = Theme.text, note: String? = null, press: () -> Unit) { val small = LocalSmall.current
    Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = press).heightIn(min = if (small) 36.dp else 54.dp).padding(horizontal = if (small) 14.dp else 22.dp, vertical = if (small) 6.dp else 10.dp), Arrangement.spacedBy(if (small) 11.dp else 16.dp), Alignment.CenterVertically) {
        Sign(glyph, if (small) 14 else 17, if (color == Theme.text) Theme.muted else color)
        Column { Text(text, style = ui(if (small) 14.5 else 16, FontWeight.Medium, color)); if (note != null) Text(note, style = ui(12.5, color = Theme.muted)) }
    }
}

/** An icon that is a button, as large as a finger. */
@Composable fun IconPress(glyph: Glyph, label: String, color: Color = Theme.muted, size: Number = 21, press: () -> Unit) =
    Box(Modifier.size(48.dp).clip(CircleShape).clickable(role = Role.Button, onClick = press).semantics { contentDescription = label }, Alignment.Center) { Sign(glyph, size, color) }

/** What's in a bar on top grows with the system's font only so far: it has one line and has to fit. */
@Composable fun Bounded(most: Float = 1.3f, content: @Composable () -> Unit) {
    val d = LocalDensity.current
    CompositionLocalProvider(LocalDensity provides Density(d.density, d.fontScale.coerceAtMost(most)), content = content)
}

fun Modifier.wide() = widthIn(max = 700.dp).fillMaxWidth()
/** A list in a column of `most`, that scrolls with the mouse beside the column too. `list` gets how much is left on each side. */
@Composable fun ColumnScope.Listed(state: LazyListState, most: Dp = 700.dp, list: @Composable (side: Dp) -> Unit) = BoxWithConstraints(Modifier.weight(1f).fillMaxWidth()) { list(((maxWidth - most) / 2).coerceAtLeast(0.dp)); Scrolls(state) }
fun quiet(size: Number) = ui(size, color = Theme.muted).copy(lineHeight = 1.4.em)

/** The way out of a page, at the left of its bar. */
@Composable fun WayBack(back: () -> Unit) = when (LocalLeaving.current) {
    Leaving.Back -> IconPress(Glyph.Left, tr("Back", "Назад"), Theme.text, press = back)
    Leaving.Close -> IconPress(Glyph.Cross, tr("Close", "Закрыть"), Theme.text, 17, back)
    Leaving.Stays -> Spacer(Modifier.width(12.dp))
}

/** A page over the main screen: the way back, its title, and what it's about, in one column. */
@Composable fun Page(title: String, back: () -> Unit, /** Stays on top. */ over: @Composable () -> Unit = {}, content: @Composable ColumnScope.() -> Unit) =
    Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Top)), horizontalAlignment = Alignment.CenterHorizontally) {
        Bounded { Row(Modifier.wide().heightIn(min = 56.dp).padding(horizontal = 4.dp), Arrangement.spacedBy(4.dp), Alignment.CenterVertically) {
            WayBack(back)
            Text(title, Modifier.semantics { heading() }, style = ui(20, FontWeight.SemiBold))
        } }
        over()
        val scroll = rememberScrollState()
        Box(Modifier.weight(1f).fillMaxWidth()) {
            Box(Modifier.fillMaxWidth().verticalScroll(scroll), Alignment.TopCenter) { Column(Modifier.wide().padding(start = 16.dp, end = 16.dp, top = 8.dp).imePadding().navigationBarsPadding().padding(bottom = 24.dp), Arrangement.spacedBy(20.dp), content = content) }
            Scrolls(scroll)
        }
    }

/** Rows that belong together, on one ground. */
@Composable fun Section(title: String?, rows: @Composable ColumnScope.() -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
    if (title != null) Text(title, Modifier.padding(start = 16.dp).semantics { heading() }, style = ui(13.5, FontWeight.Medium, Theme.muted))
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised), content = rows)
}
@Composable fun Between(start: Int = 16) = HorizontalDivider(Modifier.padding(start = start.dp), color = Theme.line)

/** The time, looked at anew each minute while the screen is on: drawn once, a row's "now" would stay. */
@Composable fun minute(): State<Long> {
    val life = LocalLifecycleOwner.current.lifecycle
    return produceState(System.currentTimeMillis(), life) { life.repeatOnLifecycle(Lifecycle.State.STARTED) { while (true) { value = System.currentTimeMillis(); delay(60_000 - value % 60_000 + 50) } } }
}

/** `work` again and again while the page is on the screen. */
@Composable fun Every(ms: Long, of: Any?, work: suspend () -> Unit) {
    val life = LocalLifecycleOwner.current.lifecycle
    LaunchedEffect(of, life) { life.repeatOnLifecycle(Lifecycle.State.STARTED) { while (true) { work(); delay(ms) } } }
}

/** A card of figures. */
@Composable fun Plate(modifier: Modifier = Modifier, content: @Composable ColumnScope.() -> Unit) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).then(modifier), content = content)
/** Small print. */
@Composable fun Fine(text: String, color: Color = Theme.muted, modifier: Modifier = Modifier) = Text(text, modifier, style = quiet(13).copy(color = color))
/** A file's folder and what's told of the file: in one line, with large letters one under the other. */
@Composable fun PathLine(path: String, told: @Composable RowScope.() -> Unit) {
    @Composable fun Path(m: Modifier) = Text(path, m, style = code(11.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
    val m = Modifier.wide().padding(start = 16.dp, end = 16.dp, bottom = 9.dp)
    if (LocalDensity.current.fontScale > 1.3f) Column(m, Arrangement.spacedBy(4.dp)) { Path(Modifier); Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically, content = told) }
    else Row(m, Arrangement.spacedBy(10.dp), Alignment.CenterVertically) { Path(Modifier.weight(1f)); told() }
}
/** Two things at the ends of a line; where they don't fit, the first goes on below. With large letters on a narrow screen its longest word may have no room
 *  beside the other, and was broken by letters: then the second stands under it. `keeps`: the first stays in one line, and it's the second that goes on below. */
@Composable fun Ends(modifier: Modifier = Modifier, end: @Composable RowScope.() -> Unit, keeps: Boolean = false, low: Boolean = false, start: @Composable RowScope.() -> Unit) = Layout({
    Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically, content = start); Row(horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically, content = end)
}, modifier.fillMaxWidth()) { (first, second), c ->
    val w = c.maxWidth; val gap = 8.dp.roundToPx(); val any = Int.MAX_VALUE; val own = first.maxIntrinsicWidth(any)
    val beside = if (keeps) own + gap + second.minIntrinsicWidth(any) <= w else first.minIntrinsicWidth(any) + gap + second.maxIntrinsicWidth(any) <= w
    val b = second.measure(Constraints(maxWidth = if (beside && keeps) w - gap - own else w)); val a = first.measure(Constraints(maxWidth = if (beside) w - gap - b.width else w))
    if (!beside) return@Layout layout(w, a.height + b.height) { a.placeRelative(0, 0); b.placeRelative(0, a.height) }
    val la = a[FirstBaseline]; val lb = b[FirstBaseline]; val even = !low && la != AlignmentLine.Unspecified && lb != AlignmentLine.Unspecified
    val ya = if (even) maxOf(0, lb - la) else 0; val yb = if (even) maxOf(0, la - lb) else 0; val h = maxOf(ya + a.height, yb + b.height)
    layout(w, h) { a.placeRelative(0, if (even) ya else h - a.height); b.placeRelative(w - b.width, if (even) yb else h - b.height) }
}
