package ai.semenov.hegemon

import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.toComposeImageBitmap
import java.io.File
import java.io.IOException
import java.util.logging.Level
import java.util.logging.Logger
import org.apache.pdfbox.Loader
import org.apache.pdfbox.io.IOUtils
import org.apache.pdfbox.pdmodel.PDDocument
import org.apache.pdfbox.rendering.ImageType
import org.apache.pdfbox.rendering.PDFRenderer

/** A PDF, drawn by PDFBox (views/PdfPages.kt). One page at a time. */
internal class PdfDoc private constructor(private val doc: PDDocument) : AutoCloseable {
    val count = doc.numberOfPages
    private val pen = PDFRenderer(doc).apply { isSubsamplingAllowed = true } // a scan is drawn from as much of it as is seen
    /** As wide as asked, if that isn't too high; null: it can't be drawn. */
    fun draw(n: Int, wide: Int): ImageBitmap? = tried("a page of a PDF") {
        val page = doc.getPage(n); val turned = page.rotation % 180 != 0; val w = page.cropBox.width; val h = page.cropBox.height
        val much = minOf(wide / (if (turned) h else w), 4096f / (if (turned) w else h))
        pen.renderImage(n, much, ImageType.RGB).toComposeImageBitmap()
    }
    override fun close() { try { doc.close() } catch (e: IOException) { Log.add("closing a PDF: ${e.brief}") } }

    companion object {
        private val quiet = listOf("org.apache.pdfbox", "org.apache.fontbox").map { Logger.getLogger(it).apply { level = Level.OFF } } // held, or Java forgets it
        /** Null: it isn't one, or it's locked. */
        fun open(file: File): PdfDoc? {
            check(quiet.isNotEmpty())
            System.setProperty("pdfbox.fontcache", ThisComputer.folder.path) // which fonts the computer has: else a file right in the home folder
            return tried("a PDF") { PdfDoc(Loader.loadPDF(file, IOUtils.createTempFileOnlyStreamCache())) }
        }
        /** The file may be anything, and PDFBox trips over a bad one in many ways: too deep, too large, out of its bounds. */
        private fun <T> tried(what: String, does: () -> T): T? = try { does() } catch (e: Exception) { null.also { Log.add("$what: ${e.brief}") } } catch (e: StackOverflowError) { null.also { Log.add("$what: too deep") } } catch (e: OutOfMemoryError) { null.also { Log.add("$what: too large") } }
    }
}
