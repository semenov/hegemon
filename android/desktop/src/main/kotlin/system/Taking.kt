package ai.semenov.hegemon

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.jetbrains.skia.Codec
import org.jetbrains.skia.Color
import org.jetbrains.skia.Data
import org.jetbrains.skia.EncodedImageFormat
import org.jetbrains.skia.Image
import org.jetbrains.skia.Rect
import org.jetbrains.skia.SamplingMode
import org.jetbrains.skia.Surface
import java.io.File
import java.io.IOException
import java.io.InputStream
import kotlin.math.max

/** Files and pictures chosen, dropped or pasted (docs/linux-app.md, Attachments). Copied at once, as on Android: the file may change or go before it's sent. Pictures are made small. */
internal class Taking(private val world: World) {
    private class TooBig : IOException()

    /** Into a field, which stays when its page goes. A picture goes as one, all else as a file. */
    fun into(field: Field, all: List<File>) {
        val folders = all.filter { it.isDirectory }; val files = all - folders.toSet()
        val pictures = files.filter { it.extension.lowercase() in PICTURES }; val some = pictures.take(field.room)
        if (folders.isNotEmpty()) field.trouble = tr("A folder can't be attached, only files: ", "Папку прикрепить нельзя, только файлы: ") + folders.joinToString { it.name }
        else if (some.size < pictures.size) field.trouble = if (some.isEmpty()) Enclosure.tooMany else tr("Up to 4 pictures in a message: ${some.size} of ${pictures.size} added.", "В сообщении до 4 картинок: добавлено ${some.size} из ${pictures.size}.")
        val go = files.filter { it !in pictures || it in some }
        put(field, go.map { f -> f.name to { if (f in some) small(f) ?: file(f) else file(f) } })
    }
    /** A picture without a file: of a page in the browser, a screenshot. */
    fun into(field: Field, image: java.awt.Image) {
        if (field.room == 0) { field.trouble = Enclosure.tooMany; return }
        put(field, listOf("" to {
            val b = java.awt.image.BufferedImage(max(1, image.getWidth(null)), max(1, image.getHeight(null)), java.awt.image.BufferedImage.TYPE_INT_RGB) // white under what's see-through
            b.createGraphics().run { color = java.awt.Color.WHITE; fillRect(0, 0, b.width, b.height); drawImage(image, 0, 0, null); dispose() }
            val png = java.io.ByteArrayOutputStream().also { javax.imageio.ImageIO.write(b, "png", it) }.toByteArray()
            small(png) ?: throw IOException("not a picture")
        }))
    }

    private fun put(field: Field, all: List<Pair<String, () -> Enclosure>>) {
        if (all.isEmpty()) return
        field.coming += all.size
        world.scope.launch {
            val big = ArrayList<String>(); var lost = 0
            for ((name, make) in all) try { field.add(withContext(Dispatchers.IO) { make() }) } catch (e: CancellationException) { throw e } catch (_: TooBig) { big += name } catch (e: Exception) { Log.add("couldn't take: ${e.brief}"); lost++ } finally { field.coming-- }
            if (big.isNotEmpty()) field.trouble = Enclosure.tooBig(big) else if (lost > 0) field.trouble = tr("Couldn't read: $lost", "Не удалось прочитать: $lost")
        }
    }

    /** Null: it isn't a picture we can read, whatever its name says. */
    private fun small(f: File): Enclosure? = if (!f.isFile || f.length() > Enclosure.MOST) null else small(f.readBytes())
    internal fun small(bytes: ByteArray): Enclosure? {
        val full = try {
            Data.makeFromBytes(bytes).use { d -> Codec.makeFromData(d).use { if (it.width.toLong() * it.height > 250_000_000) return null } }
            Image.makeFromEncoded(bytes)
        } catch (_: IllegalArgumentException) { return null }
        full.use {
            val one = jpeg(full, 1568f, 82); val thumb = full.shrunk(Room(240).size(full.width, full.height), Color.WHITE).use { s -> s.encodeToData(EncodedImageFormat.JPEG, 70)?.use { it.bytes } ?: throw IOException("no JPEG") }
            return Enclosure(world.disk.enclose { it.write(one) }, size = one.size.toLong(), thumb = thumb.base64())
        }
    }
    private fun jpeg(i: Image, side: Float, quality: Int): ByteArray {
        val much = max(max(i.width, i.height) / side, 1f); val w = max(1, (i.width / much).toInt()); val h = max(1, (i.height / much).toInt())
        return Surface.makeRasterN32Premul(w, h).use { s ->
            s.canvas.clear(Color.WHITE) // a JPEG has no see-through: it would be black
            s.canvas.drawImageRect(i, Rect.makeWH(i.width.toFloat(), i.height.toFloat()), Rect.makeWH(w.toFloat(), h.toFloat()), SamplingMode.MITCHELL, null, true)
            s.makeImageSnapshot().use { shot -> shot.encodeToData(EncodedImageFormat.JPEG, quality)?.use { it.bytes } ?: throw IOException("no JPEG") }
        }
    }

    private fun file(f: File): Enclosure {
        if (!f.isFile) throw IOException("not a file") // a pipe or a device would never end
        if (f.length() > Enclosure.MOST) throw TooBig()
        val name = f.name.map { if (it == '\\' || it.isISOControl()) '_' else it }.joinToString("").trim().trimStart('.').takeLast(120).ifEmpty { tr("File", "Файл") }
        return f.inputStream().use { keep(name, it) }
    }
    /** It may grow as it's read: it's counted. */
    private fun keep(name: String, from: InputStream): Enclosure {
        var n = 0L; val part = ByteArray(64 shl 10)
        val id = world.disk.enclose { out -> while (true) { val got = from.read(part); if (got < 0) break; n += got; if (n > Enclosure.MOST) throw TooBig(); out.write(part, 0, got) } }
        return Enclosure(id, name, n)
    }

    companion object { private val PICTURES = listOf("png", "jpg", "jpeg", "gif", "webp", "bmp") }
}
