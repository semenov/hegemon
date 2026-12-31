package ai.semenov.hegemon

import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Test
import java.nio.file.Files
import java.nio.file.attribute.PosixFilePermissions

/** The keys on a computer: files that only this user can read, whatever was there before. */
class FileKeysTest {
    @Test fun kept() {
        val dir = Files.createTempDirectory("keys").toFile(); val at = dir.resolve("keys")
        fun mode(f: java.io.File) = PosixFilePermissions.toString(Files.getPosixFilePermissions(f.toPath()))
        try {
            val id = "0123456789abcdef0123456789abcdef"; val keys = FileKeys(at)
            assertNull(keys.get(id))
            at.mkdirs(); Files.setPosixFilePermissions(at.toPath(), PosixFilePermissions.fromString("rwxr-xr-x"))
            keys.set(id, ByteArray(32) { 1 })
            assertEquals("rwx------", mode(at)); assertEquals("rw-------", mode(at.resolve(id)))
            keys.set(id, ByteArray(32) { 2 })
            assertArrayEquals(ByteArray(32) { 2 }, FileKeys(at).get(id))
            assertEquals(listOf(id), at.list()!!.toList())
            at.resolve(id).writeBytes(ByteArray(5)); assertNull(keys.get(id)) // half a key is none
            keys.delete(id); assertEquals(0, at.list()!!.size)
            assertThrows(IllegalArgumentException::class.java) { keys.get("../x") }
        } finally { dir.deleteRecursively() }
    }
}
