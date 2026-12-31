package ai.semenov.hegemon

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import org.freedesktop.dbus.Struct
import org.freedesktop.dbus.Tuple
import org.freedesktop.dbus.annotations.DBusInterfaceName
import org.freedesktop.dbus.annotations.Position
import org.freedesktop.dbus.connections.impl.DBusConnection
import org.freedesktop.dbus.connections.impl.DBusConnectionBuilder
import org.freedesktop.dbus.exceptions.DBusException
import org.freedesktop.dbus.exceptions.DBusExecutionException
import org.freedesktop.dbus.interfaces.DBus
import org.freedesktop.dbus.interfaces.DBusInterface
import org.freedesktop.dbus.interfaces.Properties
import org.freedesktop.dbus.messages.DBusSignal
import org.freedesktop.dbus.types.UInt32
import org.freedesktop.dbus.types.Variant

/**
 * The desktop's session bus, by which a program shows notifications and has an icon in the panel (docs/linux-app.md). All that's asked there goes one thing after
 * another on `line`: it blocks, and a desktop that hangs mustn't hang the window.
 */
internal class Bus private constructor(val conn: DBusConnection) {
    private val names: DBus = conn.getRemoteObject("org.freedesktop.DBus", "/org/freedesktop/DBus", DBus::class.java)
    /** The program that has the name now, null: none. */
    fun owner(name: String): String? = asked("who is $name") { if (names.NameHasOwner(name)) names.GetNameOwner(name) else null }
    /** Starts the program that has that name, if the desktop knows one. */
    fun wake(name: String) { names.StartServiceByName(name, UInt32(0)) }
    fun <T : DBusInterface> at(name: String, path: String, type: Class<T>): T = conn.getRemoteObject(name, path, type)
    /** A name has come, gone, or is another program's. On a thread of the bus's. */
    fun watch(name: String, changed: () -> Unit) { asked("watching $name") { conn.addSigHandler(DBus.NameOwnerChanged::class.java) { if (it.name == name) changed() } } }
    fun send(s: DBusSignal) { asked("a signal") { conn.sendMessage(s) } }

    companion object {
        @OptIn(ExperimentalCoroutinesApi::class) val line = Dispatchers.IO.limitedParallelism(1)
        /** Null where there's none: no desktop, or one without it. */
        fun open(): Bus? = if (OS.here != OS.Linux) null else asked("the desktop's bus") { Bus(DBusConnectionBuilder.forSessionBus().withShared(false).build()) }

        /** What the desktop doesn't know, or says no to, is as if it weren't there. */
        fun <T> asked(what: String, does: () -> T): T? = try { does() }
            catch (e: DBusException) { null.also { Log.add("$what: ${e.brief}") } } catch (e: DBusExecutionException) { null.also { Log.add("$what: ${e.brief}") } }
            catch (e: IllegalArgumentException) { null.also { Log.add("$what: ${e.brief}") } } catch (e: IllegalStateException) { null.also { Log.add("$what: ${e.brief}") } }
    }
}

// What is said there, by the names the desktops have for it

class Two<A, B>(@JvmField @field:Position(0) val a: A, @JvmField @field:Position(1) val b: B) : Tuple()
class WhoShows<A, B, C, D>(@JvmField @field:Position(0) val a: A, @JvmField @field:Position(1) val b: B, @JvmField @field:Position(2) val c: C, @JvmField @field:Position(3) val d: D) : Tuple()

/** https://specifications.freedesktop.org/notification-spec/latest/ */
@Suppress("FunctionName") @JvmSuppressWildcards @DBusInterfaceName("org.freedesktop.Notifications") interface Notifications : DBusInterface {
    fun Notify(app: String, replaces: UInt32, icon: String, title: String, body: String, actions: List<String>, hints: Map<String, Variant<*>>, lasts: Int): UInt32
    fun CloseNotification(id: UInt32)
    fun GetCapabilities(): List<String>
    fun GetServerInformation(): WhoShows<String, String, String, String>

    class ActionInvoked(path: String, @JvmField val id: UInt32, @JvmField val key: String) : DBusSignal(path, id, key)
    class NotificationClosed(path: String, @JvmField val id: UInt32, @JvmField val why: UInt32) : DBusSignal(path, id, why)
    /** KDE's: words typed in the notification itself. */
    class NotificationReplied(path: String, @JvmField val id: UInt32, @JvmField val text: String) : DBusSignal(path, id, text)

    companion object { const val NAME = "org.freedesktop.Notifications"; const val PATH = "/org/freedesktop/Notifications" }
}

/** Who shows the icons in the panel: https://www.freedesktop.org/wiki/Specifications/StatusNotifierItem/ */
@Suppress("FunctionName") @DBusInterfaceName("org.kde.StatusNotifierWatcher") interface PanelWatcher : DBusInterface {
    fun RegisterStatusNotifierItem(service: String)
    companion object { const val NAME = "org.kde.StatusNotifierWatcher"; const val PATH = "/StatusNotifierWatcher" }
}

@Suppress("FunctionName") @DBusInterfaceName("org.kde.StatusNotifierItem") interface PanelItem : DBusInterface {
    fun Activate(x: Int, y: Int)
    fun SecondaryActivate(x: Int, y: Int)
    fun ContextMenu(x: Int, y: Int)
    fun Scroll(delta: Int, orientation: String)

    class NewIcon(path: String) : DBusSignal(path)
    class NewToolTip(path: String) : DBusSignal(path)
}

class Pixels(@JvmField @field:Position(0) val w: Int, @JvmField @field:Position(1) val h: Int, /** ARGB, the highest byte first. */ @JvmField @field:Position(2) val data: ByteArray) : Struct()
@JvmSuppressWildcards class Tip(@JvmField @field:Position(0) val icon: String, @JvmField @field:Position(1) val pixels: List<Pixels>, @JvmField @field:Position(2) val title: String, @JvmField @field:Position(3) val text: String) : Struct()

/** The icon's menu, drawn by the panel. */
@Suppress("FunctionName") @JvmSuppressWildcards @DBusInterfaceName("com.canonical.dbusmenu") interface PanelMenu : DBusInterface {
    fun GetLayout(parent: Int, depth: Int, names: List<String>): Two<UInt32, MenuRow>
    fun GetGroupProperties(ids: List<Int>, names: List<String>): List<MenuProperties>
    fun GetProperty(id: Int, name: String): Variant<*>
    fun Event(id: Int, what: String, data: Variant<*>, at: UInt32)
    fun EventGroup(events: List<MenuEvent>): List<Int>
    fun AboutToShow(id: Int): Boolean
    fun AboutToShowGroup(ids: List<Int>): Two<List<Int>, List<Int>>

    class LayoutUpdated(path: String, @JvmField val revision: UInt32, @JvmField val parent: Int) : DBusSignal(path, revision, parent)
}
@JvmSuppressWildcards class MenuRow(@JvmField @field:Position(0) val id: Int, @JvmField @field:Position(1) val properties: Map<String, Variant<*>>, @JvmField @field:Position(2) val rows: List<Variant<*>>) : Struct()
@JvmSuppressWildcards class MenuProperties(@JvmField @field:Position(0) val id: Int, @JvmField @field:Position(1) val properties: Map<String, Variant<*>>) : Struct()
class MenuEvent(@JvmField @field:Position(0) val id: Int, @JvmField @field:Position(1) val what: String, @JvmField @field:Position(2) val data: Variant<*>, @JvmField @field:Position(3) val at: UInt32) : Struct()

/** The properties of what we show there, all to be read only. */
@Suppress("FunctionName", "UNCHECKED_CAST") internal abstract class OnBus(private val all: () -> Map<String, Variant<*>>) : Properties {
    override fun <A : Any?> Get(of: String, name: String): A = (all()[name] ?: throw DBusExecutionException("no $name")) as A
    override fun <A : Any?> Set(of: String, name: String, value: A) { throw DBusExecutionException("it can't be set") }
    override fun GetAll(of: String): Map<String, Variant<*>> = all()
}
