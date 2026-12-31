package ai.semenov.hegemon

import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.text.TextRange
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.put
import java.io.IOException
import java.util.UUID

/** A field one writes a message in. It lives outside the screen, which Android builds anew whenever the phone is turned; what's in it is on the disk. */
class Field(private val world: World, val store: Store, private val box: String) {
    val state = TextFieldState()
    val dictation = Dictation(world, store, this)
    private val computer = store.computer.id
    val text get() = state.text.toString()
    private var kept = Draft()
    private var read = false
    /** What was here is on its way to a safer place. */
    private var leaving = false

    init { world.scope.launch {
        val d = world.drafts.of(computer, box); val typed = text
        kept = d; read = true
        // What was typed in the instant before the last draft was read comes after it
        if (d.text.isNotEmpty()) state.setTextAndPlaceCursorAtEnd(if (typed.isEmpty()) d.text else d.text + "\n\n" + typed) else typed()
    } }

    /** The text has changed, or may have. */
    fun typed() { val now = whole; if (read && now != kept.text && !(leaving && now.isEmpty())) keep(Draft(now)) }
    /** With what's being dictated: Android may end the app before it's all there. */
    private val whole get() = dictation.let { if (it.active && it.heard.isNotEmpty()) it.splice.text(it.splice.fit(it.heard)).first else text }

    /** What was dictated goes in, and the cursor after it. Nothing heard changes nothing: what was selected stays. */
    fun said(words: String, at: Splice) {
        if (words.isNotEmpty()) at.text(at.fit(words)).let { (all, end) -> state.edit { replace(0, length, all); selection = TextRange(end) } }
        typed()
    }
    private fun keep(d: Draft) { kept = d; world.drafts.keep(computer, box, d) }

    /** Empties the field and gives what was in it, null if it was nothing. The disk keeps it until `sent`. */
    fun take(): String? = text.trim().ifEmpty { null }?.also { leaving = true; state.clearText() }
    /** What was taken is safe elsewhere. */
    fun sent() { leaving = false; typed() }

    /** The `client_id` for what's in the field: the same as the last time while the words are the same. */
    fun number(): String { typed(); return kept.tried ?: UUID.randomUUID().toString().also { keep(kept.copy(tried = it)) } }
}

/**
 * A chat that's open: what the computer sends of it goes into `model`, what the person does goes to the computer. It belongs to the store, so a phone
 * that's turned, or a page over it, changes nothing.
 */
class OpenChat(val id: String, private val store: Store, private val world: World) : ChatFeed, Pictures {
    val model = ChatModel(id)
    val field = Field(world, store, id)
    /** Why there's nothing to show. */
    var refused by mutableStateOf<String?>(null); private set
    /** On the screen, the app in front: what comes is read. */
    var front = false
        set(on) { field = on; if (on && model.loaded) read() }
    /** The whole is asked for: changes that still come belong to what was before. */
    private var whole = false
    internal var pages = 0
    internal var closing: Job? = null

    private val computer get() = store.computer.id

    /** There may be no connection, and what couldn't be sent is seen all the same. */
    init { world.outbox.of(computer, id).forEach { model.add(it.item) } }

    // What comes

    override val after get() = if (whole) 0 else model.seq

    override suspend fun take(message: JsonObject) {
        val p = withContext(world.work) { ChatPush.read(message) } ?: return
        if (p is ChatPush.Snap) whole = false else if (whole) return
        if (!model.apply(p)) return askWhole()
        refused = null
        for (m in world.outbox.of(computer, id)) if (model.has("u-" + m.id)) world.outbox.got(m.id)
        if (front && (p is ChatPush.Snap || p is ChatPush.Events && p.all.any { it.op == "put" && it.item?.kind == "turn" })) read()
    }
    override fun refused(e: ServerError) { refused = e.shown }

    private fun askWhole() { if (!whole) { whole = true; store.again(id, this) } }

    private fun read() { store.quietly { call("POST", "/api/chats/$id/read") } }

    // What's sent

    val asks get() = model.meta.questions.filter { it.id !in model.answeredHere }
    private fun inSight(q: OpenQuestion) = model.boxes.firstOrNull { it.id == q.id }?.let(model::isLastWord) == true

    /** What's in the field. */
    fun send() { say(field.take() ?: return) { field.sent() } }
    fun reply(box: ItemBox, words: String) { say(words, asks.firstOrNull { it.id == box.id } ?: return) }

    private fun say(text: String, answers: OpenQuestion? = null, kept: () -> Unit = {}) {
        // Words right under a question may answer it: whether they do, the agent sees
        val q = if (text.startsWith("/")) null else answers ?: asks.firstOrNull(::inSight)
        val m = Unsent(UUID.randomUUID().toString(), computer, id, text, System.currentTimeMillis(), q?.id, answers != null, answers?.takeUnless(::inSight)?.text)
        if (answers != null) model.answered(answers.id)
        model.add(m.item)
        world.outbox.send(m, store, kept)
    }

    internal fun taken(m: Unsent) = model.taken(m.local)
    internal fun missed(m: Unsent) { if (model.has(m.local)) askWhole() }
    internal fun notSent(m: Unsent) {
        if (model.has("u-" + m.id)) return
        model.change(m.item)
        if (m.tapped) m.question?.let { model.answered(it, false) }
    }

    /** Only the person's own words that didn't go; whether they're still here, or the computer has them and its agent doesn't. */
    fun canSendAgain(it: Item) = it.kind == "user" && it.state == "failed" && it.from == null && (it.id.startsWith("u-") || isHere(it))
    fun isHere(it: Item) = it.id.startsWith(LOCAL) && world.outbox[it.id.removePrefix(LOCAL)] != null

    fun sendAgain(it: Item) {
        if (it.id.startsWith(LOCAL)) {
            val m = world.outbox.again(it.id.removePrefix(LOCAL), store) ?: return
            if (m.tapped) m.question?.let { q -> model.answered(q) }
            model.remove(it.id); model.add(m.item)
        } else {
            model.change(it.copy(state = "sending"))
            // It has all of it, and puts it at the chat's end itself
            store.act { try { call("POST", "/api/chats/$id/messages", buildJsonObject { put("text", it.text.orEmpty()); put("client_id", it.id.removePrefix("u-")) }, 40_000) }
                catch (e: IOException) { if (model.item(it.id)?.state == "sending") model.change(it.copy(error = e.shown)) } }
        }
    }
    fun remove(it: Item) { world.outbox.got(it.id.removePrefix(LOCAL)); model.taken(it.id); model.remove(it.id) }

    private var stopping = false
    fun stop() {
        if (stopping) return
        stopping = true
        store.act { try { call("POST", "/api/chats/$id/interrupt", timeout = 40_000) } catch (e: IOException) { if (model.state.works) throw e } finally { stopping = false } }
    }

    /** Leaves a question unanswered. */
    fun putAway(box: ItemBox) {
        model.answered(box.id)
        store.act { try { call("POST", "/api/chats/$id/question", buildJsonObject { put("id", box.id) }) } catch (e: IOException) { model.answered(box.id, false); throw e } }
    }

    /** To a permission or the agent's own questions. One that had got there after all isn't applied twice, so it can be sent again. */
    fun answer(ask: Item, allow: Boolean, answers: Map<String, String>?) {
        val request = ask.requestId ?: return; val way = model.answering
        if (way[ask.id].let { it == Answering.Sending || it == Answering.Taken }) return
        way[ask.id] = Answering.Sending
        // Its item may be there first: nothing is awaited any more then
        fun now(a: Answering) { if (way[ask.id] == Answering.Sending) way[ask.id] = a }
        store.act { try {
            call("POST", "/api/chats/$id/answer", buildJsonObject {
                put("request_id", request); put("allow", allow)
                if (answers != null) put("answers", JsonObject(answers.mapValues { JsonPrimitive(it.value) }))
            }, 40_000)
            now(Answering.Taken)
        } catch (e: IOException) { now(Answering.Failed(e.shown)) } }
    }

    // What's fetched

    /** The part before what's here; `placing` puts it in and keeps in its place what's read. */
    fun earlier(placing: (() -> Unit) -> Unit) {
        val first = model.boxes.firstOrNull { it.item.hasId && !it.id.startsWith(LOCAL) }?.id ?: return
        if (model.fetching || model.earlier == 0) return
        model.fetching = true
        store.act { try {
            val b = call("GET", "/api/chats/$id/earlier?before=" + encoded(first), timeout = 40_000)
            val items = withContext(world.work) { b.all("items").map { ItemBox(Item.read(it), true) } }
            placing { model.before(items, ((b as? JsonObject)?.get("earlier") as? JsonPrimitive)?.intOrNull ?: 0) }
        } finally { model.fetching = false } }
    }

    override suspend fun of(item: String, n: Int) = picture("image?item=${encoded(item)}&n=$n")
    override suspend fun file(item: String, src: String) = picture("picture?item=${encoded(item)}&src=${encoded(src)}")
    private suspend fun picture(what: String): ByteArray = try {
        (store.call("GET", "/api/chats/$id/$what", timeout = 40_000) as? JsonObject)?.bytes("data") ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
    } catch (e: PictureTrouble) { throw e } catch (e: IOException) { throw PictureTrouble(e.shown) }
}

/** A chat before its first message: a project's, a new one's, the one over all, a topic. The words stay in the field until the chat is there. */
class Beginning(val what: Route, private val store: Store, world: World) {
    private val project = when (what) { is Route.Draft -> what.project; Route.GeneralDraft -> "*planning"; else -> "*topic" }
    val field = Field(world, store, "new:$project")
    var sending by mutableStateOf(false); private set
    var error by mutableStateOf<String?>(null); private set
    /** The chat's ID. */
    var made by mutableStateOf<String?>(null); private set

    fun send() {
        val text = field.text.trim().ifEmpty { return }
        if (sending) return
        sending = true; error = null
        val number = field.number()
        store.act {
            try {
                val row = call("POST", if (what == Route.NewTopic) "/api/topics" else "/api/chats", buildJsonObject {
                    put("text", text); put("client_id", number)
                    if (what != Route.NewTopic) { put("project", project); put("create", what is Route.Draft && what.create); put("idea", what is Route.Draft && project.isEmpty()) }
                }, 40_000)
                val id = (row as? JsonObject)?.text("id") ?: throw RelayError.Protocol("no chat")
                field.take(); field.sent()
                made = id
            } catch (e: IOException) { error = e.shown } finally { sending = false }
        }
    }
}
