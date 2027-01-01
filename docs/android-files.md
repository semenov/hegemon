# Android: a project's files, what a task changed, sites (hgm-mbdpae, Dec 31)

What each page shows and why is the iPhone's: `docs/files.md`, `docs/task-store.md` (Undoing), `docs/site.md`. Here only what's Android's own.

## Files and changes

- `model/ProjectFiles.kt` (the tree, a file as it's opened, `Passed`: one on its way to another app), `views/FilesPage.kt`, `views/FilePage.kt`; `model/TaskChanges.kt`, `views/TaskChangesPage.kt`: a task's files, their lines, undoing.
- **Code** (`views/CodeView.kt`) is a list of lines, each measured when it comes onto the screen: 6000 lines and minified code open at once. A change of a file goes through the same view, `Diff` makes git's lines ready for it off the main thread.
- **To another app** a file goes through our `FileProvider`: that app may read this one file and nothing else of ours. A PDF is drawn by the system's `PdfRenderer`, page by page.
- A file with keys is covered until asked for, as on the iPhone, and isn't found by what's in it.
- `readNBytes(int)` needs Android 13: read into an array by hand.

## Sites

- `net/SitePipe.kt`, `model/Site.kt`, `views/SitePage.kt`. The iPhone gives its web view a proxy of its own (`docs/site.md`); Android's web view knows only a proxy **for the whole app** (`ProxyController`, androidx.webkit). Nothing else of ours goes through a web view, so it's set while a site is open.
- **The proxy is a socket on 127.0.0.1**, which any app on the phone could reach. So it asks for a password made anew each time, which only our web view is told (`onReceivedHttpAuthRequest`, tried: it is called for a proxy's 407). A question for a password from a site itself isn't answered with it.
- **`localhost` goes past a proxy by default.** The rule for it is turned round (`setReverseBypassEnabled`, only `localhost` and what's like it goes through the proxy). A page's address outside goes as in any browser.
- **A stream that has ended** still sends what the page said before (`over`); only a lost connection throws it away (`dead`). `SiteEndTest`.
- Behind it the way is the iPhone's: a sealed connection of its own to the computer, which opens only this project's ports and pages.
- **Tried**: another program's port is refused, `.env` gives 403, 9 MB come whole, Vite's WebSocket changes the page on the go.
- **Without those abilities** (an old Android System WebView) the page says that the web view has to be updated in the shop.
- **The web view outlives a turn of the device** (`SiteWeb`, kept by the `Site`): it has the app's context and borrows the activity's only for its dialogs.
- What a page keeps is apart for each project (`ProfileStore`): all of them are `localhost`.
- "Back" goes back in the page first, then closes it. A file that a page gives to download says that it's for the browser on the computer.
- **Links** in answers, reports and comments: `views/PaperPage.kt` (`rememberTaps`) for all pages: a site or a page opens as one, something to read is read here, the rest goes to another app.

- **A line in a link** (`main.go:12`, `:12-20`, `#L12`; `LinkTarget.lines`, hgm-6tpd7w): `Route.Paper` and `Route.File` carry it, `CodeView(lines =)` goes there once and lights it, a quarter down the screen, as the iPhone (`docs/chat-ui.md`, Files linked in answers).
  Markdown and `.html` open as source then. Until it's gone to nothing is drawn, or the file's beginning flashes. From a project's Markdown a big file's parts are fetched up to the line first (`FilePage`).

"Show a place" on a site and writing about lines of a file: `docs/android-chat.md`.

## Trying it

`tools/android.sh run && tools/android-more.py <dir> [port]`, `<dir>` with `relayd`, `lunokod` and `client.test` (built as `docs/android.md` has it): all of this and `docs/android-usage.md` on the emulator, some five minutes.
After the port, names of its parts (`usage`, `history`, `files`, `undo`, `site`, `waits`) run only those; one that fails doesn't stop the others.
With `hold` after the port it only stages all that and waits for `<dir>/stop`, to look around by hand. A pairing code lives ten minutes: a new one is `lunokod pair --no-wait` with the server's `LUNOKOD_STATE` and `LUNOKOD_CONFIG`.
