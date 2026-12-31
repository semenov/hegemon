package ai.semenov.hegemon

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import java.io.File

// What Android has and the window hasn't yet, each by the name the shared code calls it: it says so, or isn't seen, and never breaks the window.
// Whoever makes one of these takes it out of here into a file of its own. docs/linux-app.md, What isn't there yet

/** Notifications: nothing to ask, the desktop shows them without. */
@Composable fun NotesAsk(@Suppress("unused") store: Store) {}
/** What came by the system's "Share": a computer has none. */
@Composable fun SharedWaiting(@Suppress("unused") store: Store) {}
/** Pictures pasted or dragged into the field. */
@Composable fun Modifier.takesPictures(@Suppress("unused") field: Field, @Suppress("unused") on: Boolean) = this
/** Never on the screen: `SCANS`. */
@Composable fun Scanner(@Suppress("unused") modifier: Modifier, @Suppress("unused") onCode: (String) -> Unit) {}

/** What the plus offers: a secret alone, no files or pictures yet. */
@Composable fun AttachPanel(field: Field, open: Boolean, close: () -> Unit) {
    if (open) SecretPanel(close) { field.addSecret(it) }
    field.trouble?.let { Said(tr("Can't attach", "Нельзя прикрепить"), it) { field.trouble = null } }
}

/** A PDF goes to the program that's there for it. */
@Composable internal fun PdfPages(file: File) {
    val shell = LocalShell.current
    Alone(Glyph.Doc, tr("This PDF can't be opened here", "Этот PDF здесь не открыть"), tr("Open in another app", "Открыть в другом приложении")) { shell.hand(file, share = false) }
}

/** A site of the computer's: one that runs on this very one opens in the browser, of another it has no way here yet. */
@Composable fun SitePage(store: Store, r: Route.Site, back: () -> Unit) {
    val shell = LocalShell.current; val url = r.url?.takeIf { portHere(store.computer.id) != null }; var gone by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(url) { if (url != null && !gone) { gone = true; shell.web(url) } }
    Frame(tr("Site", "Сайт"), back) {
        Box(Modifier.fillMaxSize(), Alignment.Center) {
            if (url != null) Alone(Glyph.Globe, tr("The site opens in the browser.", "Сайт открывается в браузере."), tr("Open again", "Открыть ещё раз")) { shell.web(url) }
            else Note(tr("Sites and pages don't open in this window yet. On the phone they do.", "Сайты и страницы в этом окне пока не открываются. На телефоне они открываются."))
        }
    }
}
