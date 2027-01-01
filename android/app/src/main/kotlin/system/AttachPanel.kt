package ai.semenov.hegemon

import android.Manifest
import android.content.ActivityNotFoundException
import android.content.pm.PackageManager
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.content.MediaType
import androidx.compose.foundation.content.consume
import androidx.compose.foundation.content.contentReceiver
import androidx.compose.foundation.content.hasMediaType
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/** A picture from the keyboard, the clipboard or dragged into the field. */
@OptIn(ExperimentalFoundationApi::class)
@Composable fun Modifier.takesPictures(field: Field, on: Boolean): Modifier {
    val taking = LocalShell.current.app?.taking
    return contentReceiver { c ->
        if (!on || !c.hasMediaType(MediaType.Image)) return@contentReceiver c
        val got = ArrayList<Uri>(); val rest = c.consume { i -> i.uri?.let(got::add) == true }
        if (got.isNotEmpty()) taking?.into(field, got, true)
        rest
    }
}

/** What the plus offers. The pickers belong to the composer: the panel is gone by the time they answer. */
@Composable fun AttachPanel(field: Field, open: Boolean, close: () -> Unit) {
    val context = LocalShell.current; val taking = context.app?.taking; var secret by rememberSaveable { mutableStateOf(false) }
    val pictures = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia(Enclosure.PICTURES)) { taking?.into(field, it, true) }
    val files = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { taking?.into(field, it, false) }
    val camera = rememberLauncherForActivityResult(ActivityResultContracts.TakePicture()) { if (it) taking?.taken(field) }
    val none = tr("No app for that on this device.", "На этом устройстве нет подходящего приложения.")
    fun start(what: () -> Unit) = try { what() } catch (_: ActivityNotFoundException) { field.trouble = none }
    fun photo() = start { taking?.forCamera()?.let(camera::launch) }
    // The manifest names the camera, for the QR code: then the camera's own app is only started for whoever may use it
    val leave = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { yes -> if (yes) photo() else field.trouble = tr("Lunokod isn't allowed to use the camera. Allow it in the system's settings, or take the picture first and choose it from the photos.", "Lunokod не разрешено пользоваться камерой. Разрешите это в настройках системы или сначала снимите, а потом выберите из фото.") }

    if (open) Panel(close) { gone ->
        Row(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 8.dp), Arrangement.SpaceBetween, Alignment.CenterVertically) {
            Text(tr("Attach", "Прикрепить"), style = ui(19, FontWeight.SemiBold))
            field.room.let { if (it < Enclosure.PICTURES) Text(tr("Up to $it more", "Ещё до $it"), style = ui(13.5, color = Theme.faint)) }
        }
        fun roomy(then: () -> Unit) { if (field.room > 0) then() else field.trouble = Enclosure.tooMany }
        Choice(Glyph.Photo, tr("Photos", "Фото")) { gone { roomy { start { pictures.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) } } } }
        if (remember { context.packageManager.hasSystemFeature(PackageManager.FEATURE_CAMERA_ANY) }) Choice(Glyph.Camera, tr("Camera", "Камера")) {
            gone { roomy { if (context.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) photo() else leave.launch(Manifest.permission.CAMERA) } }
        }
        Choice(Glyph.Doc, tr("Files", "Файлы")) { gone { start { files.launch(arrayOf("*/*")) } } }
        Choice(Glyph.Key, tr("Secret", "Секрет")) { gone { secret = true } }
    }
    if (secret) SecretPanel({ secret = false }, shares = field.sharesSecrets) { s, shared -> field.addSecret(s, shared) }
    field.trouble?.let { Said(tr("Can't attach", "Нельзя прикрепить"), it) { field.trouble = null } }
}
