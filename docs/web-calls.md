# Who may come in, and what a browser may ask for

The page is `docs/web-app.md`; every call here is open from web.lunokod.app too (there: From other devices).

The door (`backend/web.go`) is on 127.0.0.1 alone, always, with no setting for the network. But any site open in the browser can knock at localhost, and so can any program. So:

- **Host** must be `127.0.0.1:<port>`, or 421: a site whose own name was made to lead here (DNS rebinding) says its own name. `localhost` is only led on to 127.0.0.1, so that there's one origin.
- **Origin** must be the page's on the WebSocket, or 403: a browser lets another site open one, but not lie about where it's from. No CORS headers. The page can't be put in a frame.
- **`lunokod web`** lets a browser in: a link with a word after `#` (it's in no log), once, for 10 minutes, kept as a hash. An agent's session can't get one for the real server (`pairAllowed`).
- Then a browser is known by a **key it can't give out** (WebCrypto, ECDSA P-256, not extractable, in IndexedDB): it signs the server's random number with the origin. No cookie: one goes to every port of a host, so any project's site on localhost would get it.
  Nothing secret is sent, so a program that has taken the port while the server is off gets nothing to use later.
- It may ask only for what's in `webCalls`: chats, their names and order of tasks, schedules, a new topic, pinning and putting away, tasks and undoing what one changed, the inbox, files to look at, what a message, a report or a question names, models, the names of the commands, usage,
  the list of devices without the email. Not account, secrets, tying or removing devices, nor `raw`, a file as it is.
  Of a PATCH only the fields in `webFields`: a new setting isn't the page's by itself. A new feature of the page adds its call there, with thought.
- **A task's model, auto-start and how it's done** (`PATCH /api/chats/:id/todos`): `id`, `auto`, `model`, `effort` (hgm-fzest2), `follows`, `readonly`, `alone` (hgm-4e456y). The page can write to a task and cancel it, so these give a browser nothing new.
  `text` stays closed: it becomes an agent's order, and it's changed by words to the chat. While a task runs the server takes its model alone, else 409, which the page shows as it is.
- **The review of a task's branch** (hgm-4e456y): `GET chats/:id/request`, `GET projects/:id/repos` (names, addresses without passwords, branches), `POST chats/:id/requesttodo` with `id`, `heads`, `over`, `pass`, `fix`, `text`, `client_id` only (`webRequest`).
  It publishes, but only what was shown (`heads` are its commits), to the repository's own address, which the page can't change; and the page's words to the chat could ask for the same.
- **A file with keys never goes to a browser**: the apps show one after "Show anyway", which is `open` in the request, and `webMay` refuses any request with `open`. The page only says that it's for the app. The same for one that an answer links to (`fileToPass.keys`).
- **`/v1/blobs/`** is plain HTTP, so it's guarded by itself: Host as everywhere, Origin ours (a GET of the page's own has none), and a word for that one file and that one deed, which only the WebSocket gives. What's there is sealed.
- 90 days unseen and it's forgotten; it's in the list of devices as a browser, and taking it off there ends its connection at once.
- The page: a strict CSP with Trusted Types, no `dangerouslySetInnerHTML`; an address from a text becomes a link only through `safeHref`; pictures from the net aren't loaded, only named.

What stays: a malicious program of the same user can read the chats on the disk anyway, so nothing here is against that. A program that has taken the port can show a page that looks like ours, though it gets no key.
On Linux the link is among `xdg-open`'s arguments for a moment, which other users of the machine can see.

## Opened for the order, schedules and names (hgm-wm43d5, Jan 1)

Each with only the fields it needs; `TestWebCommands`, `TestWebSchedules`, `TestWebMainScreen`. A PATCH that has no entry in `webFields` is refused whole.

- `POST chats/:id/ordertodos` (`ids`): the order of tasks not begun. `PATCH chats/:id` also `title`, a topic's name; `POST chats/:id/rename` and `projects/:id/rename` (`name`): the folder is renamed, as from the app.
- `PATCH schedules/:id` (`title`, `text`, `paused`, `at`, `days`, `dates`, `once`), `DELETE schedules/:id`, `POST schedules/:id/run`. A schedule's `text` is an agent's order, unlike a task's `text`, which is closed:
  without it "Change" is half of what the app has, and the page's words to the chat could make the same schedule. A new one is made by words only.
- `POST chats/:id/reset`, "Start fresh": the history stays above, and the page asks first. `GET projects/:id/folder`: where the folder is and how large, for "About the project".
- **Deleting a chat or a project stays closed.** The user: only if it can always be brought back. The folder goes to the Mac's Trash, and once that's emptied "Deleted chats" brings back the conversation without it.
  So the page has no "Delete" and no "Deleted chats". Taking a schedule away or starting fresh loses nothing that was done.
