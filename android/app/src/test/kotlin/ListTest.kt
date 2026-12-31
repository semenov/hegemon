package ai.semenov.hegemon

import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

private fun strings(o: JsonObject, key: String) = o.list(key)!!.map { (it as JsonPrimitive).content }
fun parse(s: String) = s.toByteArray().json()!!

class ListTest {
    private val first = example("list")
    private val next = example("list_change")
    private val list = ListState.of(first.obj("message")!!)!!

    @Test fun listAndItsChange() {
        val shows = first.obj("shows")!!
        assertEquals(strings(shows, "chats"), list.chats.rows.map { it.id })
        assertEquals(strings(shows, "tasks"), list.tasks.rows.map { it.id })
        assertEquals("codex", list.chats.rows.last().engine)
        assertEquals(Attention(waiting = 3, unread = 1, working = 0), list.attention)
        val then = list.changed(next.obj("message")!!)!!
        assertEquals(strings(next.obj("shows")!!, "chats"), then.chats.rows.map { it.id })
        assertEquals(strings(next.obj("shows")!!, "tasks"), then.tasks.rows.map { it.id })
        assertEquals(next.obj("shows")!!["older_topics"], then.rest["older_topics"])
        assertEquals(list.rest["inbox"], then.rest["inbox"])
        assertNull("only what follows it", then.changed(next.obj("message")!!))
    }

    @Test fun whatDoesntFitAsksForTheWhole() {
        for (c in listOf("""{"n":3}""", """{"n":3,"set":[{"at":5,"row":{"id":"x"}}]}""", """{"n":2,"set":[{"row":{"id":"x"}}]}""", """{"gone":["chat-1"],"n":2}"""))
            assertNull(c, list.changed(parse("""{"from":7,"rev":8,"chats":$c}""")))
    }

    @Test fun aNullIsGoneNoWordIsAsItWas() {
        val l = ListState.of(parse("""{"rev":1,"chats":[],"go":{"windows":[]},"models":"m"}"""))!!.changed(parse("""{"from":1,"rev":2,"go":null}"""))!!
        assertEquals(setOf("models"), l.rest.keys)
    }

    /** One that can't be read isn't shown, and the changes after it still fit. */
    @Test fun aBadRowKeepsItsPlace() {
        val l = ListState.of(parse("""{"rev":1,"chats":[{"id":"a"},{"id":"b","title":7,"unread":"zebra"},{"project":"no id"},{"id":"c","new_field":[1]}]}"""))!!
        assertEquals(listOf("a", "c"), l.chats.rows.map { it.id })
        val then = l.changed(parse("""{"from":1,"rev":2,"chats":{"n":5,"set":[{"at":3,"row":{"id":"d"}}]}}"""))!!
        assertEquals(listOf("a", "d", "c"), then.chats.rows.map { it.id })
        assertEquals(listOf("a", "c"), l.changed(parse("""{"from":1,"rev":2,"chats":{"n":3,"gone":["b"]}}"""))!!.chats.rows.map { it.id })
        assertTrue(Log.lines.none { "zebra" in it.text })
        assertNotNull(Log.lines.find { it.text == "can't read ChatRow: id missing" })
    }

    @Test fun keptOnTheDiskAndBack() = assertEquals(list.json, ListState.of(list.json.toString().toByteArray().json()!!)!!.json)

    @Test fun answers() {
        val all = example("answers").list("messages") as JsonArray
        val s = (all[0] as JsonObject)["body"]!!.read(ServerInfo.serializer())!!
        assertFalse(s.old || s.wantsNewerApp)
        assertEquals(Attention(2, 1, 1), s.attention)
        assertTrue(ServerInfo().old)
    }

    @Test fun versions() {
        for ((a, b, later) in listOf(Triple("0.3.10", "0.3.9", true), Triple("0.3", "0.3.0", false), Triple("1.0", "0.9.9", true), Triple("0.1.0", "0.1.0", false), Triple("0.1.0", "0.2", false))) assertEquals("$a $b", later, AppVersion.later(a, b))
    }
}
