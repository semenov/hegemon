package ai.semenov.hegemon

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import java.io.IOException

/** On the page that connects a computer: the one the window runs on, by a press, without a code to type. */
@Composable internal fun PairHere(tying: Computers.Tying, again: Paired?) {
    val there = remember { ThisComputer.there }; val scope = rememberCoroutineScope(); var trouble by remember { mutableStateOf<String?>(null) }; var asking by remember { mutableStateOf(false) }
    // Not where it can only be another one: this one is tied, or it's another that's tied again
    if (!there || tying.going != null || (if (again != null) again.id != ThisComputer.id else tying.tied.any { it.id == ThisComputer.id })) return
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        MainButton(tr("Connect to this computer", "Подключиться к этому компьютеру"), enabled = !asking) {
            asking = true; trouble = null; tying.error = null
            scope.launch {
                try { ThisComputer.link().let { ThisComputer.forgotten = false; tying.typed(it) } }
                catch (e: IOException) { Log.add("no code from the server here"); trouble = ServerText.show(e.message.orEmpty()) } finally { asking = false }
            }
        }
        trouble?.let { Text(tr("Lunokod on this computer gave no code: $it", "Lunokod на этом компьютере не дал код: $it"), style = ui(14, color = Theme.red)) }
    }
}
