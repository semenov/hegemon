package ai.semenov.hegemon

import org.bouncycastle.crypto.params.Ed25519PrivateKeyParameters
import org.bouncycastle.crypto.signers.Ed25519Signer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.nio.file.Files
import java.util.Base64

/** What the window asks of a newer one before it puts it in place. */
class ThisInstallerTest {
    private fun text(b: ByteArray) = Base64.getEncoder().encodeToString(b)
    private fun sign(k: Ed25519PrivateKeyParameters, list: ByteArray) = text(Ed25519Signer().run { init(true, k); update(list, 0, list.size); generateSignature() })

    @Test fun onlyOurs() {
        val ours = Ed25519PrivateKeyParameters(ByteArray(32) { 1 }, 0); val theirs = Ed25519PrivateKeyParameters(ByteArray(32) { 2 }, 0); val list = "lunokod-linux-x64 0.1.1 ab 5\n".toByteArray()
        val i = ThisInstaller(null, text(ours.generatePublicKey().encoded)) {}
        assertTrue(i.trusts(list, sign(ours, list) + "\n"))
        assertFalse(i.trusts(list, sign(theirs, list))); assertFalse(i.trusts("$list ".toByteArray(), sign(ours, list)))
        for (junk in listOf("", "not base64!", text(ByteArray(3)))) assertFalse(junk, i.trusts(list, junk))
        assertFalse("another key", ThisInstaller(null, BuildConfig.RELEASE_KEY) {}.trusts(list, sign(ours, list)))
        assertEquals(32, Base64.getDecoder().decode(BuildConfig.RELEASE_KEY).size)
    }

    /** package/renew has put the one before back: that's said, once. */
    @Test fun saysThatItIsBack() {
        val root = Files.createTempDirectory("lunokod").toFile()
        try {
            val home = root.resolve("0.1.0").apply { mkdirs() }; root.resolve("bad").writeText("0.1.1\n")
            assertNull("not in its place", ThisInstaller(home) {}.trouble())
            Files.createSymbolicLink(root.resolve("current").toPath(), java.nio.file.Path.of("0.1.0"))
            val i = ThisInstaller(home) {}; assertTrue(i.trouble()!!.contains("0.1.1")); assertNull(i.trouble())
        } finally { root.deleteRecursively() }
    }
}
