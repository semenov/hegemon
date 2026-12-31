package ai.semenov.hegemon

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

/**
 * What one computer has to tell, for as long as Lunokod runs, its window open or not: `SUB /notes` over a connection of its own (docs/linux-app.md, Notifications).
 * The window's connection goes when nobody looks, and it's to one computer at a time; this one is to each, and almost silent.
 */
internal class Listening(private val computer: Paired, private val world: World, private val heard: Heard) {
    /** On the main thread. */
    interface Heard {
        fun note(from: Paired, n: PushNote)
        /** What's open in its inbox, and how much of it wants something; null: it isn't known any more. */
        fun waits(from: Paired, entries: Set<String>?, asks: Int)
        /** It's connected: what couldn't be sent may go. */
        fun there(from: Paired)
    }

    private val scope = CoroutineScope(world.scope.coroutineContext + SupervisorJob(world.scope.coroutineContext[Job]))
    private val conn = RelayConnection(computer, world.keys, world.net, world.timing, world.clock, world.line(), world.io, Whereabouts(computer.id, world.disk))
    /** Something has changed that the loop waits for: the connection is gone, or there's a network again. */
    private val woken = Channel<Unit>(Channel.CONFLATED)
    private var after = 0L
    private var session = 0

    init {
        scope.launch { for (e in conn.events) when (e) {
            is RelayConnection.Event.Push -> take(e.message)
            is RelayConnection.Event.Lost -> if (e.session >= session) { session = 0; woken.trySend(Unit) }
            is RelayConnection.Event.On -> if (e.moved) { session = 0; woken.trySend(Unit) }
        } }
        scope.launch { listen() }
    }

    private suspend fun listen() {
        var pause = 1_000L
        while (true) {
            var wait = 60_000L
            try {
                val on = conn.connect() // one that's dead turns out so here
                if (on != session) {
                    session = on
                    call("SUB", "/notes", buildJsonObject { put("after", after); put("lang", Language.tongue.code) }, on)
                    pause = 1_000
                    heard.there(computer)
                } else conn.tryDirect()
            } catch (e: RelayError) {
                session = 0
                heard.waits(computer, null, 0)
                // Taken off its list there: tied anew, it gets another of these
                wait = if (e.passes) pause else 600_000
                pause = (pause * 2).coerceAtMost(60_000)
            } catch (e: ServerError) { Log.add("no notifications from there: ${e.status}"); wait = 600_000 } // from before this was made
            withTimeoutOrNull(wait) { woken.receive() }
        }
    }

    private suspend fun take(m: JsonObject) {
        if (m.text("t") != "notes") return
        after = m.long("at") ?: after
        for (n in m["notes"].readRows(PushNote.serializer())) heard.note(computer, n)
        heard.waits(computer, m["waits"].readRows(String.serializer()).toSet(), m.int("asks") ?: 0)
    }

    suspend fun call(method: String, path: String, body: JsonObject? = null, on: Int? = null): JsonElement {
        val a = conn.request(method, path, body, 20_000, on)
        if (a.status in 200..299) return a.body
        val said = a.body as? JsonObject
        throw ServerError(a.status, said?.text("code"), said?.text("error"), null)
    }

    fun networkChanged() { conn.networkChanged(); woken.trySend(Unit) }
    /** The notes come in another language from now on. */
    fun languageChanged() { session = 0; woken.trySend(Unit) }
    fun end() { conn.close(); scope.cancel() }
}
