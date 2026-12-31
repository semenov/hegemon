package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em

/** Nothing is connected yet. What connects a computer comes with step 2 of docs/android.md; the language goes to the settings with step 5. */
@Composable fun StartPage() {
    BoxWithConstraints(Modifier.fillMaxSize().background(Theme.ground).safeDrawingPadding(), contentAlignment = Alignment.Center) {
        val height = maxHeight
        Column(Modifier.verticalScroll(rememberScrollState()).heightIn(min = height).widthIn(max = 560.dp).padding(24.dp), verticalArrangement = Arrangement.SpaceBetween) {
            Column(Modifier.padding(top = 48.dp, bottom = 40.dp), verticalArrangement = Arrangement.spacedBy(18.dp)) {
                Beacon(Beacon.Unread, 16.dp)
                Text(tr("Your computer does the work, your phone directs it", "Работает компьютер, телефон им управляет"), style = ui(28, FontWeight.Bold).copy(lineHeight = 1.2.em))
                Text(tr("You say what to do, and agents such as Claude or Codex do it on your Mac or a computer with Linux. Keep it on and awake.",
                    "Вы говорите, что сделать, а агенты, например Claude или Codex, делают это на вашем Маке или компьютере с Linux. Он должен быть включён и не спать."),
                    style = ui(16, color = Theme.muted).copy(lineHeight = 1.4.em))
            }
            Languages()
        }
    }
}

@Composable private fun Languages() {
    val context = LocalContext.current
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(tr("Language", "Язык"), style = ui(14, color = Theme.muted))
        Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Theme.surface).padding(4.dp).selectableGroup(), verticalAlignment = Alignment.CenterVertically) {
            for (c in Language.Choice.entries) {
                val on = Language.choice == c
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (on) Theme.raised else Theme.surface)
                    .selectable(on, role = Role.RadioButton) { Language.pick(context, c) }.heightIn(min = 48.dp).padding(horizontal = 4.dp, vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text(when (c) { Language.Choice.System -> tr("System", "Как в системе"); Language.Choice.English -> "English"; Language.Choice.Russian -> "Русский" },
                        style = ui(14.5, FontWeight.Medium, if (on) Theme.accent else Theme.text), textAlign = TextAlign.Center)
                }
            }
        }
    }
}
