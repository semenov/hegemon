package ai.semenov.hegemon

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class DeskTest {
    @get:Rule val dir = TemporaryFolder()
    private fun keys(n: PushNote, words: Boolean = true, room: Int = 3, types: Boolean = false) = DeskNotes.buttons(n, words, room, types).filterIndexed { i, _ -> i % 2 == 0 }

    @Test fun aNotificationHasTheButtonsThatFit() {
        val pick = PushNote("shop", "Which?", chat = "c", `do` = "pick", to = "x", picks = listOf("Red", "Blue"))
        assertEquals(listOf("pick:0", "pick:1"), keys(pick))
        assertEquals(listOf("pick:0", "pick:1", "inline-reply"), keys(pick, types = true))
        // A part of the answers would mislead
        assertEquals(emptyList<String>(), keys(pick.copy(picks = listOf("1", "2", "3", "4"))))
        // Words go to an agent only once the person has agreed to that; a permission is none
        assertEquals(emptyList<String>(), keys(pick, words = false, types = true))
        assertEquals(listOf("allow", "deny"), keys(pick.copy(`do` = "allow", picks = emptyList()), words = false, types = true))
        assertEquals(emptyList<String>(), keys(PushNote("shop", "Done", chat = "c"), types = true))
    }

    @Test fun aButtonSaysWhatItStandsFor() {
        val n = PushNote("shop", "Which?", chat = "c", `do` = "pick", to = "x", picks = listOf("Red", "Blue"))
        assertEquals(1 to "Blue", DeskNotes.answer(n, "pick:1").let { it!!.pick to it.text })
        assertNull(DeskNotes.answer(n, "pick:2"))
        assertNull(DeskNotes.answer(n, "settings"))
        assertEquals(false, DeskNotes.answer(n, "deny")!!.allow)
        assertEquals("a &lt;b&gt; &amp;amp;", DeskNotes.escaped("a <b> &amp;"))
    }

    @Test fun anInstalledOneIsStartedByTheNameThatStays() {
        val one = dir.newFolder("0.1.0"); val two = dir.newFolder("0.1.1")
        assertEquals("$one/lunokod", AtLogin.command(one))
        java.nio.file.Files.createSymbolicLink(dir.root.toPath().resolve("current"), one.toPath())
        assertEquals("${dir.root}/current/lunokod", AtLogin.command(one))
        assertEquals("$two/lunokod", AtLogin.command(two))
    }

    @Test fun startsWithTheSystem() {
        val at = AtLogin(dir.root, "/home/me/.local/share/lunokod/lunokod")
        assertFalse(at.on)
        at.on = true
        assertTrue(at.on)
        val f = dir.root.resolve("lunokod.desktop")
        assertTrue("Exec=\"/home/me/.local/share/lunokod/lunokod\" --hidden" in f.readLines())
        // Put elsewhere since
        AtLogin(dir.root, "/opt/lunokod/lunokod").follow()
        assertTrue("Exec=\"/opt/lunokod/lunokod\" --hidden" in f.readLines())
        // Off in the desktop's own settings, and it stays so
        f.writeText(f.readText().replace("enabled=true", "enabled=false"))
        assertFalse(at.on)
        at.follow()
        assertFalse(at.on)
        at.on = true; at.on = false
        assertFalse(f.exists())
        assertFalse(AtLogin(dir.root, null).can)
        assertEquals("\"/a b/\\\\\$x%%\"", AtLogin.quoted("/a b/\$x%"))
    }
}
