package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp

/** Why there's no page yet, and what to do. */
@Composable internal fun SiteNote(site: Site, phase: Site.Phase, back: () -> Unit) {
    @Composable fun card(glyph: Glyph, title: String, text: String?, command: String? = null, dir: String? = null, buttons: @Composable () -> Unit) =
        Column(Modifier.verticalScroll(rememberScrollState()).widthIn(max = 420.dp).padding(28.dp), Arrangement.spacedBy(14.dp), Alignment.CenterHorizontally) {
            Sign(glyph, 34, Theme.muted); Text(title, style = ui(19, FontWeight.SemiBold), textAlign = TextAlign.Center)
            if (text != null) Text(text, style = quiet(15), textAlign = TextAlign.Center)
            if (!command.isNullOrEmpty()) SelectionContainer { Column(Modifier.fillMaxWidth().background(Theme.codeBg, RoundedCornerShape(12.dp)).padding(12.dp), Arrangement.spacedBy(6.dp)) {
                Text(command, style = code(13)); if (dir != null) Text(dir, style = code(11.5, color = Theme.muted))
            } }
            buttons()
        }
    @Composable fun ask() = QuietButton(tr("Ask the chat", "Попросить чат")) { site.askChat() }
    val idle = tr("The site isn't running", "Сайт сейчас не запущен")
    when (phase) {
        Site.Phase.Looking, is Site.Phase.Web, is Site.Phase.Out -> Waiting()
        Site.Phase.Starting -> Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp)) { Waiting(); Text(tr("Starting the site on the computer", "Запускаю сайт на компьютере"), style = quiet(16)) }
        is Site.Phase.Stopped -> phase.s.command.let { c ->
            if (c != null) card(Glyph.Play, idle, tr("The computer can start it for a look, with this command. It ends by itself when you've stopped looking.", "Компьютер запустит его на время просмотра этой командой. Потом сайт остановится сам."), c, phase.s.dir) { MainButton(tr("Start", "Запустить")) { site.start(c) } }
            else card(Glyph.Pause, idle, tr("Its server was stopped, and how it's started isn't noted. The chat can put that right.", "Его сервер остановлен, а как он запускается, не записано. Это может сделать чат.")) { MainButton(tr("Ask the chat", "Попросить чат")) { site.askChat() } }
        }
        is Site.Phase.Failed -> card(Glyph.Warning, tr("The site didn't start", "Сайт не запустился"), null, phase.s.output) { phase.s.command?.let { c -> MainButton(tr("Start again", "Запустить ещё раз")) { site.start(c) } }; ask() }
        Site.Phase.Busy -> card(Glyph.Lock, tr("This isn't this project's site", "Это не сайт этого проекта"), tr("Another program on the computer answers at this address. Only what this project's chat and tasks have started opens here.", "По этому адресу на компьютере отвечает другая программа. Здесь открывается только то, что запустили чат и задачи этого проекта.")) {}
        is Site.Phase.Trouble -> card(Glyph.Warning, tr("Couldn't open it", "Не удалось открыть"), phase.why) { MainButton(tr("Try again", "Попробовать снова")) { site.look() } }
        Site.Phase.Asked -> card(Glyph.Check, tr("The chat is on it", "Чат занимается этим"), tr("When the site opens again, the link comes there.", "Когда сайт снова будет открываться, ссылка придёт туда.")) { MainButton(tr("Close", "Закрыть"), press = back) }
    }
}
