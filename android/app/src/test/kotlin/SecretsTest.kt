package ai.semenov.hegemon

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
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
import kotlinx.serialization.json.JsonObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

/** Secrets: their names, those with a message, the cards. */
@OptIn(ExperimentalCoroutinesApi::class)
class SecretsTest {
    @get:Rule val folder = TemporaryFolder()
    private val far = Pretend()
    private val pocket = Pocket().also { it.all[far.id] = ByteArray(32) { 3 }; far.devices += Crypto.publicKey(ByteArray(32) { 3 }).base64() }
    private var takes: ((JsonObject) -> Pair<Int, String>?)? = null
    private val disk get() = Disk(folder.root)
    private lateinit var world: World
    private val asked = """{"id":"n-1","kind":"notice","text":"The agent needs the key API_KEY.","input":{"happened":"The shop's bank wants it.","secret":{"kind":"ask","name":"API_KEY","shared":true}}}"""

    private fun serve(w: Pretend.Wire, m: JsonObject): Pair<Int, String>? = when (m.text("path")) {
        "/chats" -> 200 to "{}".also { w.say("""{"t":"list","rev":1,"chats":[{"id":"a","project":"p"}]}""") }
        "/chats/a" -> 200 to "{}".also { if (m.text("method") == "SUB") w.say("""{"t":"snap","chat":"a","seq":5,"items":[$asked],"state":{},"meta":{"id":"a","project":"p","questions":[{"id":"n-1","text":"A key is needed: API_KEY"}]}}""") }
        "/api/projects" -> 200 to """[{"name":"p"}]"""
        else -> takes?.invoke(m) ?: (200 to """{"ok":true,"id":"new"}""")
    }
    private fun test(body: suspend TestScope.(Store) -> Unit) = runTest {
        far.answer = ::serve; disk.save(Disk.Computers(listOf(far.paired), far.id))
        val d = StandardTestDispatcher(testScheduler); val scope = CoroutineScope(d + SupervisorJob())
        world = World(far, pocket, disk, scope, { currentTime }, d, d, line = { d }, asksConsent = false)
        val all = Computers(world) { "Anna's phone" }
        try { all.start(); wait(); body(all.current!!) } finally { scope.cancel(); runCurrent() }
    }
    private fun TestScope.wait(ms: Long = 100) { advanceTimeBy(ms); runCurrent() }
    private fun TestScope.opened(s: Store) = s.chat("a").also { s.enter(it); wait() }
    private fun bodies(path: String) = far.asked(path).map { it.obj("body")!! }
    private fun written() = folder.root.walkTopDown().filter { it.isFile }.map { it.readText(Charsets.ISO_8859_1) }.toList()
    private fun item(json: String) = wire.parseToJsonElement(json).read(Item.serializer())!!

    @Test fun whatAnAgentCallsIt() {
        for ((typed, name) in listOf("Telegram bot token" to "TELEGRAM_BOT_TOKEN", "  TELEGRAM_BOT_TOKEN " to "TELEGRAM_BOT_TOKEN", "токен Телеграма" to "TOKEN_TELEGRAMA", "Почтовый пароль" to "POCTOVYJ_PAROL",
            "Clé d’été" to "CLE_D_ETE", "2fa code" to "_2FA_CODE", "—" to "", "" to "", "a--b" to "A_B", "don't" to "DONT")) assertEquals(typed, name, SecretName.of(typed))
        for (typed in listOf("電報機器人", "パスワード", "비밀번호", "x".repeat(200))) { assertTrue(typed, Regex("[A-Z_][A-Z0-9_]{0,63}").matches(SecretName.of(typed))); assertEquals(SecretName.of(typed), SecretName.of(typed)) }
    }

    @Test fun whoseItIs() {
        val all = wire.parseToJsonElement("""[{"id":"1","name":"B","project":"shop","title":"shop"},{"id":"2","shared":true},{"id":"3","project":"topic/x","title":"Trip"},{"id":"4","title":"gone"}]""").readRows(SecretRow.serializer())
        fun ids(project: String?) = SecretGroup.of(all, project).map { g -> g.rows.map { it.id } }
        assertEquals(listOf(listOf("1"), listOf("2")), ids("shop")); assertEquals(listOf(listOf("3"), listOf("2")), ids("topic/x")); assertEquals(listOf(emptyList(), listOf("2")), ids("other"))
        assertEquals(listOf(listOf("2"), listOf("4"), listOf("1"), listOf("3")), ids(null))
    }

    @Test fun cards() {
        val ask = item(asked); assertTrue(ask.secretCard!!.asks && ask.secretCard!!.shared); assertEquals("q/a/n-1", InboxEntry.id("a", ask))
        val give = item("""{"id":"n-2","kind":"notice","state":"important","input":{"secret":{"kind":"give","name":"upload.p12","path":"/x/upload.p12","size":5}}}""")
        assertTrue(give.secretCard!!.isFile); assertEquals("n/a/n-2", InboxEntry.id("a", give))
        assertNull(item("""{"id":"n-3","kind":"notice","input":{"secret":{"kind":"later","name":"X"}}}""").secretCard); assertNull(item("""{"id":"n-4","kind":"notice","text":"x"}""").secretCard)
        for ((sent, name) in listOf("../../upload.p12" to "upload.p12", ".." to "file", "" to "file", "a\\b.txt" to "b.txt", "/" to "file")) assertEquals(name, fileName(sent))
        assertEquals("a secret a secret", "${Hidden("value")} ${Hidden("value", true)}")
    }

    @Test fun whatACardHolds() = test { s ->
        takes = { m -> when (m.text("path")) { "/api/chats/a/secret?item=n-2" -> 200 to """{"value":"s3cret"}"""; "/api/chats/a/secret?item=n-5" -> 200 to """{"name":"../k.pem","data":"${"pem".toByteArray().base64()}"}"""; else -> null } }
        var words: Held? = null; var file: Held? = null
        s.act { words = given("a", "n-2"); file = given("a", "n-5") }; wait()
        assertEquals("s3cret", (words as Held.Words).value); assertEquals("k.pem" to "pem", (file as Held.File).let { it.name to String(it.data) })
        assertFalse(written().any { "s3cret" in it })
    }

    @Test fun someForAllProjects() = test { s ->
        val c = opened(s); c.field.state.setTextAndPlaceCursorAtEnd("keys"); c.field.addSecret("one"); c.field.addSecret("two", shared = true); c.send(); wait()
        val m = bodies("/api/chats/a/messages").single(); assertEquals("""["one","two"]""", m["secrets"].toString()); assertEquals("[1]", m["shared_secrets"].toString())
        c.field.state.setTextAndPlaceCursorAtEnd("more"); c.field.addSecret("three"); c.send(); wait()
        assertNull(bodies("/api/chats/a/messages").last()["shared_secrets"])
    }

    @Test fun aKeyGoesOnce() = test { s ->
        val c = opened(s); val box = c.model.boxes.single(); val gift = s.gift("q/a/n-1", true); var no = true
        assertTrue(c.model.open(box) != null); assertTrue(gift === s.gift("q/a/n-1", false))
        takes = { m -> if (m.text("path") == "/api/secrets/given") (if (no) 500 to """{"error":"Not now"}""" else 200 to "{}") else null }
        fun give() { gift.give(Engine.Claude, everywhere = false) { c.model.answered("n-1", it) }; wait() }
        gift.value = "  k-123 "; give()
        assertTrue(gift.error != null && !gift.done && !gift.going); assertTrue("it's asked for again", c.model.open(box) != null); assertEquals("  k-123 ", gift.value)
        no = false; give()
        val sent = bodies("/api/secrets/given"); assertEquals(2, sent.size); assertEquals(sent[0], sent[1]); assertEquals("k-123", sent[0].text("value")); assertEquals("true", sent[0]["shared"].toString()); assertEquals("q/a/n-1", sent[0].text("entry"))
        assertTrue(gift.done && gift.value.isEmpty() && c.model.open(box) == null)
        give(); assertEquals(2, bodies("/api/secrets/given").size)
        assertFalse(written().any { "k-123" in it })
    }

    @Test fun anotherKeyIsAnotherTry() = test { s ->
        val gift = s.gift("q/a/n-1", false); takes = { m -> if (m.text("path") == "/api/secrets/given") 500 to """{"error":"Not now"}""" else null }
        for (v in listOf("one", "two")) { gift.value = v; gift.give(Engine.Claude, everywhere = true); wait() }
        val sent = bodies("/api/secrets/given"); assertTrue(sent[0].text("client_id") != sent[1].text("client_id")); assertEquals("true", sent[1]["shared"].toString())
    }
}
