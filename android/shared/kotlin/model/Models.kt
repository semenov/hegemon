package ai.semenov.hegemon

import kotlinx.serialization.Serializable

/** A model and how hard it thinks, as chosen: "" is the default model, and the model's usual level. */
@Serializable data class ModelPick(val model: String = "", val effort: String = "") {
    companion object { /** A task's: whatever its chat is on, in the computer's own word. */ val asChat = ModelPick("chat") }
}

/** A model to choose, of any agent (GET /api/models; ModelInfo in Models.swift). */
@Serializable data class ModelInfo(
    /** What the chat's model is set to; "default" is none. */ val value: String, val resolvedModel: String = "", val displayName: String = value, val description: String? = null,
    /** An older one, not offered. */ val overflow: Boolean = false, /** How hard it can think, from the least; null where the agent doesn't say. */ val levels: List<Level>? = null, /** Its usual one. */ val level: String? = null,
) {
    /** `model`: Antigravity has a model for each level. */
    @Serializable data class Level(val id: String, val model: String? = null)

    val on get() = Engine.running(value)
    fun holds(model: String) = value == model.ifEmpty { "default" } || levels?.any { it.model == model } == true
    /** The level it's at with that choice: the one chosen, else its usual; "" isn't known. */
    fun effort(p: ModelPick) = levels?.firstOrNull { it.model != null && it.model == p.model }?.id ?: if (levels?.any { it.id == p.effort } == true) p.effort else level.orEmpty()
    /** The choice of it at a level, "" for its usual; one it hasn't is its usual too. */
    fun pick(effort: String): ModelPick {
        val l = levels?.firstOrNull { it.id == effort }
        return if (l?.model != null) ModelPick(l.model) else ModelPick(if (value == "default") "" else value, l?.id.orEmpty())
    }
    /** A line under its name: OpenCode's prices per million; of Claude's only what Default is. */
    val note: String? get() {
        val d = description ?: return null
        if (on == Engine.OpenCode) return Regex("\\$[0-9.]+").findAll(d).map { it.value }.toList().let { if (it.size == 2) tr("${it[0]} in · ${it[1]} out", "${it[0]} вход · ${it[1]} выход") else d }
        return if (value == "default") d.substringBefore(" · ") else null
    }

    companion object {
        /** The agents' own words for the levels, the same in both languages. */
        fun effortName(id: String) = if (id == "none") tr("Off", "Выкл") else if (id == "xhigh") "XHigh" else id.replaceFirstChar { it.uppercase() }
        fun isGemini(value: String) = value.startsWith("ag:gemini")
    }
}

/** The models as the computer listed them, and how each is called. */
class Models(sent: List<ModelInfo>?) {
    /** Before the computer has sent its list. */
    val all = sent?.ifEmpty { null } ?: listOf("default" to "Default", "opus" to "Opus", "sonnet" to "Sonnet", "haiku" to "Haiku").map { ModelInfo(it.first, displayName = it.second) }

    fun of(model: String) = all.firstOrNull { it.holds(model) }
    /** The level to show with a choice, null where it isn't known. */
    fun level(p: ModelPick) = (of(p.model)?.effort(p) ?: p.effort).ifEmpty { null }

    /** A model by the name the statistics have for it: "claude-opus-5-6" is "Opus 5.6" everywhere else; what isn't a model's id stays. */
    fun named(name: String) = if (name.startsWith("claude-")) label("", name) else if (Engine.running(name) != Engine.Claude) label(name) else name

    /** The model the agent said it runs (`id`), else the one chosen, by the list; the default is what it is now. */
    fun label(chosen: String, id: String? = null): String {
        val named = all.filter { it.value != "default" }; val engine = Engine.running(chosen); val raw = engine == Engine.Codex || engine == Engine.Antigravity
        if (!id.isNullOrEmpty()) return named.firstOrNull { it.resolvedModel == id || it.holds("ag:$id") }?.displayName ?: if (raw) id else parse(id)
        if (chosen.isEmpty() || chosen == "default") {
            val now = all.firstOrNull { it.value == "default" }?.resolvedModel?.ifEmpty { null }
            return named.firstOrNull { now != null && it.resolvedModel == now }?.displayName ?: of("")?.note?.ifEmpty { null } ?: tr("Default", "По умолчанию")
        }
        return of(chosen)?.displayName ?: if (raw) chosen.drop(3) else if (chosen.startsWith("claude-")) parse(chosen) else chosen.replaceFirstChar { it.uppercase() }
    }

    companion object {
        /** What tells a model from its neighbors, in one word: "DeepSeek V4.1 Flash" → "Flash", "Opus 5.6" → "Opus". Where there's no such word, the name as it is. */
        fun short(name: String): String {
            val plain = if (name.endsWith(")")) name.substringBeforeLast(" (") else name; val words = plain.split(' ').filter { it.isNotEmpty() }
            if (words.size < 2 || words.last()[0].isLowerCase()) return plain // "По умолчанию"
            return words.lastOrNull { w -> w[0].isUpperCase() && w.none { it.isDigit() } } ?: plain
        }
        /** claude-opus-5-5 → Opus 5.5 */
        private fun parse(id: String): String {
            val parts = id.replace("claude-", "").split('-').filter { it.isNotEmpty() }
            val version = parts.drop(1).take(2).filter { it.length <= 2 && it.all(Char::isDigit) }.joinToString(".")
            return listOf(parts.firstOrNull().orEmpty().replaceFirstChar { it.uppercase() }, version).filter { it.isNotEmpty() }.joinToString(" ").ifEmpty { id }
        }
    }
}

/** What the person has gone over to before, on any device (docs/protocol.md, The list): then it isn't explained again. */
@Serializable data class Switched(val before: Boolean = false, val google: Boolean = false)

/**
 * What's asked before a chat goes over to another agent (SwitchSheet.swift; docs/engines.md, What's asked before a
 * switch): only where there's a reason, and only that reason.
 */
class SwitchAsk(val from: Side, val to: Side, val lines: List<Pair<Glyph, String>>) {
    class Side(val agent: String, val model: String, /** How hard it thinks. */ val level: String?)

    companion object {
        /** Null: nothing has to be asked, it goes at once. */
        fun of(chat: ChatModel, p: ModelPick, models: Models, known: Switched, /** All of it before the first switch; not where the button itself says that it goes on from here. */ explains: Boolean = true): SwitchAsk? {
            val m = chat.meta; val now = m.model.orEmpty(); val to = Engine.running(p.model); val other = to != m.agent
            val lines = if (other && explains && !known.before) goes(chat) + price(p.model) else (if (other) listOfNotNull(ended(chat)) else emptyList()) + when {
                to == Engine.Antigravity && other && !known.google -> listOf(google)
                else -> emptyList()
            }
            if (lines.isEmpty()) return null
            return SwitchAsk(Side(m.agent.title, models.label(now, m.modelId), models.level(ModelPick(now, m.effort.orEmpty()))), Side(to.title, models.label(p.model), models.level(p)), lines)
        }

        /** The same for a task alone, for which nothing is explained: its page says that another goes on from the same place. `chat`: what its chat is on. */
        fun of(t: Todo, p: ModelPick, chat: ModelPick, models: Models, known: Switched): SwitchAsk? {
            val to = if (p == ModelPick.asChat) chat else p; val e = Engine.running(to.model); val other = e != t.doer
            val lines = listOfNotNull(if (other && t.running && t.background.isNotEmpty()) Glyph.Stop to tr("What this task runs in the background is ended.", "То, что эта задача запустила в фоне, остановится.") else null,
                if (p != ModelPick.asChat && e == Engine.Antigravity && other && !known.google) google else null)
            return if (lines.isEmpty()) null else SwitchAsk(Side(t.doer.title, models.label(t.model), null), Side(e.title, models.label(to.model), models.level(to)), lines)
        }

        private val google get() = Glyph.Eye to Engine.googleKeeps

        /** Whose limits it takes. */
        private fun price(model: String): List<Pair<Glyph, String>> = when (Engine.running(model)) {
            Engine.Claude -> listOf(Glyph.Timer to tr("It uses your Claude plan.", "Расходуются лимиты вашей подписки Claude."))
            Engine.Codex -> listOf(Glyph.Timer to tr("It uses your ChatGPT plan.", "Расходуются лимиты вашей подписки ChatGPT."))
            Engine.OpenCode -> listOf(Glyph.Timer to tr("It uses your OpenCode Go plan.", "Расходуются лимиты подписки OpenCode Go."))
            Engine.Antigravity -> listOf(Glyph.Timer to tr("It uses your Google account's limits.", "Расходуются лимиты вашего аккаунта Google."), google)
        }

        /** What runs in the background, the chat's and that of the tasks which go along: their sessions end. */
        private fun ended(chat: ChatModel) = if (chat.state.background.isEmpty() && chat.todos.rows.none { it.running && !it.chosen && it.background.isNotEmpty() }) null
            else Glyph.Stop to tr("What runs in the background is ended.", "То, что работает в фоне, остановится.")

        /** What goes over with the chat and what doesn't. */
        private fun goes(chat: ChatModel) = listOfNotNull(
            Glyph.Bubble to tr("It gets this conversation: the latest messages whole, the earlier ones in short.", "Он получит этот разговор: последние сообщения целиком, более ранние коротко."),
            if (chat.state.busy) Glyph.Forth to tr("What's being done now is cut off, and it goes on from the same place.", "То, что делается сейчас, прервётся, и он продолжит с того же места.") else null,
            ended(chat), tasks(chat.todos.rows.filter { it.done == null })?.let { Glyph.Checklist to it })

        private fun tasks(open: List<Todo>): String? {
            val go = open.filter { !it.chosen }; val stay = open.size - go.size
            return listOfNotNull(
                if (go.isEmpty()) null else tr("The project's tasks go too (${go.size})", "Задачи проекта перейдут тоже (${go.size})") +
                    if (go.any { it.running }) tr(", the one being done from where it is.", ", начатая — с того же места.") else ".",
                if (stay == 0) null else tr("Those you picked an agent for stay with it ($stay).", "Те, для которых вы сами выбрали агента, останутся у него ($stay).")).joinToString(" ").ifEmpty { null }
        }
    }
}
