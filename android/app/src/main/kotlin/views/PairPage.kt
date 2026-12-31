package ai.semenov.hegemon

import android.content.ClipData
import android.content.Intent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** Puts Hegemon on a computer and shows a code. */
private const val installCommand = "curl -fsSL https://hegemon.semenov.ai/install | sh"

/**
 * How to connect a computer: the command that puts Hegemon there, then the code it shows is scanned or typed (PairView.swift). At the first launch,
 * for one more (`adding`), or for one this device was taken off (`again`). The language goes to the settings with step 5 of docs/android.md.
 */
@Composable fun PairPage(tying: Computers.Tying, again: Paired? = null, adding: Boolean = false) {
    var scanning by rememberSaveable { mutableStateOf(false) }
    var byHand by rememberSaveable { mutableStateOf(false) }
    val typed = rememberTextFieldState()
    val going = tying.going
    val first = again == null && !adding
    val scroll = rememberScrollState()
    // The digits, their button and what's wrong with them stay above the keyboard, which leaves less room step by step as it comes
    LaunchedEffect(byHand, scroll.maxValue) { if (byHand && scroll.maxValue != Int.MAX_VALUE) scroll.scrollTo(scroll.maxValue) }
    BoxWithConstraints(Modifier.fillMaxSize().background(Theme.ground).safeDrawingPadding(), contentAlignment = Alignment.TopCenter) {
        val height = maxHeight
        Column(Modifier.verticalScroll(scroll).heightIn(min = height).widthIn(max = 560.dp).padding(24.dp), verticalArrangement = Arrangement.SpaceBetween) {
            Column(Modifier.padding(top = 24.dp, bottom = 28.dp), verticalArrangement = Arrangement.spacedBy(18.dp)) {
                Beacon(if (going != null) Beacon.Working else Beacon.Unread, 16.dp)
                Text(if (again != null) tr("Connect again", "Подключить заново") else if (adding) tr("Add a computer", "Добавить компьютер")
                    else tr("Your computer does the work, your phone directs it", "Работает компьютер, телефон им управляет"), style = ui(28, FontWeight.Bold).copy(lineHeight = 1.2.em))
                if (again != null) {
                    Text(withCode(tr("Run `~/.local/bin/hegemon pair` on ${again.name}, then point the camera at the code it shows or type its digits. A device that's connected gives a code too: Settings, Devices.",
                        "Запустите `~/.local/bin/hegemon pair` на ${again.name}, затем наведите камеру на код, который он покажет, или введите цифры. Код даёт и подключённое устройство: «Настройки», «Устройства».")), style = quiet(16))
                } else {
                    if (first) Text(tr("You say what to do, and agents such as Claude or Codex do it on your Mac or a computer with Linux. Keep it on and awake.",
                        "Вы говорите, что сделать, а агенты, например Claude или Codex, делают это на вашем Маке или компьютере с Linux. Он должен быть включён и не спать."), style = quiet(16))
                    Step(1, tr("Run this command on the computer", "Выполните команду на компьютере"),
                        tr("In a terminal, on a Mac or Linux. It installs Hegemon and shows a code.", "В терминале, на Маке или Linux. Она поставит Hegemon и покажет код."))
                    Command(installCommand, send = true)
                    Step(2, tr("Connect this device", "Подключите это устройство"),
                        tr("By the code or its digits. Hegemon is there already? `~/.local/bin/hegemon pair` gives new ones.",
                            "По коду или по цифрам под ним. Hegemon там уже стоит? Новые даёт `~/.local/bin/hegemon pair`."))
                }
            }
            Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                if (scanning && going == null) Scanner(Modifier.fillMaxWidth().heightIn(min = 300.dp, max = 300.dp).clip(RoundedCornerShape(22.dp))) { code ->
                    if (PairLink.of(code) != null) { scanning = false; tying.typed(code) }
                } else if (going == null && !byHand) MainButton(tr("Scan the code", "Сканировать код")) { scanning = true }
                if (going != null) Row(Modifier.heightIn(min = 48.dp), horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
                    CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp)
                    Text(if (going.isEmpty()) tr("Connecting…", "Подключаюсь…") else tr("Connecting to $going…", "Подключаюсь к $going…"), style = ui(16))
                }
                if (byHand) Digits(typed, enabled = going == null, changed = { tying.error = null }) { tying.typed(typed.text.toString()) }
                else if (going == null) QuietButton(tr("Type the digits", "Ввести цифры")) { scanning = false; byHand = true }
                tying.error?.let { Text(it, style = ui(14, color = Theme.red)) }
                if (first) Languages()
            }
        }
    }
}

private fun quiet(size: Number) = ui(size, color = Theme.muted).copy(lineHeight = 1.4.em)

@Composable private fun Step(n: Int, title: String, text: String) {
    Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
        Text("$n", Modifier.alignByBaseline(), style = ui(17, FontWeight.Bold, Theme.accent))
        Column(Modifier.alignByBaseline(), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(title, style = ui(17, FontWeight.SemiBold))
            Text(withCode(text), style = quiet(14.5))
        }
    }
}

/** A command for a terminal, to copy, and with `send` to pass on to the computer. */
@Composable fun Command(command: String, send: Boolean = false) {
    val clipboard = LocalClipboard.current
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var copied by remember { mutableStateOf(false) }
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SelectionContainer { Text(command, Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Theme.codeBg).padding(16.dp), style = code(13.5)) }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            QuietButton(if (copied) tr("Copied", "Скопировано") else tr("Copy", "Скопировать"), Modifier.weight(1f)) {
                scope.launch { clipboard.setClipEntry(ClipEntry(ClipData.newPlainText("", command))); copied = true; delay(2_000); copied = false }
            }
            if (send) QuietButton(tr("Send", "Отправить"), Modifier.weight(1f)) {
                context.startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, command), null))
            }
        }
    }
}

/** Nine boxes for the digits; what's pasted and isn't digits, a link, is shown as it is. */
@Composable private fun Digits(state: TextFieldState, enabled: Boolean, changed: () -> Unit, go: () -> Unit) {
    val focus = remember { FocusRequester() }
    var focused by remember { mutableStateOf(false) }
    val typed = state.text.toString()
    val digits = typed.length <= 9 && typed.all { it in '0'..'9' }
    val ready = PairCode.of(typed) != null || PairLink.of(typed) != null
    LaunchedEffect(Unit) { focus.requestFocus() }
    LaunchedEffect(typed) { if (typed.isNotEmpty()) changed() }
    val label = tr("Digits, 000 000 000", "Цифры, 000 000 000")
    BasicTextField(state, Modifier.fillMaxWidth().focusRequester(focus).onFocusChanged { focused = it.isFocused }.semantics { contentDescription = label },
        enabled = enabled, lineLimits = TextFieldLineLimits.SingleLine, textStyle = code(18, color = if (digits) Color.Transparent else Theme.text),
        // "481 052 937", as the computer shows it, is pasted whole
        inputTransformation = { val bare = toString().filter { !it.isWhitespace() && it != '-' }; if (bare.length != length && bare.all { it in '0'..'9' }) replace(0, length, bare) },
        cursorBrush = SolidColor(if (digits) Color.Transparent else Theme.accent),
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Go), onKeyboardAction = { if (ready) go() },
        decorator = { field ->
            Box(Modifier.heightIn(min = 52.dp), contentAlignment = Alignment.CenterStart) {
                if (digits) Row(Modifier.clearAndSetSemantics {}, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    for (g in 0..2) Row(Modifier.weight(1f), horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                        for (i in g * 3..g * 3 + 2) Box(Modifier.weight(1f).heightIn(min = 52.dp).clip(RoundedCornerShape(10.dp)).background(Theme.surface)
                            .border(1.5.dp, if (focused && i == typed.length) Theme.accent else Color.Transparent, RoundedCornerShape(10.dp)), contentAlignment = Alignment.Center) {
                            Text(typed.getOrNull(i)?.toString() ?: " ", style = code(20))
                        }
                    }
                }
                Box(if (digits) Modifier.fillMaxWidth() else Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Theme.surface).padding(14.dp)) { field() }
            }
        })
    MainButton(tr("Connect", "Подключить"), Modifier.alpha(if (ready) 1f else 0.4f), enabled = ready && enabled, press = go)
}

@Composable private fun Languages() {
    val context = LocalContext.current
    Column(Modifier.padding(top = 14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(tr("Language", "Язык"), style = ui(14, color = Theme.muted))
        Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Theme.surface).padding(4.dp).selectableGroup(), verticalAlignment = Alignment.CenterVertically) {
            for (c in Language.Choice.entries) {
                val on = Language.choice == c
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (on) Theme.raised else Theme.surface)
                    .selectable(on, role = Role.RadioButton) { Language.pick(context, c) }.heightIn(min = 48.dp).padding(horizontal = 4.dp, vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text(when (c) { Language.Choice.System -> tr("System", "Как в системе"); Language.Choice.English -> "English"; Language.Choice.Russian -> "Русский" },
                        style = ui(14.5, FontWeight.Medium, if (on) Theme.accent else Theme.text), textAlign = TextAlign.Center)
                }
            }
        }
    }
}
