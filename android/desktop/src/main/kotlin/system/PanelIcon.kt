package ai.semenov.hegemon

import kotlinx.coroutines.launch
import org.freedesktop.dbus.types.UInt32
import org.freedesktop.dbus.types.Variant
import java.awt.Color
import java.awt.RenderingHints
import java.awt.geom.Ellipse2D
import java.awt.image.BufferedImage
import javax.imageio.ImageIO

/**
 * The icon in the panel, where the desktop has a place for such (KDE, XFCE, Cinnamon, Ubuntu's GNOME; not GNOME's own): StatusNotifierItem, the way of today.
 * Java's own `SystemTray` knows only the one before it, which most have dropped. docs/linux-app.md, The icon in the panel
 */
internal class PanelIcon(private val world: World, private val bus: Bus, private val desk: Desk) {
    /** A panel has taken it. */
    @Volatile var there = false; private set
    @Volatile private var asks = 0
    private var revision = 1L

    private val picture: BufferedImage? = resource("icon.png")?.inputStream()?.use(ImageIO::read)
    private var drawn: Pair<Boolean, List<Pixels>>? = null
    /** In the sizes panels take, with a dot while something waits for the person. */
    @Synchronized private fun pixels(): List<Pixels> = drawn?.takeIf { it.first == asks > 0 }?.second ?: listOf(22, 24, 32, 48, 64).mapNotNull { drawn(it, asks > 0) }.also { drawn = (asks > 0) to it }
    private fun drawn(side: Int, dot: Boolean): Pixels? {
        // By halves: at once from 1024 it would be crumbs
        var from = picture ?: return null
        while (from.width > side * 2) from = scaled(from, from.width / 2)
        val at = scaled(from, side)
        if (dot) at.createGraphics().run {
            setRenderingHint(RenderingHints.KEY_ANTIALIASING, RenderingHints.VALUE_ANTIALIAS_ON)
            val d = side * 0.42
            color = Color(0xFF6BA8); fill(Ellipse2D.Double(side - d, 0.0, d, d)); dispose()
        }
        val out = ByteArray(side * side * 4)
        at.getRGB(0, 0, side, side, null, 0, side).forEachIndexed { i, p -> for (b in 0..3) out[i * 4 + b] = (p ushr (24 - 8 * b)).toByte() }
        return Pixels(side, side, out)
    }
    private fun scaled(from: BufferedImage, side: Int) = BufferedImage(side, side, BufferedImage.TYPE_INT_ARGB).also { it.createGraphics().run { setRenderingHint(RenderingHints.KEY_INTERPOLATION, RenderingHints.VALUE_INTERPOLATION_BICUBIC); drawImage(from, 0, 0, side, side, null); dispose() } }

    private fun words() = if (asks > 0) tr("Waiting for you: $asks", "Ждут вас: $asks") else ""

    private inner class Item : OnBus({ mapOf(
        "Category" to Variant("Communications"), "Id" to Variant("lunokod"), "Title" to Variant("Lunokod"), "Status" to Variant("Active"), "WindowId" to Variant(0),
        "IconName" to Variant(""), "IconThemePath" to Variant(""), "IconPixmap" to Variant(pixels(), "a(iiay)"), "OverlayIconName" to Variant(""), "OverlayIconPixmap" to Variant(emptyList<Pixels>(), "a(iiay)"),
        "AttentionIconName" to Variant(""), "AttentionIconPixmap" to Variant(emptyList<Pixels>(), "a(iiay)"), "AttentionMovieName" to Variant(""),
        "ToolTip" to Variant(Tip("", emptyList(), "Lunokod", words()), "(sa(iiay)ss)"), "ItemIsMenu" to Variant(false), "Menu" to Variant(org.freedesktop.dbus.DBusPath(MENU)),
    ) }), PanelItem {
        override fun getObjectPath() = ITEM
        override fun Activate(x: Int, y: Int) { world.scope.launch { desk.open() } }
        override fun SecondaryActivate(x: Int, y: Int) = Activate(x, y)
        override fun ContextMenu(x: Int, y: Int) {}
        override fun Scroll(delta: Int, orientation: String) {}
    }

    private fun row(id: Int): Map<String, Variant<*>> = when (id) {
        0 -> mapOf("children-display" to Variant("submenu"))
        1 -> mapOf("label" to Variant(tr("Open Lunokod", "Открыть Lunokod")))
        2 -> mapOf("label" to Variant(tr("Start with the system", "Запускать вместе с системой")), "toggle-type" to Variant("checkmark"), "toggle-state" to Variant(if (AtLogin.here.on) 1 else 0), "visible" to Variant(AtLogin.here.can))
        3 -> mapOf("type" to Variant("separator"))
        4 -> mapOf("label" to Variant(tr("Quit Lunokod", "Выйти из Lunokod")))
        else -> emptyMap()
    }
    private inner class Menu : OnBus({ mapOf("Version" to Variant(UInt32(3)), "Status" to Variant("normal"), "TextDirection" to Variant("ltr"), "IconThemePath" to Variant(emptyList<String>(), "as")) }), PanelMenu {
        override fun getObjectPath() = MENU
        override fun GetLayout(parent: Int, depth: Int, names: List<String>) =
            Two(UInt32(revision), MenuRow(parent, row(parent), if (parent == 0 && depth != 0) (1..4).map { Variant(MenuRow(it, row(it), emptyList()), "(ia{sv}av)") } else emptyList()))
        override fun GetGroupProperties(ids: List<Int>, names: List<String>) = ids.ifEmpty { (0..4).toList() }.map { MenuProperties(it, row(it)) }
        override fun GetProperty(id: Int, name: String): Variant<*> = row(id)[name] ?: Variant("")
        override fun Event(id: Int, what: String, data: Variant<*>, at: UInt32) { if (what == "clicked") world.scope.launch { pressed(id) } }
        override fun EventGroup(events: List<MenuEvent>): List<Int> { for (e in events) Event(e.id, e.what, e.data, e.at); return emptyList() }
        override fun AboutToShow(id: Int) = false
        override fun AboutToShowGroup(ids: List<Int>) = Two(emptyList<Int>(), emptyList<Int>())
    }
    private fun pressed(id: Int) { when (id) { 1 -> desk.open(); 2 -> { AtLogin.here.on = !AtLogin.here.on; desk.login = AtLogin.here.on; changed() }; 4 -> desk.quit() } }

    /** Its own name on the bus, as some panels look only at such. */
    private val name = "org.kde.StatusNotifierItem-${ProcessHandle.current().pid()}-1"

    /** On `Bus.line`. */
    fun begin() {
        Bus.asked("the icon in the panel") {
            bus.conn.exportObject(ITEM, Item()); bus.conn.exportObject(MENU, Menu())
            bus.conn.requestBusName(name)
        } ?: return
        bus.watch(PanelWatcher.NAME) { world.scope.launch(Bus.line) { register() } } // the panel begins after us, or anew
        register()
    }
    private fun register() {
        val was = there
        there = bus.owner(PanelWatcher.NAME) != null && Bus.asked("the panel") { bus.at(PanelWatcher.NAME, PanelWatcher.PATH, PanelWatcher::class.java).RegisterStatusNotifierItem(name) } != null
        if (there != was) Log.add(if (there) "an icon in the panel" else "no icon in the panel")
    }

    /** How much waits for the person. */
    fun waits(n: Int) {
        if (n == asks) return
        val dot = (n > 0) != (asks > 0); asks = n
        world.scope.launch(Bus.line) { if (dot) bus.send(PanelItem.NewIcon(ITEM)); bus.send(PanelItem.NewToolTip(ITEM)) }
    }
    /** The menu has other words, or another mark. */
    fun changed() { world.scope.launch(Bus.line) { revision++; bus.send(PanelMenu.LayoutUpdated(MENU, UInt32(revision), 0)); bus.send(PanelItem.NewToolTip(ITEM)) } }

    private companion object { const val ITEM = "/StatusNotifierItem"; const val MENU = "/MenuBar" }
}
