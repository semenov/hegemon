package ai.semenov.hegemon

/** Why there's no connection to the computer, as the list says it. */
sealed interface Trouble {
    data object NoInternet : Trouble
    data object NoRelay : Trouble
    data object Computer : Trouble
    data object Silent : Trouble
    data object Removed : Trouble
    data object OldApp : Trouble
    data class Other(val error: RelayError) : Trouble

    fun title(name: String) = when (this) {
        NoInternet -> tr("There's no internet on this device", "На этом устройстве нет интернета")
        NoRelay -> tr("Hegemon's server doesn't answer", "Сервер Hegemon не отвечает")
        Computer -> tr("$name is offline", "Компьютер $name не в сети")
        Silent -> tr("$name doesn't answer", "Компьютер $name не отвечает")
        Removed -> tr("This device is no longer connected to $name", "Это устройство больше не подключено к $name")
        OldApp -> Update.appTitle
        is Other -> tr("No connection to $name", "Нет связи с $name")
    }

    /** What to do about it. */
    val advice get() = when (this) {
        NoInternet -> tr("The app connects by itself once it's back.", "Когда он появится, приложение подключится само.")
        NoRelay -> tr("Check the internet here, and the VPN if there is one. The app keeps trying by itself.",
            "Проверьте здесь интернет и VPN, если он включён. Приложение само пробует снова.")
        Computer -> tr("Check that it's on, awake and on the internet, and that Hegemon runs on it. The app connects by itself then.",
            "Проверьте, что он включён, не спит, подключён к интернету и на нём работает Hegemon. Тогда приложение подключится само.")
        Silent -> tr("The internet may be slow, here or there. The app keeps trying by itself.",
            "Возможно, интернет медленный, здесь или у него. Приложение само пробует снова.")
        Removed -> tr("The chats are still on the computer. To see them here again, connect with a new code.",
            "Чаты остались на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду.")
        OldApp -> tr("It's too old for this computer. ", "Оно слишком старое для этого компьютера. ") + Update.appHow
        is Other -> error.text.let { it + if (it.endsWith(fullStop)) " " else fullStop + " " } + tr("The app keeps trying by itself.", "Приложение само пробует снова.")
    }

    companion object {
        fun of(e: RelayError) = when (e) {
            is RelayError.NoInternet -> NoInternet
            is RelayError.NoRelay -> NoRelay
            is RelayError.Offline -> Computer
            is RelayError.Timeout, is RelayError.Lost -> Silent
            is RelayError.NotPaired -> Removed
            is RelayError.OldApp -> OldApp
            is RelayError.Refused, is RelayError.Protocol -> Other(e)
        }
    }
}
