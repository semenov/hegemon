package probe
import android.content.Context
import org.bouncycastle.crypto.digests.SHA256Digest
import org.bouncycastle.crypto.ec.CustomNamedCurves
import org.bouncycastle.crypto.generators.HKDFBytesGenerator
import org.bouncycastle.crypto.modes.ChaCha20Poly1305
import org.bouncycastle.crypto.params.*
import org.bouncycastle.math.ec.rfc7748.X25519
import org.json.JSONObject
import java.math.BigInteger
import java.security.MessageDigest
import java.util.zip.Inflater
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.*

fun hex(s: String) = ByteArray(s.length / 2) { s.substring(it * 2, it * 2 + 2).toInt(16).toByte() }
fun ByteArray.hex() = joinToString("") { "%02x".format(it) }
fun sha(vararg b: ByteArray) = MessageDigest.getInstance("SHA-256").run { b.forEach { update(it) }; digest() }
fun dh(k: ByteArray, p: ByteArray) = ByteArray(32).also { X25519.scalarMult(k, 0, p, 0, it, 0) }
fun pub(k: ByteArray) = ByteArray(32).also { X25519.scalarMultBase(k, 0, it, 0) }
fun hkdf(ikm: ByteArray, salt: ByteArray?, info: String) = ByteArray(32).also { HKDFBytesGenerator(SHA256Digest()).run { init(HKDFParameters(ikm, salt, info.toByteArray())); generateBytes(it, 0, 32) } }
fun bc(enc: Boolean, k: ByteArray, nonce: ByteArray, d: ByteArray, from: Int, aad: ByteArray? = null): ByteArray {
  val c = ChaCha20Poly1305(); c.init(enc, AEADParameters(KeyParameter(k), 128, nonce, aad))
  val n = d.size - from; val o = ByteArray(c.getOutputSize(n)); val m = c.processBytes(d, from, n, o, 0); c.doFinal(o, m); return o
}
fun crypto(ctx: Context, say: (String) -> Unit) {
  val v = JSONObject(ctx.assets.open("vectors.json").reader().readText()); fun b(n: String) = hex(v.getString(n))
  val ps = b("phonePriv"); val pe = b("phoneEphPriv"); val mk = b("macKey"); val me = b("macEph"); val id = v.getString("id")
  val t0 = System.nanoTime()
  val ikm = dh(ps, mk) + dh(pe, me) + dh(pe, mk); val salt = sha("hangar-v1".toByteArray(), pub(ps), pub(pe), me)
  val recv = hkdf(ikm, salt, "mac→phone"); val send = hkdf(ikm, salt, "phone→mac")
  say("handshake ms ${(System.nanoTime() - t0) / 1e6}")
  val f = b("frame"); val plain = bc(false, recv, f.copyOf(12), f, 12)
  val inf = Inflater(true); inf.setInput(plain, 1, plain.size - 1); val o = ByteArray(65536); val n = inf.inflate(o)
  say("frame+deflate ${plain[0].toInt() == 1 && String(o, 0, n) == v.getString("text")}")
  say("seal ${(ByteArray(12) + bc(true, send, ByteArray(12), "\u0000hello".toByteArray(), 0)).hex() == v.getString("hello")}")
  val box = b("box"); say("push box ${String(bc(false, hkdf(dh(ps, mk), null, "hegemon-push-v1"), box.copyOf(12), box, 12, id.toByteArray()))}")
  val cv = CustomNamedCurves.getByName("secp256r1").curve; val ctxb = "hegemon-code-v1".toByteArray()
  fun lift(x: ByteArray) = try { cv.decodePoint(byteArrayOf(2) + x) } catch (e: IllegalArgumentException) { null }
  var inp = ByteArray(0); for (s in listOf("hegemon-code-v1", "052937", "481", id)) inp += byteArrayOf(0, s.length.toByte()) + s.toByteArray()
  var i = 0; var g = lift(sha(inp, byteArrayOf(0))); while (g == null) { i++; g = lift(sha(inp, byteArrayOf(i.toByte()))) }
  val a = BigInteger(1, ByteArray(32) { 7 }); fun x(p: org.bouncycastle.math.ec.ECPoint) = p.normalize().affineXCoord.encoded
  val ya = x(g.multiply(a)); val yb = b("macShare"); val z = x(lift(yb)!!.multiply(a)); val s2 = sha(ctxb, ya, yb)
  val proof = Mac.getInstance("HmacSHA256").run { init(SecretKeySpec(hkdf(z, s2, "proof"), "x")); doFinal("device".toByteArray()) }
  say("digits share ${ya.hex() == v.getString("share")} proof ${proof.hex() == v.getString("proof")} link ${hkdf(z, s2, "link").hex() == v.getString("linkKey")}")
  try { java.security.KeyPairGenerator.getInstance("XDH"); say("platform XDH yes") } catch (e: Exception) { say("platform XDH no: $e") }
  val big = ByteArray(8 shl 20)
  repeat(3) { val t = System.nanoTime(); bc(true, send, ByteArray(12), big, 0); say("BC MB/s ${8e9 / (System.nanoTime() - t)}") }
  try {
    repeat(3) { r -> val c = Cipher.getInstance("ChaCha20/Poly1305/NoPadding"); c.init(Cipher.DECRYPT_MODE, SecretKeySpec(recv, "ChaCha20"), IvParameterSpec(f.copyOf(12)))
      if (r == 0) say("platform ChaCha same ${c.doFinal(f, 12, f.size - 12).contentEquals(plain)} by ${c.provider.name}")
      val e = Cipher.getInstance("ChaCha20/Poly1305/NoPadding"); e.init(Cipher.ENCRYPT_MODE, SecretKeySpec(send, "ChaCha20"), IvParameterSpec(ByteArray(12) { r.toByte() }))
      val t = System.nanoTime(); e.doFinal(big); say("platform MB/s ${8e9 / (System.nanoTime() - t)}") }
  } catch (e: Exception) { say("platform ChaCha no: $e") }
}
