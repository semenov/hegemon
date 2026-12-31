package ai.semenov.hegemon

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.ByteArrayOutputStream
import java.io.InputStream
import java.net.Socket
import java.util.Collections
import java.util.zip.Deflater
import kotlinx.coroutines.delay

class SiteTest {
    @Test fun addresses() {
        assertEquals("http://localhost:5173/a?b#c", SiteLink.of("http://anna:x@127.0.0.1:5173/a?b#c"))
        assertEquals("https://localhost:8443", SiteLink.of("HTTPS://[::1]:8443"))
        for (no in listOf("http://localhost.evil.com", "http://localhost@evil.com/", "ftp://localhost", "http://evil.com/#@localhost")) assertNull(no, SiteLink.of(no))
        assertEquals(5173, SiteLink.port("http://localhost:5173/a:80")); assertEquals(80, SiteLink.port("http://localhost/a:81")); assertEquals(443, SiteLink.port("https://localhost/"))
        assertTrue(SiteLink.isPage("docs/a.HTML?x#y")); assertTrue(!SiteLink.isPage("notes/a.md"))
        assertEquals("http://localhost/docs/a%20b%3Fc%23.html#two", SiteLink.page("docs/a b?c#.html", "docs/x.html#two"))
        assertEquals("text", withoutFront("---\na: 1\n---\ntext"))
    }

    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    private val refused = Collections.synchronizedList(ArrayList<Pair<Int, String>>())
    private val heard = Collections.synchronizedMap(HashMap<Int, ByteArrayOutputStream>())
    private val opened = Collections.synchronizedList(ArrayList<Int>())
    private val wire get() = far.wires.last()
    /** One after another: each is sealed with the next number. */
    private fun says(s: String) = synchronized(this) { wire.say(s) }
    private fun got(n: Int, b: ByteArray) = says("""{"t":"tun","tun":$n,"d":"${b.base64()}"}""")

    /** Real sockets, and a computer that `hears` what a stream was sent. */
    private fun test(hears: (Int, ByteArray) -> Unit, body: suspend (SitePipe, Int) -> Unit) = runBlocking {
        far.answer = { w, m ->
            val n = m.int("tun")
            if (n != null) { m.obj("open")?.let { opened += it.int("port") ?: 0 }; m.bytes("d")?.let { b -> heard.getOrPut(n) { ByteArrayOutputStream() }.write(b); says("""{"t":"tun","tun":$n,"got":${b.size}}"""); hears(n, b) }; null } else 200 to "1"
        }
        val conn = RelayConnection(far.paired, pocket, far, clock = { System.nanoTime() / 1_000_000 }, dispatcher = Dispatchers.Default.limitedParallelism(1))
        val p = SitePipe(conn, SitePipe.Source.Port("chat")) { port, why -> refused += port to why }
        try { withTimeout(20_000) { withContext(Dispatchers.IO) { body(p, p.open()) } } } finally { p.close() }
    }
    private fun SitePipe.pass() = "Proxy-Authorization: Basic " + "$user:$password".toByteArray().base64() + "\r\n"
    private fun Socket.say(s: String) { soTimeout = 5_000; getOutputStream().write(s.toByteArray()); getOutputStream().flush() }
    private fun InputStream.take(n: Int): String { val b = ByteArray(n); var at = 0; while (at < n) { val m = read(b, at, n - at); if (m < 0) break; at += m }; return String(b, 0, at) }
    private fun ok(s: String) = "HTTP/1.1 200 OK\r\nContent-Length: ${s.length}\r\n\r\n$s"
    private suspend fun until(what: () -> Boolean) { while (!what()) delay(5) }

    @Test fun onlyWithThePassword() = test({ _, _ -> }) { p, port ->
        Socket("127.0.0.1", port).use { c ->
            c.say("GET http://localhost:5173/ HTTP/1.1\r\n\r\n")
            val said = c.getInputStream().take(300.coerceAtMost(("HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"${p.realm}\"\r\nContent-Length: 0\r\n\r\n").length))
            assertTrue(said, said.startsWith("HTTP/1.1 407") && p.realm in said)
        }
        Socket("127.0.0.1", port).use { c -> c.say("GET / HTTP/1.1\r\nHost: localhost\r\n${p.pass()}\r\n"); assertTrue(c.getInputStream().take(12).endsWith("403")) } // as a site
        Socket("127.0.0.1", port).use { c -> c.say("GET http://192.168.1.1/ HTTP/1.1\r\n${p.pass()}\r\n"); assertTrue(c.getInputStream().take(12).endsWith("403")) }
        assertTrue(opened.isEmpty())
    }

    /** Requests on one socket: two of one port in one stream, another port in its own; ours aren't told to the site. */
    @Test fun requests() = test({ n, b -> if (b.decodeToString().endsWith("\r\n\r\n")) got(n, ok("n$n").toByteArray()) }) { p, port ->
        Socket("127.0.0.1", port).use { c ->
            for ((of, n) in listOf(5173 to 1, 5173 to 1, 8000 to 2)) {
                c.say("GET http://localhost:$of/a?b=c HTTP/1.1\r\nHost: localhost:$of\r\nProxy-Connection: keep-alive\r\n${p.pass()}\r\n")
                assertEquals(ok("n$n"), c.getInputStream().take(ok("n$n").length))
            }
        }
        assertEquals(listOf(5173, 8000), opened)
        assertEquals("GET /a?b=c HTTP/1.1\r\nHost: localhost:5173\r\n\r\n".repeat(2), heard[1].toString())
    }

    /** More than fits on the way, both ways, and packed. */
    @Test fun much() {
        val big = ByteArray(1_000_000) { (it * 31 % 251).toByte() }
        test({ _, _ -> }) { p, port -> Socket("127.0.0.1", port).use { c ->
            c.say("CONNECT localhost:5173 HTTP/1.1\r\n${p.pass()}\r\n"); assertTrue(c.getInputStream().take("HTTP/1.1 200 OK\r\n\r\n".length).contains("200"))
            c.getOutputStream().write(big); c.getOutputStream().flush()
            until { heard[1]?.size() == big.size }; assertArrayEquals(big, heard[1]!!.toByteArray())
            for (at in big.indices step 32_768) { val part = big.copyOfRange(at, minOf(big.size, at + 32_768)); val d = Deflater(6, true); d.setInput(part); d.finish(); val o = ByteArray(80_000); says("""{"t":"tun","tun":1,"z":"${o.copyOf(d.deflate(o)).base64()}"}""") }
            says("""{"t":"tun","tun":1,"end":true}""")
            assertArrayEquals(big, c.getInputStream().readBytes())
            assertTrue("acknowledged on the way", far.asked.sumOf { it.int("got") ?: 0 } >= big.size / 2) // the last ones needn't be, once it has ended
        } }
        assertTrue(refused.isEmpty())
    }

    @Test fun saysWhyNot() = test({ n, _ -> says("""{"t":"tun","tun":$n,"end":true,"why":"stopped"}""") }) { p, port ->
        Socket("127.0.0.1", port).use { c -> c.say("GET http://localhost:5173/ HTTP/1.1\r\n${p.pass()}\r\n"); assertEquals(-1, c.getInputStream().read()) }
        assertEquals(listOf(5173 to "stopped"), refused)
        far.answer = { w, _ -> w.breaks(); null }
        Socket("127.0.0.1", port).use { c -> c.say("GET http://localhost:5174/ HTTP/1.1\r\n${p.pass()}\r\n"); assertEquals(-1, c.getInputStream().read()) }
        assertEquals(5174 to "lost", refused.last())
    }
}
