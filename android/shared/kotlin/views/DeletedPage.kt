package ai.semenov.hegemon

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import java.io.IOException

/** The settings' "Deleted chats": rarely needed, so the way here is there only when there's something to restore. */
@Composable fun DeletedPage(store: Store, back: () -> Unit) = Page(tr("Deleted chats", "Удалённые чаты"), back) {
    var rows by remember { mutableStateOf<List<DeletedChat>?>(null) }; var failed by remember { mutableStateOf<String?>(null) }; var error by remember { mutableStateOf<String?>(null) }
    val restored = remember { mutableStateListOf<String>() }; var busy by remember { mutableStateOf<String?>(null) }
    // One that's back is no longer among them, and stays on the page as it was
    LaunchedEffect(store.connection == Connection.Online) { if (rows == null) try { rows = store.deletedChats(); failed = null } catch (e: IOException) { failed = e.shown } }
    val all = rows
    if (all == null) { if (failed != null) Text(failed!!, style = quiet(15)) else Box(Modifier.fillMaxWidth(), Alignment.Center) { Beacon(Beacon.Working) }; return@Page }
    Text(tr("A chat comes back with its messages, tasks and folder.", "Чат возвращается с перепиской, задачами и папкой."), style = quiet(15))
    if (all.isNotEmpty()) Section(null) { all.forEachIndexed { i, r ->
        if (i > 0) Between()
        Row(Modifier.fillMaxWidth().heightIn(min = 60.dp).padding(horizontal = 16.dp, vertical = 8.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
            Column(Modifier.weight(1f), Arrangement.spacedBy(2.dp)) { Text(r.name, style = ui(15.5, FontWeight.SemiBold), maxLines = 2, overflow = TextOverflow.Ellipsis); Text(r.note, style = quiet(13)) }
            if (r.id in restored) Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) { Sign(Glyph.Check, 12, Theme.green); Text(tr("Restored", "Возвращён"), style = ui(14, FontWeight.Medium, Theme.green)) }
            else if (busy == r.id) Beacon(Beacon.Working, 8.dp)
            else Text(tr("Restore", "Вернуть"), Modifier.clip(CircleShape).clickable(busy == null, role = Role.Button) {
                busy = r.id
                store.act { try { restoreDeleted(r.id); restored += r.id } catch (e: IOException) { error = e.shown } finally { busy = null } }
            }.heightIn(min = 48.dp).wrapContentHeight().padding(horizontal = 8.dp), style = ui(14.5, FontWeight.Medium, Theme.accent))
        }
    } }
    error?.let { Said(tr("Couldn't restore it", "Не удалось вернуть"), it) { error = null } }
}
