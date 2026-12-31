package ai.semenov.hegemon

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import org.bouncycastle.crypto.ec.CustomNamedCurves
import org.bouncycastle.math.ec.ECPoint
import org.bouncycastle.util.BigIntegers
import java.math.BigInteger
import java.security.GeneralSecurityException

/**
 * The digits a computer shows for tying a device, "481 052 937": which computer (the relay knows that part), and a secret of six that the relay
 * must not be able to guess. The exchange is CPace on P-256, described in backend/code.go; what comes of it is the link the QR code holds.
 */
class PairCode private constructor(val room: String, private val digits: String) {
    /** One exchange, the device's side. */
    class Exchange(code: PairCode, computer: String, private val own: BigInteger = BigIntegers.createRandomInRange(BigInteger.ONE, curve.n - BigInteger.ONE, Crypto.random)) {
        val share = x(code.point(computer).multiply(own))

        class Keys(val proof: ByteArray, val box: ByteArray)

        fun keys(theirs: ByteArray): Keys {
            val z = x((lift(theirs) ?: throw GeneralSecurityException("not on the curve")).multiply(own))
            val salt = Crypto.sha(context.toByteArray(), share, theirs)
            return Keys(Crypto.hmac(Crypto.hkdf(z, salt, "proof"), "device".toByteArray()), Crypto.hkdf(z, salt, "link"))
        }
    }

    /** The point both sides multiply, made from the digits: hashes with a counter until one is the x of a point. */
    private fun point(computer: String): ECPoint {
        val seed = listOf(context, digits, room, computer).fold(ByteArray(0)) { all, s -> s.toByteArray().let { all + byteArrayOf((it.size shr 8).toByte(), it.size.toByte()) + it } }
        return (0..255).firstNotNullOf { lift(Crypto.sha(seed, byteArrayOf(it.toByte()))) }
    }

    /** The link this code stands for, from the computer that shows it. */
    suspend fun link(net: Net, relay: String = Relay.forCodes): PairLink {
        val (status, said) = net.get(Relay.http(relay) + "/v1/code/$room")
        if (status == 429) throw RelayError.Refused(tr("Too many tries. Wait a minute.", "Слишком много попыток. Подождите минуту."))
        val computer = said?.text("mac")?.takeIf { status == 200 && PairLink.isID(it) } ?: throw wrong()
        val socket = net.connect(Relay.socket(relay, computer))
        try {
            return within(20_000) {
                suspend fun say(what: JsonObject, answer: String): ByteArray {
                    socket.sendText(what)
                    val m = socket.next().json() ?: throw RelayError.Protocol("unexpected reply")
                    m.refusal()?.let { throw it }
                    return m.bytes(answer) ?: throw RelayError.Protocol("unexpected reply")
                }
                val exchange = Exchange(this, computer)
                val keys = exchange.keys(say(buildJsonObject { put("t", "code"); put("room", room); put("share", exchange.share.base64()) }, "share"))
                // Only who knows the digits can have sealed it: this is what tells the computer from somebody in the middle.
                val text = Crypto.open(say(buildJsonObject { put("t", "proof"); put("proof", keys.proof.base64()) }, "box"), keys.box).decodeToString()
                PairLink.of(text)?.takeIf { it.id == computer } ?: throw RelayError.Protocol("unexpected reply")
            }
        } catch (e: Exception) {
            throw if (socket.closeCode == RelaySocket.offline) RelayError.Offline() else net.plain(e)
        } finally { socket.close() }
    }

    companion object {
        private const val context = "hegemon-code-v1"
        private val curve = CustomNamedCurves.getByName("secp256r1")

        /** Null unless it can be a code: the last six are the secret, at least three before it the room. */
        fun of(typed: String): PairCode? {
            val all = typed.filter { !it.isWhitespace() && it != '-' }
            return if (all.length in 9..12 && all.all { it in '0'..'9' }) PairCode(all.dropLast(6), all.takeLast(6)) else null
        }

        /** Only x is sent; the sign of y changes nothing in what the sides get. */
        private fun lift(x: ByteArray): ECPoint? =
            try { if (x.size == 32) curve.curve.decodePoint(byteArrayOf(2) + x) else null } catch (_: IllegalArgumentException) { null }
        private fun x(p: ECPoint): ByteArray = p.normalize().affineXCoord.encoded

        private fun wrong() = RelayError.Refused(tr("That code is wrong or no longer works. Look at the computer, it may show a new one.",
            "Код неверный или уже не работает. Посмотрите на компьютер, там может быть новый."))
    }
}
