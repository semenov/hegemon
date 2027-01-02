package app.lunokod

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.File
import java.io.IOException
import java.util.UUID
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.add
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonArray

/** What the computers' stores need of the world around; the tests give another. */
class World(
    val net: Net, val keys: Keys, val disk: Disk,
    /** The main thread's: all state that's shown changes there only. It outlives every screen. */
    val scope: CoroutineScope,
    /** Milliseconds that go on while the phone sleeps. */
    val clock: () -> Long,
    /** Unpacking and reading what came, never on the main thread. */
    val work: CoroutineDispatcher = Dispatchers.Default, val io: CoroutineDispatcher = Dispatchers.IO,
    val timing: RelayConnection.Timing = RelayConnection.Timing(),
    val line: () -> CoroutineDispatcher = { Dispatchers.Default.limitedParallelism(1) },
    val told: Told = object : Told {},
    /** What this phone can do for speech; the tests give another. */
    val phone: Phone = object : Phone {},
    val local: LocalNetwork = LocalNetwork(),
    /** A new one for each time it's opened. */
    var mic: () -> Mic = { throw MicTrouble("", "none") },
    /** How much sound that isn't text yet is kept in memory, in bytes. */
    val mostSound: Int = Dictation.most(Runtime.getRuntime().maxMemory()),
    /** Where files that came whole lie until another app has them (Passed). */
    val passed: File = File(System.getProperty("java.io.tmpdir"), "passed"),
    /** Not on the emulator and in tests of other things (Consent). */
    asksConsent: Boolean = true,
    installer: Installer = object : Installer {},
    /** The clock on the wall, for what outlives the app and a new start of the phone. */
    val now: () -> Long = System::currentTimeMillis,
) {
    /** What's written goes to the disk in its order: what's gone must not come back. */
    val writing = io.limitedParallelism(1)
    val outbox = Outbox(this)
    val drafts = Drafts(this)
    val speech = Speech(this)
    val consent = Consent(disk, asksConsent)
    val update = AppUpdate(this, installer)
    /** The one that has the microphone, or waits for its last words. */
    var dictating: Dictation? = null
    init { scope.launch(writing) { disk.sweepEnclosed(System.currentTimeMillis()) } }

    fun dropEnclosed(all: List<Enclosure>) { if (all.isNotEmpty()) scope.launch(writing) { disk.dropEnclosed(all) } }
    /** A picture, whole. */
    suspend fun enclosed(e: Enclosure): ByteArray = withContext(io) { try { disk.enclosed(e.id).readBytes() } catch (_: IOException) { throw PictureTrouble(Enclosure.gone) } }
}

sealed interface Connection {
    data object Online : Connection
    data object Connecting : Connection
    data class Offline(val trouble: Trouble) : Connection
}

/** Who shows an open chat. The store brings what comes about it, in order, and subscribes anew after each break; what it means is the chat's own matter. */
interface ChatFeed {
    /** The number of the last event it has, 0 for none: what was missed since comes. */
    val after: Long
    /** A `snap` or an `evs`, whole. The next one waits until it returns; called on the main thread, so read it elsewhere. */
    suspend fun take(message: JsonObject)
    /** The computer has no such chat, or doesn't give it. */
    fun refused(e: ServerError)
    /** Something is being done in it, so more is to come. */
    val busy: Boolean get() = false
}

/** One computer as the app knows it: the connection, held while it's on the screen, and what came over it (AppStore in Store.swift). */
class Store(val computer: Paired, private val world: World) {
    val update get() = world.update
    var connection by mutableStateOf<Connection>(Connection.Connecting); private set
    /** Null until it came, or was read from the disk. */
    var list by mutableStateOf<ListState?>(null); private set
    var projects by mutableStateOf<List<Project>?>(null); private set
    var models by mutableStateOf(Models(null)); private set
    /** What the server said of itself; null until it has. */
    var server by mutableStateOf<ServerInfo?>(null); private set
    /** Straight to the computer, past the relay: how it's connected now, or was the last time. */
    var direct by mutableStateOf(false); private set
    /** While another computer is on the screen: who waits here. Null if it doesn't answer. */
    var attention by mutableStateOf<Attention?>(null); private set
    /** Whether it has answered, or failed to, since the app started. */
    var asked by mutableStateOf(false); private set

    val sameAgain = SameAgain(world, computer.id)
    /** What of the inbox was answered here, before the computer says so. */
    var closedHere by mutableStateOf(emptySet<String>())
    /** What's in the inbox, and what of it waits for the person. */
    val inbox get() = list?.inbox.orEmpty().filter { it.id !in closedHere }
    val waiting get() = inbox.filter { it.waits }
    /** What a chat waits for, in its own words: the pink and the light say that it waits. */
    fun asks(c: ChatRow) = if (c.waiting) waiting.firstOrNull { it.chat == c.id }?.let { plainLine(it.asks) }?.ifEmpty { null } else null
    val fetched = Fetched(this) { Field(world, this, it) }

    val passed = Passed(this, world)
    private val gifts = HashMap<String, KeyGift>()
    /** The key an entry of the inbox asks for. */
    fun gift(entry: String, shared: Boolean) = gifts.getOrPut(entry) { KeyGift(this, entry, shared) }
    private val files = HashMap<String, ProjectFiles>()
    private var openFolders: Map<String, Set<String>>? = null
    /** One project's tree, the same one each time it's looked at. */
    fun files(project: String) = files.getOrPut(project) {
        val all = openFolders ?: world.disk.folders(computer.id).also { openFolders = it }
        ProjectFiles(this, project, all[project].orEmpty()) { open -> val next = openFolders.orEmpty() + (project to open); openFolders = next; world.scope.launch(world.writing) { world.disk.saveFolders(computer.id, next) } }
    }
    private var site: Pair<Route.Site, Site>? = null
    /** The one that's open. */
    fun site(r: Route.Site) = site?.takeIf { it.first == r }?.second ?: Site(this, r).also { site?.second?.close(); site = r to it; it.look() }
    fun leave(s: Site) { s.close(); if (site?.second === s) site = null }
    /** Sites that the browser of this computer shows: their pages stay open there when nobody looks at us, so they last as long as we do, each at its port. */
    private val stands = HashMap<SitePipe.Source, SitePipe>()
    internal suspend fun stand(source: SitePipe.Source, port: Int, lets: (java.net.Socket) -> Boolean): Int {
        val had = stands[source]; val p = had ?: SitePipe(another(), source) { _, _ -> }.also { stands[source] = it }
        // Of a page's project only the page itself is known: whether another port is its own is asked by the chat
        val chat = when (source) { is SitePipe.Source.Port -> source.chat; is SitePipe.Source.Page -> source.chat ?: projects?.firstOrNull { it.name == source.project }?.chat }
        val how = SitePipe.Standing(lets, { n -> chat != null && try { call("GET", "/api/site?chat=${encoded(chat)}&port=$n").read(Site.State.serializer())?.state == "running" } catch (_: IOException) { false } }) { why ->
            when (why) { "stopped" -> tr("The site isn't running. Open its link in Lunokod again.", "Сайт сейчас не запущен. Откройте ссылку на него в Lunokod ещё раз."); "refused" -> tr("This isn't this project's site", "Это не сайт этого проекта"); else -> RelayError.Lost().shown }
        }
        return try { p.stand(port, how) } catch (e: Exception) { if (had == null) { stands -= source; p.close() }; throw e }
    }
    /** One more connection, a site's own: a big file in it doesn't hold up the chats. */
    fun another() = RelayConnection(computer, world.keys, world.net, world.timing, world.clock, world.line(), world.io, place)
    val showsFiles get() = server?.can("files") == true

    /** What was asked for by a tap and didn't work, for the person; any page shows it. */
    var problem by mutableStateOf<String?>(null)
    /** The code for one more device, while its page is open. */
    var adding by mutableStateOf<AddingDevice?>(null)

    /** The network at home, and the leave to go into it. */
    val local get() = world.local
    val speech get() = world.speech
    val consent get() = world.consent
    val clock get() = world.clock()
    val linux get() = (list?.rest?.get("system") as? JsonPrimitive)?.contentOrNull == "linux"

    private val scope = CoroutineScope(world.scope.coroutineContext + SupervisorJob(world.scope.coroutineContext[Job]))
    private val place = Whereabouts(computer.id, world.disk)
    private val conn = RelayConnection(computer, world.keys, world.net, world.timing, world.clock, world.line(), world.io, place)
    private val feeds = LinkedHashMap<String, ChatFeed>()
    private var active = false
    /** Tied anew or forgotten: nothing goes by this one any more. */
    var over = false; private set
    private var connecting: Job? = null
    private var health: Job? = null
    private var lettingGo: Job? = null
    private var asking: Job? = null
    private var listAgain: Job? = null
    private var saving: Job? = null
    /** The connection on which everything is subscribed to. */
    private var subscribed = 0
    private var lostAt: Long? = null
    private var leftAt: Long? = null
    private var projectsAsked = 0
    private var projectsShown = 0
    private var projectsJson: JsonElement? = null
    private var modelsJson: JsonElement? = null
    /** How much of the person's is on its way outside the connection. */
    private var held = 0
    private var checking = false
    private var addressTold: PushAddress? = null
    private var telling: Job? = null
    private var pageTold: Pair<Int, Place>? = null

    /** What the disk had of its list is here, or it had nothing. */
    @Volatile var looked = false; private set

    /** The page on top here. The computer sends no notification about it while the app is in front, and what stood in the shade about it goes. */
    var page = Place()
        set(p) { if (p == field) return; field = p; tellPage() }

    init {
        scope.launch { try {
            val kept = withContext(world.io) { world.disk.list(computer.id) } ?: return@launch
            val (l, p) = withContext(world.work) { kept.obj("list")?.let(ListState::of) to kept.list("projects")?.readRows(Project.serializer()) }
            if (list == null) list = l
            if (projects == null && p != null) { projects = p; projectsJson = kept["projects"] }
            val m = withContext(world.work) { kept.list("models")?.readRows(ModelInfo.serializer()) }
            if (modelsJson == null && m != null) { models = Models(m); modelsJson = kept["models"] }
            if (server == null) server = kept["server"]?.read(ServerInfo.serializer())
            kept.obj("names")?.let { if (names.at == 0L) names = TaskNames().with(it) }
            showNames()
        } finally { looked = true } }
        scope.launch { for (e in conn.events) when (e) {
            is RelayConnection.Event.Push -> take(e.message)
            is RelayConnection.Event.Lost -> if (e.session >= subscribed) {
                if (connection == Connection.Online) connection = Connection.Connecting
                if (active) reconnect()
            }
            is RelayConnection.Event.On -> {
                direct = e.direct
                if (e.moved && active) reconnect() // it's connected all the while, only the subscriptions are made anew
            }
        } }
    }

    // Its life

    /** On the screen, the app in front. */
    fun start() {
        lettingGo?.cancel()
        if (!active) { // at once, not after the pause it was in, and what was wrong then may be over
            stopConnecting()
            if ((connection as? Connection.Offline)?.trouble.let { it != null && it != Trouble.Removed }) connection = Connection.Connecting
        }
        // Away for long: the socket is dead, or will turn out to be, and checking it would cost seconds. The clock says it also where the app was frozen meanwhile.
        if (leftAt?.let { world.clock() - it > linger } == true) conn.drop("back after a while") else if (!active) conn.back()
        leftAt = null
        active = true
        tellPage()
        reconnect()
        health?.cancel()
        health = scope.launch {
            var n = 0
            while (true) {
                world.outbox.expire(this@Store)
                delay(2_000)
                if (connection != Connection.Online) continue
                // An answer that has stopped in the middle: the agent thinks, or the way is dead
                if (feeds.values.any { it.busy }) conn.check(quiet = 8_000)
                if (++n % 7 == 0 && connection == Connection.Online) { loadServer(); conn.tryDirect(); world.outbox.goOn(this@Store) } // a dead connection turns out so
            }
        }
    }

    /**
     * Off the screen. Android may leave the process running, and everything would go on being sent to a screen that nobody looks at: a minute later the
     * socket is closed, or once what's on its way is through.
     */
    fun pause() {
        active = false
        leftAt = world.clock()
        health?.cancel()
        stopConnecting()
        tellPage()
        save(now = true)
        if (world.outbox.waiting) world.outbox.waits() // Android may end us before it's through
        letGo()
    }

    private fun letGo() {
        lettingGo?.cancel()
        lettingGo = scope.launch {
            delay(linger)
            while (conn.busy() || held > 0) delay(1_000)
            conn.drop("nobody looks")
        }
    }

    /** Another computer comes on the screen: nothing more is sent here, and the list is kept for the way back. */
    fun stepAside() {
        val was = connection == Connection.Online
        val chats = feeds.keys.toList()
        feeds.clear()
        val on = subscribed
        pause()
        if (was) scope.launch {
            try { for (path in listOf("/chats") + chats.map { "/chats/$it" }) if (!active) call("UNSUB", path, on = on) } catch (_: RelayError) {} catch (_: ServerError) {}
        }
    }

    /** Another computer is on the screen: how is it here? */
    fun askAttention() {
        if (active || asking?.isActive == true) return
        asking = scope.launch {
            attention = try { call("GET", "/api/version", timeout = 10_000).read(ServerInfo.serializer())?.attention } catch (_: RelayError) { null } catch (_: ServerError) { null }
            asked = true
            if (attention != null) tellAddress(again = false)
            if (!active) letGo()
        }
    }

    /** The phone is in another network, or in one again: the old socket leads nowhere, and there's no sense in waiting out the pause between two tries. */
    fun networkChanged() {
        conn.networkChanged()
        if (!active) return
        stopConnecting(forget = false)
        reconnect()
    }

    /** The network at home came or went, or the system lets us into it now. */
    fun nearChanged() { scope.launch { conn.nearChanged() } }

    /** Takes this device off the computer's list and ends (`Computers.forget`). */
    fun leave() {
        val key = try { world.keys.get(computer.id) } catch (_: Exception) { null }
        pause()
        saving?.cancel()
        lettingGo?.cancel()
        world.scope.launch {
            conn.keep(key) // by then it's deleted here
            try { conn.request("POST", "/api/unpair", timeout = 5_000) } catch (_: RelayError) {}
            end()
        }
    }

    /** Ends without a word: tied anew, there's another store for it. */
    fun end() { over = true; active = false; conn.close(); stands.values.forEach { it.close() }; stands.clear(); scope.cancel() }

    // Connecting

    /** Connects and subscribes, trying again until it works while it's on the screen. */
    private fun reconnect() {
        if (connecting?.isActive == true) return
        if (lostAt == null) lostAt = world.clock()
        connecting = scope.launch {
            var pause = 0L
            while (true) {
                var silent = false
                try {
                    subscribeAll()
                    lostAt = null
                    connection = Connection.Online
                    connecting = null
                    afterwards()
                    return@launch
                } catch (e: RelayError) {
                    val trouble = Trouble.of(e); silent = trouble == Trouble.Silent
                    if (trouble == Trouble.Removed || trouble == Trouble.OldApp || world.clock() - (lostAt ?: 0) >= hope) connection = Connection.Offline(trouble) // it stays while it goes on trying
                    if (trouble == Trouble.Removed) { connecting = null; return@launch }
                } catch (e: ServerError) { connection = Connection.Offline(Trouble.Other(RelayError.Refused(e.text))) }
                // The first time at once if it only broke. No longer than this: they may be looking, and the network comes back without a word
                if (pause == 0L && !silent) pause = 500
                delay(pause)
                pause = (pause * 2).coerceIn(500, 3_000)
            }
        }
    }

    private fun stopConnecting(forget: Boolean = true) {
        connecting?.cancel()
        connecting = null
        if (forget) lostAt = null
    }

    /** All of it on one connection: broken in the middle, it begins anew, or the list would stand still on one that only has the chat. */
    private suspend fun subscribeAll() {
        val session = conn.connect()
        call("SUB", "/chats", changes, 15_000, on = session)
        val done = HashSet<String>()
        while (true) { // one may be opened meanwhile
            val (id, feed) = feeds.entries.firstOrNull { it.key !in done } ?: break
            subscribe(id, feed, session)
            done += id
        }
        subscribed = session
    }

    private fun afterwards() {
        scope.launch {
            try { call("POST", "/api/device", buildJsonObject { put("kind", CLIENT); putJsonArray("can") { AppVersion.can.forEach { add(it) } } }) } catch (_: RelayError) {} catch (_: ServerError) {}
        }
        scope.launch { loadServer() }
        loadProjects()
        if (modelsJson == null) loadModels()
        world.outbox.goOn(this)
        world.speech.own.goOn(this)
        tellPage()
        scope.launch { tellAddress(again = true) }
    }

    // Notifications

    /** Where they go: on each connection, since a dead address is forgotten there. `again`: also if it's the one told last. */
    private suspend fun tellAddress(again: Boolean) {
        val a = world.told.address() ?: return
        if (!again && a == addressTold) return
        try {
            call("POST", "/api/push", buildJsonObject { put("kind", "google"); put("token", a.token); put("lang", a.lang) })
            addressTold = a
        } catch (_: RelayError) {} catch (_: ServerError) {}
    }
    /** The address is another, or the language; a computer that isn't connected hears of it when it is. */
    fun addressChanged() { if (connection == Connection.Online && active) scope.launch { tellAddress(again = false) } }

    /** One at a time, so that the last word is the last there too. Anew on each connection: a lost one takes its word back only when the loss is noticed. */
    private fun tellPage() {
        if (active) world.told.seen(computer.id, page)
        if (telling?.isActive == true) return
        telling = scope.launch {
            while (true) {
                val now = subscribed to if (active) page else Place()
                if (now == pageTold || now.first == 0) break
                try { call("POST", "/api/screen", buildJsonObject { now.second.chat?.let { put("chat", it) }; now.second.task?.let { put("task", it) }; now.second.entry?.let { put("entry", it) } }, on = now.first) } catch (_: RelayError) { break } catch (_: ServerError) {}
                pageTold = now
            }
        }
    }

    // Requests

    /** The answer's body; throws `RelayError` or `ServerError`. */
    suspend fun call(method: String, path: String, body: JsonObject? = null, timeout: Long = 20_000, on: Int? = null): JsonElement {
        val a = conn.request(method, path, body, timeout, on)
        if (a.status in 200..299) return a.body
        val said = a.body as? JsonObject
        throw ServerError(a.status, said?.text("code"), said?.text("error"), server)
    }

    /** Something asked for by a tap: it goes on when the screen is turned or left meanwhile, and `problem` says if it didn't work. */
    fun act(work: suspend Store.() -> Unit): Job = scope.launch { try { work() } catch (e: RelayError) { problem = e.shown } catch (e: ServerError) { problem = e.shown } }

    private suspend fun loadServer() {
        val s = try { call("GET", "/api/version", timeout = 8_000).read(ServerInfo.serializer()) ?: return } catch (_: RelayError) { return } catch (_: ServerError) { return }
        if (s == server) return
        server = s
        if (list != null) loadNames() // the first time the list is here before it's known that the computer tells them
        save()
        if (withContext(world.io) { place.learn(s.direct) }) conn.tryDirect(soon = true)
    }

    fun loadProjects() {
        val n = ++projectsAsked
        scope.launch {
            val came = try { call("GET", "/api/projects") } catch (_: RelayError) { return@launch } catch (_: ServerError) { return@launch }
            val read = withContext(world.work) { came.readRows(Project.serializer()) }
            if (n <= projectsShown) return@launch // a later one's answer was here first
            projectsShown = n
            projectsJson = came
            projects = read
            save()
        }
    }

    private var names = TaskNames()
    private var namesAsked: Job? = null
    /** Keys are random, so those of several computers lie side by side. */
    private fun showNames() { val all = Known.tasks + names.all(list?.tasks?.rows.orEmpty()); if (all != Known.tasks) Known.tasks = all }
    /** What's new, each time the whole list has come: then the connection is new. */
    private fun loadNames() {
        if (server?.can("task_names") != true || namesAsked?.isActive == true) return
        namesAsked = scope.launch {
            val came = try { call("GET", "/api/tasks/names?since=${names.at}") as? JsonObject } catch (_: RelayError) { null } catch (_: ServerError) { null }
            val next = names.with(came ?: return@launch)
            if (next.told == names.told && next.at == names.at) return@launch
            names = next; showNames(); save()
        }
    }
    /** The computer has no such task any more: its number again. */
    fun forgetName(key: String) { names = names.without(key); Known.tasks -= key; save() }

    private fun loadModels() { scope.launch {
        val came = try { call("GET", "/api/models") } catch (_: RelayError) { return@launch } catch (_: ServerError) { return@launch }
        val read = withContext(world.work) { came.readRows(ModelInfo.serializer()) }.ifEmpty { return@launch }
        modelsJson = came; models = Models(read)
        save()
    } }
    /** An agent's models that can be picked: none of one that isn't on the computer. */
    fun offered(e: Engine): List<ModelInfo> {
        val a = list?.agents?.find { it.engine == e }
        if (a?.state == "absent") return emptyList()
        return models.all.filter { it.on == e && !it.overflow }
    }

    // What goes with a message

    /** The connection stays while this is under way, also off the screen. */
    suspend fun <T> holding(work: suspend () -> T): T { held++; try { return work() } finally { held--; if (!active) letGo() } }

    /** Pictures inside the message, files around the connection, secrets as they are (docs/protocol.md, Files): the message's fields. */
    suspend fun enclosed(all: List<Enclosure>, secrets: List<Hidden>): Map<String, JsonElement> {
        val (pictures, files) = all.partition { it.picture }
        return buildMap {
            if (pictures.isNotEmpty()) put("images", JsonArray(pictures.map { p ->
                val data = try { world.enclosed(p) } catch (e: PictureTrouble) { throw RelayError.Refused(e.words) }
                withContext(world.work) { buildJsonObject { put("data", data.base64()); put("media_type", "image/jpeg"); put("thumb", p.thumb) } }
            }))
            if (files.isNotEmpty()) put("files", JsonArray(files.map { upload(it) }))
            if (secrets.isNotEmpty()) put("secrets", JsonArray(secrets.map { JsonPrimitive(it.value) }))
            secrets.indices.filter { secrets[it].shared }.let { if (it.isNotEmpty()) put("shared_secrets", JsonArray(it.map(::JsonPrimitive))) }
        }
    }

    private suspend fun upload(f: Enclosure): JsonObject {
        val at = world.disk.enclosed(f.id)
        if (withContext(world.io) { !at.exists() || at.length() != f.size }) throw RelayError.Refused(Enclosure.gone)
        suspend fun once(): JsonObject {
            val to = call("POST", "/api/uploads", buildJsonObject { put("size", f.size) }) as? JsonObject
            val id = to?.text("id"); val url = to?.text("url"); val token = to?.text("token")
            if (id == null || url == null || token == null) throw RelayError.Protocol("no place for a file")
            val key = Crypto.bytes(32)
            val (status, said) = world.net.put(url, token, f.size + Crypto.sealing) { out -> at.inputStream().use { Crypto.seal(it, out, key) } }
            if (status == 503) throw RelayError.Offline()
            if (status !in 200..299) throw RelayError.Refused(tr("Couldn't upload ${f.name}", "Не удалось загрузить ${f.name}") + (said?.text("error")?.let { ": " + ServerText.show(it) } ?: ""))
            return buildJsonObject { put("blob", id); put("key", key.base64()); put("name", f.name); put("size", f.size) }
        }
        // Another place the second time: the way may have changed meanwhile, home or out of it
        return try { once() } catch (e: RelayError) { if (e.passes) once() else throw e }
    }

    // Open chats

    fun open(id: String, feed: ChatFeed) {
        feeds[id] = feed
        if (connection != Connection.Online || connecting != null) return // it's subscribed to with the rest
        val on = subscribed
        scope.launch {
            try { subscribe(id, feed, on) } catch (e: RelayError) {
                Log.add("couldn't open a chat: ${e.brief}")
                if (active && feeds[id] === feed) { connection = Connection.Connecting; reconnect() }
            }
        }
    }

    /** `feed`: only if it's still this one that shows the chat. */
    fun close(id: String, feed: ChatFeed) {
        if (feeds[id] !== feed) return
        feeds.remove(id)
        if (connection != Connection.Online) return
        val on = subscribed
        scope.launch { try { if (id !in feeds) call("UNSUB", "/chats/$id", on = on) } catch (_: RelayError) {} catch (_: ServerError) {} }
    }

    /** The chat whole again: what came doesn't fit what the feed has. Its `after` has to be 0 by then. */
    fun again(id: String, feed: ChatFeed) { if (feeds[id] === feed) open(id, feed) }

    private suspend fun subscribe(id: String, feed: ChatFeed, on: Int) {
        try { call("SUB", "/chats/$id", buildJsonObject { put("after", feed.after); put("changes", true) }, 15_000, on) } catch (e: ServerError) { feed.refused(e) }
    }

    // Open chats' pages

    private val chats = HashMap<String, OpenChat>()
    private val beginnings = HashMap<Route, Beginning>()
    /** As any message of that chat, from another page: one that doesn't go through waits in the chat, with "Send again". `after`: it's on its way. */
    fun sayIn(chat: String, field: Field, after: () -> Unit) {
        if (!field.nothing) agreed(opened(chat)?.hears ?: hears(chat)) { field.take()?.let { t ->
            val m = Unsent(UUID.randomUUID().toString(), computer.id, chat, t.text, world.now(), enclosed = t.enclosed, secrets = t.secrets.size)
            opened(chat)?.model?.add(m.item)
            world.outbox.send(m, this, t.secrets) { field.sent() }
            after()
        } }
    }

    /** The one there is, or a new one, which gets something once its page is there (`enter`). */
    /** One of a question's, or its small one (docs/protocol.md). */
    suspend fun questionPicture(entry: String, id: String, small: Boolean): ByteArray = try {
        (call("GET", "/api/inbox/picture?id=${encoded(entry)}&p=${encoded(id)}" + if (small) "&small=1" else "", timeout = 60_000) as? JsonObject)?.bytes("data") ?: throw PictureTrouble(tr("Not available here", "Здесь недоступно"))
    } catch (e: PictureTrouble) { throw e } catch (e: IOException) { throw PictureTrouble(e.shown) }

    fun chat(id: String) = chats.getOrPut(id) { OpenChat(id, this, world) }
    fun opened(id: String) = chats[id]
    fun enter(c: OpenChat) { c.pages++; c.closing?.cancel(); chats[c.id] = c; if (feeds[c.id] !== c) open(c.id, c) }
    /** Its page is gone, maybe only because the phone was turned or another page lies over it: back soon, it's all there. */
    fun leave(c: OpenChat) {
        if (--c.pages > 0) return
        c.closing = scope.launch { delay(30_000); while (c.field.dictation.active && !c.field.dictation.stuck) delay(1_000); close(c.id, c); if (chats[c.id] === c) chats.remove(c.id) }
    }
    /** A chat before its first message; one that has become a chat is over. */
    fun beginning(what: Route) = beginnings[what]?.takeIf { it.made == null } ?: Beginning(what, this, world).also { beginnings[what] = it }

    /** Whether something written to this chat didn't go. */
    fun notSent(chat: String) = world.outbox.failed(computer.id, chat)
    /** The chat isn't there any more. */
    fun forgetUnsent(chat: String) = world.outbox.forget(computer.id, chat)

    /** What was shared from other apps and isn't there yet. */
    val shared get() = world.outbox.all.filter { it.place != null && it.computer == computer.id }
    fun shareAgain(m: Unsent, to: SharePlace? = null) { val e = hears(to ?: m.place ?: SharePlace.newTopic); agreed(e) { if (m.error != null) world.outbox.again(m.id, this, to?.copy(agent = e.tag)) else world.scope.launch { world.outbox.resume(this@Store) } } }
    fun dropShared(m: Unsent) { opened(m.chat)?.let { it.model.taken(m.local); it.model.remove(m.local) }; world.outbox.got(m.id) }

    /** Something nobody asked for by a tap: if it doesn't work, there's nothing to say. */
    fun quietly(work: suspend Store.() -> Unit) { scope.launch { try { work() } catch (_: RelayError) {} catch (_: ServerError) {} } }

    // What the computer sends

    private suspend fun take(m: JsonObject) {
        when (m.text("t")) {
            "list" -> {
                val l = withContext(world.work) { ListState.of(m) } ?: return Log.add("the list has no chats")
                list?.takeIf { checking && !working(l) }?.let { was -> Log.add("list check: ${if (was.json == l.json) "same" else "APART in ${apart(was, l)}"}, ${l.chats.all.size} chats, ${l.tasks.all.size} tasks") }
                checking = false
                show(l)
                loadNames()
            }
            "list+" -> {
                val was = list ?: return askList()
                if ((m.long("from") ?: 0) < was.rev) return // of a subscription since replaced: the list that came after has it
                val next = withContext(world.work) { was.changed(m) }
                if (next == null) { Log.add("a change of the list doesn't fit; asking for all of it"); return askList() }
                show(next)
                if (checks) check(next)
            }
            "snap", "evs" -> m.text("chat")?.let { feeds[it] }?.take(m)
        }
    }

    private fun show(l: ListState) {
        val was = list
        list = l
        if (was?.tasks != l.tasks) showNames()
        if (was?.waits != l.waits) l.waits?.let { world.told.waits(computer.id, it) }
        if (modelsJson == null || was?.rest?.get("models") != l.rest["models"]) loadModels()
        if (closedHere.isNotEmpty()) closedHere = l.inbox.mapNotNullTo(HashSet()) { e -> e.id.takeIf { it in closedHere } }
        // A folder came, went or was renamed there; or a chat did, or was pinned
        if (was == null || was.rest["projects"] != l.rest["projects"] || shape(was) != shape(l)) loadProjects()
        save()
    }
    private fun shape(l: ListState) = l.chats.rows.mapTo(HashSet()) { listOf(it.id, it.project, it.pinned, it.archived) }

    private fun askList() {
        if (listAgain?.isActive == true) return
        val on = subscribed
        listAgain = scope.launch { try { call("SUB", "/chats", changes, on = on) } catch (_: RelayError) { if (active && connection == Connection.Online && on == subscribed) reconnect() } catch (_: ServerError) {} }
    }

    /**
     * For the tests on the emulator: what came as changes against the whole. Only when no chat is at work: what changes in that moment is in the whole
     * already, its change was still to be sent (they go every half a second, and none for each piece of an answer that a `preview` has).
     */
    private fun check(l: ListState) { scope.launch { delay(1_500); if (list === l && !working(l)) { checking = true; askList() } } }
    private fun working(l: ListState) = l.chats.rows.any { it.busy }

    private fun apart(a: ListState, b: ListState) = (a.json.keys + b.json.keys).filter { a.json[it] != b.json[it] }.joinToString { key ->
        val (x, y) = listOf(a, b).map { (it.json[key] as? JsonArray).orEmpty().mapNotNull { row -> row as? JsonObject } }
        "$key " + x.zip(y).flatMap { (p, q) -> (p.keys + q.keys).filter { p[it] != q[it] } }.distinct()
    }

    // The disk

    /** Soon after a change, not when the app is left: Android may end it at any moment without a word. */
    private fun save(now: Boolean = false) {
        if (!now && saving?.isActive == true) return
        if (now) saving?.cancel()
        if (list == null && projectsJson == null) return
        saving = scope.launch {
            if (!now) delay(2_000)
            val (l, p, s) = Triple(list, projectsJson, server); val m = modelsJson; val n = names // the latest, when it's written
            withContext(world.io) {
                world.disk.saveList(computer.id, buildJsonObject {
                    if (l != null) put("list", l.json)
                    if (p != null) put("projects", p)
                    if (m != null) put("models", m)
                    put("names", n.json)
                    if (s != null) put("server", wire.encodeToJsonElement(ServerInfo.serializer(), s))
                })
            }
        }
    }

    companion object {
        private val changes = buildJsonObject { put("changes", true) }
        /** Most losses pass by themselves in seconds (the server going over to a new version, another network): until then it's only "Connecting". */
        private const val hope = 7_000L
        /** How long a message with these may take: the computer fetches the files before it answers. */
        fun patience(with: List<Enclosure>) = if (with.any { !it.picture }) 300_000L else if (with.isNotEmpty()) 120_000L else 40_000L
        /** So long the connection is held off the screen. */
        val linger get() = if (checks) 10_000L else 60_000L
        /** A debug build started with `--ez checkList true`. */
        var checks = false
    }
}
