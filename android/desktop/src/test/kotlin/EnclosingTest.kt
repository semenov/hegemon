package ai.semenov.hegemon

import org.apache.pdfbox.pdmodel.PDDocument
import org.apache.pdfbox.pdmodel.PDPage
import org.apache.pdfbox.pdmodel.common.PDRectangle
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/** Files chosen, PDFs, and who may come to a site's port: a computer's own part of them. */
class EnclosingTest {
    @get:Rule val dir = TemporaryFolder()

    @Test fun whoAsks() {
        val head = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode"
        fun line(from: String, to: String, uid: Int) = "   1: $from $to 01 00000000:00000000 00:00000000 00000000  $uid        0 47431 1 0 20 4 30 10 -1"
        val all = listOf(head, line("0100007F:D431", "0100007F:143D", 1000), line("0100007F:143D", "0100007F:D431", 7), line("0000000000000000FFFF00000100007F:D432", "0000000000000000FFFF00000100007F:143D", 1001))
        assertEquals(listOf(1000), Callers.of(all, 0xD431, 0x143D)); assertEquals(listOf(1001), Callers.of(all, 0xD432, 0x143D)); assertEquals(emptyList<Int>(), Callers.of(all, 1, 0x143D))
    }
    @Test fun chosenFiles() = assertEquals(listOf(File("/home/a/Мой файл.txt")), Picker.chosen(listOf("file:///home/a/%D0%9C%D0%BE%D0%B9%20%D1%84%D0%B0%D0%B9%D0%BB.txt", "https://x/y", "file://[")))
    /** Lines one pixel wide: made smaller, they're an even gray, and not some of them left and others gone. */
    @Test fun smaller() {
        val one = org.jetbrains.skia.Surface.makeRasterN32Premul(1200, 1600).use { s ->
            s.canvas.clear(org.jetbrains.skia.Color.WHITE); org.jetbrains.skia.Paint().use { p -> for (y in 0..<1600 step 2) s.canvas.drawRect(org.jetbrains.skia.Rect.makeXYWH(0f, y.toFloat(), 1200f, 1f), p) }
            s.makeImageSnapshot().use { it.encodeToData(org.jetbrains.skia.EncodedImageFormat.PNG)!!.bytes }
        }
        val small = decodePicture(one, Room(150, cover = true), 100_000_000); assertEquals(150 to 200, small.width to small.height)
        val seen = IntArray(150 * 200).also { small.readPixels(it) }.map { it and 0xff }; org.junit.Assert.assertTrue("${seen.min()}..${seen.max()}", seen.min() > 120 && seen.max() < 136)
    }
    @Test fun pdf() {
        val f = dir.newFile("a.pdf"); PDDocument().use { d -> d.addPage(PDPage(PDRectangle(200f, 100f))); d.addPage(PDPage(PDRectangle(200f, 100f)).apply { rotation = 90 }); d.save(f) }
        PdfDoc.open(f)!!.use { p -> assertEquals(2, p.count); assertEquals(400 to 200, p.draw(0, 400)!!.let { it.width to it.height }); assertEquals(400 to 800, p.draw(1, 400)!!.let { it.width to it.height }) }
        assertNull(PdfDoc.open(dir.newFile("b.pdf").apply { writeText("%PDF-1.7 nothing") }))
    }
}
