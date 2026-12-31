package ai.semenov.hegemon

import kotlinx.serialization.Serializable

/** The page on top, and where a notification leads: a chat, a task's page or one of the inbox; none of them is the list. */
data class Place(val chat: String? = null, val task: String? = null, val entry: String? = null) {
    val nowhere get() = this == Place()

    /** What the note is about is on this page: as the server has it (backend/looking.go). */
    fun shows(n: PushNote) = when {
        entry != null -> entry == n.entry
        task != null -> task == n.task
        else -> chat != null && chat == n.chat
    }
}

/** What a notification says, encrypted by the computer (backend/push.go) for this phone alone. */
@Serializable data class PushNote(val title: String, val body: String, val chat: String = "", val task: String = "", val entry: String = "",
    /** "1": an answer that asks for nothing. */ val done: String = "",
    /** How it can be answered right there (docs/protocol.md, Notifications): what the buttons do, where the answer goes, the ready answers, and whom words go to. */
    val `do`: String = "", val to: String = "", val picks: List<String> = emptyList(), val agent: String = "",
    /** "1": no sound; over the connection alone, as `at`. */ val quiet: String = "", val at: Long = 0) {
    val place get() = Place(chat.ifEmpty { null }, task.ifEmpty { null }, entry.ifEmpty { null })
}

/** Where this device's notifications go; an empty token, nowhere: they aren't allowed here. */
data class PushAddress(val token: String, val lang: String)

/** What a computer's store needs of the notifications; the tests have none. */
interface Told {
    /** Null: there's nothing to tell the computer yet. */
    fun address(): PushAddress? = null
    /** That page is on the screen: what stands in the shade about it goes. */
    fun seen(computer: String, place: Place) {}
    /** What waits there now; what was answered elsewhere goes from the shade. */
    fun waits(computer: String, entries: Set<String>) {}
    /** It's not tied any more. */
    fun forget(computer: String) {}
}

