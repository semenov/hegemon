# A bad network

hgm-zr24p8, Dec 31. What must hold on any network: a message is never lost and never there twice, an answer is read to its end, the app connects by itself as soon as it can, and the screen says what's going on. How it's tried: The stand, below.

## What was wrong, and what is there now

- **A message stopped at "Not sent"** whenever there was no way for longer than two tries (some 30 s): a lift, a hotel's sign-in page, the Mac asleep, the relay's restart. Now it waits, says "No connection. It will go by itself", and goes (`Outbox.goOn`):
  - Only what failed for the connection (`RelayConnection.isConnectionError`); what the computer refused is "Not sent" at once. The same `client_id`, so never twice; one after another, in the order they were written.
  - For **10 minutes** from when it was written (`Outbox.fresh`), also after a new start of the app. Then "Not sent" with the button, as before: hours later the words may be out of date (the reason nothing went by itself till now).
  - Not with a secret after a new start (it isn't on the disk), nor the first message of a project: that goes back into its box.
- **Pictures and long chats never came through a slow network.** One frame of a few hundred KB takes the whole way for 10 to 60 s; pings can't pass it, so the app, the server or the relay (15 s) gave up a connection that was fine, and it all began anew, for ever.
  Now long messages go in parts (`backend/parts.go`; `docs/protocol.md`, Parts):
  - `URLSessionWebSocketTask` says "sent" at once and its byte counters stay 0: how far a message is can't be seen from the app. So the computer tells of each part (`got`), and four are on the way at most.
  - `alive()`: a ping that isn't answered in time while something came meanwhile isn't death. A request's time begins when its last part has gone, and doesn't end while parts come.
  - On the server `turn` keeps the order of messages, `mu` that of frames: `got` goes between the parts, or a phone's picture would wait for a long chat on its way down.
- **A file** (they go by HTTP, not over the socket) hung for 5 minutes on a dead connection: now 20 s without a byte, once more, and then it waits as any message.
- **Connecting**: a try that hung took 15 s, the pause after it up to 8. A socket opened in a lift comes to life late (TCP repeats ever more rarely), a new one at once: so another every 4 s beside it, pauses of 3 s at most, and none when the network changes (`AppStore.networkChanged`).
- **The computer gone behind a relay that answers pings**: the screen said "connected" for 40 s. Now 8 s without an answer, 6 more for its word (`doubts`), then a new connection, and the relay says how it is.
- **The server** noticed a dead connection after 25 + 15 s and tried anew after up to 30. Now a ping every 10 s, answered within 10; pauses of 5 s at most; and at once when its addresses change or it has slept (`stir`, told by `watchDirect` every 3 s:
  more time has passed on the wall than on the clock that stands still in sleep).
- The relay wasn't changed: its limits (4 MB a frame, 30 s a write, a ping answered in 15 s) hold for parts.
- Android has the same since hgm-pjvdrb: Android, below.

## Measured: how soon the iPhone is back (hgm-5e4zft, Jan 1)

The user's own phone, its `probe.log` of 40 hours (copied off, docs/testing.md), by `tools/returns.py <probe.log>`. Seconds from iOS opening the app to a connection:

| | times | half | 9 of 10 | worst |
|---|---|---|---|---|
| back on the screen, all | 258 | 0.36 | 0.64 | 1.43 |
| away 1 to 10 minutes | 86 | 0.39 | 1.09 | 1.43 |
| away over an hour, a night too | 5 | 0.25 | 0.33 | 0.33 |
| lost while open: nearly always the server's restart | 15 | 1.53 | 4.73 | 9.76 |

- **The server's restart, with the app open**: the server listened again within a second, the phone came back after 1.5 s, three times after 4.7 to 9.8.
  `NWConnection` doesn't fail when it's refused, it goes to `.waiting` and doesn't try again by itself.
  So the relay waited out its 1.2 s, and if it said "offline" (the server wasn't back there yet), all waited 4 s for the hanging direct try.
  Now a refusal is a failure (`RelayConnection.Refused`), the relay goes at once, and the direct way is tried again every 0.2 s for 2 s beside it.
- **Most of a return was iOS's opening animation**, 0.2 to 0.9 s: the connection began when the app was `.active`. Now at `.inactive`, on the way from the background (`RootView.early`).
- **A dead connection that doesn't say so** was pinged for 4 s (up to 10) on coming back or in another network. Now 1.5 s, or as long as connecting took if that was longer (`RelayConnection.back`). In those 40 hours it never happened: iOS told of each dead one itself.
- **The app's log says it itself now**: "back after 345 s: on in 0.31 s, tries 1, chats open 1, direct" (also "started", "connection again", "asked anew"), "network: Wi-Fi, cellular", and the day ("day: 2027-01-01").
  "On" is when the list and the open chats are asked for and answered; what's new in them comes right behind that answer.
- Not in that log, so not known: returns over cellular (nearly all were at home), and anything before Dec 31, 02:27.
- The relay wasn't the reason for any of them.
- **On the stand, before and after**: the server's restart at home 0.4 to 4.5 s, now 0.2; the server away for 6 s: 3.6, now 0.3; back with a dead connection, a message there in 4.1 s, now 1.6.
- **A file after the computer's own network died** (found on the stand): the server asked for it over a connection kept from before, dead without a word, and held the chat for up to 5 minutes, later messages too.
  Now files have a connection each (`blobClient`, `TestFileAfterNetworkDied`).

## Android

hgm-pjvdrb, Dec 31: the same behavior and numbers (`RelayConnection.kt`, `Outbox.kt`, `Store.kt`). What differs:

- **A chat's messages go strictly one after another** (`Outbox.line`): the next one starts once the computer has the one before. On the iPhone those written while there's a connection go at once, and a short one can pass a picture.
- **The app out of sight**: Android's own job (`ShareJob`, made for "Share") wakes us once there's a network, 20 s later at the earliest, and tries each message once. So one may go without the app being opened; ten minutes still hold.
- There's no ping: the check is `GET /api/version`, answered by the computer itself, some 2 KB. So a silent answer in the middle of work is checked after 8 s, not 4.
- A waiting message whose agent's consent was taken back meanwhile is "Not sent" with the reason.
- `waits` isn't on the disk: at the start whatever has no `error` waits, if it's all there. The ten minutes go by the clock on the wall (`World.now`), and `Store`'s look every 2 s ends them: `delay` stands still in the phone's sleep.
- A file's upload gets 30 s without an answer, not 20: OkHttp counts from when the socket's buffer swallowed the end.

- **Back soon, as the iPhone** (hgm-txrszh, Jan 1): who refuses at the computer's address is tried again every 0.2 s for 2 s beside the relay (`Net.directly`, `again`), and a connection on coming back to the app gets 1.5 s to show that it lives, not 4 (`RelayConnection.back`).
  The rest wasn't needed: OkHttp says a refusal at once, and Android's `onStart` comes before its opening animation. The window for Linux has the same code.

To try it: `ConnectionTest`, `WritingTest`; on the emulator `tools/android-bad-net.py <dir with relayd and lunokod> [port] [case ...]`, with the stand below.

## The stand

`tools/bad-net.sh [testLift testHotel …]`: the app's own connection, store and outbox (`BadNetTests`, Mac Catalyst, no simulator) against a relay and a server of its own with a pretend Claude, over a network spoiled on purpose. A table comes out, a line a case: seconds from when the network could again.
All of them in some 4 minutes, seven at once. `BAD_NET_BIN=<folder with relayd and lunokod>` takes others than this folder's, an older server say. Neither the real relay and server nor the Mac's network settings are touched.

`tools/bad-net.py <folder> <port>` alone is the stand, by GET orders (its head has them all): the ways phone–relay, server–relay and phone–server each by itself `hole` (accepted, nothing passes), `dead` (what's open is dead and doesn't say so), `cut`, `refuse`, `hotel`, with delay, rate and loss; the server stopped, restarted, asleep; the relay off.
In the simulator: UI test `BadNet`.

- After a `hole` held connections go on late, by half of how long it was: so TCP does it.
- A slow way needs small socket buffers, or megabytes are swallowed at once and nothing is slow.
- Files reach the relay's door too: phone and server are told apart by what they ask for (`whose`).
