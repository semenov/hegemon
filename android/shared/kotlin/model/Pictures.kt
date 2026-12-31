package ai.semenov.hegemon

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.net.HttpURLConnection
import java.net.IDN
import java.net.URL

/** Where a chat's pictures come from: whoever has the connection says it. Fails with words for the person (`PictureTrouble`). */
interface Pictures {
    /** The nth picture of an item, as it was sent or as the step gave it. */
    suspend fun of(item: String, n: Int): ByteArray
    /** One the item's words show, `src` exactly as they have it. */
    suspend fun file(item: String, src: String): ByteArray
}
class PictureTrouble(val words: String) : IOException(words)

/** What was asked for lately, up to `most` of what `size` counts. From any thread. */
private class Lately<V : Any>(private val most: Int, private val size: (V) -> Int) {
    private val all = LinkedHashMap<String, V>(16, 0.75f, true); private var has = 0
    @Synchronized operator fun get(key: String): V? = all[key]
    @Synchronized fun put(key: String, v: V) {
        all.put(key, v)?.let { has -= size(it) }; has += size(v)
        val old = all.entries.iterator()
        while (has > most && old.hasNext()) { has -= size(old.next().value); old.remove() }
    }
}

/** Unpacked no larger than it's shown: a picture of 48 megapixels takes 190 MB. Kept while there's room, so that scrolling back doesn't unpack it again. */
object Unpacked {
    /** Few bytes can unpack into gigabytes: a picture's size is looked at first. */
    private const val PIXELS = 100_000_000L
    private val kept = Lately<ImageBitmap>(48 shl 20) { it.width * it.height * 4 }
    /** width / height of those seen: their place is as large as they'll be before they're there. */
    private val shapes = Lately<Float>(500) { 1 }

    fun now(key: String, side: Int): ImageBitmap? = kept["$key@$side"]
    fun shape(key: String): Float? = shapes[key]

    /** `side`: the most its longer side may have, in pixels. */
    suspend fun get(key: String, side: Int, bytes: suspend () -> ByteArray): ImageBitmap = now(key, side) ?: withContext(Dispatchers.Default) {
        val data = bytes(); ensureActive()
        (try { decodePicture(data, side, PIXELS) } catch (_: IOException) { throw PictureTrouble(tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может")) }).also { kept.put("$key@$side", it); shapes.put(key, it.width.toFloat() / it.height) }
    }

}

/** A picture at a web address: the phone asks for it only after a tap, which tells that server of the person. `host` as it's asked, so that no name in other letters passes for another. */
class WebPicture private constructor(private val url: URL, val host: String) {
    val allowed get() = url.toString() in taps
    fun allow() { taps += url.toString() }

    /** Stops at the limit whatever the server says of the length, and keeps no cookies. */
    suspend fun load(): ByteArray = withContext(Dispatchers.IO) {
        if (!allowed) throw CancellationException() // nobody but the tap asks for it
        val c = url.openConnection() as HttpURLConnection
        try {
            c.connectTimeout = 30_000; c.readTimeout = 30_000
            if (c.responseCode != 200) throw PictureTrouble(c.responseCode.let { tr("The site didn't give the picture ($it)", "Сайт не отдал картинку ($it)") })
            val out = ByteArrayOutputStream(); val part = ByteArray(32 shl 10)
            c.inputStream.use { while (true) {
                val n = it.read(part); if (n < 0) break
                ensureActive(); out.write(part, 0, n)
                if (out.size() > LIMIT shl 20) throw PictureTrouble(tr("The picture is over $LIMIT MB", "Картинка больше $LIMIT МБ"))
            } }
            out.toByteArray()
        } catch (e: PictureTrouble) { throw e } catch (_: IOException) { throw PictureTrouble(tr("The site doesn't answer", "Сайт не отвечает")) } finally { c.disconnect() }
    }

    companion object {
        private const val LIMIT = 20
        /** Those tapped since the app opened: shown again without a word. */
        private val taps = HashSet<String>()
        fun of(src: String): WebPicture? = try {
            val u = URL(src); val host = IDN.toASCII(u.host, IDN.ALLOW_UNASSIGNED)
            if (u.protocol !in listOf("http", "https") || host.isEmpty()) null else WebPicture(if (host == u.host) u else URL(u.protocol, host, u.port, u.file), host)
        } catch (_: IOException) { null } catch (_: IllegalArgumentException) { null }
    }
}
