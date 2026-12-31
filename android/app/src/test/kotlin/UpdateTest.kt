package ai.semenov.hegemon

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.security.MessageDigest

/** The app puts a newer one in its own place (AppUpdate.kt). */
@OptIn(ExperimentalCoroutinesApi::class)
class UpdateTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend(); private val apk = ByteArray(3_000) { (it * 7).toByte() }; private val dl = "https://lunokod.semenov.ai/dl"
    private val system = object : Installer {
        var yes = true; var good = true; var space = Long.MAX_VALUE; var asks = 0; val put = ArrayList<ByteArray>(); var says: ((String?) -> Unit)? = null
        override fun room(at: File) = space
        override fun fits(apk: File) = good
        override val allowed get() = yes
        override fun ask() { asks++ }
        override fun install(apk: File, failed: (String?) -> Unit) { put += apk.readBytes(); says = failed }
    }
    private fun out(version: String, sum: ByteArray = apk) {
        val sha = MessageDigest.getInstance("SHA-256").digest(sum).joinToString("") { "%02x".format(it) }
        far.shelf["$dl/latest/android.txt"] = "hegemon-android $version $sha ${apk.size} 2026-12-31 0123456789ab\n".toByteArray(); far.shelf["$dl/$version/hegemon-android.apk"] = apk
    }
    private fun test(system: Installer = this.system, body: suspend TestScope.(AppUpdate) -> Unit) = runTest {
        val d = StandardTestDispatcher(testScheduler); val scope = CoroutineScope(d + SupervisorJob())
        try { val u = World(far, Pocket(), Disk(folder.root), scope, { currentTime }, d, d, line = { d }, asksConsent = false, installer = system).update; wait(); body(u) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private val files get() = folder.root.resolve("update").list().orEmpty().toList()

    @Test fun comesInPiecesAndIsInstalled() { out("99.0.1"); far.gives = 1_000; test { u ->
        u.go(); wait(20_000)
        assertEquals(AppUpdate.State.Installing("99.0.1"), u.state); assertTrue(system.put.single().contentEquals(apk))
        assertEquals(listOf(0L, 1_000L, 2_000L), far.reads.filter { it.first.endsWith("apk") }.map { it.second })
        system.says!!(null); wait(); assertEquals("a no: the button again", AppUpdate.State.Ready("99.0.1"), u.state)
        far.reads.clear(); u.finish(); wait(); assertEquals("not loaded twice", 2, system.put.size); assertTrue(far.reads.none { it.first.endsWith("apk") })
        system.says!!("why"); wait(); assertEquals(AppUpdate.State.Failed("why"), u.state)
    } }

    @Test fun waitsForTheYes() { out("99.0.1"); system.yes = false; test { u ->
        u.go(); wait(); assertEquals(AppUpdate.State.Ready("99.0.1"), u.state); assertEquals(0, system.put.size)
        u.finish(); wait(); assertEquals(1, system.asks); u.back(); wait(); assertEquals("still no", 0, system.put.size)
        u.finish(); system.yes = true; u.back(); wait(); assertEquals(1, system.put.size)
        u.back(); wait(6_000); assertEquals("its question was left", AppUpdate.State.Ready("99.0.1"), u.state)
    } }

    /** The window on Linux: a list for several kinds of computers, signed. */
    @Test fun signedList() {
        val put = ArrayList<String>(); val at = "$dl/latest/linux.txt"; val sha = MessageDigest.getInstance("SHA-256").digest(apk).joinToString("") { "%02x".format(it) }; var sorry: String? = null
        val linux = object : Installer {
            override val name = "lunokod-linux-x64"; override val list = "linux.txt"; override val ending = "tar.gz"; override val signed = true; override val allowed = true
            override fun trusts(list: ByteArray, signature: String) = signature == "ours" + list.size
            override fun fits(apk: File) = true
            override fun trouble() = sorry
            override fun install(apk: File, failed: (String?) -> Unit) { put += apk.name }
        }
        val list = "lunokod-linux-arm64 99.0.1 ${"0".repeat(64)} 5 2026-12-31 0123456789ab\nlunokod-linux-x64 99.0.1 $sha ${apk.size} 2026-12-31 0123456789ab\n".toByteArray()
        far.shelf[at] = list; far.shelf["$dl/99.0.1/lunokod-linux-x64.tar.gz"] = apk
        test(linux) { u ->
            fun why() = (u.state as AppUpdate.State.Failed).why
            u.go(); wait(); assertTrue(why(), why().contains("isn't signed")); assertEquals("nothing is loaded", 0, files.size)
            far.shelf["$at.sig"] = "theirs".toByteArray(); u.go(); wait(); assertTrue(why(), why().contains("isn't signed"))
            far.shelf["$at.sig"] = "ours${list.size}".toByteArray(); u.go(); wait(); assertEquals(listOf("99.0.1-${sha.take(16)}.tar.gz"), put); assertEquals(AppUpdate.State.Installing("99.0.1"), u.state)
        }
        sorry = "back again"; test(linux) { u -> assertEquals(AppUpdate.State.Failed("back again"), u.state) }
    }

    /** Android may end the app as the permission is given. */
    @Test fun outlivesTheApp() { out("99.0.1"); system.yes = false; test { u -> u.go(); wait() }; test { u -> assertEquals(AppUpdate.State.Ready("99.0.1"), u.state) } }

    @Test fun whatIsOldGoes() {
        val dir = folder.root.resolve("update").apply { mkdirs() }; val s = "0123456789abcdef"
        for (n in listOf("0.0.1-$s.apk", "99.0.1-$s.apk", "99.0.10-$s.apk", "junk")) dir.resolve(n).writeText("x")
        test { u -> assertEquals(AppUpdate.State.Ready("99.0.10"), u.state); assertEquals(listOf("99.0.10-$s.apk"), files) }
    }

    @Test fun whatCannotBe() { out("99.0.1", ByteArray(3)); test { u ->
        fun why() = (u.state as AppUpdate.State.Failed).why
        u.go(); wait(); assertTrue(why(), why().contains("damaged")); assertEquals(0, files.size)
        out("99.0.1"); system.good = false; u.go(); wait(); assertTrue(why(), why().contains("another key")); assertEquals(0, files.size)
        system.good = true; system.space = 1_000_000; u.go(); wait(); assertTrue(why(), why().contains("50 MB more"))
        out(AppVersion.number); u.go(); wait(); assertTrue(why(), why().contains("no newer version"))
        far.shelf.clear(); u.go(); wait(); assertTrue(why(), why().contains("no newer version"))
        far.online = false; u.go(); wait(); assertEquals(RelayError.NoInternet().text, why()); assertEquals(0, system.put.size)
    } }
}
