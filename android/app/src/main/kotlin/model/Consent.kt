package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CompletableDeferred
import kotlinx.serialization.Serializable

/**
 * Before the first words go from this device to an agent, a card says what its company gets (views/ConsentViews.kt); without a yes nothing is sent.
 * Once for each agent, taken back in the settings. Google Play and Apple both want it. docs/first-launch.md, Consent; Consent.swift.
 */
class Consent(private val disk: Disk, /** False: every agent is as if agreed to, for tests that are about something else. */ var asks: Boolean) {
    @Serializable data class Kept(/** The agents' tags, and when it was agreed to. */ val agreed: Map<String, Long> = emptyMap())
    private var kept by mutableStateOf(disk.consent() ?: Kept())
    // On the disk before anything else happens: once taken back, it isn't there again after the app's end
    private fun keep(k: Kept) { kept = k; disk.saveConsent(k) }

    fun has(e: Engine) = !asks || e.tag in kept.agreed
    fun takeBack(e: Engine) = keep(Kept(kept.agreed - e.tag))

    /** Whom the card on the screen asks about. */
    var asking by mutableStateOf<Engine?>(null); private set
    private var said = CompletableDeferred<Boolean>()

    /** Whether words may go to that agent; the card asks if it isn't known yet. On the main thread, as all that's shown. */
    suspend fun ask(e: Engine): Boolean {
        while (!has(e)) {
            if (asking == null) { said = CompletableDeferred(); asking = e }
            val of = asking; val yes = said.await()
            if (of == e) return yes
        }
        return true
    }

    /** The card's answer; closed in any other way it's a no for now. */
    fun answer(yes: Boolean) {
        val e = asking ?: return
        if (yes) keep(Kept(kept.agreed + (e.tag to System.currentTimeMillis())))
        asking = null
        said.complete(yes)
    }
}

/** Does it once the person's words may go to that agent: at once, or after the card's yes. */
fun Store.agreed(e: Engine, then: () -> Unit) { if (consent.has(e)) then() else act { if (consent.ask(e)) then() } }

// Who hears

/** In a new chat that no model was picked for. */
val Store.starts get() = list?.start.let { Engine.of(it?.engine) ?: Engine.running(it?.model.orEmpty()) }
fun Store.hears(chat: String) = Engine.of(list?.row(chat)?.engine) ?: Engine.Claude
fun Store.hears(e: InboxEntry) = Engine.of(e.by.engine) ?: hears(e.chat)
/** Without the list, right after the app's start, it's the one that was there when it was sent. */
fun Store.hears(p: SharePlace) = Engine.of(p.chat?.let { list?.row(it)?.engine } ?: p.agent) ?: if (p.chat == null) starts else Engine.Claude
/** Who does a task; `found`: one that has left the lists. */
fun Store.doer(chat: String, id: String, found: Todo? = null) = (list?.tasks?.rows?.find { it.chat == chat && it.id == id } ?: opened(chat)?.model?.todos?.rows?.find { it.id == id } ?: found)?.doer ?: hears(chat)

/** What the card says. */
object ConsentWords {
    /** The privacy policy, a page of the relay's (relay/privacy.go), in the app's language. */
    val policy get() = "https://hegemon.semenov.ai/privacy?lang=" + if (Language.russian) "ru" else "en"

    fun title(e: Engine) = tr("May ${e.title} get your data?", "Передавать данные ${e.title}?")

    fun whose(e: Engine) = when (e) {
        Engine.Codex -> tr("Codex runs on your computer, but the model behind it is on OpenAI's servers. OpenAI gets:", "Codex работает на вашем компьютере, но сама модель находится на серверах OpenAI. OpenAI получит:")
        Engine.OpenCode -> tr("OpenCode runs on your computer, but the models are on other companies' servers. OpenCode and the company whose model you've chosen get:",
            "OpenCode работает на вашем компьютере, но сами модели находятся на чужих серверах. OpenCode и компания, чью модель вы выбрали, получат:")
        Engine.Antigravity -> tr("Antigravity runs on your computer, but the model behind it is on Google's servers. Google gets:", "Antigravity работает на вашем компьютере, но сама модель находится на серверах Google. Google получит:")
        Engine.Claude -> tr("Claude runs on your computer, but the model behind it is on Anthropic's servers. Anthropic gets:", "Claude работает на вашем компьютере, но сама модель находится на серверах Anthropic. Anthropic получит:")
    }
    val what get() = listOf(tr("your messages and what you attach to them", "ваши сообщения и всё, что вы к ним приложите"),
        tr("the project's files the agent reads, and what its commands print", "файлы проекта, которые агент прочтёт, и вывод его команд"))
    fun more(e: Engine) = listOfNotNull(google.takeIf { e == Engine.Antigravity }, others, relay)

    /** backend/gate.go (the judges), naming.go, topics.go, describe.go. */
    val others get() = tr("For small things Hegemon may also ask another agent you're signed in to on the computer: to check a risky step, to name a chat, to describe a project by its README and list of files. It gets only what that takes.",
        "По мелочам Hegemon может спросить и другого агента, в которого вы вошли на компьютере: проверить рискованный шаг, назвать чат, описать проект по README и списку файлов. Он получит только нужное для этого.")
    val relay get() = tr("Hegemon's own server passes everything on encrypted and can't read your chats.", "Сервер Hegemon передаёт всё в зашифрованном виде и прочитать ваши чаты не может.")
    private val google get() = tr("Google keeps these conversations, its people may read them, and they're used to improve its products. Better not for private code.",
        "Google хранит эти разговоры, их могут читать его сотрудники, и по ним улучшают его продукты. Для закрытого кода лучше не брать.")
    fun no(e: Engine) = tr("Without your consent ${e.title} gets nothing from this device.", "Без вашего согласия ${e.title} ничего не получит с этого устройства.")
    fun company(e: Engine) = when (e) {
        Engine.Claude -> "Anthropic"; Engine.Codex -> "OpenAI"; Engine.Antigravity -> "Google"
        Engine.OpenCode -> tr("OpenCode and the model's company", "OpenCode и компания модели")
    }
}
