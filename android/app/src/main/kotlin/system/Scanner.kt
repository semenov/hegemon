package app.lunokod

import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.ImageProxy
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.lifecycle.awaitInstance
import androidx.camera.view.PreviewView
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.google.zxing.BarcodeFormat
import com.google.zxing.BinaryBitmap
import com.google.zxing.DecodeHintType
import com.google.zxing.LuminanceSource
import com.google.zxing.MultiFormatReader
import com.google.zxing.PlanarYUVLuminanceSource
import com.google.zxing.ReaderException
import com.google.zxing.common.HybridBinarizer
import kotlinx.coroutines.CancellationException
import java.util.concurrent.Executors

/** QR codes before the camera. Not Google's scanner: that one needs its services. Without a camera, or a yes to it, it says what else there is. */
@Composable fun Scanner(modifier: Modifier, onCode: (String) -> Unit) {
    val context = LocalContext.current
    var allowed by remember { mutableStateOf(if (ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) true else null) }
    var broken by remember { mutableStateOf(false) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { allowed = it }
    LaunchedEffect(Unit) { if (allowed == null) ask.launch(Manifest.permission.CAMERA) }
    Box(modifier.background(Color.Black), Alignment.Center) {
        if (allowed == true && !broken) {
            Camera(Modifier.matchParentSize(), { broken = true }, onCode)
            Box(Modifier.size(250.dp).border(3.dp, Color.White.copy(alpha = 0.75f), RoundedCornerShape(28.dp)))
            Text(tr("Point the camera at the code, or type the digits under it.", "Наведите камеру на код или введите цифры под ним."),
                Modifier.align(Alignment.BottomCenter).safeDrawingPadding().padding(start = 16.dp, end = 16.dp, bottom = 88.dp).clip(RoundedCornerShape(14.dp)).background(Color.Black.copy(alpha = 0.55f)).padding(horizontal = 16.dp, vertical = 10.dp),
                style = ui(16, FontWeight.Medium, Color.White), textAlign = TextAlign.Center)
        }
        else if (broken || allowed == false) Text(if (broken) tr("The camera doesn't work here. Type the digits instead.", "Камера здесь не работает. Введите цифры.")
            else tr("Lunokod may not use the camera. Allow it in the system's settings, or type the digits.", "Lunokod не разрешено пользоваться камерой. Разрешите в настройках системы или введите цифры."),
            Modifier.padding(24.dp), style = ui(16, color = Color.White), textAlign = TextAlign.Center)
    }
}

@Composable private fun Camera(modifier: Modifier, broken: () -> Unit, onCode: (String) -> Unit) {
    val context = LocalContext.current
    val owner = LocalLifecycleOwner.current
    val found by rememberUpdatedState(onCode)
    val view = remember { PreviewView(context).apply { implementationMode = PreviewView.ImplementationMode.COMPATIBLE } } // the other one is a window of its own, under what lies over it
    val reading = remember { Executors.newSingleThreadExecutor() }
    val analysis = remember { ImageAnalysis.Builder().setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST).build() }
    val preview = remember { Preview.Builder().build() }
    var provider by remember { mutableStateOf<ProcessCameraProvider?>(null) }
    LaunchedEffect(owner) {
        try {
            val p = ProcessCameraProvider.awaitInstance(context)
            provider = p
            val reader = QRReader()
            analysis.setAnalyzer(reading) { frame -> frame.use { reader.read(it) }?.let { text -> view.post { found(text) } } }
            preview.surfaceProvider = view.surfaceProvider
            val back = CameraSelector.DEFAULT_BACK_CAMERA
            p.bindToLifecycle(owner, if (p.hasCamera(back)) back else CameraSelector.DEFAULT_FRONT_CAMERA, preview, analysis)
        } catch (e: CancellationException) { throw e } catch (e: Exception) { Log.add("no camera: ${e.brief}"); broken() } // each phone has its own ways to fail here
    }
    DisposableEffect(Unit) { onDispose { analysis.clearAnalyzer(); provider?.unbind(preview, analysis); reading.shutdown() } }
    AndroidView({ view }, modifier)
}

class QRReader {
    private val reader = MultiFormatReader().apply { setHints(mapOf(DecodeHintType.POSSIBLE_FORMATS to listOf(BarcodeFormat.QR_CODE), DecodeHintType.TRY_HARDER to true)) }

    /** The brightness is all it takes. */
    fun read(frame: ImageProxy): String? {
        val plane = frame.planes[0]
        val bytes = ByteArray(plane.buffer.remaining()).also { plane.buffer.get(it) }
        // The last row may be cut short, without the padding the others have
        val rows = plane.rowStride * frame.height
        return read(PlanarYUVLuminanceSource(if (bytes.size < rows) bytes.copyOf(rows) else bytes, plane.rowStride, frame.height, 0, 0, frame.width, frame.height, false))
    }

    fun read(source: LuminanceSource): String? =
        try { reader.decodeWithState(BinaryBitmap(HybridBinarizer(source))).text } catch (_: ReaderException) { null } finally { reader.reset() }
}
