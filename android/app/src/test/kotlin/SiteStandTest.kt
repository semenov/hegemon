package ai.semenov.hegemon

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket

/** A site shown by a computer's own browser: the pipe stands at its port. */
class SiteStandTest {
    private val loop = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))
    private fun free() = ServerSocket(0, 1, loop).use { it.localPort }
    private fun ask(port: Int, host: String = "localhost:$port") = Socket(loop, port).use { c ->
        c.soTimeout = 5_000; c.getOutputStream().run { write("GET /a HTTP/1.1\r\nHost: $host\r\n\r\n".toByteArray()); flush() }
        try { c.getInputStream().readBytes().decodeToString() } catch (_: java.net.SocketException) { "" }
    }
    private fun test(lets: (Socket) -> Boolean = { true }, does: suspend (SitePipe, SitePipe.Standing, api: Int) -> Unit) = runBlocking(Dispatchers.IO) {
        val far = Pretend(); val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
        val api = free(); val ports = java.util.concurrent.ConcurrentHashMap<Int, Int>()
        far.answer = { w, m ->
            val n = m.int("tun"); m.obj("open")?.int("port")?.let { ports[n!!] = it }
            if (n == null) 200 to "1" else {
                if (m["d"] != null) {
                    if (ports[n] == 4) w.say("""{"t":"tun","tun":$n,"end":true,"why":"stopped"}""")
                    else { w.say("""{"t":"tun","tun":$n,"d":"${"HTTP/1.1 200 OK\r\n\r\n${ports[n]} http://localhost:$api/x ${m.bytes("d")!!.decodeToString()}".toByteArray().base64()}"}"""); w.say("""{"t":"tun","tun":$n,"end":true}""") }
                }
                null
            }
        }
        val conn = RelayConnection(far.paired, pocket, far, clock = { System.nanoTime() / 1_000_000 }, dispatcher = Dispatchers.Default.limitedParallelism(1))
        val p = SitePipe(conn, SitePipe.Source.Port("chat")) { _, _ -> }
        try { does(p, SitePipe.Standing(lets, { it == api }) { "why: $it <b>" }, api) } finally { p.close() }
    }

    @Test fun itsOwnPort() = test { p, how, api ->
        val port = free(); assertEquals(port, p.stand(port, how)); assertEquals(port, p.stand(port, how))
        val said = ask(port)
        assertTrue(said, said.contains("$port http://localhost:$api") && said.contains("GET /a HTTP/1.1\r\nHost: localhost:$port\r\n\r\n"))
        // The page spoke of the project's other port: by now somebody is there
        assertTrue(ask(api).contains("$api http"))
        // Another site whose name leads here
        assertTrue(ask(port, "evil.example:$port").startsWith("HTTP/1.1 403"))
    }
    @Test fun takenHere() = test { p, how, _ ->
        ServerSocket(0, 1, loop).use { other -> val got = p.stand(other.localPort, how); assertNotEquals(other.localPort, got); assertTrue(ask(got).contains("${other.localPort} http")) }
    }
    @Test fun whyThereIsNoPage() = test { p, how, _ -> val said = ask(p.stand(4, how)); assertTrue(said, said.startsWith("HTTP/1.1 502") && said.contains("why: stopped &lt;b>")) }
    @Test fun strangers() = test({ false }) { p, how, _ -> assertEquals("", ask(p.stand(free(), how))) }
    @Test fun anotherPortInTheAddress() {
        assertEquals("http://localhost:41000/a?b", SiteLink.at("http://localhost:5173/a?b", 41000))
        assertEquals("https://localhost:41000/x", SiteLink.at("https://localhost/x", 41000)); assertEquals("http://localhost:7", SiteLink.at("http://localhost", 7))
    }
}
