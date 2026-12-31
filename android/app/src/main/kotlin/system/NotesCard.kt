package ai.semenov.hegemon

import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp

/** Over the list: what's to be said about notifications, if there is anything. */
@Composable fun NotesAsk(store: Store) { notesCard(store)?.let { NotesCard(it) } }

/** Whether something is to be said over the list about notifications, and what: the question before the system's own, or why they don't come (Notes.card). */
@Composable fun notesCard(store: Store): Notes.Card? =
    (LocalContext.current.applicationContext as HegemonApp).notes.card(said = store.list?.chats?.rows?.isNotEmpty() == true, can = store.server?.pushes == true)

@Composable fun NotesCard(card: Notes.Card) {
    val context = LocalContext.current
    val notes = (context.applicationContext as HegemonApp).notes
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { notes.done(Notes.Card.Ask) }
    when (card) {
        Notes.Card.Ask -> Note(tr("Notifications", "Уведомления"), tr("The phone will tell you when an answer is ready or an agent waits for you.", "Телефон скажет, когда ответ готов или агент ждёт вас.")) {
            Two(tr("Allow", "Разрешить"), { Notes.permission?.let(ask::launch) }, tr("Not now", "Не сейчас")) { notes.done(card) }
        }
        Notes.Card.NoGoogle -> Note(tr("No notifications on this phone", "На этом телефоне не будет уведомлений"),
            tr("They come through Google's services, which it doesn't have. All the rest works: open Lunokod to see what's new.", "Они приходят через сервисы Google, а их здесь нет. Всё остальное работает: что нового, видно в самом Lunokod.")) {
            QuietButton("OK", Modifier.padding(top = 6.dp)) { notes.done(card) }
        }
        Notes.Card.Late -> Note(tr("Notifications come late", "Уведомления приходят поздно"),
            tr("If the phone was online, it holds them back to save the battery. ", "Если телефон был в сети, он придерживает их ради батареи. ") + Late.advice(Build.MANUFACTURER)) {
            Two(tr("App settings", "Настройки приложения"), {
                notes.done(card)
                context.startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null)))
            }, "OK") { notes.done(card) }
        }
    }
}

@Composable private fun Two(main: String, press: () -> Unit, other: String, pressOther: () -> Unit) = Row(Modifier.padding(top = 6.dp), Arrangement.spacedBy(10.dp)) {
    QuietButton(other, Modifier.weight(1f), pressOther)
    MainButton(main, Modifier.weight(1f), press = press)
}
