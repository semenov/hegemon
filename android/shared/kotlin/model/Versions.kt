package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** This app's version, and what goes together with which server (docs/versions.md). */
object AppVersion {
    /** Which app this is, said in the hello: it has numbers and releases of its own (`appRules` in backend/versions.go). */
    val client get() = CLIENT
    /** Of each platform its own: versionName in app/build.gradle.kts, `version` in desktop/build.gradle.kts. */
    const val number = BuildConfig.VERSION_NAME
    /** What this app can show, a number for "too old", said in the hello: a ladder of its own. The server says which it wants. */
    const val api = 1
    /** What this app shows and does, by name, told to the server on each connection. Only what's really here; what one platform has and the other hasn't is in its `CAN`. */
    val can = listOf("unknown_items", "inbox", "task_talk", "cancel", "files", "task_changes", "undo", "usage", "question_pictures") + CAN
    /** What the server has to have for this app to work: the ready fields of Dec 31 (docs/protocol.md, Versions). */
    const val needs = "worked_out"

    /** Whether this version, "0.3.10", is later than that one. */
    fun later(a: String, than: String): Boolean {
        fun parts(s: String) = s.split('.').map { p -> p.takeWhile { it.isDigit() }.toIntOrNull() ?: 0 }
        val (x, y) = parts(a) to parts(than)
        for (i in 0 until maxOf(x.size, y.size)) (x.getOrElse(i) { 0 } - y.getOrElse(i) { 0 }).let { if (it != 0) return it > 0 }
        return false
    }
}

@Serializable data class RelayAbout(val can: List<String> = emptyList())

/** What the server says of itself: GET /api/version. */
@Serializable data class ServerInfo(
    val api: Int = 1,
    /** A released one's number; none for one built from the sources. */
    val version: String? = null,
    /** One that's out and couldn't be installed by itself, and why. */
    val newer: String? = null, @SerialName("newer_why") val newerWhy: String? = null,
    /** A new version is there already: the server goes over to it within ten minutes. */
    val ready: Boolean = false,
    /** The app it wants, `AppVersion.api`. */
    @SerialName("app_api") val appApi: Int = 0,
    /** What it can, by name. */
    val can: List<String> = emptyList(),
    /** The version of this app that people can get now. */
    @SerialName("app_version") val appVersion: String? = null,
    /** What the relay said of itself there. */
    val relay: RelayAbout? = null,
    /** Who waits there, for the computers that aren't on the screen. */
    val waiting: Int? = null, val unread: Int? = null, val working: Int? = null,
    /** Where it listens in its own network. */
    val direct: DirectInfo? = null,
) {
    fun can(name: String) = name in can
    /** The relay hands notifications to Google. */
    val pushes get() = relay?.can?.contains("google_push") == true
    val old get() = !can(AppVersion.needs)
    val wantsNewerApp get() = appApi > AppVersion.api
    val newerApp get() = appVersion?.takeIf { AppVersion.later(it, AppVersion.number) }
    val attention get() = Attention(waiting ?: 0, unread ?: 0, working ?: 0)
}

/** How many chats and tasks wait for the person there, have something new, are at work. */
data class Attention(val waiting: Int, val unread: Int, val working: Int)

/** "Update the computer" and "Update the app", and how that's done. */
object Update {
    /** This app was given out as a file, with our key on it, and puts a newer one in its own place (AppUpdate.kt). One built from the sources has another key. */
    var byItself by mutableStateOf(BuildConfig.RELEASED)
    val appTitle get() = tr("Update the app", "Обновите приложение")
    val computerTitle get() = tr("Update the computer", "Обновите компьютер")
    val appHow get() = if (byItself && REOPENS) tr("It downloads and installs by a click. The window closes for that and opens again by itself. The chats stay on the computer.", "Скачается и установится по нажатию. Окно при этом закроется и само откроется снова. Чаты останутся на компьютере.")
        else if (byItself) tr("It downloads and installs by a tap. The app closes for that: open it again afterwards. The chats stay on the computer.", "Скачается и установится по нажатию. Приложение при этом закроется: откройте его потом снова. Чаты останутся на компьютере.")
        else tr("Install the new version of Lunokod from where you got this one.", "Установите новую версию Lunokod оттуда же, откуда ставили эту.") +
        tr(" Built from the sources, it has to be built and installed again.", " Если приложение собрано из исходников, соберите и установите его заново.")

    /** What to do, and the command for the computer's terminal if one is needed. */
    fun computerHow(s: ServerInfo?): Pair<String, String?> {
        val released = "~/.local/bin/hegemon update"
        return when {
            s == null -> tr("Its Lunokod needs a newer version.", "Там нужна более новая версия Lunokod.") to null
            s.ready -> tr("The new version is there already. The computer goes over to it by itself, in ten minutes at most.",
                "Новая версия там уже установлена. Компьютер перейдёт на неё сам, самое большее через десять минут.") to null
            !s.newer.isNullOrEmpty() -> {
                val why = s.newerWhy?.let { ": " + ServerText.show(it) }.orEmpty()
                tr("Version ${s.newer} is out, but it couldn't be installed by itself$why. Try it in a terminal on the computer:",
                    "Вышла версия ${s.newer}, но сама она не установилась$why. Попробуйте в терминале на компьютере:") to released
            }
            !s.version.isNullOrEmpty() -> tr("It has ${s.version}. Within hours of a new version it updates by itself. To do it now, run this in a terminal on it:",
                "Сейчас там ${s.version}. После выхода новой версии он за несколько часов обновится сам. Чтобы обновить сейчас, выполните в терминале на нём:") to released
            Computer.linux -> tr("Its Lunokod is built from the sources: build it anew and put it there as the first time.",
                "Lunokod там собран из исходников: соберите его заново и установите так же, как в первый раз.") to null
            else -> tr("Its Lunokod is built from the sources. In a terminal on it, in the project's folder, run:",
                "Lunokod там собран из исходников. В терминале на нём, в папке проекта, выполните:") to "git pull && make install"
        }
    }

    /** The same as one text, for an error. */
    fun cannot(s: ServerInfo?): String {
        val (how, command) = computerHow(s)
        return tr("The Lunokod on the computer is older than this app and can't do this yet. Update the computer. ",
            "На компьютере Lunokod старее этого приложения и пока так не умеет. Обновите компьютер. ") + how + command?.let { "\n" + it }.orEmpty()
    }
}
