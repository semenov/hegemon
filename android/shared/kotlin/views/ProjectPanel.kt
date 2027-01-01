package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.border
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
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/** All about a project, chat or not: what it is, where it is, and what to do with it (ProjectSheet.swift). */
@Composable fun ProjectPanel(name: String, store: Store, close: () -> Unit, go: (Route) -> Unit) {
    val context = LocalShell.current; val p = store.projects?.find { it.name == name }; val chat = p?.chat
    var folder by remember { mutableStateOf<FolderInfo?>(null) }; var describing by remember { mutableStateOf(false) }
    // One window at a time: what asks comes in the panel's place
    var asks by rememberSaveable { mutableStateOf("") }
    LaunchedEffect(name, p?.path) { folder = store.folder(name) }
    val f = folder; val connected = p?.connected != null || f?.connected == true

    if (asks == "rename") return Rename(name, if (connected) tr("Only the name in Lunokod changes. The folder keeps its own and stays where it is.", "Поменяется только имя в Lunokod. Папка останется со своим именем и на своём месте.")
        else if (chat != null) tr("The folder in your projects gets the new name, and the conversation goes on there.", "Папка среди ваших проектов получит новое имя, и разговор продолжится там.")
        else tr("The folder in your projects gets the new name.", "Папка среди ваших проектов получит новое имя."),
        plain = !connected, good = { if (connected) ProjectName.validFree(it) else ProjectName.valid(ProjectName.slug(it)) }) { to ->
        close(); if (to != null) store.renameProject(name, if (connected) to.trim() else ProjectName.slug(to))
    }
    if (asks == "delete") return Ask(if (connected) tr("Remove “$name” from Lunokod?", "Убрать «$name» из Lunokod?") else tr("Delete $name?", "Удалить $name?"), deleteNote(f, chat != null, context),
        if (connected) tr("Remove from the list", "Убрать из списка") else if (f?.exists == true && f.deletable && f.trash == null) tr("Move to Trash", "В Корзину") else tr("Delete", "Удалить"), true) { yes -> close(); if (yes) store.deleteProject(name) }

    Panel({ if (asks.isEmpty()) close() }) { leave -> Column(Modifier.padding(horizontal = 22.dp), Arrangement.spacedBy(18.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(name, Modifier.weight(1f, fill = false), style = ui(22, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (p?.pinned == true) Sign(Glyph.Pin, 13, Theme.faint); if (p?.archived == true) Sign(Glyph.Archive, 13, Theme.faint)
            }
            Text(if (f == null) p?.path ?: " " else folderLine(f, context), style = ui(13, color = Theme.faint))
        }
        // Of one connected with `hegemon add` (FolderTrouble.swift)
        p?.folder?.let { state -> Column(Modifier.fillMaxWidth().border(1.dp, Theme.attention.copy(alpha = 0.5f), RoundedCornerShape(18.dp)).padding(16.dp), Arrangement.spacedBy(8.dp)) {
            val gone = state == "gone"
            Text(if (gone) tr("The folder isn't there", "Папка не найдена") else tr("macOS doesn't let hegemon into the folder", "macOS не пускает hegemon в папку"), style = ui(16, FontWeight.SemiBold))
            Text(if (gone) tr("It was at ${p.path.orEmpty()}. If it was moved, say where to in a terminal on that computer, and the chat and the tasks go on there:", "Она лежала в ${p.path.orEmpty()}. Если её перенесли, скажите в терминале на том компьютере, куда, и чат с задачами продолжатся там:")
                else f?.closed?.let(ServerText::show) ?: tr("Allow it on the computer: System Settings, Privacy & Security, Files and Folders.", "Разрешите это на компьютере: Системные настройки, «Конфиденциальность и безопасность», «Файлы и папки»."), style = quiet(14))
            if (gone) SelectionContainer { Text("hegemon add <${tr("the new place", "новое место")}> --as \"$name\"", style = code(13)) }
        } }
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(p?.about?.ifEmpty { null } ?: tr("No description yet", "Описания пока нет"), style = ui(16, color = if (p?.description.isNullOrEmpty()) Theme.muted else Theme.text))
            Row(Modifier.clip(CircleShape).clickable(!describing, role = Role.Button) { describing = true; store.describe(name).invokeOnCompletion { describing = false } }.heightIn(min = 44.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
                if (describing) CircularProgressIndicator(Modifier.size(13.dp), color = Theme.muted, strokeWidth = 1.5.dp) else Sign(Glyph.Spark, 13, Theme.violet)
                Text(if (describing) tr("Reading the project…", "Читаю проект…") else tr("Describe again", "Описать заново"), style = ui(13.5, FontWeight.Medium, Theme.violet))
            }
        }
        MainButton(if (chat != null) tr("Open the chat", "Открыть чат") else tr("Start a chat", "Начать чат")) { leave { go(chat?.let { Route.Chat(it) } ?: Route.Draft(name)) } }
        Column(Modifier.clip(RoundedCornerShape(18.dp)).background(Theme.raised)) {
            if (store.showsFiles) { Doing(Glyph.Folder, tr("Files", "Файлы"), tr("Its folders, code and what has changed", "Папки, код и что изменилось")) { leave { go(Route.Files(name)) } }; Between(56) }
            if (store.keepsSecrets) { Doing(Glyph.Key, tr("Secrets", "Секреты"), tr("Keys and tokens its agents can use", "Ключи и токены, которыми могут пользоваться агенты")) { leave { go(Route.Secrets(name)) } }; Between(56) }
            val e = p?.let { Entry(store.list?.chats?.rows?.find { c -> c.id == chat }, it) }
            if (e != null) {
                Doing(Glyph.Pin, if (e.pinned) tr("Unpin", "Открепить") else tr("Pin", "Закрепить"), if (e.pinned) tr("Back to Recent only while it's in use", "Останется наверху, только пока в работе") else tr("Stays at the top of Recent", "Всегда наверху списка")) { store.pin(e, !e.pinned) }
                Between(56)
            }
            Doing(Glyph.Pencil, tr("Rename", "Переименовать"), if (connected) tr("Only in Lunokod, not the folder", "Только в Lunokod, не саму папку")
                else if (chat != null) tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится") else tr("Its folder in your projects", "Папку среди ваших проектов")) { asks = "rename" }
            if (e != null) { Between(56); Doing(Glyph.Archive, if (e.archived) tr("Unarchive", "Вернуть из архива") else tr("Archive", "В архив"), null) { store.archive(e, !e.archived); if (!e.archived) leave {} } }
            // What it would take is asked of the computer first
            if (f != null) { Between(56); Doing(if (connected) Glyph.Minus else Glyph.Trash, if (connected) tr("Remove", "Убрать") else tr("Delete", "Удалить"), null) { asks = "delete" } }
        }
    } }
}

@Composable private fun Doing(glyph: Glyph, title: String, note: String?, press: () -> Unit) = Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = press).heightIn(min = 52.dp).padding(horizontal = 16.dp, vertical = 11.dp), Arrangement.spacedBy(18.dp), Alignment.CenterVertically) {
    Sign(glyph, 17, Theme.text); Column(verticalArrangement = Arrangement.spacedBy(2.dp)) { Text(title, style = ui(15.5, FontWeight.SemiBold)); if (note != null) Text(note, style = ui(12.5, color = Theme.muted)) }
}

/** ~/Dev/name · 12 MB · git, 2 uncommitted */
private fun folderLine(f: FolderInfo, context: Shell) = listOfNotNull(f.path, if (f.bytes > 0) context.size(f.bytes) else null,
    if (!f.git) null else "git" + (if (f.changed > 0) tr(", ${f.changed} uncommitted", ", не закоммичено: ${f.changed}") else "") +
        if (f.noRemote) tr(", no copy on a server", ", без копии на сервере") else if (f.unpushed > 0) tr(", ${f.unpushed} unpushed", ", не отправлено: ${f.unpushed}") else "").joinToString(" · ")

/** What deleting does, from what the computer says about the folder: where it goes, how big it is, and what only exists there. */
private fun deleteNote(f: FolderInfo?, chat: Boolean, context: Shell): String {
    val leaves = if (chat) tr("The chat leaves the list.", "Чат уйдёт из списка.") else tr("The project leaves the list.", "Проект уйдёт из списка.")
    if (f == null) return leaves + trc(" Couldn't ask the Mac about its folder, so it stays.", " Узнать у Мака о папке не удалось, поэтому она останется.")
    if (f.connected) return (if (f.exists) tr("The folder ${f.path} stays where it is with everything in it. ", "Папка ${f.path} останется на месте со всем, что в ней есть. ") else tr("The folder ${f.path} isn't there any more. ", "Папки ${f.path} уже нет. ")) +
        if (chat) tr("The project's chat and tasks leave the app.", "Из приложения уйдут чат и задачи проекта.") else leaves
    if (!f.exists) return leaves + tr(" Its folder, ${f.path}, is gone already.", " Его папки ${f.path} уже нет.")
    if (!f.deletable) return leaves + tr(" Its folder, ${f.path}, isn't its own and stays.", " Папка ${f.path} не только его, поэтому останется.")
    val s = f.path + (if (f.bytes > 0) " (" + context.size(f.bytes) + ")" else "") + when {
        f.trash != null -> tr(" moves to ${f.trash} on that computer, and stays there until somebody deletes it. ", " переедет в ${f.trash} на том же компьютере и останется там, пока её не удалят. ")
        Computer.linux -> tr(" goes to the computer's Trash, from where it can be restored until the Trash is emptied. ", " отправится в Корзину компьютера: пока её не очистили, папку можно вернуть. ")
        chat -> tr(" goes to the Mac's Trash. Until the Trash is emptied, all of it can be brought back: Settings, “Deleted chats”. ", " отправится в Корзину Мака. Пока её не очистили, всё можно вернуть: «Настройки», «Удалённые чаты». ")
        else -> tr(" goes to the Mac's Trash, where Put Back restores it until the Trash is emptied. ", " отправится в Корзину Мака: пока её не очистили, папку вернёт «Возвратить на место». ")
    } + leaves
    val lost = ArrayList<String>()
    if (f.changed > 0) lost += tr(if (f.changed == 1) "1 uncommitted change" else "${f.changed} uncommitted changes", many(f.changed, "незакоммиченное изменение", "незакоммиченных изменения", "незакоммиченных изменений"))
    if (f.noRemote) lost += tr("no copy on a server, its whole history is only here", "нет копии на сервере, вся история только здесь")
    else if (f.unpushed > 0) lost += tr(if (f.unpushed == 1) "1 commit not pushed anywhere" else "${f.unpushed} commits not pushed anywhere", many(f.unpushed, "коммит", "коммита", "коммитов") + ", которых больше нигде нет")
    for (r in f.repos) {
        val only = listOfNotNull(if (r.changed > 0) tr("${r.changed} uncommitted", "не закоммичено ${r.changed}") else null,
            if (r.unpushed > 0) tr(if (r.unpushed == 1) "1 commit on no server" else "${r.unpushed} commits on no server", "нет на сервере: " + many(r.unpushed, "коммит", "коммита", "коммитов")) else null)
        if (only.isNotEmpty()) lost += tr("in ${r.name} ", "в ${r.name} ") + only.joinToString(tr(" and ", " и "))
    }
    val all = lost.joinToString()
    return if (lost.isEmpty()) s else s + "\n\n" + tr("The git repo has $all.", "В репозитории git: $all.")
}

/** The computers this device is tied to, from the badge over the list; there's one only with two or more. */
@Composable fun ComputersMenu(computers: Computers, close: () -> Unit, add: () -> Unit) {
    val here = computers.current ?: return
    DisposableEffect(Unit) { computers.watch(true); onDispose { computers.watch(false) } }
    Panel(close) { leave ->
        for (c in computers.all) {
            val store = computers.store(c); val current = store === here; val (words, color) = says(store, current)
            Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { leave { computers.show(c.id) } }.heightIn(min = 66.dp).padding(horizontal = 20.dp, vertical = 10.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
                ConnectionDot(when { current -> store.connection; !store.asked -> Connection.Connecting; store.attention == null -> Connection.Offline(Trouble.Computer); else -> Connection.Online })
                Column(Modifier.weight(1f)) { Text(c.name, style = ui(16.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.MiddleEllipsis); Text(words, style = ui(13.5, color = color)) }
                if (current) Sign(Glyph.Check, 16, Theme.accent)
            }
            Between(44)
        }
        Box(Modifier.fillMaxWidth()) { Choice(Glyph.Plus, tr("Add a computer", "Добавить компьютер")) { leave(add) } }
    }
}

private fun says(store: Store, current: Boolean): Pair<String, androidx.compose.ui.graphics.Color> {
    if (if (current) store.connection == Connection.Connecting else !store.asked) return tr("Connecting", "Подключение") to Theme.muted
    val a = (if (current) store.list?.attention.takeIf { store.connection == Connection.Online } else store.attention) ?: return tr("Offline", "Не в сети") to Theme.muted
    return when {
        a.waiting > 0 -> tr("Waiting for you: ${a.waiting}", "Ждут вас: ${a.waiting}") to Theme.attention
        a.unread > 0 -> tr("New answers: ${a.unread}", "Новых ответов: ${a.unread}") to Theme.accent
        a.working > 0 -> tr("Working: ${a.working}", "Работают: ${a.working}") to Theme.muted
        else -> tr("Connected", "На связи") to Theme.muted
    }
}
