package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.IOException
import java.net.URI
import java.net.URISyntaxException
import java.util.UUID

/** Which addresses are what a project shows on the computer (SiteLink.swift). */
object SiteLink {
    private val hosts = setOf("localhost", "127.0.0.1", "0.0.0.0", "[::1]", "::1")
    private fun uri(s: String) = try { URI(s) } catch (_: URISyntaxException) { null }
    /** The address as the web view asks for it; null for any other link. A name and a password in it are left out. */
    fun of(url: String): String? {
        val m = Regex("^(https?)://(?:[^/?#@]*@)?(\\[[^\\]]*]|[^/?#:]*)(.*)$", setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL)).find(url) ?: return null
        return if (m.groupValues[2].lowercase() in hosts) m.groupValues[1].lowercase() + "://localhost" + m.groupValues[3] else null
    }
    fun port(url: String) = Regex("^https?://[^/?#:]*:(\\d+)").find(url)?.groupValues?.get(1)?.toIntOrNull() ?: if (url.startsWith("https")) 443 else 80
    fun isPage(src: String) = src.substringBefore('#').substringBefore('?').substringAfterLast('/').substringAfterLast('.', "").lowercase() in listOf("html", "htm")
    /** The same page at another port. */
    fun at(url: String, port: Int) = url.replaceFirst(Regex("^(https?://localhost)(:\\d+)?"), "$1:$port")
    /** A page among a project's files, as an address: what's beyond plain letters in its path goes as percents. */
    fun page(path: String, src: String) = "http://localhost" + URI(null, null, "/$path", null).rawPath.replace("?", "%3F") + src.substringAfter('#', "").let { if (it.isEmpty()) "" else "#$it" }
}

/** A site or a page of a project, looked at (docs/site.md, Site.swift): where it is, whether it runs, starting it. The web view is SitePage's. */
class Site(private val store: Store, private val at: Route.Site) {
    @Serializable data class State(val state: String = "", val command: String? = null, val dir: String? = null, val output: String? = null, val page: String? = null, val agreed: Boolean = false, val copy: Int? = null)

    sealed interface Phase {
        data object Looking : Phase
        data object Starting : Phase
        /** Through the proxy at `port`. */
        data class Web(val url: String, val proxy: Int, val pipe: SitePipe) : Phase
        /** It's the browser's to show, at this address: on a computer. */
        data class Out(val url: String) : Phase
        /** With the command that starts it, if it's known. */
        data class Stopped(val s: State) : Phase
        data class Failed(val s: State) : Phase
        data object Busy : Phase
        data class Trouble(val why: String) : Phase
        /** The chat was asked to start it. */
        data object Asked : Phase
    }
    var phase by mutableStateOf<Phase>(Phase.Looking); private set
    /** The page itself, whatever the platform shows it with, SitePage's; kept here, so that a turn of the device doesn't begin it anew. */
    var web: AutoCloseable? = null
    private var pipe: SitePipe? = null
    @Volatile private var why: Pair<Int, String>? = null
    private var going: Job? = null
    private var resting: Job? = null

    private val port = at.url?.let(SiteLink::port)
    val address = if (port != null) "localhost:$port" else at.src.orEmpty().substringBefore('#').substringBefore('?').substringAfterLast('/')
    /** A page in the project's files, not a server. */
    val isPage = port == null
    /** Where a word about it goes: the chat, with `task` to that one's agent. */
    val about get() = at.chat ?: store.projects?.firstOrNull { it.name == at.project }?.chat
    val task = at.task
    /** What a page keeps (its sign-in, say) is kept for each project apart: all of them are localhost. */
    val keeps = "site-" + UUID.nameUUIDFromBytes("${store.computer.id}/${at.chat ?: at.project}".toByteArray())

    suspend fun ask(): State = store.call("GET", "/api/site?" + if (port != null) "chat=${encoded(at.chat.orEmpty())}&port=$port"
        else (if (at.project != null) "project=${encoded(at.project)}" else "chat=${encoded(at.chat.orEmpty())}") + "&src=${encoded(at.src.orEmpty())}" + (at.task?.let { "&task=" + encoded(it) } ?: "")).read(State.serializer()) ?: throw RelayError.Protocol("no site")

    private fun go(first: Phase, work: suspend () -> Unit) {
        going?.cancel(); phase = first
        going = store.act { try { work() } catch (e: IOException) { phase = Phase.Trouble(e.shown) } }
    }
    fun look() = go(Phase.Looking) { by(ask(), tapped = true) }
    fun start(command: String) = go(Phase.Starting) { begin(command) }
    private suspend fun begin(command: String) {
        phase = Phase.Starting
        by(store.call("POST", "/api/site", buildJsonObject { put("chat", at.chat.orEmpty()); put("port", port); put("command", command) }, 40_000).read(State.serializer()) ?: throw RelayError.Protocol("no site"), tapped = false)
    }

    /** `tapped`: the person has just opened it, which starts what they have started before. */
    private suspend fun by(first: State, tapped: Boolean) {
        var s = first
        while (s.state == "starting") { phase = Phase.Starting; delay(1_000); s = ask() }
        when (s.state) {
            "running", "page" -> show(s)
            "failed" -> phase = Phase.Failed(s)
            "busy" -> phase = Phase.Busy
            else -> if (tapped && s.agreed && s.command != null) begin(s.command) else phase = Phase.Stopped(s)
        }
    }

    fun askChat() {
        val chat = at.chat ?: return; val url = at.url ?: return; val was = phase
        store.agreed(store.hears(chat)) { go(Phase.Looking) {
            val text = tr("$url isn't running, so I can't open it. Make it open from my phone again (hegemon site), and send me the link.", "$url не запущен, и открыть его я не могу. Сделай так, чтобы он снова открывался с телефона (hegemon site), и пришли ссылку.")
            val place = "site|$chat"
            try {
                store.call("POST", "/api/chats/$chat/messages", buildJsonObject { put("client_id", store.sameAgain.id(place, text)); put("text", text) })
                store.sameAgain.arrived(place)
                phase = Phase.Asked
            } catch (e: IOException) { phase = was; store.problem = e.shown }
        } }
    }

    private suspend fun show(s: State) {
        val lets = browserLets
        if (lets != null && at.url != null && portHere(store.computer.id) != null) { phase = Phase.Out(at.url); return } // it runs on this very computer
        val (url, source) = if (at.url != null) at.url to SitePipe.Source.Port(at.chat.orEmpty())
            else SiteLink.page(s.page.orEmpty(), at.src.orEmpty()) to SitePipe.Source.Page(if (at.project == null) at.chat else null, at.project, s.page.orEmpty(), s.copy)
        if (lets != null) { phase = Phase.Out(SiteLink.at(url, store.stand(source, port ?: 80, lets))); return }
        pipe?.close(); why = null
        val p = SitePipe(store.another(), source) { port, w -> why = port to w }
        pipe = p
        val proxy = try { p.open() } catch (e: IOException) { Log.add("no proxy for a site: ${e.brief}"); phase = Phase.Trouble(tr("This address can't be opened", "Этот адрес не открыть")); return }
        phase = Phase.Web(url, proxy, p)
    }

    /** Android's own web view can't be led through the computer. */
    fun cannot() { phase = Phase.Trouble(tr("Android's web view on this device is too old. Update \"Android System WebView\" in Google Play.", "Веб-просмотр Android на этом устройстве слишком старый. Обновите «Android System WebView» в Google Play.")) }
    /** The page is asked for anew: what was said before of its port isn't about this. */
    fun again() { why = null }
    /** The page itself didn't come. */
    fun failed(url: String, said: String) {
        val w = why?.takeIf { it.first == SiteLink.port(url) }?.second; why = null
        Log.add("a site's page didn't come: ${w ?: said}")
        when (w) { "stopped" -> look(); "refused" -> phase = Phase.Busy; "lost" -> phase = Phase.Trouble(RelayError.Lost().shown); else -> phase = Phase.Trouble(said) }
    }

    /** Every minute while it's on the screen: so the computer knows that it's looked at. */
    suspend fun watch() { if (phase is Phase.Web && at.url != null) try { ask() } catch (_: IOException) {} }
    /** Off the screen: what the page holds open isn't kept through the relay for long. */
    fun away() { resting?.cancel(); resting = store.act { delay(60_000); pipe?.rest() } }
    fun back() { resting?.cancel() }
    fun close() { going?.cancel(); resting?.cancel(); web?.close(); web = null; pipe?.close(); pipe = null }
}
