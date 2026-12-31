package ai.semenov.hegemon

import java.io.File
import java.io.FileOutputStream
import java.io.IOException

/** This device's private X25519 keys, one for each computer. */
interface Keys {
    /** Null: there's none, or none that can be read ever again. Throws if it can't be had just now. */
    fun get(computer: String): ByteArray?
    fun set(computer: String, key: ByteArray)
    fun delete(computer: String)
}

/** Whole or not at all: the process may be ended at any moment, the phone switched off. */
fun File.writeAside(bytes: ByteArray) {
    parentFile?.mkdirs()
    val aside = File(parentFile, "$name.new")
    FileOutputStream(aside).use { it.write(bytes); it.fd.sync() }
    if (!aside.renameTo(this)) throw IOException("couldn't write $name")
}
