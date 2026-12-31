package ai.semenov.hegemon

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
private class Pretend : Net {
    val key = ByteArray(32) { 9 }
    val id = "0123456789abcdef0123456789abcdef"
    val secret = ByteArray(16) { 5 }
    val paired = Paired(id, "studio", "wss://hegemon.semenov.ai", Crypto.publicKey(key).base64())
    val devices = HashSet<String>()
    var run = "one"
    override var online = true
    /** What stands in the way of a new connection. */
    var refuses: ((Wire) -> Unit)? = null
    /** Null: it says nothing. */
    var answer: (Wire, JsonObject) -> Pair<Int, String>? = { _, _ -> 200 to """{"ok":true}""" }
    val wires = ArrayList<Wire>()
    val asked get() = wires.flatMap { it.asked }
    fun asked(path: String) = asked.filter { it.text("path") == path }

    override fun connect(url: String): RelaySocket = Wire().also { wires += it; refuses?.invoke(it) }
    override suspend fun get(url: String) = 404 to null

    inner class Wire : RelaySocket {
        private val out = Channel<ByteArray>(Channel.UNLIMITED)
        override val incoming get() = out
        override var closeCode = 0
        var open = true
        /** The network under it is gone, and nobody has said so. */
        var dead = false
        val asked = ArrayList<JsonObject>()
        private var keys: Crypto.Keys? = null
        private var sent = 0L

        override fun send(data: ByteArray): Boolean {
            if (!open) return false
            if (dead) return true
            val k = keys
            if (k == null) hello(data.json()!!) else {
                val m = Crypto.unpack(Crypto.open(data, k.receive)).json()!!
                asked += m
                answer(this, m)?.let { (status, body) -> say("""{"id":${m.int("id")},"status":$status,"body":$body}""") }
            }
            return true
        }
        private fun hello(m: JsonObject) {
            val theirs = m.bytes("key")!!
            if (m.text("t") == "pair") {
                if (!m.bytes("proof").contentEquals(Crypto.proof(secret, theirs, m.bytes("eph")!!))) return plain("""{"t":"error","code":"pairing_over","error":"used"}""")
                devices += theirs.base64()
            } else if (theirs.base64() !in devices) return plain("""{"t":"error","code":"not_paired","error":"not paired"}""")
            val eph = Crypto.bytes(32)
            // The computer's side of the same three secrets
            val material = Crypto.agree(key, theirs) + Crypto.agree(eph, m.bytes("eph")!!) + Crypto.agree(key, m.bytes("eph")!!)
            val salt = Crypto.sha("hangar-v1".toByteArray(), theirs, m.bytes("eph")!!, Crypto.publicKey(eph))
            plain("""{"t":"welcome","eph":"${Crypto.publicKey(eph).base64()}","api":16,"run":"$run","compress":"deflate"}""")
            keys = Crypto.Keys(send = Crypto.hkdf(material, salt, "mac→phone"), receive = Crypto.hkdf(material, salt, "phone→mac"))
        }
        fun plain(s: String) { out.trySend(s.toByteArray()) }
        fun say(s: String) { out.trySend(Crypto.seal(byteArrayOf(0) + s.toByteArray(), keys!!.send, Crypto.nonce(sent++))) }
        fun breaks(code: Int = 0) { closeCode = code; open = false; out.close(if (code == 0) IOException("reset") else null) }
        override fun close() { open = false; out.close() }
    }
}

private class Pocket : Keys {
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
    private suspend fun RelayConnection.post(path: String, body: JsonObject? = null) = request("POST", path, body)

    @Test fun asksAndHears() = test { c ->
        far.answer = { _, m -> 200 to "\"${m.text("path")}\"" }
        val both = listOf("/a", "/b").map { async { c.request("GET", it).body } }.map { it.await() }
        assertEquals(listOf<JsonElement>(JsonPrimitive("/a"), JsonPrimitive("/b")), both)
        assertEquals("one connection for all", 1, far.wires.size)
        far.wires[0].say("""{"t":"list","rev":1}""")
        assertEquals("list", (c.events.receive() as RelayConnection.Event.Push).message.text("t"))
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
        assertTrue(c.events.receive() is RelayConnection.Event.Lost)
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
        return Computers(World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d })) { "Anna's phone" }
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
        all.tying.typed("hegemon://pair?relay=wss://hegemon.semenov.ai&mac=${far.id}&key=${"A".repeat(43)}&secret=BQUF&name=studio"); wait()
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
