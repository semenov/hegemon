package ai.semenov.hegemon

import java.io.IOException

/** What went wrong between here and the computer. The texts say "the computer": they don't know which, a link may be another one's. */
sealed class RelayError(val logged: String) : IOException(logged) {
    class Offline : RelayError("offline")
    class NotPaired : RelayError("not paired")
    /** The computer's own word, or ours. */
    class Refused(val why: String) : RelayError("refused")
    class Protocol(val why: String) : RelayError("protocol: $why")
    class Timeout : RelayError("timeout")
    class Lost : RelayError("connection lost")
    class NoInternet : RelayError("no internet")
    class NoRelay : RelayError("no relay")
    class OldApp : RelayError("app too old")

    /** For the person. */
    val text: String get() = when (this) {
        is Offline -> tr("The computer is offline: it's asleep, or Lunokod isn't running on it.", "Компьютер не в сети: он спит, или на нём не запущен Lunokod.")
        is NotPaired -> tr("This device isn't connected to the computer any more. Connect it again from the settings, with a new code.", "Это устройство больше не подключено к компьютеру. Подключите его заново в настройках, по новому коду.")
        is Refused -> ServerText.show(why)
        is Protocol -> tr("Connection error: ${ServerText.show(why)}", "Ошибка соединения: ${ServerText.show(why)}")
        is Timeout -> tr("The computer didn't answer in time.", "Компьютер не ответил вовремя.")
        is Lost -> tr("Lost the connection to the computer.", "Соединение с компьютером потеряно.")
        is NoInternet -> tr("There's no internet on this device.", "На этом устройстве нет интернета.")
        is NoRelay -> tr("Lunokod's server doesn't answer. Check the internet on this device, and the VPN if there is one.", "Сервер Lunokod не отвечает. Проверьте интернет на этом устройстве и VPN, если он включён.")
        is OldApp -> tr("This app is too old for the computer. ", "Приложение слишком старое для этого компьютера. ") + Update.appTitle + fullStop + " " + Update.appHow
    }

    /** The connection's fault, so another try may do. */
    val passes get() = this !is NotPaired && this !is Refused && this !is OldApp

    companion object {
        /** What the computer's refusal is, by its code. */
        fun refusal(why: String, code: String?) = when (code) {
            "not_paired" -> NotPaired()
            "app_too_old" -> OldApp()
            else -> Refused(why)
        }
    }
}

/** An answer to a request that isn't a good one. */
class ServerError(val status: Int, val code: String?, private val said: String?, private val server: ServerInfo?) : IOException("status $status ${code.orEmpty()}") {
    val text: String get() = when {
        code == "unknown_call" -> Update.cannot(server)
        said != null -> ServerText.show(said)
        else -> trc("Something went wrong on the Mac ($status).", "На Маке что-то пошло не так ($status).")
    }
}

/** What to show of any error. */
val Throwable.shown: String get() = when (this) {
    is RelayError -> text
    is ServerError -> text
    else -> RelayError.Protocol(message ?: javaClass.simpleName).text
}
