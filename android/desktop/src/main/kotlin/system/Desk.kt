package ai.semenov.hegemon

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.clickable
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Lunokod on the desktop, its window open or not (docs/linux-app.md, Without the window): closed, it goes on where there's somebody to show what it has to tell,
 * a panel or notifications. All on the main thread.
 */
internal class Desk(private val world: World, private val computers: Computers, hidden: Boolean) {
    /** The window is there; it may lie under others or be minimized. */
    var shown by mutableStateOf(!hidden || computers.all.isEmpty()); private set
    /** What's typed goes to it. */
    var focused = false; private set
    /** To the front, over other programs' windows (Main.kt). */
    var raise: () -> Unit = {}
    var ends by mutableStateOf(false); private set
    var login by mutableStateOf(AtLogin.here.on)

    private val bus = Bus.open()
    private val hearing = HashMap<Paired, Listening>()
    private val asks = HashMap<String, Int>()
    private val notes = DeskNotes(world, bus) { id -> hearing.entries.find { it.key.id == id }?.value }
    private val panel = bus?.let { PanelIcon(world, it, this) }
    private val heard = object : Listening.Heard {
        override fun note(from: Paired, n: PushNote) = notes.came(from, n)
        override fun waits(from: Paired, entries: Set<String>?, asks: Int) {
            entries?.let { notes.waits(from.id, it) }
            this@Desk.asks[from.id] = asks; panel?.waits(this@Desk.asks.values.sum())
        }
        override fun there(from: Paired) = notes.goOn(from.id)
    }

    init {
        notes.eyes = { computers.onScreen?.takeIf { focused && shown } }
        notes.several = { computers.all.size > 1 }
        notes.open = { computer, place -> if (computer.isNotEmpty()) computers.arrive(computer, place); open() }
        if (panel != null) world.scope.launch(Bus.line) { panel.begin() }
        if (bus != null) world.scope.launch { snapshotFlow { computers.all }.collect(::hear) }
        world.scope.launch { snapshotFlow { Language.tongue }.drop(1).collect { hearing.values.forEach { it.languageChanged() }; panel?.changed() } }
    }

    private fun hear(all: List<Paired>) {
        for (c in hearing.keys - all.toSet()) { hearing.remove(c)?.end(); asks.remove(c.id) }
        for (c in all) if (c !in hearing) hearing[c] = Listening(c, world, heard)
        panel?.waits(asks.values.sum())
        // From the first computer on, once: whoever switches it off, here or in the desktop's settings, has it so
        if (all.isNotEmpty() && AtLogin.here.can && ThisComputer["login"] == null && !ThisComputer.trial) { ThisComputer["login"] = "yes"; AtLogin.here.on = true }
        AtLogin.here.follow()
        login = AtLogin.here.on
    }

    fun open() { shown = true; raise() }
    fun focus(on: Boolean) { focused = on; if (on) notes.look(computers.onScreen) }
    /** Its page is another one. */
    fun looks() { if (focused) notes.look(computers.onScreen) }
    fun waits(computer: String, entries: Set<String>) = notes.waits(computer, entries)
    fun forget(computer: String) = notes.forget(computer)
    fun networkChanged() = hearing.values.forEach { it.networkChanged() }

    /** The window's cross. */
    fun close() {
        if (panel?.there != true && !notes.can || computers.all.isEmpty()) return quit()
        shown = false; focused = false
        if (ThisComputer["closed"] != null) return
        ThisComputer["closed"] = "yes" // said once
        notes.say(tr("Lunokod goes on without its window", "Lunokod работает и без окна"), if (panel?.there == true) tr("It will tell you when an agent waits for you. The window opens from its icon in the panel, and you can quit there too.",
            "Он скажет, когда агент ждёт вас. Окно открывается значком в панели, там же можно и выйти.") else tr("It will tell you when an agent waits for you. To get the window back, start Lunokod again; to quit, press Ctrl+Q in it.",
            "Он скажет, когда агент ждёт вас. Чтобы вернуть окно, запустите Lunokod ещё раз, а чтобы выйти, нажмите в нём Ctrl+Q."))
    }
    fun menuChanged() { panel?.changed() }
    fun quit() { ends = true }
    suspend fun end() { withTimeoutOrNull(1_000) { notes.end() }; withTimeoutOrNull(500) { withContext(Bus.line) { bus?.conn?.disconnect() } } }
}

/** The settings' part about the computer it runs on. */
@Composable fun OnThisComputer() {
    val desk = LocalShell.current.desk ?: return
    if (OS.here != OS.Linux) return
    Section(tr("This computer", "Этот компьютер")) {
        if (AtLogin.here.can) {
            Row(Modifier.fillMaxWidth().toggleable(desk.login, role = Role.Switch) { AtLogin.here.on = it; desk.login = AtLogin.here.on; desk.menuChanged() }.padding(horizontal = 16.dp, vertical = 12.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
                Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
                    Text(tr("Start with the system", "Запускать вместе с системой"), style = ui(15.5, FontWeight.SemiBold))
                    Text(tr("Without the window, so that notifications come.", "Без окна, чтобы приходили уведомления."), style = quiet(13))
                }
                Switch(desk.login, null, colors = SwitchDefaults.colors(checkedThumbColor = Theme.ground, checkedTrackColor = Theme.accent, uncheckedThumbColor = Theme.muted, uncheckedTrackColor = Theme.surface, uncheckedBorderColor = Theme.faint))
            }
            Between()
        }
        Column(Modifier.fillMaxWidth().clickable(role = Role.Button) { desk.quit() }.padding(horizontal = 16.dp, vertical = 12.dp), Arrangement.spacedBy(3.dp)) {
            Text(tr("Quit Lunokod", "Выйти из Lunokod"), style = ui(15.5, FontWeight.SemiBold))
            Text(tr("Closed, it goes on without its window; after this no notifications come until it's started again.", "Закрытый крестиком, он работает без окна. После выхода уведомлений не будет, пока его не запустят снова."), style = quiet(13))
        }
    }
}
