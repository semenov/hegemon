package ai.semenov.hegemon

import android.graphics.pdf.PdfRenderer
import android.os.ParcelFileDescriptor
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.core.graphics.createBitmap
import java.io.File
import java.io.IOException

/** A PDF, drawn by Android itself (views/PdfPages.kt). One page at a time. */
internal class PdfDoc private constructor(private val doc: PdfRenderer) : AutoCloseable {
    val count = doc.pageCount
    /** As wide as asked, if that isn't too high; null: it can't be drawn. */
    fun draw(n: Int, wide: Int): ImageBitmap? = doc.openPage(n).use { p ->
        val much = minOf(wide.toFloat() / p.width, 4096f / p.height)
        createBitmap(maxOf(1, (p.width * much).toInt()), maxOf(1, (p.height * much).toInt())).also { it.eraseColor(android.graphics.Color.WHITE); p.render(it, null, null, PdfRenderer.Page.RENDER_MODE_FOR_DISPLAY) }.asImageBitmap()
    }
    override fun close() = doc.close()

    companion object {
        /** Null: it isn't one, or it's locked. */
        fun open(file: File): PdfDoc? = try { PdfDoc(PdfRenderer(ParcelFileDescriptor.open(file, ParcelFileDescriptor.MODE_READ_ONLY))) } catch (_: IOException) { null } catch (_: SecurityException) { null }
    }
}
