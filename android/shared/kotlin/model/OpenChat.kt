package ai.semenov.hegemon

import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.text.TextRange
import java.io.IOException
import java.util.UUID
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.put

/** A field one writes a message in, with what's attached. It lives outside the screen, which Android builds anew whenever the phone is turned; what's in it is on the disk, but for secrets. */
class Field(private val world: World, val store: Store, private val box: String) {
    val state = TextFieldState()
    val dictation = Dictation(world, store, this)
    private val computer = store.computer.id
    val text get() = state.text.toString()
    /** What the words answer, over them. */
    val quotes = mutableStateListOf<Quote>()
    /** A quote has come: the field wants the keyboard. */
    var wanted by mutableStateOf(false)
    val enclosed = mutableStateListOf<Enclosure>()
    val secrets = mutableStateListOf<Hidden>()
    /** The model picked for a chat that isn't there yet. */
    var pick by mutableStateOf<ModelPick?>(null); private set
    /** How many are still being copied here: until then nothing is sent. */
    var coming by mutableIntStateOf(0)
    /** What couldn't be attached, and why. */
    var trouble by mutableStateOf<String?>(null)
    private var kept = Draft()
    private var read = false
    /** What was here is on its way to a safer place. */
    private var leaving = false

    /** So many pictures more. */
    val room get() = Enclosure.PICTURES - enclosed.count { it.picture }
    /** Whether a secret here can be for this project only or for all: what's said over all the projects is for all anyway. */
    val sharesSecrets get() = store.keepsSecrets && box != "new:*planning" && store.list?.general?.id != box
    /** Nothing to send: a quote alone says nothing. */
    val nothing get() = state.text.isBlank() && enclosed.isEmpty() && secrets.isEmpty()
    val empty get() = nothing && quotes.isEmpty() && coming == 0
    /** What goes: the words after what they answer. */
    val message get() = Quote.join(quotes, text.trim())

    init { world.scope.launch {
        val d = world.drafts.of(computer, box); val typed = text
        kept = d; read = true
        // What was typed in the instant before the last draft was read comes after it
        val (over, words) = Quote.split(d.text)
        if (words.isNotEmpty()) state.setTextAndPlaceCursorAtEnd(if (typed.isEmpty()) words else words + "\n\n" + typed)
        quotes.addAll(0, over.filter { it !in quotes })
        enclosed.addAll(0, d.enclosed)
        if (pick == null) pick = d.pick
        typed()
    } }

    /** Something in it has changed, or may have. */
    fun typed() {
        val now = whole
        if (!read || leaving && now.isEmpty() && enclosed.isEmpty()) return
        val same = now == kept.text && enclosed.toList() == kept.enclosed
        if (!same || pick != kept.pick) keep(Draft(now, kept.tried.takeIf { same }, enclosed.toList(), pick))
    }
    /** With what's being dictated: Android may end the app before it's all there. */
    private val whole get() = Quote.join(quotes, dictation.let { if (it.active && it.heard.isNotEmpty()) it.splice.text(it.splice.fit(it.heard)).first else text })

    /** What was dictated goes in, and the cursor after it. Nothing heard changes nothing: what was selected stays. */
    fun said(words: String, at: Splice) {
        if (words.isNotEmpty()) at.text(at.fit(words)).let { (all, end) -> state.edit { replace(0, length, all); selection = TextRange(end) } }
        typed()
    }
    private fun keep(d: Draft) { kept = d; world.drafts.keep(computer, box, d) }

    fun add(e: Enclosure) {
        if (e.picture && room == 0) { trouble = Enclosure.tooMany; return world.dropEnclosed(listOf(e)) }
        enclosed += e; typed()
    }
    fun remove(e: Enclosure) { if (enclosed.remove(e)) { typed(); world.dropEnclosed(listOf(e)) } }
    fun addSecret(s: String, shared: Boolean = false) { secrets += Hidden(s, shared); forgetNumber() }
    fun removeSecret(n: Int) { if (n in secrets.indices) secrets.removeAt(n); forgetNumber() }
    private fun forgetNumber() { if (read && kept.tried != null) keep(kept.copy(tried = null)) }
    fun quote(q: Quote) { if (q !in quotes) quotes += q; wanted = true; typed() }
    /** A place of a site, with its picture: one at a time, in the stead of `old`. The words stay. Null: no place any more. */
    fun place(q: Quote?, picture: Enclosure?, old: Enclosure?) {
        quotes.clear(); if (q != null) quotes += q
        if (old != null && enclosed.remove(old)) world.dropEnclosed(listOf(old))
        if (picture != null) add(picture) else typed()
    }
    fun unquote(q: Quote) { quotes -= q; typed() }
    fun choose(p: ModelPick) { pick = p; typed() }

    class Taken(val text: String, val enclosed: List<Enclosure>, val secrets: List<Hidden>)
    /** Empties the field and gives what was in it, null if it was nothing. The disk keeps it until `sent`. */
    fun take(): Taken? {
        if (nothing) return null
        val t = Taken(message, enclosed.toList(), secrets.toList())
        leaving = true; state.clearText(); quotes.clear(); enclosed.clear(); secrets.clear()
        return t
    }
    /** Puts words into it that the person goes on from: a task's number. */
    fun mention(words: String) { if (words !in text) { state.setTextAndPlaceCursorAtEnd(if (text.isBlank()) "$words " else text.trimEnd() + "\n\n$words "); typed() } }
    /** What was taken is safe elsewhere. */
    fun sent() { leaving = false; typed() }
    /** The computer has all that's in it: nothing of it is needed here any more. */
    fun done() { val t = take(); sent(); if (t != null) world.dropEnclosed(t.enclosed) }
    /** Comes back, before what's typed here. */
    fun putBack(t: Taken) {
        val (over, words) = Quote.split(t.text)
        dictation.precede(words)
        state.setTextAndPlaceCursorAtEnd(listOf(words, text).filter { it.isNotBlank() }.joinToString("\n\n"))
        quotes.addAll(0, over.filter { it !in quotes })
        enclosed.addAll(0, t.enclosed); secrets.addAll(0, t.secrets); typed()
    }

    /** The `client_id` for what's in the field: the same as the last time while that's the same. */
    fun number(): String { typed(); return kept.tried ?: UUID.randomUUID().toString().also { keep(kept.copy(tried = it)) } }
}

/**
 * A chat that's open: what the computer sends of it goes into `model`, what the person does goes to the computer. It belongs to the store, so a phone
 * that's turned, or a page over it, changes nothing.
 */
class OpenChat(val id: String, val store: Store, private val world: World) : ChatFeed, Pictures {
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
    init { world.outbox.of(computer, id).forEach { model.add(it.item); if (it.tapped && it.error == null && it.question != null) model.answered(it.question) } }

    // What comes

    override val after get() = if (whole) 0 else model.seq

    override suspend fun take(message: JsonObject) {
        val p = withContext(world.work) { ChatPush.read(message) } ?: return
        if (p is ChatPush.Snap) whole = false else if (whole) return
        if (!model.apply(p)) return askWhole()
        refused = null
        for (m in world.outbox.of(computer, id)) if (model.has("u-" + m.id)) { world.outbox.secrets(m).let { if (it.isNotEmpty()) world.outbox.keepHidden(m.id, it) }; world.outbox.got(m.id) }
        forgetRead()
        if (front && (p is ChatPush.Snap || p is ChatPush.Events && p.all.any { it.op == "put" && it.item?.kind == "turn" })) read()
    }
    override fun refused(e: ServerError) { refused = e.shown }

    private fun askWhole() { if (!whole) { whole = true; store.again(id, this) } }

    private fun read() { store.quietly { call("POST", "/api/chats/$id/read") } }

    // What's sent

    val asks get() = model.meta.questions.filter { it.id !in model.answeredHere }
    private fun inSight(q: OpenQuestion) = model.boxes.firstOrNull { it.id == q.id }?.let(model::isLastWord) == true

    /** The one that gets what's said here. Before the chat has come, the list knows. */
    val hears get() = comingModel?.let { Engine.running(it.model) } ?: if (model.loaded) model.meta.agent else store.hears(id)
    /** What carries the person's words waits for their consent; until then nothing of it has begun, and it may be asked for twice. */
    private fun agreed(then: () -> Unit) = store.agreed(hears, then)

    /** What's in the field; it stays there until it may go. */
    fun send() { if (!field.nothing) agreed { field.take()?.let { t -> say(t.text, enclosed = t.enclosed, secrets = t.secrets) { field.sent() } } } }
    fun reply(box: ItemBox, words: String) = agreed { asks.firstOrNull { it.id == box.id }?.let { say(words, it) } }

    private fun say(text: String, answers: OpenQuestion? = null, enclosed: List<Enclosure> = emptyList(), secrets: List<Hidden> = emptyList(), kept: () -> Unit = {}) {
        // Words right under a question may answer it: whether they do, the agent sees
        val q = if (text.startsWith("/")) null else answers ?: asks.firstOrNull(::inSight)
        val m = Unsent(UUID.randomUUID().toString(), computer, id, text, world.now(), q?.id, answers != null, answers?.takeUnless(::inSight)?.text, enclosed = enclosed, secrets = secrets.size)
        if (answers != null) model.answered(answers.id)
        model.add(m.item)
        world.outbox.send(m, store, secrets, kept)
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
    /** It's here, and the computer can't be reached now; it goes by itself. */
    fun waits(it: Item) = it.state == "sending" && it.id.startsWith(LOCAL) && world.outbox[it.id.removePrefix(LOCAL)]?.let { m -> m.waits || store.connection is Connection.Offline } == true
    override val busy get() = model.state.works
    fun isHere(it: Item) = it.id.startsWith(LOCAL) && world.outbox[it.id.removePrefix(LOCAL)] != null

    /** Why it can't go as it is: something of it isn't on this device any more. */
    fun lost(it: Item): String? {
        val m = world.outbox[it.id.removePrefix(LOCAL)]?.takeIf { _ -> it.id.startsWith(LOCAL) } ?: return null
        return if (world.outbox.lostSecrets(m)) tr("Secrets aren't kept on this device: attach it again.", "Секреты не хранятся на этом устройстве: приложите его снова.") else if (world.outbox.lostFiles(m)) Enclosure.gone else null
    }
    /** Back into the field, before what's typed there. */
    fun toField(it: Item) {
        val m = world.outbox[it.id.removePrefix(LOCAL)] ?: return
        val (here, gone) = m.enclosed.partition { e -> world.disk.enclosed(e.id).exists() }
        field.putBack(Field.Taken(m.text, here, world.outbox.secrets(m)))
        if (gone.isNotEmpty()) field.trouble = Enclosure.gone
        world.outbox.back(m.id); model.taken(it.id); model.remove(it.id)
    }

    fun sendAgain(it: Item) = agreed { if (model.item(it.id)?.state == "failed") goAgain(it) }
    private fun goAgain(it: Item) {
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

    // Taking one back (TakeBack.swift; docs/chat-ui.md, Take back)

    /** Those on their way back to the field, and why one didn't come. */
    val taking = mutableStateMapOf<String, Boolean>()
    val notTaken = mutableStateMapOf<String, String>()
    private fun number(it: Item) = it.id.removePrefix("u-")
    private fun forgetRead() { for (b in model.boxes) if (b.item.secrets != null && b.item.state != "queued" && b.id.startsWith("u-")) world.outbox.wasRead(number(b.item)) }
    /** A secret's value is on this device only for as long as it was sent from here and not read. */
    fun canTakeBack(it: Item) = it.takeable && it.state == "queued" && it.secrets.orEmpty().size == world.outbox.hidden(number(it)).size

    fun takeBack(it: Item) {
        if (!canTakeBack(it) || it.id in taking) return
        taking[it.id] = true; notTaken -= it.id
        store.act { try {
            // What was attached first: once the message is gone, nothing of it may be missing
            val with = enclosedOf(it)
            try { askBack(it) } catch (e: IOException) { world.dropEnclosed(with); throw e }
            field.putBack(Field.Taken(it.text.orEmpty(), with, world.outbox.hidden(number(it))))
            world.outbox.wasRead(number(it)); model.remove(it.id)
        } catch (e: ServerError) { notTaken[it.id] = if (e.code == "already_read") model.meta.agent.title.let { a -> tr("$a has read it already, it can't be taken back", "$a уже видит это сообщение, забрать нельзя") } else e.shown }
        catch (e: IOException) { notTaken[it.id] = e.shown } finally { taking -= it.id } }
    }
    /** Till the computer says yes or no: with the connection gone in between it may have done it, and the words would be nowhere. Asked again it says the same. */
    private suspend fun askBack(it: Item) { while (true) try { store.holding { store.call("POST", "/api/chats/$id/takeback", buildJsonObject { put("item", it.id) }) }; return } catch (e: RelayError) { if (!e.passes) throw e; delay(2_000) } }
    private suspend fun enclosedOf(it: Item): List<Enclosure> {
        val got = ArrayList<Enclosure>()
        try {
            it.images.orEmpty().forEachIndexed { n, small -> val b = of(it.id, n); got += withContext(world.writing) { val e = world.disk.enclose { o -> o.write(b) }; Enclosure(e, size = b.size.toLong(), thumb = small) } }
            for (f in it.files.orEmpty()) { val from = store.passed.get("/api/chats/$id/file?item=${encoded(it.id)}&src=${encoded(f.name)}")
                got += withContext(world.writing) { val e = world.disk.enclose { o -> from.inputStream().use { i -> i.copyTo(o) } }; Enclosure(e, f.name, f.size) } }
            return got
        } catch (e: IOException) { Log.add("couldn't take back what's attached: ${e.brief}"); world.dropEnclosed(got)
            throw RelayError.Refused(tr("What's attached couldn't be fetched. The message stays in the queue", "Не удалось получить вложения. Сообщение осталось в очереди")) }
    }

    /** The chat doesn't go on by itself once the limit is back. */
    var stopsWaiting by mutableStateOf(false); private set
    fun dontGoOn() { if (!stopsWaiting) { stopsWaiting = true; store.act { try { call("POST", "/api/chats/$id/dontgoon") } finally { stopsWaiting = false } } } }

    /** After signing in: what broke off for want of it goes on. The computer sees by itself whether there's something to take up. */
    fun goOn() = agreed { store.quietly { call("POST", "/api/chats/$id/goon") } }

    /** The person's tap under an answer that the server's end broke off. */
    fun goOnCut() = agreed { store.act { call("POST", "/api/chats/$id/goon") } }

    // The model

    /** Picked here, and the computer hasn't said yes yet. */
    var comingModel by mutableStateOf<ModelPick?>(null); private set
    val pick get() = comingModel ?: ModelPick(model.meta.model.orEmpty(), model.meta.effort.orEmpty())
    fun setModel(p: ModelPick) {
        if (p == pick) return
        // Another agent gets the whole conversation
        val gets = Engine.running(p.model)
        if (!store.consent.has(gets)) return store.agreed(gets) { setModel(p) }
        val was = model.meta.model.orEmpty(); val models = store.models
        // Only another level: what an error broke off isn't taken up for that
        val other = p.model != was && (models.of(p.model) == null || models.of(p.model) != models.of(was))
        comingModel = p
        store.act { try {
            call("PATCH", "/api/chats/$id", buildJsonObject { put("model", p.model); put("effort", p.effort); put("go_on", other) }, 40_000)
            if (comingModel === p) { comingModel = null; model.picked(p) }
        } catch (e: IOException) {
            if (comingModel !== p) return@act // another was picked since
            comingModel = null
            if (pick != p) problem = tr("The model wasn't changed", "Модель не сменилась") + fullStop + " " + e.shown // else only the answer was lost
        } }
    }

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

    /** To a permission or the agent's own questions. One that had got there after all isn't applied twice, so it can be sent again. Allow and Deny say nothing of the person's own. */
    fun answer(ask: Item, allow: Boolean, answers: Map<String, String>?) = if (answers == null) goAnswer(ask, allow, null) else agreed { goAnswer(ask, allow, answers) }
    private fun goAnswer(ask: Item, allow: Boolean, answers: Map<String, String>?) {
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

    override suspend fun of(item: String, n: Int): ByteArray {
        val m = if (item.startsWith(LOCAL)) world.outbox[item.removePrefix(LOCAL)] else return picture("image?item=${encoded(item)}&n=$n")
        val e = m?.enclosed?.filter { it.picture }?.getOrNull(n) ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
        return world.enclosed(e)
    }
    override val online get() = store.connection == Connection.Online
    /** Kept on the device: each comes from the computer once. */
    override suspend fun sent(item: String, n: Int): ByteArray {
        if (item.startsWith(LOCAL)) return of(item, n)
        val key = "$id/$item/$n"; val disk = world.disk; val computer = store.computer.id
        return withContext(world.io) { disk.picture(computer, key) } ?: picture("image?item=${encoded(item)}&n=$n&small=1").also { world.scope.launch(world.writing) { disk.keepPicture(computer, key, it) } }
    }
    override suspend fun file(item: String, src: String) = picture("picture?item=${encoded(item)}&src=${encoded(src)}")
    private suspend fun picture(what: String): ByteArray = try {
        (store.call("GET", "/api/chats/$id/$what", timeout = 40_000) as? JsonObject)?.bytes("data") ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
    } catch (e: PictureTrouble) { throw e } catch (e: IOException) { throw PictureTrouble(e.shown) }
}

/** A chat before its first message: a project's, a new one's, the one over all, a topic. The words stay in the field until the chat is there. */
class Beginning(val what: Route, private val store: Store, private val world: World) {
    private val project = when (what) { is Route.Draft -> what.project; Route.GeneralDraft -> "*planning"; else -> "*topic" }
    val field = Field(world, store, "new:$project")
    /** What it will start on: the choice made here, else the settings'. */
    val pick get() = field.pick ?: store.list?.start.let { ModelPick(it?.model.orEmpty(), it?.effort.orEmpty()) }
    var sending by mutableStateOf(false); private set
    var error by mutableStateOf<String?>(null); private set
    /** The chat's ID. */
    var made by mutableStateOf<String?>(null); private set

    fun send() {
        if (field.nothing) return
        store.agreed(field.pick?.let { Engine.running(it.model) } ?: store.starts) { go() }
    }
    private fun go() {
        if (sending || field.nothing) return
        val text = field.message; val with = field.enclosed.toList(); val secrets = field.secrets.toList(); val pick = field.pick
        sending = true; error = null
        val number = field.number()
        store.act {
            try {
                val row = holding { call("POST", if (what == Route.NewTopic) "/api/topics" else "/api/chats", JsonObject(enclosed(with, secrets) + buildJsonObject {
                    if (pick != null) { put("model", pick.model); put("effort", pick.effort) }
                    put("text", text); put("client_id", number)
                    if (what != Route.NewTopic) { put("project", project); put("create", what is Route.Draft && what.create); put("idea", what is Route.Draft && project.isEmpty()) }
                }), Store.patience(with)) }
                val id = (row as? JsonObject)?.text("id") ?: throw RelayError.Protocol("no chat")
                field.done()
                made = id
            } catch (e: IOException) { error = e.shown } finally { sending = false }
        }
    }
}
