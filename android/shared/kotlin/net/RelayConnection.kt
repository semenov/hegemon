package app.lunokod

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Job
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.channels.ReceiveChannel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.add
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.put
import java.io.ByteArrayOutputStream
import java.security.GeneralSecurityException
import java.util.UUID

/** An open connection, the handshake behind it. */
class Opened(
    val socket: RelaySocket, val keys: Crypto.Keys, val deflate: Boolean, /** Which start of the server this is. */ val run: String?,
    /** The number of the next message each way. */
    val sent: Long = 0, val received: Long = 0,
    /** Long messages may go in parts, both ways. */ val parts: Boolean = false,
) {
    /** A message as it goes, not packed: what an app sends is small, or pictures. */
    fun plain(message: JsonObject) = message.toString().toByteArray().let { if (deflate) byteArrayOf(0) + it else it }
    fun seal(plain: ByteArray, number: Long): ByteArray = Crypto.seal(plain, keys.send, Crypto.nonce(number))
    /** What's in a frame: a message as it was packed, or a part of one. Throws if the computer didn't seal it, or it has come before. */
    fun open(frame: ByteArray, atLeast: Long): ByteArray {
        if (frame.size < 28 || Crypto.number(frame) < atLeast) throw GeneralSecurityException("an old number")
        return Crypto.open(frame, keys.receive)
    }
    fun read(plain: ByteArray): JsonObject? = (if (deflate) Crypto.unpack(plain) else plain).json()
}

object Handshake {
    class Pairing(val secret: ByteArray, val device: String)

    /** `direct`: the ID of the computer that should be there, past the relay. */
    suspend fun shake(socket: RelaySocket, computer: ByteArray, own: ByteArray, pairing: Pairing? = null, patience: Long = 15_000, direct: String? = null): Opened {
        try {
            val eph = Crypto.bytes(32)
            val (key, ephKey) = Crypto.publicKey(own) to Crypto.publicKey(eph)
            socket.sendText(buildJsonObject {
                put("t", if (pairing == null) "hello" else "pair")
                put("key", key.base64()); put("eph", ephKey.base64())
                put("compress", buildJsonArray { add("deflate") }); put("parts", true)
                put("client", AppVersion.client); put("app", AppVersion.number); put("api", AppVersion.api)
                if (direct != null) put("to", Crypto.to(direct, ephKey).base64())
                if (pairing != null) {
                    put("name", pairing.device); put("kind", CLIENT)
                    put("proof", Crypto.proof(pairing.secret, key, ephKey).base64())
                }
            })
            val said = within(patience) { socket.next() }.json() ?: throw RelayError.Protocol("unexpected reply")
            said.refusal()?.let { throw it }
            val theirs = said.bytes("eph")?.takeIf { said.text("t") == "welcome" } ?: throw RelayError.Protocol("unexpected reply")
            val o = Opened(socket, Crypto.keys(own, eph, computer, theirs), said.text("compress") == "deflate", said.text("run"), parts = said.text("compress") == "deflate" && (said["parts"] as? JsonPrimitive)?.booleanOrNull == true)
            return if (direct == null) o else prove(o, patience)
        } catch (e: Exception) {
            val code = socket.closeCode
            socket.close()
            throw if (code == RelaySocket.offline) RelayError.Offline() else e
        }
    }

    /**
     * The welcome is said in the open, and in somebody else's network anybody can say it: the app would call itself connected and never ask the relay.
     * Only the computer can seal an answer.
     */
    private suspend fun prove(o: Opened, patience: Long): Opened {
        if (!o.socket.send(o.seal(o.plain(buildJsonObject { put("id", 0); put("method", "GET"); put("path", "/api/version") }), 0))) throw RelayError.Lost()
        val frame = within(patience) { o.socket.next() }
        val said = o.read(o.open(frame, 0))
        if (said?.text("t") == "error") throw said.refusal() ?: RelayError.Lost()
        return Opened(o.socket, o.keys, o.deflate, o.run, 1, Crypto.number(frame) + 1, o.parts)
    }
}

/**
 * The way to one computer: a WebSocket to the relay, or straight to it in the same network (Direct.kt), encrypted from end to end (docs/protocol.md). It knows requests and what the computer sends by
 * itself, and nothing of what they're about. All its state is touched on `line` only, one thing at a time.
 */
class RelayConnection(
    private val computer: Paired, private val keys: Keys, private val net: Net, private val timing: Timing = Timing(),
    /** Milliseconds that go on while the phone sleeps. */
    private val clock: () -> Long, dispatcher: CoroutineDispatcher = Dispatchers.Default.limitedParallelism(1),
    /** Where the key is read. */
    private val io: CoroutineDispatcher = Dispatchers.IO,
    /** Where the computer is in its own network. */
    private val place: Whereabouts? = null,
) {
    /** How long things may take, in ms; the tests shorten these. */
    class Timing(
        val handshake: Long = 15_000,
        /** For any sign of life from a connection that's being checked. */
        val probe: Long = 4_000,
        /** The same just back on the screen or in another network: there the old connection is more often dead than slow. */
        val back: Long = 1_500,
        /** Who refuses at the computer's address is asked again for so long, beside the relay. */
        val refused: Long = 2_000,
        /** Quiet for so long, a connection is checked before the next request: a phone holds on to dead sockets for minutes. */
        val idle: Long = 12_000,
        /** A connection being opened that says nothing for so long gets another beside it: one begun in a lift comes to life late, a new one at once. */
        val another: Long = 4_000,
        /** A request unanswered for so long, with not a word from the computer since: is it there at all? And so long its word on that may take. */
        val doubt: Long = 8_000, val word: Long = 6_000,
        /** Before the second try when the relay says that the computer is offline: it may be connecting anew. */
        val offlinePause: Long = 2_000,
        /** So long the direct way is tried alone, where it worked the last time and where it didn't. */
        val aheadAgain: Long = 1_200, val ahead: Long = 400,
        /** Over the relay, in a network where the direct way didn't work, it's tried again so often. */
        val directAgain: Long = 60_000,
    )

    class Answer(val status: Int, val body: JsonElement)

    sealed interface Event {
        /** What the computer sent by itself. */
        class Push(val message: JsonObject) : Event
        class Lost(val session: Int) : Event
        /** Connected, and which way. `moved`: gone over from the relay with nothing lost, and what was subscribed to has to be asked for anew. */
        class On(val direct: Boolean, val moved: Boolean, val session: Int) : Event
    }

    private val line = dispatcher
    private val scope = CoroutineScope(SupervisorJob() + line)
    private val sink = Channel<Event>(Channel.UNLIMITED)
    /** In the order it happened. One reader. */
    val events: ReceiveChannel<Event> get() = sink

    private var open: Opened? = null
    private var sent = 0L
    private var received = 0L
    private var nextID = 1
    private val waiting = HashMap<Int, CompletableDeferred<Answer>>()
    private var lastHeard = 0L
    /** How many frames the computer has sent; the relay's own word isn't one. */
    private var words = 0L
    /** How long a word may take here, by how long connecting took. */
    private var patience = 0L
    /** The same just back, until then. */
    private var hurry = 0L
    private var hurryUntil = 0L

    // A long message goes in parts, each a frame, if the computer takes that: over a slow network a picture took the whole way for minutes, nothing
    // got past it, and the connection was given up as dead, time and again (docs/bad-network.md)
    private class Big(var rest: ByteArray, val gone: CompletableDeferred<Unit> = CompletableDeferred())
    /** Those on their way, one after another, and how many parts of them the computer hasn't told of yet. */
    private val going = ArrayDeque<Big>()
    private var untold = 0
    private var toldAt = 0L
    private var watching: Job? = null
    /** The parts of a message that have come. */
    private var coming = ByteArrayOutputStream()
    /** Counts the connections: what was subscribed to on one isn't on the next. */
    private var session = 0
    private var connecting: Deferred<Unit>? = null
    /** The sockets whose handshake is under way. */
    private val shaking = HashSet<RelaySocket>()
    /** The network in which it's connected directly; null over the relay. */
    private var here: Any? = null
    /** The one in which that has failed, and the last one it was tried in, and when. */
    private var failed: Any? = null
    private var tried: Any? = null
    private var triedAt = 0L
    /** Going over to the direct way. */
    private var moving = false
    private var probing: Deferred<Boolean>? = null
    private var sign: CompletableDeferred<Unit>? = null
    /** This device's key while it takes itself off the computer's list. */
    private var kept: ByteArray? = null

    /** Connects if it isn't connected; which connection it is now. */
    suspend fun connect(): Int = withContext(line) { ensure(); session }

    /** Something still waits for its answer. */
    suspend fun busy(): Boolean = withContext(line) { waiting.isNotEmpty() }

    /** Lets this connection go: another network, or nobody looks any more. The next request makes a new one. */
    fun drop(why: String) { scope.launch { letGo(why) } }
    private fun letGo(why: String) { if (open != null || shaking.isNotEmpty()) Log.add("letting the connection go: $why"); shaking.toList().forEach { it.close() }; reset(RelayError.Lost()) }

    /** The network to go directly in: this very device, if that's the computer, or the one at home. */
    private fun near(): Any? = if (portHere(computer.id) != null) Here else net.near
    private fun direct(near: Any): DirectInfo? = if (near == Here) portHere(computer.id)?.let { DirectInfo(it, listOf(Here.ADDRESS)) } else place?.direct

    /** The phone's way out is another one. A direct connection stays if the network at home is the same: it doesn't go by that. */
    fun networkChanged() { scope.launch { if (open == null || here == null || here != near()) letGo("another network") else hurryUntil = clock() + 3_000 } }

    /** The network at home has come or gone, or the system lets us into it now. */
    suspend fun nearChanged() = withContext(line) { if (here == null) tryDirect(soon = true) else if (here != near()) letGo("out of the network") }

    /** The app is on the screen again: what there is has to prove itself quickly. */
    fun back() { scope.launch { hurryUntil = clock() + 3_000 } }

    /** For good. */
    fun close() { scope.launch { shaking.toList().forEach { it.close() }; reset(RelayError.Lost()); sink.close(); scope.cancel() } }

    suspend fun keep(key: ByteArray?) = withContext(line) { kept = key }

    // Requests

    /**
     * Sends a request and waits for the answer. When the connection turns out to be dead, the request goes once more over a new one: what may be done
     * twice always, anything else when the server, still the same start of it, knows a repeated request by its key.
     * `on`: only over this connection, never again over another: a subscription lives on one.
     */
    suspend fun request(method: String, path: String, body: JsonObject? = null, timeout: Long = 20_000, on: Int? = null): Answer = withContext(line) { send(method, path, body, timeout, on) }

    /** Something that has no answer; it connects first if it has to. */
    suspend fun post(message: JsonObject) = withContext(line) { ensure(); say(open ?: throw RelayError.Lost(), message) }

    private suspend fun send(method: String, path: String, body: JsonObject?, timeout: Long, on: Int?): Answer {
        val key = if (method == "GET") null else UUID.randomUUID().toString()
        val harmless = harmless(method, path, body)
        var again = false
        var lost: Pair<RelayError, String>? = null // sent once, and it isn't known whether it was done; to which start of the server
        while (true) {
            if (on != null) {
                if (open == null || session != on) throw RelayError.Lost()
            } else try { ensure() } catch (e: RelayError) {
                // Nothing of this try was sent, so another one is always safe.
                if (again || !e.passes) throw lost?.first ?: e
                Log.add("couldn't connect (${e.brief}); trying once more")
                again = true
                if (e is RelayError.Offline) delay(timing.offlinePause)
                continue
            }
            if (lost != null && lost.second != open?.run) throw lost.first // the server was started anew and remembers nothing
            val sentTo = open?.run
            try {
                return exchange(method, path, body, key, timeout)
            } catch (e: RelayError) {
                if (again || on != null || !e.passes) throw e
                // No answer in time: the computer may just be slow, and then asking again doesn't help.
                if (e is RelayError.Timeout && alive()) throw e
                if (!harmless) lost = e to (sentTo ?: throw e)
                Log.add("$method ${path.substringBefore('?')} failed (${e.brief}); sending it again")
                again = true
                if (e is RelayError.Offline) delay(timing.offlinePause)
            }
        }
    }

    /** Whether it may be sent twice to any server: it only asks, sets something to a value, or carries a client_id, which the server looks for among what's saved. */
    private fun harmless(method: String, path: String, body: JsonObject?) = method in listOf("GET", "SUB", "UNSUB") || path.endsWith("/read") ||
        path == "/api/push" || path == "/api/screen" || path == "/api/device" || method == "POST" && body?.get("client_id") != null

    private suspend fun exchange(method: String, path: String, body: JsonObject?, key: String?, timeout: Long): Answer {
        val o = open ?: throw RelayError.Lost()
        val id = nextID++
        val answer = CompletableDeferred<Answer>()
        waiting[id] = answer
        var doubts: Job? = null
        try {
            val m = o.plain(buildJsonObject { put("id", id); put("method", method); put("path", path); if (body != null) put("body", body); if (key != null) put("key", key) })
            if (o.parts && m.size > PART) { val l = Big(m); going += l; sendParts(o); l.gone.await() } else say(o, m)
            // Its time begins once it has gone. The relay may be fine while the computer behind it went to sleep, or lost its network, without a word
            val heard = words
            if (timeout > timing.doubt) doubts = scope.launch { delay(timing.doubt); if (heard == words && o === open && !alive(timing.word)) Log.add("the computer doesn't say a word") }
            var got = withTimeoutOrNull(timeout) { answer.await() }
            // What's coming in parts goes before its answer: that isn't silence
            while (got == null && coming.size() > 0 && clock() - lastHeard < PAUSE) got = withTimeoutOrNull(1_000) { answer.await() }
            return got ?: throw RelayError.Timeout()
        } finally { doubts?.cancel(); waiting.remove(id) }
    }

    private fun say(o: Opened, message: JsonObject) = say(o, o.plain(message))
    private fun say(o: Opened, plain: ByteArray) {
        if (!o.socket.send(o.seal(plain, sent++))) { reset(RelayError.Lost(), o); throw RelayError.Lost() }
    }

    /** As many parts as may be on the way at once, so that short messages get through between them. */
    private fun sendParts(o: Opened) {
        while (untold < AHEAD) {
            val l = going.firstOrNull() ?: break; val last = l.rest.size <= PART
            val part = byteArrayOf(if (last) 3 else 2) + l.rest.copyOf(minOf(PART, l.rest.size))
            l.rest = if (last) ByteArray(0) else l.rest.copyOfRange(PART, l.rest.size)
            if (untold++ == 0) toldAt = clock()
            if (last) { going.removeFirst(); l.gone.complete(Unit) }
            try { say(o, part) } catch (_: RelayError) { return } // whoever waits has heard it
        }
        if (watching == null && untold > 0) watching = scope.launch {
            // Nothing told of them for long: the way is dead, or the computer's
            while (untold > 0) {
                delay(2_000)
                val still = clock() - toldAt
                if (still > 24_000) { Log.add("a long message doesn't go through"); reset(RelayError.Lost(), o) } else if (still > 7_000) alive()
            }
            watching = null
        }
    }
    private fun noParts(e: RelayError = RelayError.Lost()) {
        watching?.cancel(); watching = null
        coming = ByteArrayOutputStream(); untold = 0
        going.toList().also { going.clear() }.forEach { it.gone.completeExceptionally(e) }
    }

    // The connection

    private suspend fun ensure() {
        val was = open
        if (was != null && (clock() - lastHeard < timing.idle || alive() || open != null && open !== was)) return // or gone over to the direct way meanwhile
        val c = connecting ?: scope.async(start = CoroutineStart.LAZY) { try { dial() } finally { connecting = null } }.also { connecting = it }
        c.await()
    }

    /** Whether anything at all still comes over this connection when something is asked. One that's silent is dropped, and what waited on it fails as lost. */
    private suspend fun alive(atLeast: Long = 0): Boolean {
        val o = open ?: return false
        val p = probing ?: scope.async(start = CoroutineStart.LAZY) {
            try {
                val heard = CompletableDeferred<Unit>().also { sign = it }
                val id = nextID++ // its answer has nobody waiting: it's the sign that counts
                val ok = try { say(o, buildJsonObject { put("id", id); put("method", "GET"); put("path", "/api/version") }); heard(o, heard, if (clock() < hurryUntil) maxOf(hurry, atLeast) else maxOf(timing.probe, patience, atLeast)) } catch (_: RelayError) { false }
                if (!ok && o === open) { Log.add("the connection is dead"); reset(RelayError.Lost(), o) }
                ok && o === open
            } finally { probing = null; sign = null }
        }.also { probing = it }
        return p.await()
    }

    /** A message with pictures takes its time on a slow network, and nothing is answered before it's through. A dead socket ends by itself then (OkHttp: 10 s without a byte taken). */
    private suspend fun heard(o: Opened, sign: CompletableDeferred<Unit>, patience: Long): Boolean {
        while (true) { val going = o.socket.queued > 0; if (withTimeoutOrNull(patience) { sign.await() } != null) return true; if (!going || o !== open) return false }
    }

    /** Asks whether it's still there, if nothing was heard for so long: an answer that has stopped in its middle may mean a dead way. */
    suspend fun check(quiet: Long) { withContext(line) { if (open != null && clock() - lastHeard >= quiet) alive() } }

    private suspend fun dial() {
        val began = clock()
        try {
            val own = kept ?: withContext(io) { keys.get(computer.id) } ?: throw RelayError.NotPaired()
            val near = withContext(io) { near() }
            val info = if (near != null) withContext(io) { direct(near) } else null
            if (near != null && info != null) both(own, near, info) else take(byRelay(own), null)
            patience = (clock() - began).coerceAtMost(10_000) // a word is one way there and back, opening took three or four
            hurry = maxOf(timing.back, patience)
            Log.add("connected in ${clock() - began} ms${if (here != null) ", directly" else ""}")
        } catch (e: Exception) {
            Log.add("couldn't connect: ${e.brief}")
            throw net.plain(e)
        } finally { shaking.closeBut(open?.socket) }
    }

    /** Through the relay, tried anew every few seconds beside the ones that hang: the first that comes through is taken, `dial` closes the others. */
    private suspend fun byRelay(own: ByteArray): Opened {
        val came = Channel<Result<Opened>?>(Channel.UNLIMITED); val tries = ArrayList<Job>(); var left = 0 // null: time for another
        fun begin() { left++; tries += scope.launch { came.send(attempt { once(own) }) } }
        begin()
        tries += scope.launch { while (true) { delay(timing.another); came.send(null) } }
        var why: Throwable? = null
        return try { withTimeoutOrNull(timing.handshake) {
            var o: Opened? = null
            while (o == null) {
                val r = came.receive()
                if (r == null) begin() else r.onSuccess { o = it }.onFailure { e ->
                    why = e; left--
                    // Somebody has said why not: the others know no better
                    if (left == 0 || e is RelayError.Offline || e is RelayError && !e.passes) throw e
                }
            }
            o
        } ?: throw why ?: RelayError.Timeout() } finally { tries.forEach { it.cancel() } }
    }
    private suspend fun once(own: ByteArray) =
        Handshake.shake(net.connect(Relay.socket(computer.relay, computer.id)).also { shaking += it }, computer.key.base64(), own, patience = timing.handshake)

    private fun take(o: Opened, near: Any?, moved: Boolean = false) {
        noParts()
        open = o
        sent = o.sent; received = o.received; session++
        here = near
        lastHeard = clock()
        if (near != null) failed = null
        listen(o)
        sink.trySend(Event.On(near != null, moved, session))
        scope.launch(io) { place?.went(near != null) }
    }

    /** Both ways, the direct one a little ahead: whichever is open first. Away from home that costs a moment, once for each network. */
    private suspend fun both(own: ByteArray, near: Any, info: DirectInfo) {
        tried = near; triedAt = clock()
        val ahead = if (failed == near) 0 else if (withContext(io) { place?.worked == true }) timing.aheadAgain else timing.ahead
        val came = Channel<Pair<Any?, Result<Opened>>>(Channel.UNLIMITED)
        val over = CompletableDeferred<Unit>()
        val tries = listOf(
            scope.launch { came.send(near to attempt { net.directly(near, info, computer, own, shaking, again = timing.refused) { over.complete(Unit) } }); over.complete(Unit) },
            scope.launch { withTimeoutOrNull(ahead) { over.await() }; came.send(null to attempt { byRelay(own) }) })
        try {
            val (way, first) = came.receive()
            if (way == null || first.isFailure) failed = near
            first.getOrNull()?.let { return take(it, way) }
            val (other, second) = came.receive()
            second.getOrNull()?.let { return take(it, other) }
            val (relay, direct) = (if (way == null) first to second else second to first).let { (r, d) -> r.exceptionOrNull()!! to d.exceptionOrNull()!! }
            // What it says there of this device isn't sealed: it counts only if the relay leads nowhere
            throw if (relay.nowhere && (direct is RelayError.NotPaired || direct is RelayError.OldApp)) direct else relay
        } finally { tries.forEach { it.cancel() } } // the other one isn't needed
    }

    /**
     * Goes over from the relay to the direct way if there is one now, home again: opened beside the connection there is, and taken in a moment when nothing
     * waits for its answer. The other way round it's a connection that broke. `soon`: something has changed, else once a minute.
     */
    suspend fun tryDirect(soon: Boolean = false): Unit = withContext(line) {
        val old = open ?: return@withContext
        val near = near() ?: return@withContext
        if (here != null || moving || !soon && tried == near && clock() - triedAt < timing.directAgain) return@withContext
        moving = true
        val made = ArrayList<RelaySocket>()
        try {
            val info = withContext(io) { direct(near) } ?: return@withContext
            val own = withContext(io) { keys.get(computer.id) } ?: return@withContext
            tried = near; triedAt = clock()
            val o = net.directly(near, info, computer, own, made)
            var left = 100
            while (open === old && waiting.isNotEmpty() && left-- > 0) delay(100)
            if (open !== old || waiting.isNotEmpty() || near() != near) { tried = null; return@withContext } // another time
            Log.add("going over to the direct way")
            take(o, near, moved = true)
            old.socket.close()
        } catch (e: CancellationException) { throw e } catch (e: Exception) { failed = near; Log.add("not directly: ${e.brief}") } finally { made.closeBut(open?.socket); moving = false }
    }

    private fun listen(o: Opened) = scope.launch {
        while (o === open) deliver(o, o.socket.incoming.receiveCatching().getOrNull() ?: break) // closed, or broken
        reset(if (o.socket.closeCode == RelaySocket.offline) RelayError.Offline() else RelayError.Lost(), o)
    }

    private fun deliver(o: Opened, frame: ByteArray) {
        if (o !== open) return
        val m = try {
            var plain = o.open(frame, received).also { received = Crypto.number(frame) + 1 }
            lastHeard = clock(); words++
            sign?.complete(Unit)
            val flag = if (o.parts) plain.firstOrNull()?.toInt() else null
            if (flag == 2 || flag == 3) {
                coming.write(plain, 1, plain.size - 1)
                if (coming.size() > MOST) return reset(RelayError.Lost(), o)
                if (flag == 2) return
                plain = coming.toByteArray(); coming = ByteArrayOutputStream()
            }
            o.read(plain)
        } catch (e: GeneralSecurityException) {
            // Not sealed by the computer: the word before closing for old apps, which the relay could have written too. No more than a lost connection.
            Log.add("a message can't be opened: ${e.brief}")
            return reset(RelayError.Lost(), o)
        }
        if (m == null) return Log.add("a message isn't JSON")
        val id = m.int("id")
        if (id != null) {
            waiting.remove(id)?.complete(Answer(m.int("status") ?: 500, m["body"] ?: JsonNull))
        } else if (m.text("t") == "error") {
            Log.add("the computer closed the connection: ${m.text("code")}")
            reset(m.refusal() ?: RelayError.Lost(), o)
        } else if (m.text("t") == "got") {
            untold = maxOf(0, untold - 1); toldAt = clock()
            sendParts(o)
        } else sink.trySend(Event.Push(m))
    }

    /** The connection is over: whoever waits hears it. `of`: only if it's still this one. */
    private fun reset(e: RelayError, of: Opened? = open) {
        val o = open ?: return
        if (o !== of) return
        Log.add("connection closed: ${e.brief}")
        open = null
        here = null
        o.socket.close()
        noParts(e)
        val failed = waiting.values.toList()
        waiting.clear()
        failed.forEach { it.completeExceptionally(e) }
        sink.trySend(Event.Lost(session))
    }

    companion object {
        /** A part of a long message, how many of them may be on the way untold of, and the most that may come in parts (docs/protocol.md, Parts). */
        const val PART = 16 shl 10; const val AHEAD = 4; private const val MOST = 64 shl 20
        /** Parts that have stopped coming for so long aren't coming. */
        private const val PAUSE = 6_000L
    }
}
