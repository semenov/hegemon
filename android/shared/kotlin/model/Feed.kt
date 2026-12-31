package ai.semenov.hegemon

import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/**
 * A row of the chat's lazy list. An answer isn't one row but one for each of its blocks: a long one then comes onto the screen piece by piece, and a
 * growing one draws only its end. `key` stays the same as long as it's the same thing; What isn't an item's
 * begins with a space, which no ID does. `room`: the room above it, in dp.
 */
sealed class Line(val key: String, val room: Int) {
    class Earlier(val count: Int) : Line(" earlier", 0)
    class Day(val at: Long, room: Int, of: String) : Line(" day $of", room)
    /** An item in one piece: a bubble, a card, a line. */
    class Whole(val row: ChatModel.Row, room: Int) : Line(row.box.id, room)
    /** A block of an answer; the first has the answer's own room, the others go by what's before them (`gap`). */
    class Piece(val box: ItemBox, val n: Int, room: Int) : Line("${box.id}#$n", room)
    /** The question an answer ends with. */
    class Asks(val box: ItemBox, room: Int) : Line("${box.id}?", room)
    /** The time under a step that ended a minute or more after the last time shown. */
    class Time(val at: Long, of: String) : Line(" time $of", 6)
    data object Working : Line(" working", 14)
    data object Background : Line(" background", 16)
    data object End : Line(" end", 0)

    val item: Item? get() = when (this) { is Whole -> row.item; is Piece -> box.item; is Asks -> box.item; else -> null }
}

/** The rows of a chat as they stand; asked for by the list, made anew only when one comes or goes. */
class Feed(private val chat: ChatModel) {
    /** What was said before the agent last began anew is one row until it's asked for. */
    var unfolded by mutableStateOf(false)

    val lines by derivedStateOf {
        val all = chat.visible; val out = ArrayList<Line>(all.size + 8)
        val cut = if (unfolded) 0 else maxOf(0, all.indexOfLast { cuts(it.item) })
        val before = all.subList(0, cut).count { it.item.kind == "user" || it.item.kind == "text" } + chat.earlier
        if (before > 0) out += Line.Earlier(before)
        var last: Long? = null; var shown: Long? = null; var prev: Item? = null
        for (i in cut..<all.size) {
            val row = all[i]; val it = row.item; val at = it.at
            var room = if (prev == null && before > 0) 20 else room(it, prev)
            if (at != null) {
                if (last?.let { l -> Times.sameDay(l, at) } != true) { out += Line.Day(at, room + if (prev == null) 0 else 12, it.id); room = 14 }
                last = at
            }
            if (it.kind == "text") {
                for (n in row.box.parts.indices) out += Line.Piece(row.box, n, if (n == 0) room else -1)
                if (row.box.asks) out += Line.Asks(row.box, if (row.box.parts.isEmpty()) room else 14)
            } else out += Line.Whole(row, room)
            if (it.kind == "user" || it.kind == "turn") shown = at ?: shown
            else if (at != null && it.state != "running" && it.state != "streaming") {
                val next = all.getOrNull(i + 1)?.item?.kind; val end = at + (it.durationMs ?: 0); val s = shown
                if (next != null && next != "turn" && next != "user" && s != null && end - s >= 60_000) { out += Line.Time(end, it.id); shown = end }
            }
            prev = it
        }
        if (chat.state.works) out += Line.Working
        if (chat.state.background.isNotEmpty()) out += Line.Background
        out += Line.End
        out
    }

    companion object {
        /** The conversation begins anew for the agent there. */
        fun cuts(it: Item) = it.kind == "compact" && !it.auto || it.kind == "fresh"
        fun room(it: Item, prev: Item?) = when {
            prev == null -> 0
            it.kind == "user" -> 26
            it.kind == "turn" -> 8
            it.kind == "tool" && prev.kind == "tool" -> 6
            prev.kind == "user" -> 18
            else -> 14
        }
    }
}
