package ai.semenov.hegemon

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier

// What Android has and the window hasn't yet, each by the name the shared code calls it: it says so, or isn't seen, and never breaks the window.
// Whoever makes one of these takes it out of here into a file of its own. docs/linux-app.md, What isn't there yet

/** Notifications: nothing to ask, the desktop shows them without. */
@Composable fun NotesAsk(@Suppress("unused") store: Store) {}
/** What came by the system's "Share": a computer has none. */
@Composable fun SharedWaiting(@Suppress("unused") store: Store) {}
/** Never on the screen: `SCANS`. */
@Composable fun Scanner(@Suppress("unused") modifier: Modifier, @Suppress("unused") onCode: (String) -> Unit) {}
