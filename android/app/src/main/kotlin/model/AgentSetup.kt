package ai.semenov.hegemon

import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.drop
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.add
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

/** Installing an agent on the computer, or signing in to it there, as it goes (docs/agent-setup.md; AgentSetup.swift). The computer does it, here are the steps, the link and the code. */
@Serializable data class AgentSetup(val agent: String = "", /** install, signin. */ val kind: String = "", /** working, open: the person's turn, done, failed. */ val state: String = "", val url: String? = null, val code: String? = null,
    /** Till when the code is good, unix ms. */ val until: Double? = null, val browser: Boolean = false, val error: String? = null, val detail: String? = null) {
    val over get() = state == "done" || state == "failed"
}

/** What a person has, and knows by its name. */
val Engine.subscription get() = when (this) { Engine.Claude -> "Claude"; Engine.Codex -> "ChatGPT"; Engine.OpenCode -> "OpenCode Go"; Engine.Antigravity -> tr("A Google account", "Аккаунт Google") }
/** Who is signed in to: "Sign in to …". */
val Engine.account get() = when (this) { Engine.Antigravity -> "Google"; Engine.OpenCode -> "OpenCode"; else -> subscription }
val Engine.maker get() = when (this) {
    Engine.Claude -> tr("Claude Code, Anthropic's agent", "Claude Code, агент Anthropic")
    Engine.Codex -> tr("Codex, OpenAI's agent", "Codex, агент OpenAI")
    Engine.OpenCode -> tr("OpenCode, an agent with many models", "OpenCode, агент со многими моделями")
    Engine.Antigravity -> tr("Antigravity, Google's agent", "Antigravity, агент Google")
}
val Engine.signedOutWords get() = tr("$title is signed out", "$title вышел из аккаунта")
/** The computer's word that an answer or a task broke off for want of a sign-in to this one: `signin`, and in what was said before Dec 31 the beginning of the error's `text`. */
fun signedOut(signin: String?, text: String?): Engine? = Engine.of(signin) ?: text?.let { t -> Engine.entries.firstOrNull { t.startsWith(it.title + " is signed out: ") || it == Engine.OpenCode && t.startsWith("OpenCode Go isn't connected on ") } }

/** The computer can install agents and sign in to them. */
val Store.setsUpAgents get() = server?.can("agent_setup") == true
fun Store.agent(e: Engine): Agent? = list?.agents?.firstOrNull { it.engine == e }
/** Nothing can be written to it now, and the computer has said so. */
fun Store.cannotWork(e: Engine) = setsUpAgents && agent(e)?.state in listOf("absent", "signed_out", "no_plan", "closed")
val Store.anyAgentReady get() = list?.agents.orEmpty().any { it.ready }

/** The way of one agent from nothing to working. It begins by itself: a button has just been pressed for that. `anew`: it works, but its sign-in ends soon. */
class Connecting(private val store: Store, val engine: Engine, private val anew: Boolean) {
    enum class Now { Looking, Installing, Signing, Code, Browser, Elsewhere, Ready, NoPlan, Closed, Failed }

    var setup by mutableStateOf<AgentSetup?>(null); private set
    var trouble by mutableStateOf<String?>(null); private set
    private var renewed by mutableStateOf(false)
    /** `app`: from any device; `here`: only at the computer, its page gives a code that would have to go through this app (docs/agent-setup.md). */
    private var way by mutableStateOf<String?>(null)
    /** What this page has begun: each once, then by a button. */
    private val tried = HashSet<String>()
    private var opened = false
    /** `anew`: the end of the sign-in there was, till there's another. */
    private var ends: Double? = null

    val state get() = store.agent(engine)?.state ?: "unknown"
    val renewing get() = anew && !renewed && state == "ready"
    val now get() = now(state, renewing, trouble != null, setup, way)

    private suspend fun ask() {
        val b = try { store.call("GET", "/api/agents/setup") as? JsonObject } catch (_: RelayError) { null } catch (_: ServerError) { null } ?: return
        way = (b["signin"] as? JsonObject)?.text(engine.tag)
        setup = b["setups"].readRows(AgentSetup.serializer()).firstOrNull { it.agent == engine.tag }
    }
    private suspend fun drop() { try { store.call("DELETE", path("setup")) } catch (_: RelayError) {} catch (_: ServerError) {} }
    private fun path(s: String) = "/api/agents/${engine.tag}/$s"

    /** Looks every second and a half while the page is seen, and begins what's next. */
    suspend fun follow() {
        if (!opened) {
            ends = store.agent(engine)?.signInEnds
            ask()
            if (setup?.over == true) { drop(); setup = null } // it was over before this page was opened
            if (state == "unknown") store.lookForAgents()
            opened = true
        }
        // Back from the browser, the agent may be signed in already
        var looked = 0L
        while (true) {
            ask()
            if (anew && (setup?.state == "done" || store.agent(engine)?.signInEnds != ends)) renewed = true
            go()
            // Signed in elsewhere: only the agent itself can tell
            if ((now == Now.Elsewhere || now == Now.NoPlan) && SystemClock.elapsedRealtime() - looked > 16_000) { store.lookForAgents(); looked = SystemClock.elapsedRealtime() }
            delay(1_500)
        }
    }

    private suspend fun go() {
        val kind = next(state, renewing, trouble != null, setup, way) ?: return
        if (!tried.add(kind)) return
        try { store.call("POST", path(kind), buildJsonObject { put("here", false) }, 40_000); ask() } catch (e: RelayError) { trouble = e.shown } catch (e: ServerError) { trouble = e.shown }
    }

    fun again() = store.quietly { drop(); tried.clear(); trouble = null; setup = null; go() }
    fun cancel() = store.quietly { drop() }
    fun recheck() = store.quietly { lookForAgents() }

    companion object {
        /** What's on the page. */
        fun now(state: String, renewing: Boolean, trouble: Boolean, setup: AgentSetup?, way: String?): Now = when {
            state == "ready" && !renewing -> Now.Ready
            state == "closed" -> Now.Closed
            trouble -> Now.Failed
            setup != null && !setup.over -> if (setup.kind == "install") Now.Installing else if (setup.state == "working") Now.Signing else if (setup.browser) Now.Browser else Now.Code
            setup?.state == "failed" -> Now.Failed
            state == "no_plan" -> Now.NoPlan
            (state == "signed_out" || renewing) && way == "here" -> Now.Elsewhere
            else -> Now.Looking
        }
        /** What's to be begun; null while something goes on, or nothing can be done from here. */
        fun next(state: String, renewing: Boolean, trouble: Boolean, setup: AgentSetup?, way: String?): String? = when {
            trouble || setup != null && setup.state != "done" -> null
            state == "absent" -> "install"
            (state == "signed_out" || renewing) && way != null && way != "here" -> "signin"
            else -> null
        }
    }
}

// Another agent (ContinueOn.swift)

/** An agent that could take a chat or a task over now: signed in, with something left of its limit. `low`: too little for a task, that's kept for the chats. */
@Serializable data class Taker(val engine: String = "", val model: String = "", val name: String = "", val low: Boolean = false) { val on get() = Engine.running(model) }

/** Those that can go on where this one can't. */
fun ListState.moves(from: Engine) = moves.orEmpty().filter { it.on != from }
/** The same for a task alone, which would only be paused there. */
fun ListState.taskMoves(from: Engine) = moves(from).filter { !it.low }
