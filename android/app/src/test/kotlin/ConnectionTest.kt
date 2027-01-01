package app.lunokod

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.IOException

/** A computer and the relay before it, with everything that can go wrong on the way. */
internal class Pretend : Net {
    val key = ByteArray(32) { 9 }
    val id = "0123456789abcdef0123456789abcdef"
    var secret = ByteArray(16) { 5 }
    val paired = Paired(id, "studio", "wss://lunokod.semenov.ai", Crypto.publicKey(key).base64())
    val devices = HashSet<String>()
    var run = "one"
    override var online = true
    /** What stands in the way of a new connection. */
    var refuses: ((Wire) -> Unit)? = null
    /** Null: it says nothing. */
    var answer: (Wire, JsonObject) -> Pair<Int, String>? = { _, _ -> 200 to """{"ok":true}""" }
    /** Whether it takes long messages in parts, tells of those that came, and how many did. */
    var parts = false
    var tells = true
    var partsCame = 0
    val wires = ArrayList<Wire>()
    val asked get() = wires.flatMap { it.asked }
    fun asked(path: String) = asked.filter { it.text("path") == path }

    override fun connect(url: String): RelaySocket = Wire().also { wires += it; refuses?.invoke(it) }
    override suspend fun get(url: String) = 404 to null
    /** What was put, by its address, and what's said to it. */
    val files = HashMap<String, ByteArray>()
    var puts: (String) -> Int = { 200 }
    override suspend fun put(url: String, token: String, length: Long, write: (java.io.OutputStream) -> Unit): Pair<Int, JsonObject?> {
        if (!online) throw RelayError.NoInternet()
        val b = java.io.ByteArrayOutputStream().also(write).toByteArray(); assertEquals("as long as it said", length, b.size.toLong()); assertEquals("t", token)
        return puts(url).also { if (it == 200) files[url] = b } to null
    }

    /** What's to be had by its address, for whoever has the leave "t"; a read gives at most so many bytes and then breaks off. */
    val shelf = HashMap<String, ByteArray>()
    var gives = Int.MAX_VALUE
    val reads = ArrayList<Pair<String, Long>>()
    override suspend fun <T> read(url: String, token: String?, from: Long, take: (Int, java.io.InputStream) -> T): T {
        if (!online) throw RelayError.NoInternet()
        reads += url.substringAfterLast('/') to from
        val none = java.io.ByteArrayInputStream(ByteArray(0)); if (token != null && token != "t") return take(401, none)
        val b = shelf[url] ?: return take(404, none); val to = minOf(b.size.toLong(), from + gives).toInt()
        return take(if (from > 0) 206 else 200, java.io.ByteArrayInputStream(b, from.toInt(), to - from.toInt()))
    }
    val deleted = ArrayList<String>()
    override suspend fun fetch(url: String, token: String, to: java.io.File): Int { if (!online) throw RelayError.NoInternet(); to.writeBytes(files[url] ?: return 404); return 200 }
    override suspend fun delete(url: String, token: String) { deleted += "$url $token" }

    /** The network the phone is in, and what's at the computer's address there. Null: nobody answers. */
    override var near: Any? = null
    var home: ((Wire) -> Unit)? = {}
    override fun connect(host: String, port: Int, near: Any): RelaySocket = Wire(host).also { wires += it; home.let { h -> if (h == null) it.shut = true else h(it) } }
    val relayed get() = wires.filter { it.host == null }
    val direct get() = wires.filter { it.host != null }

    inner class Wire(/** Null: by the relay. */ val host: String? = null) : RelaySocket {
        /** It never opens. */
        var shut = false
        /** Nobody listens there. */
        var refused = false
        /** Says welcome, and then nothing that the computer has sealed. */
        var impostor = false
        override suspend fun ready() { if (refused) throw java.net.ConnectException("Failed to connect").initCause(IOException("connect failed: ECONNREFUSED (Connection refused)")); if (shut) kotlinx.coroutines.awaitCancellation() }
        private val out = Channel<ByteArray>(Channel.UNLIMITED)
        override val incoming get() = out
        override var closeCode = 0
        var open = true
        /** The network under it is gone, and nobody has said so. */
        var dead = false
        val asked = ArrayList<JsonObject>()
        private var keys: Crypto.Keys? = null
        private var sent = 0L
        private val coming = ArrayList<Byte>()

        override fun send(data: ByteArray): Boolean {
            if (!open) return false
            if (dead) return true
            val k = keys
            if (impostor) { if (k == null) plain("""{"t":"welcome","eph":"${Crypto.publicKey(Crypto.bytes(32)).base64()}","api":16}""") }
            else if (k == null) hello(data.json()!!) else {
                var plain = Crypto.open(data, k.receive)
                if (plain[0] > 1) {
                    assertTrue("not asked for", parts)
                    partsCame++; coming += plain.drop(1); if (tells) say("""{"t":"got"}""")
                    if (plain[0].toInt() == 2) return true
                    plain = coming.toByteArray(); coming.clear()
                } else assertTrue("too long for one frame", !parts || plain.size <= RelayConnection.PART)
                val m = Crypto.unpack(plain).json()!!
                asked += m
                answer(this, m)?.let { (status, body) -> say("""{"id":${m.int("id")},"status":$status,"body":$body}""") }
            }
            return true
        }
        private fun hello(m: JsonObject) {
            val theirs = m.bytes("key")!!
            assertEquals("whom it wants", host != null, m.bytes("to").contentEquals(Crypto.to(id, m.bytes("eph")!!)))
            if (m.text("t") == "pair") {
                if (!m.bytes("proof").contentEquals(Crypto.proof(secret, theirs, m.bytes("eph")!!))) return plain("""{"t":"error","code":"pairing_over","error":"used"}""")
                devices += theirs.base64()
            } else if (theirs.base64() !in devices) return plain("""{"t":"error","code":"not_paired","error":"not paired"}""")
            val eph = Crypto.bytes(32)
            // The computer's side of the same three secrets
            val material = Crypto.agree(key, theirs) + Crypto.agree(eph, m.bytes("eph")!!) + Crypto.agree(key, m.bytes("eph")!!)
            val salt = Crypto.sha("hangar-v1".toByteArray(), theirs, m.bytes("eph")!!, Crypto.publicKey(eph))
            plain("""{"t":"welcome","eph":"${Crypto.publicKey(eph).base64()}","api":16,"run":"$run","compress":"deflate"${if (parts) ""","parts":true""" else ""}}""")
            keys = Crypto.Keys(send = Crypto.hkdf(material, salt, "mac→phone"), receive = Crypto.hkdf(material, salt, "phone→mac"))
        }
        fun plain(s: String) { out.trySend(s.toByteArray()) }
        fun say(s: String) { out.trySend(Crypto.seal(byteArrayOf(0) + s.toByteArray(), keys!!.send, Crypto.nonce(sent++))) }
        /** One part of a long message; the first one begins it with a 0. */
        fun part(s: String, first: Boolean, last: Boolean) { out.trySend(Crypto.seal(byteArrayOf(if (last) 3 else 2) + (if (first) byteArrayOf(0) else byteArrayOf()) + s.toByteArray(), keys!!.send, Crypto.nonce(sent++))) }
        fun breaks(code: Int = 0) { closeCode = code; open = false; out.close(if (code == 0) IOException("reset") else null) }
        override fun close() { open = false; out.close() }
    }
}

internal class Pocket : Keys {
    val all = HashMap<String, ByteArray>()
    override fun get(computer: String) = all[computer]
    override fun set(computer: String, key: ByteArray) { all[computer] = key }
    override fun delete(computer: String) { all.remove(computer) }
}

@OptIn(ExperimentalCoroutinesApi::class)
class ConnectionTest {
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }

    private fun test(body: suspend TestScope.(RelayConnection) -> Unit) = runTest {
        val c = RelayConnection(far.paired, pocket, far, clock = { currentTime }, dispatcher = StandardTestDispatcher(testScheduler), io = StandardTestDispatcher(testScheduler))
        try { body(c) } finally { c.close(); runCurrent() }
    }
    private suspend fun fails(block: suspend () -> Unit): RelayError? = try { block(); null } catch (e: RelayError) { e }
    /** But for the word that it's connected. */
    private suspend fun RelayConnection.next(): RelayConnection.Event { while (true) events.receive().let { if (it !is RelayConnection.Event.On) return it } }
    private suspend fun RelayConnection.post(path: String, body: JsonObject? = null) = request("POST", path, body)

    @Test fun asksAndHears() = test { c ->
        far.answer = { _, m -> 200 to "\"${m.text("path")}\"" }
        val both = listOf("/a", "/b").map { async { c.request("GET", it).body } }.map { it.await() }
        assertEquals(listOf<JsonElement>(JsonPrimitive("/a"), JsonPrimitive("/b")), both)
        assertEquals("one connection for all", 1, far.wires.size)
        far.wires[0].say("""{"t":"list","rev":1}""")
        assertEquals("list", (c.next() as RelayConnection.Event.Push).message.text("t"))
    }

    /** The connection breaks before the answer: once more over a new one, with the same key, so that it isn't done twice. */
    @Test fun sentAgainWithTheSameKey() = test { c ->
        far.answer = { w, _ -> if (far.wires.size == 1) { w.breaks(); null } else 200 to "1" }
        assertEquals(200, c.post("/api/chats/x/interrupt").status)
        val asked = far.asked("/api/chats/x/interrupt")
        assertEquals(2, asked.size)
        assertTrue(asked[0].text("key")!!.isNotEmpty())
        assertEquals(asked[0].text("key"), asked[1].text("key"))
    }

    /** A server started anew remembers no keys: only what can't be done twice goes again. */
    @Test fun notSentAgainToANewStart() = test { c ->
        far.answer = { w, _ -> if (far.wires.size == 1) { far.run = "two"; w.breaks(); null } else 200 to "1" }
        assertTrue(fails { c.post("/api/chats/x/interrupt") } is RelayError.Lost)
        assertEquals(1, far.asked("/api/chats/x/interrupt").size)
    }

    @Test fun aMessageWithItsIDIsSentAgainAnyway() = test { c ->
        far.answer = { w, _ -> if (far.wires.size == 1) { far.run = "two"; w.breaks(); null } else 200 to "1" }
        assertEquals(200, c.post("/api/chats/x/messages", buildJsonObject { put("client_id", "u") }).status)
        assertEquals(2, far.asked("/api/chats/x/messages").size)
    }

    /** A subscription lives on one connection, and is never quietly moved to another. */
    @Test fun aSubscriptionStaysOnItsConnection() = test { c ->
        val on = c.connect()
        far.answer = { w, _ -> w.breaks(); null }
        assertTrue(fails { c.request("SUB", "/chats", on = on) } is RelayError.Lost)
        assertEquals(1, far.wires.size)
        assertNotEquals(on, c.connect())
        assertTrue(fails { c.request("SUB", "/chats", on = on) } is RelayError.Lost)
    }

    /** Phones hold on to dead sockets: after a quiet while it's checked first, in seconds. */
    @Test fun aDeadSocketIsFoundOut() = test { c ->
        c.connect()
        far.wires[0].dead = true
        advanceTimeBy(13_000)
        val began = currentTime
        assertEquals(200, c.request("GET", "/api/projects").status)
        assertEquals(4_000, currentTime - began)
        assertEquals(2, far.wires.size)
        assertFalse(far.wires[0].open)
    }

    /** The computer thinks for long, but the connection is alive: asking again doesn't help. */
    @Test fun slowIsNotDead() = test { c ->
        far.answer = { _, m -> if (m.text("path") == "/slow") null else 200 to "1" }
        assertTrue(fails { c.request("GET", "/slow", timeout = 5_000) } is RelayError.Timeout)
        assertEquals(1, far.asked("/slow").size)
        assertEquals(1, far.wires.size)
        assertFalse(c.busy())
    }

    @Test fun theComputerIsOff() = test { c ->
        far.refuses = { it.breaks(RelaySocket.offline) }
        assertTrue(fails { c.connect() } is RelayError.Offline)
        assertTrue(fails { c.request("GET", "/x") } is RelayError.Offline)
        assertEquals("it may only be connecting anew", 2_000, currentTime)
        assertEquals(3, far.wires.size)
        far.refuses = { it.breaks() }
        assertTrue(fails { c.connect() } is RelayError.NoRelay)
        far.online = false
        assertTrue(fails { c.connect() } is RelayError.NoInternet)
        far.refuses = { it.dead = true }
        assertTrue(fails { c.connect() } is RelayError.Timeout)
    }

    /** Only the computer's sealed word says that this device was taken off; anybody on the way can write a plain one. */
    @Test fun aPlainWordIsOnlyALostConnection() = test { c ->
        far.answer = { w, _ -> if (far.wires.size == 1) { w.plain("""{"t":"error","code":"not_paired","error":"not paired"}"""); null } else 200 to "1" }
        assertEquals(200, c.request("GET", "/x").status)
        far.answer = { w, _ -> w.say("""{"t":"error","code":"not_paired","error":"not paired"}"""); null }
        assertTrue(fails { c.request("GET", "/x") } is RelayError.NotPaired)
        far.devices.clear()
        assertTrue(fails { c.connect() } is RelayError.NotPaired)
        pocket.all.clear()
        assertTrue("its key is lost", fails { c.connect() } is RelayError.NotPaired)
    }

    @Test fun aMessageTwiceIsNotTaken() = test { c ->
        c.connect()
        val w = far.wires[0]
        val once = Crypto.seal(byteArrayOf(0), ByteArray(32), Crypto.nonce(0))
        w.incoming.trySend(once)
        runCurrent()
        assertFalse(w.open)
        assertTrue(c.next() is RelayConnection.Event.Lost)
    }

    @Test fun anotherNetworkInTheMiddleOfAnAnswer() = test { c ->
        far.answer = { _, _ -> if (far.wires.size == 1) null else 200 to "2" }
        val asked = async { c.post("/api/chats/x/pin") }
        runCurrent()
        assertTrue(c.busy())
        c.drop("another network")
        assertEquals(200, asked.await().status)
        assertEquals("at once", 0, currentTime)
    }

    // A bad network (docs/bad-network.md)

    /** The first one hangs, as one begun in a lift: another beside it comes through long before the first one's time is over. */
    @Test fun anotherBesideOneThatHangs() = test { c ->
        far.refuses = { if (far.wires.size == 1) it.dead = true }
        c.connect()
        assertEquals(4_000, currentTime); assertEquals(2, far.wires.size)
        runCurrent(); assertFalse("the one that hung is closed", far.wires[0].open)
        advanceTimeBy(30_000); assertEquals("and no more of them", 2, far.wires.size)
    }

    /** The relay is fine, the computer behind it says nothing: the connection is given up long before the request's time is over. */
    @Test fun theComputerSaysNothing() = test { c ->
        c.connect()
        far.answer = { _, _ -> if (far.wires.size == 1) null else 200 to "1" }
        assertEquals(200, c.request("POST", "/api/x", timeout = 40_000).status)
        assertEquals(14_000, currentTime); assertEquals(2, far.wires.size)
    }

    private fun long(n: Int) = buildJsonObject { put("text", "Paint the gate. ".repeat(n)) }

    @Test fun longOnesGoInParts() = test { c ->
        far.parts = true
        far.answer = { _, m -> 200 to "${m.obj("body")!!.text("text")!!.length}" }
        val all = listOf("/x" to long(20_000), "/y" to long(10_000), "/z" to long(1)).map { (p, b) -> async { c.post(p, b).body.toString() } }.map { it.await() }
        assertEquals(listOf("320000", "160000", "16"), all)
        assertTrue(far.partsCame > 480_000 / RelayConnection.PART); assertEquals(3, far.asked.size)
    }

    /** No more of them than so many without the computer's word, and what's short doesn't wait behind. Without a word for long the way is dead. */
    @Test fun partsWaitForWord() = test { c ->
        far.parts = true; far.tells = false
        val big = async { fails { c.post("/x", long(20_000)) } }
        runCurrent()
        assertEquals(RelayConnection.AHEAD, far.partsCame)
        assertEquals(200, c.request("GET", "/y").status); assertEquals(0, currentTime)
        far.wires[0].dead = true
        assertTrue(big.await() is RelayError.Lost)
        assertTrue("$currentTime", currentTime in 10_000..40_000)
    }

    /** A long answer comes slowly: neither its own time nor a check that can't get past it ends the connection. */
    @Test fun slowPartsAreNotSilence() = test { c ->
        far.parts = true; far.answer = { _, _ -> null }
        val asked = async { c.request("GET", "/x", timeout = 5_000) }
        runCurrent()
        val w = far.wires[0]; val whole = """{"id":${far.asked("/x").single().int("id")},"status":200,"body":"${"a".repeat(90)}"}""".chunked(10)
        for ((n, s) in whole.withIndex()) { w.part(s, n == 0, n == whole.lastIndex); advanceTimeBy(3_000); async { c.check(0) }; runCurrent() }
        assertEquals(200, asked.await().status)
        assertEquals(1, far.wires.size)
    }
}

/** The list through breaks, several computers, the background, the disk. */
@OptIn(ExperimentalCoroutinesApi::class)
class StoreTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket()
    private var rev = 1
    private var chats = listOf("a", "b")

    private fun list() = """{"t":"list","rev":$rev,"projects":"p","chats":[${chats.joinToString { """{"id":"$it"}""" }}]}"""
    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? = when (m.text("path")) {
        "/chats" -> { if (m.text("method") == "SUB") { w.say("""{"id":${m.int("id")},"status":200,"body":{"ok":true}}"""); w.say(list()); null } else 200 to "{}" }
        "/api/version" -> 200 to """{"api":16,"can":["worked_out"],"name":"studio","waiting":2}"""
        "/api/projects" -> 200 to """[{"name":"Garden","chat":"a"},{"nameless":1}]"""
        else -> 200 to """{"ok":true}"""
    }

    private fun test(body: suspend TestScope.(Computers) -> Unit) = runTest {
        far.answer = ::serve
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + SupervisorJob())
        try { body(computers(scope)) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.computers(scope: CoroutineScope): Computers {
        val d = StandardTestDispatcher(testScheduler)
        return Computers(World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, asksConsent = false)) { "Anna's phone" }
    }
    private fun link(secret: ByteArray = far.secret, key: String = far.paired.key, id: String = far.id) =
        PairLink(far.paired.copy(id = id, key = key), java.util.Base64.getUrlEncoder().withoutPadding().encodeToString(secret))
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private val Computers.shown get() = current!!.list!!.chats.rows.map { it.id }

    @Test fun tiesAndKeepsTheListRightThroughBreaks() = test { all ->
        all.start()
        all.tying.opened(link()); wait()
        assertEquals(null, all.tying.error)
        assertEquals(1, all.tying.done)
        val s = all.current!!
        assertEquals(Connection.Online, s.connection)
        assertEquals(listOf("a", "b"), all.shown)
        assertEquals(listOf("Garden"), s.projects!!.map { it.name })

        far.wires.last().say("""{"t":"list+","from":1,"rev":2,"chats":{"n":3,"set":[{"at":0,"row":{"id":"c"}}]}}"""); wait()
        assertEquals(listOf("c", "a", "b"), all.shown)
        // One that doesn't fit: the whole is asked for
        rev = 9; chats = listOf("x")
        far.wires.last().say("""{"t":"list+","from":5,"rev":6,"chats":{"n":1}}"""); wait()
        assertEquals(listOf("x"), all.shown)
        // What was missed while it was away
        rev = 20; chats = listOf("y", "x")
        far.wires.last().breaks(); wait()
        assertEquals(Connection.Online, s.connection)
        assertEquals(listOf("y", "x"), all.shown)
        // An old one from before is passed over
        far.wires.last().say("""{"t":"list+","from":2,"rev":3,"chats":{"n":0,"gone":["x","y"]}}"""); wait()
        assertEquals(listOf("y", "x"), all.shown)
    }

    /** The connection breaks between the list and the chat: on the next one both are asked for, or the list would stand still. */
    @Test fun aBreakInTheMiddleOfSubscribing() = test { all ->
        all.start(); all.tying.opened(link()); wait()
        val feed = object : ChatFeed { override val after = 5L; val got = ArrayList<String?>(); override suspend fun take(message: JsonObject) { got += message.text("t") }; override fun refused(e: ServerError) {} }
        all.current!!.open("a", feed); wait()
        assertEquals(5L, far.asked("/chats/a").last().obj("body")!!.long("after"))
        far.wires.last().say("""{"t":"evs","chat":"a","events":[]}"""); far.wires.last().say("""{"t":"evs","chat":"b","events":[]}"""); wait()
        assertEquals(listOf<String?>("evs"), feed.got)
        val before = far.wires.size
        far.answer = { w, m -> if (m.text("path") == "/chats/a" && far.wires.size == before + 1) { w.breaks(); null } else serve(w, m) }
        far.wires.last().breaks(); wait(2_000)
        val last = far.wires.last().asked.filter { it.text("method") == "SUB" }.map { it.text("path") }
        assertEquals(listOf<String?>("/chats", "/chats/a"), last)
        assertEquals(Connection.Online, all.current!!.connection)
    }

    @Test fun whyThereIsNoConnection() = test { all ->
        all.start(); all.tying.opened(link()); wait()
        val s = all.current!!
        far.refuses = { it.breaks(RelaySocket.offline) }
        far.wires.last().breaks(RelaySocket.offline); wait()
        assertEquals("not worth a word yet", Connection.Connecting, s.connection)
        wait(10_000)
        assertEquals(Connection.Offline(Trouble.Computer), s.connection)
        assertEquals("the last list stays", listOf("a", "b"), all.shown)
        far.refuses = null; wait(9_000)
        assertEquals(Connection.Online, s.connection)
        far.devices.clear(); far.wires.last().breaks(); wait()
        assertEquals("at once", Connection.Offline(Trouble.Removed), s.connection)
        val tries = far.wires.size; wait(60_000)
        assertEquals("and no more tries", tries, far.wires.size)
        all.tying.opened(link()); wait()
        assertEquals("a new code brings it back, without a question", Connection.Online, all.current!!.connection)
    }

    @Test fun theSocketClosesInTheBackground() = test { all ->
        all.start(); all.tying.opened(link()); wait()
        all.pause(); wait(30_000)
        assertTrue(far.wires.last().open)
        all.start(); wait(); all.pause(); wait(59_000)
        assertTrue("counted anew", far.wires.last().open)
        wait(2_000)
        assertFalse(far.wires.last().open)
        val n = far.wires.size; wait(600_000)
        assertEquals("nobody looks, nobody connects", n, far.wires.size)
        chats = listOf("z"); rev = 50
        all.start(); wait()
        assertEquals(listOf("z"), all.shown)
    }

    @Test fun startsFromTheDiskWithoutAConnection() = test { all ->
        all.start(); all.tying.opened(link()); wait(3_000)
        far.wires.last().say("""{"t":"list+","from":1,"rev":2,"chats":{"n":1,"gone":["b"]}}"""); wait(3_000)
        far.refuses = { it.breaks() }; far.online = false
        // The process was ended without a word, and is there again
        val scope = CoroutineScope(StandardTestDispatcher(testScheduler) + Job())
        try { again(computers(scope)) } finally { scope.cancel() }
    }
    private fun TestScope.again(again: Computers) {
        assertEquals("studio", again.current!!.computer.name)
        again.start(); wait()
        assertEquals(listOf("a"), again.shown)
        assertEquals(listOf("Garden"), again.current!!.projects!!.map { it.name })
        wait(10_000)
        assertEquals(Connection.Offline(Trouble.NoInternet), again.current!!.connection)
    }

    @Test fun aLinkIsAskedAbout() = test { all ->
        all.start(); all.tying.opened(link()); wait()
        // Another key under the same ID, also when scanned
        all.tying.typed("lunokod://pair?relay=wss://lunokod.semenov.ai&mac=${far.id}&key=${"A".repeat(43)}&secret=BQUF&name=studio"); wait()
        assertTrue(all.tying.question!!.dangerous)
        all.tying.question!!.say(false); wait()
        assertNull(all.tying.question); assertNull(all.tying.going); assertNull(all.tying.error)
        assertEquals(far.paired, all.current!!.computer)
        all.tying.opened(link(secret = ByteArray(16))); wait()
        all.tying.question!!.say(true); wait()
        assertEquals("used", all.tying.error)
        assertEquals("the one there was stays", Connection.Online, all.current!!.connection)
    }

    /** The code is used up, only the answer to it was lost. */
    @Test fun theAnswerToTheCodeIsLost() = test { all ->
        all.start()
        var first = true
        far.refuses = { w -> if (first) { first = false; w.dead = true } }
        all.tying.opened(link()); wait()
        far.devices += Crypto.publicKey(pocket.all[far.id]!!).base64()
        wait(16_000)
        assertNull(all.tying.error)
        assertEquals(Connection.Online, all.current!!.connection)
    }

    @Test fun severalComputers() = test { all ->
        all.start(); all.tying.opened(link()); wait()
        val other = "f".repeat(32)
        all.tying.opened(link(id = other)); wait()
        all.tying.question!!.say(true); wait()
        assertEquals(listOf(far.id, other), all.all.map { it.id })
        assertEquals(other, all.current!!.computer.id)
        assertEquals("the last one isn't subscribed any more", "UNSUB", far.wires.flatMap { it.asked }.last { it.text("method") == "UNSUB" }.text("method"))
        all.watch(true); wait()
        assertEquals(Attention(2, 0, 0), all.store(all.all[0]).attention)
        all.watch(false)
        all.show(far.id); wait()
        assertEquals(Connection.Online, all.current!!.connection)
        all.forget(far.id); wait()
        assertEquals(1, far.asked("/api/unpair").size)
        assertEquals(other, all.current!!.computer.id)
        assertEquals(setOf(other), pocket.all.keys)
        assertEquals(listOf(other), Disk(folder.root).computers().all.map { it.id })
        assertFalse(folder.root.resolve("lists/${far.id}.json").exists())
    }
}

/** The direct way at home, past the relay. */
@OptIn(ExperimentalCoroutinesApi::class)
class DirectTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket()
    private val studio = DirectInfo(47433, listOf("192.168.1.5"))
    private var told: DirectInfo? = studio
    private var missing: String? = null
    private lateinit var local: LocalNetwork

    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? = when (m.text("path")) {
        "/chats" -> { if (m.text("method") == "SUB") { w.say("""{"id":${m.int("id")},"status":200,"body":{"ok":true}}"""); w.say("""{"t":"list","rev":1,"chats":[]}"""); null } else 200 to "{}" }
        "/api/version" -> 200 to """{"api":16,"can":["worked_out"]${told?.let { ""","direct":{"port":${it.port},"at":["${it.at[0]}"]}""" }.orEmpty()}}"""
        "/api/projects" -> 200 to "[]"
        else -> 200 to """{"ok":true}"""
    }
    private fun test(body: suspend TestScope.(Computers) -> Unit) = runTest {
        far.answer = ::serve
        val d = StandardTestDispatcher(testScheduler)
        val scope = CoroutineScope(d + SupervisorJob())
        val disk = Disk(folder.root)
        local = LocalNetwork(disk) { missing }
        val all = Computers(World(far, pocket, disk, scope, { currentTime }, d, d, line = { d }, local = local, asksConsent = false)) { "Anna's phone" }
        local.changed = { far.near = local.open; all.nearChanged() }
        try { body(all) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun link(direct: DirectInfo? = studio) = PairLink(far.paired, java.util.Base64.getUrlEncoder().withoutPadding().encodeToString(far.secret), direct)
    private fun TestScope.tied(all: Computers, link: PairLink = link()): Store { all.start(); all.tying.opened(link); wait(); assertNull(all.tying.error); return all.current!! }

    @Test fun whereItMayLead() {
        assertEquals(DirectInfo(47433, listOf("192.168.1.5", "10.0.0.2", "studio.local")), DirectInfo.of("47433,192.168.1.5,8.8.8.8,10.0.0.2,172.32.0.1,evil.com,studio.local,a/b.local"))
        for (s in listOf("", "47433", "0,10.0.0.1", "70000,10.0.0.1", "47433,1.2.3.4", "47433,10.0.0.256", "47433,10.0.0.1:80")) assertNull(s, DirectInfo.of(s))
        val l = PairLink.of("lunokod://pair?relay=wss://lunokod.semenov.ai&mac=${far.id}&key=${"A".repeat(43)}&secret=BQUF&name=studio&at=47433,192.168.1.5,studio.local")!!
        assertEquals(listOf("192.168.1.5", "studio.local"), l.direct!!.at)
        assertNull(PairLink.of("lunokod://pair?relay=wss://lunokod.semenov.ai&mac=${far.id}&key=${"A".repeat(43)}&secret=BQUF&name=studio&at=80,8.8.8.8")!!.direct)
    }

    /** The router has no internet: tied by the code and working all the same. */
    @Test fun tiedAtHomeWithoutTheInternet() = test { all ->
        far.refuses = { it.breaks() }; far.online = false
        local.now("home")
        val s = tied(all)
        assertEquals(Connection.Online, s.connection)
        assertTrue(s.direct)
        assertEquals("the code was enough, nobody asked the relay", 0, far.relayed.size)
        assertEquals("only the one that's used is open", 1, far.wires.count { it.open })
    }

    @Test fun outOfTheHouseAndHomeAgain() = test { all ->
        local.now("home")
        val s = tied(all)
        local.now(null); wait()
        assertEquals(Connection.Online, s.connection)
        assertFalse(s.direct)
        assertEquals("the old one is closed", listOf<String?>(null), far.wires.filter { it.open }.map { it.host })
        // Something is being asked for as it comes home: it's let finish first
        far.answer = { w, m -> if (m.text("path") == "/slow") null else serve(w, m) }
        val asked = async { try { s.call("GET", "/slow", timeout = 3_000) } catch (_: RelayError) { null } }
        runCurrent()
        local.now("home"); wait(2_000)
        assertFalse(s.direct)
        assertEquals(Connection.Online, s.connection)
        wait(3_000); asked.await(); wait()
        assertTrue(s.direct)
        assertEquals("never without a connection", Connection.Online, s.connection)
        assertEquals("/chats", far.wires.last().asked.first { it.text("method") == "SUB" }.text("path"))
        assertEquals(1, far.wires.count { it.open })
        // Another way out into the internet, and the network at home is the same
        val n = far.wires.size
        all.networkChanged(); wait()
        assertEquals("the direct one stays", n, far.wires.size)
    }

    /** The server goes over to a new version: it refuses for a moment, and the relay doesn't see it yet either. Back directly as soon as it listens. */
    @Test fun theServerStartsAnew() = test { all ->
        local.now("home")
        val s = tied(all)
        far.home = { it.refused = true }; far.refuses = { it.breaks(RelaySocket.offline) }
        val n = far.relayed.size
        far.wires.last { it.open }.breaks(); wait(150)
        assertEquals("the relay at once, not after the direct one's head start", n + 1, far.relayed.size)
        wait(850)
        assertEquals(Connection.Connecting, s.connection)
        far.home = {}; wait(300)
        assertEquals(Connection.Online, s.connection)
        assertTrue(s.direct)
        assertEquals(1, far.wires.count { it.open })
    }

    /** Away for half a minute, and the connection died meanwhile without a word: back in 1.5 s, not 4. */
    @Test fun backWithADeadOne() = test { all ->
        val s = tied(all)
        all.pause(); far.wires.last().dead = true; wait(30_000)
        val n = far.wires.size
        all.start(); wait(1_400)
        assertEquals(n, far.wires.size)
        wait(300)
        assertEquals(Connection.Online, s.connection)
        assertTrue(far.wires.size > n)
    }

    /** Somebody else's network, where another device has that address: a moment's wait, then the relay, and next time no wait at all. */
    @Test fun nobodyThere() = test { all ->
        val s = tied(all)
        far.home = null
        local.now("a café"); wait(5_000)
        assertEquals(Connection.Online, s.connection)
        val n = far.relayed.size
        far.wires.last { it.open }.breaks(); runCurrent()
        assertEquals("at once", n + 1, far.relayed.size)
        wait()
        assertEquals(Connection.Online, s.connection)
        // The computer has come there after all
        far.home = {}; wait(80_000)
        assertTrue(s.direct)
    }

    /** Who says "welcome" there and can't seal an answer isn't the computer, neither when connecting, nor going over, nor tying. */
    @Test fun anImpostor() = test { all ->
        far.home = { it.impostor = true }
        local.now("a café"); all.start(); all.tying.opened(link()); wait(4_000)
        assertNull(all.tying.error)
        assertEquals("the computer itself knows us", 1, far.devices.size)
        val s = all.current!!
        wait(5_000)
        assertEquals(Connection.Online, s.connection)
        assertFalse(s.direct)
        wait(200_000)
        assertFalse(s.direct)
        assertTrue(far.direct.none { it.open })
        // "You aren't on the list" from there counts for nothing while the relay is there
        far.home = { it.plain("""{"t":"error","code":"not_paired","error":"not paired"}""") }
        far.relayed.last().breaks(); wait(3_000)
        assertEquals(Connection.Online, s.connection)
    }

    /** The computer took the code, but its answer was lost on the way. */
    @Test fun theDirectAnswerIsLost() = test { all ->
        local.now("home")
        val link = link()
        far.home = { it.dead = true }
        all.start(); all.tying.opened(link); runCurrent()
        far.devices += Crypto.publicKey(pocket.all[far.id]!!).base64()
        far.secret = ByteArray(16) // used up
        wait(8_000)
        assertNull(all.tying.error)
        assertEquals(Connection.Online, all.current!!.connection)
    }

    /** Tied by the digits elsewhere, or an address that has changed: the computer tells where it is. */
    @Test fun learnsWhereItIs() = test { all ->
        local.now("home")
        val s = tied(all, link(direct = null)); wait(1_000)
        assertTrue("told over the relay, then gone over", s.direct)
        assertEquals(Whereabouts.Kept(studio, true), Disk(folder.root).way(far.id))
        far.home = { if (it.host != "192.168.1.9") it.breaks() }
        told = DirectInfo(47433, listOf("192.168.1.9"))
        far.wires.last().breaks(); wait(2_000)
        assertTrue(s.direct)
        assertEquals("192.168.1.9", far.wires.last { it.open }.host)
        all.forget(far.id); wait()
        assertNull(Disk(folder.root).way(far.id))
    }

    /** Where the system asks: nothing goes there before we've said why, and a no leaves the relay. */
    @Test fun saysWhyBeforeTheSystemAsks() = test { all ->
        missing = "LOCAL"
        local.now("home"); all.start(); all.tying.opened(link()); wait()
        assertEquals(0, far.wires.size)
        val page = all.tying.telling!!
        missing = null; local.answered(); page.say(true); wait()
        assertNull(all.tying.telling)
        assertTrue(all.current!!.direct)
        assertFalse(local.offers(studio))
    }

    @Test fun aNoLeavesTheRelay() = test { all ->
        val s = tied(all)
        missing = "LOCAL"; local.now("home"); wait(100_000)
        assertEquals("not without a word", 0, far.direct.size)
        assertTrue(local.offers(s.server!!.direct))
        local.answered(); wait(100_000)
        assertFalse("once", local.offers(studio))
        assertTrue("also after a new start", LocalNetwork(Disk(folder.root)).asked)
        assertEquals(0, far.direct.size)
        missing = null; local.look(); wait() // allowed in the system's settings
        assertTrue(s.direct)
    }
}
