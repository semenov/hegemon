package ai.semenov.hegemon

import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.longOrNull
import kotlin.math.exp
import kotlin.math.min

/**
 * What the computer sends of a chat (docs/protocol.md, A chat), read whole and made ready off the main thread: `read` anywhere, `ChatModel.apply` on
 * the main one. Whoever has the connection does the two; nothing here knows of it.
 */
sealed class ChatPush(val chat: String) {
    class Snap(chat: String, val seq: Long, val boxes: List<ItemBox>, val meta: ChatMeta, val state: ChatState, val todos: TaskRows, val done: TaskRows, val earlier: Int) : ChatPush(chat)
    class Events(chat: String, val all: List<Event>) : ChatPush(chat)

    class Event(val seq: Long, val op: String, val item: Item? = null, val id: String = "", val field: String = "", val add: String = "",
        val meta: ChatMeta? = null, val state: ChatState? = null, val todos: JsonElement? = null, val done: JsonElement? = null)

    companion object {
        /** Null for a message that isn't about a chat. */
        fun read(m: JsonObject): ChatPush? {
            val chat = m.str("chat")
            return when (m.str("t")) {
                "snap" -> Snap(chat, m.whole("seq"), m.all("items").map { ItemBox(Item.read(it), true) }, m["meta"]?.read(ChatMeta.serializer()) ?: ChatMeta(chat), m["state"]?.read(ChatState.serializer()) ?: ChatState(),
                    TaskRows.whole(m["todos"]), TaskRows.whole(m["done_todos"]), m.whole("earlier").toInt())
                "evs" -> Events(chat, m.all("events").mapNotNull { event(it as? JsonObject ?: return@mapNotNull null) })
                else -> null
            }
        }

        private fun event(e: JsonObject): Event {
            val op = e.str("op"); val seq = e.whole("seq")
            return when (op) {
                "put" -> Event(seq, op, item = e["item"]?.let(Item::read))
                "append" -> Event(seq, op, id = e.str("id"), field = e.str("field"), add = e.str("s"))
                "del" -> Event(seq, op, id = e.str("id"))
                "meta" -> Event(seq, op, meta = e["meta"]?.read(ChatMeta.serializer()))
                "state" -> Event(seq, op, state = e["state"]?.read(ChatState.serializer()))
                "todos" -> Event(seq, op, todos = e["todos"], done = e["done_todos"])
                "todos+" -> Event(seq, op, todos = e["todos_new"], done = e["done_new"])
                else -> Event(seq, "") // from after this app: only its number counts
            }
        }
        private fun JsonObject.whole(key: String) = (this[key] as? JsonPrimitive)?.longOrNull ?: 0
    }
}

/** The project's tasks as they came: one that can't be read isn't shown but keeps its place, since the changes count them. */
class TaskRows private constructor(private val all: List<Pair<String?, Todo?>>) {
    val rows: List<Todo> = all.mapNotNull { it.second }

    /** Null if the change doesn't fit: then the whole has to come again. */
    fun changed(change: JsonElement?): TaskRows? {
        if (change == null) return this
        val set = change.all("set").map { ((it as? JsonObject)?.get("at") as? JsonPrimitive)?.intOrNull to row((it as? JsonObject)?.get("row")) }
        val out = change.all("gone").mapNotNull { (it as? JsonPrimitive)?.contentOrNull } + set.mapNotNull { it.second.first }
        val now = all.filterTo(ArrayList()) { it.first !in out }
        for ((at, r) in set) { if (at == null || at !in 0..now.size) return null; now.add(at, r) }
        return if (now.size == ((change as? JsonObject)?.get("n") as? JsonPrimitive)?.intOrNull) TaskRows(now) else null
    }

    companion object {
        private fun row(e: JsonElement?) = e.str("id").ifEmpty { null } to e?.read(Todo.serializer())
        fun whole(e: JsonElement?) = TaskRows((e as? JsonArray)?.map(::row).orEmpty())
    }
}

/** A block of an answer in its place: written on, only this one tells who draws it. */
class Part(block: Block) { var block by mutableStateOf(block) }

/**
 * An item as the chat shows it. A text that's being written comes out evenly: `reveal` lets as much of it be seen as is due, and only the block that
 * grew changes. Who draws the chat looks at `item`, which stays as it was meanwhile.
 */
class ItemBox(item: Item, revealed: Boolean) {
    val id = item.id
    /** Without the words that were added since it came: `text`. */
    var item by mutableStateOf(item); private set
    var text = item.text.orEmpty(); private set
    private var shown = if (revealed) text.length else 0

    /** Of `text` and of what this app doesn't know: its blocks. */
    val parts = mutableStateListOf<Part>()
    /** The question it ends with. */
    var closing by mutableStateOf<Closing?>(null); private set
    /** Whether there's one: the feed's rows go by this, and aren't made anew for each letter of it. */
    var asks by mutableStateOf(false); private set
    /** Of `thinking`: as much as is seen. */
    var words by mutableStateOf(""); private set
    /** How many of the last letters are still coming in. */
    var fade by mutableIntStateOf(0); private set
    private var fading = 0.0
    private var carry = 0.0
    private val written = Written()

    private val prose get() = item.kind == "text" || item.isUnknown
    val revealing get() = shown < text.length
    val moving get() = revealing || fading > 0.5
    val streaming get() = item.state == "streaming" || revealing

    init { show() }

    fun put(new: Item, seen: Boolean) {
        val was = text
        item = new
        text = new.text.orEmpty()
        // The same words further on go on from where they were; others are there at once
        if (!seen || !text.startsWith(was.take(shown))) shown = text.length
        show()
    }

    fun append(field: String, s: String, seen: Boolean) {
        if (field == "input_raw") { item = item.copy(inputRaw = item.inputRaw.orEmpty() + s); return }
        if (field != "text") return
        val first = text.isEmpty()
        text += s
        if (first) item = item.copy(text = s) // a thought without words has no row
        if (!seen) { shown = text.length; show() }
    }

    /** `dt` seconds later: at reading pace, faster when it falls behind. */
    fun reveal(dt: Double, withFade: Boolean) {
        if (revealing) {
            carry += dt * (90 + (text.length - shown) * 5)
            val step = min(carry.toInt(), text.length - shown)
            if (step > 0) {
                carry -= step
                val from = shown
                shown = whole(text, shown + step)
                fading = min(fading + (shown - from), 60.0)
                show()
            }
        }
        fading = if (withFade && fading > 0.5) fading * exp(-dt / 0.15) else 0.0
        fade = fading.toInt()
    }

    /** All of it at once: nobody looks. */
    fun finish() { shown = text.length; fading = 0.0; fade = 0; show() }

    private fun show() {
        val seen = if (revealing) wholeLink(text, shown) else text
        if (item.kind == "thinking") { words = seen; return }
        if (!prose) return
        val end = if (item.parent != null) null else if (streaming) Closing.of(seen) else Closing.of(item)
        closing = end; asks = end != null
        val blocks = written.parse(end?.rest ?: if (streaming) Closing.withoutBareBullet(seen) else seen)
        for ((i, b) in blocks.withIndex()) if (i < parts.size) { if (parts[i].block !== b) parts[i].block = b } else { if (!streaming) b.prepare(); parts += Part(b) }
        if (parts.size > blocks.size) parts.removeRange(blocks.size, parts.size)
    }

    companion object {
        /** Never the half of a letter: a pair of surrogates, and what's joined to the one before. */
        internal fun whole(t: String, to: Int): Int {
            var n = to
            while (n < t.length && (t[n].isLowSurrogate() || t[n] == '\u200D' || t[n] == '\uFE0F' || t[n - 1] == '\u200D' || Character.getType(t[n]) == Character.NON_SPACING_MARK.toInt())) n++
            return n
        }

        private val link = Regex("\\[([^\\[\\]\\n]+)]\\(")
        /** The first letters, a link among the last of them drawn as one from its first letter: its brackets and path would flash by. */
        internal fun wholeLink(t: String, to: Int): String {
            val head = t.substring(0, to); val line = head.lastIndexOf('\n') + 1; val open = head.lastIndexOf('[')
            if (open < line) return head
            val m = link.matchAt(t, open); val whole = m?.let { LinkTarget.read(t, it.range.last + 1) }
            if (m == null || whole == null || whole.end <= to || head.substring(line, open).count { it == '`' } % 2 != 0
                || head.substring(0, line).lineSequence().count { it.trimStart(' ').startsWith("```") } % 2 != 0) return head
            if (open > 0 && t[open - 1] == '!') return head.substring(0, open - 1) // a picture: when it's whole
            val label = m.groupValues[1].take(to - open)
            return head.substring(0, open) + "[" + label + "](" + t.substring(m.range.last + 1, whole.end)
        }
    }
}

/** A task's question to the chat, and what came of it: one card. */
class Exchange(val question: ItemBox, val inside: List<ItemBox>, val stand: Stand, val over: Long?) { enum class Stand { Answering, Answered, Silent, Joined } }

/** The app's news of the tasks, and what the chat did about them: one card. `lines` are without those whose own card stands right above. */
class NewsTurn(val news: ItemBox, val lines: List<NewsLine>, val inside: List<ItemBox>, val working: Boolean) {
    val steps get() = inside.filter { it.item.kind == "tool" && it.item.parent == null }
    val isEmpty get() = lines.isEmpty() && steps.isEmpty() && news.item.news != null
}

const val LOCAL = "local-"

/** A chat as it's shown. On the main thread, but for the making of what `ChatPush` brings. */
/** An answer to an agent's request: on its way, taken by the computer (how the request ended comes as its item), or why it isn't known to have got there. */
sealed interface Answering { data object Sending : Answering; data object Taken : Answering; data class Failed(val why: String) : Answering }

class ChatModel(val id: String) {
    var loaded by mutableStateOf(false); private set
    var meta by mutableStateOf(ChatMeta(id)); private set
    var state by mutableStateOf(ChatState()); private set
    val boxes = mutableStateListOf<ItemBox>()
    var todos by mutableStateOf(TaskRows.whole(null)); private set
    var done by mutableStateOf(TaskRows.whole(null)); private set
    /** Messages before the first one here, still on the computer. */
    var earlier by mutableIntStateOf(0); private set
    /** They're on their way. */
    var fetching by mutableStateOf(false)
    var seq = 0L; private set
    /** Words still come out: `reveal` has something to do. */
    var writing by mutableStateOf(false); private set
    /** It's on the screen. What comes while it isn't is there at once. */
    var seen = false
        set(on) {
            field = on
            if (!on) { gone = emptySet(); boxes.forEach { if (it.moving) it.finish() }; writing = false }
        }
    /** How many things have come that the person doesn't wait for: nothing on the screen moves for them. */
    var unasked by mutableIntStateOf(0); private set
    /** Questions answered or put away here, before the computer says so; and those that went by themselves while they were looked at. */
    var answeredHere by mutableStateOf(emptySet<String>()); private set
    var gone by mutableStateOf(emptySet<String>()); private set
    /** Answers to requests, by the request's item: shown as done only once the computer has said so (Confirmed.swift). */
    val answering = mutableStateMapOf<String, Answering>()
    private fun settle() { answering.keys.filter { k -> item(k)?.asksNow == false }.forEach(answering::remove) }
    fun answered(id: String, really: Boolean = true) { answeredHere = if (really) answeredHere + id else answeredHere - id }

    /** Messages from here the computer hasn't said it has: on their way, or not sent. The chat whole, coming meanwhile, doesn't have them. */
    private val unsent = HashSet<String>()
    /** A message the person sends: shown at once. Its ID is LOCAL and the number it's sent under. */
    fun add(local: Item) { unsent += local.id; boxes += ItemBox(local, true) }
    fun taken(local: String) { unsent -= local }
    fun has(id: String) = at(id) >= 0
    fun item(id: String) = at(id).let { if (it >= 0) boxes[it].item else null }
    /** What the person did, before the computer says so, or back again. */
    fun change(item: Item) { val i = at(item.id); if (i >= 0) boxes[i].put(item, seen) }
    fun remove(id: String) { val i = at(id); if (i >= 0) boxes.removeAt(i) }

    /** False: it doesn't follow what's here, so the chat has to be asked for whole again. */
    fun apply(p: ChatPush): Boolean {
        when (p) {
            is ChatPush.Snap -> {
                val old = boxes.associateBy { it.id }
                val now = p.boxes.distinctBy { it.id }.map { b -> old[b.id]?.takeIf { it.item.kind == b.item.kind }?.also { it.put(b.item, seen) } ?: b }
                val there = p.boxes.mapTo(HashSet()) { it.id }
                val mine = boxes.filter { it.id in unsent && "u-" + it.id.removePrefix(LOCAL) !in there }
                boxes.clear(); boxes.addAll(now); boxes.addAll(mine)
                meta = p.meta; state = p.state; todos = p.todos; done = p.done; earlier = p.earlier; seq = p.seq; loaded = true
                // What it says of a request it has answered counts; an answer on its way or not sent stays
                answering.filterValues { it == Answering.Taken }.keys.forEach(answering::remove); settle()
            }
            is ChatPush.Events -> for (e in p.all) { if (e.seq <= seq) continue; if (!take(e)) return false; seq = e.seq }
        }
        writing = seen && boxes.any { it.moving }
        return true
    }

    private fun at(id: String): Int { for (i in boxes.indices.reversed()) if (boxes[i].id == id) return i; return -1 }

    private fun take(e: ChatPush.Event): Boolean {
        when (e.op) {
            "put" -> e.item?.let { item ->
                // The computer has a message sent from here: it takes its place
                val i = at(item.id).let { if (it < 0 && item.id.startsWith("u-")) at(LOCAL + item.id.drop(2)) else it }
                if (i >= 0 && boxes[i].id != item.id) { unsent -= boxes[i].id; boxes[i] = ItemBox(item, true); return@let }
                if (i < 0 && !state.works && item.fold == null && item.parent == null && item.kind != "turn" && item.kind != "thinking") unasked++
                if (i < 0) boxes += ItemBox(item, !seen || item.kind != "text" && item.kind != "thinking")
                else if (boxes[i].item.kind == item.kind) boxes[i].put(item, seen) else boxes[i] = ItemBox(item, true)
                if (item.kind == "ask" && !item.asksNow) answering -= item.id
            }
            "append" -> at(e.id).let { if (it >= 0) boxes[it].append(e.field, e.add, seen) }
            "del" -> at(e.id).let { if (it >= 0) boxes.removeAt(it) }
            "meta" -> e.meta?.let { m ->
                if (seen) gone = gone + meta.questions.map { it.id }.filter { q -> q !in answeredHere && m.questions.none { it.id == q } } - m.questions.map { it.id }.toSet()
                meta = m
            }
            "state" -> e.state?.let { state = it }
            "todos" -> { todos = TaskRows.whole(e.todos); done = TaskRows.whole(e.done) }
            "todos+" -> { val t = todos.changed(e.todos); val d = done.changed(e.done); if (t == null || d == null) return false; todos = t; done = d }
        }
        return true
    }

    /** The computer has taken another model; which one it really runs is known with its next answer. */
    fun picked(p: ModelPick) { meta = meta.copy(model = p.model, effort = p.effort, engine = Engine.running(p.model).tag, modelId = meta.modelId.takeIf { p.model == meta.model.orEmpty() }) }

    /** The part before what's here. */
    fun before(items: List<ItemBox>, left: Int) {
        val first = boxes.indexOfFirst { it.item.hasId }
        if (first > 0) boxes.removeRange(0, first) // without an ID to ask by: they come again at the end of this part
        val here = boxes.mapTo(HashSet()) { it.id }
        boxes.addAll(0, items.filter { it.id !in here }.distinctBy { it.id }) // one ID twice would be the end of the list
        earlier = left
    }

    /** Messages after the last one here, of a piece of a chat only. */
    var later by mutableIntStateOf(0); private set
    /** A piece of a chat, to read: around an item (ChatPiece). */
    fun piece(items: List<ItemBox>, of: ChatMeta, tasks: TaskRows, gone: TaskRows, before: Int, after: Int) { boxes.clear(); boxes.addAll(items.distinctBy { it.id }); meta = of; todos = tasks; done = gone; earlier = before; later = after; loaded = true }
    /** The part after what's here. */
    fun after(items: List<ItemBox>, left: Int) {
        val last = boxes.indexOfLast { it.item.hasId }
        if (last >= 0 && last < boxes.lastIndex) boxes.removeRange(last + 1, boxes.size)
        val here = boxes.mapTo(HashSet()) { it.id }
        boxes.addAll(items.filter { it.id !in here }.distinctBy { it.id })
        later = left
    }

    fun reveal(dt: Double, fade: Boolean) {
        var any = false
        for (i in boxes.indices.reversed()) { val b = boxes[i]; if (b.moving) { b.reveal(dt, fade); any = any || b.moving } }
        writing = any
    }

    // What's shown

    fun children(tool: String?) = if (tool == null) emptyList() else boxes.filter { it.item.parent == tool }
    fun task(id: String) = todos.rows.firstOrNull { it.id == id } ?: done.rows.firstOrNull { it.id == id }

    val exchanges by derivedStateOf {
        val out = ArrayList<Exchange>(); var i = 0
        while (i < boxes.size) {
            val q = boxes[i]
            if (!q.item.asksChat) { i++; continue }
            var end = i + 1
            while (end < boxes.size && boxes[end].item.let { it.kind != "fresh" && !it.asksChat && (it.kind != "turn" || it.quiet) }) end++
            val turn = boxes.getOrNull(end)?.takeIf { it.item.kind == "turn" }
            // The turn says that it was about this alone: what the person sent meanwhile was taken after it.
            val whole = turn?.item?.about == q.id
            var said = false; var joined = false; val inside = ArrayList<ItemBox>()
            for (b in boxes.subList(i + 1, end)) {
                val it = b.item
                if (it.fold == q.id) inside += b
                if (it.kind == "user" && it.state != "queued" && it.state != "sending" && !it.isNudge && !whole) { joined = true; break }
                if (it.kind == "text" && it.parent == null) said = true
            }
            if (turn != null && turn.item.fold == q.id) inside += turn
            out += Exchange(q, inside, when {
                joined -> Exchange.Stand.Joined
                turn != null -> if (!turn.item.error.isNullOrEmpty() || !said) Exchange.Stand.Silent else Exchange.Stand.Answered
                else -> if (end < boxes.size || !state.busy) Exchange.Stand.Silent else Exchange.Stand.Answering
            }, turn?.item?.at)
            i = end
        }
        out
    }

    val newsTurns by derivedStateOf {
        boxes.indices.filter { boxes[it].item.isNews }.map { i ->
            val news = boxes[i]; val near = cardsAbove(i); val inside = ArrayList<ItemBox>(); var ended = false
            for (b in boxes.subList(i + 1, boxes.size)) {
                if (b.item.kind == "fresh" || b.item.kind == "user" && b.item.state != "queued" && b.item.state != "sending") { ended = true; break }
                if (b.item.fold == news.id) inside += b
                if (b.item.kind == "turn") { ended = true; break }
            }
            NewsTurn(news, news.item.news.orEmpty().filter { it.key == null || it.key !in near }, inside, !ended && state.busy)
        }
    }

    private fun cardsAbove(i: Int): Set<String> {
        val keys = HashSet<String>()
        for (k in i - 1 downTo 0) {
            val it = boxes[k].item
            if (it.kind == "task") it.todo?.key?.let(keys::add) else if (it.kind != "notice" && it.kind != "thinking" && !it.quiet) break
        }
        return keys
    }

    /** The rows of the chat: without subagents' steps, what's folded into cards and what has nothing to show. */
    val visible by derivedStateOf {
        val empty = newsTurns.filter { it.isEmpty }.map { it.news.id }
        rows(boxes.filter { it.item.fold == null && it.id !in empty })
    }

    /** One thing in the feed: an item, or several after each other that make one row (thinking, what the app doesn't know). */
    class Row(val run: List<ItemBox>) {
        val box get() = run[0]
        val item get() = run[0].item
        override fun equals(other: Any?) = other is Row && other.run == run
        override fun hashCode() = run.hashCode()
    }

    fun rows(of: List<ItemBox>): List<Row> {
        val out = ArrayList<Row>()
        for (b in of) {
            val it = b.item
            if (it.parent != null || it.quiet) continue
            val last = out.lastOrNull()
            if (last != null && (it.kind == "thinking" && last.item.kind == "thinking" || it.isUnknown && last.item.isUnknown)) out[out.lastIndex] = Row(last.run + b)
            else {
                if (last != null && !worth(last)) { out.removeAt(out.lastIndex); val l = out.lastOrNull(); if (it.isUnknown && l?.item?.isUnknown == true) { out[out.lastIndex] = Row(l.run + b); continue } }
                out += Row(listOf(b))
            }
        }
        if (out.lastOrNull()?.let(::worth) == false) out.removeAt(out.lastIndex)
        return out
    }

    /** Thinking without words is worth a row only from 10 s; while it goes on the chat's end says so. */
    private fun worth(r: Row) = r.item.kind != "thinking" || r.run.any { !it.item.text.isNullOrEmpty() } || r.run.last().item.state != "streaming" && r.run.sumOf { it.item.durationMs ?: 0 } >= 10_000

    /** Its question is still to be answered; the computer keeps them. */
    fun open(box: ItemBox) = meta.questions.firstOrNull { it.id == box.id && it.id !in answeredHere }

    /** No message of the person's, other answer or new session after it. */
    /** The chat's last answer, if nothing has been said since. */
    private val ended get() = if (state.works) null else boxes.lastOrNull { it.item.kind != "notice" && it.item.kind != "task" && !it.item.isUnknown }?.item?.takeIf { it.kind == "turn" }
    /** A limit broke it off, so another agent can take it up. */
    fun canContinue(item: Item) = item.limit && ended?.id == item.id
    /** The server's end broke it off: it goes on when the person says so. */
    fun wasCut(item: Item) = item.cut && ended?.id == item.id
    /** It broke off since its agent was signed out. */
    val brokeOffSignedOut get() = ended?.let { signedOut(it.signin, it.error) } != null

    fun isLastWord(box: ItemBox): Boolean {
        for (i in boxes.indices.reversed()) {
            if (boxes[i] === box) return true
            val it = boxes[i].item
            if (it.parent == null && it.fold == null && !it.asksChat && (it.kind == "user" || it.kind == "text" || it.kind == "fresh")) return false
        }
        return false
    }

    /** The whole answer a turn's end closes, as Markdown, without tools and thinking. */
    fun answer(end: ItemBox): String {
        val out = ArrayDeque<String>()
        for (i in boxes.indexOf(end) - 1 downTo 0) {
            val it = boxes[i].item
            if (it.kind == "user" || it.kind == "turn") break
            if (it.kind == "text" && it.parent == null) said(boxes[i]).let { t -> if (t.isNotEmpty()) out.addFirst(t) }
        }
        return out.joinToString("\n\n")
    }

    /** All its words but the ready answers. */
    fun said(box: ItemBox) = (Closing.of(box.item)?.let { c -> listOfNotNull(c.rest.ifEmpty { null }, c.question).joinToString("\n\n") } ?: box.text).trim()
}
