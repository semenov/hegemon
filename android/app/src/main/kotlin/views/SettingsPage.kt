package ai.semenov.hegemon

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import java.io.IOException

/** The settings: only what differs between people and can't be found out (SettingsSheet.swift; docs/settings.md, Settings). */
@Composable fun SettingsPage(store: Store, back: () -> Unit, go: (Route) -> Unit, forget: () -> Unit) = Page(tr("Settings", "Настройки"), back) {
    var gone by remember { mutableIntStateOf(0) }
    Every(30_000, store.connection == Connection.Online) { if (store.server?.can("deleted") == true) try { gone = store.deletedChats().size } catch (_: IOException) {} }
    var forgetting by rememberSaveable { mutableStateOf(false) }; var tied by remember { mutableStateOf<DeviceList?>(null) }
    // Anew each time the page is come back to
    Every(30_000, store.connection == Connection.Online) { try { store.devices()?.let { tied = it } } catch (_: RelayError) {} catch (_: ServerError) {} }
    val name = store.computer.name; val s = store.server

    Section(tr("App", "Приложение")) {
        LanguageRow()
        Between(); Opens(tr("Dictation", "Диктовка"), store.speech.name(store)) { go(Route.Speech) }
        Between(); Opens(tr("Data for agents", "Данные для агентов"), Engine.entries.filter(store.consent::has).joinToString { it.title }) { go(Route.Consent) }
        Between(); Says(tr("Version", "Версия"), AppVersion.number)
        if (s?.wantsNewerApp == true) { Between(); Told(Update.appTitle, tr("The computer has a newer Hegemon, and this app doesn't show all it can do. ", "На компьютере Hegemon новее, и это приложение показывает не всё, что он умеет. ") + Update.appHow) { UpdateHere(store) } }
        else s?.newerApp?.let { Between(); Told(tr("Version $it is out", "Вышла версия $it"), Update.appHow) { UpdateHere(store) } }
    }
    Section(trc("Mac", "Мак")) {
        val online = store.connection == Connection.Online
        Says(name, if (online) tr("Connected", "На связи") else if (store.connection == Connection.Connecting) tr("Connecting", "Подключение") else tr("Offline", "Не в сети"), if (online) Theme.green else Theme.muted)
        (store.connection as? Connection.Offline)?.trouble?.let { t -> Between(); Told(t.title(name), t.advice) { if (t == Trouble.Removed) MainButton(tr("Connect again", "Подключить заново")) { go(Route.Pair(again = true)) }; if (t == Trouble.OldApp) UpdateHere(store) } }
        Between(); WayRow(store, Modifier.padding(horizontal = 16.dp, vertical = 11.dp))
        if (s != null) {
            Between(); Says(tr("Hegemon's version", "Версия Hegemon"), s.version?.ifEmpty { null } ?: tr("From the sources", "Из исходников"))
            if (s.old) { Between(); Update.computerHow(s).let { (how, command) ->
                Told(Update.computerTitle, tr("The Hegemon there is older than this app, and some things don't work.", "Hegemon там старее этого приложения, и кое-что не работает.") + " " + how) { command?.let { Command(it) } }
            } }
        }
        val ready = store.list?.agents?.filter { it.ready }?.map { it.engine.title }
        Between(); Opens(tr("Agents and usage", "Агенты и расход"), if (ready == null) "" else if (ready.isEmpty()) tr("None connected", "Не подключены") else if (ready.size < 3) ready.joinToString() else tr("${ready.size} connected", "Подключено: ${ready.size}")) { go(Route.Usage) }
        Between(); Opens(tr("Devices", "Устройства"), tied?.let { "${it.devices.size}" }.orEmpty()) { go(Route.Devices) }
        Between(); Opens(tr("Email", "Почта"), tied?.let { it.account.mail ?: tr("Not signed in", "Не указана") }.orEmpty()) { go(Route.Account) }
        if (gone > 0) { Between(); Opens(tr("Deleted chats", "Удалённые чаты"), "$gone") { go(Route.Deleted) } }
        Between(); Opens(trc("Forget this Mac", "Забыть этот Мак"), null, Theme.red) { forgetting = true }
    }
    store.list?.settings?.let { Section(tr("New chats", "Новые чаты")) { NewChats(store, it) } }
    Section(tr("Another computer", "Другой компьютер")) { Opens(tr("Add a computer", "Добавить компьютер"), "") { go(Route.Pair()) } }

    if (forgetting) Ask(trc("Forget this Mac?", "Забыть этот Мак?"),
        tr("The chats stay on the computer. To see them here again, connect with a new code: from another device, or from “~/.local/bin/hegemon pair” on the computer.",
            "Чаты останутся на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду: с другого устройства или командой «~/.local/bin/hegemon pair» на компьютере."),
        tr("Forget", "Забыть"), true) { yes -> forgetting = false; if (yes) forget() }
}

/** The agent and the model of new chats, one choice: every model belongs to an agent. */
@Composable private fun NewChats(store: Store, s: ServerSettings) {
    var choosing by rememberSaveable { mutableStateOf(false) }; val start = store.list?.start; val models = store.models
    // Nothing chosen: what the computer takes then, Claude where there is one
    val model = s.model.ifEmpty { start?.model.orEmpty() }; val engine = Engine.running(model); val pick = ModelPick(model, (if (s.model.isEmpty()) s.effort?.ifEmpty { null } ?: start?.effort else s.effort).orEmpty())
    val name = (if (model.isEmpty()) tr("Default", "По умолчанию") + (models.of("")?.note?.let { tr(", now $it", ", сейчас $it") } ?: "") else models.label(model)) + (models.level(pick)?.let { " · " + ModelInfo.effortName(it) } ?: "")
    Column(Modifier.fillMaxWidth().clickable(role = Role.Button) { choosing = true }.padding(horizontal = 16.dp, vertical = 12.dp), Arrangement.spacedBy(3.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(tr("Agent and model", "Агент и модель"), Modifier.weight(1f), style = ui(15.5, FontWeight.SemiBold))
            Text(engine.title, style = ui(14.5, FontWeight.Medium, Theme.accent)); Sign(Glyph.Right, 11, Theme.accent)
        }
        Text(name, style = ui(14.5, FontWeight.Medium))
        start?.why?.let { why -> Text(ServerText.show(why) + "." + if (start.model == model) "" else tr(" New chats start on ", " Новые чаты пока начинаются на ") + (if (Engine.running(start.model) == engine) models.label(start.model) else Engine.running(start.model).title) + ".", style = ui(13, color = Theme.attention).airy()) }
        Text(tr("Every new project starts with it, also one made from another chat. Each chat's own is by its message box, and its tasks go on that one.", "С ней начинается каждый новый проект, и созданный из другого чата тоже. У каждого чата своя, рядом с полем ввода, на ней идут и его задачи."), style = quiet(13))
        if (engine == Engine.Antigravity) Text(Engine.googleKeeps, style = quiet(13))
    }
    if (choosing) ModelPanel(store, pick, false, { null }, { choosing = false }) { store.setStart(it) }
}

@Composable private fun LanguageRow() {
    val context = LocalContext.current; var choosing by rememberSaveable { mutableStateOf(false) }
    val device = if (LocalConfiguration.current.smallestScreenWidthDp >= 600) tr("tablet", "планшете") else tr("phone", "телефоне")
    val system = when (val l = Language.system) { Tongue.Russian -> tr("Russian", "русский"); Tongue.English -> tr("English", "английский"); else -> l.label }
    val asSystem = tr("As on this $device, now $system.", "Как на этом $device, сейчас $system.")
    fun name(c: Tongue?) = c?.label ?: tr("System", "Как в системе")
    Column(Modifier.fillMaxWidth().clickable(role = Role.Button) { choosing = true }.padding(horizontal = 16.dp, vertical = 12.dp), Arrangement.spacedBy(3.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(tr("Language", "Язык"), Modifier.weight(1f), style = ui(15.5, FontWeight.SemiBold))
            Text(name(Language.choice), style = ui(14.5, FontWeight.Medium, Theme.accent)); Sign(Glyph.UpDown, 12, Theme.accent)
        }
        Text(if (Language.choice == null) asSystem else tr("On this device only. The agents answer in the language you write in.", "Только на этом устройстве. Агенты отвечают на языке, на котором пишете вы."), style = quiet(13))
    }
    if (choosing) Panel({ choosing = false }) { leave ->
        Text(tr("Language", "Язык"), Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(19, FontWeight.SemiBold))
        // The system's own is there as "System"; picked in the settings of Android, any other is shown too.
        for (c in listOf(null, Tongue.English, Tongue.Russian, Language.choice).distinct()) Choice(if (c == Language.choice) Glyph.Check else Glyph.Circle, name(c), if (c == Language.choice) Theme.accent else Theme.text, asSystem.takeIf { c == null }) { leave { Language.pick(context, c) } }
    }
}

// Rows

private val row = Modifier.fillMaxWidth().heightIn(min = 50.dp).padding(horizontal = 16.dp, vertical = 10.dp)

@Composable private fun Says(title: String, value: String, color: Color = Theme.muted) = Row(row, Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
    Text(title, Modifier.weight(1f), style = ui(15.5, FontWeight.SemiBold), maxLines = 2, overflow = TextOverflow.Ellipsis); Text(value, style = ui(14, color = color), textAlign = TextAlign.End)
}

/** A way to another page, with how things are there; `now` null: it does something at once. */
@Composable private fun Opens(title: String, now: String?, color: Color = Theme.text, open: () -> Unit) = Row(Modifier.clickable(role = Role.Button, onClick = open).then(row), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
    Text(title, style = ui(15.5, FontWeight.SemiBold, color))
    if (now == null) return@Row
    Box(Modifier.weight(1f), Alignment.CenterEnd) { Text(now, style = ui(14, color = Theme.muted), maxLines = 1, overflow = TextOverflow.MiddleEllipsis) }
    Sign(Glyph.Right, 12, Theme.faint)
}

@Composable private fun Told(title: String, text: String, more: @Composable () -> Unit = {}) = Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(6.dp)) {
    Text(title, style = ui(15.5, FontWeight.SemiBold)); Text(text, style = quiet(14)); more()
}
