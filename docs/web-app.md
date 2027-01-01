# Lunokod in a browser (hgm-3hmrcj, Dec 31)

The page is given by the server on the person's own computer, at `http://127.0.0.1:47434/`, and works in a browser on that computer. The user: "let's do a web version in parallel", and "if we
don't need it later, we'll drop it": so it's **kept apart** (Taking it out, below). First step: projects, a chat, questions, tasks; then files and what a task changed (hgm-wtnusy).
Then settings, devices, the agents, their limits and usage (hgm-33a29v; `docs/web-usage.png`), search, quotes, the queue and keys (hgm-zrqf7f; `docs/web-search.png`).

## What it's made of

- `web/`: TypeScript, React, Vite, chosen with the user. React because the page is long lists that change by pieces, TypeScript because the protocol is large; both are what an agent writes with the fewest mistakes.
  One more library, `@noble/ciphers` (small, audited, needs nothing): browsers have no ChaCha20-Poly1305, which files are sealed with. No router, no state store, no Markdown one, no CSS one. `package.json` has exact versions.
- **`tools/web.sh`** checks the types, runs the tests and builds into `backend/web/`, which **is in git** and goes into the program (`//go:embed`, `backend/web_assets.go`). So the server is built without Node, by others too.
  `web/built.sum` says of which source it was built; `tools/test.sh` fails if that's another one. A conflict in `backend/web` or `built.sum` at a rebase: take either side, then `tools/web.sh`.
- `web/src/net/`: the connection. `wire.ts` is what a way to the computer has to do (`Dial`), `door.ts` the one on this computer, `relay.ts` the one from other devices, `link.ts` requests, subscriptions and connecting anew over whichever it is. The way is chosen in `main.tsx` and `remote.tsx` alone.
- `web/src/model/`: what's known, with no React in it, after the app for Android file by file (`chat.ts`, `closing.ts`, `markdown.ts`, `tasks.ts`…). Tests, `web/test/`, by the same examples as the apps', `protocol/*.json`; run by Node as they are.
- `web/src/app.ts`: the store and the addresses (`#/chat/<id>/task/<id>`). `web/src/views/`: the screens. Under 800 points one pane with a way back, from 800 the list beside it, from 1240 the tasks as a third.
- Texts are `tr("English", "Русский")` as in the apps, the other six languages from the same `backend/words`, given at `/words/<language>.json`. `tools/words.py` reads TypeScript too.
- The page comes with the server, so they're always of one version: when the server goes over to a new one, the page sees another `page` in `welcome` and loads itself again.

## The first project

hgm-z9ddzw, Dec 31: somebody without the app has to get all the way here.

- `#/new` is a project not made yet: `POST /api/chats` with `idea` (0.1.1 knows it too), the folder and the name come from the message. "New project" stands over the list; with no projects the box is at once in place of "Choose a project" (`Nothing`), on a narrow page a button.
- No agent ready: a card leading to "Agents and usage" stands in the box's place (`useNoAgent`), for any project's first message. While it or that page is open, the agents are asked for every 15 s (`Peeking`), quietly: the terminal is often another computer's, so the page never gets hidden and shown.
- Tried from the digits to the second project in Chromium, 1280 and 390 wide, on a scratch relay with this server and 0.1.1's, `tools/agent-mock.py` as `claude`.
- A server without `GET /api/tasks/usage` (0.1.1): what the limits go on isn't shown (`App.noReports`); known by `unknown_call` or, from before that code, by the words.

## Files and changes

As in the apps (`docs/files.md`), by the same calls; nothing for the page alone in the server. `web/src/files.ts` asks, `model/files.ts`, `model/syntax.ts`, `model/sheet.ts` are the tree, the colors, the lines of a file and
of a comparison, after the Kotlin ones; `views/files.tsx`, `views/changes.tsx`, `views/code.tsx`, all styles in `files.css`, git's colors only there (`.git-…`).

- Addresses: `#/files/<project>`, `/changed`, `/at/<path>`, `/was/<path>` (gone from the disk); `#/chat/<id>/task/<id>/changes/<n>`. So the browser's "back" and a reload work.
- Width. Files: from 800 the tree and the file, from 1240 the projects too. Changes get the whole window: from 900 the list and the file, from 1200 before and after beside each other, for changed files only: a new one has nothing to stand beside.
- The code is in the page whole, in pieces of 60 lines with `content-visibility`, not a window of lines as on the phones: so the browser's own search and selection work. Numbers and signs are `::before`, so what's copied is the code alone.
- While it's on the screen, the tree and git are asked every 4 s, the file every 3 s (`since`, `rev`: mostly "same"); the scroll stays where it was. Open folders are remembered in the browser.
- Markdown opens as a document, with a button for its source; a link in it to another file of the project opens that. Pictures come as `data:`, which the CSP allows.
- **"Write about it"** (hgm-safdwz; `views/writes.tsx`, `linesOf`, `linesQuote`): over selected lines of a file and of a change, as in the apps (`docs/files.md`, Writing about lines): a word to the task, or to the project's chat. A box and a draft of its own.
- **Undoing what a task changed** (hgm-safdwz; `model/undo.ts`, `views/undo.tsx`): the server's rules and words, `GET /api/chats/<id>/undo` and `POST …/undotodo` (`docs/task-store.md`, Undoing). Opening the window changes nothing. Open to other devices too.
- A task beyond the last 30 comes shortened in the list, with no commits: its page asks for it whole by its number (`App.findBygone`), or it has neither changes nor the undoing.
- A link `main.go:12` is a line of a file, not an address with the scheme `main.go` (`linkOf`). A link to a site on the computer, from another device, says that it opens there or in the app.
- On a phone it looks as the app does (`.leaf-page`, `docs/web-parity.md`), and what has changed is a page, not a tab.
- Left out: PDFs in a project's files and saving a file (that's `raw`). "Share" gives what the page has already.

## Settings, devices, usage

As the iPhone's (`docs/settings.md`, `docs/token-usage.md`, `docs/pace.md`), ported from Android's `Usage.kt`, `Agents.kt`, `Models.kt`: a rule changed there is changed in `web/src/model/usage.ts`, `agents.ts`, `models.ts` too; `web/test/usage.test.ts` has the cases of `UsageTest.kt`.

- Addresses: `#/settings`, `#/settings/devices`, `#/usage`, `#/usage/<axis>/<name>/<days>` (axis `all` for everything). The gear is over the list, the usage card with the rings above the tasks, as on the iPhone.
- The language is the browser's or the one picked, in `localStorage`: this browser's alone; the page loads itself again with it. The look isn't a setting: Lunokod is dark everywhere (`docs/look.md`).
- A chat's model and level are in its head, under the name; on a phone with the name in the middle, as the app's. Another agent only by the button, with the same question first (`switchAsks`).
- Settings change at once, over what the computer last sent (`App.settings`), and go back if it refuses.
- **Devices are only shown.** Tying, renaming and removing stay with the apps: a page a stranger got into mustn't let others in. A browser may take off itself alone (`POST /api/unpair`).
- Agents aren't installed or signed in from here: the command to copy, as on Android at first. No email, no deleted chats either.

## Pictures and files

hgm-m5jpq6, Dec 31. Attached in a chat, a task and a new project; shown in messages, answers, steps, reports and questions; downloaded.

- **The way is every app's**: `POST /api/uploads`, a sealed file by PUT, and back by GET, only at the page's own address, `/v1/blobs/<id>` (`passed` in `web.go`, `servePassed` of `direct.go` behind it). From another device it's the relay's store, by the same words. 120 MB went in 4 s.
- **Taking** (`model/enclosed.ts`): the plus, a drop anywhere on the pane, a paste. A table or a text copied from a program brings its picture along: then the words are pasted (`meansFiles`). A folder is refused in words.
  Pictures as on the iPhone, four, smaller, inside the message; the fifth and what the browser can't read go as files, up to 200 MB. They're kept in memory only, so a new version of the page waits till they're sent (`App.renew`).
- **Order**: a message waits for the files of those written before it. A break in the connection: it goes on by itself, as words do.
- **Showing** (`views/enclosed.tsx`; pictures by touch: `looking.tsx`, `docs/web-parity.md`): over the page. What a file is, is read from its bytes, never from its name (`kindOf`). Pictures, text with the line a link points at, Markdown; a PDF opens in a new tab (the CSP lets nothing be put into the page); all else is only downloaded.
- **Only a PDF gets an address that can be opened** (`blob:`), an SVG a `data:` one inside `<img>`: a page or a drawing out of a project would run as ours. HTML is shown as text. No picture from the net is fetched.
- **A message's own picture** (`SentPicture`; hgm-w2fdm4, Jan 1): `thumb`, 240 px, was stretched three times over on an iPhone. It still gives the place its size; `image?…&small=1` (800 px) is laid over it, so nothing moves.
  One sent from here is put there from what was attached (`Pictures.put`) and never asked for. They're kept in memory only: `relay/privacy.*.md` names all that a browser keeps, and pictures aren't in it.
- A picture is fetched 900 points before it's seen; the observer's `root` has to be what scrolls, or its margin does nothing. One that comes, or doesn't, above what one reads leaves that in its place (`still`).
- A task's report has its question's shared pictures in it already: the card there shows only those of the answers.

## Search, quotes, the queue, keys

hgm-zrqf7f, Dec 31. As the iPhone's (`docs/chat-ui.md`), by the same calls: `search`, `around`, `takeback`, `GET /api/topics?q=`; in the server only their lines in `webCalls`. Styles in `search.css`.

- **In a chat** (`views/search.tsx`, `model/search.ts`): `#/chat/<id>/search/<words>`, and `/<item>` after it for a place found, so "back" and a reload work. From 1240 it stands where the tasks do, narrower in the chat's place.
- **A place found is a piece of its own** (`Piece`): another `Chat` with `piece` set, loaded by `around`, never subscribed, more of it on both sides. It lies over the chat, which keeps its place and is `inert` meanwhile. Nothing is answered or taken back in it.
  Its rows' ids begin with `p-`, the chat's with `r-`: both are on the page. The words are marked by the CSS Highlight API, so nothing drawn is changed; without it only the message lights up.
- **Over the list**: projects by name, description, last message (`findIn`), topics by title and, asked from the computer, by what was said in them. No new project from there.
- **Quotes** (`model/quote.ts`, `views/quotes.tsx`): select, "Reply". What can be answered in which box is said by `data-reply` on what holds it: a chat, or `<chat> <task>`. Code goes as code with its language. A quote alone isn't sent.
- **Discuss separately** (`views/aside.tsx`): `POST /api/topics` with `about`, in `webCalls` since Jan 1: it begins a chat, as `POST /api/chats` does, which a browser might before. What it's from is kept in the tab (`App.asideOf`).
- **Drafts** (`model/drafts.ts`) are the store's, not the box's: quotes and messages taken back are put in from elsewhere. `wanted` is the box to get the keyboard. Kept in the tab as the very text to be sent.
- **The queue** (`queued.ts`): "Take back" brings a message into the box with what's attached, fetched before it's taken. One with a secret can only be dropped: "Don't send".
- **Keys** (`views/keys.tsx`, one listener; the list by ⌘/ and in the settings): ⌘K the list's search, ⌘F the chat's (once more: the browser's own), ⌥↑ ⌥↓ the chat above and below, ⌘. stop, ↑ in an empty box the queued message, Esc. Ctrl for ⌘ elsewhere.
- What comes in above must be held at that very moment (`earlier(hold)`): held after the answer it's too late, and the feed jumped by a screen or two.

## Dictation

`docs/web-dictation.md`.

## On a phone

hgm-mc7qqe, Jan 1. The look: `docs/look.md`. The microphone and Send go by the app's rules (`showSend`, `micLast`, `micAlone`, `docs/chat-ui.md`) at any width, in a task's comments too.

- **The keyboard** (`views/keyboard.ts`): Safari doesn't make the page lower, it pushes all of it up, by where the field stood when it got the focus. So a tap focuses it from our code, the page already as high as it will be (remembered in `localStorage`), and the feed gives way, its end kept in sight.
  Nothing is drawn while the keyboard gets ready, so a motion begun with the tap is over unseen: the page gives way at the first `resize` of `visualViewport`, and goes up with the keys.
- As in the app: a tap on the feed puts the keyboard away, scrolling doesn't; sending does. Return is a new line. In use the field takes two rows, the buttons below.
- **A chat's head** (hgm-28b9dx, Jan 1; `chat.tsx`, `session.tsx`): `.floats` lies over the feed, which has `--head` of room more above. Its blur is on `::before`: a `backdrop-filter` on the head itself would take the capsule's own away.
  The name opens the chat's panel (`SessionPanel`), the ring leads to the usage, and Back there to the chat (`app.before`). Search is in the panel.
- **The pills** lie over the feed's end, which has `--over` of room more below. One question leads to itself, several to their list.
- **The model in the field** (`.what-runs`): its two faces go by the class `tall`, as the field does. At rest the words give way first ("Queue"), then the name ("Opus"): `fits.ts`, as `modelAtRest` in Composer.swift.
- **"/"** (`model/commands.ts`), at any width: the names come by `GET /api/commands` at the first "/"; where the server doesn't tell them there's no list. "Compact" in the panel is the message `/compact`.
- Safari's own bar over the keyboard (arrows, the tick) can't be taken away by a page.
- **From screen to screen** (hgm-f7v74q, Jan 1; `views/stack.tsx`, `model/way.ts`, `web/test/way.test.ts`), below 800 points only. Every entry of the browser's history has its number in `history.state.at`; `Way` has the screens of those it has seen.
  The earlier ones stay on the page in React's `Activity` (`display: none`, effects undone, `inert`): nothing of theirs runs, and the browsers keep their scroll. The first and the last four; further back a screen is made anew. So an effect runs again when one comes back: it may not
  reset what's there.
  What looks for an element on the whole page finds the hidden screens too: `:not([inert] *)`.
- **Ours only for presses.** Safari shows its own motion for the swipe from the edge, so a move by the browser itself (swipe, its buttons) changes the screen at once. "Reduce motion": at once too.
- **Back is back**, as in the app: the arrow (`goBack`) goes to where one came from, and only with nothing there to the place above; a link to a screen one came through goes back to it (`go`, and a click on any `a[href^="#/"]`). On a wide screen all as before.

## Notifications

hgm-xdn98m, Dec 31 (`docs/web-notifications.png`): `web/src/notify.ts`, its rules in `web/test/notify.test.ts`. What is told of, and in which words, is the computer's: `SUB /notes` (`docs/protocol.md`, Over the connection), made for the window for Linux. The page's own in the server is a line in `webCalls`.

- **On only by the switch** "In this browser" in the settings, and only then the browser asks for its permission. It's this browser's alone (`localStorage`); "When it's done" beside it is the computer's, for all devices.
  Turned on, one says so at once: if it isn't seen, the system forbids the browser's notifications, which a page can't find out.
- **Of several tabs one shows them**, the one with the lock `teller <computer>` (Web Locks); when it's closed, the next. What a tab has before the person's eyes (in front, with the focus) is the name of a lock too, `eyes <wide> <address>`: the browser takes it back however a tab ends. What's in sight in any tab isn't told of (`inSight`: beside its tasks a chat is in sight too).
- **Taken away**: looked at in any tab, answered anywhere (`waits`, 3 s after it came at the earliest: the inbox may be later than the note), read on another device (the chat's `unread`), or the page goes: a click would lead nowhere then.
- **A click**: the tab comes to the front, and the task, the chat at its question, the project's tasks if they stopped, or the agents if one is signed out.
- After a break, and after the page has loaded itself anew, what was missed comes by `after`, kept in `sessionStorage` for 10 minutes.
- The number in the tab's title is what waits for the person, with notifications or without (`Panes`).
- No answers right in a notification: buttons are only for those of a service worker. Phones' browsers have no others at all, so there's no switch there (`can`): the page from other devices has notifications in browsers on computers.
- The page from other devices may meet a server without `/notes`: it's refused, and the switch says to update Lunokod there.
- **With the page closed** nothing comes. It would take a service worker with Web Push: a subscription at the browser maker's service (Google, Mozilla, Apple; free), the server sending there itself with a VAPID key and its text sealed (RFC 8291), or the relay for it. The browser has to be running, Safari on a Mac aside; on an iPhone the page
  has to be on the Home Screen and on https. The worker would open the page from the click, and could have the buttons. Not made: there are the apps.
- Tried in Chromium on a scratch server with a stand-in for `Notification` that writes down what's shown (the system's own can't be seen or clicked by a script; that Chrome takes ours was tried apart), `document.hasFocus` replaced, for Playwright's pages always have the focus.
  Firefox takes ours too; in WebKit the stand-in only, Playwright refuses it the permission.

## Trying it

- The box with the iPhone's keyboard: `tools/safari-typing.sh <scratch dir> <chat>`, Safari in the simulator: the head stays, the field is over the keys, and pictures of each step. Motion only from a recorded video, by frames.
- With made-up chats and no server: `tools/web-demo.py`, http://localhost:47435. The built page with `web/demo/demo.js` before it, which stands in for the connection. What the page asks anew, it has to answer.
- With a scratch server: `TOWER_STATE` **and** `TOWER_CONFIG` (a `projects_dir` of its own and a `relay` that leads nowhere, `ws://127.0.0.1:9`). Without the second it takes the real `~/Dev` and the real relay.
  Its port is any free one, kept in `<state>/web-port`. `hegemon web --link` with the same two gives the link; in an agent's session also `HEGEMON_SOCKET=<state>/local.sock`, or it asks the real server. `tools/claude-mock.py` as `claude` plays answers and questions.
- Seen in Chromium only, Dec 31: 1440, 1000 and 390 wide; an answer as it's written, ready answers, a permission, a question with options, tasks and comments, a new project, a break (what was sent meanwhile went by
  itself). Files and changes at the same widths: 6000 lines, minified code, 300 files, a picture before and after, a file changed while read.
- Undoing, tried on a scratch project with real git, from both pages: a double click, others' later work and uncommitted files kept, brought back byte for byte, a file changed while the window was open, a merge going on.
  Its refusals "shared", "mixed" and "gone" were seen in tests only.
  Settings, devices and usage the same way, with `tools/stage-usage.py` and `TOWER_AGENTS=staged`; in German, French, Portuguese, Japanese and Korean nothing is wider than 390 points.
- Files, Dec 31, on a scratch server: Chromium all of it, 1440, 1000 and 390 wide; WebKit (Safari's engine, not Safari) sending and the viewer. Drops and pastes were events made by a script, not a hand.
- Search and the rest, Dec 31: Chromium, the same three widths, a scratch server with `tools/stage-search.py` and `claude-mock.py`.
- **Other browsers** (hgm-t4yc6f, Dec 31): all of the above, writing about lines and undoing too, in Playwright's WebKit and Firefox, on a scratch server; 14 screens at the three widths. Not Safari for Mac itself, nor a click on the system's own notification.
  Safari in the iPhone's simulator, driven by touch from an XCUITest: a selection, "Reply", an answer. There the box was left under the keyboard (`preventScroll`), and iOS's menu covered "Reply": on touch screens it stands at the feed's foot.
- Firefox of Playwright in an agent's session needs `CFFIXED_USER_HOME` (a folder of one's own), else "Could not find profile folder"; and the pref `pdfjs.disabled=false`, or a PDF is downloaded. An unsent message holds back the new page (`App.renew`), in tests too.
- Playwright copies the body of a PUT to itself and falls over at about 100 MB: that's not the page.

## Who may come in

The door (`backend/web.go`) is on 127.0.0.1 alone, always, with no setting for the network. But any site open in the browser can knock at localhost, and so can any program. So:

- **Host** must be `127.0.0.1:<port>`, or 421: a site whose own name was made to lead here (DNS rebinding) says its own name. `localhost` is only led on to 127.0.0.1, so that there's one origin.
- **Origin** must be the page's on the WebSocket, or 403: a browser lets another site open one, but not lie about where it's from. No CORS headers. The page can't be put in a frame.
- **`hegemon web`** lets a browser in: a link with a word after `#` (it's in no log), once, for 10 minutes, kept as a hash. An agent's session can't get one for the real server (`pairAllowed`).
- Then a browser is known by a **key it can't give out** (WebCrypto, ECDSA P-256, not extractable, in IndexedDB): it signs the server's random number with the origin. No cookie: one goes to every port of a host, so any project's site on localhost would get it.
  Nothing secret is sent, so a program that has taken the port while the server is off gets nothing to use later.
- It may ask only for what's in `webCalls`: chats, a new topic, pinning and putting away, tasks and undoing what one changed, the inbox, files to look at, what a message, a report or a question names, models, the names of the commands, usage, the list of devices without the email. Not account, secrets, tying or removing devices, nor `raw`, a file as it is.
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

## Taking it out

`web/`, `backend/web*.go`, `backend/web/`, `tools/web.sh`, `tools/web-demo.py`, `tools/web-host.sh`, `tools/web-remote.py`, `relay/web.go`, this file; then what the compiler and `grep -rn "web.sh\|web/src\|webRows\|webPath\|webLocal\|cmdWeb"` name: a few lines in
`devices.go`, `relay.go` (`pc.browser`), `identity.go`, `focus.go`, `keys_closed.go`, `main.go`, `tools/words.py`, `tools/test.sh`. `serveSub` in `relay.go` may stay.

## From other devices (hgm-bh7jyx, Dec 31)

One page of ours for everybody, over https, at `https://web.lunokod.app`, out since Dec 31 with the user's yes. The browser is tied as any device, by the digits or the link of `hegemon pair`,
and talks through the relay by today's protocol, sealed end to end. The relay sees no more than of an iPhone.

- Names for each computer were dropped with the user: they lead to a home address only, every computer would need a certificate, and Let's Encrypt gives [50 a week for a domain](https://letsencrypt.org/docs/rate-limits/).
- **Two pages of one source.** `main.tsx` is the one on the computer, `remote.tsx` (`web/remote.html`) this one; `backend/web` has nothing of the relay in it. What only this one has: `net/relay.ts`, `seal.ts`, `digits.ts`, `computers.ts`, `views/tie.tsx`, given to `Root` from outside.
- **`seal.ts`**: WebCrypto does X25519, HKDF, HMAC; the cipher is the library's that files are sealed with. **`digits.ts`** needs only a point by its x (BigInt), WebCrypto multiplies.
  `web/test/relay.test.ts` holds both to `protocol/crypto.json`, and plays a computer behind a relay: tying, lost answers, parts, forged and repeated messages.
- **The welcome proves nothing**: `proven` asks `/api/version` sealed, and only an answer that opens makes a connection. A word in the open after the handshake is a lost connection. `not_paired` before it may be the relay's lie, so the key isn't deleted for it.
- **The key**: a pair for each computer, not extractable, in IndexedDB (`computers.ts`), read back after it's written: a private window may keep nothing. Tied again, the browser goes with the same key.
  **Safari 27 can't store X25519** (hgm-66z5ym): `structuredClone` throws, IndexedDB gives null for the whole row. There (`canStore`) the key is stored locked by an AES-GCM key that can't be taken out (`newLocked`), and unlocked into one that can't either.
  Weaker: a script in the page could unlock it into one that can be taken out and carry it away, elsewhere only use it while the page is open. Taking the browser off the computer's list ends both.
  Safari [deletes what a site has stored](https://webkit.org/blog/11338/cname-cloaking-and-web-privacy/) after 7 days without a visit, unless it's on [the Home Screen](https://webkit.org/?p=10218), which has a store of its own: the page says so before tying.
- **A link in the address** (`#relay=…`) is taken out at once and always asked about; one with another key for a known computer is warned of; one through another relay is refused.
- **What a browser may**: `webCalls` and `webFields`, the same as on the computer, and `webDevices` without the email. **A call added there for the local page is open to a browser anywhere**: think of both.
  A page that somebody replaced could tie itself as an iPhone, so this narrows the harm of a stolen browser, not of a replaced page.
- `#/computer`, from the computer's name over the list: taking this browser off, other computers, adding one. "Disconnect" in the settings leads there.
- **The relay**: `WEB_ORIGIN` (`relay/web.go`), one exact address; without it no page is let in and nothing has changed. With it that page may connect, ask whose digits those are, and bring and take files (`/v1/blobs/`, by the computer's word as every app).
- **The host**: `web/host`, nginx with files alone, no log of visits, the policy in `nginx.conf`. `tools/web-host.sh` puts it together in `dist/web-host`. Nothing else may live at that address: another page there would share the key's store.
- Versions: this page meets older and newer servers, as the iPhone does: ask `can` before showing what's new. The page on the computer is always of one version with its server.

**The risk: whoever changes the page on our server gets the chats** of everyone who opens it then, though the relay itself can't read a word. The apps don't have that: their code is signed. The page says it where one ties.
What lessens it: nothing else on that host, no scripts from outside, the CSP with Trusted Types,
`tools/web-remote.py check <address>` (is what's served what git makes). Not made: that check by the clock from another machine, a service worker that keeps the version one has. What removes it: only the page from one's own computer, or the app.

**Trying it**: a scratch relay (`docs/testing.md`) with `WEB_ORIGIN=http://127.0.0.1:<port>`, a scratch server with that `relay`, `tools/web-remote.py serve <port> ws://127.0.0.1:<relay's>`; the headers are those of `nginx.conf`. `hegemon pair --no-wait` gives digits and a link.
Seen so, Dec 31, in Chromium, Playwright's WebKit and Firefox: digits right and wrong, a link, another key, a question answered, 300 KB sent, a picture and a file attached, a linked one opened, one with keys refused,
  the computer gone and back, taken off from either side. Not on a real iPhone.
Safari in the iPhone's simulator, by touch: `tools/safari-web.sh <dir with relayd and hegemon> <port>`: digits, Safari closed and opened, disconnecting. **After a change of the key or its store**: Playwright's WebKit stores what Safari can't.

**A new version of the page** goes out by hand, after landing: `tools/deliver.py` doesn't do it. The user agreed (Dec 31, hgm-t4yc6f) to this page and its documentation being updated from now on without a question:
so a task that changes `web/` does it itself. Nothing else goes to this address. The relay only if the page needs it, by its own rules.

1. `tools/web-host.sh`, then `hegemon use hegemon-web -- homebase deploy dist/web-host` (the app `lunokod-web` on base, where lunokod.app is).
2. `tools/web-remote.py check https://web.lunokod.app`, from the same commit.
3. What the page needs of the relay goes out before it, `docs/how-we-work.md`. `WEB_ORIGIN` is in the relay's environment (`homebase env --prod` from `relay/`): without it no page is let in.

The address is an A record in Cloudflare, "DNS only". Tried on the real address with a scratch server on the real relay, in WebKit and Firefox: digits, a chat with a file, search, a notification (a stand-in), a reload, taken off from the page. The risk is told in `relay/privacy.*.md` and `manual/en/browser.md`.

**Second step, only if the relay turns out slow or dear: directly, in one network, without a certificate.** The two find each other through the relay, and our sealed protocol goes inside.

| Way | On an iPhone | What it brings along |
|---|---|---|
| WebRTC data channel | works in Safari for years; home addresses are [hidden behind mDNS names](https://www.ietf.org/archive/id/draft-ietf-mmusic-mdns-ice-candidates-03.html), [with faults on iOS](https://bugs.webkit.org/show_bug.cgi?id=186302) | a large library (pion), resolving the names |
| WebTransport with `serverCertificateHashes` | [from iOS 26.4](https://caniuse.com/mdn-api_webtransport_webtransport_options_servercertificatehashes_parameter) | HTTP/3 in the server, a port open to the network, a new certificate every two weeks at most (its hash goes through the relay) |
| Chrome's [permission for the local network](https://developer.chrome.com/blog/local-network-access) | no: Chrome on computers and Android | a question to the user; a plain `ws://` to the home address, which `backend/direct.go` has already |

Advice: not to begin with it. If it's wanted, WebRTC, as the only one that works on iPhones of all versions; tried on a real iPhone first, a day's work, before anything is built.
