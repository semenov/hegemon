package ai.semenov.hegemon

import android.text.format.Formatter
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay

// A project's files (docs/android-files.md, FilesPage.swift): the branch, the tree with what git says of each file, a search by name. Only to look at.

/** A page whose rows go from edge to edge. */
@Composable fun WideList(title: String, back: () -> Unit, state: LazyListState = rememberLazyListState(), right: @Composable () -> Unit = {}, over: @Composable () -> Unit = {}, rows: LazyListScope.() -> Unit) = Frame(title, back, right) {
    over()
    LazyColumn(Modifier.weight(1f).wide().imePadding(), state, PaddingValues(top = 4.dp, bottom = 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), content = rows)
}
/** The bar, and under it whatever the page has. */
@Composable fun Frame(title: String, back: () -> Unit, right: @Composable () -> Unit = {}, content: @Composable androidx.compose.foundation.layout.ColumnScope.() -> Unit) =
    Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Top)), horizontalAlignment = Alignment.CenterHorizontally) { PageBar(title, back, right); content() }

@Composable fun FilesPage(store: Store, project: String, back: () -> Unit, go: (Route) -> Unit) {
    val files = remember(store, project) { store.files(project) }; val query = rememberTextFieldState(); val q = query.text.toString().trim(); val context = LocalContext.current
    var found by remember { mutableStateOf<ProjectFiles.Finds?>(null) }; val state = rememberLazyListState(); val seen = rememberLazyListState()
    Every(4_000, files) { files.look() }
    LaunchedEffect(q) { if (q.isEmpty()) found = null else { delay(200); files.find(q)?.let { found = it; seen.scrollToItem(0) } } }
    fun open(path: String, s: FileState?) = go(Route.File(project, path, s == FileState.Deleted))
    WideList(project, back, if (q.isEmpty()) state else seen, over = { SearchField(query, tr("Find a file by name", "Найти файл по имени")) }) {
        if (q.isNotEmpty()) {
            val f = found ?: return@WideList nothing(null, null, true)
            if (f.files.isEmpty()) said(tr("No such file", "Такого файла нет"))
            items(f.files, { it.path }) { PathRow(it.path, state = files.git.states[it.path], secret = it.secret) { open(it.path, files.git.states[it.path]) } }
            if (f.more) said(tr("There are more: add a word", "Есть ещё: добавьте слово"))
            return@WideList
        }
        item(" git") { GitHead(files) { go(Route.FileChanges(project)) } }
        val why = files.problem
        if (files.rows.isEmpty()) if (why != null) said(why) else if (!files.loaded) nothing(null, null, true) else said(tr("The folder is empty", "Папка пуста"))
        items(files.rows, { it.id }, { if (it.more == null) 0 else 1 }) { r -> TreeRow(r, Modifier.animateItem(fadeInSpec = null, fadeOutSpec = null), { context.copy(r.path) }) { if (r.dir) files.toggle(r.path) else open(r.path, r.state) } }
    }
}
internal fun LazyListScope.said(text: String, key: String = text) = item(" $key") { Text(text, Modifier.padding(16.dp), style = quiet(15)) }

/** The branch, and the way to what's changed. Nothing in a project without git. */
@Composable private fun GitHead(files: ProjectFiles, changes: () -> Unit) {
    val own = files.git.repos.firstOrNull { it.path.isEmpty() }; val n = files.git.changed
    if (own == null && n == 0) return
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp).padding(bottom = 6.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Box(Modifier.weight(1f)) { if (own != null) Branch(own, 14.5f) }
        if (n > 0) Box(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = changes).heightIn(min = 48.dp), Alignment.Center) {
            Row(Modifier.clip(CircleShape).background(Theme.raised).heightIn(min = 34.dp).padding(horizontal = 14.dp), Arrangement.spacedBy(7.dp), Alignment.CenterVertically) {
                Text(tr("Changed", "Изменения"), style = ui(14, FontWeight.Medium)); Text("$n", style = ui(14, FontWeight.Bold, FileState.Changed.color).figures)
            }
        } else Text(tr("No changes", "Изменений нет"), style = ui(13.5, color = Theme.muted), maxLines = 1)
    }
}

@Composable fun Branch(r: RepoState, size: Float = 13f) = Row(Modifier.semantics(true) { contentDescription = tr("Branch ", "Ветка ") }, Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
    Sign(Glyph.Branch, size - 1, Theme.violet)
    Text(r.branch ?: r.commit?.let { tr("commit $it", "коммит $it") } ?: tr("no commits yet", "коммитов ещё нет"), style = code(size - 1.5f, color = Theme.text.copy(alpha = 0.9f)), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
}

/** M, A, D: not by the color alone. */
@Composable fun StateLetter(s: FileState) { val words = s.words; Text(s.letter, Modifier.widthIn(min = 16.dp).semantics { contentDescription = words }, style = code(13, FontWeight.Medium, s.color)) }

@Composable private fun TreeRow(r: FileRow, modifier: Modifier, copy: () -> Unit, tap: () -> Unit) {
    if (r.more != null) return Box(modifier.fillMaxWidth().heightIn(min = 44.dp).padding(start = (64 + minOf(r.depth, 12) * 18).dp, end = 16.dp), Alignment.CenterStart) { Text(tr("And ${r.more} more, not shown", "И ещё ${r.more}, здесь не показаны"), style = ui(13.5, color = Theme.muted)) }
    val context = LocalContext.current; val turned by animateFloatAsState(if (r.open) 90f else 0f)
    Row(modifier.fillMaxWidth().combinedClickable(!r.out, onLongClickLabel = tr("Copy the path", "Скопировать путь"), onLongClick = copy, onClick = tap).heightIn(min = 46.dp).padding(start = (12 + minOf(r.depth, 12) * 18).dp, end = 16.dp), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Box(Modifier.width(14.dp), Alignment.Center) { if (r.loading) CircularProgressIndicator(Modifier.size(12.dp), Theme.muted, 1.5.dp) else if (r.dir) Sign(Glyph.Right, 10.5, Theme.faint, Modifier.rotate(turned)) }
        Box(Modifier.width(22.dp).alpha(if (r.dim) 0.55f else 1f), Alignment.Center) { Sign(FileIcon.of(r), 14.5, if (r.dir && !r.dim) Theme.violet else Theme.muted) }
        Text(r.name, Modifier.weight(1f), style = ui(15.5, if (r.dir) FontWeight.Medium else FontWeight.Normal, r.state?.color ?: if (r.dim) Theme.faint else Theme.text).gone(r.state), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
        if (!r.repo.isNullOrEmpty()) Row(Modifier.widthIn(max = 150.dp), Arrangement.spacedBy(4.dp), Alignment.CenterVertically) { Sign(Glyph.Branch, 11, Theme.muted); Text(r.repo, style = code(11.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.MiddleEllipsis) }
        if (r.says) { val words = tr("left out of git", "исключено из git"); Text("gitignore", Modifier.border(1.dp, Color.White.copy(alpha = 0.16f), CircleShape).padding(horizontal = 6.dp, vertical = 2.dp).semantics { contentDescription = words }, style = code(10.5, color = Theme.muted)) }
        if (r.out) Text(tr("outside", "вне проекта"), style = ui(12, color = Theme.faint))
        else if (r.dir) { if (r.inside > 0 && r.state == null) { val words = tr("Changed inside: ${r.inside}", "Изменено внутри: ${r.inside}"); Row(Modifier.semantics(true) { contentDescription = words }, Arrangement.spacedBy(5.dp), Alignment.CenterVertically) { Spacer(Modifier.size(6.dp).background(FileState.Changed.color, CircleShape)); Text("${r.inside}", style = ui(12.5, FontWeight.Medium, Theme.muted).figures) } } }
        else if (r.size != null && r.state != FileState.Deleted) Text(FileIcon.size(context, r.size), style = ui(12, color = Theme.faint).figures)
        r.state?.let { StateLetter(it) }
    }
}
private fun androidx.compose.ui.text.TextStyle.gone(s: FileState?) = if (s == FileState.Deleted) copy(textDecoration = TextDecoration.LineThrough) else this

object FileIcon {
    fun of(r: FileRow) = if (r.out) Glyph.Open else if (r.dir) (if (r.repo != null) Glyph.Box else if (r.open) Glyph.OpenFolder else Glyph.Folder) else of(r.name, r.secret)
    fun of(name: String, secret: Boolean = false): Glyph = if (secret) Glyph.Key else when (name.substringAfterLast('.', "").lowercase()) {
        "png", "jpg", "jpeg", "gif", "webp", "heic", "svg", "ico", "icns", "tif", "tiff", "bmp", "avif" -> Glyph.Photo
        "md", "markdown", "txt", "rtf", "doc", "docx", "log", "pdf" -> Glyph.Doc
        "json", "yaml", "yml", "toml", "ini", "xml", "plist", "csv", "tsv", "lock", "conf", "cfg", "xcconfig" -> Glyph.Braces
        "mp4", "mov", "m4v", "webm", "avi", "mkv" -> Glyph.Film
        "mp3", "wav", "m4a", "aac", "ogg", "flac", "caf" -> Glyph.Wave
        "zip", "gz", "tar", "tgz", "xz", "bz2", "7z", "dmg", "jar", "rar", "apk" -> Glyph.Archive
        "ttf", "otf", "woff", "woff2" -> Glyph.Letter
        "sh", "bash", "zsh", "fish", "command", "ps1" -> Glyph.Terminal
        else -> if (Syntax.forPath(name) == null) Glyph.Page else Glyph.Code
    }
    fun size(c: android.content.Context, n: Long): String = Formatter.formatShortFileSize(c, n)
}

/** A file outside the tree: its name, and under it the folder, as far as `under` doesn't say it. */
@Composable fun PathRow(path: String, under: String = "", state: FileState?, secret: Boolean = false, beside: (@Composable () -> Unit)? = null, tap: () -> Unit) {
    val (all, name) = splitPath(path); val folder = if (under.isNotEmpty() && all.startsWith(under)) all.drop(under.length).trimStart('/') else all
    Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = tap).heightIn(min = 50.dp).padding(horizontal = 16.dp, vertical = 8.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Box(Modifier.width(24.dp), Alignment.Center) { Sign(FileIcon.of(name, secret), 14.5, Theme.muted) }
        Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) {
            Text(name, style = ui(15.5, color = state?.color ?: Theme.text).gone(state), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            if (folder.isNotEmpty()) Text(folder, style = ui(12.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.StartEllipsis)
        }
        beside?.invoke()
        if (state != null) StateLetter(state)
    }
}

/** Only what's changed since the last commit, each repository by itself. */
@Composable fun FileChangesPage(store: Store, project: String, back: () -> Unit, go: (Route) -> Unit) {
    val files = remember(store, project) { store.files(project) }; val repos = files.git.repos
    Every(4_000, files) { files.look() }
    WideList(tr("Changed", "Изменения"), back) {
        for (r in repos) if (r.count > 0) {
            if (repos.size > 1) item(" repo ${r.path}") { Row(Modifier.padding(start = 16.dp, end = 16.dp, top = 18.dp, bottom = 4.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) { Text(r.path.ifEmpty { project }, style = ui(14, FontWeight.SemiBold, Theme.muted), maxLines = 1); Branch(r) } }
            items(r.files, { it.path }) { f -> PathRow(f.path, r.path, f.state, f.secret) { go(Route.File(project, f.path, f.state == FileState.Deleted)) } }
            if (r.more > 0) item(" more ${r.path}") { Text(tr("And ${r.more} more, not shown", "И ещё ${r.more}, здесь не показаны"), Modifier.padding(16.dp), style = quiet(13.5)) }
        }
        if (files.git.changed == 0) said(tr("Nothing has changed since the last commit", "С последнего коммита ничего не изменилось"))
    }
}
