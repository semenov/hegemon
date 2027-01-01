package ai.semenov.hegemon

import androidx.compose.runtime.Composable
import java.awt.Toolkit
import java.awt.datatransfer.Clipboard
import java.awt.datatransfer.ClipboardOwner
import java.awt.datatransfer.DataFlavor
import java.awt.datatransfer.StringSelection
import java.awt.datatransfer.SystemFlavorMap
import java.awt.datatransfer.Transferable
import java.awt.datatransfer.UnsupportedFlavorException
import java.io.ByteArrayInputStream
import java.io.File
import java.io.IOException
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.nio.file.attribute.PosixFilePermissions
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

// What secrets want of the system (docs/linux-app.md, Secrets); Android has the same names in app/src/main/kotlin/system/OwnSecrets.kt.

/** Whether words can be passed to another app; else only a file, and it's saved. */
internal const val SHARES = false

/** The one who signed in to the desktop: as with the system's own keyring and the browsers' passwords, its lock is the lock, and nothing is asked once more. */
@Composable internal fun rememberOwner(): suspend () -> Boolean = owner
private val owner: suspend () -> Boolean = { true }

/** A window on Linux can't be kept out of a screenshot. */
@Composable internal fun Unseen(@Suppress("unused") on: Boolean) {}

/** Copied as a secret: a clipboard that keeps what was copied (KDE's Klipper and others) leaves it out, and a minute later it's gone, unless something else was copied. */
internal fun Shell.copySecret(text: String) {
    val it = Secret(text)
    try { Toolkit.getDefaultToolkit().systemClipboard.setContents(it, it) } catch (e: IllegalStateException) { Log.add("clipboard: ${e.brief}"); return }
    world?.scope?.launch { delay(COPIED); it.clear() }
}
/** The closed window's clipboard is emptied with it. */
internal class Secret(text: String) : Transferable, ClipboardOwner {
    private val words = StringSelection(text); @Volatile private var ours = true
    override fun getTransferDataFlavors() = words.transferDataFlavors + HINT
    override fun isDataFlavorSupported(f: DataFlavor) = f == HINT || words.isDataFlavorSupported(f)
    override fun getTransferData(f: DataFlavor): Any = if (f == HINT) ByteArrayInputStream("secret".toByteArray()) else if (words.isDataFlavorSupported(f)) words.getTransferData(f) else throw UnsupportedFlavorException(f)
    override fun lostOwnership(c: Clipboard, t: Transferable) { ours = false }
    fun clear() { if (ours) try { Toolkit.getDefaultToolkit().systemClipboard.setContents(StringSelection(""), null) } catch (e: IllegalStateException) { Log.add("clipboard: ${e.brief}") } }

    companion object {
        /** What password managers say to the clipboard's keeper. */
        private const val KEEPER = "x-kde-passwordManagerHint"
        val HINT = DataFlavor("application/x-kde-passwordmanagerhint;class=java.io.InputStream", KEEPER).also { f -> (SystemFlavorMap.getDefaultFlavorMap() as? SystemFlavorMap)?.let { it.addUnencodedNativeForFlavor(f, KEEPER); it.addFlavorForUnencodedNative(KEEPER, f) } }
    }
}

/** A file is kept where the person says, for their own account alone; words are only copied. */
internal suspend fun Shell.pass(what: Held) { if (what is Held.File) Picker.place(tr("Save", "Сохранить"), what.name)?.let { to -> withContext(Dispatchers.IO) { to.keep(what.data) } } }
internal fun File.keep(data: ByteArray) {
    val posix = "posix" in toPath().fileSystem.supportedFileAttributeViews()
    val own = if (posix) arrayOf(PosixFilePermissions.asFileAttribute(PosixFilePermissions.fromString("rw-------"))) else emptyArray()
    val beside = Files.createTempFile(absoluteFile.parentFile.toPath(), ".lunokod", null, *own)
    try { Files.write(beside, data); Files.move(beside, toPath(), StandardCopyOption.REPLACE_EXISTING) } catch (e: IOException) { Files.deleteIfExists(beside); throw e }
}
