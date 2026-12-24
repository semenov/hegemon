# The computer's email, tying a device, the list of devices (hgm-m6v72z, Dec 24)

The scenario and what the user chose are in `docs/friends-plan.md`. In short: only the computer signs in, by a letter; a phone, an iPad or
the Mac app is tied by a QR code or digits, and is never asked for an email. The user: "a simple version for now, we'll improve it later".

## Signing the computer in

- `hegemon login [email]`, `hegemon install` in a terminal, or Settings, Email in the app (`AccountSheet`). The computer asks the relay
  (`POST /v1/computer/signin`, signed with the computer's own key: `hegemon-computer-v1`, `relay/push.go` `signedBody`), the relay sends a letter.
- The link is `/signin#<token>`: after the `#`, so it's in no log. The page names the computer, shows four digits, the same as the computer does, and
  lets it in by a **button**: mail programs open links by themselves, and that alone must not sign anybody in. 15 minutes, once.
- The digits are there because anyone can type somebody else's email: whoever gets a letter they didn't ask for has nothing to compare them with.
- The computer hears of it by asking every 2 s while it waits (`watchDevices`, `backend/account.go`); it remembers the email in `account.json`.
- **Unsigned computers still work**: `SIGNIN_REQUIRED=1` in the relay's environment closes the door to them. Off, so that the user's own Mac isn't cut off before they've
  typed an email. Once on, a scratch server on the real relay doesn't connect either: take a local relay (`docs/testing.md`).

## What the relay keeps

`accounts.json` in its `/data` (0600): an email, its computers (ID, name, kind, when added and seen), each one's devices (the same). No keys of devices and no
addresses for notifications: nothing there needs them, the computer sends an address with each notification (`docs/secrets-push.md`). The email goes with its last computer.
**The list is for the record only**: who may come in is said by `devices.json` on the computer. So breaking into the relay adds nobody. Emails aren't written to the log.
The relay is given one thing of a chat to read, and keeps none of it: the start of a new project's first message, for its name (`relay/names.go`, `docs/projects-list.md`).
An email holds several computers already; the app has no screen for that yet.

Limits (`relay/accounts.go`, `main.go`, `blobs.go`): letters to one address (one a minute, about four in six hours), for one computer (5), from one network (8), for all together
under 100 a day (Resend's free plan); connections by address; 600 MB of files for one computer out of the 2 GB, held from the start of an upload.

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
- `identity.lock` (flock): the command and the server write the same files.
- **On the computer itself** the Mac app ties itself, without a code (`Net/ThisMac.swift`, the server's `local.sock`, open to this user only). After "Forget" it doesn't, until asked (`forgotThisMac`).
- A `hegemon://` link opened while a computer is connected asks before switching.

## When there's no connection (hgm-pzmmwz, Dec 24)

- `Trouble` (`Model/Trouble.swift`) names the reason and what to do; `OfflineNote` shows it under the list's badge and in the settings, by the computer's name.
  No internet here, Hegemon's server unreachable (`RelayConnection.plain` sorts iOS's errors into those), the computer offline, not answering, or this device taken off its list.
- For the first 7 s of trying (`AppStore.patience`) it's only "Connecting": a server going over to a new version or a change of network passes by itself. After that the reason stays
  until there's a connection; before, the badge jumped between "Offline" and "Connecting" with every try. Back from the background the 7 s start anew. "Taken off" shows at once.
- A device taken off gets "Connect again" (`connectAgain`): `PairView` as a panel, about a new code only, over the list; nothing is forgotten until the new code works.
- A `hegemon://` link's question and error are UIKit alerts (`LinkOpened`): the root view's own alert doesn't come up over an open panel. For the computer this device
  was taken off it connects without asking.
- Texts of `RelayError` say "the computer": they don't know which (a link may be another one's).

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
