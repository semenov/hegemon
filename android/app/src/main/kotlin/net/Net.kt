package ai.semenov.hegemon

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.channels.ReceiveChannel
import kotlinx.coroutines.runInterruptible
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonObject
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString
import java.io.IOException
import java.security.GeneralSecurityException
import java.util.concurrent.TimeUnit

/** The WebSocket under a connection; the tests put a pretend computer behind it. */
interface RelaySocket {
    /** Queues a message, also before it's open. False: it's closed. */
    fun send(data: ByteArray): Boolean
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
    /** Status and the body, if it's a JSON object. */
    suspend fun get(url: String): Pair<Int, JsonObject?>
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

class OkNet(private val isOnline: () -> Boolean) : Net {
    private val client = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .minWebSocketMessageToCompress(Long.MAX_VALUE) // what's encrypted doesn't get smaller
        .build()
    override val online get() = isOnline()

    override fun connect(url: String): RelaySocket = OkSocket(client, url)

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

    private val socket = client.newWebSocket(Request.Builder().url(url).build(), object : WebSocketListener() {
        override fun onMessage(webSocket: WebSocket, bytes: ByteString) { got.trySend(bytes.toByteArray()) }
        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            closeCode = code
            webSocket.close(1000, null)
            got.close()
        }
        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) { got.close(t) }
    })

    override fun send(data: ByteArray) = socket.send(data.toByteString())
    override fun close() {
        // At once: a dead network would keep a polite goodbye waiting for a minute. The one before it goes out if it still can.
        if (!socket.close(1001, null)) socket.cancel()
        got.close()
    }
}
