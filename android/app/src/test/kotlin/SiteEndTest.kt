package ai.semenov.hegemon

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull
import org.junit.Assert.assertEquals
import org.junit.Test
import java.net.Socket
import java.util.concurrent.ConcurrentHashMap

/** What a page sent right before it closed its socket reaches the site: `end` mustn't overtake what waits in the outbox. */
class SiteEndTest {
    @Test fun lastWords() = runBlocking(Dispatchers.IO) {
        val far = Pretend(); val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
        val heard = ConcurrentHashMap<Int, Int>(); val ended = ConcurrentHashMap.newKeySet<Int>()
        far.answer = { _, m ->
            val n = m.int("tun")
            if (n != null) { m.bytes("d")?.let { heard.merge(n, it.size, Int::plus) }; if (m.yes("end")) ended += n; null } else 200 to "1"
        }
        val conn = RelayConnection(far.paired, pocket, far, clock = { System.nanoTime() / 1_000_000 }, dispatcher = Dispatchers.Default.limitedParallelism(1))
        val p = SitePipe(conn, SitePipe.Source.Port("chat")) { _, _ -> }
        try {
            val port = p.open(); val words = ByteArray(100_000) { 7 }; val times = 20
            repeat(times) {
                Socket("127.0.0.1", port).use { c ->
                    c.soTimeout = 5_000
                    c.getOutputStream().write("CONNECT localhost:5173 HTTP/1.1\r\nProxy-Authorization: Basic ${"${p.user}:${p.password}".toByteArray().base64()}\r\n\r\n".toByteArray())
                    val ok = "HTTP/1.1 200 OK\r\n\r\n".length; var n = 0
                    while (n < ok) { val m = c.getInputStream().read(ByteArray(ok - n)); if (m < 0) break; n += m }
                    c.getOutputStream().write(words); c.getOutputStream().flush()
                }
            }
            withTimeoutOrNull(10_000) { while (ended.size < times) delay(5) }
            assertEquals(List(times) { words.size }, (1..times).map { heard[it] ?: 0 })
        } finally { p.close() }
    }
}
