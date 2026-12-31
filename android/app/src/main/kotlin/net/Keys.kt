package ai.semenov.hegemon

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyPermanentlyInvalidatedException
import android.security.keystore.KeyProperties
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.KeyStore
import javax.crypto.AEADBadTagException
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/** This device's private X25519 keys, one for each computer. */
interface Keys {
    /** Null: there's none, or none that can be read ever again. Throws if it can't be had just now. */
    fun get(computer: String): ByteArray?
    fun set(computer: String, key: ByteArray)
    fun delete(computer: String)
}

/**
 * Each in a file, encrypted by a key that never leaves Android's Keystore (it makes no X25519 keys below Android 13). In `noBackupFilesDir`: neither
 * Google's backup nor moving to a new phone takes them, there they couldn't be read anyway. A new phone is tied anew.
 */
class SealedKeys(private val dir: File) : Keys {
    private fun file(computer: String) = File(dir, computer)

    private fun store() = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

    private fun fresh(): SecretKey = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").run {
        init(KeyGenParameterSpec.Builder(name, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256).build())
        generateKey()
    }

    override fun get(computer: String): ByteArray? {
        val sealed = file(computer).takeIf { it.exists() }?.readBytes() ?: return null
        try {
            val key = store().getKey(name, null) as SecretKey? ?: return null.also { Log.add("the Keystore has lost our key") }
            return Cipher.getInstance(cipher).run {
                init(Cipher.DECRYPT_MODE, key, GCMParameterSpec(128, sealed, 0, 12))
                updateAAD(computer.toByteArray())
                doFinal(sealed, 12, sealed.size - 12)
            }
        } catch (e: AEADBadTagException) { Log.add("this device's key can't be opened: ${e.brief}"); return null
        } catch (e: KeyPermanentlyInvalidatedException) { Log.add("this device's key can't be opened: ${e.brief}"); return null }
    }

    @Synchronized override fun set(computer: String, key: ByteArray) {
        val own = store().getKey(name, null) as SecretKey? ?: fresh()
        val sealed = Cipher.getInstance(cipher).run { init(Cipher.ENCRYPT_MODE, own); updateAAD(computer.toByteArray()); iv + doFinal(key) }
        file(computer).writeAside(sealed)
        if (!get(computer).contentEquals(key)) throw GeneralSecurityException("the Keystore gives back something else")
    }

    override fun delete(computer: String) { file(computer).delete() }

    private companion object {
        const val name = "computers"
        const val cipher = "AES/GCM/NoPadding"
    }
}

/** Whole or not at all: the process may be ended at any moment, the phone switched off. */
fun File.writeAside(bytes: ByteArray) {
    parentFile?.mkdirs()
    val aside = File(parentFile, "$name.new")
    FileOutputStream(aside).use { it.write(bytes); it.fd.sync() }
    if (!aside.renameTo(this)) throw IOException("couldn't write $name")
}
