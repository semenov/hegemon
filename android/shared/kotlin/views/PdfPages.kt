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
import androidx.compose.foundation.lazy.rememberLazyListState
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
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import java.io.File
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

/** One that's open, and its pages one after another: it can't draw two at once. */
private class OpenPdf(private val file: File) {
    private val one = Mutex(); private var doc: PdfDoc? = null; private var over = false
    /** How many pages; 0: it can't be opened here. */
    var count by mutableStateOf<Int?>(null); private set
    suspend fun open() = withContext(Dispatchers.IO) { one.withLock { if (doc == null && !over) doc = PdfDoc.open(file) } }.let { count = doc?.count ?: 0 }
    suspend fun draw(n: Int, wide: Int): ImageBitmap? = withContext(Dispatchers.IO) { one.withLock { doc?.draw(n, wide) } }
    fun close() { closing.launch { one.withLock { over = true; doc?.close(); doc = null } } }
    companion object { private val closing = CoroutineScope(Dispatchers.IO + SupervisorJob()) }
}

/** The pages under each other, each drawn as it comes onto the screen. */
@Composable internal fun PdfPages(file: File) {
    val doc = remember(file) { OpenPdf(file) }; val cannot = tr("This PDF can't be opened here", "Этот PDF здесь не открыть")
    LaunchedEffect(doc) { doc.open() }
    DisposableEffect(doc) { onDispose { doc.close() } }
    val count = doc.count ?: return Waiting()
    if (count == 0) return Note(cannot)
    BoxWithConstraints(Modifier.fillMaxSize(), Alignment.TopCenter) {
        val wide = with(LocalDensity.current) { minOf(maxWidth, 900.dp).roundToPx() }; val state = rememberLazyListState()
        LazyColumn(Modifier.widthIn(max = 900.dp).fillMaxSize(), state, contentPadding = PaddingValues(bottom = 24.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(count) { n ->
                var image by remember { mutableStateOf<ImageBitmap?>(null) }; var failed by remember { mutableStateOf(false) }; var viewing by remember { mutableStateOf(false) }
                LaunchedEffect(wide) { val i = doc.draw(n, wide); if (i != null) image = i else failed = true }
                val i = image
                if (i != null) Image(i, "${n + 1} / $count", Modifier.fillMaxWidth().aspectRatio(i.width.toFloat() / i.height).clickable { viewing = true })
                else Box(Modifier.fillMaxWidth().aspectRatio(0.71f).background(Color.White.copy(alpha = 0.06f)), Alignment.Center) { if (failed) Note(cannot) else Waiting() }
                if (viewing) Viewer(1, 0, { viewing = false }) { doc.draw(n, wide * 2) ?: throw PictureTrouble(cannot) }
            }
        }
        Scrolls(state)
    }
}
