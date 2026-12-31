package ai.semenov.hegemon

import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.contextmenu.builder.item
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.intOrNull

/** A message with the words that are looked for (ChatSearch.swift). The computer looks through all of the chat, its old part too (backend/chat_search.go). */
@Immutable @Serializable data class FoundMessage(val id: String, val ts: String = "", /** The person's own; else `by`, or the chat's agent. */ val mine: Boolean = false, val by: Author? = null, val found: String = "") {
    val at: Long? get() = moment(ts)
    fun who(chat: ChatMeta) = if (mine) Author("user").words() else by?.words(chat.name) ?: chat.agent.title
}

/** What's looked for, as the computer reads it: every word, ё as е; and where it stands in a text. */
@Immutable class SearchWords(query: String) {
    val words = plain(query).split(Regex("\\s+")).filter { it.isNotEmpty() }
    /** All the places: of the words together, or, if they stand nowhere so, of each. */
    fun places(text: String): List<IntRange> {
        if (words.isEmpty()) return emptyList()
        val s = plain(text)
        fun all(w: String): List<IntRange> { val out = ArrayList<IntRange>(); var i = s.indexOf(w, 0, true); while (i >= 0) { out += i..<i + w.length; i = s.indexOf(w, i + w.length, true) }; return out }
        return all(words.joinToString(" ")).ifEmpty { words.flatMap(::all).sortedBy { it.first } }
    }
    /** Of the same length as before, for the places in it to be those in the text. */
    private fun plain(s: String) = s.replace('ё', 'е').replace('Ё', 'Е')
}

/** The search's page: what's typed, and what the computer has found for it. */
class ChatSearching(private val store: Store, val chat: String) {
    var found by mutableStateOf<List<FoundMessage>?>(null); private set
    /** What `found` is for. */
    var words by mutableStateOf(SearchWords("")); private set
    var next by mutableStateOf(""); private set
    var problem by mutableStateOf<String?>(null); private set
    private var asked = ""

    suspend fun find(q: String) {
        problem = null
        if (q == asked && found != null) return // back from what was found
        if (q.isEmpty()) { asked = ""; found = null; next = ""; return }
        delay(250)
        try { val (all, more) = ask(q, ""); asked = q; found = all; next = more; words = SearchWords(q) } catch (e: IOException) { asked = ""; found = null; next = ""; problem = e.shown }
    }
    suspend fun more() {
        val q = asked; val from = next; if (from.isEmpty()) return
        val (all, more) = try { ask(q, from) } catch (_: IOException) { return }
        if (q == asked && from == next) { val had = found.orEmpty(); found = (had + all).distinctBy { it.id }; next = more }
    }
    private suspend fun ask(q: String, before: String): Pair<List<FoundMessage>, String> {
        val b = store.call("GET", "/api/chats/$chat/search?q=${encoded(q)}&before=${encoded(before)}", timeout = 40_000)
        return (b as? JsonObject)?.get("found").readRows(FoundMessage.serializer()) to (b as? JsonObject)?.text("next").orEmpty()
    }
}

/** The conversation around a found message, as it was: to read, with more of it on both sides. The chat itself keeps its place. */
class ChatPiece(private val store: Store, private val chat: OpenChat) {
    val model = ChatModel(chat.id); val feed = Feed(model).also { it.unfolded = true }
    var problem by mutableStateOf<String?>(null); private set
    /** The side that's on its way: before what's here, or after. */
    var fetching by mutableStateOf<Boolean?>(null); private set

    suspend fun load(item: String) {
        problem = null
        try { val p = ask("item", item); model.piece(p.items, chat.model.meta, chat.model.todos, chat.model.done, p.earlier, p.later) } catch (e: IOException) { problem = e.shown }
    }
    fun more(before: Boolean, placing: (() -> Unit) -> Unit) {
        val edge = (if (before) model.boxes.firstOrNull { it.item.hasId } else model.boxes.lastOrNull { it.item.hasId })?.id ?: return
        if (fetching != null) return
        fetching = before
        store.quietly { try { val p = ask(if (before) "before" else "after", edge); if (before) placing { model.before(p.items, p.earlier) } else model.after(p.items, p.later) } finally { fetching = null } }
    }

    private class Part(val items: List<ItemBox>, val earlier: Int, val later: Int)
    private suspend fun ask(what: String, item: String): Part {
        val b = store.call("GET", "/api/chats/${chat.id}/around?$what=${encoded(item)}", timeout = 40_000)
        fun n(key: String) = ((b as? JsonObject)?.get(key) as? JsonPrimitive)?.intOrNull ?: 0
        return Part(withContext(Dispatchers.Default) { b.all("items").map { ItemBox(Item.read(it), true) } }, n("earlier"), n("later"))
    }
}
