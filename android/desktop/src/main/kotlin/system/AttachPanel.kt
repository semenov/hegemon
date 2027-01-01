package ai.semenov.hegemon

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.draganddrop.dragAndDropTarget
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.ui.Modifier
import androidx.compose.ui.awt.ComposeWindow
import androidx.compose.ui.draganddrop.DragAndDropEvent
import androidx.compose.ui.draganddrop.DragAndDropTarget
import androidx.compose.ui.draganddrop.awtTransferable
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEvent
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isAltPressed
import androidx.compose.ui.input.key.isCtrlPressed
import androidx.compose.ui.input.key.isMetaPressed
import androidx.compose.ui.input.key.isShiftPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import java.awt.FileDialog
import java.awt.Toolkit
import java.awt.datatransfer.DataFlavor
import java.awt.datatransfer.Transferable
import java.awt.datatransfer.UnsupportedFlavorException
import java.io.File
import java.io.IOException
import java.net.URI
import java.util.UUID
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.freedesktop.dbus.DBusPath
import org.freedesktop.dbus.annotations.DBusInterfaceName
import org.freedesktop.dbus.interfaces.DBusInterface
import org.freedesktop.dbus.messages.DBusSignal
import org.freedesktop.dbus.types.UInt32
import org.freedesktop.dbus.types.Variant

// What comes into a message: chosen in the system's window, dropped onto ours, pasted. docs/linux-app.md, Attachments

/** What another program gives: files, else a picture that's no file. */
private class Given(val files: List<File>, val image: java.awt.Image?) {
    companion object {
        private fun has(t: Transferable, f: DataFlavor) = t.isDataFlavorSupported(f)
        fun any(t: Transferable) = has(t, DataFlavor.javaFileListFlavor) || has(t, DataFlavor.imageFlavor)
        /** Files first, they may bring a picture of themselves along. `words`: a text with a picture of itself, a table's cells, is a text. */
        fun of(t: Transferable, words: Boolean): Given? = try {
            val files = if (has(t, DataFlavor.javaFileListFlavor)) (t.getTransferData(DataFlavor.javaFileListFlavor) as? List<*>).orEmpty().filterIsInstance<File>().filter { it.isAbsolute && it.exists() } else emptyList()
            if (files.isNotEmpty()) Given(files, null)
            else if (has(t, DataFlavor.imageFlavor) && !(words && has(t, DataFlavor.stringFlavor))) (t.getTransferData(DataFlavor.imageFlavor) as? java.awt.Image)?.let { Given(emptyList(), it) } else null
        } catch (e: IOException) { Log.add("nothing was given: ${e.brief}"); null } catch (_: UnsupportedFlavorException) { null } catch (e: IllegalStateException) { Log.add("the clipboard is busy: ${e.brief}"); null }
        fun pasted(): Given? = try { Toolkit.getDefaultToolkit().systemClipboard.getContents(null)?.let { of(it, words = true) } } catch (e: IllegalStateException) { Log.add("the clipboard is busy: ${e.brief}"); null }
        fun canPaste(): Boolean = try { Toolkit.getDefaultToolkit().systemClipboard.let { c -> c.isDataFlavorAvailable(DataFlavor.javaFileListFlavor) || c.isDataFlavorAvailable(DataFlavor.imageFlavor) && !c.isDataFlavorAvailable(DataFlavor.stringFlavor) } } catch (_: IllegalStateException) { false }
    }
}

/** The fields that take what's dropped: the last that came has it, the one of the page that lies on top. */
internal object Drops {
    class To(private val field: Field, private val taking: Taking) {
        private fun take(g: Given?): Boolean { if (g == null) return false; if (g.image != null) taking.into(field, g.image) else taking.into(field, g.files); return true }
        fun drop(t: Transferable) = take(Given.of(t, words = false))
        /** False: there's only text, or nothing. */
        fun paste() = take(Given.pasted())
    }
    val all = mutableStateListOf<To>()
    val last get() = all.lastOrNull()
    /** Something is held over the window. */
    var over by mutableStateOf(false)
}

internal val KeyEvent.pastes get() = type == KeyEventType.KeyDown && !isAltPressed && !isMetaPressed && (isCtrlPressed && !isShiftPressed && latin == Key.V || isShiftPressed && !isCtrlPressed && key == Key.Insert)

/** Files and pictures, dropped anywhere on the window or pasted. */
@Composable fun Modifier.takesPictures(field: Field, on: Boolean): Modifier {
    val world = LocalShell.current.world
    val to = remember(field, world) { world?.let { Drops.To(field, Taking(it)) } } ?: return this
    DisposableEffect(to, on) { if (on) Drops.all += to; onDispose { Drops.all -= to } }
    return onPreviewKeyEvent { on && it.pastes && to.paste() }
}

@OptIn(ExperimentalFoundationApi::class, ExperimentalComposeUiApi::class)
@Composable internal fun Modifier.takesDrops(): Modifier {
    val target = remember { object : DragAndDropTarget {
        override fun onEntered(event: DragAndDropEvent) { Drops.over = true }
        override fun onExited(event: DragAndDropEvent) { Drops.over = false }
        override fun onEnded(event: DragAndDropEvent) { Drops.over = false }
        override fun onDrop(event: DragAndDropEvent): Boolean { Drops.over = false; return Drops.last?.drop(event.awtTransferable) == true }
    } }
    return dragAndDropTarget({ e -> Hears.covers == 0 && Drops.last != null && Given.any(e.awtTransferable) }, target)
}
@Composable internal fun BoxScope.DropHere() {
    if (!Drops.over) return
    Box(Modifier.matchParentSize().background(Theme.ground.copy(alpha = 0.88f)).padding(14.dp).border(2.dp, Theme.accent, RoundedCornerShape(22.dp)), Alignment.Center) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Into, 20, Theme.accent); Text(tr("Drop the files here", "Отпустите файлы здесь"), style = ui(19, FontWeight.SemiBold, Theme.text)) }
    }
}

/** What the plus offers. */
@Composable fun AttachPanel(field: Field, open: Boolean, close: () -> Unit) {
    var secret by remember { mutableStateOf(false) }; val world = LocalShell.current.world; val scope = rememberCoroutineScope()
    if (open && world != null) Menu(close) { leave ->
        val taking = remember { Taking(world) }; val paste = remember { Given.canPaste() }
        Choice(Glyph.Doc, tr("Files", "Файлы")) { leave { scope.launch { taking.into(field, Picker.files(tr("Attach", "Прикрепить"))) } } }
        if (paste) Choice(Glyph.Into, tr("Paste", "Вставить")) { leave { Drops.To(field, taking).paste() } }
        Choice(Glyph.Key, tr("Secret", "Секрет")) { leave { secret = true } }
    }
    if (secret) SecretPanel({ secret = false }, shares = field.sharesSecrets) { s, shared -> field.addSecret(s, shared) }
    field.trouble?.let { Said(tr("Can't attach", "Нельзя прикрепить"), it) { field.trouble = null } }
}

/** The system's own window for choosing files. */
internal object Picker {
    private var open = false
    suspend fun files(title: String): List<File> {
        if (open) return emptyList()
        open = true
        try { return portal("choosing files") { over, token -> OpenFile(over, title, mapOf("handle_token" to token, "multiple" to Variant(true))) } ?: withContext(Dispatchers.Main) { FileDialog(front(), title, FileDialog.LOAD).run { isMultipleMode = true; isVisible = true; files.toList() } } } finally { open = false }
    }
    /** Where to keep a file, called `name` at first; null: nowhere. The system's window asks itself whether to write over one that's there. */
    suspend fun place(title: String, name: String): File? {
        if (open) return null
        open = true
        try { return (portal("a place for a file") { over, token -> SaveFile(over, title, mapOf("handle_token" to token, "current_name" to Variant(name))) } ?: withContext(Dispatchers.Main) { FileDialog(front(), title, FileDialog.SAVE).run { file = name; isVisible = true; files.toList() } }).firstOrNull() } finally { open = false }
    }
    private fun front() = java.awt.Window.getWindows().filterIsInstance<ComposeWindow>().firstOrNull { it.isShowing }

    /** The desktop's, by its portal: GNOME's in GNOME, KDE's in KDE. Null: there's none, and Java's own is shown, which looks like nothing here. */
    private suspend fun portal(what: String, ask: PortalFiles.(over: String, token: Variant<*>) -> DBusPath): List<File>? {
        val over = front()?.let { "x11:%x".format(it.windowHandle) }.orEmpty(); val done = CompletableDeferred<List<File>?>()
        val bus = withContext(Dispatchers.IO) { Bus.open() } ?: return null
        try {
            val asked = withContext(Dispatchers.IO) { Bus.asked(what) {
                if (bus.owner(NAME) == null) bus.wake(NAME)
                val token = "lunokod" + UUID.randomUUID().toString().replace("-", ""); val at = "/org/freedesktop/portal/desktop/request/${bus.conn.uniqueName.removePrefix(":").replace('.', '_')}/$token"
                bus.conn.addSigHandler(PortalRequest.Response::class.java) { s -> if (s.path == at) done.complete(if (s.why.toInt() == 0) chosen(s.results["uris"]?.value) else emptyList()) }
                bus.watch(NAME) { done.complete(emptyList()) } // it has died with its window
                bus.at(NAME, "/org/freedesktop/portal/desktop", PortalFiles::class.java).ask(over, Variant(token))
            } } ?: return null
            Log.add("$what: ${asked.path.isNotEmpty()}")
            return done.await()
        } finally { withContext(kotlinx.coroutines.NonCancellable + Dispatchers.IO) { Bus.asked("the bus") { bus.conn.disconnect() } } }
    }
    internal fun chosen(uris: Any?): List<File> = (when (uris) { is List<*> -> uris; is Array<*> -> uris.toList(); else -> emptyList() }).mapNotNull { u -> try { URI(u.toString()).takeIf { it.scheme == "file" }?.let { File(it.path) } } catch (_: java.net.URISyntaxException) { null } }
    private const val NAME = "org.freedesktop.portal.Desktop"
}

/** https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.FileChooser.html */
@Suppress("FunctionName") @JvmSuppressWildcards @DBusInterfaceName("org.freedesktop.portal.FileChooser") interface PortalFiles : DBusInterface {
    fun OpenFile(over: String, title: String, options: Map<String, Variant<*>>): DBusPath
    fun SaveFile(over: String, title: String, options: Map<String, Variant<*>>): DBusPath
}
@JvmSuppressWildcards @DBusInterfaceName("org.freedesktop.portal.Request") interface PortalRequest : DBusInterface {
    class Response(path: String, @JvmField val why: UInt32, @JvmField val results: Map<String, Variant<*>>) : DBusSignal(path, why, results)
}
