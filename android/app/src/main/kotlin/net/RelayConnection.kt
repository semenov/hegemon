package ai.semenov.hegemon

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Deferred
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
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.add
import kotlinx.serialization.json.put
import java.security.GeneralSecurityException
import java.util.UUID

/** An open connection, the handshake behind it. */
class Opened(val socket: RelaySocket, val keys: Crypto.Keys, val deflate: Boolean, /** Which start of the server this is. */ val run: String?)

object Handshake {
    class Pairing(val secret: ByteArray, val device: String)

    suspend fun shake(socket: RelaySocket, computer: ByteArray, own: ByteArray, pairing: Pairing? = null, patience: Long = 15_000): Opened {
        try {
            val eph = Crypto.bytes(32)
            val (key, ephKey) = Crypto.publicKey(own) to Crypto.publicKey(eph)
            socket.sendText(buildJsonObject {
                put("t", if (pairing == null) "hello" else "pair")
                put("key", key.base64()); put("eph", ephKey.base64())
                put("compress", buildJsonArray { add("deflate") })
                put("client", AppVersion.client); put("app", AppVersion.number); put("api", AppVersion.api)
                if (pairing != null) {
                    put("name", pairing.device); put("kind", "android")
                    put("proof", Crypto.proof(pairing.secret, key, ephKey).base64())
                }
            })
            val said = within(patience) { socket.next() }.json() ?: throw RelayError.Protocol("unexpected reply")
            said.refusal()?.let { throw it }
            val theirs = said.bytes("eph")?.takeIf { said.text("t") == "welcome" } ?: throw RelayError.Protocol("unexpected reply")
            return Opened(socket, Crypto.keys(own, eph, computer, theirs), said.text("compress") == "deflate", said.text("run"))
        } catch (e: Exception) {
            val code = socket.closeCode
            socket.close()
            throw if (code == RelaySocket.offline) RelayError.Offline() else e
        }
    }
}

/**
 * The way to one computer: a WebSocket to the relay, encrypted from end to end (docs/protocol.md). It knows requests and what the computer sends by
 * itself, and nothing of what they're about. All its state is touched on `line` only, one thing at a time.
 */
class RelayConnection(
    private val computer: Paired, private val keys: Keys, private val net: Net, private val timing: Timing = Timing(),
    /** Milliseconds that go on while the phone sleeps. */
    private val clock: () -> Long, dispatcher: CoroutineDispatcher = Dispatchers.Default.limitedParallelism(1),
    /** Where the key is read. */
    private val io: CoroutineDispatcher = Dispatchers.IO,
) {
    /** How long things may take, in ms; the tests shorten these. */
    class Timing(
        val handshake: Long = 15_000,
        /** For any sign of life from a connection that's being checked. */
        val probe: Long = 4_000,
        /** Quiet for so long, a connection is checked before the next request: a phone holds on to dead sockets for minutes. */
        val idle: Long = 12_000,
        /** Before the second try when the relay says that the computer is offline: it may be connecting anew. */
        val offlinePause: Long = 2_000,
    )

    class Answer(val status: Int, val body: JsonElement)

    sealed interface Event {
        /** What the computer sent by itself. */
        class Push(val message: JsonObject) : Event
        class Lost(val session: Int) : Event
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
    /** Counts the connections: what was subscribed to on one isn't on the next. */
    private var session = 0
    private var connecting: Deferred<Unit>? = null
    /** The socket whose handshake is under way. */
    private var shaking: RelaySocket? = null
    private var probing: Deferred<Boolean>? = null
    private var sign: CompletableDeferred<Unit>? = null
    /** This device's key while it takes itself off the computer's list. */
    private var kept: ByteArray? = null

    /** Connects if it isn't connected; which connection it is now. */
    suspend fun connect(): Int = withContext(line) { ensure(); session }

    /** Something still waits for its answer. */
    suspend fun busy(): Boolean = withContext(line) { waiting.isNotEmpty() }

    /** Lets this connection go: another network, or nobody looks any more. The next request makes a new one. */
    fun drop(why: String) { scope.launch { if (open != null || shaking != null) Log.add("letting the connection go: $why"); shaking?.close(); reset(RelayError.Lost()) } }

    /** For good. */
    fun close() { scope.launch { shaking?.close(); reset(RelayError.Lost()); sink.close(); scope.cancel() } }

    suspend fun keep(key: ByteArray?) = withContext(line) { kept = key }

    // Requests

    /**
     * Sends a request and waits for the answer. When the connection turns out to be dead, the request goes once more over a new one: what may be done
     * twice always, anything else when the server, still the same start of it, knows a repeated request by its key.
     * `on`: only over this connection, never again over another: a subscription lives on one.
     */
    suspend fun request(method: String, path: String, body: JsonObject? = null, timeout: Long = 20_000, on: Int? = null): Answer = withContext(line) { send(method, path, body, timeout, on) }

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
        try {
            say(o, buildJsonObject { put("id", id); put("method", method); put("path", path); if (body != null) put("body", body); if (key != null) put("key", key) })
            return withTimeoutOrNull(timeout) { answer.await() } ?: throw RelayError.Timeout()
        } finally { waiting.remove(id) }
    }

    private fun say(o: Opened, message: JsonObject) {
        val plain = message.toString().toByteArray() // what an app sends is small: as it is
        val frame = Crypto.seal(if (o.deflate) byteArrayOf(0) + plain else plain, o.keys.send, Crypto.nonce(sent++))
        if (!o.socket.send(frame)) { reset(RelayError.Lost(), o); throw RelayError.Lost() }
    }

    // The connection

    private suspend fun ensure() {
        if (open != null) {
            if (clock() - lastHeard < timing.idle || alive()) return
        }
        val c = connecting ?: scope.async(start = CoroutineStart.LAZY) { try { dial() } finally { connecting = null } }.also { connecting = it }
        c.await()
    }

    /** Whether anything at all still comes over this connection when something is asked. One that's silent is dropped, and what waited on it fails as lost. */
    private suspend fun alive(): Boolean {
        val o = open ?: return false
        val p = probing ?: scope.async(start = CoroutineStart.LAZY) {
            try {
                val heard = CompletableDeferred<Unit>().also { sign = it }
                val id = nextID++ // its answer has nobody waiting: it's the sign that counts
                val ok = try { say(o, buildJsonObject { put("id", id); put("method", "GET"); put("path", "/api/version") }); withTimeoutOrNull(timing.probe) { heard.await() } != null } catch (_: RelayError) { false }
                if (!ok && o === open) { Log.add("the connection is dead"); reset(RelayError.Lost(), o) }
                ok && o === open
            } finally { probing = null; sign = null }
        }.also { probing = it }
        return p.await()
    }

    private suspend fun dial() {
        val began = clock()
        try {
            val own = kept ?: withContext(io) { keys.get(computer.id) } ?: throw RelayError.NotPaired()
            val socket = net.connect(Relay.socket(computer.relay, computer.id)).also { shaking = it }
            val o = try { Handshake.shake(socket, computer.key.base64(), own, patience = timing.handshake) } finally { shaking = null }
            open = o
            sent = 0; received = 0; session++
            lastHeard = clock()
            listen(o)
            Log.add("connected in ${clock() - began} ms")
        } catch (e: Exception) {
            Log.add("couldn't connect: ${e.brief}")
            throw net.plain(e)
        }
    }

    private fun listen(o: Opened) = scope.launch {
        while (o === open) deliver(o, o.socket.incoming.receiveCatching().getOrNull() ?: break) // closed, or broken
        reset(if (o.socket.closeCode == RelaySocket.offline) RelayError.Offline() else RelayError.Lost(), o)
    }

    private fun deliver(o: Opened, frame: ByteArray) {
        if (o !== open) return
        val m = try {
            if (frame.size < 28 || Crypto.number(frame) < received) throw GeneralSecurityException("an old number")
            val plain = Crypto.open(frame, o.keys.receive)
            received = Crypto.number(frame) + 1
            (if (o.deflate) Crypto.unpack(plain) else plain).json()
        } catch (e: GeneralSecurityException) {
            // Not sealed by the computer: the word before closing for old apps, which the relay could have written too. No more than a lost connection.
            Log.add("a message can't be opened: ${e.brief}")
            return reset(RelayError.Lost(), o)
        }
        lastHeard = clock()
        sign?.complete(Unit)
        if (m == null) return Log.add("a message isn't JSON")
        val id = m.int("id")
        if (id != null) {
            waiting.remove(id)?.complete(Answer(m.int("status") ?: 500, m["body"] ?: JsonNull))
        } else if (m.text("t") == "error") {
            Log.add("the computer closed the connection: ${m.text("code")}")
            reset(m.refusal() ?: RelayError.Lost(), o)
        } else sink.trySend(Event.Push(m))
    }

    /** The connection is over: whoever waits hears it. `of`: only if it's still this one. */
    private fun reset(e: RelayError, of: Opened? = open) {
        val o = open ?: return
        if (o !== of) return
        Log.add("connection closed: ${e.brief}")
        open = null
        o.socket.close()
        val failed = waiting.values.toList()
        waiting.clear()
        failed.forEach { it.completeExceptionally(e) }
        sink.trySend(Event.Lost(session))
    }
}
