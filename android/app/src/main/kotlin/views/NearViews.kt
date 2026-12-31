package ai.semenov.hegemon

import android.content.Intent
import android.net.Uri
import android.provider.Settings
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em

// The direct way at home, as the person sees it (LocalNetwork.swift; docs/android.md, Directly).

/** Why the app wants the local network, then the system's own question; `done` once that is answered. Only where the system asks at all. */
@Composable private fun NearWords(local: LocalNetwork, large: Boolean, done: () -> Unit = {}) {
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { local.answered(); done() }
    Column(verticalArrangement = Arrangement.spacedBy(if (large) 18.dp else 6.dp)) {
        Text(tr("Work directly at home", "Дома напрямую"), style = if (large) ui(28, FontWeight.Bold).copy(lineHeight = 1.2.em) else ui(15.5, FontWeight.SemiBold))
        Text(tr("In the same network the app can talk to your computer without a server in between: faster, and without the internet too. For that it needs access to the local network. Tap Continue, then Allow.",
            "В одной сети приложение может работать с компьютером без сервера посередине: быстрее и даже без интернета. Для этого нужен доступ к локальной сети. Нажмите «Продолжить», затем «Разрешить»."),
            style = ui(if (large) 16 else 14, color = Theme.muted).copy(lineHeight = 1.4.em))
        MainButton(tr("Continue", "Продолжить"), Modifier.padding(top = 8.dp)) { local.wants?.let(ask::launch) ?: run { local.answered(); done() } }
    }
}

/** A part of connecting for who's new (`Tying.telling`). There's no "Later": the system's question has a no. Back gives up connecting. */
@Composable fun NearPage(local: LocalNetwork, asked: Computers.Question) {
    BackHandler { asked.say(false) }
    Box(Modifier.fillMaxSize().background(Theme.ground).safeDrawingPadding(), Alignment.Center) {
        Box(Modifier.verticalScroll(rememberScrollState()).widthIn(max = 560.dp).padding(24.dp)) { NearWords(local, large = true) { asked.say(true) } }
    }
}

/** Over the list, for who's connected already, once. */
@Composable fun NearCard(store: Store) {
    if (store.connection == Connection.Online && store.local.offers(store.server?.direct))
        Box(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).padding(horizontal = 16.dp, vertical = 13.dp)) { NearWords(store.local, large = false) }
}

/** In the settings: which way the computer is reached now, and what's to be done if the system doesn't let us go directly. */
@Composable fun WayRow(store: Store, modifier: Modifier = Modifier) {
    val local = store.local
    val context = LocalContext.current
    val online = store.connection == Connection.Online
    Column(modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(Modifier.fillMaxWidth().heightIn(min = 28.dp).semantics(mergeDescendants = true) {}, Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
            Text(tr("Connection", "Связь"), style = ui(15.5, FontWeight.SemiBold))
            Text(when { !online -> tr("None now", "Сейчас нет"); store.direct -> tr("Directly, in one network", "Напрямую, в одной сети"); else -> tr("Through Hegemon's server", "Через сервер Hegemon") },
                Modifier.weight(1f), style = ui(14, color = Theme.muted), textAlign = TextAlign.End)
        }
        if (local.wants != null && local.asked && !(online && store.direct)) {
            Text(tr("In one network it could go directly, but Hegemon has no access to the local network. Allow Nearby devices in its permissions.",
                "В одной сети можно напрямую, но у Hegemon нет доступа к локальной сети. Разрешите «Устройства поблизости» в его разрешениях."), style = ui(13, color = Theme.muted).copy(lineHeight = 1.4.em))
            QuietButton(tr("Open the settings", "Открыть настройки")) { context.startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null))) }
        }
    }
}
