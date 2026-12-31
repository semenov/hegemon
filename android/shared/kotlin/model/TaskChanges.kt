package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.delay
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.IOException
import java.util.UUID

// What a task changed (docs/files.md, TaskChanges.swift): its files, and in each the lines put in and taken out; and undoing it (TaskUndo.swift).

/** `add`, `del`: lines. */
@Serializable data class TouchedFile(val path: String, val state: FileState = FileState.Changed, val secret: Boolean = false, val add: Int = 0, val del: Int = 0)
/** In one repository; with `branch`, on that branch, not in the main line. `gone`: commits git no longer has; `cut`: of very many commits only the last ones are known. */
@Serializable data class TouchedPart(val repo: String? = null, val branch: String? = null, val files: List<TouchedFile> = emptyList(), val more: Int = 0, val gone: Int = 0, val cut: Boolean = false)

/** `kind`: text, picture, binary, big, secret. `was`, `size`: bytes before and after; `runs`: the right to run was given or taken. */
@Serializable data class FileChange(
    val kind: String = "", val rev: String = "", val changed: Boolean = false, val was: Long? = null, val size: Long? = null, val runs: Boolean? = null,
    val text: String? = null, val next: Long? = null, val data: String? = null,
)

class TaskChanges(private val store: Store, val chat: String, val task: String) {
    var parts by mutableStateOf<List<TouchedPart>?>(null); private set
    var problem by mutableStateOf<String?>(null); private set

    /** All its files in a row, for going from one to the next. */
    val all get() = parts.orEmpty().flatMap { p -> p.files.map { p to it } }
    val count get() = parts.orEmpty().sumOf { it.files.size + it.more }
    val add get() = parts.orEmpty().sumOf { p -> p.files.sumOf { it.add } }
    val del get() = parts.orEmpty().sumOf { p -> p.files.sumOf { it.del } }

    @Serializable private class Answer(val parts: List<TouchedPart> = emptyList())
    suspend fun load() {
        try {
            val a = store.call("GET", "/api/chats/$chat/taskchanges?todo=" + encoded(task), timeout = 60_000).read(Answer.serializer()) ?: return
            problem = null; parts = a.parts
        } catch (e: IOException) { problem = e.shown }
    }

    internal suspend fun ask(p: TouchedPart, path: String, more: String): FileChange =
        store.call("GET", "/api/chats/$chat/taskfile?todo=" + encoded(task) + "&path=" + encoded(path) + more + (p.repo?.let { "&repo=" + encoded(it) } ?: "") + (p.branch?.let { "&branch=" + encoded(it) } ?: ""), timeout = 60_000)
            .read(FileChange.serializer()) ?: throw RelayError.Protocol("no change")
}

/** One file's change as it's opened, a long one in parts as it's scrolled. */
class OpenedChange(private val of: TaskChanges, val part: TouchedPart, val file: TouchedFile) {
    var change by mutableStateOf<FileChange?>(null); private set
    /** As the server sends it: `Diff` reads it. */
    var text by mutableStateOf(""); private set
    var next by mutableStateOf<Long?>(null); private set
    var problem by mutableStateOf<String?>(null); private set
    private var unlocked = false
    private var busy = false
    val key = listOfNotNull(of.task, part.repo, part.branch, file.path).joinToString("/")

    private suspend fun ask(more: String) = of.ask(part, file.path, (if (unlocked) "&open=1" else "") + more)

    /** Until it's there: the connection may be on its way. */
    suspend fun load() {
        while (change == null) {
            if (busy) return
            busy = true
            try { val c = ask(""); text = c.text.orEmpty(); next = c.next; problem = null; change = c.copy(text = null); return }
            catch (e: IOException) { problem = e.shown } finally { busy = false }
            delay(3_000)
        }
    }
    suspend fun unlock() { unlocked = true; change = null; load() }

    suspend fun loadNext() {
        val from = next ?: return; val rev = change?.rev ?: return
        if (busy) return
        busy = true
        val p = try { ask("&from=$from&rev=" + encoded(rev)) } catch (_: IOException) { return } finally { busy = false }
        if (p.changed) { change = null; return load() } // the task went on meanwhile
        text += p.text.orEmpty(); next = p.next
    }

    /** The picture as it was, or as it became. */
    suspend fun side(old: Boolean): ByteArray = try { ask("&side=" + if (old) "old" else "new").data?.base64() } catch (e: IOException) { throw PictureTrouble(e.shown) } catch (_: IllegalArgumentException) { null }
        ?: throw PictureTrouble(tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может"))
}

/** A change made ready for `CodeView`, off the main thread: from git's lines ("@@", " ", "+", "-", and "=" between two pieces with others' work between). */
object Diff {
    private const val COLORED = 2_000_000

    fun sheet(raw: String, lang: Syntax.Lang?, later: String): CodeSheet {
        val out = StringBuilder(); val lines = ArrayList<Pair<DiffKind, Int?>>(); val spans = ArrayList<Syntax.Span>(); val colors = lang != null && raw.length <= COLORED
        // One hunk's two sides, each colored as a text of its own: a string or a comment taken out doesn't color what's there now
        class Side { val text = StringBuilder(); /** Where its shown lines are: in it, in what's drawn, how long. */ val at = ArrayList<IntArray>() }
        var old = Side(); var new = Side()
        fun color(s: Side) {
            if (lang == null || s.at.isEmpty()) return
            var i = 0
            for (sp in Syntax.spans(s.text.toString(), lang)) {
                if (sp.kind == Syntax.Kind.Plain) continue
                while (i > 0 && (i == s.at.size || s.at[i][0] > sp.from)) i--
                while (i < s.at.size && s.at[i][0] + s.at[i][2] <= sp.from) i++
                var j = i
                while (j < s.at.size && s.at[j][0] < sp.to) { val (side, to, n) = s.at[j++]; val a = maxOf(sp.from, side); val b = minOf(sp.to, side + n); if (b > a) spans += Syntax.Span(to + a - side, to + b - side, sp.kind) }
            }
        }
        fun close() { if (colors) { color(old); color(new) }; old = Side(); new = Side() }
        fun put(s: String, kind: DiffKind, n: Int?) {
            if (lines.isNotEmpty()) out.append('\n')
            if (colors) {
                fun add(side: Side, shown: Boolean) { if (shown) side.at += intArrayOf(side.text.length, out.length, s.length); side.text.append(s).append('\n') }
                when (kind) { DiffKind.Same -> { add(old, false); add(new, true) }; DiffKind.Added -> add(new, true); DiffKind.Removed -> add(old, true); else -> {} }
            }
            out.append(s); lines += kind to n
        }
        var a = 0; var b = 0
        for (l in raw.removeSuffix("\n").split('\n')) when (l.firstOrNull()) {
            '@' -> { close(); head(l)?.let { h -> a = h.old; b = h.new; if (maxOf(a, b) > 1) put(h.place, DiffKind.Gap, null) } } // above the first line nothing was left out
            '=' -> { close(); put(later, DiffKind.Note, null) }
            '+' -> put(l.drop(1), DiffKind.Added, b++)
            '-' -> put(l.drop(1), DiffKind.Removed, a++)
            '\\' -> {} // no line end at the file's end
            else -> { put(l.drop(1), DiffKind.Same, b++); a++ }
        }
        close()
        // One hunk's removed lines may be colored after those that follow them
        return CodeSheet.of(out.toString(), spans.sortedBy { it.from }, lines)
    }

    private class Head(val old: Int, val new: Int, val place: String)
    private val heads = Regex("""^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$""")
    private fun head(l: String) = heads.find(l)?.destructured?.let { (a, b, place) -> Head(a.toIntOrNull() ?: 0, b.toIntOrNull() ?: 0, place.trim()) }
}

// Undoing: taking what a finished task changed out of the project again, and putting it back (docs/task-store.md, Undoing what a task changed)

/**
 * What would happen, as the computer sees it now. `back`: the changes are out, it's about putting them back. `why`: it can't be done by the computer itself:
 * nothing, changed, open, shared, mixed, gone, many, busy. `kept`: files where others' later work stays; `clash`: files in the way, with "shared" the tasks;
 * `pushed`: it was sent to another repository already; `after`: it's done once this one is over; `next`: tasks that go on from it; `left`: repositories where its work stays on a branch.
 */
@Serializable data class UndoView(
    val back: Boolean = false, val why: String? = null, val files: Int = 0, val add: Int = 0, val del: Int = 0, val kept: List<String> = emptyList(), val clash: List<String> = emptyList(),
    val pushed: Boolean = false, val after: Todo.Named? = null, val next: List<Todo.Named> = emptyList(), val left: List<String> = emptyList(),
) {
    fun follow(): String {
        val names = next.take(3).joinToString { tr("${it.key}, “${it.name}”", "${it.key} «${it.name}»") } + if (next.size > 3) tr(" and ${next.size - 3} more", " и ещё ${next.size - 3}") else ""
        return if (next.size == 1) tr("Another task goes on from this one and may need its changes: $names.", "Эту задачу продолжает другая, ей могут быть нужны эти изменения: $names.")
            else tr("Other tasks go on from this one and may need its changes: $names.", "Эту задачу продолжают другие, им могут быть нужны эти изменения: $names.")
    }

    fun reason(back: Boolean): String {
        val safe = tr(" Nothing was touched.", " В проекте ничего не тронуто.")
        return when (why) {
            "nothing" -> if (back) tr("There's nothing to bring back: the project has it already.", "Возвращать нечего: в проекте всё это уже есть.")
                else tr("There's nothing to undo: none of what this task changed is in the project now.", "Убирать нечего: того, что изменила эта задача, в проекте сейчас нет.")
            "changed" -> tr("The same places have been changed since, so it can't be done cleanly automatically.", "Те же места с тех пор изменили ещё раз, поэтому автоматически это чисто не сделать.") + safe
            "open" -> tr("In the project's folder there are changes in the same places that aren't committed yet, so it can't be done cleanly automatically.", "В папке проекта в тех же местах есть ещё не закоммиченные изменения, поэтому автоматически это чисто не сделать.") + safe
            "shared" -> tr("Its changes are in one commit with those of other tasks, so they can't be told apart automatically.", "Её изменения лежат в одном коммите с изменениями других задач, и автоматически их не разделить.") + safe
            "mixed" -> tr("It worked in the project's folder itself, and some of the commits made meanwhile may not be its own.", "Она работала в самой папке проекта, и часть сделанных за это время коммитов может быть не её.") + safe
            "busy" -> tr("Somebody is in the middle of a merge or a rebase in the project's folder. Once that's over, it can be done here.", "В папке проекта сейчас не закончено слияние или rebase. Когда оно закончится, это можно будет сделать здесь.")
            else -> tr("Not all of its commits can be found in the project, so it can't be done cleanly automatically.", "В проекте нашлись не все её коммиты, поэтому автоматически это чисто не сделать.") + safe
        }
    }
}

fun undoName(back: Boolean) = if (back) tr("Bring changes back", "Вернуть изменения") else tr("Undo changes", "Убрать изменения")
/** It has brought something into the project itself, and is over. */
val Todo.canUndo get() = status == Stage.Done && undoing?.waits != true && work?.parts?.any { it.repo == null && it.branch == null } == true

suspend fun Store.undoView(chat: String, id: String): UndoView = call("GET", "/api/chats/$chat/undo?todo=" + encoded(id), timeout = 60_000).read(UndoView.serializer()) ?: throw RelayError.Protocol("no answer")

/** `agent`: it sorts out itself what the computer can't. `then` gets what went wrong; it isn't called if the person doesn't let the agent have the words. */
fun Store.undo(chat: String, id: String, back: Boolean, agent: Boolean, doer: Engine, then: (String?) -> Unit) {
    fun go() = quietly {
        then(try {
            call("POST", "/api/chats/$chat/undotodo", buildJsonObject {
                put("id", id); put("back", back)
                if (agent) {
                    put("agent", true); put("client_id", UUID.randomUUID().toString())
                    put("text", if (back) tr("Bring back into the project what this task changed.", "Верни в проект то, что изменила эта задача.") else tr("Undo what this task changed: take it out of the project, and only that.", "Убери из проекта то, что изменила эта задача, и только это."))
                }
            }, 40_000); null
        } catch (e: IOException) { e.shown })
    }
    if (agent) agreed(doer) { go() } else go()
}
