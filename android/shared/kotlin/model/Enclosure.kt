package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.Serializable

/** A picture or a file that goes with a message, as it lies on the phone (`Disk.enclosed`, by its `id`) until the computer has it. A secret isn't one: its value is never written here. */
@Immutable @Serializable data class Enclosure(val id: String, val name: String = "", val size: Long = 0, /** Of a picture: a small one, a JPEG in base64, as the chat shows it. */ val thumb: String? = null) {
    val picture get() = thumb != null
    val ref get() = FileRef(name, size)

    companion object {
        /** So many pictures fit into one message (docs/protocol.md, Files). */
        const val PICTURES = 4
        const val MB = 200
        const val MOST = MB.toLong() shl 20
        val tooMany get() = tr("Up to $PICTURES pictures in a message.", "В сообщении до $PICTURES картинок.")
        fun tooBig(names: List<String>) = tr("Files up to $MB MB: ", "Файлы до $MB МБ: ") + names.joinToString()
        val gone get() = tr("The file wasn't kept: attach it again.", "Файл не сохранился: приложите его снова.")
    }
}
