package app.lunokod

import androidx.compose.foundation.layout.size
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.IOException
import java.time.LocalDate
import java.util.UUID
import javax.crypto.Mac
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonObjectBuilder
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.add
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonArray

// What the pages of tasks and the inbox ask of the computer (ChatModel in Store.swift, Inbox.swift). As in Actions.kt: what changes comes with the lists.

private fun Store.task(chat: String, method: String, path: String, body: JsonObjectBuilder.() -> Unit = {}) = act { call(method, "/api/chats/$chat/$path", buildJsonObject(body), 40_000) }

/** It's next, in a session of its own; one that broke goes on. */
fun Store.startTask(chat: String, id: String) = agreed(doer(chat, id)) { task(chat, "POST", "starttodo") { put("id", id) } }
/** `what`: auto, readonly, alone, follows. */
fun Store.setTask(chat: String, id: String, what: String, on: Boolean) = task(chat, "PATCH", "todos") { put("id", id); put(what, on) }
/** Who does it: a model, or what its chat is on. One that was begun goes over with its conversation. */
fun Store.setTaskModel(chat: String, id: String, p: ModelPick) = agreed(if (p == ModelPick.asChat) hears(chat) else Engine.running(p.model)) { task(chat, "PATCH", "todos") { put("id", id); put("model", p.model.ifEmpty { "default" }); put("effort", p.effort) } }
fun Store.cancelTask(chat: String, id: String, why: String) = task(chat, "POST", "canceltodo") { put("id", id); put("reason", why) }
fun Store.restoreTask(chat: String, id: String) = task(chat, "POST", "restoretodo") { put("id", id) }
fun Store.deleteTask(chat: String, id: String) = task(chat, "DELETE", "todos?todo=" + encoded(id))
fun Store.orderTasks(chat: String, ids: List<String>) = task(chat, "POST", "ordertodos") { putJsonArray("ids") { ids.forEach { add(JsonPrimitive(it)) } } }
/** A ready answer: the one that asked goes on with it. */
fun Store.answerTask(chat: String, id: String, words: String) = agreed(doer(chat, id)) { act {
    val body = buildJsonObject { put("id", id); put("text", words); put("client_id", sameAgain.id("todo:$id", words)) }
    call("POST", "/api/chats/$chat/answertodo", body, 40_000); sameAgain.arrived("todo:$id")
} }
/** Its undoing waits for its turn, and isn't wanted any more. */
fun Store.dropUndo(chat: String, id: String) = task(chat, "POST", "undotodo") { put("id", id); put("drop", true) }
/** Stops the agent, at all that its session does. */
fun Store.stopTask(room: String) = act { call("POST", "/api/chats/$room/interrupt", timeout = 40_000) }
fun Store.stopRun(room: String, run: String) = task(room, "POST", "stoptask") { put("task", run) }
fun Store.setAuto(chat: String, on: Boolean) = task(chat, "POST", "auto") { put("on", on) }
/** `failed`: the number is as it was. */
fun Store.setAtOnce(chat: String, n: Int, failed: () -> Unit) = act { var did = false; try { call("POST", "/api/chats/$chat/auto", buildJsonObject { put("at_once", n) }, 40_000); did = true } finally { if (!did) failed() } }

/** The end of what a running command has written; null if it can't be told now. */
suspend fun Store.output(room: String, run: String): String? = try { call("GET", "/api/chats/$room/bgoutput?task=" + encoded(run)).str("output") } catch (_: IOException) { null }

/** How many can go at once, and why no more than one. */
@Serializable data class Parallel(val most: Int? = null, val why: String = "")
suspend fun Store.parallel(chat: String): Parallel? = try { call("GET", "/api/chats/$chat/parallel").read(Parallel.serializer()) } catch (_: IOException) { null }

/** By its number, whatever the project and however long ago. Null: there's none. */
suspend fun Store.findTask(key: String): Todo? = call("GET", "/api/tasks?key=" + encoded(key)).readRows(Todo.serializer()).firstOrNull()

/** Where a task's number leads. */
fun Store.openTask(key: String, go: (Route) -> Unit) {
    list?.tasks?.rows?.firstOrNull { it.key == key }?.let { return go(it.route) }
    act {
        val t = findTask(key)
        if (t == null) { forgetName(key); problem = trc("There's no task $key: it was deleted, or it's from another Mac.", "Задачи $key нет: её удалили, или она с другого Мака.") } else openTask(t, go)
    }
}
/** One of the history or of a search. */
fun Store.openTask(t: Todo, go: (Route) -> Unit) { if (t.chat.isEmpty()) problem = tr("Its project's chat is gone.", "Чата её проекта больше нет.") else go(t.route) }
val Todo.route get() = Route.Task(chat, id, key)
val InboxEntry.route get() = if (task != null) Route.Task(chat, task, key) else Route.Waiting(id)

// Pages of rows

class Page<T>(val rows: List<T>, /** What the next one is asked by; null at the end. */ val next: String?, /** Of a search over the tasks, those not finished. */ val open: List<T> = emptyList())

/** What of the finished tasks is asked for: words, a project, those before that time. */
data class DoneAsk(val q: String = "", val project: String? = null, val before: Long? = null) { val query get() = "q=${encoded(q)}&project=${encoded(project.orEmpty())}&before=${before ?: ""}" }

/** Rows that come a page at a time, the latest first. It belongs to the store: a page of the app over it, or a turned phone, leaves it as it was. */
class Pager<T>(private val store: Store, private val id: (T) -> String, /** What was asked for before stays until the answer comes. */ private val keeps: Boolean = false, private val get: suspend Store.(q: String, from: String) -> Page<T>) {
    var rows by mutableStateOf(emptyList<T>()); private set
    var open by mutableStateOf(emptyList<T>()); private set
    var next by mutableStateOf<String?>(null); private set
    var loaded by mutableStateOf(false); private set
    var problem by mutableStateOf<String?>(null); private set
    /** The next page didn't come. */
    var failed by mutableStateOf(false); private set
    /** What was looked for. */
    var q = ""; private set
    private var turn = 0
    private var going: Job? = null
    private var old = false

    /** The first page anew. What came after it stays, if it goes on from there. */
    fun fresh(q: String = "") {
        if (q != this.q) { this.q = q; next = null; if (keeps && loaded) old = true else clear() }
        val mine = ++turn
        going?.cancel()
        going = store.act {
            try {
                val p = get(q, "")
                if (mine != turn) return@act
                val at = p.rows.lastOrNull()?.takeIf { !old }?.let { l -> rows.indexOfFirst { id(it) == id(l) } } ?: -1
                val rest = if (at >= 0) rows.drop(at + 1) else emptyList()
                if (rest.isEmpty()) next = p.next
                rows = (p.rows + rest).distinctBy(id); open = p.open
                loaded = true; old = false; this@Pager.problem = null; failed = false
            } catch (e: IOException) { if (mine == turn) { if (old) clear(); this@Pager.problem = e.shown } } // the store has one too
        }
    }

    private fun clear() { rows = emptyList(); open = emptyList(); loaded = false; old = false }

    fun more() {
        val from = next ?: return
        if (going?.isActive == true) return
        failed = false
        val mine = turn
        going = store.act {
            try {
                val p = get(q, from)
                if (mine != turn) return@act
                rows = (rows + p.rows).distinctBy(id); next = p.next?.takeIf { it != from }
            } catch (e: IOException) { if (mine == turn) failed = true }
        }
    }
}

private suspend fun Store.history(asked: String, from: String): Page<Todo> {
    val b = call("GET", "/api/tasks/history?$asked&after=${encoded(from)}", timeout = 40_000)
    return Page(b.of("tasks").readRows(Todo.serializer()), b.str("next").ifEmpty { null }, b.of("open").readRows(Todo.serializer()))
}
private fun JsonElement?.of(key: String) = (this as? JsonObject)?.get(key)

/** The lists that are fetched, and what was typed under questions and tasks. */
class Fetched(private val store: Store, private val field: (box: String) -> Field) {
    /** Every finished task: by a `DoneAsk`. */
    val done = Pager<Todo>(store, { it.id }, keeps = true) { asked, from -> history(asked, from) }
    /** What's found among all the tasks. */
    val found = Pager<Todo>(store, { it.id }) { q, from -> history("q=${encoded(q)}&open=${if (q.isEmpty()) "" else "1"}", from) }
    /** What's spent, and how the tasks go. */
    val usage = Answers(store, UsageReport.serializer())
    var daysOf: LocalDate? = null
    val days = Answers(store, TaskDays.serializer())
    val stats = Answers(store, TaskStats.serializer())
    val feed = Pager<FeedRow>(store, { it.id }) { _, from -> val b = call("GET", "/api/tasks/feed?after=" + encoded(from)); Page(b.of("rows").readRows(FeedRow.serializer()), b.str("next").ifEmpty { null }) }
    private val closed = HashMap<String, Pager<InboxEntry>>()
    /** What was waited for once; `chat`: of that project alone. */
    fun closed(chat: String?) = closed.getOrPut(chat.orEmpty()) { Pager(store, { it.id }) { _, from ->
        var at = from; var rows = emptyList<InboxEntry>(); var next: String? = null
        // One project's may be far apart
        for (i in 1..6) {
            val b = call("GET", "/api/inbox?before=" + encoded(at)); val all = b.of("rows").readRows(InboxEntry.serializer())
            rows = rows + all.filter { chat == null || it.chat == chat }
            next = all.lastOrNull()?.id?.takeIf { b.yes("more") }
            at = next ?: break
            if (rows.size >= if (chat == null) 1 else 8) break
        }
        Page(rows, next)
    } }

    private val tasks = HashMap<String, OpenTask>()
    fun task(chat: String, id: String) = tasks.getOrPut(id) { OpenTask(store, chat, id, field("task:$id")) }
    private val fields = HashMap<String, Field>()
    /** A field that belongs to a page and not to a chat: what's written about files there. */
    fun box(id: String) = fields.getOrPut(id) { field(id) }
    private var search: ChatSearching? = null
    /** The last chat that was looked through: what was found is there when one comes back. */
    fun searching(chat: String) = search?.takeIf { it.chat == chat } ?: ChatSearching(store, chat).also { search = it }
    private val remarks = HashMap<String, TaskRemark>()
    fun remark(chat: String, id: String, box: String = "change:$id") = remarks.getOrPut(box) { TaskRemark(store, chat, id, field(box)) }
    private val entries = HashMap<String, OpenEntry>()
    fun entry(id: String) = entries.getOrPut(id) { OpenEntry(store, id, field("entry:$id")) }
}

/** Words that go by one call, with what's attached: they stay in the field, and on the disk (but for secrets), till the computer has them, and go under the same number until then. */
open class Saying(protected val store: Store, val field: Field) {
    var sending by mutableStateOf(false); private set
    /** `hears`: whose consent the words need; they stay in the field meanwhile. */
    protected fun send(hears: Engine, path: String, body: JsonObjectBuilder.() -> Unit, after: suspend () -> Unit) { if (!field.nothing) store.agreed(hears) { go(path, body, after) } }
    private fun go(path: String, body: JsonObjectBuilder.() -> Unit, after: suspend () -> Unit) {
        if (sending || field.nothing) return
        val words = field.message; val with = field.enclosed.toList(); val secrets = field.secrets.toList()
        sending = true
        val number = field.number()
        store.act {
            try {
                holding { call("POST", path, JsonObject(enclosed(with, secrets) + buildJsonObject { body(); put("text", words); put("client_id", number) }), Store.patience(with)) }
                field.done()
            } finally { sending = false }
            after()
        }
    }
}

/** A task whose page is open: what of it doesn't come with its chat. */
class OpenTask(store: Store, val chat: String, val id: String, field: Field) : Saying(store, field), Pictures {
    /** One that has left the chat's lists, as the computer gave it by its number. */
    var found by mutableStateOf<Todo?>(null); private set
    var missing by mutableStateOf<String?>(null); private set
    private var fetched by mutableStateOf<List<Comment>>(emptyList())
    /** Something was said here, and the answer to it goes to the top. */
    var said = false
    /** Its files. */
    val changes = TaskChanges(store, chat, id)

    /** What has come since they were fetched is in the task itself. */
    fun comments(t: Todo): List<Comment> { val own = t.ownComments; return if (fetched.isEmpty()) own else fetched + own.drop(fetched.size) }

    suspend fun load() {
        try { val b = store.call("GET", "/api/chats/$chat/comments?todo=" + encoded(id), timeout = 40_000); fetched = b.of("comments").readRows(Comment.serializer()) } catch (_: IOException) {}
    }
    suspend fun find(key: String?) {
        val gone = tr("This task was deleted.", "Эту задачу удалили.")
        if (key == null) { missing = gone; return }
        try { val t = store.findTask(key); found = t; missing = if (t == null) gone else null }
        catch (e: IOException) { if (found == null) missing = tr("Couldn't open it: ${e.shown}", "Не удалось открыть: ${e.shown}") }
    }

    /** A word about it: its agent answers, and sees by itself whether it was the decision. */
    fun say() = send(store.doer(chat, id, found), "/api/chats/$chat/saytodo", { put("id", id) }) { said = true; load(); found?.let { find(it.key) } }

    override suspend fun of(item: String, n: Int): ByteArray = throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
    override suspend fun file(item: String, src: String): ByteArray = try {
        (store.call("GET", "/api/tasks/${encoded(id)}/picture?src=${encoded(src)}", timeout = 40_000) as? JsonObject)?.bytes("data") ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
    } catch (e: PictureTrouble) { throw e } catch (e: IOException) { throw PictureTrouble(e.shown) }
}

/** What's written about the lines a task changed, or about its site; it goes to its own agent, as from the task's page. The field is the page's, not the file's: lines of several can go together. */
class TaskRemark(store: Store, val chat: String, val id: String, field: Field) : Saying(store, field) {
    var sent by mutableIntStateOf(0); private set
    fun say() { val own = store.fetched.task(chat, id); send(store.doer(chat, id, own.found), "/api/chats/$chat/saytodo", { put("id", id) }) { sent++; own.said = true; own.load() } }
}

/** An entry of the inbox whose page is open. */
class OpenEntry(store: Store, val id: String, field: Field) : Saying(store, field) {
    var whole by mutableStateOf<EntryWhole?>(null); private set
    var problem by mutableStateOf<String?>(null); private set

    /** As the list has it now; once it's over, as it was fetched. */
    val entry: InboxEntry? get() = whole?.entry?.takeIf { it.closed != null } ?: store.list?.inbox?.firstOrNull { it.id == id } ?: whole?.entry

    suspend fun load() {
        try {
            val b = store.call("GET", "/api/inbox/entry?id=" + encoded(id))
            whole = b.of("entry")?.read(InboxEntry.serializer())?.let { EntryWhole(it, b.of("item")?.takeIf { i -> i is JsonObject }?.let(Item::read), b.of("comments").readRows(Comment.serializer())) }
            problem = null
        } catch (e: IOException) { problem = e.shown }
    }

    /** The last word is the person's and no answer has come: it's looked for again and again. */
    fun answering(now: Long): Boolean {
        val e = entry ?: return false; val all = whole?.comments.orEmpty()
        if (e.closed != null && all.isEmpty()) return false
        return e.busy || all.lastOrNull()?.let { it.by.kind == "user" && it.state != "failed" && !it.decided && now - it.at < 600_000 } == true
    }

    /** It asks back, or decides: the agent tells which. */
    fun say() { val e = entry ?: return; send(store.hears(e), "/api/chats/${e.chat}/comment", { put("question", e.item.orEmpty()) }) { load() } }
}

// Answers right from the inbox. The entry leaves the lists at once, and is back if the computer didn't take it.

/**
 * The number of an answer that may have arrived although the connection was lost, or the app was ended on the way: sent again the same, it isn't taken twice
 * (SameAgain.swift). After a new start only within a day: later the same words are more likely another answer. What has a field keeps its number with the draft.
 */
class SameAgain(private val world: World, private val computer: String) {
    /** `words`: only their hash. */
    @Serializable data class Tried(val words: String, val id: String, val at: Long)
    private val tried by lazy { HashMap(world.disk.tried(computer).filterValues { world.now() - it.at < DAY }) }

    fun id(place: String, what: String): String {
        val words = Crypto.sha(what.toByteArray()).base64()
        tried[place]?.let { if (it.words == words) return it.id }
        return UUID.randomUUID().toString().also { tried[place] = Tried(words, it, world.now()); keep() }
    }
    /** It's there: the same words once more are another answer. */
    fun arrived(place: String) { if (tried.remove(place) != null) keep() }
    private fun keep() { val now = tried.toMap(); world.scope.launch(world.writing) { world.disk.saveTried(computer, now) } }

    private companion object { const val DAY = 86_400_000L }
}

private fun Store.closing(e: InboxEntry, path: String, then: () -> Unit = {}, body: JsonObjectBuilder.() -> Unit): Job {
    closedHere = closedHere + e.id
    return act { try { call("POST", path, buildJsonObject(body), 40_000); then() } catch (x: IOException) { closedHere = closedHere - e.id; throw x } }
}
/** By a button; a question of a task has its page. */
fun Store.answer(e: InboxEntry, words: String) = agreed(hears(e)) { closing(e, "/api/chats/${e.chat}/messages", { sameAgain.arrived(e.id) }) { put("text", words); put("client_id", sameAgain.id(e.id, words)); put("answers", e.item.orEmpty()) } }
/** To a permission, or to the questions of the agent's own tool. Allow and Deny say nothing of the person's own. */
fun Store.answer(e: InboxEntry, ask: Item, allow: Boolean, answers: Map<String, String>? = null) { if (answers == null) goAnswer(e, ask, allow, null) else agreed(hears(e)) { goAnswer(e, ask, allow, answers) } }
private fun Store.goAnswer(e: InboxEntry, ask: Item, allow: Boolean, answers: Map<String, String>?) = closing(e, "/api/chats/${e.chat}/answer") {
    put("request_id", ask.requestId.orEmpty()); put("allow", allow)
    if (answers != null) put("answers", JsonObject(answers.mapValues { JsonPrimitive(it.value) }))
}
/** Away with it, unanswered. */
fun Store.drop(e: InboxEntry) = closing(e, "/api/chats/${e.chat}/question") { put("id", e.item.orEmpty()) }
/** The tasks that stopped go on. */
fun Store.goOn(e: InboxEntry) = closing(e, "/api/chats/${e.chat}/auto") { put("on", true) }
/** A notice was seen: it needs nothing else. */
fun Store.seen(e: InboxEntry) = quietly { call("POST", "/api/inbox/read", buildJsonObject { put("id", e.id) }) }
