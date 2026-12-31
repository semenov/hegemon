package ai.semenov.hegemon

import androidx.compose.runtime.Composable
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import kotlinx.serialization.Serializable

/** A page of the app. Kept with the screen's state, so that Android, having ended the app, opens it where one was. */
@Serializable sealed interface Route {
    @Serializable data object Home : Route
    @Serializable data class Chat(val id: String) : Route
    /** A project before its first message; "" a new one, not named yet; `create`: a new one of this name. */
    @Serializable data class Draft(val project: String, val create: Boolean = false) : Route
    @Serializable data object GeneralDraft : Route
    @Serializable data object NewTopic : Route
    /** All projects' tasks, from that section on. */
    @Serializable data class Tasks(val stage: String? = null) : Route
    @Serializable data class Task(val chat: String, val id: String) : Route
    @Serializable data object Done : Route
    @Serializable data object Feed : Route
    @Serializable data object Inbox : Route
    @Serializable data class Waiting(val entry: String) : Route
    @Serializable data object Usage : Route
    @Serializable data object Settings : Route
    @Serializable data object Devices : Route
    @Serializable data object AddDevice : Route
    @Serializable data object Account : Route
    /** Ties one more computer, or this one again. */
    @Serializable data class Pair(val again: Boolean = false) : Route
}

/** What's open on each computer, by its ID, and which half of its main screen is on. */
class Pages private constructor(was: Kept) {
    @Serializable private data class Kept(val open: Map<String, List<Route>> = emptyMap(), val topics: Set<String> = emptySet())

    private val open = mutableStateMapOf<String, List<Route>>().apply { putAll(was.open) }
    private val halves = mutableStateMapOf<String, Boolean>().apply { was.topics.forEach { put(it, true) } }

    fun of(computer: String) = open[computer] ?: home
    /** A second tap while the page is on its way opens it once. */
    fun go(computer: String, r: Route) { val now = of(computer); if (now.last() != r) open[computer] = now + r }
    fun back(computer: String) { val now = of(computer); if (now.size > 1) open[computer] = now.dropLast(1) }
    fun home(computer: String) { open.remove(computer) }
    /** A computer was tied: the page that did it goes, and the settings it was opened from. */
    fun tied() { for ((c, all) in open.toMap()) if (all.any { it is Route.Pair }) home(c) }

    fun onTopics(computer: String) = halves[computer] == true
    fun turn(computer: String, topics: Boolean) { halves[computer] = topics }

    companion object {
        private val home = listOf<Route>(Route.Home)
        private val saver = Saver<Pages, String>({ p -> wire.encodeToString(Kept.serializer(), Kept(p.open.toMap(), p.halves.filterValues { it }.keys.toSet())) },
            { s -> Pages(try { wire.decodeFromString(Kept.serializer(), s) } catch (_: IllegalArgumentException) { Kept() }) })
        @Composable fun remembered() = rememberSaveable(saver = saver) { Pages(Kept()) }
    }
}
