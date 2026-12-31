package ai.semenov.hegemon

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import java.io.File
import java.io.IOException
import java.net.URLDecoder
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** What a link in an agent's words opens, the same on every page. `chat`: whose words they are, `task`: which task's; `room`: the talk they stand in, if it's another chat than the project's. */
@Composable fun links(store: Store, go: (Route) -> Unit, chat: String? = null, task: String? = null, room: String? = null): (item: String, Link) -> Unit {
    val context = LocalShell.current
    return remember(store, go, chat, task, room) { { item, l -> when (l) {
        is Link.Web -> context.web(l.url)
        is Link.Task -> store.openTask(l.key, go)
        is Link.Project -> { val p = store.projects?.firstOrNull { it.name == l.name }; if (p != null) go(p.chat?.let { Route.Chat(it) } ?: Route.Draft(p.name)) else store.problem = tr("There's no project ${l.name} here any more.", "Проекта ${l.name} здесь больше нет.") }
        is Link.Site -> if (chat != null) store.openSite(Route.Site(chat = chat, url = l.url, task = task), go)
        is Link.File -> if (chat != null) store.openLinked(chat, task, room, item, l.src, go)
    } } }
}

fun Store.openSite(r: Route.Site, go: (Route) -> Unit) { if (server?.can("sites") == true) go(r) else problem = Update.cannot(server) }

/** A page of the project's opens as one, but for a link to a line of it; anything else, and a page that lies elsewhere, comes as a file. */
private fun Store.openLinked(chat: String, task: String?, room: String?, item: String, src: String, go: (Route) -> Unit) {
    if (passed.getting != null) return
    val name = LinkTarget.name(src); val lines = LinkTarget.lines(src)
    val file = suspend { passed.get(if (task != null && room == null) "/api/tasks/${encoded(task)}/file?src=${encoded(src)}" else "/api/chats/${encoded(room ?: chat)}/file?item=${encoded(item)}&src=${encoded(src)}") }
    act {
        if (lines == null && SiteLink.isPage(src) && server?.can("sites") == true) {
            val r = Route.Site(chat = chat, src = src, task = task); passed.getting = name
            try { Site(this, r).ask(); return@act go(r) } catch (_: IOException) {} finally { passed.getting = null }
        }
        fetchFile(name, file) { go(Route.Paper(it.path, chat, task, lines)) }
    }
}

/** A file that a link brought: read here if it's something to read, else for another app. */
@Composable fun PaperPage(store: Store, r: Route.Paper, back: () -> Unit, go: (Route) -> Unit) {
    val context = LocalShell.current; val file = remember(r.file) { File(r.file) }; val ext = file.extension.lowercase(); var menu by rememberSaveable { mutableStateOf(false) }; var source by rememberSaveable { mutableStateOf(r.lines != null) }
    val gone = remember(file) { !file.exists() } // it's kept for an hour, and the page may be older
    val markdown = ext in listOf("md", "markdown", "mdown", "mkd"); val picture = ext in listOf("png", "jpg", "jpeg", "gif", "webp", "heic", "bmp")
    val text by produceState<String?>(null, file) { if (!gone && !picture && ext != "pdf" && file.length() < 4_000_000) value = withContext(Dispatchers.IO) { try { file.readBytes().takeIf { 0 !in it.take(8_000) }?.decodeToString() } catch (_: IOException) { null } ?: "\u0000" } }
    Frame(file.name, back, {
        if (markdown && text != null && text != "\u0000") IconPress(if (source) Glyph.Doc else Glyph.Code, if (source) tr("As a document", "Как документ") else tr("Source text", "Исходный текст"), Theme.text, 18) { source = !source }
        if (!gone) IconPress(Glyph.Dots, tr("More", "Ещё"), Theme.text) { menu = true }
    }) {
        Between(0)
        Box(Modifier.weight(1f).fillMaxWidth(), Alignment.Center) { when {
            gone -> Note(tr("Couldn't open ${file.name}", "Не удалось открыть ${file.name}"))
            picture -> { val bytes by produceState<ByteArray?>(null, file) { value = withContext(Dispatchers.IO) { file.readBytes() } }; bytes?.let { FilePicture(r.file, it) } ?: Waiting() }
            ext == "pdf" -> PdfPages(file)
            file.length() >= 4_000_000 || text == "\u0000" -> Alone(FileIcon.of(file.name), FileIcon.size(context, file.length()), tr("Open in another app", "Открыть в другом приложении")) { context.hand(file, share = false) }
            text == null -> Waiting()
            markdown && !source -> {
                val link = links(store, go, r.chat, r.task); val taps = remember(link) { Taps({ item, l -> if (l !is Link.File) link(item, l) }) }
                val none = remember { object : Pictures { override suspend fun of(item: String, n: Int) = throw PictureTrouble(""); override suspend fun file(item: String, src: String) = throw PictureTrouble("") } }
                Paper(remember(text) { withoutFront(text.orEmpty()) }, r.file, taps, none)
            }
            else -> { val sheet by produceState<CodeSheet?>(null, text) { value = withContext(Dispatchers.Default) { CodeSheet.of(text.orEmpty(), Syntax.forPath(file.name)) } }; sheet?.let { Box(Modifier.widthIn(max = 1100.dp)) { CodeView(it, lines = r.lines) } } ?: Waiting() }
        } }
    }
    if (menu) Menu({ menu = false }) { leave ->
        text?.takeIf { it != "\u0000" }?.let { t -> Choice(Glyph.Copy, tr("Copy the text", "Копировать текст")) { leave { context.copy(t) } } }
        Choice(Glyph.Open, tr("Open in another app", "Открыть в другом приложении")) { leave { context.hand(file, share = false) } }
        Choice(Glyph.Share, tr("Share", "Поделиться")) { leave { context.hand(file, share = true) } }
    }
}

/** Without the settings some documents begin with, between lines of dashes. */
internal fun withoutFront(s: String): String { if (!s.startsWith("---\n")) return s; val end = s.indexOf("\n---\n", 3); return if (end < 0) s else s.substring(end + 5) }
