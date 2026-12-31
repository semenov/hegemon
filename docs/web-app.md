# Lunokod in a browser (hgm-3hmrcj, Dec 31)

The page is given by the server on the person's own computer, at `http://127.0.0.1:47434/`, and works in a browser on that computer. The user: "let's do a web version in parallel", and "if we
don't need it later, we'll drop it": so it's **kept apart** (Taking it out, below). First step: projects, a chat, questions, tasks; then files and what a task changed (hgm-wtnusy).
Then settings, devices, the agents, their limits and usage (hgm-33a29v; `docs/web-usage.png`).

## What it's made of

- `web/`: TypeScript, React, Vite, chosen with the user. React because the page is long lists that change by pieces, TypeScript because the protocol is large; both are what an agent writes with the fewest mistakes.
  One more library, `@noble/ciphers` (small, audited, needs nothing): browsers have no ChaCha20-Poly1305, which files are sealed with. No router, no state store, no Markdown one, no CSS one. `package.json` has exact versions.
- **`tools/web.sh`** checks the types, runs the tests and builds into `backend/web/`, which **is in git** and goes into the program (`//go:embed`, `backend/web_assets.go`). So the server is built without Node, by others too.
  `web/built.sum` says of which source it was built; `tools/test.sh` fails if that's another one. A conflict in `backend/web` or `built.sum` at a rebase: take either side, then `tools/web.sh`.
- `web/src/net/`: the connection. `wire.ts` is what a way to the computer has to do (`Dial`), `door.ts` the only one now, `link.ts` requests, subscriptions and connecting anew over whichever it is. The way is chosen in `main.tsx` alone: the relay will be another `Dial`.
- `web/src/model/`: what's known, with no React in it, after the app for Android file by file (`chat.ts`, `closing.ts`, `markdown.ts`, `tasks.ts`…). Tests, `web/test/`, by the same examples as the apps', `protocol/*.json`; run by Node as they are.
- `web/src/app.ts`: the store and the addresses (`#/chat/<id>/task/<id>`). `web/src/views/`: the screens. Under 800 points one pane with a way back, from 800 the list beside it, from 1240 the tasks as a third.
- Texts are `tr("English", "Русский")` as in the apps, the other six languages from the same `backend/words`, given at `/words/<language>.json`. `tools/words.py` reads TypeScript too.
- The page comes with the server, so they're always of one version: when the server goes over to a new one, the page sees another `page` in `welcome` and loads itself again.

## Files and changes

As in the apps (`docs/files.md`), by the same calls; nothing for the page alone in the server. `web/src/files.ts` asks, `model/files.ts`, `model/syntax.ts`, `model/sheet.ts` are the tree, the colors, the lines of a file and
of a comparison, after the Kotlin ones; `views/files.tsx`, `views/changes.tsx`, `views/code.tsx`, all styles in `files.css`, git's colors only there (`.git-…`).

- Addresses: `#/files/<project>`, `/changed`, `/at/<path>`, `/was/<path>` (gone from the disk); `#/chat/<id>/task/<id>/changes/<n>`. So the browser's "back" and a reload work.
- Width. Files: from 800 the tree and the file, from 1240 the projects too. Changes get the whole window: from 900 the list and the file, from 1200 before and after beside each other, for changed files only: a new one has nothing to stand beside.
- The code is in the page whole, in pieces of 60 lines with `content-visibility`, not a window of lines as on the phones: so the browser's own search and selection work. Numbers and signs are `::before`, so what's copied is the code alone.
- While it's on the screen, the tree and git are asked every 4 s, the file every 3 s (`since`, `rev`: mostly "same"); the scroll stays where it was. Open folders are remembered in the browser.
- Markdown opens as a document, with a button for its source; a link in it to another file of the project opens that. Pictures come as `data:`, which the CSP allows.
- Left out: "Write about it" on lines, undoing a task's changes, PDFs and saving a file (that's `raw`).

## Settings, devices, usage

As the iPhone's (`docs/settings.md`, `docs/token-usage.md`, `docs/pace.md`), ported from Android's `Usage.kt`, `Agents.kt`, `Models.kt`: a rule changed there is changed in `web/src/model/usage.ts`, `agents.ts`, `models.ts` too; `web/test/usage.test.ts` has the cases of `UsageTest.kt`.

- Addresses: `#/settings`, `#/settings/devices`, `#/usage`, `#/usage/<axis>/<name>/<days>` (axis `all` for everything). The gear is over the list, the usage card with the rings above the tasks, as on the iPhone.
- The language is the browser's or the one picked, in `localStorage`: this browser's alone; the page loads itself again with it. The look isn't a setting: Lunokod is dark everywhere (`docs/look.md`).
- A chat's model and level are in its head, under the name, not at the message box as on the phone. Another agent only by the button, with the same question first (`switchAsks`).
- Settings change at once, over what the computer last sent (`App.settings`), and go back if it refuses.
- **Devices are only shown.** Tying, renaming and removing stay with the apps: a page a stranger got into mustn't let others in. A browser may take off itself alone (`POST /api/unpair`).
- Agents aren't installed or signed in from here: the command to copy, as on Android at first. No email, no deleted chats either.

## Pictures and files

hgm-m5jpq6, Dec 31. Attached in a chat, a task and a new project; shown in messages, answers, steps, reports and questions; downloaded.

- **The way is every app's**: `POST /api/uploads`, a sealed file by PUT, and back by GET, only at the page's own address, `/v1/blobs/<id>` (`passed` in `web.go`, `servePassed` of `direct.go` behind it). So nothing changes when the relay comes. 120 MB went in 4 s.
- **Taking** (`model/enclosed.ts`): the plus, a drop anywhere on the pane, a paste. A table or a text copied from a program brings its picture along: then the words are pasted (`meansFiles`). A folder is refused in words.
  Pictures as on the iPhone, four, smaller, inside the message; the fifth and what the browser can't read go as files, up to 200 MB. They're kept in memory only, so a new version of the page waits till they're sent (`App.renew`).
- **Order**: a message waits for the files of those written before it. A break in the connection: it goes on by itself, as words do.
- **Showing** (`views/enclosed.tsx`): over the page. What a file is, is read from its bytes, never from its name (`kindOf`). Pictures, text with the line a link points at, Markdown; a PDF opens in a new tab (the CSP lets nothing be put into the page); all else is only downloaded.
- **Only a PDF gets an address that can be opened** (`blob:`), an SVG a `data:` one inside `<img>`: a page or a drawing out of a project would run as ours. HTML is shown as text. No picture from the net is fetched.
- A picture is fetched 900 points before it's seen; the observer's `root` has to be what scrolls, or its margin does nothing. One that comes, or doesn't, above what one reads leaves that in its place (`still`).
- A task's report has its question's shared pictures in it already: the card there shows only those of the answers.

## Trying it

- With made-up chats and no server: `tools/web-demo.py`, http://localhost:47435. The built page with `web/demo/demo.js` before it, which stands in for the connection. What the page asks anew, it has to answer.
- With a scratch server: `TOWER_STATE` **and** `TOWER_CONFIG` (a `projects_dir` of its own and a `relay` that leads nowhere, `ws://127.0.0.1:9`). Without the second it takes the real `~/Dev` and the real relay.
  Its port is any free one, kept in `<state>/web-port`. `hegemon web --link` with the same two gives the link; in an agent's session also `HEGEMON_SOCKET=<state>/local.sock`, or it asks the real server. `tools/claude-mock.py` as `claude` plays answers and questions.
- Seen in Chromium only, Dec 31: 1440, 1000 and 390 wide; an answer as it's written, ready answers, a permission, a question with options, tasks and comments, a new project, a break (what was sent meanwhile went by
  itself). Files and changes at the same widths: 6000 lines, minified code, 300 files, a picture before and after, a file changed while read. Not in Safari or Firefox.
  Settings, devices and usage the same way, with `tools/stage-usage.py` and `TOWER_AGENTS=staged`; in German, French, Portuguese, Japanese and Korean nothing is wider than 390 points.
- Files, Dec 31, on a scratch server: Chromium all of it, 1440, 1000 and 390 wide; WebKit (Safari's engine, not Safari) sending and the viewer. Drops and pastes were events made by a script, not a hand.
- Playwright copies the body of a PUT to itself and falls over at about 100 MB: that's not the page.

## Who may come in

The door (`backend/web.go`) is on 127.0.0.1 alone, always, with no setting for the network. But any site open in the browser can knock at localhost, and so can any program. So:

- **Host** must be `127.0.0.1:<port>`, or 421: a site whose own name was made to lead here (DNS rebinding) says its own name. `localhost` is only led on to 127.0.0.1, so that there's one origin.
- **Origin** must be the page's on the WebSocket, or 403: a browser lets another site open one, but not lie about where it's from. No CORS headers. The page can't be put in a frame.
- **`hegemon web`** lets a browser in: a link with a word after `#` (it's in no log), once, for 10 minutes, kept as a hash. An agent's session can't get one for the real server (`pairAllowed`).
- Then a browser is known by a **key it can't give out** (WebCrypto, ECDSA P-256, not extractable, in IndexedDB): it signs the server's random number with the origin. No cookie: one goes to every port of a host, so any project's site on localhost would get it.
  Nothing secret is sent, so a program that has taken the port while the server is off gets nothing to use later.
- It may ask only for what's in `webCalls`: chats, tasks, the inbox, files to look at, what a message, a report or a question names, models, usage, the list of devices without the email. Not account, secrets, tying or removing devices, nor `raw`, a file as it is.
  Of a PATCH only the fields in `webFields`: a new setting isn't the page's by itself. A new feature of the page adds its call there, with thought.
- **A file with keys never goes to a browser**: the apps show one after "Show anyway", which is `open` in the request, and `webMay` refuses any request with `open`. The page only says that it's for the app. The same for one that an answer links to (`fileToPass.keys`).
- **`/v1/blobs/`** is plain HTTP, so it's guarded by itself: Host as everywhere, Origin ours (a GET of the page's own has none), and a word for that one file and that one deed, which only the WebSocket gives. What's there is sealed.
- 90 days unseen and it's forgotten; it's in the list of devices as a browser, and taking it off there ends its connection at once.
- The page: a strict CSP with Trusted Types, no `dangerouslySetInnerHTML`; an address from a text becomes a link only through `safeHref`; pictures from the net aren't loaded, only named.

What stays: a malicious program of the same user can read the chats on the disk anyway, so nothing here is against that. A program that has taken the port can show a page that looks like ours, though it gets no key.
On Linux the link is among `xdg-open`'s arguments for a moment, which other users of the machine can see.

## Taking it out

`web/`, `backend/web*.go`, `backend/web/`, `tools/web.sh`, `tools/web-demo.py`, this file; then what the compiler and `grep -rn "web.sh\|web/src\|webRows\|webPath\|webLocal\|cmdWeb"` name: a few lines in
`devices.go`, `focus.go`, `keys_closed.go`, `main.go`, `tools/words.py`, `tools/test.sh`. `serveSub` in `relay.go` may stay.

## From other devices: a proposal

Nothing of this is made. The user hasn't decided yet; relay, DNS and site untouched.

**First step: one page of ours over https, and the relay.** Say `web.lunokod.app`. The browser is tied as any device, by the QR code's link or the digits, and talks to the computer through the relay by today's protocol, sealed end to end. The relay sees no more than of an iPhone.

- One certificate for one address, free. Names for each computer were dropped: they lead to a home address only, every computer would need a certificate, and Let's Encrypt gives [50 a week for a domain](https://letsencrypt.org/docs/rate-limits/), renewals aside.
  A certificate for a local address (192.168…) nobody gives; one made at home has to be installed on each device by hand.
- **The handshake.** X25519 is in WebCrypto of [Firefox, Safari](https://blogs.igalia.com/jfernandez/?p=1913) and [Chrome](https://groups.google.com/a/chromium.org/g/blink-dev/c/A7lbRONS1lY); HKDF and SHA-256
  everywhere. ChaCha20-Poly1305 (the page has it now, from the library for files) [can't be counted on in Safari](https://developer.chrome.com/docs/modern-web-guidance/guides/security/client-side-encryption).
  So either a small audited library for that one cipher, and nothing changes in the protocol (**advised**), or AES-GCM as a second choice in the handshake. Digits need arithmetic on P-256 that WebCrypto doesn't give: begin with the link, then the same library family.
- **The key** in IndexedDB, not extractable, as now. Safari [deletes what a site has stored](https://webkit.org/blog/11338/cname-cloaking-and-web-privacy/) after 7 days of use without a visit, unless the page is [on
  the Home Screen](https://webkit.org/?p=10218): then the browser has to be tied again. So the page advises to put it there.
- **The risk: whoever changes the page on our server gets the chats** of everyone who opens it then, though the relay itself can't read a word. The apps don't have that: their code is signed and doesn't change under
  one's hands. Names of our own for each computer would be no better: with the DNS ours, we could issue a certificate and stand in between.
  What lessens it: the page on a host of its own with nothing else, no scripts from outside, a strict CSP; its files published with their hashes, and a check from outside that what's served is what's in git; a service worker that keeps the version one has and says when there's another.
  What removes it: only the page from one's own computer, as now, or the app. To be said to people in plain words, and in the privacy policy.
- **Versions.** The common page meets servers older and newer than itself, as the iPhone does: `api` in `welcome` and what the server says it can. The page on localhost stays of one version with its server.
- **Traffic** goes through us, as an iPhone's away from home does (`docs/traffic.md`); the page itself is about 130 KB packed, once a version.
- Work: the relay as a `Dial` with tests by `protocol/crypto.json`, tying, the page's host with its deployment, limits for strangers. No payment beyond the server there is.

**Second step, only if the relay turns out slow or dear: directly, in one network, without a certificate.** The two find each other through the relay, and our sealed protocol goes inside.

| Way | On an iPhone | What it brings along |
|---|---|---|
| WebRTC data channel | works in Safari for years; home addresses are [hidden behind mDNS names](https://www.ietf.org/archive/id/draft-ietf-mmusic-mdns-ice-candidates-03.html), [with faults on iOS](https://bugs.webkit.org/show_bug.cgi?id=186302) | a large library in the server (pion), resolving those names |
| WebTransport with `serverCertificateHashes` | [from iOS 26.4](https://caniuse.com/mdn-api_webtransport_webtransport_options_servercertificatehashes_parameter) | HTTP/3 in the server, a port open to the network, a new certificate every two weeks at most (its hash goes through the relay) |
| Chrome's [permission for the local network](https://developer.chrome.com/blog/local-network-access) | no: Chrome on computers and Android | a question to the user; a plain `ws://` to the home address, which `backend/direct.go` has already |

Advice: not to begin with it. If it's wanted, WebRTC, as the only one that works on iPhones of all versions; tried on a real iPhone first, a day's work, before anything is built.
