package ai.semenov.hegemon

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

/** Under "a newer version is out": the button, how far it is, what went wrong. Nothing in an app that can't renew itself. */
@Composable fun UpdateHere(store: Store) {
    if (!Update.byItself) return
    val update = store.update; val down = Modifier.padding(top = 6.dp)
    when (val s = update.state) {
        AppUpdate.State.None -> MainButton(tr("Update", "Обновить"), down) { update.go() }
        is AppUpdate.State.Coming -> {
            val mb = 1_000_000L
            Text(if (s.of == 0L) tr("Downloading", "Скачивается") else tr("Downloading: ${s.got / mb} of ${s.of / mb} MB", "Скачивается: ${s.got / mb} из ${s.of / mb} МБ"), style = quiet(14))
            if (s.of > 0) LinearProgressIndicator({ s.got.toFloat() / s.of }, Modifier.fillMaxWidth().padding(vertical = 4.dp), Theme.accent, Theme.line)
        }
        is AppUpdate.State.Ready -> {
            if (!update.allowed) Text(tr("It's downloaded. Android wants your permission once: allow Lunokod to install apps, then come back.", "Уже скачано. Один раз Android попросит разрешение: разрешите Lunokod устанавливать приложения и вернитесь сюда."), style = quiet(14))
            MainButton(tr("Install ${s.version}", "Установить ${s.version}"), down) { update.finish() }
        }
        is AppUpdate.State.Installing -> Text(if (REOPENS) tr("Installing. The window closes and opens again by itself.", "Устанавливается. Окно закроется и само откроется снова.") else tr("Installing. The app closes when it's done.", "Устанавливается. Когда будет готово, приложение закроется."), style = quiet(14))
        is AppUpdate.State.Failed -> { Text(s.why, style = ui(14, color = Theme.attention).airy()); QuietButton(tr("Try again", "Попробовать снова"), down) { update.go() } }
    }
}
