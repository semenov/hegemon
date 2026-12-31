package ai.semenov.hegemon

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import java.io.File
import java.io.IOException
import java.net.Socket
import java.nio.file.Files

// A project's sites and pages: this computer's own browser shows them. docs/linux-app.md, Sites

/** Who may come to a site's port on this device, where the system's own browser shows sites: this user's programs. */
internal val browserLets: ((Socket) -> Boolean)? = { c -> OS.here != OS.Linux || Callers.mine(c.port, c.localPort) }

/** Whose the other end of a connection within the computer is: Linux says so to everybody. */
internal object Callers {
    private val me by lazy { Files.getAttribute(File("/proc/self").toPath(), "unix:uid") as Int }
    fun mine(from: Int, to: Int): Boolean = try { listOf("tcp", "tcp6").flatMap { n -> File("/proc/net/$n").takeIf { it.exists() }?.readLines().orEmpty() }.let { of(it, from, to) }.let { all -> all.isNotEmpty() && all.all { it == me } } }
        catch (e: IOException) { Log.add("can't tell who asks for a site: ${e.brief}"); false }
    /** The users of all that goes from that port to this one: more than one, and it can't be told which. */
    internal fun of(lines: List<String>, from: Int, to: Int): List<Int> { val a = ":%04X".format(from); val b = ":%04X".format(to)
        return lines.mapNotNull { l -> l.trim().split(Regex("\\s+")).takeIf { it.size > 7 && it[1].endsWith(a) && it[2].endsWith(b) }?.get(7)?.toIntOrNull() } }
}

/** There's a page of ours only while there's something to say or to start first, as on the Mac: then it's the browser's. */
@Composable fun SitePage(store: Store, r: Route.Site, back: () -> Unit) {
    val shell = LocalShell.current; val site = store.site(r); val phase = site.phase
    LaunchedEffect(phase) { if (phase is Site.Phase.Out) { shell.web(phase.url); back() } }
    DisposableEffect(site) { onDispose { store.leave(site) } }
    Frame(site.address, back) { Box(Modifier.fillMaxSize(), Alignment.Center) { SiteNote(site, phase, back) } }
}
