package ai.semenov.hegemon

import android.net.Network
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.Inet4Address
import java.net.InetAddress
import java.net.Proxy
import java.net.Socket
import java.net.UnknownHostException
import java.security.GeneralSecurityException
import java.util.concurrent.TimeUnit
import javax.net.SocketFactory
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.channels.ReceiveChannel
import kotlinx.coroutines.runInterruptible
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonObject
import okhttp3.ConnectionSpec
import okhttp3.Dns
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.BufferedSink
import okio.ByteString
import okio.ByteString.Companion.toByteString

/** The WebSocket under a connection; the tests put a pretend computer behind it. */
interface RelaySocket {
    /** Queues a message, also before it's open. False: it's closed. */
    fun send(data: ByteArray): Boolean
    /** Returns once it's open. */
    suspend fun ready() {}
    /** Bytes that haven't left yet: while there are any it's at work, however quiet the other end is. */
    val queued: Long get() = 0
    /** The messages in their order; it ends when the socket has closed, whoever closed it. */
    val incoming: ReceiveChannel<ByteArray>
    fun close()
    /** The WebSocket's close code, 0 while there's none. */
    val closeCode: Int

    companion object { /** The computer isn't connected to the relay. */ const val offline = 4404 }
}

suspend fun RelaySocket.next(): ByteArray = incoming.receiveCatching().let { it.getOrNull() ?: throw it.exceptionOrNull() ?: RelayError.Lost() }
fun RelaySocket.sendText(m: JsonObject) { 
    if (!send(m.toString().toByteArray())) throw incoming.tryReceive().exceptionOrNull() ?: RelayError.Lost() // why it closed already, if that's known
}

/** The ways out into the network; one for the app. */
interface Net {
    fun connect(url: String): RelaySocket
    /** The network at home, if the phone is in one and may go into it: another object each time. Null: there's only the relay. */
    val near: Any? get() = null
    /** Straight to a computer in that network, past the relay. */
    fun connect(host: String, port: Int, near: Any): RelaySocket = throw RelayError.Lost()
    /** Status and the body, if it's a JSON object. */
    suspend fun get(url: String): Pair<Int, JsonObject?>
    /** A file to where the computer said, by the relay or in the network at home. `write` gives its `length` bytes. Status and the body. */
    suspend fun put(url: String, token: String, length: Long, write: (OutputStream) -> Unit): Pair<Int, JsonObject?> = throw RelayError.Lost()
    /** A file from the byte `from` on: `take` gets the status (206: from there; 200: all of it) and the bytes, off the main thread. */
    suspend fun <T> read(url: String, token: String?, from: Long, take: (Int, InputStream) -> T): T = throw RelayError.Lost()
    /** Such a file from there, as it lies there, into `to`. The status. */
    suspend fun fetch(url: String, token: String, to: File): Int = throw RelayError.Lost()
    /** Away with it there; whether that worked nobody asks, it goes by itself later. */
    suspend fun delete(url: String, token: String) {}
    /** Whether the system says that there's a network at all. */
    val online: Boolean

    /** An error in our words: a socket's own ("Software caused connection abort") means nothing to the person. */
    fun plain(e: Exception): Exception = when (e) {
        is RelayError, is ServerError, is CancellationException -> e
        is IOException -> if (online) RelayError.NoRelay() else RelayError.NoInternet()
        is GeneralSecurityException -> RelayError.Protocol("bad keys")
        else -> RelayError.Protocol(e.brief) // the Keystore's own, on some phones
    }
}

/** `block`, or `Timeout` after so many ms. Not `withTimeout`: its exception is a cancellation, and would be taken for the caller's own. */
suspend fun <T : Any> within(ms: Long, block: suspend () -> T): T = withTimeoutOrNull(ms) { block() } ?: throw RelayError.Timeout()

class OkNet(private val local: LocalNetwork = LocalNetwork(), private val isOnline: () -> Boolean) : Net {
    private val client = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .minWebSocketMessageToCompress(Long.MAX_VALUE) // what's encrypted doesn't get smaller
        // The manifest lets http through, for the direct way alone (res/xml/network.xml). A scratch relay has no TLS.
        .connectionSpecs(if (BuildConfig.DEBUG) listOf(ConnectionSpec.MODERN_TLS, ConnectionSpec.CLEARTEXT) else listOf(ConnectionSpec.MODERN_TLS))
        .build()
    private val direct = client.newBuilder().connectTimeout(4, TimeUnit.SECONDS).connectionSpecs(listOf(ConnectionSpec.CLEARTEXT)).proxy(Proxy.NO_PROXY).followRedirects(false).build()
    override val online get() = isOnline()

    override fun connect(url: String): RelaySocket = OkSocket(client, url)

    override val near get() = local.open
    override fun connect(host: String, port: Int, near: Any): RelaySocket =
        OkSocket(home(near), "ws://$host:$port/v1/phone")
    private fun home(near: Any?) = (near as? Network)?.let { direct.newBuilder().socketFactory(Within(it)).dns(names(it)).build() } ?: direct

    /** Without TLS only to an address at home, and what goes there is sealed already. */
    private fun where(url: String, wait: Long = 60): Pair<HttpUrl, OkHttpClient> {
        val to = url.toHttpUrlOrNull() ?: throw RelayError.Protocol("no address for a file")
        return to to (if (!to.isHttps && DirectInfo.isNear(to.host)) home(near) else client).newBuilder().readTimeout(wait, TimeUnit.SECONDS).build()
    }
    override suspend fun fetch(url: String, token: String, to: File): Int {
        val (at, by) = where(url)
        return try { runInterruptible(Dispatchers.IO) {
            by.newCall(Request.Builder().url(at).header("Authorization", "Bearer $token").build()).execute().use { r -> if (r.code == 200) to.outputStream().use { r.body.byteStream().copyTo(it) }; r.code }
        } } catch (e: IOException) { throw plain(e) }
    }
    override suspend fun delete(url: String, token: String) {
        val (at, by) = where(url)
        try { runInterruptible(Dispatchers.IO) { by.newCall(Request.Builder().url(at).header("Authorization", "Bearer $token").delete().build()).execute().close() } } catch (_: IOException) {}
    }
    override suspend fun put(url: String, token: String, length: Long, write: (OutputStream) -> Unit): Pair<Int, JsonObject?> {
        val (to, by) = where(url, 30) // with nothing going: a dead way isn't waited on for long, it's tried again
        val body = object : RequestBody() {
            override fun contentType(): MediaType? = null
            override fun contentLength() = length
            override fun writeTo(sink: BufferedSink) = write(sink.outputStream())
        }
        return try { runInterruptible(Dispatchers.IO) {
            by.newCall(Request.Builder().url(to).header("Authorization", "Bearer $token").put(body).build()).execute().use { it.code to it.body.bytes().json() }
        } } catch (e: IOException) { throw plain(e) }
    }

    override suspend fun <T> read(url: String, token: String?, from: Long, take: (Int, InputStream) -> T): T {
        val r = try { Request.Builder().url(url).apply { if (token != null) header("Authorization", "Bearer $token"); if (from > 0) header("Range", "bytes=$from-") }.build() } catch (_: IllegalArgumentException) { throw RelayError.Protocol("no address for a file") }
        return try { runInterruptible(Dispatchers.IO) { client.newCall(r).execute().use { take(it.code, it.body.byteStream()) } } } catch (e: IOException) { throw plain(e) }
    }

    /** Its sockets go by this network, also where the phone has gone over to mobile because the Wi-Fi has no internet. */
    private class Within(private val network: Network) : SocketFactory() {
        // Not let by a VPN that takes everything: by the way it leaves then
        override fun createSocket() = Socket().apply { try { network.bindSocket(this) } catch (e: IOException) { Log.add("not bound to the local network: ${e.brief}") } }
        override fun createSocket(host: String, port: Int) = createSocket(InetAddress.getByName(host), port)
        override fun createSocket(host: String, port: Int, from: InetAddress, fromPort: Int) = createSocket(host, port)
        override fun createSocket(host: InetAddress, port: Int) = createSocket().apply { connect(java.net.InetSocketAddress(host, port), 4_000) }
        override fun createSocket(host: InetAddress, port: Int, from: InetAddress, fromPort: Int) = createSocket(host, port)
    }
    /** `studio.local`, which the system finds in the network itself from Android 12 on. Only an address that lies in it counts. */
    private fun names(network: Network) = object : Dns {
        override fun lookup(hostname: String) = network.getAllByName(hostname).filter { it is Inet4Address && it.isSiteLocalAddress }.ifEmpty { throw UnknownHostException(hostname) }
    }

    override suspend fun get(url: String): Pair<Int, JsonObject?> = try {
        runInterruptible(Dispatchers.IO) {
            client.newCall(Request.Builder().url(url).header("Cache-Control", "no-store").build()).execute().use { it.code to it.body.bytes().json() }
        }
    } catch (e: IOException) { throw plain(e) }
}

private class OkSocket(client: OkHttpClient, url: String) : RelaySocket {
    private val got = Channel<ByteArray>(Channel.UNLIMITED)
    override val incoming: ReceiveChannel<ByteArray> get() = got
    @Volatile override var closeCode = 0; private set
    private val opened = CompletableDeferred<Unit>()
    override suspend fun ready() = opened.await()

    private val socket = client.newWebSocket(Request.Builder().url(url).build(), object : WebSocketListener() {
        override fun onOpen(webSocket: WebSocket, response: Response) { opened.complete(Unit) }
        override fun onMessage(webSocket: WebSocket, bytes: ByteString) { got.trySend(bytes.toByteArray()) }
        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            closeCode = code
            webSocket.close(1000, null)
            got.close()
        }
        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) { got.close(t); opened.completeExceptionally(t) }
    })

    override val queued get() = socket.queueSize()
    override fun send(data: ByteArray) = socket.send(data.toByteString())
    override fun close() {
        // At once: a dead network would keep a polite goodbye waiting for a minute. The one before it goes out if it still can.
        if (!opened.isCompleted || !socket.close(1001, null)) socket.cancel()
        opened.completeExceptionally(RelayError.Lost())
        got.close()
    }
}
