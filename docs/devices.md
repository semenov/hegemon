# The computer's email, tying a device, the list of devices (hgm-m6v72z, Dec 24)

The scenario and what the user chose are in `docs/friends-plan.md`. In short: only the computer signs in, by a letter; a phone, an iPad or
the Mac app is tied by a QR code or digits, and is never asked for an email. The user: "a simple version for now, we'll improve it later".

## Signing the computer in

- Asked for nowhere by itself since hgm-vjbxzc (Dec 25): everything works without it. `hegemon login [email]`, or Settings, Email in the app (`AccountSheet`). The computer asks the relay
  (`POST /v1/computer/signin`, signed with the computer's own key: `hegemon-computer-v1`, `relay/push.go` `signedBody`), the relay sends a letter.
- The link is `/signin#<token>`: after the `#`, so it's in no log. The page names the computer, shows four digits, the same as the computer does, and
  lets it in by a **button**: mail programs open links by themselves, and that alone must not sign anybody in. 15 minutes, once.
- The digits are there because anyone can type somebody else's email: whoever gets a letter they didn't ask for has nothing to compare them with.
- The computer hears of it by asking every 2 s while it waits (`watchDevices`, `backend/account.go`); it remembers the email in `account.json`.
- **Unsigned computers still work**: `SIGNIN_REQUIRED=1` in the relay's environment closes the door to them. Off, so that the user's own Mac isn't cut off before they've
  typed an email. Once on, a scratch server on the real relay doesn't connect either: take a local relay (`docs/testing.md`).

## What the relay keeps

`accounts.json` in its `/data` (0600): an email, its computers (ID, name, kind, when added and seen), each one's devices (the same). No keys of devices and no
addresses for notifications: nothing there needs them, the computer sends an address with each notification (`docs/secrets-push.md`). The email goes with its last computer, or whole at once (below).
**The list is for the record only**: who may come in is said by `devices.json` on the computer. So breaking into the relay adds nobody. Emails aren't written to the log.
The relay is given nothing of a chat to read. Servers up to 0.1.1 still send it the start of a new project's first message, for its name (`relay/names.go`, `docs/projects-list.md`); it keeps none of that.
An email holds several computers already; the app has no screen for that yet.

Limits (`relay/accounts.go`, `main.go`, `blobs.go`): letters to one address (one a minute, about four in six hours), for one computer (5), from one network (8), for all together
under 100 a day (Resend's free plan); connections by address; 600 MB of files for one computer out of the 2 GB, held from the start of an upload.

## Deleting the email (hgm-yzkt5r, Dec 31)

Apple's rule 5.1.1(v): what can be made in the app can be deleted there. Settings, Email, "Delete the email from the server", beside "Sign out", which takes off this computer only.

- `POST /v1/computer/erase` `{"mail"}`, signed by a computer that's signed in with it: the email, all its computers and their devices' names go, and the letters on their way to it, so a link from before lets nobody in. Chats, keys and tied devices aren't the relay's: they stay.
- **The email is named in the request**, the one the person confirmed: another one, or none, is 409. The same request again within 10 minutes is 200 (a lost answer); the relay remembers a hash for that, in memory.
- Not saved on the disk: 500, and nothing is gone in memory either (signing out too: it used to be forgotten in memory only, and came back with the relay's restart).
- The app asks `GET /api/account` first, fresh from the relay, for how many computers it takes. The others find out by asking: once an hour, or within a minute when an app looks at their email or devices (`accountSoon`).
- The button is there only when the relay names `erase` in `/v1/about`: until such a relay is deployed nobody sees it.
- A computer that's off can't sign: the page says to turn it on, or to sign another one in with the same email and delete it there.
- Letters' limits keep the address in memory for up to a day; without that, deleting would be a way around them. A reported problem's address is a letter of its own (`relay/reports.go`).
- `hegemon` in a terminal has only `logout`. On Android it's as on the iPhone (`AccountPage`).
- Tests: `TestErase` in the relay and in `backend/account_test.go`; `Connecting/testEmail`.

## Strangers (hgm-n8wtg8, Dec 29)

A computer's key costs nothing to make, so limits by computer alone held nobody back: four made-up keys took all the room for files. `SIGNIN_REQUIRED` stays off (the user's own Mac has no email), so `relay/guests.go`:

- **Known** is a computer that's connected, or was within two days, or has an email. Only such may upload files, send notifications, have the speech model loaded. The rest get 503 (the model: 403).
- **The network** a computer connected from counts too, unless it has an email: 800 MB of files, 240 notifications, 6 GB of the model, 6 of its 12 turns.
- **Newcomers**, for their first day, have together no more than a part: 1 GB of files, 120 notifications and one a second, 20 GB of the model. One alone notices nothing.
- All in memory: nothing is kept on the disk of a computer without an email. After a restart of the relay whoever comes in the first ten minutes counts as here before; one that slept through it is a newcomer for a day.
- A code's room is still given to a computer that isn't connected (`hegemon pair` right after installing asks before it is), but few: 5 for a network, 100 for all.
- `limits.use` keeps a bucket only when it lets through, 50,000 at most. 400 connections and requests for a network. An upload or a load of the model that stands still is ended.
- `accounts.json` isn't written at each connection: the times go with the next change, or every ten minutes.
- Left as it is: somebody with many networks who waits a day is no newcomer, and anybody with several emails has a computer for each. Then it's time for `SIGNIN_REQUIRED`.

## A computer's places (hgm-8c5zf3, Dec 29)

Anybody who knows a computer's ID can connect to it at the relay, and only the computer can tell its own devices from others. Before, each connection took one of its 32 places at once and kept it,
silent or not: somebody could take them all and keep the phone out (nothing could be read or changed). Now (`relay/door.go`), with no change in servers or apps:

- A connection that has said nothing takes no place, and the computer doesn't hear of it: its channel opens with the first message.
- The handshake goes in the open, so the relay sees the computer's `welcome`. Until then it's a stranger: 64 places apart from the devices' 32, messages of 8 KB, four at most.
- **A full house of strangers turns nobody away**: the oldest goes, of the network that holds the most (IPv6 by /48). The computer answers in moments, so a device of ours is through before its turn comes, however fast others come back. Closing silent ones after some seconds
  was the first idea and isn't enough: who connects again at once takes the freed place.
- A key that was welcomed is remembered (8 bytes of its hash, 32 for a computer, in memory with `guest`), and next time goes past the strangers. Refused by the computer, it's forgotten. A restart of the relay forgets them all; then the rule above holds.
- 25 s from connecting to the welcome (`introduction`): the app gives up after 15, with digits after 20. Shorter would cut off slow networks and gain nothing.
- The relay goes by the words `"t":"welcome"` in the clear: a handshake that's changed has to keep them, or devices would be cut off after 25 s.
- Left: somebody on the very same network as the device can use up its new connections (`doorRate`).
- Tests: `door_test.go`. Tried with the released server 0.1.1 and the app, by link and by digits, while strangers kept coming, and with 2 s of delay each way.

## The relay's memory (hgm-bht2k3, Dec 31)

The container has 128 MB, and one computer could fill it: 30 messages of 4 MB that never end, a frame each for devices that read nothing, requests whose body doesn't come. It was killed, and everybody's connection with it. Now `relay/memory.go`:

- **One count of all that others can make grow**: 32 KB for each connection and request, a message while it's read and passed on, what waits for a phone (under the network of the Mac that sends). 48 MB for all, 32 for one network (IPv6 by /48).
- **Nobody waits or is turned away over the limit; who weighs the most is cut off**, of the network that weighs the most. Weight is the bytes times how long they've been held. By the bytes alone a chat with a message of 3 MB went as soon as a dozen networks held 4 MB each (tried).
- A computer that hasn't signed yet has 4 KB. A message that has begun has a minute, the body of a small request 20 s; a file's upload and the model have times of their own, as before.
- Requests count among a network's 400 connections, too; one that's refused is closed without waiting for its body.
- **The system's buffers are the container's memory too.** What goes out is held back by `TCP_NOTSENT_LOWAT` (a small `SO_SNDBUF` made a message of 3 MB take 5 s), what comes in by a small `SO_RCVBUF` on the listening socket: 1500 requests at once with 50 KB each lie there before the relay sees them.
- Go collects harder from 64 MB on (`limitGo`). Whoever gives the container more memory raises that and `usualLimits`.
- Tests: `memory_test.go`. macOS says nothing about how much is really taken: the trial was in an Ubuntu machine, the relay under `systemd-run -p MemoryMax=128M -p MemorySwapMax=0`, `ip link set lo mtu 1500`, with 120 to 1500 attackers and an ordinary chat of 3 MB messages beside them: never killed, 115 MB at most, the chat answered within 0.2 s. With attackers in 12 networks that chat was cut off once and came back.

## The digits

`481 052 937`: the first three are the room, given out by the relay and saying which computer; the last six are the secret, and the relay never gets them. Both sides
run CPace, a password-authenticated exchange (`backend/code.go`, `ios/Hegemon/Net/PairCode.swift`), and through it goes the very link the QR code has; from there it's the ordinary pairing.
So the relay, or whoever sits on it, can only guess like anybody: 3 wrong tries end the code, 10 minutes, once. Six digits hashed or encrypted plainly would be tried through in a second:
don't simplify it to that. Go and Swift are kept together by one vector (`code_test.go`; in the app `-demoCode YES` logs the check).

- CryptoKit has no point arithmetic, only key agreement, so it's CPace over x-coordinates on P-256, with the generator found by try-and-increment.
- Several codes may be alive at once (`pairing.json`): before, a new one cancelled the last.
- With an old relay or no connection `hegemon pair` prints the QR code and the link without digits.

## Devices

- `GET/PATCH/DELETE /api/devices`, `POST /api/pairing` (a code for "Add a device"), `backend/devices.go`; `hegemon devices [rename|revoke]`; in the app Settings, Devices (`Views/Devices.swift`).
- iOS calls every phone "iPhone", so a second one becomes "iPhone 2"; names can be changed. Tied again, a device keeps its key, name and place in the list (`Net/Relay.swift`).
- A removed device loses its connection at once, also when it was removed by the command (`dropGone`). Before, what it had subscribed to went on coming.
- "Forget" in the app takes the device off the computer's list too: the request goes before the connection is dropped (it used to be cut off by that).
- A browser let in by `hegemon web` is in the list too, its ID begins with `web-`; its door and file are its own, `web.json` (`docs/web-app.md`). One elsewhere is a device of `kind` "browser".
- `identity.lock` (flock): the command and the server write the same files.
- **On the computer itself** the Mac app ties itself, without a code (`Net/ThisMac.swift`, the server's `local.sock`, which gives a link to the app alone, below). After "Forget" it doesn't, until asked (`forgotThisMac`).
  The window for Linux does the same by `hegemon pair` (`docs/linux-app.md`, The same computer).
- A `hegemon://` link opened while a computer is connected asks before switching.

## What agents can't get (hgm-jbhfj2, Dec 25)

Being tied to the computer means reading every chat and giving every agent work, from anywhere and for good. An audit found that any agent could get that: `{"cmd":"pair"}` on `local.sock` or by the mail folder gave a link,
a read-only task's agent included. `backend/keys_closed.go`; what's closed now:

- **The socket gives a link only to our Mac app** (`askedByApp`, `isApp`, platform_darwin.go): the process at the other end is the one launchd started as `application.ai.semenov.hegemon…`, and it's signed as the app by our team. Both, because by the signature alone a program could
  connect, leave the connection to its child and turn into the app by `exec`. On Linux nobody gets one: the window there asks `hegemon pair`. By mail nobody does. A refusal is in the server's log: "no link given". A scratch server (`TOWER_STATE`) gives it to anybody; `TOWER_CHECK_PEER=1` makes it strict too.
  An app under another bundle id or team gets none from the real server: change `appID`, `appTeam` with them.
- **The key files** (`keyFiles`: `identity.json`, `pairing.json`, `devices.json`, the keys of the app on this computer, a device's too, and the folders with copies of them: `backups`, `damaged`, `before-restore-*`) are closed for reading and writing in the sandboxes: Codex's, chats and tasks (`cxAccess`), and ours, for the tasks that change nothing of Claude, OpenCode and Antigravity (`guarded`). Reading mattered most:
  Codex reads the whole disk with the network open, so it could have sent `identity.json` away, and with that one passes for this computer. A new file of that kind goes into `keyFiles`.
- **`hegemon pair` in an agent's session** (`HEGEMON_CHAT` is set) refuses and says where the user gets a code. For a scratch server it works.
- **An answer by mail stays in the mail folder** (`mailbox`, by `os.Root`): the agent can write there too, and a link put under the answer's name led our write out of its sandbox, to any file of the user's. In Linux's shared /tmp the folder is taken only if it's this user's own, else another with a random name.

- **The server's git and Antigravity's own hooks** (hgm-ctg3pz, Dec 31): both ran outside of the sandbox what a command inside had written into the project. In Codex's (0.180.0) and Antigravity's (1.6.7) only the project's own `.git` is closed: a repository deeper in it can be made with any settings (tried in both).
  Where the server only looks, git doesn't read those settings (`docs/files.md`, The server); what Antigravity would run by itself is put aside before each message (`docs/antigravity.md`, Antigravity).

What's **not** closed, and can't be by such means:

- **Merging in the repositories of a project around them** (`repos/`, `docs/workshop.md`): there the server's git switches and merges with the repository's own hooks and filters, which may be needed. Codex or Antigravity in that project's chat can write into their `.git`.

- **Claude and OpenCode in chats and in tasks that change files have no sandbox.** They run as the user: they can read the keys, add a device to `devices.json`, unset `HEGEMON_CHAT`. What stands there is the check of each command (Claude's auto mode, our gate, whose prompt names this), a model's judgement. The same for a command of Codex's or Antigravity's that the reviewer lets out of the sandbox.
- An agent in a sandbox can have another do something: `hegemon task add` and `handoff` are open to it, on purpose, and the user sees them.
- A sandboxed task's command that runs while the user makes a code: on Linux Codex's sandbox covers `pairing.json` as it was when the command began. `identity.json` stays covered, it isn't written anew.
- **Docker goes round every sandbox** (tried Dec 26, on a file of our own): with `docker run -v <folder>:/m` a closed file was read and a closed folder written, from Codex's sandbox, from its "changes no files" and from ours, with no approval. Antigravity's has no sockets, so not from there.
  Left open on purpose, it's needed for work (the user, Dec 26). What could be done: Docker Desktop's own list of folders it may share (Settings, Resources, File sharing) without `~/Library`; or Docker only by approval.
- An approved command of Codex's stays in its sandbox, the keys closed, unless it's run by `hegemon outside` (`docs/codex.md`): then it's outside.
- Claude's sandbox for everything was not taken: a sandbox can't start inside another, so xcodebuild, swift build and browsers would fail.

## Links and errors that anybody can write (hgm-jbhfj2, Dec 25)

- `PairLink` (`Net/Macs.swift`) takes `wss://<server>` with nothing after it and an ID of 32 hex digits; `ws://` only to this very device, in a debug build. The camera's code and the digits go as before, with no more questions.
- A link that was opened asks when it goes through a server that isn't Lunokod's own, at the first launch too, and names that server. The first launch through our own server doesn't ask: that's the phone's camera on the QR code.
- **A computer this device knows, with another key or server** (`differs`): always asked about, by whatever way it came, also for one this device was taken off (`LinkOpened.ask`; `AppStore.pair` itself asks, so no way around it is left by chance). An ID is made from the computer's keys, so another key under the same ID is nearly always somebody else's computer.
- **After the handshake only a sealed word counts.** Errors before closing were plain JSON, which the relay could write as well: "not paired" took the device off for the user. Now the computer says why sealed first, then plainly for older apps; the app takes the plain one for a lost connection
  and connects again (`RelayConnection.deliver`). If the device was really taken off, the handshake says so. That answer is still plain, there are no keys yet: a hostile relay can show "no longer connected" there, but it can cut the connection anyway, nothing is deleted, and a new code brings it back.
- `FromOutside` (UI) checks all of it, `docs/testing.md`.

## When there's no connection (hgm-pzmmwz, Dec 24)

- `Trouble` (`Model/Trouble.swift`) names the reason and what to do; `OfflineNote` shows it under the list's badge and in the settings, by the computer's name.
  No internet here, Lunokod's server unreachable (`RelayConnection.plain` sorts iOS's errors into those), the computer offline, not answering, or this device taken off its list.
- For the first 7 s of trying (`AppStore.patience`) it's only "Connecting": a server going over to a new version or a change of network passes by itself. After that the reason stays
  until there's a connection; before, the badge jumped between "Offline" and "Connecting" with every try. Back from the background the 7 s start anew. "Taken off" shows at once.
- A device taken off gets "Connect again" (`connectAgain`): `PairView` as a panel, about a new code only, over the list; nothing is forgotten until the new code works.
- A `hegemon://` link's question and error are UIKit alerts (`LinkOpened`): the root view's own alert doesn't come up over an open panel. For the computer this device
  was taken off it connects without asking, if the key and the server are the same.
- Texts of `RelayError` say "the computer": they don't know which (a link may be another one's).

## Directly, past the relay (hgm-5ux259, Dec 31)

In the same network the iPhone, the iPad and another Mac talk to the computer themselves; elsewhere through the relay as before. The user: "the connection over the local network can be made now, and go past the relay when one works directly… just tied the app on the computer and on the phone by
a QR code at home, and that's it". What it's for later (free at home, the relay paid): `docs/friends-plan.md`.

- **The same protocol**: the server (`backend/direct.go`) makes the relay's device side itself, one WebSocket for one device (`macMux.bare`: no channel numbers), with the same handshake, keys and list of devices. So nothing above it knows which way it is. The app: `Net/Direct.swift`, `RelayConnection.open`.
- **Where it listens**: 127.0.0.1 and each private IPv4 address (10, 172.16–31, 192.168) of a real network, looked at every 3 s, on port 47433 (another if that's taken, kept in `direct.json`; a scratch server takes any). Never on 0.0.0.0, a VPN, a containers' or virtual machines' network; nowhere if the computer has an address of the internet's, or is a rented
  server (`inCloud`, platform_linux.go: there a private address may be a public one from outside). Who comes from a public address gets 404. A home Linux with a firewall needs 47433/tcp opened, or it stays with the relay.
- **It isn't announced in the network**, on purpose: a Bonjour service tells everybody in a café that Lunokod is here, and **macOS wouldn't let a launchd agent announce anything without the user's permission, while taking connections needs none** (Apple's TN3179, "Local network operations"; that's also why programs under the server got "No route to host",
  hgm-c2xuph: *going* to the local network needs it, only root, launchd's daemons and what's run from Terminal are free of that). Instead devices are told the addresses and the computer's own name there, `<name>.local`, for which macOS (Avahi on Linux) answers by itself: `direct` in `GET /api/version` and `at` in the code's link. So a changed address is found by the name, or told through the relay.
- **A stranger hears nothing**: the first message has to have `to`, a hash of the computer's ID with this connection's key (the ID itself isn't said aloud, the relay finds a computer by it). Without it the connection just ends. 32 such at once, 8 from one address, 10 s.
- **Which way** (`RelayConnection.open`): both are tried, the direct one ahead by 1.2 s where it worked the last time, 0.4 s otherwise, 0 where it has failed in this network. The first that's open wins, and the direct one is open only after the proof (next). Of several addresses one handshake at a time (a code is good for one).
  "Not on the list" said directly counts only if the relay leads nowhere either: in somebody else's network anybody could say it.
- **The welcome proves nothing** (hgm-9sumnz, Dec 31): it comes in the open, so in somebody else's network anybody at the remembered address, or answering to `<name>.local`, could say it and then answer only pings: "connected", every request timing out, and the relay never tried. So the app at once asks `GET /api/version` (`id` 0), and the direct way counts, in `open`, `tryDirect` and `pair`, only when a sealed answer opens (`RelayConnection.proven`, 3 s). Else it's a failure of the direct way, and the relay goes on.
  Tying: a stranger hasn't used the code up, so the relay is tried with it; if the computer says there that it's used, it was the computer and only its answer was lost, and a plain `hello` finds the device on the list (`tie`). The relay's way asks for no proof: whoever holds the relay can cut the connection anyway.
- **The server doesn't believe a hello either**: one that was overheard can be said again word for word. Till the first message that opens, the connection stays a guest: its place among the 32, 64 KB for a message (8 for the hello), 20 s (apps from before this could be silent for ten while going over). "Last seen" is written then too, by the relay's way as well.
- **Home again** (`tryDirect`: another network, the permission, else once a minute): the direct connection is opened beside the relay's and taken in a moment when no request waits for its answer; then the store subscribes anew from the last event it has. **Out of the house** the socket is closed when the network has gone (`viabilityUpdateHandler`), and it's a connection that broke:
  what was asked is asked again by its `key`, which the server knows whichever way it comes.
- **Files** go by `http://<address>/v1/blobs/…` of the server itself, encrypted as for the relay, by a word given for one file; on the disk in `passing/`, half an hour at most. A file that broke off is tried once more, by the way there is then.
- **On the computer itself** the Mac app always goes by 127.0.0.1 (`Direct.isHere`), without the relay, the internet or a permission.

**The permission.** iOS and macOS ask once, at the first try. The user: first some words of ours, "that we need access, allow it so that you can work directly", not the system's question out of nowhere. So until Continue (`directAsked`) nothing is sent into the network: at the first launch it's a page after the code (`PairView.tells`), for who's connected already a card over the list (`LocalNetworkCard`), once, only with a computer that can.
There's no "Later": the system's question has a no. Refused: all goes through the relay, and Settings, Connection say how to allow it. Whether it was refused is known only by trying (`unsatisfiedReason == .localNetworkDenied`), also for a moment while the question is on the screen. The simulator never asks.

**Without the relay**, or without the internet, at home everything works: tying by the QR code, chats, tasks, files, pictures, sites, dictation. Not: notifications (they go through it to Apple, by requests of their own, whichever way the chat goes: `push.go`), tying by digits (the relay says whose they are; the QR code or its link works), the email, the page behind the QR code's https link, loading the speech model, updates of the server. And of course the agents need the internet themselves.

**What stays with the relay by itself**: guest networks where devices don't see each other, a VPN that takes the local network too, a phone that's the hotspot, IPv6 only. Nothing is said about it but the way in the settings.

Tests: `direct_test.go`; `DirectTests` (the app's logic: a stranger at the address); `DirectWay` (UI) with `tools/two-ways.sh` (`docs/testing.md`).

## Several computers (hgm-g6wtpm, begun Dec 24)

The user wants their Mac and a Linux server in one app. Of three drafts (`tools/computers-drafts`) they picked the computer's name on the main screen as a button that opens a menu under it, and asked for
**a plain button: no arrows, and no pink dot** for the other computers. So who waits where is said in the menu only, and by notifications.

- The button (`ConnectionBadge`) is there with two computers or more; with one it's the line it was. The menu is `Views/ComputersMenu.swift`: each with its state (waiting for you, new answers, working, connected, offline) and "Add a computer", which is also in the settings, where one computer's owner finds it.
  A panel drawn over the list, not a system menu: those can't show a state that changes. Its place comes by `onGeometryChange`: preferences don't get out of a `List`'s rows reliably.
- Forgetting is in the settings, for the computer on the screen: go over to the other to forget that one (works while it's offline too, but then it keeps the device on its list). The settings close first, then it's forgotten: at once, they were drawn anew for a moment.
- `Computers` (`Model/Computers.swift`) has an `AppStore` for each computer, with a connection of its own. One is `current`; `show(id)` goes over, `forget(id)` takes one away and goes on to the first of the rest,
  `paired` adds one and goes to it. A store each, and not one that's emptied: what's on its way to one computer (a message, an upload) ends there, and the list is there at once on the way back.
- **The others are asked** `GET /api/version`, once as the app opens and every 5 s while the menu is open, over a connection that's subscribed to nothing (`stepAside` ends what it had). It says how many wait, are unread, work (`backend/attention.go`); `AppStore.attention`,
  nil if that computer doesn't answer, its numbers nil from an older server. For a dot on the main screen, should it come back, they'd be asked every half a minute (as it was for a day; `git log -S askAgainAfter`), not sent their whole lists.
- With the first of those an app also gives the computer its address for notifications, if that changed: else they'd stop from the one that's not on the screen.
- A notification goes by `mac` in its `userInfo` (`Push.from`, `RootView.arrive`). From a computer this device isn't tied to any more a tap only opens the app.
- What's open is kept by computer (`RootView.paths`); on the phone the last one goes back to its list. The views get `.id(<computer>)`, so nothing of the last one's stays in them.
- Drafts' keys begin with the computer's ID (`Composer.draftKey`); those from before went to the one on the screen.
- `ThisMac.id`: on the Mac, forgetting another computer doesn't stop this Mac from tying itself.
- The Mac app: seen in a copy with another bundle id, tied by itself to "this Mac" and by a link to a second one (`-demoComputers YES` opens the menu for `-shot`). Clicks there weren't tried, nor real notifications from two computers (the tests' are `simctl push`).

## Taking a device off

By somebody else (the list in an app, `hegemon devices revoke`) it also ends all the codes that wait (`revokeDevice`, hgm-9sumnz): the device may have got one in the last ten minutes and would be back with it. A code just shown for another device has to be made anew. A device that leaves by itself (`/api/unpair`) ends none.

## Traps met

- A TextField's placeholder with an email in a literal turns into a blue link (it's a LocalizedStringKey, so Markdown): `String("you@example.com")`.
- On the iPad the number pad is a bubble, and the first tap outside only closes it, on Connect too: `.numbersAndPunctuation` there.
- Grouping digits while they're being deleted puts the space back, and Delete seems dead: grouped only when digits are added.
- `ProcessInfo.hostName` on the Mac asks the network and froze the window for ~35 s: `gethostname` instead.

## A trial through the real relay

`hegemon login delivered@resend.dev` with a scratch `TOWER_STATE`: Resend's test address, and `GET /emails/<id>` with the master key gives the letter and its link back. Done on Dec 24: delivered, let in,
the link refused the second time; then `hegemon logout`, which takes the trial computer off the relay.

## Not checked yet

How the letter lands in an ordinary mailbox (inbox or spam; there's no DMARC record); the QR code by a real camera since the change; the "Add a device" panel in the Mac app (seen on the iPhone and the iPad).
