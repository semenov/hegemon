package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.IOException
import java.util.Locale

/** A speech model of the computer's (docs/protocol.md, Dictation on the computer). The list is its own: a new model needs no new app. */
@Serializable data class SpeechModel(
    val id: String, val name: String, val about: String = "", @SerialName("about_ru") val aboutRu: String = "", val languages: List<String> = emptyList(),
    /** It takes a few languages at once. */ val several: Boolean = false,
    /** absent, loading, preparing, ready, failed, cannot */ val state: String = "absent",
    val size: Long = 0, val done: Long = 0, val why: String? = null,
) {
    val goodFor get() = ServerText.own(about, aboutRu)
    val ready get() = state == "ready"
    val going get() = state == "loading" || state == "preparing"
    val progress get() = if (state == "preparing" || ready) 1f else if (size > 0) (done.toFloat() / size).coerceIn(0f, 1f) else 0f
    val mb get() = size / 1_000_000
}

/** How a loading goes: its speed over the last seconds, and whether anything comes at all. */
class Coming(private val world: World) {
    /** Bytes a second. */
    var speed by mutableStateOf(0.0); private set
    /** By the world's clock. */
    var lastByte by mutableStateOf(0L); private set
    private val marks = ArrayDeque<Pair<Long, Long>>()
    fun begin() { marks.clear(); speed = 0.0; lastByte = world.clock() }
    fun at(done: Long) {
        val t = world.clock()
        if (done < (marks.lastOrNull()?.second ?: 0)) marks.clear()
        if (marks.lastOrNull().let { it == null || done > it.second }) lastByte = t
        marks.addLast(t to done)
        while (t - marks.first().first > 8_000) marks.removeFirst()
        val (since, from) = marks.first()
        if (t - since > 1_000) speed = (done - from) * 1000.0 / (t - since)
    }
}

/** What stands between a tap on the microphone and the dictation. */
sealed interface SpeechAsk {
    data object Go : SpeechAsk
    /** The model is on its way, here or to the computer. */
    data object Loading : SpeechAsk
    /** Nothing anywhere yet: the phone is to load the model for itself, or the computer does it all. */
    data object Fetch : SpeechAsk
    /** This phone doesn't manage, and the computer could. */
    data object Weak : SpeechAsk
    /** All is there, and nobody has said yet that the sound goes to the computer. */
    data object Consent : SpeechAsk
    data class Download(val model: SpeechModel) : SpeechAsk
    /** The phone's language isn't the usual model's, and this one knows it. */
    data class Suited(val model: SpeechModel, val language: String) : SpeechAsk
    data object Away : SpeechAsk
    data class Say(val text: String) : SpeechAsk
}

/**
 * Who turns speech into text here: this phone itself with GigaAM v4 (OwnSpeech), if it manages, or the computer it's tied to, with that one or another of
 * its models (SpeechPlace.swift; docs/dictation.md). Which, and in what language, is this phone's own choice.
 */
class Speech(private val world: World) {
    enum class Place { Phone, Computer }

    @Serializable data class Kept(
        val model: String? = null, val languages: Map<String, List<String>> = emptyMap(),
        /** Told that the sound goes to the computer, and said yes. */ val agreed: Boolean = false,
        /** By computer: what it said last, for the time without a connection. */ val said: Map<String, List<SpeechModel>> = emptyMap(),
        /** Chosen by the person for GigaAM v4. Null: this phone, for as long as it manages. */ val place: Place? = null,
        /** The model is to come here: goes on after a break, also once the app was ended. From where, for a day (backend/speech.go). */
        val wanted: Boolean = false, val url: String? = null, val token: String? = null,
        /** Milliseconds a step took here last. */ val pace: Int? = null,
        /** The model is at work here: found at a start, it means that the app was ended in the middle. */ val trying: Boolean = false, /** So many times in a row. */ val strained: Int = 0,
        /** How loud the speaker is at this microphone, in dB (VoiceGate). */ val voice: Double? = null,
    )
    internal var kept by mutableStateOf(world.disk.speech() ?: Kept()); private set
    internal fun keep(k: Kept) { if (k == kept) return; kept = k; world.scope.launch(world.writing) { world.disk.saveSpeech(k) } }

    /** A dictation is over: one unlike the others doesn't change much. */
    internal fun spoke(db: Double) = keep(kept.copy(voice = kept.voice?.let { it + (db - it) * 0.3 } ?: db))

    val model get() = kept.model ?: OWN
    val agreed get() = kept.agreed
    val own = OwnSpeech(world, this)

    /** The computer it's tied to is the very one the window is on: its server recognizes, for the other devices too, the sound stays here and nothing is asked about it. */
    fun same(store: Store) = portHere(store.computer.id) != null
    /** This device is to have a model of its own beside the computer's. */
    fun phones(store: Store) = world.phone.able && !same(store)
    /** Where GigaAM v4 works, if it's the chosen one. Who has agreed to the computer already isn't asked anew. */
    fun ownPlace(store: Store) = if (!phones(store)) Place.Computer else kept.place ?: if (kept.agreed || own.trouble != null) Place.Computer else Place.Phone
    /** Which it is now. One who speaks what this phone's model doesn't know is offered the computer's first. */
    private fun place(store: Store) = if (model != OWN || kept.model == null && !own.speaks) Place.Computer else ownPlace(store)
    fun choose(p: Place) { keep(kept.copy(place = p, agreed = kept.agreed || p == Place.Computer)); Log.add("speech: on ${if (p == Place.Phone) "this phone" else "the computer"}, as chosen") }

    /** This phone does it: it's to, or the computer can't just now and the model here knows what's spoken. */
    fun here(store: Store) = own.model.ready && (place(store) == Place.Phone || spare && (store.connection is Connection.Offline || store.server?.can("hearing") == false || state(store)?.ready == false))
    val spare get() = own.model.ready && (if (model == OWN) emptyList() else languages(model).ifEmpty { listOf(Language.spoken.firstOrNull() ?: "ru") }).all { it in OwnSpeech.languages }
    /** What the microphone shows: the model it would go by. Null: not known yet. */
    fun shown(store: Store) = if (place(store) == Place.Phone || here(store)) own.model else state(store)
    /** What's spoken to it; none: it finds out itself. */
    fun languages(model: String) = kept.languages[model].orEmpty()
    fun pick(model: String) { keep(kept.copy(model = model)); Log.add("speech: by $model, as chosen") }
    fun speak(l: List<String>, to: String) { keep(kept.copy(languages = if (l.isEmpty()) kept.languages - to else kept.languages + (to to l))) }
    /** Where nothing leaves the computer there's nothing to agree to, and it isn't a yes for another one. */
    fun agree(store: Store) { if (!same(store)) keep(kept.copy(agreed = true)) }
    private fun allowed(store: Store) = agreed || same(store)

    fun models(store: Store) = kept.said[store.computer.id].orEmpty()
    /** The chosen one, or another. */
    fun state(store: Store, id: String = model) = models(store).firstOrNull { it.id == id }
    fun name(store: Store) = if (model == OWN) own.model.name else state(store)?.name ?: ""
    /** The first that knows what this phone's owner speaks, where the usual one doesn't and nobody has chosen. */
    private fun suited(store: Store): Pair<SpeechModel, String>? {
        val l = Language.spoken.firstOrNull() ?: return null
        if (kept.model != null || own.speaks) return null
        return models(store).firstOrNull { it.id != OWN && it.state != "cannot" && l in it.languages }?.let { it to l }
    }

    suspend fun refresh(store: Store) {
        val rows = (store.call("GET", "/api/hearing") as? JsonObject)?.get("models")
        took(rows.readRows(SpeechModel.serializer()), store)
    }
    /** What the microphone looks like depends on it. */
    fun look(store: Store) { if (store.server?.can("hearing") == true) store.quietly { refresh(store) } }

    /** May one begin? If the computer is known to be ready it isn't asked again: the first words wait for nobody. */
    suspend fun before(store: Store): SpeechAsk {
        val can = store.server?.can("hearing")
        // This phone doesn't manage, and nobody has said what to do about it
        val weak = phones(store) && model == OWN && own.speaks && kept.place == null && !agreed && own.trouble != null
        if (weak && can == true && store.connection !is Connection.Offline) return SpeechAsk.Weak
        if (here(store)) return SpeechAsk.Go
        if (place(store) == Place.Phone || weak && can == false) return if (own.model.going) SpeechAsk.Loading else if (store.connection is Connection.Offline) SpeechAsk.Say(tr("Speech recognition has to be downloaded first, and there's no connection to the computer now.", "Сначала нужно скачать распознавание речи, а связи с компьютером сейчас нет.")) else SpeechAsk.Fetch
        if (store.connection is Connection.Offline) return SpeechAsk.Away
        if (store.server?.can("hearing") == false) return SpeechAsk.Say(Update.cannot(store.server))
        if (allowed(store) && state(store)?.ready == true && suited(store) == null) return SpeechAsk.Go
        try { refresh(store) } catch (e: IOException) { return SpeechAsk.Say(e.shown) }
        suited(store)?.let { (m, l) -> if (!m.ready) return SpeechAsk.Suited(m, l); pick(m.id) }
        val m = state(store) ?: return SpeechAsk.Say(Update.cannot(store.server))
        return when {
            m.ready -> if (allowed(store)) SpeechAsk.Go else SpeechAsk.Consent
            m.going -> SpeechAsk.Loading
            m.state == "cannot" -> SpeechAsk.Say(ServerText.show(m.why.orEmpty()))
            else -> SpeechAsk.Download(m)
        }
    }

    // The loading

    /** Of the chosen one, to the computer. */
    val coming = Coming(world)
    private var watching: Job? = null
    private var watched: Store? = null

    private fun took(models: List<SpeechModel>, store: Store) {
        keep(kept.copy(said = kept.said + (store.computer.id to models)))
        state(store)?.takeIf { it.state == "loading" }?.let { coming.at(it.done) }
    }
    private fun change(id: String, store: Store, to: (SpeechModel) -> SpeechModel) = took(models(store).map { if (it.id == id) to(it) else it }, store)

    /** Has the computer load it, and follows that until it's over. */
    fun load(store: Store, id: String = model) {
        coming.begin()
        change(id, store) { it.copy(state = "loading", done = 0, why = null) }
        follow(store) {
            try { store.call("POST", "/api/hearing", which(id)); true } catch (e: IOException) {
                change(id, store) { it.copy(state = "failed", why = e.shown) }
                models(store).any { it.going } // asked again, the computer wouldn't say why
            }
        }
    }
    /** Also a load begun before, or from another device. */
    fun watch(store: Store) { if (watching?.isActive != true || watched !== store) follow(store) { true } }

    /** Stops the loading, or removes it. */
    fun remove(store: Store, id: String = model) = follow(store) { try { store.call("DELETE", "/api/hearing", which(id)) } catch (e: IOException) { store.problem = e.shown }; true }
    private fun which(id: String) = buildJsonObject { put("model", id) }

    private fun follow(store: Store, first: suspend () -> Boolean) {
        watching?.cancel(); watched = store
        watching = world.scope.launch {
            if (!first()) return@launch
            while (true) {
                // No connection: it goes on there
                try { refresh(store); if (models(store).none { it.going }) return@launch } catch (_: IOException) {}
                delay(700)
            }
        }
    }

    /** The computer hasn't got it, though we thought so. */
    fun gone(store: Store) = change(model, store) { it.copy(state = "absent", done = 0) }

    companion object {
        /** The one that's taken while nobody has chosen, by the computer's name for it. */
        const val OWN = "gigaam-v4"
        const val NAME = "GigaAM v4"
        /** Said before the first sound goes there. */
        fun goes(store: Store) = if (store.speech.same(store)) tr("The sound stays on this computer and isn't kept.", "Звук останется на этом компьютере и не сохранится.")
            else if (DESK) tr("What you dictate goes encrypted to the other computer, the one you're connected to, is recognized there and isn't kept.", "Звук уйдёт в зашифрованном виде на другой компьютер, к которому вы подключены, распознается там и не сохранится.")
            else tr("What you dictate goes to your computer encrypted, is recognized there and isn't kept.", "Звук уйдёт на ваш компьютер в зашифрованном виде, распознается там и не сохранится.")
        /** The question. */
        val move get() = if (DESK) tr("Recognize speech on the other computer?", "Распознавать речь на другом компьютере?") else tr("Recognize speech on the computer?", "Распознавать речь на компьютере?")
        val here get() = if (DESK) tr("On this computer", "На этом компьютере") else tr("On this phone", "На этом телефоне")
        fun there(store: Store) = if (store.speech.same(store)) here else if (DESK) tr("On the other computer", "На другом компьютере") else tr("On the computer", "На компьютере")
        /** By the system's name for it. `alone`: with a capital, in a list of its own. */
        fun language(code: String, alone: Boolean = true): String {
            val l = Language.locale; val name = Locale.forLanguageTag(code).getDisplayLanguage(l).ifEmpty { code }
            return if (alone) name.replaceFirstChar { it.titlecase(l) } else if (Language.tongue == Tongue.English || Language.tongue == Tongue.German) name else name.replaceFirstChar { it.lowercase(l) }
        }
    }
}
