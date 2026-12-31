package ai.semenov.hegemon

import java.io.ByteArrayOutputStream
import java.io.InputStream
import java.io.OutputStream
import java.nio.ByteBuffer
import java.security.GeneralSecurityException
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64
import java.util.zip.DataFormatException
import java.util.zip.Inflater
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.IvParameterSpec
import javax.crypto.spec.SecretKeySpec
import org.bouncycastle.crypto.digests.SHA256Digest
import org.bouncycastle.crypto.generators.HKDFBytesGenerator
import org.bouncycastle.crypto.modes.ChaCha20Poly1305
import org.bouncycastle.crypto.InvalidCipherTextException
import org.bouncycastle.crypto.params.AEADParameters
import org.bouncycastle.crypto.params.HKDFParameters
import org.bouncycastle.crypto.params.KeyParameter
import org.bouncycastle.math.ec.rfc7748.X25519

/**
 * What the protocol's encryption is made of, and what both sides work out for themselves (docs/protocol.md, The handshake). protocol/crypto.json
 * holds it together with the server's and the iPhone's (CryptoTest). The words "hangar" and "phone→mac" are in the keys: they never change.
 */
object Crypto {
    val random = SecureRandom()
    fun bytes(n: Int) = ByteArray(n).also(random::nextBytes)

    fun sha(vararg parts: ByteArray): ByteArray = MessageDigest.getInstance("SHA-256").run { parts.forEach(::update); digest() }
    fun hmac(key: ByteArray, data: ByteArray): ByteArray = Mac.getInstance("HmacSHA256").run { init(SecretKeySpec(key, "HmacSHA256")); doFinal(data) }
    fun hkdf(material: ByteArray, salt: ByteArray?, info: String) = ByteArray(32).also {
        HKDFBytesGenerator(SHA256Digest()).run { init(HKDFParameters(material, salt, info.toByteArray())); generateBytes(it, 0, it.size) }
    }

    fun publicKey(own: ByteArray) = ByteArray(32).also { X25519.scalarMultBase(own, 0, it, 0) }
    fun agree(own: ByteArray, theirs: ByteArray): ByteArray {
        if (own.size != 32 || theirs.size != 32) throw GeneralSecurityException("a key isn't 32 bytes")
        // All zeros comes of a key made up to give that whoever holds the other one
        return ByteArray(32).also { if (!X25519.calculateAgreement(own, 0, theirs, 0, it, 0)) throw GeneralSecurityException("a bad key") }
    }

    // ChaCha20-Poly1305: nonce ‖ ciphertext ‖ tag

    private const val nonceSize = 12 // and a tag of 16
    /** Android's own and Java's (the tests) go by different names. */
    private val chacha by lazy { listOf("ChaCha20/Poly1305/NoPadding", "ChaCha20-Poly1305").first { runCatching { Cipher.getInstance(it) }.isSuccess } }

    fun seal(plain: ByteArray, key: ByteArray, nonce: ByteArray = bytes(nonceSize), about: ByteArray? = null): ByteArray {
        val c = Cipher.getInstance(chacha).apply { init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "ChaCha20"), IvParameterSpec(nonce)); about?.let(::updateAAD) }
        val out = nonce.copyOf(nonceSize + c.getOutputSize(plain.size))
        val n = c.doFinal(plain, 0, plain.size, out, nonceSize)
        return if (nonceSize + n == out.size) out else out.copyOf(nonceSize + n)
    }

    /** The same for a file of any size, piece by piece: Android's own holds all of it in memory till the end. */
    fun seal(from: InputStream, to: OutputStream, key: ByteArray) {
        val nonce = bytes(nonceSize); to.write(nonce)
        val c = ChaCha20Poly1305().apply { init(true, AEADParameters(KeyParameter(key), 128, nonce)) }
        val part = ByteArray(64 shl 10); val out = ByteArray(part.size + 128)
        while (true) { val n = from.read(part); if (n < 0) break; to.write(out, 0, c.processBytes(part, 0, n, out, 0)) }
        to.write(out, 0, c.doFinal(out, 0))
    }
    const val sealing = nonceSize + 16

    /** Opens such a file. What it wrote isn't to be used if it throws: whose it is turns out at the end. */
    fun open(from: InputStream, to: OutputStream, key: ByteArray) {
        val nonce = ByteArray(nonceSize); var got = 0
        while (got < nonceSize) { val n = from.read(nonce, got, nonceSize - got); if (n < 0) throw GeneralSecurityException("too short"); got += n }
        val c = ChaCha20Poly1305().apply { init(false, AEADParameters(KeyParameter(key), 128, nonce)) }
        val part = ByteArray(64 shl 10); val out = ByteArray(c.getUpdateOutputSize(part.size) + 64)
        while (true) { val n = from.read(part); if (n < 0) break; to.write(out, 0, c.processBytes(part, 0, n, out, 0)) }
        try { to.write(out, 0, c.doFinal(out, 0)) } catch (_: InvalidCipherTextException) { throw GeneralSecurityException("not sealed with this key") }
    }

    /** Throws if anybody touched it, or the key is another. */
    fun open(box: ByteArray, key: ByteArray, about: ByteArray? = null): ByteArray {
        if (box.size < nonceSize + 16) throw GeneralSecurityException("too short")
        return Cipher.getInstance(chacha).run {
            init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "ChaCha20"), IvParameterSpec(box, 0, nonceSize)); about?.let(::updateAAD)
            doFinal(box, nonceSize, box.size - nonceSize)
        }
    }

    // The handshake

    class Keys(val send: ByteArray, val receive: ByteArray)

    /** What a device says directly, to show that it knows whom it wants without saying the ID aloud: the relay finds a computer by it. */
    fun to(computer: String, eph: ByteArray) = sha("hegemon-direct-v1".toByteArray(), computer.toByteArray(), eph).copyOf(16)

    fun keys(own: ByteArray, eph: ByteArray, computer: ByteArray, computerEph: ByteArray): Keys {
        val material = agree(own, computer) + agree(eph, computerEph) + agree(eph, computer)
        val salt = sha("hangar-v1".toByteArray(), publicKey(own), publicKey(eph), computerEph)
        return Keys(hkdf(material, salt, "phone→mac"), hkdf(material, salt, "mac→phone"))
    }

    /** Who is being tied knows the secret of the link. */
    fun proof(secret: ByteArray, key: ByteArray, eph: ByteArray) = hmac(secret, "hangar-pair-v1".toByteArray() + key + eph)

    // Messages

    /** A message's number, as the nonce: one for each direction, from 0. */
    fun nonce(number: Long): ByteArray = ByteBuffer.allocate(nonceSize).putInt(0).putLong(number).array()
    fun number(box: ByteArray) = ByteBuffer.wrap(box, 4, 8).long

    /** On a connection that agreed to "deflate" a message begins with a byte: 0, the rest is as it is; 1, it's raw DEFLATE. */
    fun unpack(plain: ByteArray): ByteArray = when (plain.firstOrNull()?.toInt()) {
        0 -> plain.copyOfRange(1, plain.size)
        1 -> inflate(plain)
        else -> throw GeneralSecurityException("unknown message encoding")
    }

    private fun inflate(plain: ByteArray): ByteArray {
        val inflater = Inflater(true)
        try {
            inflater.setInput(plain, 1, plain.size - 1)
            val out = ByteArrayOutputStream(plain.size * 4)
            val part = ByteArray(16 shl 10)
            while (!inflater.finished()) {
                val n = inflater.inflate(part)
                if (n == 0 && (inflater.needsInput() || inflater.needsDictionary())) break // cut off, or its end isn't marked
                out.write(part, 0, n)
                if (out.size() > 64 shl 20) throw GeneralSecurityException("too much in one message")
            }
            return out.toByteArray()
        } catch (e: DataFormatException) { throw GeneralSecurityException("not deflate", e) } finally { inflater.end() }
    }

    // Notifications: the same key at both ends, so what opens them needs no connection

    fun pushKey(own: ByteArray, computer: ByteArray) = hkdf(agree(own, computer), null, "hegemon-push-v1")
    fun openPush(box: String, computerID: String, key: ByteArray) = open(box.base64(), key, computerID.toByteArray()).decodeToString()
}

fun ByteArray.base64(): String = Base64.getEncoder().encodeToString(this)
/** Throws IllegalArgumentException if it isn't that. */
fun String.base64(): ByteArray = Base64.getDecoder().decode(this)
fun String.base64URL(): ByteArray? = try { Base64.getUrlDecoder().decode(trimEnd('=')) } catch (_: IllegalArgumentException) { null }
