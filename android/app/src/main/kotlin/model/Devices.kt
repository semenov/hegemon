package ai.semenov.hegemon

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** What's tied to the computer, and whose the computer is: GET /api/devices (Devices.swift). */
@Serializable data class DeviceList(val computer: String = "", val account: Account = Account(), val devices: List<Device> = emptyList()) {
    /** `computers`: how many are signed in with it, this one among them. `erase`: it can be deleted whole. */
    @Serializable data class Account(val mail: String? = null, val computers: Int = 1, val erase: Boolean = false, val waiting: Waiting? = null)
    /** A letter on its way; `check` is the number its page shows too. */
    @Serializable data class Waiting(val mail: String = "", val check: String = "")
}

@Serializable data class Device(val id: String, val name: String = "", val kind: String? = null, val added: String? = null, @SerialName("last_seen") val lastSeen: String? = null, val online: Boolean = false, val me: Boolean = false,
    val app: String? = null, val old: Boolean = false)

/** A code for one more device: POST /api/pairing. */
@Serializable data class NewCode(val id: String, val link: String, val digits: String? = null, val until: String = "")

/** What deleting a project would take: GET /api/projects/:id/folder. */
@Serializable data class FolderInfo(val path: String = "", val trash: String? = null, val exists: Boolean = false, val deletable: Boolean = false, val bytes: Long = 0, val git: Boolean = false, val changed: Int = 0, val unpushed: Int = 0,
    @SerialName("no_remote") val noRemote: Boolean = false, val connected: Boolean = false, val closed: String? = null, val repos: List<Inside> = emptyList()) {
    @Serializable data class Inside(val name: String = "", val changed: Int = 0, val unpushed: Int = 0)
}
