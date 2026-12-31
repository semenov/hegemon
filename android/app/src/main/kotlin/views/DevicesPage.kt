package ai.semenov.hegemon

import androidx.activity.compose.LocalActivity
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import com.google.zxing.BarcodeFormat
import com.google.zxing.EncodeHintType
import com.google.zxing.qrcode.QRCodeWriter
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import java.util.Date

// What's tied to the computer, and whose the computer is: two rows of the settings and their pages (Devices.swift).

@Composable private fun Wait() = Box(Modifier.fillMaxWidth().padding(24.dp), Alignment.Center) { CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp) }

@Composable fun DevicesPage(store: Store, back: () -> Unit, add: () -> Unit) = Page(tr("Devices", "Устройства"), back) {
    var list by remember { mutableStateOf<DeviceList?>(null) }; var error by remember { mutableStateOf<String?>(null) }
    var more by remember { mutableStateOf<Device?>(null) }; var naming by remember { mutableStateOf<Device?>(null) }; var removing by remember { mutableStateOf<Device?>(null) }
    var anew by remember { mutableIntStateOf(0) }; val scope = rememberCoroutineScope()
    fun after(job: Job) { scope.launch { job.join(); anew++ } }
    Every(5_000, anew) { try { store.devices()?.let { list = it } } catch (e: RelayError) { error = e.shown } catch (e: ServerError) { error = e.shown } }

    val l = list ?: return@Page error?.let { Text(it, style = quiet(15)) } ?: Wait()
    Text(tr("Connected to ${l.computer}. Each sees all the chats and can give the agents work.", "Подключены к компьютеру ${l.computer}. Каждое видит все чаты и может давать агентам работу."), style = quiet(15))
    Section(null) { l.devices.forEachIndexed { i, d ->
        if (i > 0) Between(58)
        Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 6.dp, top = 8.dp, bottom = 8.dp), Arrangement.spacedBy(14.dp), Alignment.CenterVertically) {
            Sign(when (d.kind) { "ipad", "tablet" -> Glyph.Tablet; "mac" -> Glyph.Laptop; else -> Glyph.Phone }, 21, Theme.muted)
            Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
                Text(d.name, style = ui(15.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(here(d), style = ui(13, color = if (d.me || d.online) Theme.green else Theme.muted))
                if (d.old && d.app != null) Text(tr("Hegemon ${d.app}: update the app there", "Hegemon ${d.app}: обновите там приложение"), style = ui(13, color = Theme.muted))
            }
            IconPress(Glyph.Dots, tr("More for ${d.name}", "Ещё для ${d.name}")) { more = d }
        }
    } }
    MainButton(tr("Add a device", "Добавить устройство"), press = add)

    more?.let { d -> Panel({ more = null }) { leave ->
        Text(d.name, Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(19, FontWeight.SemiBold))
        Choice(Glyph.Pencil, tr("Rename", "Переименовать")) { leave { naming = d } }
        if (!d.me) Choice(Glyph.Trash, tr("Remove", "Убрать"), Theme.red) { leave { removing = d } } // this one: "Forget this Mac" in the settings
    } }
    naming?.let { d -> Rename(d.name) { to -> naming = null; if (to != null) after(store.renameDevice(d.id, to.trim())) } }
    removing?.let { d -> Ask(tr("Remove ${d.name}?", "Убрать ${d.name}?"), tr("It will no longer see the chats. To bring it back, connect it with a new code.", "Оно больше не увидит чаты. Чтобы вернуть его, подключите его по новому коду."), tr("Remove", "Убрать"), true) { yes ->
        removing = null; if (yes) after(store.removeDevice(d.id))
    } }
}

private fun here(d: Device): String {
    if (d.me) return tr("This device", "Это устройство")
    if (d.online) return tr("Connected now", "Сейчас на связи")
    fun day(s: String?) = s?.let(::instant)?.takeIf { it.epochSecond > 0 }?.let { Language.date("dMMM", Date(it.toEpochMilli())) }
    val added = day(d.added).orEmpty().let { tr("added $it", "добавлено $it") }
    val seen = day(d.lastSeen) ?: return added
    return tr("Last here $seen, $added", "Последний раз $seen, $added")
}

/** The code of this computer, for a new device to scan or type; gives way to a word once it's in. */
@Composable fun AddDevicePage(store: Store, back: () -> Unit) = Page(tr("Add a device", "Добавить устройство"), back) {
    val adding = remember { store.adding ?: AddingDevice(store).also { store.adding = it } }; val activity = LocalActivity.current
    DisposableEffect(Unit) { onDispose { if (activity?.isChangingConfigurations != true) { adding.end(); store.adding = null } } }
    val added = adding.added; val code = adding.code; val error = adding.error
    if (added != null) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Check, 18, Theme.green); Text(tr("Connected: $added", "Подключено: $added"), style = ui(18, FontWeight.SemiBold, Theme.green)) }
        MainButton(tr("Done", "Готово"), press = back)
    } else if (code != null) {
        Text(tr("Open Hegemon on the new device and point it at this code, or type the digits there.", "Откройте Hegemon на новом устройстве и наведите его на этот код или введите там цифры."), style = quiet(15))
        Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(18.dp), Alignment.CenterHorizontally) {
            QR(code.link)
            code.digits?.let { SelectionContainer { Text(it.chunked(3).joinToString(" "), style = code(27), maxLines = 1) } }
            var left by remember { mutableLongStateOf(adding.left) }
            Every(1_000, code) { left = adding.left }
            Text(if (left > 0) tr("Works once, for another ", "Сработает один раз, ещё ") + "%d:%02d".format(left / 60, left % 60) else tr("The code expired", "Код устарел"), style = ui(14, color = Theme.muted).copy(fontFeatureSettings = "tnum"))
        }
        QuietButton(tr("New code", "Новый код")) { adding.make() }
    } else if (error != null) {
        Text(error, style = quiet(15)); QuietButton(tr("Try again", "Попробовать снова")) { adding.make() }
    } else Wait()
}

@Composable private fun QR(text: String) {
    val m = remember(text) { QRCodeWriter().encode(text, BarcodeFormat.QR_CODE, 0, 0, mapOf(EncodeHintType.MARGIN to 0, EncodeHintType.ERROR_CORRECTION to ErrorCorrectionLevel.L)) }
    val label = tr("The code to scan", "Код для сканирования")
    Canvas(Modifier.widthIn(max = 280.dp).fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Color.White).padding(18.dp).aspectRatio(1f).semantics { contentDescription = label }) {
        // Whole pixels: between squares that touch by halves thin lines would show
        val one = (size.width / m.width).toInt().toFloat(); val from = ((size.width - one * m.width) / 2).toInt()
        for (y in 0 until m.height) for (x in 0 until m.width) if (m[x, y]) drawRect(Color.Black, Offset(from + x * one, from + y * one), Size(one, one))
    }
}

// The computer's email

@Composable fun AccountPage(store: Store, back: () -> Unit) = Page(tr("The computer's email", "Почта компьютера"), back) {
    var list by remember { mutableStateOf<DeviceList?>(null) }; var trouble by remember { mutableStateOf<String?>(null) }
    var error by remember { mutableStateOf<String?>(null) }; var busy by remember { mutableStateOf(false) }
    var another by rememberSaveable { mutableStateOf(false) } // signed in or waiting, and asks for another address
    var leaving by rememberSaveable { mutableStateOf(false) }; val mail = rememberTextFieldState(); val touch = LocalHapticFeedback.current
    var counting by remember { mutableStateOf(false) }; var takes by rememberSaveable { mutableIntStateOf(1) }
    var erasing by rememberSaveable { mutableStateOf<String?>(null) } // asks whether to delete it
    var erased by rememberSaveable { mutableStateOf<String?>(null) } // the email that's just been deleted
    suspend fun load() { try { store.devices()?.let { list = it } } catch (e: RelayError) { trouble = e.shown } catch (e: ServerError) { trouble = e.shown } }
    Every(2_500, Unit) { load() }
    // Not the page's own work: it goes through also when the page is left
    fun change(address: String?) { busy = true; error = null; store.act {
        try { account(address); load(); another = false } catch (e: RelayError) { error = e.shown } catch (e: ServerError) { error = e.shown } finally { busy = false }
    } }
    // How many computers it would take is asked before the question
    fun count() { counting = true; error = null; store.act {
        try { val a = freshAccount(); if (a?.mail != null) { takes = a.computers; erasing = a.mail } else load() } // deleted meanwhile from another computer
        catch (e: RelayError) { error = e.shown + "\n\n" + unreachable() } catch (e: ServerError) { error = e.shown } finally { counting = false }
    } }
    fun erase(address: String) { busy = true; error = null; store.act {
        try { eraseAccount(address); load(); erased = address; touch.performHapticFeedback(HapticFeedbackType.Confirm) }
        catch (e: RelayError) { error = e.shown + "\n\n" + unreachable(); load() } catch (e: ServerError) { error = e.shown; load() } finally { busy = false }
    } }

    erased?.let {
        Section(null) { Column(Modifier.padding(16.dp), Arrangement.spacedBy(3.dp)) {
            Text(it, style = ui(17, FontWeight.SemiBold)); Text(tr("Deleted from Hegemon's server", "Удалена с сервера Hegemon"), style = ui(14, color = Theme.green))
        } }
        Text(tr("The chats are where they were, and the devices are still connected. Other computers with this email will notice within an hour; one that's off, once it's on.",
            "Чаты на месте, устройства по-прежнему подключены. Другие компьютеры с этой почтой узнают об этом в течение часа, выключенные после включения."), style = quiet(15))
        return@Page QuietButton(tr("Sign in with an email", "Войти с почтой")) { erased = null }
    }
    val l = list ?: return@Page trouble?.let { Text(it, style = quiet(15)); Text(unreachable(), style = quiet(15)) } ?: Wait()
    val waiting = l.account.waiting.takeIf { !another }; val now = l.account.mail.takeIf { !another }
    if (waiting != null) {
        Text(tr("A letter is on its way to ${waiting.mail}. Open its link on any device, check that the page shows this number, and press “Let it in”.",
            "Письмо отправлено на ${waiting.mail}. Откройте ссылку из него на любом устройстве, проверьте, что на странице это же число, и нажмите «Впустить»."), style = quiet(15))
        Box(Modifier.fillMaxWidth(), Alignment.Center) { Text(waiting.check, style = code(36).copy(letterSpacing = 0.2.em)) }
        Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(10.dp, Alignment.CenterHorizontally), Alignment.CenterVertically) { CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp); Text(tr("Waiting", "Жду"), style = ui(15, color = Theme.muted)) }
        QuietButton(tr("No letter, or another address", "Письма нет или другой адрес")) { mail.setTextAndPlaceCursorAtEnd(waiting.mail); another = true }
    } else if (now != null) {
        Section(null) { Column(Modifier.padding(16.dp), Arrangement.spacedBy(3.dp)) {
            SelectionContainer { Text(now, style = ui(17, FontWeight.SemiBold)) }; Text(tr("${l.computer} is signed in", "Компьютер ${l.computer} вошёл"), style = ui(14, color = Theme.green))
        } }
        QuietButton(tr("Another address", "Другой адрес")) { mail.setTextAndPlaceCursorAtEnd(""); another = true }
        QuietButton(tr("Sign out", "Выйти"), color = Theme.red) { leaving = true }
        if (l.account.erase) QuietButton(if (counting) tr("One moment…", "Секунду…") else tr("Delete the email from the server", "Удалить почту с сервера"), color = Theme.red, enabled = !counting && !busy) { count() }
    } else {
        val typed = mail.text.toString().trim(); val good = !busy && '@' in typed && '.' in typed.substringAfterLast('@')
        Text(tr("The email says whose computer ${l.computer} is. We'll send a letter with a link, which can be opened on any device. Your devices need no email, a code is enough for them.",
            "По почте понятно, чей это компьютер ${l.computer}. Пришлём письмо со ссылкой, её можно открыть на любом устройстве. Устройствам почта не нужна, им хватает кода."), style = quiet(15))
        OutlinedTextField(mail, Modifier.fillMaxWidth(), textStyle = ui(17, color = Theme.text), placeholder = { Text("you@example.com", style = ui(17, color = Theme.faint)) }, lineLimits = TextFieldLineLimits.SingleLine,
            keyboardOptions = KeyboardOptions(KeyboardCapitalization.None, autoCorrectEnabled = false, KeyboardType.Email, ImeAction.Send), onKeyboardAction = { if (good) change(typed) })
        MainButton(if (busy) tr("Sending…", "Отправляю…") else tr("Send the letter", "Отправить письмо"), Modifier.alpha(if (good) 1f else 0.4f), good) { change(typed) }
        if (another) QuietButton(tr("Cancel", "Отмена")) { another = false; error = null }
    }
    error?.let { Text(it, style = ui(14, color = Theme.red)) }
    if (waiting == null) Text(tr("Hegemon's server keeps the email, the computer's name, and the names of its devices with when they were here. ", "Сервер Hegemon хранит почту, имя компьютера, имена его устройств и когда они были на связи. ") +
        tr("It can't see the chats.", "Чатов он не видит."), style = quiet(13))
    if (leaving) Ask(tr("Sign the computer out?", "Выйти на этом компьютере?"), tr("Hegemon's server forgets this computer and the names of its devices. The email itself goes with its last computer. The devices stay connected.", "Сервер Hegemon забудет этот компьютер и имена его устройств. Саму почту забудет с последним её компьютером. Устройства останутся подключены."), tr("Sign out", "Выйти"), true) { yes ->
        leaving = false; if (yes) change(null)
    }
    erasing?.let { m -> Ask(tr("Delete $m?", "Удалить $m?"), whatGoes(takes), tr("Delete", "Удалить"), true) { yes -> erasing = null; if (yes) erase(m) } }
}

private fun whatGoes(n: Int) = (if (n > 1) tr("$n computers are signed in with it, this one among them. All of them will be signed out, and Hegemon's server forgets their names and their devices' names.",
    "С ней вошли компьютеры, вместе с этим их $n. Все они выйдут, а сервер Hegemon забудет их имена и имена их устройств.")
    else tr("Only this computer is signed in with it. Hegemon's server forgets its name and its devices' names.", "С ней вошёл только этот компьютер. Сервер Hegemon забудет его имя и имена его устройств.")) +
    " " + tr("The chats stay, and the devices stay connected.", "Чаты останутся, устройства останутся подключены.")

/** What to do when it's the computer that can't be reached. */
private fun unreachable() = tr("To delete the email from Hegemon's server, turn this computer on and come back here. If it's gone for good, sign in another computer with the same email and delete it there.",
    "Чтобы удалить почту с сервера Hegemon, включите этот компьютер и вернитесь сюда. Если его больше нет, войдите с той же почтой на другом компьютере и удалите её там.")
