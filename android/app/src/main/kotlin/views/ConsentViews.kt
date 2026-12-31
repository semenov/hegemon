package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch

/** Before the first words to an agent: what its company gets, and Agree (ConsentCard.swift). It stands in each activity from which words are sent, over whatever is there. */
@Composable fun ConsentCard(consent: Consent) { val e = consent.asking ?: return; key(e) {
    var yes by remember { mutableStateOf(false) }
    Panel({ consent.answer(yes) }) { leave -> Column(Modifier.padding(horizontal = 22.dp), Arrangement.spacedBy(14.dp)) {
        Text(ConsentWords.title(e), Modifier.semantics { heading() }, style = ui(24, FontWeight.Bold))
        Text(ConsentWords.whose(e), style = ui(16).airy())
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) { for (s in ConsentWords.what) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.padding(top = 9.dp).size(5.dp).clip(CircleShape).background(Theme.accent)); Text(s, style = ui(16).airy())
        } }
        for (s in ConsentWords.more(e)) Text(s, style = quiet(14))
        Text(tr("Asked once. You can take it back in Settings, “Data for agents”.", "Спрашиваем один раз. Отозвать можно в настройках, «Данные для агентов»."), style = quiet(14))
        val context = LocalContext.current
        Text(tr("Privacy policy", "Политика конфиденциальности"), Modifier.clickable(role = Role.Button) { context.web(ConsentWords.policy) }.padding(vertical = 6.dp), style = ui(14, color = Theme.link))
        Column(Modifier.padding(top = 4.dp), Arrangement.spacedBy(4.dp)) {
            MainButton(tr("Agree", "Согласен")) { yes = true; leave {} }
            Box(Modifier.fillMaxWidth().clip(CircleShape).clickable(role = Role.Button) { leave {} }.heightIn(min = 48.dp), Alignment.Center) { Text(tr("Not now", "Не сейчас"), style = ui(15.5, FontWeight.Medium, Theme.muted)) }
        }
    } }
} }

/** The settings' page: who gets what, and taking it back (ConsentSheet.swift). */
@Composable fun ConsentPage(store: Store, back: () -> Unit) = Page(tr("Data for agents", "Данные для агентов"), back) {
    val consent = store.consent; val scope = rememberCoroutineScope()
    Text(tr("Your messages, what you attach and the project's files an agent reads go to its company. Without your consent nothing goes to it from this device; what's typed stays in the box.",
        "Ваши сообщения, приложенное к ним и файлы проекта, которые прочтёт агент, уходят его компании. Без вашего согласия с этого устройства ей ничего не отправится, набранный текст останется в поле."), style = quiet(15))
    // Those that are on the computer, and any agreed to before
    val absent = store.list?.agents?.filter { it.state == "absent" }?.map { it.engine }.orEmpty()
    Section(null) { Engine.entries.filter { consent.has(it) || it !in absent }.forEachIndexed { i, e ->
        if (i > 0) Between()
        val on = consent.has(e)
        Row(Modifier.fillMaxWidth().toggleable(on, role = Role.Switch) { if (it) scope.launch { consent.ask(e) } else consent.takeBack(e) }.padding(horizontal = 16.dp, vertical = 12.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
            Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) { Text(e.title, style = ui(15.5, FontWeight.SemiBold)); Text(ConsentWords.company(e), style = quiet(13)) }
            Switch(on, null, colors = SwitchDefaults.colors(checkedThumbColor = Theme.ground, checkedTrackColor = Theme.accent, uncheckedThumbColor = Theme.muted, uncheckedTrackColor = Theme.surface, uncheckedBorderColor = Theme.faint))
        }
    } }
    Text(tr("Turned off, an agent finishes what it's already doing on the computer. To stop that, use Stop in its chat.", "Если выключить, агент всё же доделает на компьютере то, что уже начал. Остановить это можно кнопкой «Остановить» в чате."), style = quiet(14))
    Text(ConsentWords.others, style = quiet(14)); Text(ConsentWords.relay, style = quiet(14))
}
