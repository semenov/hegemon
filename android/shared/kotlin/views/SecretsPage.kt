package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.selection.DisableSelection
import androidx.compose.material3.OutlinedSecureTextField
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import java.io.IOException
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * The secrets on the computer: of this project and for all of them; from the settings, for all and then by project. A tap shows a value, once the owner has
 * shown they're here (SecretsSheet.swift, docs/android-secrets.md).
 */
@Composable fun SecretsPage(store: Store, project: String?, back: () -> Unit) = Page(tr("Secrets", "Секреты"), back) {
    val shell = LocalShell.current; val scope = rememberCoroutineScope(); val topic = project?.startsWith("topic/") == true
    var rows by remember { mutableStateOf<List<SecretRow>?>(null) }; var failed by remember { mutableStateOf<String?>(null) }; var error by remember { mutableStateOf<String?>(null) }
    /* The one that's open, and what's in it. */ var shown by remember { mutableStateOf<Pair<String, String>?>(null) }
    var busy by remember { mutableStateOf<String?>(null) }; var copied by remember { mutableStateOf<String?>(null) }
    var adding by remember { mutableStateOf(false) }; var more by remember { mutableStateOf<SecretRow?>(null) }; var moving by remember { mutableStateOf<SecretRow?>(null) }
    var naming by remember { mutableStateOf<SecretRow?>(null) }; var deleting by remember { mutableStateOf<SecretRow?>(null) }
    val lock = rememberLock { shown = null }
    suspend fun load() { try { rows = store.secrets(); failed = null } catch (e: IOException) { if (rows == null) failed = e.shown } }
    /* Its value, once the owner has shown they're here. */
    fun value(s: SecretRow, then: suspend (String) -> Unit) {
        if (busy != null) return
        busy = s.id
        scope.launch { try { val open = shown?.takeIf { it.first == s.id }; if (open != null) then(open.second) else if (lock.opens()) then(store.secretValue(s.id)) } catch (e: IOException) { error = e.shown } finally { busy = null } }
    }
    fun show(s: SecretRow) = value(s) { if (lock.isBefore()) shown = s.id to it }
    fun copy(s: SecretRow) = value(s) { shell.copySecret(it); copied = s.id }
    fun change(does: suspend Store.() -> Unit) { scope.launch { try { store.does() } catch (e: IOException) { error = e.shown }; load() } }

    Every(30_000, store.connection == Connection.Online) { load() }
    LaunchedEffect(copied) { if (copied != null) { delay(COPIED); copied = null } }
    Unseen(shown != null)

    val mac = store.computer.name
    Text(tr("Agents use them by name and don't see what's in them. They're kept on $mac.", "Агенты пользуются ими по названию и не видят, что внутри. Хранятся они на $mac."), Modifier.padding(horizontal = 4.dp), style = quiet(15))
    val all = rows
    if (all == null) Box(Modifier.fillMaxWidth().padding(top = 24.dp), Alignment.Center) { failed?.let { Text(it, style = quiet(15)) } ?: Waiting() }
    else {
        for (g in SecretGroup.of(all, project)) key(g.title) { Section(g.title) {
            if (g.rows.isEmpty()) Box(Modifier.heightIn(min = 50.dp).padding(horizontal = 16.dp), Alignment.CenterStart) { Text(tr("None yet", "Пока нет"), style = ui(15, color = Theme.muted)) }
            g.rows.forEachIndexed { i, s -> key(s.id) {
                if (i > 0) Between(56)
                Secret(s, shown?.takeIf { it.first == s.id }?.second, busy == s.id, copied == s.id, { if (shown?.first == s.id) shown = null else show(s) }, { copy(s) }) { more = s }
            } }
        } }
        MainButton(tr("Add a secret", "Добавить секрет")) { adding = true }
    }

    more?.let { s -> Menu({ more = null }) { leave ->
        if (!DESK) Text(s.name ?: tr("No name yet", "Пока без названия"), Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = if (s.name != null) code(16, FontWeight.Medium) else ui(19, FontWeight.SemiBold), maxLines = 2, overflow = TextOverflow.Ellipsis)
        if (shown?.first != s.id) Choice(Glyph.Eye, tr("Show", "Показать")) { leave { show(s) } }
        Choice(Glyph.Copy, tr("Copy", "Копировать")) { leave { copy(s) } }
        Choice(Glyph.Pencil, tr("Rename", "Переименовать")) { leave { naming = s } }
        if (!s.shared) Choice(Glyph.Stack, tr("For all projects", "Для всех проектов")) { leave { change { changeSecret(s.id, project = "") } } }
        else if (project != null) Choice(Glyph.Folder, if (topic) tr("Only for this topic", "Только для этой темы") else tr("Only for this project", "Только для этого проекта")) { leave { change { changeSecret(s.id, project = project) } } }
        else if (store.projects.orEmpty().any { !it.archived }) Choice(Glyph.Folder, tr("Only for one project", "Только для одного проекта")) { leave { moving = s } }
        Choice(Glyph.Trash, tr("Delete", "Удалить"), Theme.red) { leave { deleting = s } }
    } }
    moving?.let { s -> Menu({ moving = null }) { leave ->
        if (!DESK) Text(tr("Only for one project", "Только для одного проекта"), Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(19, FontWeight.SemiBold))
        for (p in store.projects.orEmpty().filter { !it.archived }) Choice(Glyph.Folder, p.name) { leave { change { changeSecret(s.id, project = p.name) } } }
    } }
    naming?.let { s -> Rename(s.name.orEmpty(), if (s.name == null) null else tr("Scripts that use the old name won't find it any more.", "Скрипты, где стоит прежнее название, перестанут его находить."), plain = true, good = { SecretName.of(it).isNotEmpty() }) { to ->
        naming = null; if (to != null) change { changeSecret(s.id, name = SecretName.of(to)) }
    } }
    deleting?.let { s -> val name = s.name ?: tr("the secret", "секрет"); Ask(tr("Delete $name?", "Удалить $name?"), if (s.shared) tr("Agents in all projects will lose it. It can't be brought back.", "Агенты потеряют его во всех проектах. Вернуть его нельзя.")
        else tr("The project's agents will lose it. It can't be brought back.", "Агенты проекта его потеряют. Вернуть его нельзя."), tr("Delete", "Удалить"), true) { yes -> deleting = null; if (yes) { if (shown?.first == s.id) shown = null; change { deleteSecret(s.id) } } } }
    if (adding) NewSecret(store, project, { adding = false }) { scope.launch { load() } }
    error?.let { Said(tr("It didn't work", "Не получилось"), it) { error = null } }
}

@Composable private fun Secret(s: SecretRow, value: String?, busy: Boolean, copied: Boolean, press: () -> Unit, copy: () -> Unit, more: () -> Unit) = Column {
    Row(Modifier.fillMaxWidth().clickable(onClickLabel = if (value != null) tr("Hide", "Скрыть") else tr("Show", "Показать"), role = Role.Button, onClick = press).padding(start = 16.dp, end = 4.dp, top = 6.dp, bottom = 6.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        Box(Modifier.size(28.dp), Alignment.Center) { Sign(Glyph.Key, 16, Theme.accent) }
        Column(Modifier.weight(1f).heightIn(min = 48.dp), Arrangement.spacedBy(2.dp, Alignment.CenterVertically)) {
            if (s.name != null) Text(s.name, style = code(13.5), maxLines = 2, overflow = TextOverflow.Ellipsis) else Text(tr("No name yet", "Пока без названия"), style = ui(15.5, FontWeight.SemiBold))
            Text(if (copied) tr("Copied for a minute", "Скопирован на минуту") else s.added, style = ui(13, color = if (copied) Theme.green else Theme.muted))
        }
        if (busy) Waiting()
        (s.name ?: s.id).let { IconPress(Glyph.Dots, tr("More for $it", "Ещё для $it"), size = 18, press = more) }
    }
    if (value != null) Column(Modifier.padding(start = 16.dp, end = 16.dp, bottom = 8.dp), Arrangement.spacedBy(4.dp)) {
        DisableSelection { Text(value, Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Theme.codeBg).padding(12.dp), style = code(13, color = Theme.codeText), maxLines = 12, overflow = TextOverflow.Ellipsis) }
        Row(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = copy).heightIn(min = 44.dp).padding(end = 14.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
            Sign(Glyph.Copy, 13, Theme.accent); Text(tr("Copy", "Копировать"), style = ui(14.5, FontWeight.Medium, Theme.accent))
        }
    }
}

/** A new one, without a message: with a name, since there's nobody to give it one. Not kept through a turn of the phone: it would be written down. */
@Composable private fun NewSecret(store: Store, project: String?, close: () -> Unit, added: () -> Unit) {
    val value = remember { TextFieldState() }; val name = remember { TextFieldState() }; val first = remember { FocusRequester() }; val second = remember { FocusRequester() }
    val shell = LocalShell.current; val scope = rememberCoroutineScope()
    var shared by remember { mutableStateOf(false) }; var busy by remember { mutableStateOf(false) }; var error by remember { mutableStateOf<String?>(null) }
    Panel({ if (!busy) close() }) { leave ->
        val typed = value.text.toString().trim(); val called = SecretName.of(name.text.toString()); val ready = typed.isNotEmpty() && called.isNotEmpty() && !busy
        fun add() {
            if (!ready) return
            busy = true; error = null
            scope.launch { try { store.addSecret(typed, called, if (shared) "" else project.orEmpty()); added(); busy = false; leave {} } catch (e: IOException) { error = e.shown } finally { busy = false } }
        }
        LaunchedEffect(Unit) { first.requestFocus() }
        Column(Modifier.padding(horizontal = 22.dp, vertical = 8.dp), Arrangement.spacedBy(14.dp)) {
            Text(tr("New secret", "Новый секрет"), style = ui(19, FontWeight.SemiBold))
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                OutlinedSecureTextField(value, Modifier.weight(1f).focusRequester(first), textStyle = ui(16, color = Theme.text), placeholder = { Text(tr("Token, key or password", "Токен, ключ или пароль"), style = ui(16, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis) },
                    keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, keyboardType = KeyboardType.Password, imeAction = ImeAction.Next), onKeyboardAction = { second.requestFocus() })
                Box(Modifier.clip(CircleShape).background(Theme.raised).clickable(role = Role.Button) { shell.pasted()?.trim()?.ifEmpty { null }?.let { s -> value.edit { replace(0, length, s) }; second.requestFocus() } }.heightIn(min = 48.dp).padding(horizontal = 16.dp), Alignment.Center) {
                    Text(tr("Paste", "Вставить"), style = ui(15, FontWeight.Medium, Theme.violet))
                }
            }
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                OutlinedTextField(name, Modifier.fillMaxWidth().focusRequester(second), textStyle = ui(16, color = Theme.text), lineLimits = TextFieldLineLimits.SingleLine, placeholder = { Text(tr("What it is: Telegram bot token", "Что это: токен бота Телеграма"), style = ui(16, color = Theme.faint), maxLines = 1, overflow = TextOverflow.Ellipsis) },
                    keyboardOptions = KeyboardOptions(KeyboardCapitalization.None, autoCorrectEnabled = false, imeAction = ImeAction.Done), onKeyboardAction = { add() })
                if (called.isNotEmpty()) Text(tr("Agents will know it as $called", "Агенты будут знать его как $called"), Modifier.padding(start = 4.dp), style = quiet(13))
            }
            if (project != null) SharedSwitch(shared, !busy) { shared = it }
            error?.let { Text(it, style = ui(14, color = Theme.attention).airy()) }
            MainButton(tr("Add", "Добавить"), Modifier, ready) { add() }
        }
    }
}
