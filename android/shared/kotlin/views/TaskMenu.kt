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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.serialization.json.add

// What's done with a task from a list or its page: the menu, the ways it's done in, cancelling, how many go at once (TaskCancel.swift, TaskWays.swift, AtOnce.swift).

/** A switch with its name and, under it, what happens now. It moves at once; the computer's word, half a second later, holds. */
@Composable fun SwitchRow(title: String, on: Boolean, note: String, modifier: Modifier = Modifier, set: (Boolean) -> Job) {
    var asked by remember { mutableStateOf<Pair<Boolean, Job>?>(null) }
    LaunchedEffect(asked) { asked?.let { it.second.join(); delay(1_500); asked = null } }
    val shown = asked?.first ?: on
    Row(modifier.fillMaxWidth().toggleable(shown, role = Role.Switch) { asked = it to set(it) }.heightIn(min = 56.dp).padding(vertical = 6.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) { Text(title, style = ui(15.5, FontWeight.SemiBold)); Text(note, style = quiet(13)) }
        Switch(shown, null, colors = SwitchDefaults.colors(checkedTrackColor = Theme.accent, checkedThumbColor = Theme.ground, uncheckedTrackColor = Theme.surface, uncheckedThumbColor = Theme.muted, uncheckedBorderColor = Theme.faint))
    }
}

/** Asks before a task is cancelled, and for the reason, which may be left out. `say` gets null for a no. */
@Composable fun CancelTask(t: Todo, say: (why: String?) -> Unit) {
    val why = rememberTextFieldState()
    Alert({ say(null) }, { TextButton({ say(why.text.toString().trim()) }) { Text(tr("Cancel the task", "Отменить задачу"), style = ui(15.5, FontWeight.SemiBold, Theme.red)) } },
        no = { TextButton({ say(null) }) { Text(tr("Keep it", "Не отменять"), style = ui(15.5, FontWeight.Medium, Theme.text)) } },
        title = { Text(tr("Cancel the task?", "Отменить задачу?"), style = ui(19, FontWeight.SemiBold)) },
        text = { Column(Modifier.verticalScroll(rememberScrollState()), Arrangement.spacedBy(14.dp)) {
            Text((if (t.status == Stage.Running) tr("${t.agent} stops, with all it's running. ", "${t.agent} остановится вместе со всем, что запустил. ") else tr("It won't be done. ", "Она не будет выполняться. ")) +
                tr("It stays in the list, and you can return it to work.", "Она останется в списке, и её можно будет вернуть в работу."), style = ui(15, color = Theme.muted))
            OutlinedTextField(why, Modifier.fillMaxWidth(), textStyle = ui(16, color = Theme.text), placeholder = { Text(tr("Why (optional)", "Почему (необязательно)"), style = ui(16, color = Theme.faint)) },
                lineLimits = TextFieldLineLimits.MultiLine(1, 4), keyboardOptions = KeyboardOptions(KeyboardCapitalization.Sentences))
        } })
}

/** What can be done with a task: over a list by a long press, on its page behind the dots. `chat` is its project's. `gone`: it was deleted. */
@Composable fun TaskMenu(t: Todo, chat: String, store: Store, onPage: Boolean = false, close: () -> Unit, gone: () -> Unit = {}, undo: (() -> Unit)? = null) {
    val context = LocalShell.current; var asks by rememberSaveable { mutableStateOf("") }
    // Its project's open ones, in their order
    val all = store.list?.tasks?.rows.orEmpty().filter { it.chat == chat && it.done == null }; val here = all.any { it.id == t.id }
    when (asks) {
        "cancel" -> return CancelTask(t) { why -> close(); if (why != null) store.cancelTask(chat, t.id, why) }
        "delete" -> return Ask(tr("Delete the task?", "Удалить задачу?"), t.name, tr("Delete", "Удалить"), true) { yes -> close(); if (yes) { store.deleteTask(chat, t.id); gone() } }
        "ways" -> return Ways(t, chat, all, store, close)
    }
    Menu({ if (asks.isEmpty()) close() }) { leave ->
        if (!onPage && !DESK) Marked(t.name, ui(16, FontWeight.SemiBold).airy(1.25f), Modifier.padding(horizontal = 22.dp).padding(bottom = 8.dp), max = 2)
        if (here && t.canStart) Choice(Glyph.Play, if (!t.readonly && all.any { it.status == Stage.Running && !it.readonly }) tr("Do it next", "Начать следом") else tr("Start now", "Начать сейчас")) { leave { store.startTask(chat, t.id) } }
        if (t.status == Stage.Cancelled) Choice(Glyph.Back, tr("Return to work", "Вернуть в работу")) { leave { store.restoreTask(chat, t.id) } }
        if (here && t.status == Stage.New) {
            if (moved(all, t.id, Move.First) != null) Choice(Glyph.ArrowUp, tr("Put first", "Поставить первой")) { leave { moved(all, t.id, Move.First)?.let { store.orderTasks(chat, it) } } }
            // The panel stays: one step may be few
            if (moved(all, t.id, Move.Up) != null) Choice(Glyph.Up, tr("Move up", "Передвинуть выше")) { moved(all, t.id, Move.Up)?.let { store.orderTasks(chat, it) } }
            if (moved(all, t.id, Move.Down) != null) Choice(Glyph.Down, tr("Move down", "Передвинуть ниже")) { moved(all, t.id, Move.Down)?.let { store.orderTasks(chat, it) } }
            if (ways(t, all, store.auto(chat)).isNotEmpty()) Choice(Glyph.Gear, tr("How to do it", "Как выполнять")) { asks = "ways" }
        }
        if (t.running && t.room != null) t.together(all).let { n -> Choice(Glyph.Stop, if (n > 1) tr("Stop all $n", "Остановить все $n") else tr("Stop", "Остановить")) { leave { store.stopTask(t.room) } } }
        t.key?.let { Choice(Glyph.Copy, tr("Copy number", "Копировать номер")) { leave { context.copy(it) } } }
        if (onPage && t.text.isNotEmpty()) Choice(Glyph.Doc, tr("Copy text", "Копировать текст")) { leave { context.copy(t.text) } }
        if (undo != null && t.canUndo && store.server?.can("undo") == true) Choice(if (t.isUndone) Glyph.Forth else Glyph.Back, undoName(t.isUndone)) { leave(undo) }
        if (here && t.canCancel) Choice(Glyph.Cross, tr("Cancel the task", "Отменить задачу")) { asks = "cancel" }
        if (!t.running && (here || t.done != null)) Choice(Glyph.Trash, tr("Delete", "Удалить"), Theme.red) { asks = "delete" }
    }
}

private fun Store.auto(chat: String) = opened(chat)?.model?.meta?.auto
/** What there is to choose of how one that hasn't begun is done: the switches' names in the call. */
private fun ways(t: Todo, all: List<Todo>, auto: Queue?) = buildList {
    if (t.status != Stage.New) return@buildList
    if (t.follows || all.firstOrNull { it.status != Stage.NeedsYou }?.id != t.id) add("follows")
    if (!t.toMerge) add("readonly")
    // Where several go at once, one that changes files may be told to go by itself
    if (!t.toMerge && !t.readonly && (t.alone || (auto?.together ?: 1) > 1)) add("alone")
}

@Composable private fun Ways(was: Todo, chat: String, all: List<Todo>, store: Store, close: () -> Unit) = Panel(close) {
    val t = all.firstOrNull { it.id == was.id } ?: was
    Column(Modifier.padding(horizontal = 22.dp), Arrangement.spacedBy(10.dp)) {
        Text(tr("How to do it", "Как выполнять"), Modifier.semantics { heading() }, style = ui(22, FontWeight.SemiBold))
        for (w in ways(t, all, store.auto(chat))) when (w) {
            "follows" -> SwitchRow(tr("Continues the previous one", "Продолжает предыдущую"), t.follows, t.continues?.takeIf { t.follows }?.let { tr("After ${it.key}, in the same chat", "После ${it.key}, в том же чате") } ?: tr("Begins after it, in the same chat", "Начнётся после неё, в том же чате")) { store.setTask(chat, t.id, w, it) }
            "readonly" -> SwitchRow(tr("Changes no files", "Не меняет файлы"), t.readonly, if (t.readonly) tr("${t.agent} can't write in the project", "Писать в проект ${t.agent} не может") else tr("Then it needn't wait for its turn", "Тогда ей не нужно ждать очереди")) { store.setTask(chat, t.id, w, it) }
            "alone" -> SwitchRow(tr("Goes alone", "Идёт одна"), t.alone, tr("Others that change files wait meanwhile", "Другие, что меняют файлы, ждут её конца")) { store.setTask(chat, t.id, w, it) }
        }
    }
}

/** How many of the project's tasks go at once: a quiet row, and behind it the choice, what it means and the project's own rules. */
@Composable fun AtOnce(chat: OpenChat, store: Store) {
    val auto = chat.model.meta.auto ?: return; val now = auto.together; var open by rememberSaveable { mutableStateOf(false) }
    val can by produceState<Parallel?>(null, auto.atOnce) { value = store.parallel(chat.id) }
    val serial = (auto.serial ?: can?.why)?.ifEmpty { null }?.let(ServerText::show)
    Column {
        Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { open = true }.heightIn(min = 48.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
            Text(tr("At once", "Сколько сразу"), Modifier.weight(1f), style = ui(15, color = Theme.muted))
            Text("${if (serial == null) now else 1}", style = ui(15, FontWeight.Medium).figures); Sign(Glyph.Right, 11, Theme.faint)
        }
        if (serial == null) auto.fewWords(chat.model.todos.rows)?.let { Marked(it, ui(13.5).airy()) }
    }
    var picked by remember { mutableStateOf<Int?>(null) }; var sending by remember { mutableStateOf<Job?>(null) }; val shown = picked ?: now
    LaunchedEffect(now) { if (sending == null) picked = null }
    if (open) Panel({ open = false }) { Column(Modifier.padding(horizontal = 22.dp), Arrangement.spacedBy(16.dp)) {
        Text(tr("Tasks at once", "Сколько задач сразу"), Modifier.semantics { heading() }, style = ui(22, FontWeight.SemiBold))
        if (serial == null) HowMany(shown, maxOf(can?.most ?: 3, now)) { n ->
            picked = n; sending?.cancel()
            // Sent once the finger has stopped: the numbers on the way start nothing. Goes on if the panel is closed.
            sending = store.act { delay(600); sending = null; if (n == chat.model.meta.auto?.together) picked = null else store.setAtOnce(chat.id, n) { picked = null } }
        }
        Text(serial ?: if (shown == 1) tr("Tasks that change files go one after another, each in a copy of the project.", "Задачи, которые меняют файлы, идут по одной, каждая в своей копии проекта.")
            else tr("Each in a copy of the project, merged one at a time. Those that change no files go beside them.", "Каждая в своей копии проекта, сливаются по очереди. Те, что не меняют файлы, идут рядом."), style = ui(15).airy())
        val rules = chat.model.meta.taskRules
        if (rules.isNotEmpty()) {
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(tr("The project's rules for tasks", "Правила проекта для задач"), Modifier.semantics { heading() }, style = ui(17, FontWeight.SemiBold))
                Text(tr("Every task of this project gets them. To change them, say so in the chat.", "Их получает каждая задача этого проекта. Чтобы поменять, скажите в чате."), style = quiet(14))
            }
            Blocks(rules)
        } else if (serial == null) Text(tr("What they share here and what must go alone, say in the chat.", "Что у них здесь общее и что делать только по одной, скажите в чате."), style = quiet(14))
    } }
}

/** A number between − and +, as wide as the text under it. */
@Composable private fun HowMany(now: Int, most: Int, set: (Int) -> Unit) {
    @Composable fun step(glyph: Glyph, label: String, n: Int) { val can = n in 1..most
        Box(Modifier.size(64.dp, 48.dp).clip(RoundedCornerShape(14.dp)).background(Color.White.copy(alpha = if (can) 0.08f else 0.03f)).clickable(can, role = Role.Button) { set(n) }.semantics { contentDescription = label }, Alignment.Center) { Sign(glyph, 18, if (can) Theme.accent else Theme.faint) } }
    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(Theme.raised).padding(8.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        step(Glyph.Minus, tr("One fewer", "На одну меньше"), now - 1)
        Text("$now", Modifier.weight(1f), style = ui(30, FontWeight.SemiBold).figures, textAlign = TextAlign.Center)
        step(Glyph.Plus, tr("One more", "На одну больше"), now + 1)
    }
}
