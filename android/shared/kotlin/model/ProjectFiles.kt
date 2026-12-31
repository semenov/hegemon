package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import java.io.File
import java.util.Locale

// A project's files, to look at (docs/files.md, ProjectFiles.swift): the folders that are open, and what git says of what's in them.

@Serializable data class FileEntry(
    val name: String, val dir: Boolean = false, val size: Long? = null,
    /** Git leaves it out. */
    val ignored: Boolean = false,
    /** By its name somebody else's code or a build. */
    val quiet: Boolean = false,
    /** Keys: shown only when asked for apart. */
    val secret: Boolean = false,
    /** A link that leads out of the project. */
    val out: Boolean = false,
)

@Serializable enum class FileState(val letter: String) {
    @SerialName("changed") Changed("M"), @SerialName("added") Added("A"), @SerialName("deleted") Deleted("D"), @SerialName("conflict") Conflict("!");

    /** Git's own colors, here and nowhere else in the app (docs/files.md). */
    val color: Color get() = when (this) { Changed -> Theme.yellow; Added -> Theme.green; Deleted -> Theme.red; Conflict -> Theme.attention }
    val words get() = when (this) { Changed -> tr("changed", "изменён"); Added -> tr("new", "новый"); Deleted -> tr("deleted", "удалён"); Conflict -> tr("conflict", "конфликт") }
}

@Serializable data class ChangedFile(val path: String, val state: FileState = FileState.Changed, val secret: Boolean = false)
@Serializable data class RepoState(val path: String = "", val branch: String? = null, /** When it's on no branch. */ val commit: String? = null, val files: List<ChangedFile> = emptyList(), val more: Int = 0) {
    val count get() = files.size + more
}

/** A line of the tree. */
@Immutable data class FileRow(
    val path: String, val name: String, val depth: Int = 0, val dir: Boolean = false, val open: Boolean = false,
    /** It's open, and what's in it is on its way. */
    val loading: Boolean = false, val size: Long? = null,
    /** Left out of git, itself or with the folder it's in. */
    val ignored: Boolean = false,
    /** Where that begins: the mark is there alone. */
    val says: Boolean = false, val dim: Boolean = false, val secret: Boolean = false, val out: Boolean = false, val state: FileState? = null,
    /** Changed files in the folder. */
    val inside: Int = 0,
    /** The folder is a repository of its own: its branch. */
    val repo: String? = null,
    /** "And 300 more": not a file. */
    val more: Int? = null,
) { val id get() = if (more == null) path else "$path/*" }

/** The path as its folder and its name. */
fun splitPath(p: String) = p.lastIndexOf('/').let { if (it < 0) "" to p else p.substring(0, it) to p.substring(it + 1) }
/** The folders above it, the nearest first. */
private fun above(path: String) = generateSequence(splitPath(path).first) { splitPath(it).first }.takeWhile { it.isNotEmpty() }

/** What git says, turned to what a tree asks. */
class GitStates(val repos: List<RepoState> = emptyList()) {
    val states = HashMap<String, FileState>()
    /** How many changed files are in a folder, however deep. */
    val inside = HashMap<String, Int>()
    /** Gone files (and folders that were only of such) by the folder they were in; true: a folder. */
    val ghosts = HashMap<String, HashMap<String, Boolean>>()
    val branches = repos.filter { it.path.isNotEmpty() }.associate { it.path to (it.branch ?: it.commit ?: "") }
    val changed = repos.sumOf { it.count }

    init {
        for (f in repos.flatMap { it.files }) {
            states[f.path] = f.state
            var (up, name) = splitPath(f.path); var dir = false
            while (true) {
                if (f.state == FileState.Deleted) ghosts.getOrPut(up) { HashMap() }.let { if (it[name] != true) it[name] = dir }
                if (up.isEmpty()) break
                inside[up] = (inside[up] ?: 0) + 1
                splitPath(up).let { up = it.first; name = it.second }
                dir = true
            }
        }
    }
}

object FileTree {
    private val order = compareByDescending<FileEntry> { it.dir }.thenBy { it.name.lowercase(Locale.ROOT) }.thenBy { it.name }

    fun rows(folders: Map<String, List<FileEntry>>, more: Map<String, Int>, open: Set<String>, git: GitStates): List<FileRow> {
        val out = ArrayList<FileRow>()
        fun add(folder: String, depth: Int, ignored: Boolean, dim: Boolean) {
            val here = folders[folder]; var all = here.orEmpty(); val ghosts = git.ghosts[folder]; var gone = emptySet<String>()
            // What's gone from the disk stands where it was
            if ((here != null || depth > 0) && ghosts != null) {
                gone = ghosts.keys - all.mapTo(HashSet()) { it.name }
                if (gone.isNotEmpty()) all = (all + gone.map { FileEntry(it, dir = ghosts[it] == true) }).sortedWith(order)
            }
            for (e in all) {
                val path = if (folder.isEmpty()) e.name else "$folder/${e.name}"; val lost = e.dir && e.name in gone; val opened = e.dir && path in open
                val r = FileRow(path, e.name, depth, e.dir, opened, opened && path !in folders && !lost, e.size, ignored || e.ignored, !ignored && e.ignored, dim || ignored || e.ignored || e.quiet, e.secret, e.out,
                    if (lost) FileState.Deleted else git.states[path], if (e.dir) git.inside[path] ?: 0 else 0, git.branches[path])
                out += r
                if (opened) add(path, depth + 1, r.ignored && r.repo == null, r.dim)
            }
            more[folder]?.let { out += FileRow(folder, "", depth, dim = true, more = it) }
        }
        add("", 0, ignored = false, dim = false)
        return out
    }

    /** Those open whose folders above are open too, the top one first. */
    fun seen(open: Set<String>) = listOf("") + open.filter { p -> above(p).all { it in open } }.sorted()
}

/** One project's tree. It stays while the app runs; what's open in it is remembered on the phone. */
class ProjectFiles(private val store: Store, val project: String, open: Set<String>, private val keep: (Set<String>) -> Unit) {
    private var folders = emptyMap<String, List<FileEntry>>(); private var more = emptyMap<String, Int>()
    private var open = open
    var git by mutableStateOf(GitStates()); private set
    var rows by mutableStateOf(emptyList<FileRow>()); private set
    var problem by mutableStateOf<String?>(null); private set
    var loaded by mutableStateOf(false); private set
    private var treeRev = ""; private var gitRev = ""
    /** One question at a time; one that came meanwhile is asked after it. */
    private var asking = false; private var again = false

    private val at = "/api/projects/" + encoded(project)

    fun toggle(path: String) {
        open = if (path in open) open - path else open + path
        keep(open); build()
        if (path in open) store.quietly { loadTree() }
    }

    @Serializable private class Folder(val path: String = "", val gone: Boolean = false, val entries: List<FileEntry> = emptyList(), val more: Int = 0)
    @Serializable private class Tree(val rev: String = "", val same: Boolean = false, val folders: List<Folder> = emptyList())
    @Serializable private class Changes(val rev: String = "", val same: Boolean = false, val wait: Boolean = false, val repos: List<RepoState>? = null)

    suspend fun loadTree() {
        if (asking) { again = true; return }
        asking = true
        try { do {
            again = false
            try {
                val a = store.call("GET", "$at/files?" + FileTree.seen(open).take(300).joinToString("&") { "path=" + encoded(it) } + "&rev=" + encoded(treeRev), timeout = 30_000).read(Tree.serializer()) ?: throw RelayError.Protocol("no files")
                problem = null; treeRev = a.rev
                if (!a.same) { val there = a.folders.filter { !it.gone }; folders = there.associate { it.path to it.entries }; more = there.filter { it.more > 0 }.associate { it.path to it.more }; build() }
                loaded = true
            } catch (e: RelayError) { problem = e.shown } catch (e: ServerError) { problem = e.shown }
        } while (again) } finally { asking = false }
    }

    suspend fun loadChanges() {
        val a = try { store.call("GET", "$at/changes?rev=" + encoded(gitRev), timeout = 30_000).read(Changes.serializer()) ?: return } catch (_: RelayError) { return } catch (_: ServerError) { return }
        gitRev = a.rev
        if (a.same || a.wait && a.repos == null) return
        git = GitStates(a.repos.orEmpty()); build()
    }

    /** While a page of the files is on the screen: agents change them meanwhile. */
    suspend fun look() { if (store.connection == Connection.Online) { loadTree(); loadChanges() } }

    private fun build() { rows = FileTree.rows(folders, more, open, git) }

    @Serializable data class Found(val path: String, val secret: Boolean = false)
    @Serializable class Finds(val files: List<Found> = emptyList(), val more: Boolean = false)
    /** Null if it couldn't be asked. */
    suspend fun find(q: String): Finds? = try { store.call("GET", "$at/find?q=" + encoded(q), timeout = 30_000).read(Finds.serializer()) } catch (_: RelayError) { null } catch (_: ServerError) { null }
}

// One file

@Serializable data class LineMark(val from: Int = 0, val lines: Int = 1, val state: FileState = FileState.Changed)
@Serializable data class FilePart(
    val name: String = "", val kind: String? = null, val type: String? = null, val size: Long = 0, val rev: String = "", val same: Boolean = false, val changed: Boolean = false,
    val text: String? = null, val next: Long? = null, val data: String? = null, val marks: List<LineMark> = emptyList(),
)

/** A file as it's opened: the text in parts as it's scrolled, a picture whole, anything else as a file. */
class OpenedFile(private val store: Store, val project: String, val path: String, /** Gone from the disk: as in the last commit. */ val was: Boolean = false) {
    var part by mutableStateOf<FilePart?>(null); private set
    var text by mutableStateOf(""); private set
    var next by mutableStateOf<Long?>(null); private set
    var problem by mutableStateOf<String?>(null); private set
    var picture by mutableStateOf<ByteArray?>(null); private set
    /** Counts how often it changed under the reader's eyes. */
    var updates by mutableStateOf(0); private set
    /** The one with keys, asked for. */
    private var unlocked = false
    private var busy = false

    val name get() = splitPath(path).second
    private val at = "/api/projects/" + encoded(project)
    private val query get() = "path=" + encoded(path) + (if (unlocked) "&open=1" else "") + if (was) "&was=1" else ""
    private suspend fun ask(more: String) = store.call("GET", "$at/file?$query$more", timeout = 60_000).read(FilePart.serializer()) ?: throw RelayError.Protocol("no file")

    fun unlock() { unlocked = true; part = null; store.quietly { load() } }

    /** The first time, and then whether it's as it was; `whole`: also when it is (the commit under it is another, and so the lines' marks). */
    suspend fun load(whole: Boolean = false) {
        if (busy) return
        busy = true
        try {
            val p = ask(if (part == null || whole) "" else "&since=" + encoded(part!!.rev))
            problem = null
            if (p.same) return
            // As much as was here, so the place that's read stays
            val t = StringBuilder(p.text.orEmpty()); var n = p.next
            while (p.kind == "text" && t.length < text.length) {
                val more = ask("&from=${n ?: break}&rev=" + encoded(p.rev))
                if (more.changed) return // again, at the next look
                t.append(more.text.orEmpty()); n = more.next
            }
            val had = part
            if (had != null && had.rev != p.rev && had.kind != "secret") updates++
            picture = p.data?.let { try { it.base64() } catch (_: IllegalArgumentException) { null } }
            text = t.toString(); next = n; part = p.copy(text = null, data = null)
        } catch (e: RelayError) { problem = e.shown } catch (e: ServerError) { problem = e.shown } finally { busy = false }
    }

    suspend fun loadNext() {
        val from = next ?: return; val rev = part?.rev ?: return
        if (busy) return
        busy = true
        val p = try { ask("&from=$from&rev=" + encoded(rev)) } catch (_: RelayError) { return } catch (_: ServerError) { return } finally { busy = false }
        if (p.changed) return load()
        text += p.text.orEmpty(); next = p.next
    }

    /** The file itself, to open in another program or to share. A text that's here whole doesn't go through the relay. */
    suspend fun file(): File = if (part?.kind == "text" && next == null) store.passed.put(name) { it.write(text.toByteArray()) } else store.passed.get("$at/raw?$query")

    /** A path written in this file, as one in the project. */
    fun near(src: String): String {
        val s = (if ('%' in src) try { java.net.URLDecoder.decode(src.replace("+", "%2B"), "UTF-8") } catch (_: IllegalArgumentException) { src } else src).substringBefore('#').substringBefore('?').replace(Regex(":\\d+(?:-\\d+)?(?::\\d+)?$"), "") // a line, main.go:12
        val parts = if (s.startsWith("/")) ArrayList() else ArrayList(splitPath(path).first.split('/').filter { it.isNotEmpty() })
        for (p in s.split('/')) when (p) { "", "." -> {}; ".." -> parts.removeLastOrNull(); else -> parts += p }
        return parts.joinToString("/")
    }

    companion object {
        /** A picture shown in a document of the project. */
        suspend fun picture(store: Store, project: String, path: String): ByteArray {
            val f = OpenedFile(store, project, path); f.load()
            return f.picture ?: throw PictureTrouble(f.problem ?: tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может"))
        }
    }
}

/**
 * Files that came from the computer whole, to open in another app or to share: each in a folder of its own in the cache, where Android takes them when it
 * needs room, and we an hour later.
 */
class Passed(private val store: Store, private val world: World) {
    /** Being fetched: its name, for the word on the screen. */
    var getting by mutableStateOf<String?>(null)

    suspend fun put(name: String, write: (java.io.OutputStream) -> Unit): File = kotlinx.coroutines.withContext(world.io) {
        val all = world.passed; val now = System.currentTimeMillis()
        all.listFiles().orEmpty().filter { now - it.lastModified() > 3_600_000 }.forEach { it.deleteRecursively() }
        val dir = File(all, java.util.UUID.randomUUID().toString()); dir.mkdirs()
        val safe = name.replace('/', '-').replace('\u0000', '-').takeLast(120).ifEmpty { "file" }.let { if (it == "." || it == "..") "file" else it }
        File(dir, safe).also { f -> try { f.outputStream().use(write) } catch (e: RelayError) { dir.deleteRecursively(); throw e } catch (e: java.io.IOException) { dir.deleteRecursively(); Log.add("couldn't keep a file: ${e.brief}"); throw RelayError.Refused(tr("There's no room on this device for the file", "На этом устройстве нет места для файла")) } }
    }

    /** One the computer has put in the relay's store, or gives itself in the same network, sealed: fetched, opened, and deleted there. */
    suspend fun get(path: String): File = try { once(path) } catch (e: RelayError) { if (e.passes) once(path) else throw e }

    private suspend fun once(path: String): File = store.holding {
        val r = store.call("GET", path, timeout = 300_000) as? JsonObject
        val url = r?.text("url"); val token = r?.text("token"); val key = r?.bytes("key"); val name = r?.text("name")
        if (url == null || token == null || key == null || name == null) throw RelayError.Refused(trc("The Mac sent no file", "Мак не прислал файл"))
        val sealed = File(world.passed.apply { mkdirs() }, java.util.UUID.randomUUID().toString() + ".sealed")
        try {
            val status = world.net.fetch(url, token, sealed)
            if (status != 200) throw RelayError.Refused(tr("Couldn't get the file", "Не удалось получить файл"))
            r.text("del_token")?.let { d -> store.quietly { world.net.delete(url, d) } }
            put(name) { out -> try { sealed.inputStream().use { Crypto.open(it, out, key) } } catch (_: java.security.GeneralSecurityException) { throw RelayError.Protocol("a file that isn't the computer's") } }
        } finally { sealed.delete() }
    }
}
