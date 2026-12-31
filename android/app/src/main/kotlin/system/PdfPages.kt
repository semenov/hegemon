package ai.semenov.hegemon

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import android.graphics.pdf.PdfRenderer
import android.os.ParcelFileDescriptor
import androidx.core.graphics.createBitmap

/** The pages under each other, each drawn as it comes onto the screen. */
@Composable internal fun PdfPages(file: File) {
    val doc = remember(file) { try { PdfRenderer(ParcelFileDescriptor.open(file, ParcelFileDescriptor.MODE_READ_ONLY)) } catch (_: IOException) { null } catch (_: SecurityException) { null } }
    val one = remember(file) { Mutex() }
    DisposableEffect(doc) { onDispose { pdfClosing.launch { one.withLock { doc?.close() } } } }
    if (doc == null) return Note(tr("This PDF can't be opened here", "Этот PDF здесь не открыть"))
    BoxWithConstraints(Modifier.fillMaxSize(), Alignment.TopCenter) {
        val wide = with(LocalDensity.current) { minOf(maxWidth, 900.dp).roundToPx() }
        LazyColumn(Modifier.widthIn(max = 900.dp).fillMaxSize(), contentPadding = PaddingValues(bottom = 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(doc.pageCount) { n ->
                var image by remember { mutableStateOf<ImageBitmap?>(null) }; var viewing by remember { mutableStateOf(false) }
                suspend fun draw(w: Int): ImageBitmap = withContext(Dispatchers.IO) { one.withLock { doc.openPage(n).use { p ->
                    val much = minOf(w.toFloat() / p.width, 4096f / p.height)
                    createBitmap(maxOf(1, (p.width * much).toInt()), maxOf(1, (p.height * much).toInt())).also { it.eraseColor(android.graphics.Color.WHITE); p.render(it, null, null, PdfRenderer.Page.RENDER_MODE_FOR_DISPLAY) }.asImageBitmap()
                } } }
                LaunchedEffect(wide) { image = draw(wide) }
                val i = image
                if (i != null) Image(i, "${n + 1} / ${doc.pageCount}", Modifier.fillMaxWidth().aspectRatio(i.width.toFloat() / i.height).clickable { viewing = true })
                else Box(Modifier.fillMaxWidth().aspectRatio(0.71f).background(Color.White.copy(alpha = 0.06f)), Alignment.Center) { Waiting() }
                if (viewing) Viewer(1, 0, { viewing = false }) { draw(wide * 2) }
            }
        }
    }
}
private val pdfClosing = kotlinx.coroutines.CoroutineScope(Dispatchers.IO + kotlinx.coroutines.SupervisorJob())
