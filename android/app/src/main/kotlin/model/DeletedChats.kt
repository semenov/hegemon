package ai.semenov.hegemon

import androidx.compose.runtime.Immutable
import kotlinx.serialization.Serializable
import java.util.Date

/** A deleted chat that can come back (DeletedChats.swift; backend/deleted.go). `folder`: "trash", "there", or "gone", then it begins with an empty one. */
@Immutable @Serializable data class DeletedChat(val id: String, val name: String = "", val topic: Boolean = false, val at: Double = 0.0, val tasks: Int = 0, val folder: String? = null) {
    val note: String get() {
        val day = Language.date("dMMMM", Date(at.toLong()))
        return listOfNotNull(if (topic) tr("Topic, deleted $day", "Тема, удалена $day") else tr("Deleted $day", "Удалён $day"),
            if (tasks > 0) tr(if (tasks == 1) "1 task" else "$tasks tasks", many(tasks, "задача", "задачи", "задач")) else null,
            if (folder == "gone") tr("the files are gone, the folder will be empty", "файлов уже нет, папка будет пустой") else null).joinToString(" · ")
    }
}

suspend fun Store.deletedChats(): List<DeletedChat> = call("GET", "/api/deleted").readRows(DeletedChat.serializer())
/** The chat with its messages, tasks and folder. */
suspend fun Store.restoreDeleted(id: String) { call("POST", "/api/deleted/$id/restore", timeout = 60_000); loadProjects() }
