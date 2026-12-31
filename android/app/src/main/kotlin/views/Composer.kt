package ai.semenov.hegemon

import android.net.Uri
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.content.MediaType
import androidx.compose.foundation.content.consume
import androidx.compose.foundation.content.contentReceiver
import androidx.compose.foundation.content.hasMediaType
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.layoutId
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.util.lerp
import kotlin.math.max
import kotlin.math.roundToInt
import kotlinx.coroutines.flow.first

/** The model's button in the composer: its name, the level, and what a tap opens. `coming`: picked, and the computer hasn't said yes yet. */
class ModelFace(val name: String, val level: String?, val coming: Boolean = false, val press: () -> Unit)

/**
 * The box one writes in, the same wherever a message is written (Composer.swift). Return is a new line, the button sends. The text is only read
 * here, never changed: Android's keyboards hold the last word open, and changing it under them doubles letters.
 * `words`: of the empty field, the short ones for where the model's name leaves no room. `stop`: the agent is at work, and with nothing typed the button stops it.
 * At rest it's one row, with the model's name in it (docs/chat-ui.md, The model is picked without the keyboard); written in, the words have the whole width.
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable fun Composer(field: Field, words: List<String>, send: () -> Unit, stop: (() -> Unit)? = null, sending: Boolean = false, focused: Boolean = false, model: ModelFace? = null) {
    val focus = LocalFocusManager.current; val touch = LocalHapticFeedback.current; val me = remember { FocusRequester() }; val taking = LocalContext.current.app?.taking
    val empty by remember(field) { derivedStateOf { field.nothing } }
    LaunchedEffect(field) { snapshotFlow { field.state.text.toString() }.collect { field.typed() } }
    DisposableEffect(field) { onDispose { field.typed() } }
    var begun by rememberSaveable { mutableStateOf(!focused) }
    LaunchedEffect(Unit) { if (!begun) { begun = true; me.requestFocus() } }
    // A panel it was asked for from is a window of its own, and has the keyboard till it's gone
    val window = LocalWindowInfo.current
    LaunchedEffect(field, field.wanted) { if (field.wanted) { snapshotFlow { window.isWindowFocused }.first { it }; withFrameNanos {}; me.requestFocus(); field.wanted = false } }
    var attaching by rememberSaveable { mutableStateOf(false) }; var writing by remember { mutableStateOf(false) }
    val said = field.dictation; var refocus by rememberSaveable { mutableStateOf(false) }
    val speak = rememberSpeaker(field) { val at = field.state.selection.takeIf { writing }; refocus = writing; focus.clearFocus(); said.start(at?.min, at?.max) }
    LaunchedEffect(said.active) { if (!said.active && refocus) { refocus = false; me.requestFocus() } }

    Box(Modifier.fillMaxWidth().background(Brush.verticalGradient(0f to Color.Transparent, 0.3f to Theme.ground)).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp), Alignment.Center) {
        val shape = RoundedCornerShape(28.dp)
        // Not the whole screen, however long the text and large the letters: the last answer is still seen above it
        val high = with(LocalDensity.current) { (LocalWindowInfo.current.containerSize.height * 0.3f).toDp() }
        val with = field.enclosed.isNotEmpty() || field.secrets.isNotEmpty() || field.coming > 0
        if (said.active) Column(readable.fillMaxWidth().clip(shape).background(Theme.surface).border(1.dp, Theme.glow, shape)) {
            if (field.quotes.isNotEmpty()) QuotesOver(field, true)
            if (with) Attached(field, true)
            Dictating(said, high, Modifier.fillMaxWidth()) { refocus = false; said.finish { if (field.coming == 0) send() } }
        } else BoxWithConstraints(readable.fillMaxWidth().clip(shape).background(Theme.surface).border(1.dp, Theme.line, shape).padding(4.dp)) {
            // At rest with nothing to send the microphone is the main button, and alone but for Stop
            val main = stop != null && empty || !empty || writing || sending; val mic = !sending; val buttons = 1 + (if (mic) 1 else 0) + (if (main) 1 else 0)
            val fit = fitting(field, words, model, buttons, with(LocalDensity.current) { maxWidth.toPx() })
            // A draft longer than the one row stays open, as after dictation: beside the buttons it would be a column a word wide
            val wide = writing || !fit.third; val open by animateFloatAsState(if (wide) 1f else 0f, tween(220))
            // The same children in both, so that the field keeps its keyboard; only their places change
            Layout({
                if (with || field.quotes.isNotEmpty()) Column(Modifier.layoutId("with")) { if (field.quotes.isNotEmpty()) QuotesOver(field, sending); if (with) Attached(field, sending) }
                BasicTextField(field.state, Modifier.layoutId("field").heightIn(min = 48.dp, max = maxOf(high, 96.dp)).focusRequester(me).onFocusChanged { writing = it.isFocused }
                    .semantics { if (!writing && fit.second.isEmpty() && field.state.text.isEmpty()) contentDescription = words[0] }
                    // A picture from the keyboard, the clipboard or dragged here
                    .contentReceiver { c ->
                        if (sending || !c.hasMediaType(MediaType.Image)) return@contentReceiver c
                        val got = ArrayList<Uri>(); val rest = c.consume { i -> i.uri?.let(got::add) == true }
                        if (got.isNotEmpty()) taking?.into(field, got, true)
                        rest
                    }, enabled = !sending, textStyle = ui(17, color = if (sending) Theme.muted else Theme.text),
                    keyboardOptions = KeyboardOptions(KeyboardCapitalization.Sentences), lineLimits = TextFieldLineLimits.MultiLine(1, 10), cursorBrush = SolidColor(Theme.accent),
                    decorator = { inner -> Box(Modifier.padding(start = if (wide) 14.dp else 6.dp, end = 4.dp, top = 10.dp, bottom = 10.dp), Alignment.CenterStart) {
                        if (field.state.text.isEmpty()) Text(if (writing) words[0] else fit.second, style = ui(17, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis)
                        inner()
                    } })
                Box(Modifier.layoutId("plus").alpha(if (sending) 0.4f else 1f)) { val name = tr("Attach", "Прикрепить"); Box(Modifier.size(48.dp).clip(CircleShape).background(Theme.raised).clickable(!sending, role = Role.Button) { attaching = true }.semantics { contentDescription = name }, Alignment.Center) { Sign(Glyph.Plus, 18, Theme.muted) } }
                if (model != null) Face(model, if (wide) model.name else fit.first, wide, { open }, Modifier.layoutId("model"), !sending)
                if (mic) Box(Modifier.layoutId("mic")) { MicButton(field, bright = empty && !writing, speak) }
                if (main) Box(Modifier.layoutId("send")) {
                    if (stop != null && empty) {
                        val name = tr("Stop", "Остановить")
                        Box(Modifier.size(48.dp).clip(CircleShape).background(Theme.raised).border(1.dp, Theme.accent.copy(alpha = 0.5f), CircleShape).clickable(role = Role.Button) { touch.performHapticFeedback(HapticFeedbackType.ContextClick); stop() }.semantics { contentDescription = name }, Alignment.Center) {
                            Box(Modifier.size(15.dp).clip(RoundedCornerShape(3.dp)).background(Theme.text))
                        }
                    } else {
                        val name = tr("Send", "Отправить"); val on = !empty && !sending && field.coming == 0
                        Box(Modifier.size(48.dp).clip(CircleShape).then(if (on) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)).clickable(on, role = Role.Button) {
                            touch.performHapticFeedback(HapticFeedbackType.Confirm); focus.clearFocus(); send() // the keyboard makes room for the answer
                        }.semantics { contentDescription = name }, Alignment.Center) { if (sending) Beacon(Beacon.Working, 7.dp) else Sign(Glyph.ArrowUp, 18, if (on) Theme.ground else Theme.faint) }
                    }
                }
            }) { all, limits ->
                val w = limits.maxWidth; val side = 48.dp.roundToPx(); val gap = 4.dp.roundToPx()
                fun of(id: String) = all.firstOrNull { it.layoutId == id }
                val free = Constraints()
                val name = of("model")?.measure(Constraints(maxWidth = max(0, w - buttons * (side + gap) - if (wide) 0 else least.roundToPx())))
                val with = of("with")?.measure(Constraints(maxWidth = w)); val plus = of("plus")!!.measure(free); val spoken = of("mic")?.measure(free); val button = of("send")?.measure(free)
                val aside = buttons * (side + gap) + (name?.let { it.width + gap } ?: 0)
                val box = (if (wide) w else max(0, w - aside)).let { of("field")!!.measure(Constraints(it, it, 0, limits.maxHeight)) }
                val top = with?.height ?: 0; val t = open
                val row = top + lerp(max(side, box.height) - side, box.height, t) // where the buttons are: beside the words, or under them
                layout(w, row + side) {
                    with?.place(0, 0)
                    box.place(((side + gap) * (1 - t)).roundToInt(), top)
                    plus.place(0, row)
                    name?.let { it.place(lerp(w - (buttons - 1) * (side + gap) - it.width, side + gap, t), row + (side - it.height) / 2) }
                    button?.place(w - side, row); spoken?.place(w - side - if (button != null) side + gap else 0, row)
                }
            }
        }
    }
    AttachPanel(field, attaching) { attaching = false }
}

/** The field is never narrower: what's left of it opens the keyboard. */
private val least = 48.dp

/** What of the model's name and of the field's words fits into the one row. The words give way first, then the name ("DeepSeek Flash" → "Flash"); the button always stays.
 *  Last: whether what's written fits there too. */
@Composable private fun fitting(field: Field, words: List<String>, model: ModelFace?, buttons: Int, width: Float): Triple<String, String, Boolean> {
    val m = rememberTextMeasurer(); val d = LocalDensity.current; val typed by remember(field) { derivedStateOf { field.state.text.take(60).toString() } }; val full = model?.name.orEmpty(); val short = if (model == null) "" else Models.short(full)
    return remember(full, words, buttons, width, d, typed) { with(d) {
        val room = width - (buttons * 52 + 32).dp.toPx() // the buttons, the gaps, and what's around the name
        val one = '\n' !in typed
        if (model == null) return@with Triple("", words[0], one && m.measure(typed, ui(17), maxLines = 1).size.width + 12.dp.toPx() <= room)
        val face = face.copy(fontSize = faceSize(d.fontScale))
        if (one) for (name in listOf(full, short)) for (w in if (typed.isEmpty()) words else listOf(typed))
            if (maxOf(least.toPx(), m.measure(w, ui(17), maxLines = 1).size.width + 12.dp.toPx()) + m.measure(name, face, maxLines = 1).size.width + 14.dp.toPx() <= room) return@with Triple(name, if (typed.isEmpty()) w else words[0], true)
        // The largest letters on a narrow phone: the name matters more than a stump of the field's words
        Triple(short, "", typed.isEmpty())
    } }
}
private val face = ui(15, FontWeight.Medium)
/** The name grows with the system's letters only so far: it has one line, and was cut to "H…u". */
private fun faceSize(scale: Float) = (15 * minOf(1f, 1.3f / scale)).sp

/** At rest a quiet name with a small arrow; written in, "Opus 5.6 · High" on a plate. */
@Composable private fun Face(m: ModelFace, name: String, writing: Boolean, open: () -> Float, modifier: Modifier, on: Boolean) {
    val face = if (writing) face else face.copy(fontSize = faceSize(LocalDensity.current.fontScale))
    val said = m.name + (m.level?.let { " · $it" } ?: "")
    Box(modifier.alpha(if (m.coming || !on) 0.45f else 1f).clip(CircleShape).clickable(on, role = Role.Button, onClick = m.press).heightIn(min = 48.dp).semantics(mergeDescendants = true) { contentDescription = said }, Alignment.Center) {
        Row(Modifier.clip(CircleShape).background(Theme.raised.copy(alpha = open())).heightIn(min = 36.dp).padding(horizontal = if (writing) 14.dp else 10.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
            Text(name, Modifier.weight(1f, false), style = face.copy(color = Theme.text.copy(alpha = if (writing) 0.9f else 0.58f)), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            if (!writing) Sign(Glyph.Down, 9, Theme.muted) else m.level?.let { Text("· $it", style = face.copy(color = Theme.muted), softWrap = false) }
        }
    }
}
