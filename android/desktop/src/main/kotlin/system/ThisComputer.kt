package app.lunokod

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runInterruptible
import java.io.File
import java.io.IOException
import java.util.Properties
import java.util.concurrent.TimeUnit

/** Which system the window runs on. */
internal enum class OS { Linux, Mac, Windows; companion object { val here = System.getProperty("os.name").let { if (it.startsWith("Mac")) Mac else if (it.startsWith("Win")) Windows else Linux } } }

/**
 * What the window keeps, and the server on the very computer it runs on (docs/linux-app.md, The same computer; ThisMac.swift). The window is a device like
 * any other, with a key of its own: the server gives nothing to it but what `lunokod pair` gives to whoever types that in a terminal here.
 */
internal object ThisComputer {
    private val home = File(System.getProperty("user.home"))
    private fun env(name: String) = System.getenv(name)?.ifEmpty { null }?.let(::File)
    /** Where programs keep such things: as `stateHome` in backend/platform_*.go. */
    private val states = when (OS.here) { OS.Linux -> env("XDG_STATE_HOME") ?: home.resolve(".local/state"); OS.Mac -> home.resolve("Library/Application Support"); OS.Windows -> env("LOCALAPPDATA") ?: home.resolve("AppData/Local") }
    /** What was under the old name, until Jan 1, 2027: the server moves its own by itself, the window's is taken over here (docs/renaming.md). */
    private fun was(dir: File, now: String, old: String) = dir.resolve(now).takeIf { it.exists() || !dir.resolve(old).exists() } ?: dir.resolve(old)
    private fun taken(now: String, old: String): File {
        val new = states.resolve(now); val before = states.resolve(old)
        return if (!new.exists() && before.isDirectory && !before.renameTo(new)) before else new
    }
    /** The window's own; `keys` in it is closed to the agents' sandboxes (backend/keys_closed.go). On a Mac "app.lunokod" is the Mac app's. LUNOKOD_WINDOW: another, for a trial. */
    val folder: File = env("LUNOKOD_WINDOW") ?: if (OS.here == OS.Mac) taken("app.lunokod.window", "ai.semenov.hegemon.window") else taken("app.lunokod", "ai.semenov.hegemon")
    val trial = env("LUNOKOD_WINDOW") != null
    /** The server's; LUNOKOD_STATE is a scratch one's, and `lunokod pair` goes by it too. */
    private val server: File = env("LUNOKOD_STATE") ?: was(states, "lunokod", "hegemon")

    // What's kept: a few words

    private val file = folder.resolve("window.properties")
    private val kept = Properties().apply { try { if (file.exists()) file.reader().use(::load) } catch (e: IOException) { Log.add("couldn't read the settings: ${e.brief}") } catch (_: IllegalArgumentException) {} }
    @Synchronized operator fun get(name: String): String? = kept.getProperty(name)
    @Synchronized operator fun set(name: String, value: String?) {
        if (value == null) kept.remove(name) else kept.setProperty(name, value)
        try { file.writeAside(java.io.StringWriter().also { kept.store(it, null) }.toString().toByteArray()) } catch (e: IOException) { Log.add("couldn't keep the settings: ${e.brief}") }
    }

    /** The ID of the server here, once it has given a code. */
    var id: String? get() = this["here"]; private set(v) { this["here"] = v }
    /** "Forget this computer": it isn't tied by itself again then. */
    var forgotten: Boolean get() = this["forgotten"] != null; set(yes) { this["forgotten"] = if (yes) "yes" else null }

    /** Where the server here listens (backend/direct.go), null if there's none. It's read again only when it was written anew. */
    val port: Int? @Synchronized get() {
        val f = server.resolve("direct.json"); val at = f.lastModified()
        if (at != readAt) { readAt = at; read = if (at == 0L) null else try { f.readBytes().json()?.long("port")?.toInt()?.takeIf { it in 1..65535 } } catch (_: IOException) { null } }
        return read
    }
    private var readAt = -1L
    private var read: Int? = null

    private val command get() = (listOf(home.resolve(".local/bin/lunokod"), home.resolve(".local/bin/hegemon")) + System.getenv("PATH").orEmpty().split(File.pathSeparator).filter { it.startsWith("/") }.map { File(it, "lunokod") }).firstOrNull { it.canExecute() && it.isFile && "/share/lunokod/" !in it.canonicalPath /* the window's own, until Jan 1, 2027 */ }
    /** Whether there's a server here to be tied to. */
    val there get() = port != null && command != null

    /** A link to the server here, from its own command; it says no in an agent's session. */
    suspend fun link(): PairLink = runInterruptible(Dispatchers.IO) {
        val bin = command ?: throw IOException("no lunokod")
        val p = ProcessBuilder(bin.path, "pair", "--no-wait").redirectErrorStream(true).start()
        try {
            p.outputStream.close()
            val late = Thread { try { if (!p.waitFor(30, TimeUnit.SECONDS)) p.destroyForcibly() } catch (_: InterruptedException) {} }.apply { isDaemon = true; start() }
            val said = p.inputStream.reader().readText(); late.join()
            val link = Regex("(?:lunokod|hegemon)://pair\\?\\S+").find(said)?.value?.let(PairLink::of) ?: throw IOException(said.trim().lines().lastOrNull().orEmpty().take(300))
            id = link.id
            link
        } finally { p.destroyForcibly() }
    }
}

internal fun portHere(computer: String): Int? = if (computer == ThisComputer.id) ThisComputer.port else null
internal fun isServerHere(port: Int) = port == ThisComputer.port

/** The keys as files that only this user can read, as the server has its own beside them (backend/identity.go): a computer has no lock around them that programs of the same user couldn't open. */
internal class FileKeys(private val dir: File) : Keys {
    private fun file(computer: String): File { require(PairLink.isID(computer)); return dir.resolve(computer) }
    override fun get(computer: String): ByteArray? = file(computer).takeIf { it.exists() }?.readBytes()?.takeIf { it.size == 32 }
    override fun set(computer: String, key: ByteArray) {
        ownFolder(dir)
        val f = file(computer); val aside = dir.resolve("$computer.new")
        aside.delete(); if (!aside.createNewFile()) throw IOException("couldn't write a key")
        onlyMine(aside, "rw-------")
        aside.outputStream().use { it.write(key); it.fd.sync() }
        if (!aside.renameTo(f)) throw IOException("couldn't write a key")
    }
    override fun delete(computer: String) { file(computer).delete() }
}

/** A folder for this user alone. */
internal fun ownFolder(dir: File) {
    if (!dir.isDirectory && !dir.mkdirs()) throw IOException("couldn't make a folder")
    onlyMine(dir, "rwx------")
}
private fun onlyMine(f: File, mode: String) {
    if (OS.here == OS.Windows) return // the user's own AppData is closed to others as it is
    java.nio.file.Files.setPosixFilePermissions(f.toPath(), java.nio.file.attribute.PosixFilePermissions.fromString(mode))
}
