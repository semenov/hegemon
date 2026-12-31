package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.SubcomposeLayout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import kotlin.math.max

private val head = ui(13, FontWeight.SemiBold, Theme.muted).airy(1.25f)
private val cell = ui(14, color = Theme.text.copy(alpha = 0.92f)).airy(1.25f)

/**
 * A table fits the answer's width, its cells wrap and no word is broken; where the words don't fit so, or with more than four columns, each row is a
 * card (Tables.swift, the user's choice). Every cell is a text of its own, so a table that's being written draws only its last one anew.
 */
@Composable fun TableView(rows: List<List<Words>>, modifier: Modifier = Modifier) {
    val n = rows.maxOf { it.size }
    Box(modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Theme.surface)) {
        if (n > 4) return@Box Cards(rows)
        SubcomposeLayout { limits ->
            val pad = 12.dp.roundToPx(); val gap = 14.dp.roundToPx(); val rowGap = 9.dp.roundToPx()
            val width = limits.maxWidth - 2 * pad - gap * (n - 1)
            val cells = subcompose("cells") {
                rows.forEachIndexed { r, row -> repeat(n) { c -> Rich(row.getOrNull(c) ?: Words(""), if (r == 0) head else cell, if (r == 0) Modifier.semantics { heading() } else Modifier) } }
            }
            // The narrowest a text can be is its longest word
            val least = IntArray(n) { c -> rows.indices.maxOf { cells[it * n + c].minIntrinsicWidth(Constraints.Infinity) } }
            if (least.sum() > width) {
                val card = subcompose("cards") { Cards(rows) }.map { it.measure(limits) }
                return@SubcomposeLayout layout(limits.maxWidth, card.sumOf { it.height }) { card.forEach { it.place(0, 0) } }
            }
            val ideal = IntArray(n) { c -> rows.indices.maxOf { cells[it * n + c].maxIntrinsicWidth(Constraints.Infinity) } }
            val widths = columns(ideal, least, width)
            val placed = cells.mapIndexed { i, m -> m.measure(Constraints.fixedWidth(max(0, widths[i % n]))) }
            val heights = rows.indices.map { r -> (0..<n).maxOf { placed[r * n + it].height } }
            val rules = subcompose("rules") { repeat(rows.size - 1) { Box(Modifier.background(Theme.line)) } }.map { it.measure(Constraints.fixed(limits.maxWidth - 2 * pad, 1.dp.roundToPx())) }
            layout(limits.maxWidth, 2 * pad + heights.sum() + 2 * rowGap * (rows.size - 1)) {
                var y = pad
                for (r in rows.indices) {
                    var x = pad
                    for (c in 0..<n) { placed[r * n + c].placeRelative(x, y); x += widths[c] + gap }
                    y += heights[r] + rowGap
                    rules.getOrNull(r)?.placeRelative(pad, y)
                    y += rowGap
                }
            }
        }
    }
}

/** A column that fits in a fair share takes what it needs, one whose longest word is wider than that takes the word; the rest share what's left. */
internal fun columns(ideal: IntArray, least: IntArray, width: Int): IntArray {
    val out = IntArray(ideal.size); var left = width; val open = ideal.indices.toMutableSet()
    while (open.isNotEmpty()) {
        val fair = left / open.size
        val fixed = open.filter { ideal[it] <= fair || minOf(least[it], ideal[it]) >= fair }
        if (fixed.isEmpty()) { open.forEach { out[it] = fair }; break }
        for (c in fixed) { out[c] = if (ideal[c] <= fair) ideal[c] else minOf(least[c], ideal[c]); left -= out[c]; open -= c }
    }
    return out
}

/** Each row a card: the first cell its title, the others under it with their column's name. */
@Composable private fun Cards(rows: List<List<Words>>) = Column(Modifier.fillMaxWidth()) {
    val names = rows.first()
    rows.drop(1).forEachIndexed { r, row ->
        if (r > 0) Box(Modifier.fillMaxWidth().height(1.dp).background(Theme.line))
        Column(Modifier.padding(12.dp), Arrangement.spacedBy(5.dp)) {
            Rich(row[0], ui(15, FontWeight.SemiBold, Theme.text).airy(1.25f))
            row.forEachIndexed { c, w ->
                if (c > 0 && w.source.isNotEmpty()) Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(names.getOrNull(c)?.runs?.joinToString("") { it.text }.orEmpty(), (if (LocalDensity.current.fontScale > 1.3f) Modifier.weight(0.7f) else Modifier.width(92.dp)).alignByBaseline(), style = ui(12, FontWeight.Medium, Theme.muted))
                    Rich(w, cell, Modifier.weight(1f).alignByBaseline())
                }
            }
        }
    }
}
