package ai.semenov.hegemon

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.navigation3.runtime.NavEntry
import androidx.navigation3.ui.NavDisplay

/** Which page is on the screen, and what's asked over it. */
@Composable fun Root(computers: Computers) {
    val pages = Pages.remembered(); val store = computers.current; val tying = computers.tying
    // The page that ties a computer goes once that has worked, also when the app was ended meanwhile
    val tied = tying.done; var seen by remember { mutableIntStateOf(tied) }
    LaunchedEffect(tied) { if (tied != seen) { seen = tied; pages.tied() } }
    SideEffect { Computer.linux = store?.linux == true }

    val top = store?.let { pages.of(it.computer.id).last() }
    LaunchedEffect(store, top) { if (top != null) store.page = top.place }
    LaunchedEffect(store, computers.arrived) { if (store != null) computers.arrived?.let { to -> to.route?.let { pages.lead(store.computer.id, it) }; computers.arrived = null } }
    LaunchedEffect(store, Pages.asked) { if (store != null) Pages.asked?.let { pages.lead(store.computer.id, it); Pages.asked = null } }

    if (store == null) PairPage(tying) else key(store.computer.id) {
        val id = store.computer.id
        // NavDisplay keeps a page as it was first given while what's open doesn't change; tied again, the computer has another store
        val now by rememberUpdatedState(store)
        val go = { r: Route -> if (r is Route.Pair) tying.error = null; pages.go(id, r) }
        val back = { if (pages.of(id).last() is Route.Pair) tying.error = null; pages.back(id) }
        val shots: suspend (String, String, Boolean) -> ByteArray = remember(store) { store::questionPicture }
        // The list beside the pages, where there's room (Beside.kt)
        val wide = remember { mutableStateOf(false) }; val list = @Composable { HomePage(computers, now, pages.onTopics(id), { pages.turn(id, it) }, pages.seeking, { pages.seeking = false }) { r -> if (r is Route.Pair) tying.error = null; if (wide.value) pages.beside(id, r) else pages.go(id, r) } }
        @Composable fun Shown(open: List<Route>) = NavDisplay(open, onBack = back) { r -> NavEntry(r) { CompositionLocalProvider(LocalStore provides now, LocalShots provides shots, LocalLeaving provides if (wide.value) Leaving.of(pages.of(id).drop(1), r) else Leaving.Back) { when (r) {
            Route.Home -> if (wide.value) PickOne() else list()
            Route.Settings -> SettingsPage(now, back, go) { pages.home(id); computers.forget(id) }
            Route.Speech -> SpeechPage(now, back)
            Route.Deleted -> DeletedPage(now, back)
            Route.Consent -> ConsentPage(now, back)
            is Route.Secrets -> SecretsPage(now, r.project, back)
            Route.Devices -> DevicesPage(now, back) { go(Route.AddDevice) }
            Route.AddDevice -> AddDevicePage(now, back)
            Route.Account -> AccountPage(now, back)
            is Route.Pair -> PairPage(tying, again = now.computer.takeIf { r.again }, adding = true, back = back)
            is Route.Chat -> ChatPage(now, r, back, go)
            is Route.Search -> ChatSearchPage(now, r, back, go)
            is Route.Found -> FoundPage(now, r, back, go)
            is Route.Tasks -> TasksPage(now, r.stage, back, go)
            is Route.ProjectTasks -> ProjectTasksPage(now, r.chat, back, go)
            is Route.Task -> TaskPage(now, r, back, go)
            is Route.Session -> SessionPage(now, r, back, go)
            is Route.TaskChanges -> TaskChangesPage(now, r, back, go)
            is Route.Change -> ChangePage(now, r, back)
            Route.Done -> DonePage(now, back, go)
            Route.Feed -> FeedPage(now, back, go)
            Route.Inbox -> InboxPage(now, null, back, go)
            is Route.Questions -> InboxPage(now, r.chat, back, go)
            is Route.Waiting -> EntryPage(now, r.entry, back, go)
            is Route.Draft, Route.GeneralDraft, Route.NewTopic -> BeginPage(now, r, back, go) { made -> pages.instead(id, r, Route.Chat(made)) }
            Route.Usage -> UsagePage(now, back, go)
            is Route.UsageOf -> UsageOfPage(now, r, back)
            is Route.Files -> FilesPage(now, r.project, back, go)
            is Route.FileChanges -> FileChangesPage(now, r.project, back, go)
            is Route.Site -> SitePage(now, r, back)
            is Route.Paper -> PaperPage(now, r, back, go)
            is Route.File -> FilePage(now, r, back, go)
        } } } }
        if (DESK) Beside(now, pages, wide, list, back) { Shown(it) } else Shown(pages.of(id))
    }

    tying.telling?.let { return NearPage(computers.local, it) }
    tying.question?.let { q -> Ask(q.title, q.text, tr("Connect", "Подключить"), q.dangerous) { q.say(it) } }
    if (store == null) return
    store.passed.getting?.let { name -> Box(Modifier.fillMaxSize(), Alignment.BottomCenter) { PageNote(Glyph.ArrowDown, tr("Getting $name", "Получаю $name")) } }
    store.problem?.let { Said(tr("Couldn't do that", "Не получилось"), it) { store.problem = null } }
    if (pages.of(store.computer.id).last() is Route.Pair) return // it says these itself
    val going = tying.going; val error = tying.error
    if (going != null && tying.question == null) Alert({}, {}, text = {
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.CenterVertically) {
            CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp)
            Text(tr("Connecting to $going…", "Подключаюсь к $going…"), style = ui(16, color = Theme.text))
        }
    })
    if (error != null) Said(tr("Couldn't connect", "Не удалось подключиться"), error) { tying.error = null }
}

