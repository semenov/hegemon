package ai.semenov.hegemon

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ContentValues
import android.graphics.Bitmap
import android.graphics.Color
import android.os.Bundle
import android.provider.MediaStore
import androidx.core.graphics.createBitmap

/** For tools/android-attach.py: a picture on the clipboard, as another app would copy it, to paste into the composer. A keyboard's own come the same way. */
class TestClip : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val uri = contentResolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, ContentValues().apply { put(MediaStore.Images.Media.DISPLAY_NAME, "clip.png"); put(MediaStore.Images.Media.MIME_TYPE, "image/png") })!!
        contentResolver.openOutputStream(uri)!!.use { createBitmap(900, 600).apply { eraseColor(Color.rgb(255, 107, 168)) }.compress(Bitmap.CompressFormat.PNG, 100, it) }
        getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newUri(contentResolver, "clip", uri))
        finish()
    }
}
