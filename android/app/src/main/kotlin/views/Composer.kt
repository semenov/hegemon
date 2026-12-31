package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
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
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/**
 * The box one writes in, the same wherever a message is written (Composer.swift). Return is a new line, the button sends. The text is only read
 * here, never changed: Android's keyboards hold the last word open, and changing it under them doubles letters.
 * `stop`: the agent is at work, and with nothing typed the button stops it.
 */
@Composable fun Composer(field: Field, words: String, send: () -> Unit, stop: (() -> Unit)? = null, sending: Boolean = false, focused: Boolean = false) {
    val focus = LocalFocusManager.current; val touch = LocalHapticFeedback.current; val me = remember { FocusRequester() }
    val empty by remember(field) { derivedStateOf { field.state.text.isBlank() } }
    LaunchedEffect(field) { snapshotFlow { field.state.text.toString() }.collect { field.typed() } }
    DisposableEffect(field) { onDispose { field.typed() } }
    var begun by rememberSaveable { mutableStateOf(!focused) }
    val said = field.dictation; var typing by remember { mutableStateOf(false) }; var refocus by rememberSaveable { mutableStateOf(false) }
    val speak = rememberSpeaker(field) { val at = field.state.selection.takeIf { typing }; refocus = typing; focus.clearFocus(); said.start(at?.min, at?.max) }
    LaunchedEffect(said.active) { if (!said.active && refocus) { refocus = false; me.requestFocus() } }
    LaunchedEffect(Unit) { if (!begun) { begun = true; me.requestFocus() } }

    Box(Modifier.fillMaxWidth().background(Brush.verticalGradient(0f to Color.Transparent, 0.3f to Theme.ground)).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp), Alignment.Center) {
        val shape = RoundedCornerShape(28.dp)
        // Not the whole screen, however long the text and large the letters: the last answer is still seen above it
        val high = with(LocalDensity.current) { (LocalWindowInfo.current.containerSize.height * 0.3f).toDp() }
        if (said.active) Dictating(said, high, readable.fillMaxWidth().clip(shape).background(Theme.surface).border(1.dp, Theme.glow, shape)) { refocus = false; said.finish(send) }
        else Row(readable.fillMaxWidth().clip(shape).background(Theme.surface).border(1.dp, Theme.line, shape).padding(4.dp), Arrangement.spacedBy(4.dp), Alignment.Bottom) {
            BasicTextField(field.state, Modifier.weight(1f).heightIn(min = 48.dp, max = maxOf(high, 96.dp)).focusRequester(me).onFocusChanged { typing = it.isFocused }, enabled = !sending, textStyle = ui(17, color = if (sending) Theme.muted else Theme.text),
                keyboardOptions = KeyboardOptions(KeyboardCapitalization.Sentences), lineLimits = TextFieldLineLimits.MultiLine(1, 10), cursorBrush = SolidColor(Theme.accent),
                decorator = { inner -> Box(Modifier.padding(start = 14.dp, end = 4.dp, top = 10.dp, bottom = 10.dp), Alignment.CenterStart) {
                    if (field.state.text.isEmpty()) Text(words, style = ui(17, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis)
                    inner()
                } })
            // At rest with nothing to send the microphone is the main button, and alone but for Stop
            if (!sending) MicButton(field, bright = empty && !typing, speak)
            if (stop != null && empty) {
                val name = tr("Stop", "Остановить")
                Box(Modifier.size(48.dp).clip(CircleShape).background(Theme.raised).border(1.dp, Theme.accent.copy(alpha = 0.5f), CircleShape).clickable(role = Role.Button) { touch.performHapticFeedback(HapticFeedbackType.ContextClick); stop() }.semantics { contentDescription = name }, Alignment.Center) {
                    Box(Modifier.size(15.dp).clip(RoundedCornerShape(3.dp)).background(Theme.text))
                }
            } else if (!empty || typing || sending) {
                val name = tr("Send", "Отправить"); val on = !empty && !sending
                Box(Modifier.size(48.dp).clip(CircleShape).then(if (on) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)).clickable(on, role = Role.Button) {
                    touch.performHapticFeedback(HapticFeedbackType.Confirm); focus.clearFocus(); send() // the keyboard makes room for the answer
                }.semantics { contentDescription = name }, Alignment.Center) { if (sending) Beacon(Beacon.Working, 7.dp) else Sign(Glyph.ArrowUp, 18, if (on) Theme.ground else Theme.faint) }
            }
        }
    }
}
