package ai.semenov.hegemon

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import kotlinx.serialization.Serializable

/** A page of the app. Kept with the screen's state, so that Android, having ended the app, opens it where one was. */
@Serializable sealed interface Route {
    @Serializable data object Home : Route
    /** `write`: to say something there at once; `at`: it opens at that item. */
    @Serializable data class Chat(val id: String, val write: Boolean = false, val at: String? = null) : Route
    /** Words looked for in one chat, and the conversation around a message that has them. */
    @Serializable data class Search(val chat: String) : Route
    @Serializable data class Found(val chat: String, val item: String, val at: Long, val words: String) : Route
    /** A project before its first message; "" a new one, not named yet; `create`: a new one of this name. */
    @Serializable data class Draft(val project: String, val create: Boolean = false) : Route
    @Serializable data object GeneralDraft : Route
    @Serializable data object NewTopic : Route
    /** All projects' tasks, from that section on. */
    @Serializable data class Tasks(val stage: String? = null) : Route
    /** One project's, by its chat. */
    @Serializable data class ProjectTasks(val chat: String) : Route
    /** `key`: its number, by which an old one is found. */
    @Serializable data class Task(val chat: String, val id: String, val key: String? = null) : Route
    /** A task's own talk with its agent, a chat only to read: its `room`. */
    @Serializable data class Session(val chat: String, val task: String, val room: String) : Route
    /** What it changed: the files, and one of them, by its place among all. */
    @Serializable data class TaskChanges(val chat: String, val id: String) : Route
    @Serializable data class Change(val chat: String, val id: String, val at: Int) : Route
    @Serializable data object Done : Route
    @Serializable data object Feed : Route
    @Serializable data object Inbox : Route
    /** What of one project waits, and has waited. */
    @Serializable data class Questions(val chat: String) : Route
    @Serializable data class Waiting(val entry: String) : Route
    @Serializable data object Usage : Route
    /** Of one subscription, project, task or model, `name` of `axis`; of all there is, in more detail, with "". */
    @Serializable data class UsageOf(val axis: String, val name: String, val days: Int) : Route
    @Serializable data object Settings : Route
    @Serializable data object Deleted : Route
    @Serializable data class Files(val project: String) : Route
    /** What's changed there since the last commit. */
    @Serializable data class FileChanges(val project: String) : Route
    /** `was`: gone from the disk, as in the last commit; `lines`: those a link led to. */
    @Serializable data class File(val project: String, val path: String, val was: Boolean = false, val lines: Lines? = null) : Route
    /** What the project shows on the computer: `url` of a server there, asked for by the chat's `chat`, or a page of its files, `src`, linked in that chat (in `task`) or lying in `project`. */
    @Serializable data class Site(val chat: String? = null, val project: String? = null, val url: String? = null, val src: String? = null, val task: String? = null) : Route
    /** A file that a link brought, on this device's disk; whose words had the link, and the lines it names. */
    @Serializable data class Paper(val file: String, val chat: String, val task: String? = null, val lines: Lines? = null) : Route
    /** Which agents may get the person's data. */
    @Serializable data object Consent : Route
    /** The speech models. */
    @Serializable data object Speech : Route
    /** Those kept on the computer: of a chat's project or topic and those for all; all of them without one. */
    @Serializable data class Secrets(val project: String? = null) : Route
    @Serializable data object Devices : Route
    @Serializable data object AddDevice : Route
    @Serializable data object Account : Route
    /** Ties one more computer, or this one again. */
    @Serializable data class Pair(val again: Boolean = false) : Route
}

/** What the page shows, for the notifications: the computer sends none about it. */
val Route.place get() = when (this) { is Route.Chat -> Place(chat = id); is Route.Task -> Place(task = id); is Route.Waiting -> Place(entry = entry); else -> Place() }
/** Where a tapped notification leads, in the order the iPhone has (Push.swift). */
val Place.route: Route? get() = if (task != null && chat != null) Route.Task(chat, task) else if (entry != null) Route.Waiting(entry) else chat?.let(Route::Chat)

/** A chat, or one that isn't begun: what stands beside the list by itself. */
val Route.talks get() = this is Route.Chat || this is Route.Draft || this == Route.GeneralDraft || this == Route.NewTopic

/** How a page is left: back to the one before; closed, if it lies over the chat beside the list; not at all, if it's the chat itself. */
enum class Leaving { Back, Close, Stays;
    /** `open`: without the main screen, which stands beside them. */
    companion object { fun of(open: List<Route>, r: Route): Leaving { val at = open.indexOf(r); return if (at == 0) (if (r.talks) Stays else Close) else if (at == 1 && open[0].talks && !r.talks) Close else Back } }
}
val LocalLeaving = staticCompositionLocalOf { Leaving.Back }
/** What's open beside the list; null where the list has the whole screen. */
val LocalBeside = staticCompositionLocalOf<Route?> { null }

/** What's open on each computer, by its ID, and which half of its main screen is on. */
class Pages private constructor(was: Kept) {
    @Serializable private data class Kept(val open: Map<String, List<Route>> = emptyMap(), val topics: Set<String> = emptySet())

    private val open = mutableStateMapOf<String, List<Route>>().apply { putAll(was.open) }
    private val halves = mutableStateMapOf<String, Boolean>().apply { was.topics.forEach { put(it, true) } }

    fun of(computer: String) = open[computer] ?: home
    /** A page that's open already isn't opened over itself, however one came round to it: what lay over it goes. So a second tap opens it once, too. */
    fun go(computer: String, r: Route) { val now = of(computer); if (now.last() != r) open[computer] = onto(now, r) }
    /** What was to become `r` has: back doesn't lead there any more. Not if the person has gone elsewhere meanwhile. */
    fun instead(computer: String, was: Route, r: Route) { val now = of(computer); if (now.last() == was) open[computer] = now.dropLast(1) + r }
    /** From the list that stands beside the pages: a chat takes the place of all that's open; anything else opens over the chat, in place of what lay there. */
    fun beside(computer: String, r: Route) { val now = of(computer); if (now.last() != r) open[computer] = aside(now, r) }
    fun back(computer: String) { val now = of(computer); if (now.size > 1) open[computer] = now.dropLast(1) }
    fun home(computer: String) { open.remove(computer) }
    /** From a notification: over the main screen, whatever was open before, so that back leads to the list. */
    fun lead(computer: String, r: Route) { if (of(computer).last() != r) open[computer] = home + r }
    /** A computer was tied: the page that did it goes, and the settings it was opened from. */
    fun tied() { for ((c, all) in open.toMap()) if (all.any { it is Route.Pair }) home(c) }

    /** The list's search was asked for by a key. */
    var seeking by mutableStateOf(false)
    fun onTopics(computer: String) = halves[computer] == true
    fun turn(computer: String, topics: Boolean) { halves[computer] = topics }

    companion object {
        private val home = listOf<Route>(Route.Home)
        /** A page a debug build was told to open, `{"type":"ai.semenov.hegemon.Route.Settings"}` */
        var asked by mutableStateOf<Route?>(null)
        fun ask(page: String) { asked = try { wire.decodeFromString(Route.serializer(), page) } catch (e: IllegalArgumentException) { Log.add("no such page: $e"); null } }
        private val Route.spot: Any get() = when (this) { is Route.Chat -> "chat $id"; is Route.Task -> "task $id"; is Route.Session -> "session $room"; is Route.Tasks -> "tasks"; else -> this }
        internal fun onto(now: List<Route>, r: Route): List<Route> { val at = now.indexOfFirst { it.spot == r.spot }; return if (at < 0) now + r else now.take(at) + r }
        internal fun aside(now: List<Route>, r: Route) = home + if (r.talks) listOf(r) else listOfNotNull(now.getOrNull(1)?.takeIf { it.talks }, r)
        private val saver = Saver<Pages, String>({ p -> wire.encodeToString(Kept.serializer(), Kept(p.open.toMap(), p.halves.filterValues { it }.keys.toSet())) },
            { s -> Pages(try { wire.decodeFromString(Kept.serializer(), s) } catch (_: IllegalArgumentException) { Kept() }) })
        @Composable fun remembered() = rememberSaveable(saver = saver) { Pages(Kept()) }
    }
}
