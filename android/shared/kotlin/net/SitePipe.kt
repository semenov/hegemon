package ai.semenov.hegemon

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonObjectBuilder
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject
import java.io.BufferedInputStream
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.NetworkInterface
import java.net.ServerSocket
import java.net.Socket
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicInteger
import java.util.zip.Inflater

/**
 * The way of a site on the computer to the web view (docs/site.md, SitePipe.swift): an HTTP proxy on this device's own loopback, for our web view alone (it has a
 * password: other apps reach the port too, and Android's SOCKS knows none). Each connection the page makes goes as a stream of messages through a sealed connection to the
 * computer, one of its own, so that a big file doesn't hold up the chats. So the page has its real address, `localhost:5173`, and the computer looks at every port it asks for.
 * On a computer the page is shown by its own browser, which nobody can give a proxy: there it `stands` at the site's port itself (docs/linux-app.md, Sites).
 */
class SitePipe(private val conn: RelayConnection, private val source: Source, /** Why a port didn't open: "stopped", "refused", "lost". Said on any thread. */ private val refused: (port: Int, why: String) -> Unit) {
    /** What the page may be: a port of the chat's project, or the project's files. */
    sealed interface Source {
        data class Port(val chat: String) : Source
        data class Page(val chat: String?, val project: String?, val page: String, val copy: Int?) : Source
    }

    private class Stream(val id: Int, val port: Int) {
        /** On its way to the computer. */
        val out = MutableStateFlow(0)
        /** From the computer; it ends when the server there has said all. */
        val coming = Channel<ByteArray>(Channel.UNLIMITED)
        /** Nothing more is taken from the page for it. What it said before that is still on its way. */
        @Volatile var over = false
        /** The connection it went by is gone: what waits has nowhere to go. */
        @Volatile var dead = false
        /** Its socket goes on with another port: it isn't to be closed with this one. */
        @Volatile var left = false
        /** Why it was closed, "stopped", "refused", "lost"; null if it simply ended. */
        @Volatile var why: String? = null
        var writing: Job? = null
    }

    // Two of them wait in a read and in a write for each connection of the page, and it may have dozens
    private val io = Dispatchers.IO.limitedParallelism(160)
    private val scope = CoroutineScope(SupervisorJob() + io)
    private val streams = ConcurrentHashMap<Int, Stream>()
    private val sockets = ConcurrentHashMap.newKeySet<Socket>()
    private val next = AtomicInteger(1)
    private val outbox = Channel<Pair<Stream, JsonObject>>(Channel.UNLIMITED)
    private val servers = ConcurrentHashMap.newKeySet<ServerSocket>()
    private var resting: Job? = null
    /** Which port here leads to which there. */
    private val stands = ConcurrentHashMap<Int, Int>()
    private var standing: Standing? = null

    val user = UUID.randomUUID().toString(); val password = UUID.randomUUID().toString()
    /** Nobody else's: a site's own question for a password isn't answered with ours. */
    val realm = UUID.randomUUID().toString()

    /** Listens; on which port. */
    suspend fun open(): Int {
        begin()
        val s = withContext(io) { ServerSocket(0, 64, LOOP) }
        listen(s, ::serve)
        return s.localPort
    }
    private fun listen(s: ServerSocket, does: suspend (Socket) -> Unit) {
        servers += s
        scope.launch { while (true) { val c = try { s.accept() } catch (_: IOException) { break }; sockets += c; launch { try { c.tcpNoDelay = true; does(c) } catch (_: IOException) {} finally { c.close(); sockets -= c } } } }
    }
    private fun begin() {
        // One after another: a stream's bytes have to stay in their order
        scope.launch { for ((s, m) in outbox) if (!s.dead || "end" in m) try { conn.post(m) } catch (_: RelayError) { lost(s) } }
        scope.launch { for (e in conn.events) when (e) { is RelayConnection.Event.Push -> take(e.message); is RelayConnection.Event.Lost -> streams.values.forEach(::lost); is RelayConnection.Event.On -> {} } }
    }

    /** What the browser is let do. */
    class Standing(/** Whether this one may come in: another user of the computer reaches its ports too. */ val lets: (Socket) -> Boolean,
        /** Whether the project has something at that other port, which the page speaks of. */ val has: suspend (Int) -> Boolean, /** What the browser shows when there's no page. */ val says: (String) -> String)

    /** Listens in the stead of the site's port, at the same one if nobody has it here: then the page has its real address. On which. */
    suspend fun stand(port: Int, how: Standing): Int {
        stands.entries.firstOrNull { it.value == port }?.let { return it.key }
        if (standing == null) { standing = how; begin() }
        return withContext(io) { (if (port >= 1024) at(port) else null) ?: at(0) ?: throw IOException("no port") }.also { lead(it, port) }.first
    }
    /** By both of its names for itself, or the browser would come to somebody else's by the other one. */
    private fun at(port: Int): Pair<Int, List<ServerSocket>>? {
        val made = ArrayList<ServerSocket>()
        for (i in 1..20) {
            try { made += ServerSocket(port, 64, LOOP); made += ServerSocket(made[0].localPort, 64, LOOP6); return made[0].localPort to made } catch (e: IOException) {
                if (made.size == 1 && NetworkInterface.getByInetAddress(LOOP6) == null) return made[0].localPort to made // a computer without IPv6
                made.forEach { it.close() }; made.clear(); if (port != 0) return null
            }
        }
        return null
    }
    private fun lead(at: Pair<Int, List<ServerSocket>>, port: Int) { stands[at.first] = port; at.second.forEach { listen(it) { c -> pass(c, port) } } }

    private val asked = ConcurrentHashMap.newKeySet<Int>()
    /** A page may speak of another port of the project's, its server's say: before the browser has read that, somebody has to be there. Taken here already, it stays whose it is. */
    private suspend fun others(b: ByteArray, how: Standing) {
        for (m in SPOKEN.findAll(b.toString(Charsets.ISO_8859_1))) {
            val port = m.groupValues[1].toInt()
            if (port !in 1024..65535 || port in stands.values || asked.size >= 12 || !asked.add(port)) continue
            if (how.has(port)) withContext(io) { at(port) }?.let { lead(it, port) }
        }
    }

    private suspend fun pass(c: Socket, port: Int) {
        val how = standing ?: return
        if (!how.lets(c)) return
        val from = BufferedInputStream(c.getInputStream(), 64 shl 10); val to = c.getOutputStream()
        from.mark(1); val first = from.read(); if (first < 0) return; from.reset()
        val head = if (first == 22) null else ProxyHead.read(from) ?: return // sealed by the site itself: 22 begins TLS
        // Any page in the browser can have its own name lead to this computer, and would read the site as its own. One connection is only for one name
        if (head != null && !head.home) return to.say("403 Forbidden")
        resting?.cancel()
        val s = begin(port, c, to, how, head != null)
        try { if (head != null) say(s, head.whole()); pump(from, s, null) } finally { end(s); s.writing?.join() }
    }

    fun close() {
        conn.close(); outbox.close()
        servers.forEach { try { it.close() } catch (_: IOException) {} }
        sockets.forEach { try { it.close() } catch (_: IOException) {} }
        scope.cancel()
    }
    /** Nobody looks: the next thing the page asks for connects anew. */
    fun rest() = conn.drop("the site isn't looked at")

    // The web view's side

    private suspend fun serve(c: Socket) {
        val from = BufferedInputStream(c.getInputStream(), 64 shl 10); val to = c.getOutputStream(); var s: Stream? = null
        try { while (true) {
            val h = ProxyHead.read(from) ?: break
            val on = s?.takeIf { !it.over }
            if (!h.knows(user, password)) {
                if (!h.toProxy || on != null) break // asked as a site, or in the middle of another's
                from.leave(h.length ?: break); to.say("407 Proxy Authentication Required", "Proxy-Authenticate: Basic realm=\"$realm\"\r\n"); continue
            }
            if (h.host != "localhost") { to.say("403 Forbidden"); break }
            if (h.tunnel) { to.write("HTTP/1.1 200 OK\r\n\r\n".toByteArray()); to.flush(); s = begin(h.port, c, to); pump(from, s, null); break }
            // The next request on the same socket: another port of the page's, or the same
            if (on == null || on.port != h.port) { if (on != null) { on.left = true; end(on); on.writing?.join() } else if (s != null) break; s = begin(h.port, c, to) }
            say(s, h.forServer())
            if (h.length == null) { pump(from, s, null); break }
            if (!pump(from, s, h.length)) break
        } } finally { s?.let(::end) }
    }

    /** Said to be open at once: waiting for the computer would cost a way there and back for each connection. */
    private fun begin(port: Int, c: Socket, to: OutputStream, how: Standing? = null, tells: Boolean = false): Stream {
        val s = Stream(next.getAndIncrement(), port); streams[s.id] = s
        post(s) { putJsonObject("open") { when (source) {
            is Source.Port -> { put("chat", source.chat); put("port", port) }
            is Source.Page -> { source.chat?.let { put("chat", it) }; if (port == 80) { put("page", source.page); source.copy?.let { put("copy", it) }; source.project?.let { put("project", it) } } else put("port", port) }
        } } }
        s.writing = scope.launch {
            var some = false
            try {
                // Acknowledged once the web view has it: a page that takes its time holds the computer back
                for (b in s.coming) { some = true; if (tells && how != null) others(b, how); to.write(b); to.flush(); post(s) { put("got", b.size) } }
                val why = s.why
                if (tells && how != null && !some && why != null) to.tell(how.says(why))
                if (!s.left) c.shutdownOutput()
            } catch (_: IOException) { end(s) }
            if (!s.left) { s.over = true; streams -= s.id; try { c.close() } catch (_: IOException) {}; if (how != null) idle() }
        }
        return s
    }

    /** The browser has nothing open any more: the connection goes in a minute, the port stays for whoever reloads the page. */
    private fun idle() { if (streams.isEmpty()) { resting?.cancel(); resting = scope.launch { delay(60_000); if (streams.isEmpty()) rest() } } }

    /** What the page sends: so many bytes, or to its end. False: it has ended. */
    private suspend fun pump(from: InputStream, s: Stream, length: Long?): Boolean {
        var left = length ?: Long.MAX_VALUE; val b = ByteArray(PIECE)
        while (left > 0) { val n = from.read(b, 0, minOf(left, PIECE.toLong()).toInt()); if (n < 0) return false; say(s, b.copyOf(n)); left -= n }
        return true
    }

    /** Goes on as long as the computer keeps up. */
    private suspend fun say(s: Stream, bytes: ByteArray) {
        for (at in bytes.indices step PIECE) {
            val part = bytes.copyOfRange(at, minOf(bytes.size, at + PIECE))
            s.out.first { it + part.size <= WINDOW || s.over }
            if (s.over) throw IOException("over")
            s.out.update { it + part.size }
            post(s) { put("d", part.base64()) }
        }
    }

    private fun end(s: Stream) { if (!s.over) { post(s) { put("end", true) }; done(s) } }
    private fun done(s: Stream) { s.over = true; streams -= s.id; s.coming.close(); s.out.update { 0 } }
    private fun lost(s: Stream) { s.dead = true; if (!s.over) { s.why = "lost"; refused(s.port, "lost"); done(s) } }
    private fun post(s: Stream, what: JsonObjectBuilder.() -> Unit) { outbox.trySend(s to buildJsonObject { put("tun", s.id); what() }) }

    // The computer's side

    private fun take(m: JsonObject) {
        if (m.text("t") != "tun") return
        val s = streams[m.int("tun") ?: return] ?: return
        m.int("got")?.let { n -> s.out.update { maxOf(0, it - n) } }
        val bytes = m.bytes("d") ?: m.bytes("z")?.let { try { unpack(it) } catch (_: java.util.zip.DataFormatException) { return lost(s) } }
        if (bytes != null && bytes.isNotEmpty()) s.coming.trySend(bytes)
        if (m.yes("end")) { m.text("why")?.let { s.why = it; refused(s.port, it) }; s.coming.close() }
    }

    private fun unpack(z: ByteArray): ByteArray {
        val i = Inflater(true); val out = ByteArrayOutputStream(); val b = ByteArray(PIECE)
        try { i.setInput(z); while (!i.finished()) { val n = i.inflate(b); if (n == 0 && (i.needsInput() || i.needsDictionary()) || out.size() > 4 * WINDOW) break; out.write(b, 0, n) } } finally { i.end() }
        return out.toByteArray()
    }

    companion object { private const val WINDOW = 256 shl 10; private const val PIECE = 32 shl 10
        private val LOOP = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1)); private val LOOP6 = InetAddress.getByAddress(ByteArray(16).also { it[15] = 1 })
        private val SPOKEN = Regex("(?:localhost|127\\.0\\.0\\.1):(\\d{4,5})(?!\\d)")
    }
}

private fun OutputStream.say(status: String, more: String = "") { write("HTTP/1.1 $status\r\n${more}Content-Length: 0\r\n\r\n".toByteArray()); flush() }
/** In place of a page: one is only asked for, so that a script or a picture doesn't take it for its own. */
private fun OutputStream.tell(words: String) {
    val b = "<!doctype html><meta charset=utf-8><meta name=viewport content=\"width=device-width\"><title>Lunokod</title><body style=\"font:18px system-ui;margin:20vh auto;max-width:30em;padding:0 1em;text-align:center\">${words.replace("&", "&amp;").replace("<", "&lt;")}".toByteArray()
    write("HTTP/1.1 502 Bad Gateway\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: no-store\r\nConnection: close\r\nContent-Length: ${b.size}\r\n\r\n".toByteArray() + b); flush()
}
private fun InputStream.leave(n: Long) { var left = n; while (left > 0) { val m = skip(left); if (m > 0) left -= m else if (read() < 0) return else left-- } }

/** The head of a request as a browser says it to a proxy. */
class ProxyHead private constructor(private val method: String, private val target: String, private val version: String, private val lines: List<String>) {
    val tunnel = method == "CONNECT"
    private val uri = if (tunnel) null else Regex("^http://([^/?#]*)([^#]*)", RegexOption.IGNORE_CASE).find(target)
    /** Said to a proxy, not to a site. */
    val toProxy = tunnel || uri != null
    private val place = (if (tunnel) target else uri?.groupValues?.get(1).orEmpty()).substringAfterLast('@')
    val host = place.substringBeforeLast(':').lowercase()
    val port = place.substringAfterLast(':', "").toIntOrNull() ?: 80
    private fun value(name: String) = lines.firstOrNull { it.startsWith("$name:", ignoreCase = true) }?.substringAfter(':')?.trim()
    /** Of the body; null: it isn't known, or something else than requests comes after this. */
    val length: Long? = if (value("Transfer-Encoding") != null || value("Upgrade") != null) null else (value("Content-Length") ?: "0").toLongOrNull()?.takeIf { it >= 0 }

    fun knows(user: String, password: String) = value("Proxy-Authorization") == "Basic " + "$user:$password".toByteArray().base64()
    /** Said to this computer by its own name. */
    val home get() = !toProxy && value("Host").orEmpty().lowercase().replace(Regex(":\\d+$"), "") in listOf("localhost", "127.0.0.1", "[::1]")
    /** As it came. */
    fun whole() = ("$method $target $version\r\n" + lines.joinToString("") { "$it\r\n" } + "\r\n").toByteArray(Charsets.ISO_8859_1)
    /** As the server itself would hear it. */
    fun forServer(): ByteArray {
        val path = uri?.groupValues?.get(2).orEmpty().let { if (it.startsWith("/")) it else "/$it" }
        return ("$method $path $version\r\n" + lines.filter { l -> !l.startsWith("Proxy-", ignoreCase = true) }.joinToString("") { "$it\r\n" } + "\r\n").toByteArray(Charsets.ISO_8859_1)
    }

    companion object {
        /** Null at the end, or if it isn't one. */
        fun read(from: InputStream): ProxyHead? {
            val b = ByteArrayOutputStream(); var end = 0
            while (end < 4) { val c = from.read(); if (c < 0 || b.size() > 256 shl 10) return null; b.write(c); end = if (c == (if (end % 2 == 0) 13 else 10)) end + 1 else if (c == 13) 1 else 0 }
            val all = b.toByteArray().toString(Charsets.ISO_8859_1).trimEnd('\r', '\n').split("\r\n"); val first = all[0].split(' ')
            return if (first.size == 3) ProxyHead(first[0], first[1], first[2], all.drop(1)) else null
        }
    }
}
