package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.relocation.BringIntoViewRequester
import androidx.compose.foundation.relocation.bringIntoViewRequester
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch

private val keeps = Saver<ModelPick?, String>({ it?.let { p -> p.model + "\n" + p.effort } ?: "" }, { s -> if ('\n' in s) ModelPick(s.substringBefore('\n'), s.substringAfter('\n')) else null })

/**
 * Where a model is picked and how hard it thinks (ModelSheet.swift; docs/chat-ui.md): the agents, an agent's models, the chosen one's levels, a button.
 * What's picked takes effect once, when the panel closes, however it does: each change leaves a line in the chat and goes to its tasks. But over to another
 * agent only by the button (`begun`: it's a chat that has one), and so whatever has a question to be answered first (`ask`), which comes in this same panel.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable fun ModelPanel(store: Store, now: ModelPick, begun: Boolean, ask: (ModelPick) -> SwitchAsk?, close: () -> Unit,
    /** A task's: the row that leaves it to the chat, with what that has now, and the agent it opens at. */ asChat: String? = null, startsAt: Engine? = null, set: (ModelPick) -> Unit) {
    val models = store.models; val own = Engine.running(now.model)
    var tab by rememberSaveable { mutableStateOf(startsAt ?: own) }; var picked by rememberSaveable(stateSaver = keeps) { mutableStateOf<ModelPick?>(now) }
    /** Another agent's model: only the button takes it. */
    var other by rememberSaveable(stateSaver = keeps) { mutableStateOf<ModelPick?>(null) }
    var asking by remember { mutableStateOf<SwitchAsk?>(null) }
    val state = rememberModalBottomSheetState(skipPartiallyExpanded = true); val scope = rememberCoroutineScope()

    val elsewhere = begun && tab != own; val here = (if (elsewhere) other else picked)?.takeIf { it != ModelPick.asChat && Engine.running(it.model) == tab }
    val offered = store.offered(tab).filter { asChat == null || it.value != "default" }; val chosen = here?.let { p -> offered.firstOrNull { it.holds(p.model) } }
    fun take(p: ModelPick) { if (elsewhere) other = p else picked = p }
    fun shut(then: () -> Unit) { scope.launch { state.hide() }.invokeOnCompletion { close(); then() } }
    // Closed with a question not answered, it's as it was
    fun left() { close(); picked?.let { if (it != now && ask(it) == null) set(it) } }

    ModalBottomSheet({ left() }, sheetState = state, sheetMaxWidth = 640.dp, containerColor = Theme.surface) {
        val q = asking; val density = LocalDensity.current; var high by remember { mutableIntStateOf(0) } // as it opened: the agents don't move under the finger
        val most = (LocalConfiguration.current.screenHeightDp * 0.8f).dp
        if (q != null) SwitchQuestion(q, no = { asking = null }) { shut { set(if (elsewhere) other!! else picked!!) } }
        else Column(Modifier.fillMaxWidth().then(if (high == 0) Modifier.heightIn(max = minOf(most, 640.dp)).onSizeChanged { high = it.height } else Modifier.height(with(density) { high.toDp() })).navigationBarsPadding()) {
            if (asChat != null) { val on = picked == ModelPick.asChat
                Row(Modifier.padding(horizontal = 22.dp).padding(bottom = 14.dp).fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).selectable(on, role = Role.RadioButton) { picked = ModelPick.asChat }.heightIn(min = 50.dp).padding(horizontal = 16.dp, vertical = 10.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) { Text(tr("As the chat", "Как в чате"), style = ui(16, FontWeight.Medium)); Text(asChat, style = ui(13, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis) }
                    Sign(Glyph.Check, 14, Theme.accent, Modifier.alpha(if (on) 1f else 0f))
                }
            }
            val agents = Engine.entries.filter { store.offered(it).isNotEmpty() }
            if (agents.size > 1) Segments(agents, tab, { it.title }, Modifier.padding(horizontal = 22.dp).padding(bottom = 12.dp)) { tab = it }
            Column(Modifier.weight(1f, false).heightIn(min = 220.dp).verticalScroll(remember(tab) { androidx.compose.foundation.ScrollState(0) }).padding(horizontal = 22.dp).selectableGroup(), Arrangement.spacedBy(14.dp)) {
                for ((title, some) in parts(tab, offered)) Column(verticalArrangement = Arrangement.spacedBy(7.dp)) {
                    if (title.isNotEmpty()) Text(title, Modifier.padding(start = 4.dp), style = ui(13, color = Theme.muted))
                    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised)) {
                        some.forEachIndexed { i, x ->
                            if (i > 0) Between()
                            // Another model of the same agent keeps the level, if it has it; the agents' levels cost differently
                            ModelRow(x, x === chosen) { take(x.pick(here?.let { p -> p.effort.ifEmpty { chosen?.levels?.firstOrNull { l -> l.model != null && l.model == p.model }?.id } }.orEmpty())) }
                        }
                    }
                }
            }
            Column(Modifier.padding(horizontal = 22.dp).padding(top = 14.dp, bottom = 12.dp), Arrangement.spacedBy(14.dp)) {
                if (chosen?.levels?.isNotEmpty() == true) Levels(chosen, here) { take(chosen.pick(it)) }
                val over = elsewhere && here != null; val question = if (over) ask(here) else if (!elsewhere && picked != now) picked?.let(ask) else null
                val words = if (over) tr("Switch to ${tab.title}", "Сменить на ${tab.title}") + if (question != null) "…" else "" else if (question != null) tr("Next", "Далее") else tr("Done", "Готово")
                val press = { if (question != null) asking = question else if (over) shut { set(here) } else shut { picked?.let { if (it != now) set(it) } } }
                if (over) MainButton(words, press = press) else QuietButton(words, press = press)
            }
        }
    }
}

/** By whose limit they go. */
private fun parts(e: Engine, all: List<ModelInfo>): List<Pair<String, List<ModelInfo>>> = when (e) {
    Engine.OpenCode -> listOf(tr("Go subscription", "Подписка Go") to all)
    Engine.Antigravity -> all.partition { ModelInfo.isGemini(it.value) }.let { (g, o) -> listOf(tr("Google keeps the conversations", "Google хранит разговоры") to g, tr("Others, with a limit of their own", "Другие, со своим лимитом") to o) }
    else -> listOf("" to all)
}.filter { it.second.isNotEmpty() }

@Composable private fun ModelRow(x: ModelInfo, on: Boolean, press: () -> Unit) {
    val view = remember { BringIntoViewRequester() }
    LaunchedEffect(on) { if (on) view.bringIntoView() }
    Row(Modifier.fillMaxWidth().bringIntoViewRequester(view).selectable(on, role = Role.RadioButton, onClick = press).heightIn(min = 50.dp).padding(horizontal = 16.dp, vertical = 8.dp), Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(if (x.value == "default") tr("Default", "По умолчанию") else x.displayName, style = ui(16, FontWeight.Medium))
            x.note?.let { Text(it, style = ui(13, color = Theme.muted)) }
        }
        Sign(Glyph.Check, 14, Theme.accent, Modifier.alpha(if (on) 1f else 0f))
    }
}

@Composable private fun Levels(x: ModelInfo, p: ModelPick, take: (String) -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
    Text(tr("Effort", "Уровень размышления"), Modifier.padding(start = 4.dp), style = ui(15, FontWeight.SemiBold))
    // Where the usual one isn't known (OpenCode), it's a choice of its own
    Segments((if (x.level == null) listOf("") else emptyList()) + x.levels.orEmpty().map { it.id }, x.effort(p), { if (it.isEmpty()) tr("Usual", "Обычный") else ModelInfo.effortName(it) }, pick = take)
    Text(if (x.effort(p) == "ultra") tr("Ultra also gives parts of the work to several subagents at once. The limit goes fastest.", "Ultra ещё и раздаёт части работы нескольким субагентам сразу. Лимит уходит быстрее всего.")
        else (x.level?.let { ModelInfo.effortName(it) }?.let { tr("Usual for it: $it. ", "Обычный для неё: $it. ") } ?: "") +
            tr("Higher thinks longer and uses more of the limit.", "Чем выше, тем дольше думает и больше тратит лимит."),
        Modifier.padding(horizontal = 4.dp), style = ui(13, color = Theme.muted), minLines = 2)
}

/** A row of a few choices of equal width. */
@Composable private fun <T> Segments(items: List<T>, selected: T, name: (T) -> String, modifier: Modifier = Modifier, pick: (T) -> Unit) = Bounded {
    Row(modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Theme.raised).padding(3.dp).selectableGroup()) {
        for (x in items) {
            val on = x == selected; val size = if (items.size > 5) 11.5 else if (items.size > 3) 12.5 else 14
            Box(Modifier.weight(1f).clip(RoundedCornerShape(11.dp)).background(if (on) Theme.accent.copy(alpha = 0.14f) else androidx.compose.ui.graphics.Color.Transparent).selectable(on, role = Role.RadioButton) { pick(x) }.heightIn(min = 44.dp), Alignment.Center) {
                Text(name(x), style = ui(size, if (on) FontWeight.SemiBold else FontWeight.Medium, if (on) Theme.accent else Theme.text.copy(alpha = 0.75f)), maxLines = 1, softWrap = false, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}

/** What has to be asked before the switch: from whom to whom, and why (SwitchSheet.swift). */
@Composable fun SwitchQuestion(q: SwitchAsk, title: String = tr("Switch to another agent?", "Сменить агента?"), button: String = tr("Switch", "Переключить"), no: () -> Unit, yes: () -> Unit) = Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(horizontal = 22.dp).padding(bottom = 12.dp), Arrangement.spacedBy(20.dp)) {
    Text(title, Modifier.semantics { heading() }, style = ui(20, FontWeight.SemiBold))
    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).padding(horizontal = 16.dp, vertical = 13.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        for (s in listOf(q.from, q.to)) {
            if (s === q.to) Sign(Glyph.Right, 15, Theme.accent)
            Column(Modifier.weight(1f)) {
                if (s.agent != s.model) Text(s.agent, style = ui(13, color = Theme.muted))
                Text(s.model, style = ui(16, FontWeight.SemiBold, if (s === q.to) Theme.text else Theme.muted))
                s.level?.let { Text(ModelInfo.effortName(it), style = ui(13, color = Theme.muted)) }
            }
        }
    }
    Column(verticalArrangement = Arrangement.spacedBy(13.dp)) { for ((g, text) in q.lines) Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) { Sign(g, 16, Theme.violet, Modifier.padding(top = 2.dp)); Text(text, style = ui(15.5).airy()) } }
    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) { QuietButton(tr("Cancel", "Отмена"), Modifier.weight(1f), press = no); MainButton(button, Modifier.weight(1f), press = yes) }
}
