package ai.semenov.hegemon

import kotlinx.coroutines.delay
import org.bouncycastle.crypto.params.Ed25519PublicKeyParameters
import org.bouncycastle.crypto.signers.Ed25519Signer
import java.io.File
import java.io.IOException
import java.nio.file.Files
import java.util.Base64
import java.util.concurrent.TimeUnit

/**
 * The window puts a newer one beside itself and starts it (docs/linux-app.md, Updating itself). The list is signed with the key the server's releases are; what the
 * package's own script does with files is in package/install, what happens after this window closes in package/renew.
 */
internal class ThisInstaller(private val home: File? = System.getProperty("lunokod.home")?.let(::File), private val key: String = BuildConfig.RELEASE_KEY, private val close: () -> Unit) : Installer {
    override val name = "lunokod-linux-" + if (System.getProperty("os.arch") in listOf("aarch64", "arm64")) "arm64" else "x64"
    override val list = "linux.txt"
    override val ending = "tar.gz"
    override val signed = true
    override fun trusts(list: ByteArray, signature: String): Boolean = try {
        val mark = Base64.getDecoder().decode(signature.trim())
        Ed25519Signer().run { init(false, Ed25519PublicKeyParameters(Base64.getDecoder().decode(key), 0)); update(list, 0, list.size); verifySignature(mark) }
    } catch (e: IllegalArgumentException) { false }

    override fun room(at: File): Long { at.mkdirs(); return at.usableSpace }
    /** The file, what's in it, and that once more while it's put in place. */
    override fun takes(size: Long) = size * 5
    override val allowed get() = true
    /** The list with its sum was signed, and it was a later one's: nothing more to ask of the file. */
    override fun fits(apk: File) = true

    private val root: File? = home?.parentFile?.takeIf { Files.isSymbolicLink(it.resolve("current").toPath()) }
    private val bad: File? = root?.resolve("bad")
    override fun trouble(): String? = bad?.takeIf { it.exists() }?.let { f ->
        val v = try { f.readText().trim() } catch (e: IOException) { return null }
        f.delete(); Log.add("update: $v didn't stay up, back again")
        tr("Version $v didn't start on this computer, so the one before is back.", "Версия $v на этом компьютере не запустилась, поэтому вернулась прежняя.")
    }

    override fun install(apk: File, failed: (String?) -> Unit) {
        val sorry = tr("The new version couldn't be installed. Try once more.", "Не удалось установить новую версию. Попробуйте ещё раз.")
        val dir = apk.resolveSibling("unpacked"); val mine = home
        try {
            dir.deleteRecursively(); Files.createDirectories(dir.toPath())
            run(listOf("tar", "-xzf", apk.path, "-C", dir.path))?.let { throw IOException("tar: $it") }
            run(listOf("sh", dir.resolve("lunokod/install").path))?.let { throw IOException(it) }
            apk.delete()
            // It waits for this one to go: only one window at a time
            val renew = mine?.resolve("renew")?.takeIf { it.exists() } ?: throw IOException("nothing to start it with")
            ProcessBuilder("setsid", "sh", renew.path, ProcessHandle.current().pid().toString(), mine.path).directory(File(System.getProperty("user.home")))
                .redirectInput(File("/dev/null")).redirectErrorStream(true).redirectOutput(ProcessBuilder.Redirect.DISCARD).start()
            Log.add("update: it's in place"); close()
        } catch (e: IOException) { Log.add("update: ${e.brief}"); failed(sorry + e.message?.takeIf { "lunokod: " in it }?.let { "\n" + it.substringAfter("lunokod: ").take(400) }.orEmpty()) }
        finally { dir.deleteRecursively() }
    }

    /** What it said, if it didn't go well. */
    private fun run(command: List<String>): String? {
        val p = ProcessBuilder(command).redirectErrorStream(true).start(); p.outputStream.close()
        val late = Thread { try { if (!p.waitFor(3, TimeUnit.MINUTES)) p.destroyForcibly() } catch (_: InterruptedException) {} }.apply { isDaemon = true; start() }
        val said = p.inputStream.reader().readText().trim(); late.join()
        return if (p.exitValue() == 0) null else said.ifEmpty { "code ${p.exitValue()}" }
    }

    /** The versions before go once this one has worked for a while: till then `renew` may want them. */
    suspend fun tidy() {
        val root = root ?: return
        delay(60_000)
        if (root.resolve("current").canonicalFile != home!!.canonicalFile) return // a newer one is there and waits for its start
        root.listFiles().orEmpty().filter { version.matches(it.name) && it.isDirectory && !Files.isSymbolicLink(it.toPath()) && it.canonicalFile != home.canonicalFile }.forEach { it.deleteRecursively() }
    }
    private companion object { val version = Regex("""\d+\.\d+\.\d+(\.\d+)?""") }
}
