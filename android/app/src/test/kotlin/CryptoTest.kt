package ai.semenov.hegemon

import kotlinx.serialization.json.JsonObject
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.File
import java.math.BigInteger
import java.security.GeneralSecurityException

fun example(name: String): JsonObject = File(System.getProperty("protocol"), "$name.json").readBytes().json()!!
fun JsonObject.hex(key: String) = text(key)!!.hex()
fun String.hex() = chunked(2).map { it.toInt(16).toByte() }.toByteArray()

/** protocol/crypto.json: the numbers that the server's and the iPhone's tests hold too. */
class CryptoTest {
    private val all = example("crypto")
    private val h = all.obj("handshake")!!

    @Test fun handshakeAndMessages() {
        val own = h.hex("device_private"); val eph = h.hex("device_eph_private")
        assertArrayEquals(h.hex("device_key"), Crypto.publicKey(own))
        assertArrayEquals(h.hex("device_eph"), Crypto.publicKey(eph))
        assertArrayEquals(h.hex("pair_proof"), Crypto.proof(h.hex("pair_secret"), h.hex("device_key"), h.hex("device_eph")))
        val keys = Crypto.keys(own, eph, h.hex("computer_key"), h.hex("computer_eph"))
        val messages = all.list("messages")!!.map { it as JsonObject }
        assertEquals(3, messages.size)
        for (m in messages) {
            val ours = m.text("from") == "device"
            val key = if (ours) keys.send else keys.receive
            val sealed = m.hex("sealed")
            if (ours) assertArrayEquals(sealed, Crypto.seal(m.hex("plain"), key, Crypto.nonce(m.long("number")!!)))
            assertEquals(m.long("number"), Crypto.number(sealed))
            assertArrayEquals(m.hex("plain"), Crypto.open(sealed, key))
            assertEquals(m.text("text"), Crypto.unpack(Crypto.open(sealed, key)).decodeToString())
            assertThrows(GeneralSecurityException::class.java) { Crypto.open(sealed.also { it[20] = (it[20] + 1).toByte() }, key) }
        }
    }

    @Test fun notification() {
        val n = all.obj("notification")!!
        val key = Crypto.pushKey(h.hex("device_private"), h.hex("computer_key"))
        assertArrayEquals(n.hex("key"), key)
        assertEquals(n.text("text"), Crypto.openPush(n.text("box")!!, n.text("computer_id")!!, key))
        assertThrows(GeneralSecurityException::class.java) { Crypto.openPush(n.text("box")!!, n.text("computer_id")!!.reversed(), key) }
    }

    @Test fun digits() {
        val d = all.obj("digits")!!
        val x = PairCode.Exchange(PairCode.of(d.text("typed")!!)!!, d.text("computer_id")!!, BigInteger(1, d.hex("device_private")))
        assertArrayEquals(d.hex("device_share"), x.share)
        val keys = x.keys(d.hex("computer_share"))
        assertArrayEquals(d.hex("device_proof"), keys.proof)
        assertArrayEquals(d.hex("link_key"), keys.box)
        assertThrows(GeneralSecurityException::class.java) { x.keys(ByteArray(32) { -1 }) }
        for (s in listOf("", "48105293", "481 052 93x", "1234567890123")) assertNull(s, PairCode.of(s))
        assertEquals("4810", PairCode.of("4810-052-937")!!.room)
    }

    @Test fun aKeyOfZerosIsRefused() { assertThrows(GeneralSecurityException::class.java) { Crypto.agree(ByteArray(32) { 3 }, ByteArray(32)) } }
}

class PairLinkTest {
    private val id = "0123456789abcdef0123456789abcdef"
    private val key = "A".repeat(42) + "E"
    private fun query(relay: String = "wss%3A%2F%2Flunokod.semenov.ai", mac: String = id, k: String = key, secret: String = "BQUFBQUFBQUFBQUFBQUFBQ") = "relay=$relay&mac=$mac&key=$k&secret=$secret&name=Anna%27s+Mac"

    @Test fun links() {
        val l = PairLink.of("hegemon://pair?" + query())!!
        assertEquals("Anna's Mac", l.name)
        assertEquals(16, l.secretBytes.size)
        assertEquals(false, l.elsewhere)
        assertEquals(l, PairLink.of(" https://lunokod.semenov.ai/pair#${query()}\n"))
        assertEquals(l, PairLink.of("https://hegemon.semenov.ai/pair#${query("wss%3A%2F%2Fhegemon.semenov.ai")}")) // the address before
        assertEquals("other.example", PairLink.of("hegemon://pair?" + query("wss://other.example"))!!.also { assertEquals(true, it.elsewhere) }.host)
        for (bad in listOf(query(mac = "0123"), query(mac = id.uppercase()), query(k = "AAAA"), query(secret = ""), query("ws://other.example"), query("https://lunokod.semenov.ai"),
            query("wss://a@lunokod.semenov.ai"), query("wss://lunokod.semenov.ai/x"), query("wss://lunokod.semenov.ai?x"), "")) assertNull(bad, PairLink.of("hegemon://pair?$bad"))
        for (bad in listOf("https://lunokod.semenov.ai/other#" + query(), "hegemon://open?" + query(), "481052937", "what is it", "hegemon://pair?a=%zz&" + query())) assertNull(bad, PairLink.of(bad))
    }

    @Test fun aKnownComputerWithAnotherKeyOrServer() {
        val l = PairLink.of("hegemon://pair?" + query())!!
        assertEquals(listOf(false, false, true, true), listOf(null, l.computer.copy(name = "x"), l.computer.copy(key = "x"), l.computer.copy(relay = "wss://x")).map(l::differs))
    }
}

class QRTest {
    /** Drawn by ZXing itself, darker than white and with a little noise, as from a camera. */
    @Test fun reads() {
        val text = "https://lunokod.semenov.ai/pair#relay=wss%3A%2F%2Flunokod.semenov.ai&mac=0123456789abcdef0123456789abcdef&key=" + "A".repeat(43) + "&secret=BQUFBQUFBQUFBQUFBQUFBQ&name=studio"
        val code = com.google.zxing.qrcode.QRCodeWriter().encode(text, com.google.zxing.BarcodeFormat.QR_CODE, 400, 400)
        val (w, h) = 640 to 480
        val noise = java.util.Random(1)
        fun frame(shown: Boolean) = ByteArray(w * h) { i -> val (x, y) = i % w - 120 to i / w - 40; ((if (shown && x in 0..399 && y in 0..399 && code[x, y]) 50 else 190) + noise.nextInt(30)).toByte() }
        fun read(b: ByteArray) = QRReader().read(com.google.zxing.PlanarYUVLuminanceSource(b, w, h, 0, 0, w, h, false))
        assertEquals(text, read(frame(true)))
        assertNull(read(frame(false)))
    }
}
