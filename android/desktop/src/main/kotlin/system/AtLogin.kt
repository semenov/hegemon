package ai.semenov.hegemon

import java.io.File
import java.io.IOException

/**
 * Lunokod starts with the system, without its window, so that notifications come (docs/linux-app.md, With the system). It's a file of the desktop's own kind,
 * https://specifications.freedesktop.org/autostart-spec/latest/: the desktop's list of such programs shows it, and what's switched off there is off here.
 */
internal class AtLogin(private val dir: File, /** What starts it. Null: it isn't known, and there's nothing to offer. */ private val command: String?) {
    private val file = dir.resolve("lunokod.desktop")
    val can get() = command != null

    var on: Boolean
        get() = lines().let { l -> l.isNotEmpty() && "Hidden=true" !in l && "X-GNOME-Autostart-enabled=false" !in l }
        set(yes) { try { if (yes) write() else file.delete() } catch (e: IOException) { Log.add("couldn't change the start with the system: ${e.brief}") } }

    private fun lines() = try { file.readLines() } catch (_: IOException) { emptyList() }

    /** It lies elsewhere since: the file leads there. */
    fun follow() { if (can && on && lines().none { it == exec }) on = true }

    private val exec get() = "Exec=${quoted(command!!)} --hidden"
    private fun write() {
        if (!dir.isDirectory && !dir.mkdirs()) throw IOException("couldn't make a folder")
        file.writeAside("[Desktop Entry]\nType=Application\nName=Lunokod\n$exec\nIcon=lunokod\nTerminal=false\nX-GNOME-Autostart-enabled=true\n".toByteArray())
    }

    companion object {
        /** An argument as such a file has it: quoted, and what the quotes don't hold with a backslash, which is one of the file's own signs too. */
        fun quoted(s: String) = "\"" + s.replace(Regex("""["`$\\]""")) { "\\" + it.value }.replace("\\", "\\\\").replace("%", "%%") + "\""

        val here: AtLogin by lazy {
            val config = System.getenv("XDG_CONFIG_HOME")?.takeIf { it.startsWith("/") }?.let(::File) ?: File(System.getProperty("user.home"), ".config")
            AtLogin(config.resolve("autostart"), System.getProperty("lunokod.home")?.takeIf { OS.here == OS.Linux && it.startsWith("/") }?.let { command(File(it)) })
        }

        /** By the link that leads to the newest version, where package/install has put this one: the path stays when another comes. */
        fun command(home: File): String {
            val current = home.resolveSibling("current")
            val installed = try { current.canonicalFile == home.canonicalFile } catch (_: IOException) { false }
            return (if (installed) current else home).path + "/lunokod"
        }
    }
}
