package ai.semenov.hegemon

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.ByteArrayOutputStream
import java.security.GeneralSecurityException

/** A project's files and what a task changed: the tree, the sheet of code, a change in lines, a file that comes whole. */
@OptIn(ExperimentalCoroutinesApi::class)
class FilesTest {
    private fun f(name: String) = FileEntry(name, size = 1); private fun d(name: String) = FileEntry(name, dir = true)

    @Test fun tree() {
        val git = GitStates(listOf(RepoState(branch = "main", files = listOf(ChangedFile("src/a.kt"), ChangedFile("src/old/b.kt", FileState.Deleted), ChangedFile("c.md", FileState.Added)))))
        val folders = mapOf("" to listOf(d("src"), f("c.md")), "src" to listOf(d("lib"), f("a.kt")))
        val rows = FileTree.rows(folders, mapOf("" to 3), setOf("src", "src/old", "src/lib"), git)
        assertEquals("src,src/lib,src/old,src/old/b.kt,src/a.kt,c.md,/*", rows.joinToString(",") { it.id })
        assertEquals(2, rows[0].inside); assertTrue("asked for", rows[1].loading)
        // A folder that's gone with its files isn't waited for
        assertEquals(FileState.Deleted, rows[2].state); assertFalse(rows[2].loading); assertEquals(FileState.Deleted, rows[3].state)
        assertEquals(FileState.Added, rows[5].state); assertEquals(3, rows[6].more)
        assertEquals(listOf("", "a", "a/b"), FileTree.seen(setOf("a/b", "a", "x/y")))
    }

    @Test fun sheet() {
        val s = CodeSheet.of("a\n\tb\n" + "x".repeat(4100) + "\n", null, listOf(LineMark(2), LineMark(0, 0, FileState.Deleted)))
        assertEquals(3, s.count); assertEquals(listOf(1, 2, 3, null, null), s.lines.map { it.number })
        assertEquals("    b\n", s.lines[1].text.text); assertEquals(FileState.Changed, s.lines[1].state); assertTrue(s.lines[0].cutAbove)
        assertEquals("what's copied is the file", "x".repeat(4100) + "\n", s.lines.drop(2).joinToString("") { it.text.text })
        // The place that's read stays when lines come before it
        val was = CodeSheet.of("1\n2\n3\n4\n5", null); val now = CodeSheet.of("1\nnew\n2\n3\n4\n5", null)
        assertEquals(0, now.moved(0, was)); assertEquals(4, now.moved(3, was))
    }

    @Test fun change() {
        val raw = "@@ -1,2 +1,2 @@\n one\n-/* two\n+two = 2\n@@ -20,1 +20,2 @@ func b()\n val x = 1\n+val y = \"s\"\n\\ No newline at end of file\n=\n@@ -40 +41 @@\n-z\n"
        val s = Diff.sheet(raw, Syntax.forPath("a.kt"), "Later")
        assertEquals(listOf("one", "/* two", "two = 2", "func b()", "val x = 1", "val y = \"s\"", "Later", "", "z"), s.lines.map { it.text.text.trimEnd('\n') })
        assertEquals(listOf(1, 2, 2, null, 20, 21, null, null, 40), s.lines.map { it.number })
        assertEquals(listOf(DiffKind.Same, DiffKind.Removed, DiffKind.Added, DiffKind.Gap, DiffKind.Same, DiffKind.Added, DiffKind.Note, DiffKind.Gap, DiffKind.Removed), s.lines.map { it.diff })
        // The comment that was taken out colors itself, not what's there now
        fun kinds(i: Int) = s.lines[i].text.spanStyles.map { it.item }
        assertEquals(listOf(Syntax.Kind.Comment.style), kinds(1)); assertTrue(Syntax.Kind.Comment.style !in kinds(2)); assertTrue(Syntax.Kind.Keyword.style in kinds(4)); assertTrue(Syntax.Kind.Text.style in kinds(5))
    }

    @Test fun stream() {
        val key = ByteArray(32) { 4 }; val plain = ByteArray(200_001) { (it * 7).toByte() }; val sealed = Crypto.seal(plain, key)
        val out = ByteArrayOutputStream(); Crypto.open(sealed.inputStream(), out, key); assertTrue(plain.contentEquals(out.toByteArray()))
        sealed[100_000] = (sealed[100_000] + 1).toByte()
        for (bad in listOf(sealed, ByteArray(5), sealed.copyOf(20))) assertTrue(try { Crypto.open(bad.inputStream(), ByteArrayOutputStream(), key); false } catch (_: GeneralSecurityException) { true })
    }

    // With a computer

    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    private var takes: (String) -> String? = { null }

    private fun test(body: suspend TestScope.(Store) -> Unit) = runTest {
        far.answer = { w, m -> when (val p = m.text("path")!!) { "/chats" -> 200 to "{}".also { w.say("""{"t":"list","rev":1,"chats":[{"id":"a","project":"atlas"}]}""") }; "/api/projects" -> 200 to "[]"; else -> 200 to (takes(p) ?: """{"ok":true}""") } }
        Disk(folder.root).save(Disk.Computers(listOf(far.paired), far.id))
        val d = StandardTestDispatcher(testScheduler); val scope = CoroutineScope(d + SupervisorJob())
        val all = Computers(World(far, pocket, Disk(folder.root), scope, { currentTime }, d, d, line = { d }, passed = folder.newFolder("passed"), asksConsent = false)) { "Anna's phone" }
        all.start(); runCurrent()
        try { body(all.current!!) } finally { scope.cancel() }
    }

    @Test fun long() = test { s ->
        takes = { p -> if ("since=" in p) """{"rev":"2","kind":"text","text":"new ","next":4,"size":9}""" else if ("from=4" in p) (if ("rev=2" in p) """{"text":"file","rev":"2"}""" else """{"changed":true}""") else """{"rev":"1","kind":"text","text":"old ","next":4,"size":8}""" }
        val f = OpenedFile(s, "atlas", "notes/a.md"); f.load(); assertEquals("old ", f.text)
        takes.let { was -> takes = { p -> if (p.contains("from=4") && !p.contains("rev=2")) """{"text":"file","rev":"1"}""" else was(p) } }
        f.loadNext(); assertEquals("old file", f.text); assertNull(f.next)
        // It changed meanwhile: as much of the new one as was read
        f.load(); assertEquals("new file", f.text); assertEquals(1, f.updates)
        assertEquals("notes/img/a b.png", f.near("./img/a%20b.png#x")); assertEquals("x.md", f.near("../x.md")); assertEquals("top.md", f.near("/top.md"))
    }

    @Test fun whole() = test { s ->
        val key = ByteArray(32) { 6 }; far.files["https://r/1"] = Crypto.seal("the file".toByteArray(), key)
        takes = { p -> if ("/raw?" in p) """{"url":"https://r/1","key":"${key.base64()}","token":"t","del_token":"d","name":"../a/b.pdf"}""" else null }
        val f = OpenedFile(s, "atlas", "b.pdf").file(); runCurrent()
        assertEquals("the file", f.readText()); assertEquals("..-a-b.pdf", f.name); assertEquals(listOf("https://r/1 d"), far.deleted)
        // Another key: nothing of it is left
        far.files["https://r/1"] = Crypto.seal("evil".toByteArray(), ByteArray(32))
        assertTrue(try { OpenedFile(s, "atlas", "b.pdf").file(); false } catch (_: RelayError) { true })
        assertEquals(1, folder.root.resolve("passed").listFiles()!!.size)
    }

    @Test fun ofATask() = test { s ->
        takes = { p -> if ("taskchanges" in p) """{"parts":[{"files":[{"path":"a.kt","state":"added","add":3},{"path":"b.kt","state":"changed","add":1,"del":2}]},{"repo":"site","branch":"x","files":[{"path":"c","state":"new one"}],"more":2}]}"""
            else if ("from=" in p) """{"changed":true}""" else if ("taskfile" in p) """{"kind":"text","rev":"1","text":"+a\n","next":3}""" else null }
        val c = TaskChanges(s, "a", "t"); c.load()
        assertEquals(5, c.count); assertEquals(4, c.add); assertEquals(2, c.del); assertEquals(listOf("a.kt", "b.kt", "c"), c.all.map { it.second.path })
        val o = OpenedChange(c, c.all[2].first, c.all[2].second); o.load(); assertEquals("+a\n", o.text)
        assertTrue(far.asked.any { it.text("path")!!.let { p -> "repo=site" in p && "branch=x" in p } })
        o.loadNext(); assertEquals("asked anew: the task went on", "+a\n", o.text)
        assertTrue(Todo("t", stage = "done", work = Todo.Work(listOf(Todo.Part()))).canUndo); assertFalse(Todo("t", stage = "done", work = Todo.Work(listOf(Todo.Part(branch = "x")))).canUndo)
    }
}
