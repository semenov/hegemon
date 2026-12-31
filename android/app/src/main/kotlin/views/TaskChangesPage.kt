package ai.semenov.hegemon

import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

// What a task changed (docs/files.md, TaskChangesPage.swift): a row on its page, the list of files, a file with the lines put in and taken out; and undoing it
// (TaskUndo.swift). Only to look at.

fun files(n: Int) = tr(if (n == 1) "1 file" else "$n files", many(n, "файл", "файла", "файлов"))

/** Lines put in and taken out, as git's own colors have them. */
@Composable fun LineCounts(add: Int, del: Int, size: Number = 12) {
    if (add + del == 0) return
    val words = tr("$add lines added, $del taken out", "Добавлено строк: $add, убрано: $del")
    Row(Modifier.clearAndSetSemantics { contentDescription = words }, Arrangement.spacedBy(6.dp)) {
        if (add > 0) Text("+$add", style = code(size, color = FileState.Added.color), maxLines = 1, softWrap = false)
        if (del > 0) Text("\u2212$del", style = code(size, color = FileState.Deleted.color), maxLines = 1, softWrap = false)
    }
}

/** On the task's page, under the way into its chat. */
@Composable fun ChangesRow(c: TaskChanges, commits: Int, open: () -> Unit) = Row(Modifier.pageCard(open), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
    Tile(Glyph.PlusMinus, Theme.violet)
    Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
        Text(tr("What changed", "Что изменилось"), style = ui(15.5, FontWeight.SemiBold))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            // The commits are known at once, so the row doesn't move what's under it
            Text(if (c.parts == null) tr(if (commits == 1) "1 commit" else "$commits commits", many(commits, "коммит", "коммита", "коммитов")) else files(c.count), style = ui(13, color = Theme.muted), maxLines = 1)
            LineCounts(c.add, c.del)
        }
    }
    Sign(Glyph.Right, 11, Theme.faint)
}

/** What its work on a branch is called. */
val Todo.branchWord get() = if (status == Stage.Done || status == Stage.Cancelled) tr("Not merged", "Не слито") else if (toMerge) tr("To be merged", "Ждут слияния") else tr("Unfinished", "Не закончено")

@Composable fun TaskChangesPage(store: Store, r: Route.TaskChanges, back: () -> Unit, go: (Route) -> Unit) {
    val own = store.fetched.task(r.chat, r.id); val c = own.changes; val t = watched(store, r.chat).model.task(r.id) ?: own.found
    LaunchedEffect(c, store.connection) { if (c.parts == null || c.problem != null) c.load() }
    WideList(tr("What changed", "Что изменилось"), back) {
        val parts = c.parts ?: return@WideList c.problem?.let { said(it) } ?: nothing(null, null, true)
        item(" count") { Row(Modifier.padding(horizontal = 16.dp).padding(bottom = 6.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) { Text(files(c.count), style = ui(14.5, FontWeight.Medium, Theme.muted)); LineCounts(c.add, c.del, 13) } }
        var at = 0
        parts.forEachIndexed { i, p ->
            val from = at; at += p.files.size
            if (p.files.isEmpty() && p.gone == 0) return@forEachIndexed
            if (parts.size > 1 || p.repo != null || p.branch != null) item(" part $i") { Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 4.dp), Arrangement.spacedBy(4.dp)) {
                if (parts.size > 1 || p.repo != null) Text(p.repo ?: tr("The project itself", "Сам проект"), style = ui(14, FontWeight.SemiBold, Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
                if (p.branch != null) Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) { Box(Modifier.weight(1f, false)) { Branch(RepoState(branch = p.branch)) }; if (t != null) Text(t.branchWord, style = ui(13, color = Theme.muted), maxLines = 1) }
            } }
            itemsIndexed(p.files, { _, f -> "$i ${f.path}" }) { j, f -> PathRow(f.path, state = f.state, secret = f.secret, beside = { LineCounts(f.add, f.del) }) { go(Route.Change(r.chat, r.id, from + j)) } }
            if (p.more > 0) said(tr("And ${p.more} more, not shown", "И ещё ${p.more}, здесь не показаны"), "more $i")
            if (p.gone > 0) said(tr(if (p.gone == 1) "Git no longer has 1 commit of this task: what was in it isn't shown." else "Git no longer has ${p.gone} commits of this task: what was in them isn't shown.", "В git больше нет ${many(p.gone, "коммита", "коммитов", "коммитов")} этой задачи: что в них было, не показано."), "gone $i")
            if (p.cut) said(tr("The task has very many commits: only the last ones are counted.", "У задачи очень много коммитов: учтены только последние."), "cut $i")
        }
    }
}

/** One file of the task's, and from it to the next: a result is looked through without going back to the list each time. */
@Composable fun ChangePage(store: Store, r: Route.Change, back: () -> Unit) {
    val c = store.fetched.task(r.chat, r.id).changes; var at by rememberSaveable { mutableIntStateOf(r.at) }; val all = c.all
    LaunchedEffect(c, store.connection) { if (c.parts == null) c.load() }
    val here = all.getOrNull(at)
    @Composable fun Step(glyph: Glyph, name: String, to: Int) = Box(Modifier.size(48.dp).clip(CircleShape).clickable(to in all.indices, role = Role.Button) { at = to }.semantics { contentDescription = name }, Alignment.Center) { Sign(glyph, 18, if (to in all.indices) Theme.text else Theme.faint) }
    Frame(splitPath(here?.second?.path.orEmpty()).second, back, { if (all.size > 1) { Step(Glyph.Up, tr("The file before", "Предыдущий файл"), at - 1); Step(Glyph.Down, tr("The next file", "Следующий файл"), at + 1) } }) {
        if (here == null) Box(Modifier.weight(1f), Alignment.Center) { c.problem?.let { Text(it, Modifier.padding(32.dp), style = quiet(15)) } ?: Waiting() }
        else Box(Modifier.weight(1f).fillMaxWidth()) {
            val t = watched(store, r.chat).model.task(r.id) ?: store.fetched.task(r.chat, r.id).found; val about = store.fetched.remark(r.chat, r.id)
            @Composable fun Body(room: Dp, write: ((Quote) -> Unit)?) = Column(Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally) { key(at) { ChangeView(remember(here) { OpenedChange(c, here.first, here.second) }, tr("${at + 1} of ${all.size}", "${at + 1} из ${all.size}"), store, room, write) } }
            if (t == null || t.status == Stage.Cancelled) Body(0.dp, null)
            else WritesAbout(about.field, tr("Write a comment", "Написать комментарий"), about.sent, tr("The task has it", "Передано в задачу"), about::say, about.sending) { Body(it, about.field::quote) }
        }
    }
}

@Composable private fun ColumnScope.ChangeView(o: OpenedChange, place: String, store: Store, room: Dp, write: ((Quote) -> Unit)?) {
    val f = o.file; val c = o.change; val context = LocalContext.current
    LaunchedEffect(o) { o.load() }
    val later = tr("Later, after other work on this file", "Позже, после чужих изменений в этом файле")
    val sheet by produceState<CodeSheet?>(null, o.text, later) { if (o.text.isNotEmpty()) { val raw = o.text; value = withContext(Dispatchers.Default) { Diff.sheet(raw, Syntax.forPath(f.path), later) } } }
    Row(Modifier.wide().padding(start = 16.dp, end = 16.dp, bottom = 9.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Text(listOfNotNull(o.part.repo, splitPath(f.path).first.ifEmpty { null }).joinToString("/").ifEmpty { f.path }, Modifier.weight(1f), style = code(11.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
        Text(place, style = ui(12.5, color = Theme.faint).figures, maxLines = 1); LineCounts(f.add, f.del); StateWord(f.state)
    }
    Between(0)
    val runs = c?.runs?.let { if (it) tr("It may be run as a program now", "Теперь его можно запускать как программу") else tr("It may no longer be run as a program", "Его больше нельзя запускать как программу") }
    val sizes = listOfNotNull(if (f.state == FileState.Added) null else c?.was ?: 0, if (f.state == FileState.Deleted) null else c?.size ?: 0).joinToString(" → ") { FileIcon.size(context, it) }
    val notText = tr("It isn't text: $sizes", "Это не текст: $sizes")
    Box(Modifier.weight(1f).fillMaxWidth(), Alignment.Center) { when (c?.kind) {
        null -> o.problem?.let { Note(it) } ?: Waiting()
        "text" -> if (o.text.isEmpty()) Note(runs ?: tr("The file is empty", "Файл пустой")) else sheet?.let { s -> Column(Modifier.widthIn(max = 1100.dp)) {
            if (runs != null) Text(runs, Modifier.padding(horizontal = 16.dp, vertical = 8.dp), style = quiet(13.5))
            CodeView(s, more = if (o.next == null) null else ({ store.quietly { o.loadNext() } }), room = room, write = write?.let { w -> { a, b -> s.quote(listOfNotNull(o.part.repo, f.path).joinToString("/"), a, b)?.let(w) } })
        } } ?: Waiting()
        "picture" -> Sides(o, notText)
        "secret" -> Alone(Glyph.Key, tr("There may be keys or passwords in this file", "В этом файле могут быть ключи или пароли"), tr("Show it", "Показать")) { store.quietly { o.unlock() } }
        "big" -> Note(tr("The file is too big to compare: $sizes", "Файл слишком большой, чтобы сравнить: $sizes"))
        else -> Note(notText)
    } }
}

/** A picture as it was and as it became. */
@Composable private fun Sides(o: OpenedChange, notText: String) {
    val rev = o.change?.rev; val side = with(LocalDensity.current) { 1000.dp.roundToPx() }; val gone = o.file.state == FileState.Deleted; val new = o.file.state == FileState.Added
    var asked by remember(o) { mutableStateOf(false) }
    val both by produceState(Pair<ImageBitmap?, ImageBitmap?>(null, null), o) {
        suspend fun one(old: Boolean) = try { Unpacked.get("${o.key}@$rev $old", side) { o.side(old) } } catch (_: PictureTrouble) { null }
        if (!new) value = one(true) to null
        if (!gone) value = value.first to one(false)
        asked = true
    }
    if (both.first == null && both.second == null) return if (asked) Note(notText) else Waiting()
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(16.dp), Arrangement.spacedBy(22.dp), Alignment.CenterHorizontally) {
        @Composable fun One(i: ImageBitmap, name: String?) = Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
            if (name != null) Text(name, style = ui(13.5, FontWeight.Medium, Theme.muted))
            Image(i, name ?: tr("Picture", "Картинка"), Modifier.heightIn(max = 520.dp).widthIn(max = with(LocalDensity.current) { i.width.toDp() }).aspectRatio(i.width.toFloat() / i.height).drawBehind { checks() })
        }
        both.first?.let { One(it, if (gone) null else tr("Before", "Было")) }
        both.second?.let { One(it, if (new) null else tr("Now", "Стало")) } ?: if (!gone && !asked) Waiting() else {}
    }
}

// Undoing

/** Before it's done: what goes and what doesn't. The button promises no more than that. `done`: the computer has taken it. */
@Composable fun UndoPanel(t: Todo, chat: String, store: Store, close: () -> Unit, done: () -> Unit) = Panel(close) { leave ->
    var view by remember { mutableStateOf<UndoView?>(null) }; var problem by remember { mutableStateOf<String?>(null) }; var error by remember { mutableStateOf<String?>(null) }; var busy by remember { mutableStateOf(false) }
    var again by remember { mutableIntStateOf(0) }
    LaunchedEffect(again) { try { view = store.undoView(chat, t.id); problem = null } catch (e: IOException) { problem = e.shown } }
    val v = view; val back = v?.back ?: t.isUndone
    fun act(agent: Boolean) { busy = true; store.undo(chat, t.id, back, agent, t.doer) { e -> busy = false; if (e != null) { error = e; again++ } else leave(done) } }
    @Composable fun Line(glyph: Glyph, color: Color, text: String) = Row(horizontalArrangement = Arrangement.spacedBy(11.dp)) { Box(Modifier.width(22.dp).padding(top = 3.dp), Alignment.Center) { Sign(glyph, 13.5, color) }; Rich(remember(text) { Words.plain(text) }, ui(14.5, color = if (color == Theme.attention) Theme.text else Theme.muted).airy()) }
    @Composable fun Next(v: UndoView) { if (v.next.isNotEmpty()) Line(Glyph.Warning, Theme.attention, v.follow()) }

    Column(Modifier.padding(horizontal = 22.dp).padding(bottom = 8.dp), Arrangement.spacedBy(18.dp)) {
        Text(undoName(back), Modifier.semantics { heading() }, style = ui(22, FontWeight.SemiBold))
        if (v == null) problem?.let { Text(it, style = quiet(15)) } ?: Box(Modifier.fillMaxWidth().padding(vertical = 40.dp), Alignment.Center) { Waiting() }
        else if (v.why != null) {
            Text(v.reason(back), style = ui(16).airy())
            if (v.clash.isNotEmpty()) Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                for (x in v.clash.take(5)) if (v.why == "shared") TaskNumber(x, 14) else Text(x, style = code(13, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
                if (v.clash.size > 5) Text(tr("and ${v.clash.size - 5} more", "и ещё ${v.clash.size - 5}"), style = ui(13, color = Theme.faint))
            }
            if (v.why != "nothing" && v.why != "busy") {
                Text(tr("${t.agent} can sort it out in this task's chat: it takes the task up again, and tells you what came of it.", "С этим может разобраться ${t.agent} в чате этой задачи: возьмёт её снова в работу и напишет, что получилось."), style = quiet(14.5))
                Next(v)
                MainButton(tr("Have ${t.agent} do it", "Поручить ${t.agent}"), enabled = !busy) { act(true) }
            }
        } else {
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(if (back) tr("What the task changed will be in the project again.", "То, что изменила задача, снова будет в проекте.") else tr("What the task changed goes out of the project, and only that.", "Из проекта уйдёт то, что изменила задача, и только это."), style = ui(16).airy())
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) { Text(files(v.files), style = ui(14.5, FontWeight.Medium, Theme.muted)); LineCounts(v.add, v.del, 13) }
            }
            Column(verticalArrangement = Arrangement.spacedBy(13.dp)) {
                v.after?.let { a -> Line(Glyph.Hourglass, Theme.violet, tr("Not at once: ${a.key}, “${a.name}”, is being merged. It happens by itself right after.", "Не сразу: сейчас вливается ${a.key} «${a.name}». Это произойдёт само сразу после неё.")) }
                Next(v)
                Line(Glyph.Box, Theme.muted, if (back) tr("Nothing is installed or deployed by this.", "Ничего при этом не устанавливается и не выкладывается.")
                    else tr("What it did outside the project stays: installed apps, what was deployed to a server, published or sent, and created things.", "Что она сделала вне проекта, останется: установленное, выложенное на сервер, опубликованное, отправленное и созданное."))
                if (v.pushed) Line(Glyph.ArrowUp, Theme.muted, tr("It was pushed to a remote repository. Nothing changes there until the project is pushed again.", "Это уже отправлено в удалённый репозиторий. Там всё останется как есть, пока проект не отправят снова."))
                if (v.left.isNotEmpty()) v.left.joinToString().let { Line(Glyph.Branch, Theme.muted, tr("Its work in $it stays there, on a branch.", "Её работа в $it останется там, на своей ветке.")) }
                if (v.kept.isNotEmpty()) v.kept.size.let { n -> Line(Glyph.People, Theme.muted, tr("Later changes in $n of these files stay.", "Более поздние изменения в $n из этих файлов останутся.")) }
                Line(Glyph.Back, Theme.muted, if (back) tr("You can undo it again.", "Потом их снова можно убрать.") else tr("You can bring the changes back later.", "Потом изменения можно вернуть."))
            }
            MainButton(if (back) tr("Bring back", "Вернуть в проект") else tr("Undo changes", "Убрать из проекта"), enabled = !busy) { act(false) }
        }
    }
    error?.let { Said(tr("Couldn't do that", "Не получилось"), it) { error = null } }
}
