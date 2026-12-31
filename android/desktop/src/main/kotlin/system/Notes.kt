package ai.semenov.hegemon

import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.add
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonArray
import org.freedesktop.dbus.types.UInt32
import org.freedesktop.dbus.types.Variant
import java.io.File
import java.io.IOException
import java.util.UUID

/**
 * Notifications of the desktop's own (docs/linux-app.md, Notifications). What's told is decided by the server, as for a phone (`Listening`); here it's left out if
 * it's before the person's eyes, shown, and taken away once it's seen or over. All on the main thread but the asking of the desktop.
 */
internal class DeskNotes(private val world: World, private val bus: Bus?, private val listening: (String) -> Listening?) {
    /** The computer and the page before the person's eyes; null: another program's window is, or none. */
    var eyes: () -> Pair<String, Place>? = { null }
    var several: () -> Boolean = { false }
    /** Over to where one leads. */
    var open: (computer: String, place: Place) -> Unit = { _, _ -> }

    private class Standing(val id: Long, val from: String, val note: PushNote, val since: Long)
    private val standing = ArrayList<Standing>()
    private val waits = HashMap<String, Set<String>>()

    // The desktop's part

    private class Desktop(val shows: Notifications, val can: Set<String>, val buttons: Int)
    @Volatile private var desktop: Desktop? = null
    /** Whether the desktop shows any. */
    val can get() = desktop != null

    init { if (bus != null) world.scope.launch(Bus.line) { look(); bus.watch(Notifications.NAME) { world.scope.launch(Bus.line) { look() }; world.scope.launch { standing.clear() } } } }

    /** Who shows them here, and what it can. It's started by being asked, where it doesn't run yet. */
    private fun look() {
        val bus = bus ?: return
        val shows = Bus.asked("notifications") { bus.at(Notifications.NAME, Notifications.PATH, Notifications::class.java) }
        val can = shows?.let { Bus.asked("what notifications can") { it.GetCapabilities() } }; val who = shows?.let { Bus.asked("whose notifications") { it.GetServerInformation() } }
        val owner = bus.owner(Notifications.NAME)
        if (shows == null || can == null || owner == null) { desktop = null; return Log.add("this desktop shows no notifications") }
        if (desktop == null) Log.add("notifications by ${who?.a} ${who?.c}: ${can.joinToString()}")
        // GNOME has room for three, and a part of the answers would mislead
        desktop = Desktop(shows, can.toSet(), if (who?.a == "gnome-shell") 3 else 8)
        // Only from the one that shows them: a press may be a permission
        Bus.asked("hearing of notifications") {
            bus.conn.addSigHandler(Notifications.ActionInvoked::class.java, owner) { s -> world.scope.launch { pressed(s.id.toLong(), s.key) } }
            bus.conn.addSigHandler(Notifications.NotificationReplied::class.java, owner) { s -> world.scope.launch { said(s.id.toLong(), s.text) } }
            bus.conn.addSigHandler(Notifications.NotificationClosed::class.java, owner) { s -> world.scope.launch { standing.removeAll { it.id == s.id.toLong() } } }
        }
    }

    private val icon: String by lazy {
        val f = ThisComputer.folder.resolve("icon.png")
        try { resource("icon.png")?.let { if (!f.exists() || f.length() != it.size.toLong()) f.writeAside(it) }; f.toURI().toString().replace("file:/", "file:///") } catch (e: IOException) { Log.add("no picture for notifications: ${e.brief}"); "" }
    }

    // Showing

    fun came(from: Paired, n: PushNote) {
        if (eyes()?.let { (shown, page) -> shown == from.id && page.shows(n) } == true) return
        // A later one about the same takes the last one's place: anew, for a desktop changes one that's there without a word
        val about = n.task.ifEmpty { n.chat }
        drop { it.from == from.id && about.isNotEmpty() && it.note.task.ifEmpty { it.note.chat } == about }
        show(from.id, n, if (several()) from.name else null)
    }

    private fun show(from: String, n: PushNote, computer: String? = null) {
        val d = desktop ?: return
        val words = Engine.of(n.agent)?.let(world.consent::has) == true
        val actions = listOf("default", tr("Open", "Открыть")) + if ("actions" in d.can) buttons(n, words, d.buttons, "inline-reply" in d.can) else emptyList()
        val text = listOfNotNull(computer, n.body.ifEmpty { null }).joinToString("\n")
        val hints = buildMap<String, Variant<*>> {
            put("desktop-entry", Variant("lunokod")); put("category", Variant("im.received"))
            put("urgency", Variant((if (n.quiet == "1") 0 else 1).toByte()))
            if (n.quiet == "1") put("suppress-sound", Variant(true))
            if ("inline-reply" in actions) put("x-kde-reply-placeholder-text", Variant(tr("Answer", "Ответ")))
        }
        world.scope.launch(Bus.line) {
            val id = Bus.asked("a notification") { d.shows.Notify("Lunokod", UInt32(0), icon, n.title, if ("body-markup" in d.can) escaped(text) else text, actions, hints, -1) }?.toLong() ?: return@launch
            world.scope.launch { standing += Standing(id, from, n, world.clock()) }
        }
    }

    /** What's to be known, from Lunokod itself. */
    fun say(title: String, text: String, computer: String = "", place: Place = Place()) = show(computer, PushNote(title, text, place.chat.orEmpty(), place.task.orEmpty(), place.entry.orEmpty()))

    // Pressing

    private fun pressed(id: Long, key: String) {
        val s = standing.find { it.id == id } ?: return
        standing.remove(s)
        if (key == "default") open(s.from, s.note.place) else answer(s.note, key)?.let { send(s, it) }
    }
    private fun said(id: Long, text: String) {
        val s = standing.find { it.id == id } ?: return
        standing.remove(s)
        if (text.isNotBlank()) send(s, text.trim().let { Answer(words = it, text = it) })
        world.scope.launch(Bus.line) { desktop?.let { d -> Bus.asked("taking one away") { d.shows.CloseNotification(UInt32(id)) } } }
    }

    // Answers, on the disk until the computer has them: the same one may be sent again, the computer knows it by its ID

    @Serializable internal data class Answer(val computer: String = "", val to: String = "", val id: String = "", val title: String = "", val chat: String = "", val task: String = "", val entry: String = "",
        /** What was pressed or typed, for the person. */ val words: String = "", val pick: Int? = null, val text: String? = null, val allow: Boolean? = null)
    private val file = ThisComputer.folder.resolve("answers.json")
    private var answers: List<Answer> = try { if (file.exists()) wire.decodeFromString(ListSerializer(Answer.serializer()), file.readText()) else emptyList() } catch (e: IOException) { emptyList() } catch (_: IllegalArgumentException) { emptyList() }
    private val going = HashSet<String>()
    private fun keep(all: List<Answer>) {
        answers = all
        world.scope.launch(world.writing) { try { file.writeAside(wire.encodeToString(ListSerializer(Answer.serializer()), all).toByteArray()) } catch (e: IOException) { Log.add("couldn't keep an answer: ${e.brief}") } }
    }

    private fun send(s: Standing, a: Answer) {
        val whole = a.copy(computer = s.from, to = s.note.to, id = UUID.randomUUID().toString(), title = s.note.title, chat = s.note.chat, task = s.note.task, entry = s.note.entry)
        keep(answers + whole)
        world.scope.launch { delay(30_000); if (whole in answers) say(whole.title, tr("Not sent yet: “${a.words}”. The computer can't be reached; the answer will go by itself.", "Ещё не отправлено: «${a.words}». Компьютер недоступен, ответ уйдёт сам."), whole) }
        goOn(s.from)
    }

    /** What still waits for that computer goes. */
    fun goOn(computer: String) {
        val way = listening(computer) ?: return
        for (a in answers) if (a.computer == computer && going.add(a.id)) world.scope.launch {
            try {
                way.call("POST", "/api/inbox/answer", buildJsonObject {
                    put("to", a.to); put("client_id", a.id)
                    a.pick?.let { put("pick", it) }; a.text?.let { put("text", it) }; a.allow?.let { put("allow", it) }
                    putJsonArray("agents") { Engine.entries.filter(world.consent::has).forEach { add(JsonPrimitive(it.tag)) } }
                })
                keep(answers - a)
            } catch (e: RelayError) { Log.add("an answer waits: ${e.brief}") // it goes when the computer is there again
            } catch (e: ServerError) { keep(answers - a); say(a.title, when (e.code) {
                "over" -> tr("“${a.words}” wasn't needed: the question is over already.", "«${a.words}» не понадобилось: вопрос уже закрыт.")
                else -> tr("Not sent: “${a.words}”. ${e.text}", "Не отправлено: «${a.words}». ${e.text}")
            }, a) } finally { going.remove(a.id) }
        }
    }
    private fun say(title: String, text: String, about: Answer) = say(title, text, about.computer, Place(about.chat.ifEmpty { null }, about.task.ifEmpty { null }, about.entry.ifEmpty { null }))

    // Taking away

    private fun drop(which: (Standing) -> Boolean) {
        val gone = standing.filter(which).ifEmpty { return }
        standing.removeAll(gone.toSet())
        world.scope.launch(Bus.line) { desktop?.let { d -> for (s in gone) Bus.asked("taking one away") { d.shows.CloseNotification(UInt32(s.id)) } } }
    }

    /** What's before the person's eyes needs no notification any more. */
    fun look(at: Pair<String, Place>?) { val (computer, page) = at ?: return; if (!page.nowhere) drop { it.from == computer && page.shows(it.note) } }

    /** What's open in that computer's inbox. A question may get there a moment after its note. */
    fun waits(computer: String, entries: Set<String>) {
        waits[computer] = entries
        fun over(s: Standing) = s.from == computer && s.note.entry.isNotEmpty() && s.note.entry !in waits[computer].orEmpty()
        drop { over(it) && world.clock() - it.since > settle }
        if (standing.any(::over)) world.scope.launch { delay(settle + 100); drop { over(it) && world.clock() - it.since > settle } }
    }

    fun forget(computer: String) { drop { it.from == computer }; if (answers.any { it.computer == computer }) keep(answers.filter { it.computer != computer }) }
    /** Lunokod ends: a press on what stays would lead nowhere. */
    suspend fun end() { val all = standing.toList(); standing.clear(); withContext(Bus.line) { desktop?.let { d -> for (s in all) Bus.asked("taking one away") { d.shows.CloseNotification(UInt32(s.id)) } } } }

    companion object {
        private const val settle = 3_000L

        /** Key and words of each, as the desktop takes them. `words`: the person has agreed that this agent gets theirs; without it only what sends none. */
        fun buttons(n: PushNote, words: Boolean, room: Int, types: Boolean): List<String> {
            val ready = when (n.`do`) {
                "allow" -> listOf("allow", tr("Allow", "Разрешить"), "deny", tr("Don't allow", "Не разрешать"))
                "go" -> listOf("go", tr("Go on", "Продолжить"))
                "pick" -> if (words && n.picks.size <= room) n.picks.flatMapIndexed { i, p -> listOf("pick:$i", p) } else emptyList()
                else -> emptyList()
            }
            return if (types && words && n.to.isNotEmpty()) ready + listOf("inline-reply", tr("Answer", "Ответ")) else ready
        }

        /** What a button's key says; null: none of ours. */
        fun answer(n: PushNote, key: String): Answer? = when {
            key == "allow" -> Answer(words = tr("Allow", "Разрешить"), allow = true)
            key == "go" -> Answer(words = tr("Go on", "Продолжить"), allow = true)
            key == "deny" -> Answer(words = tr("Don't allow", "Не разрешать"), allow = false)
            key.startsWith("pick:") -> key.substringAfter(':').toIntOrNull()?.let { i -> n.picks.getOrNull(i)?.let { Answer(words = it, pick = i, text = it) } }
            else -> null
        }

        fun escaped(s: String) = s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
    }
}
