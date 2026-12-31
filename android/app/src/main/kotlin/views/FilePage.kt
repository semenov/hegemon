package ai.semenov.hegemon

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.pdf.PdfRenderer
import android.os.ParcelFileDescriptor
import android.webkit.MimeTypeMap
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.core.content.FileProvider
import androidx.core.graphics.createBitmap
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

/**
 * One file of a project (FilePage.swift): code colored and numbered, Markdown as an answer looks or as it's written, a picture, a PDF; what can't be shown
 * says what it is, and opens in another app. It goes along with the file while it's open.
 */
@Composable fun FilePage(store: Store, r: Route.File, back: () -> Unit, go: (Route) -> Unit) {
    val files = remember(store, r.project) { store.files(r.project) }; val f = remember(store, r) { OpenedFile(store, r.project, r.path, r.was) }; val context = LocalContext.current
    val markdown = remember(r) { f.name.substringAfterLast('.', "").lowercase() in listOf("md", "markdown", "mdown", "mkd") }
    var source by rememberSaveable { mutableStateOf(false) }; var menu by remember { mutableStateOf(false) }; val part = f.part; val reads = markdown && !source; val state = files.git.states[r.path]
    Every(3_000, f) { if (store.connection == Connection.Online || f.part == null) f.load(); if (files.git.repos.isEmpty()) files.loadChanges() }
    Every(6_000, files) { files.loadChanges() }
    // A commit under the same text: its marks are others
    var was by remember { mutableStateOf(state) }
    LaunchedEffect(state) { if (was != state) { was = state; if (f.part?.kind == "text") f.load(whole = true) } }
    val sheet by produceState<CodeSheet?>(null, f.text, part?.marks, part?.kind == "text" && !reads) {
        if (part?.kind != "text" || reads) return@produceState
        val text = f.text; val had = value?.digits ?: 0
        value = withContext(Dispatchers.Default) {
            val lines = text.count { it == '\n' } + 1
            // As many as the whole will have, about: the numbers' column doesn't grow with the parts
            val all = if (f.next == null) lines else (lines.toDouble() * part.size / maxOf(1, text.length) * 1.1).toInt()
            CodeSheet.of(text, Syntax.forPath(r.path), part.marks, maxOf(had, all.toString().length))
        }
    }
    var fresh by remember { mutableStateOf(false) }
    LaunchedEffect(f.updates) { if (f.updates > 0) { fresh = true; delay(2_500); fresh = false } }

    fun fetch(then: (File) -> Unit) = store.fetchFile(f.name, { f.file() }, then)
    Frame(f.name, back, {
        if (markdown && part?.kind == "text") IconPress(if (source) Glyph.Doc else Glyph.Code, if (source) tr("As a document", "Как документ") else tr("Source text", "Исходный текст"), Theme.text, 18) { source = !source }
        IconPress(Glyph.Dots, tr("More", "Ещё"), Theme.text) { menu = true }
    }) {
        Row(Modifier.wide().padding(start = 16.dp, end = 16.dp, bottom = 9.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
            Text(splitPath(r.path).first.ifEmpty { r.project }, Modifier.weight(1f), style = code(11.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
            if (part != null) Text((sheet?.takeIf { part.kind == "text" && f.next == null && !reads }?.count?.let { n -> tr(if (n == 1) "1 line" else "$n lines", many(n, "строка", "строки", "строк")) + " · " } ?: "") + FileIcon.size(context, part.size), style = ui(12.5, color = Theme.muted).figures, maxLines = 1)
            (if (r.was) FileState.Deleted else state)?.let { StateWord(it) }
        }
        Between(0)
        // What's written here goes to the project's chat, as any message there
        val chat = store.projects?.firstOrNull { it.name == r.project }?.chat; val box = store.fetched.box("files:${r.project}"); var sent by remember { mutableIntStateOf(0) }
        @Composable fun Body(room: Dp) = Box(Modifier.fillMaxSize(), Alignment.Center) {
            when (part?.kind) {
                null -> f.problem?.let { Note(it) } ?: Waiting()
                "text" -> if (f.text.isEmpty() && f.next == null) Note(tr("The file is empty", "Файл пустой"))
                    else if (reads) Document(f, store, go)
                    else sheet?.let { s -> Box(Modifier.widthIn(max = 1100.dp)) { CodeView(s, more = if (f.next == null) null else ({ store.quietly { f.loadNext() } }), room = room, write = if (chat == null) null else ({ a, b -> s.quote(r.path, a, b)?.let(box::quote) })) } } ?: Waiting()
                "picture" -> FilePicture("${r.project}/${r.path}@${part.rev}", f.picture)
                "pdf" -> { val file by produceState<File?>(null, part.rev) { store.fetchFile(null, { f.file() }) { value = it } }; file?.let { PdfPages(it) } ?: Waiting() }
                "secret" -> Alone(Glyph.Key, tr("There may be keys or passwords in this file", "В этом файле могут быть ключи или пароли"), tr("Show it", "Показать")) { f.unlock() }
                else -> {
                    val ext = f.name.substringAfterLast('.', ""); val kind = if (ext.isEmpty()) tr("a program or data", "программа или данные") else ext.uppercase(); val size = FileIcon.size(context, part.size)
                    Alone(FileIcon.of(f.name), tr("It isn't text: $kind, $size", "Это не текст: $kind, $size"), tr("Open it as a file", "Открыть файлом")) { fetch { context.hand(it, share = false) } }
                }
            }
            if (fresh) Box(Modifier.align(Alignment.BottomCenter)) { PageNote(Glyph.Again, tr("The file has changed: updated", "Файл изменился: показан новый")) }
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            if (chat == null) Body(0.dp)
            else WritesAbout(box, tr("Message to the project's chat", "Сообщение в чат проекта"), sent, tr("It's in the project's chat", "Сообщение в чате проекта"), { store.sayIn(chat, box) { sent++ } }) { Body(it) }
        }
    }
    if (menu) Panel({ menu = false }) { leave ->
        if (SiteLink.isPage(r.path) && !r.was && store.server?.can("sites") == true) Choice(Glyph.Globe, tr("Open as a page", "Открыть как страницу")) { leave { go(Route.Site(project = r.project, src = r.path)) } }
        if (part?.kind == "text" && f.text.isNotEmpty()) Choice(Glyph.Copy, tr("Copy the text", "Скопировать текст")) { leave { if (f.next == null) context.copy(f.text) else fetch { context.copy(it.readText()) } } }
        Choice(Glyph.Copy, tr("Copy the path", "Скопировать путь")) { leave { context.copy(r.path) } }
        if (part?.kind != null && part.kind != "secret") {
            Choice(Glyph.Open, tr("Open in another app", "Открыть в другом приложении")) { leave { fetch { context.hand(it, share = false) } } }
            Choice(Glyph.Share, tr("Share", "Поделиться")) { leave { fetch { context.hand(it, share = true) } } }
        }
    }
}

@Composable fun StateWord(s: FileState) = Text(s.words, Modifier.background(s.color.copy(alpha = 0.13f), CircleShape).padding(horizontal = 8.dp, vertical = 3.dp), style = ui(12, FontWeight.SemiBold, s.color))
@Composable internal fun Note(text: String) = Text(text, Modifier.padding(32.dp), style = quiet(15), textAlign = TextAlign.Center)
/** What passes by itself, over the page's end. */
@Composable fun PageNote(glyph: Glyph, text: String) = Row(Modifier.navigationBarsPadding().padding(16.dp).clip(CircleShape).background(Theme.raised).padding(horizontal = 18.dp, vertical = 12.dp), Arrangement.spacedBy(9.dp), Alignment.CenterVertically) { Sign(glyph, 14, Theme.accent); Text(text, style = ui(14.5, FontWeight.Medium)) }
/** In place of what can't be shown right away: what it is, and the one thing to do. */
@Composable fun Alone(glyph: Glyph, text: String, does: String, press: () -> Unit) = Column(Modifier.padding(32.dp), Arrangement.spacedBy(14.dp), Alignment.CenterHorizontally) {
    Sign(glyph, 30, Theme.muted); Text(text, style = ui(16), textAlign = TextAlign.Center)
    Box(Modifier.clip(CircleShape).background(Theme.raised).clickable(role = Role.Button, onClick = press).heightIn(min = 48.dp).padding(horizontal = 20.dp), Alignment.Center) { Text(does, style = ui(15, FontWeight.SemiBold)) }
}

/** A file from the computer, with a word on the screen while it comes; `name` null: without one. */
fun Store.fetchFile(name: String?, get: suspend () -> File, then: (File) -> Unit) {
    if (name != null && passed.getting != null) return
    act { if (name != null) passed.getting = name; val f = try { get() } finally { if (name != null) passed.getting = null }; then(f) }
}

/** Over to another app, which may read this one file and nothing else of ours. */
fun Context.hand(f: File, share: Boolean) {
    val uri = try { FileProvider.getUriForFile(this, "$packageName.files", f) } catch (_: IllegalArgumentException) { return }
    val type = MimeTypeMap.getSingleton().getMimeTypeFromExtension(f.extension.lowercase()) ?: if (Syntax.forPath(f.name) != null || f.extension.lowercase() in listOf("txt", "log")) "text/plain" else "application/octet-stream"
    val send = Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, uri).apply { clipData = android.content.ClipData.newRawUri(null, uri) }
    fun go(i: Intent) = startActivity(i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK))
    try { go(if (share) Intent.createChooser(send, null) else Intent(Intent.ACTION_VIEW).setDataAndType(uri, type)) }
    catch (_: ActivityNotFoundException) { if (!share) try { go(Intent.createChooser(send, null)) } catch (_: ActivityNotFoundException) {} }
}

@Composable fun FilePicture(key: String, bytes: ByteArray?) {
    val side = with(LocalDensity.current) { 1200.dp.roundToPx() }; var viewing by rememberSaveable { mutableStateOf(false) }; var trouble by remember(key) { mutableStateOf<String?>(null) }
    suspend fun one(side: Int) = Unpacked.get(key, side) { bytes ?: throw PictureTrouble(tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может")) }
    val image by produceState<ImageBitmap?>(null, key) { try { value = one(side) } catch (e: PictureTrouble) { trouble = e.words } }
    val i = image ?: return trouble?.let { Note(it) } ?: Waiting()
    Image(i, tr("Picture", "Картинка"), Modifier.padding(16.dp).widthIn(max = with(LocalDensity.current) { i.width.toDp() }).aspectRatio(i.width.toFloat() / i.height).drawBehind { checks() }.clickable { viewing = true })
    if (viewing) Viewer(1, 0, { viewing = false }) { one(4096) }
}
/** Under a picture with nothing behind it. */
internal fun androidx.compose.ui.graphics.drawscope.DrawScope.checks() {
    drawRect(Color.White.copy(alpha = 0.04f)); val n = 10.dp.toPx()
    for (y in 0..(size.height / n).toInt()) for (x in 0..(size.width / n).toInt()) if ((x + y) % 2 == 0) Offset(x * n, y * n).let { drawRect(Color.White.copy(alpha = 0.06f), it, Size(minOf(n, size.width - it.x), minOf(n, size.height - it.y))) }
}

/** Markdown as an answer looks; the links in it lead to the project's other files. */
@Composable private fun Document(f: OpenedFile, store: Store, go: (Route) -> Unit) {
    val others = links(store, go, store.projects?.firstOrNull { it.name == f.project }?.chat)
    val taps = remember(f, go, others) { Taps({ item, l -> if (l is Link.File) f.near(l.src).let { if (it.isNotEmpty() && it != f.path) go(Route.File(f.project, it)) } else others(item, l) }) }
    val pictures = remember(f) { object : Pictures { override suspend fun of(item: String, n: Int) = throw PictureTrouble(""); override suspend fun file(item: String, src: String) = OpenedFile.picture(store, f.project, f.near(src)) } }
    Paper(f.text, "${f.project}/${f.path}", taps, pictures, if (f.next == null) null else ({ f.loadNext() }))
}
@Composable internal fun Paper(text: String, key: String, taps: Taps, pictures: Pictures, more: (suspend () -> Unit)? = null) {
    val blocks by produceState<List<Block>?>(null, text) { value = withContext(Dispatchers.Default) { Markdown.parse(text).onEach { it.prepare() } } }
    val state = rememberLazyListState(); val all = blocks ?: return Waiting()
    LaunchedEffect(all.size, more == null) { if (more != null) snapshotFlow { (state.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0) > all.size - 30 }.collect { if (it) more() } }
    CompositionLocalProvider(LocalTaps provides taps, LocalPictures provides pictures, LocalItem provides key) { SelectionContainer {
        LazyColumn(readable.fillMaxSize(), state, PaddingValues(16.dp, 14.dp, 16.dp, 28.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding())) {
            itemsIndexed(all) { i, b -> BlockView(b, Modifier.padding(top = gap(all.getOrNull(i - 1), b).dp)) }
        }
    } }
}

/** The pages under each other, each drawn as it comes onto the screen. */
@Composable internal fun PdfPages(file: File) {
    val doc = remember(file) { try { PdfRenderer(ParcelFileDescriptor.open(file, ParcelFileDescriptor.MODE_READ_ONLY)) } catch (_: IOException) { null } catch (_: SecurityException) { null } }
    val one = remember(file) { Mutex() }
    DisposableEffect(doc) { onDispose { pdfClosing.launch { one.withLock { doc?.close() } } } }
    if (doc == null) return Note(tr("This PDF can't be opened here", "Этот PDF здесь не открыть"))
    BoxWithConstraints(Modifier.fillMaxSize(), Alignment.TopCenter) {
        val wide = with(LocalDensity.current) { minOf(maxWidth, 900.dp).roundToPx() }
        LazyColumn(Modifier.widthIn(max = 900.dp).fillMaxSize(), contentPadding = PaddingValues(bottom = 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(doc.pageCount) { n ->
                var image by remember { mutableStateOf<ImageBitmap?>(null) }; var viewing by remember { mutableStateOf(false) }
                suspend fun draw(w: Int): ImageBitmap = withContext(Dispatchers.IO) { one.withLock { doc.openPage(n).use { p ->
                    val much = minOf(w.toFloat() / p.width, 4096f / p.height)
                    createBitmap(maxOf(1, (p.width * much).toInt()), maxOf(1, (p.height * much).toInt())).also { it.eraseColor(android.graphics.Color.WHITE); p.render(it, null, null, PdfRenderer.Page.RENDER_MODE_FOR_DISPLAY) }.asImageBitmap()
                } } }
                LaunchedEffect(wide) { image = draw(wide) }
                val i = image
                if (i != null) Image(i, "${n + 1} / ${doc.pageCount}", Modifier.fillMaxWidth().aspectRatio(i.width.toFloat() / i.height).clickable { viewing = true })
                else Box(Modifier.fillMaxWidth().aspectRatio(0.71f).background(Color.White.copy(alpha = 0.06f)), Alignment.Center) { Waiting() }
                if (viewing) Viewer(1, 0, { viewing = false }) { draw(wide * 2) }
            }
        }
    }
}
private val pdfClosing = kotlinx.coroutines.CoroutineScope(Dispatchers.IO + kotlinx.coroutines.SupervisorJob())
