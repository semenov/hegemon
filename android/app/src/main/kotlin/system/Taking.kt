package ai.semenov.hegemon

import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.ImageDecoder
import android.net.Uri
import android.provider.OpenableColumns
import android.webkit.MimeTypeMap
import androidx.core.graphics.createBitmap
import androidx.core.graphics.scale
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.io.InputStream
import kotlin.math.max

/**
 * Pictures and files that others give: the system's pickers, the camera, the keyboard, an app that shares. Copied here at once, since the leave to read
 * them may be gone a moment later; pictures made small (docs/protocol.md, Files).
 */
class Taking(private val context: Context, private val world: World) {
    sealed interface Took { class Got(val it: Enclosure) : Took; class TooBig(val name: String) : Took; data object Nothing : Took }

    /** Into a field, which stays when its page goes. */
    fun into(field: Field, all: List<Uri>, pictures: Boolean) {
        val some = if (pictures) all.take(field.room) else all
        if (pictures && some.size < all.size) field.trouble = if (some.isEmpty()) Enclosure.tooMany else tr("Up to 4 pictures in a message: ${some.size} of ${all.size} added.", "В сообщении до 4 картинок: добавлено ${some.size} из ${all.size}.")
        if (some.isEmpty()) return
        field.coming += some.size
        world.scope.launch {
            val big = ArrayList<String>(); var lost = 0
            for (u in some) {
                try { when (val t = if (pictures) picture(u) else file(u)) { is Took.Got -> field.add(t.it); is Took.TooBig -> big += t.name; Took.Nothing -> lost++ } } finally { field.coming-- }
            }
            if (big.isNotEmpty()) field.trouble = Enclosure.tooBig(big) else if (lost > 0) field.trouble = tr("Couldn't read: $lost", "Не удалось прочитать: $lost")
        }
    }

    /**
     * Only what another app offers. Anybody may start the page that shares, with any address: one of our own files (`file:`, or our provider's) would be
     * sent off with the rest.
     */
    private fun foreign(u: Uri) = u.scheme == "content" && u.authority?.substringAfterLast('@')?.startsWith(context.packageName) == false

    /** Whatever goes wrong there is the other app's: its own exceptions come through. */
    private suspend fun <T> theirs(work: () -> T): T? = withContext(Dispatchers.IO) { try { work() } catch (e: CancellationException) { throw e } catch (e: Exception) { Log.add("couldn't take: ${e.brief}"); null } }

    suspend fun picture(u: Uri) = if (foreign(u)) small { ImageDecoder.createSource(context.contentResolver, u) } else Took.Nothing
    private suspend fun small(from: () -> ImageDecoder.Source): Took {
        return theirs {
            val full = ImageDecoder.decodeBitmap(from()) { d, info, _ ->
                val (w, h) = info.size.let { it.width to it.height }
                if (w.toLong() * h > 250_000_000) throw IOException("too large")
                val much = max(w, h) / 1568f
                if (much > 1) d.setTargetSize(max(1, (w / much).toInt()), max(1, (h / much).toInt()))
                d.allocator = ImageDecoder.ALLOCATOR_SOFTWARE
            }.let { b -> if (!b.hasAlpha()) b else createBitmap(b.width, b.height).also { Canvas(it).run { drawColor(Color.WHITE); drawBitmap(b, 0f, 0f, null) } } } // a JPEG has no see-through: it would be black
            keep(full)
        } ?: Took.Nothing
    }
    /** What this app has drawn itself: a site's page with a place outlined. */
    suspend fun shot(b: Bitmap): Enclosure? = withContext(Dispatchers.IO) { try {
        val much = max(b.width, b.height) / 1568f
        keep(if (much > 1) b.scale(max(1, (b.width / much).toInt()), max(1, (b.height / much).toInt())) else b).it
    } catch (e: IOException) { Log.add("no picture of a site: ${e.brief}"); null } }
    private fun keep(full: Bitmap): Took.Got {
        val to = Room(240).size(full.width, full.height); val times = Room.halvings(full.width, full.height, to)
        val small = ByteArrayOutputStream().also { halved(full.scale(to.first shl times, to.second shl times), times).compress(Bitmap.CompressFormat.JPEG, 70, it) }.toByteArray()
        val id = world.disk.enclose { if (!full.compress(Bitmap.CompressFormat.JPEG, 82, it)) throw IOException("no JPEG") }
        return Took.Got(Enclosure(id, size = world.disk.enclosed(id).length(), thumb = small.base64()))
    }

    suspend fun file(u: Uri): Took {
        if (!foreign(u)) return Took.Nothing
        return theirs {
            val (said, size) = context.contentResolver.query(u, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use { c ->
                if (c.moveToFirst()) (c.getColumnIndex(OpenableColumns.DISPLAY_NAME).let { if (it < 0) null else c.getString(it) }) to (c.getColumnIndex(OpenableColumns.SIZE).let { if (it < 0) 0 else c.getLong(it) }) else null
            } ?: (null to 0L)
            val name = named(said, context.contentResolver.getType(u))
            if (size > Enclosure.MOST) return@theirs Took.TooBig(name)
            (context.contentResolver.openInputStream(u) ?: throw IOException("nothing there")).use { keep(name, it) }
        } ?: Took.Nothing
    }

    /** A long text, as a file. */
    suspend fun text(s: String): Took = theirs { keep(tr("Text.txt", "Текст.txt"), s.byteInputStream()) } ?: Took.Nothing

    private class TooBig : IOException()
    /** What it says of its size may not be so: it's counted. */
    private fun keep(name: String, from: InputStream): Took = try {
        var n = 0L; val part = ByteArray(64 shl 10)
        val id = world.disk.enclose { out -> while (true) { val got = from.read(part); if (got < 0) break; n += got; if (n > Enclosure.MOST) throw TooBig(); out.write(part, 0, got) } }
        Took.Got(Enclosure(id, name, n))
    } catch (_: TooBig) { Took.TooBig(name) }

    private fun named(said: String?, type: String?): String {
        val name = said.orEmpty().map { if (it == '/' || it == '\\' || it.isISOControl()) '_' else it }.joinToString("").trim().trimStart('.').takeLast(120).ifEmpty { tr("File", "Файл") }
        val end = MimeTypeMap.getSingleton().getExtensionFromMimeType(type)
        return if ('.' in name || end == null) name else "$name.$end"
    }

    // The camera

    private val photo get() = File(context.cacheDir, "camera/photo.jpg")
    /** Where the camera puts the next picture. The same after the app was ended meanwhile: the camera wants much memory. */
    fun forCamera(): Uri = androidx.core.content.FileProvider.getUriForFile(context, context.packageName + ".files", photo.apply { parentFile!!.mkdirs() })
    fun taken(field: Field) {
        field.coming++
        world.scope.launch { try { (small { ImageDecoder.createSource(photo) } as? Took.Got)?.let { field.add(it.it); photo.delete() } ?: run { field.trouble = tr("Couldn't read the picture.", "Не удалось прочитать снимок.") } } finally { field.coming-- } }
    }
}
