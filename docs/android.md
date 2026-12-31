# The app for Android: what's missing, and the plan (hgm-erc4x9, Dec 31)

The user, Dec 31: "I think we do have to make a version for Android now. We need to look at what we lack and prepare everything for it, so that it isn't a crutch, and then begin with the version for Android.
Maybe some cases will come up there that I don't understand now, because I sit on a relatively fresh iPhone."

Steps 1, the ground (hgm-y4v6ee), and 2, the connection (hgm-n6j78w), are there (Dec 31): `android/`, below in "What there is" and "The connection". This file says what was decided, what was tried, and the steps, each to be a task. Three kinds of statements are kept apart: **Tried**: by the probe (`tools/android-probe`), on emulators.
**Read**: in a source of Dec 2026, linked. **Assumed**: neither. No real Android phone was at hand.

## In short

- A native app, Kotlin and Jetpack Compose, in `android/`, written from `docs/protocol.md`. The iPhone's app stays as it is.
- Android 10 and newer: 94% of the phones in use. Everything in our encryption works on Android 8 already.
- Notifications go through Google, free, encrypted as now. The user has to make a Firebase project.
- Dictation in the first version is on the computer (`hgm-xdr5m9`); on the phone itself, on those that manage it, since Dec 31 too (hgm-c9wg8p).
- Friends get a file (APK) from our own server at first. **From 2027 Google wants to know who made any app, also one installed from a file**: a free account covers 50 devices.
- What can't be cured by us: phones with no Google services get no notifications, and some makers' power savers hold them back.

## What there is

The first page (tying a computer), the main screen with projects and topics, the settings with devices, computers and the email (below, "The main screen and the settings"). A chat to read and to write in, the first message of a project, a new one, a topic and the general chat ("Reading a chat", "Writing in a chat"), with pictures, files, secrets and the model, and "Share" in other apps (`docs/android-attach.md`). The tasks and the inbox ("Tasks and the inbox"). A project's files, what a task changed, sites: `docs/android-files.md`. Usage, limits, the tasks' pace, the history's charts: `docs/android-usage.md`.

```sh
tools/android.sh test            # the words of both apps, then the plain tests: 15 s, the first time ever some minutes
tools/android.sh run             # builds, starts this copy's emulator (Android 16), installs, opens; `run 29`: on Android 10
tools/android.sh shot x.png      # a picture of its screen; `adb ...` and `gradle ...` go through the script too
tools/android.sh stop            # when done; `build release`: the small, fast build
```

- **Only through `tools/android.sh`**: it sets Java, the SDK and Gradle's cache (`~/Library/Caches/hegemon-gradle`, 1 GB, one for all the copies, not `~/.gradle`), and waits for room by itself, so no `hegemon heavy` around it.
- **Kotlin isn't built in parts** (`kotlin.incremental=false`): once a class stayed without the field Compose's compiler adds (`NoSuchFieldError: No field $stable` at the start), and it went into the build cache, where a clean build found it again. Such an error now: `tools/android.sh gradle :app:compileDebugKotlin --rerun`.
- **The emulator** is this copy's own: `hegemon-<copy>-<29|36>` in `~/.hegemon/android/avd` (not `~/.android/avd`, where other projects' are), port 5600 + 2 × copy, 2 GB inside, no window, one at a time: asked for the other version, it stops the first.
  It goes by itself after five minutes in which nobody called the script for it, within a minute when something waits for memory, and three at most are on together with the simulators (`docs/testing.md`, What tests leave behind): build first, then call `emulator` or `run` anew before each piece of work; the installed app stays. Those of copies that are gone, or free for 3 hours (`docs/task-copies.md`), are deleted.
- **The code**: `android/app/src/main/kotlin`, one package `ai.semenov.hegemon` without folders for it, `model/` and `views/` as in `ios/`. A text's look only by `ui(size)` and `code(size)`, colors by `Theme`, as in `Theme.swift`; a color changed there is changed here too.
  Every screen stands in `Look { }`, which gives Material's own parts (sheets, menus) our colors.
- **Words**: `tr`, `trc`, `many`, `ServerText` as in Swift (`docs/language.md`). `tools/words.py -v` also lists what only Android says and warns if the iPhone has the same Russian under another English: take the iPhone's.
- **Shared files** (the fonts, `backend/russian.json`) are copied by the build, task `Shared` in `app/build.gradle.kts`; a font is `R.font.exo2_semibold`.
- **The icon** is `tools/Icon.swift` drawn anew as layers (`res/drawable/icon_*.xml`), with one in a single color for Android's themed icons.
- **Signed with the Mac's debug key** (`~/.android/debug.keystore`), all but what people get (`docs/android-release.md`): an app installed so has to be removed once before ours with the real key.

## The connection

`net/` knows how to talk to a computer and nothing of what about; `model/Store.kt` is one computer's state, `model/Computers.kt` all of them, with tying. The views only read these. All of it lives in `HegemonApp`, not in a screen, so turning the phone changes nothing.

- **Showing a chat** (step 3): implement `ChatFeed` and give it to `Store.open(id, feed)`, `close` when it goes. `take` gets each `snap` and `evs` as JSON, in order, on the main thread: read it elsewhere. After a break the store subscribes again from `feed.after` by itself; if something doesn't fit, set `after` to 0 and call `again`.
- **Asking for something** (steps 4, 5): `store.call("POST", path, body)` gives the body or throws `RelayError` or `ServerError`; `shown` is the text of either for the person. What's done twice is taken care of (`key`, `client_id`). A message that has to outlive the app's end needs its `client_id` on the disk before it's sent: `Outbox`, below.
- **A new field of the list**: into `ChatRow`, `TaskRow` or `Project` (`model/Lists.kt`), with a default unless a row makes no sense without it. The rest of the list (`inbox`, `limits`…) is in `ListState.rest` as it came. A row that can't be read is left out, but keeps its place for the changes.
- **What the app can** is told by `AppVersion.can`: each step adds its names (`docs/protocol.md`, Versions). A server without `worked_out` gets "Update the computer" over the list.
- **A subscription belongs to one connection** (`on`, the number `connect()` gives) and is never sent again over another: else, broken in the middle of subscribing, the app has a chat but a list that stands still. The iPhone had that gap: hgm-eyszqm.
- **OkHttp can't send a ping when asked to.** A connection quiet for 12 s is checked with `GET /api/version`, and any message at all within 4 s counts (longer where connecting took longer).
- **A bad network** (parts, another try beside one that hangs, the silent computer, what waits and goes by itself): `docs/bad-network.md`, Android. On the emulator: `tools/android-bad-net.py`.
- **The clock** for "quiet" and "away" is `elapsedRealtime`, which goes on in the phone's sleep; `nanoTime` and coroutines' `delay` don't. Android also freezes a process in the background, so the minute after which the socket is closed may never end there: coming back after longer than that, the old connection is thrown away unasked.
- **Another network** (`registerDefaultNetworkCallback`): the old socket goes and a new one is made at once, some 50 ms; the callback also comes for the network there was at the start, which is passed over.
- **Kept** in `noBackupFilesDir`: `computers.json`, `keys/<computer>` (encrypted by the Keystore's key), `lists/<computer>.json` (the list, the projects, the server's word of itself), 2 s after a change. A key that can't be opened ever again is as if the device had been taken off: "Connect again".
- **Tying** keeps the key before the computer hears of it, and never deletes it if tying fails: tied later, it's the same device there. If only the answer was lost, a `hello` tells whether it worked.
- **The direct way** past the relay: Directly, below. `tools/android-connection.py` tries the relay's way alone (`--ez byRelay true`).
- **The camera**: CameraX and ZXing, `views/Scanner.kt`. The reader is tried on drawn frames with noise (`QRTest`), not by a real camera yet.
- **Tests**: `ConnectionTest.kt` has a pretend computer behind the socket and a clock of its own, so minutes pass in no time; a dispatcher that isn't given by the test (`Dispatchers.IO` written out somewhere) makes them fail at random. On the emulator: `tools/android-connection.py <dir>` (its first lines say what it wants), with a relay and two servers of its own, two or three minutes.
  The emulator reaches the Mac's port by `adb reverse`, so `ws://127.0.0.1` is let through in a debug build only (`src/debug`). `--ez checkList true` at the start has the app compare the list made of changes with the whole one (only while no chat is at work: in the middle of an answer the whole has what's still to come as a change), and hold the connection off the screen for 10 s, not a minute; `adb logcat -s hegemon` has the connection's log.

## Directly

Step 10's direct way (hgm-gj444v, Dec 31): at home past the relay, as `docs/devices.md` (Directly) has it for the iPhone. `net/Direct.kt` (addresses, `Net.directly`), `RelayConnection` (`both`, `tryDirect`, `nearChanged`), `model/LocalNetwork.kt`, `views/NearViews.kt`. What's the same isn't told again: which way, the head starts, home again once a minute.
The proof that it's the computer (`docs/devices.md`, The welcome proves nothing) is the iPhone's too: `Handshake.prove`, when connecting, going over and tying.
Otherwise than there:

- **Who's in the network at home** is asked of Android apart from the way out (`registerNetworkCallback`, Wi-Fi or cable; `LocalNetwork`), and the socket is bound to it (`OkNet.Within`): Android goes over to mobile when the Wi-Fi has no internet, and home still works. A direct connection stays when only the way out changes (`networkChanged`).
  A VPN that takes everything and lets nobody past forbids the binding: then the socket goes as the VPN has it, mostly nowhere, and it's the relay.
- **`<name>.local`** is found by Android itself from 12 on; on 10 and 11 only the addresses count, and a changed one is learned over the relay.
- **Without TLS**: the manifest lets http through (`res/xml/network.xml`), since an address at home can't be named there. In its place `OkNet` has two clients: the relay's takes TLS only (but for a scratch relay in a debug build), the direct one goes to private addresses only. A new use of http or a WebView has to see to that itself.
- **Kept**: `ways/<computer>.json`, where it is and whether that worked the last time.
- **No question of the system today.** Made for Android 16 (`targetSdk` 36) the app needs no leave, on 17 neither ([Google](https://developer.android.com/privacy-and-security/local-network-permission): given by itself until an app is made for 37). So nobody sees our explanation yet; asking about what needs no answer would be a step for nothing.
  **Going to 37**: put `ACCESS_LOCAL_NETWORK` into the manifest (not before: named there it may no longer be given by itself, **assumed**), the rest is there: the page after the code, the card over the list, what the settings say after a no, all by `LocalNetwork.wants`. Look then whether "Nearby devices" is still what the system calls it.
- **Files** (step 4's): `url` leads to the computer by http then. Use `OkNet`'s direct client for it, bound to the network, never the relay's, which refuses http.
- **In the settings** "Connection" says which way it is.
- **Tests**: `DirectTest` (a pretend computer at home, an impostor, a lost answer). On the emulator `tools/android-direct.py <dir>`, some two minutes: tied and working without the relay, Wi-Fi off and on, and the question itself: `--ez asksNear true` has a debug build ask for `NEARBY_WIFI_DEVICES`, the permission by which Android 16 can try this out.

## Reading a chat

Step 3 (hgm-5523uj, Dec 31). It knows no connection: `model/Chat.kt` takes messages as JSON, the views ask for things through `LocalTaps` and `LocalPictures`.

**What it wants from whoever shows it** (`OpenChat` and `ChatPage` are that for a real chat, `DemoActivity` for a recorded one):
- `ChatPush.read(message)` off the main thread, then `ChatModel.apply(push)` on it; false means something doesn't fit, and the chat has to be asked for whole. `ChatModel.seen` is true while the chat is on the screen: what comes otherwise is there at once, not letter by letter.
- `ChatLines(chat, room = ...)` draws it; `room` is what lies over its edges: the bar above, the composer and the keyboard below.
- `Taps`: a link, a task, a chat, a quick reply, a question put aside, an answer to a question or a permission, an important notice (its place in the inbox), the earlier part (it gets `placing`, which puts the part in and keeps the view where it was).
- `Pictures`: `of(item, n)` and `file(item, src)` give bytes or throw `PictureTrouble` with words for the person. Unpacking, sizes and what's kept is done here.

**To look at it** without a computer: `DemoActivity`, only in the builds `debug` and `measure`:

```sh
tools/android.sh gradle :app:assembleMeasure     # the small, fast build with the demo in it: frames are measured in this one, a debug build is several times slower
tools/android.sh adb install -r android/app/build/outputs/apk/measure/app-measure.apk
tools/android.sh adb shell cmd package compile -m speed -f ai.semenov.hegemon   # else the first run is measured with the code not compiled yet
tools/android.sh adb shell am start -n ai.semenov.hegemon/.DemoActivity --es show grow --es language ru
```

`show`: `chat` (`protocol/chat.json`; with `--ez events true` then `events.json`), `more` (kinds of messages that one lacks: `src/demo/assets/more.json`), `words` (all the markup), `grow` (400 old messages and an answer that grows, `--ei parts 4` its length; the main thread's work for each frame: `adb logcat -s DEMO`).

**How it's made**
- **Rows** (`model/Feed.kt`): each block of an answer is a row of the list by itself, so an answer of twenty screens costs no more than what's seen of it. Only the last block is read and drawn again.
- **An answer coming in** (`ItemBox.reveal`, `Pace`): by time, some 60 times a second. If frames come late the fading edge goes first, then letters come at every second frame, then every fourth. With the system's animations off there's no fade and no gliding.
- **Going along with the end** (`End` in `views/ChatLines.kt`): a critically damped spring of 0.7 s, as the iPhone's. It stops when the person scrolls and goes on when they come back within 100 dp of the end; the button does the same. What nobody waited for (`unasked`) doesn't pull the chat.
- **A long press** on a message: Copy, Select text. A list with selection over all of it loses the selected when it scrolls away, so the text opens in a sheet of its own.

**Measured** (Dec 31, `measure`, precompiled, Android 16's emulator), the main thread's work for a frame while an answer grows to 5,042 letters, two runs, some 2,100 frames: median 0.9 ms, ninety-nine of a hundred under 4.0, the worst 7.3, none over 16.7. It doesn't grow with the length.
On a very busy Mac (load 110 to 200) the same gives single late frames, up to 335 ms, more so if a screenshot is taken meanwhile: measure without one, twice, and look at `uptime`.
The first run after an install, not compiled yet: median 1.4 to 3.2, 34 frames over 16.7, most of them at the start: that's what a baseline profile is for (not made yet). Whether it's even to the eye can't be told here (the emulator's own frames took 20 to 39 ms): the user's phone, step 8.

**What broke, and would again**
- No `continue` or `return` out of a lambda of an inline composable (`Row { }`, `Column { }`): it compiles, and crashes with "Start/end imbalance". An `if` instead.
- Keys of a list's own rows begin with a space (`" end"`): an item with the ID `end` was a second row with that key, which crashes.
- `scrollBy` of ours while a finger scrolls is cancelled at once; asked again in a loop without a wait it hangs the app. `End` waits for `!isScrollInProgress`, and a frame after each cancellation.
- `IDN.toASCII` throws on rare Cyrillic letters without `ALLOW_UNASSIGNED`.
- At a font of 200% on 320 dp: buttons side by side break words in the middle, a row pushes its last icon out. Buttons go into `Grid`, which puts them under each other; a text beside an icon has a `weight(1f, false)`.
- A manifest given to a source set by `srcFile` replaces its own: the debug one has the demo's line in itself.

**Checked** on Android 16 and 10, both languages, turned in the middle of an answer, 200% on 320 dp. **Not yet**: TalkBack, a picture from the web, a real phone.

Search, quotes, taking a message back, a chat that goes on after a limit, signing an agent in: `docs/android-chat.md`.

**Not there yet**: how a background command's output grows, and its sheet; "Discuss separately" in the long press; saving a picture from the viewer; the names of OpenCode's models. A short chat is pushed up by a card nobody waited for.

## Writing in a chat

Step 4, its first part (hgm-caftcf, Dec 31): the composer, sending, the queue, Stop, ready answers, questions, permissions, drafts. What the iPhone decided about messages that aren't sent and answers that aren't confirmed holds here too (`docs/chat-ui.md`, Not sent; `Confirmed.swift`).

- **`OpenChat`** (`model/OpenChat.kt`) is a chat that's open: what comes goes into its `ChatModel`, what the person does goes to the computer. `store.chat(id)` gives it, the page calls `enter` and `leave`; it stays for 30 s after the page has gone, so turning the phone or a page over it asks for nothing anew. What a person can do in a chat is a function there: a model, an attachment, "Discuss separately" come beside `send` and `answer`.
- **`Beginning`** is a chat before its first message (`BeginPage`). The words stay in the field until the chat is made. Its `client_id` is kept with the draft, and the same words go under the same one: a chat whose making was heard only by the computer isn't made twice. Changed words get another.
- **`Outbox`** (`model/Outbox.kt`): what was written and the computer hasn't said it has. On the disk (`outbox/<client_id>.json`) before it's sent; gone when the computer took it or its `u-<client_id>` is in the chat. What failed for want of a connection, or was on its way when the app was ended, goes by itself for ten minutes, in order and with the same `client_id` (`docs/bad-network.md`, Android); then, or after the computer's no, "Not sent" and "Send again". The project's row in the list says it wasn't sent.
- **`Drafts`, `Field`**: a draft is written at every change, not when the app is left, which Android may not let it know of. While one is being written only the latest waits. `Field` holds Compose's `TextFieldState` outside the screen; its draft is deleted only when the message is safe on the disk.
- **`Composer`**: Return is a new line, the button sends. The field's text is never changed under the keyboard: Android's keyboards hold the last word open, and changing it doubles letters (so no coloring by changing the text either: an `OutputTransformation`). At most 30% of the window high. After sending, the keyboard goes, to make room for the answer.
- **An answer to a question or a permission** isn't shown as done until the computer has said so (`ChatModel.answering`): "Sending the answer…", then what its item says, or why it wasn't sent, with the buttons again. What's chosen and typed in the card outlives its leaving the screen (`rememberSaveable`).
- **To try it**: `WritingTest.kt` (the logic, with the pretend computer of `ConnectionTest`), and on the emulator `tools/android-writing.py <dir>`, with `tools/claude-mock.py` for the agent: it can ask now, `{"ask": "AskUserQuestion", "input": …}`. `ExitPlanMode` stands for a permission: any other tool goes to the gate's judge, which is a real model. What both checks share is in `tools/android_check.py`.

**What broke, and would again**
- `ChatModel.seen` and the connection's `front` aren't one thing: read is what's on the screen of an app that's in front.
- `tools/claude-mock.py` told by `TestSend` is another device to the app: the chat isn't pulled to it, the button at the end leads there.
- A server that lost the relay waits up to half a minute between two tries: a check gives it 90 s.

**Checked** on Android 16: all of it, turned, 200% on a narrow phone, the app ended with a draft, with a message that wasn't sent and in the middle of sending; on Android 10 a project's first message with the keyboard. **Not yet**: a real phone, other makers' keyboards (the emulator has Google's), TalkBack.

**Not there yet**: the list of slash commands; task numbers in violet in the field; the chat's panel and the ring of the limits; stopping what runs in the background; time in the background to finish sending: the app has the ten seconds or more that Android gives a process left a moment ago, and what didn't make it goes later by itself.

## Tasks and the inbox

The rest of step 5 (hgm-cdxwxf, Dec 31). The words, the order of a page's parts and what each state says are the iPhone's (`TaskList.swift`, `TaskPage.swift`, `TaskSession.swift`, `Comments.swift`,
`AllTasks.swift`, `InboxView.swift`, `EntryPage.swift`; why so: `docs/inbox.md`, `docs/task-screens.md`).

- **Where it lies**: `model/Tasks.kt` (`Todo`, one type for a chat, the list, the history), `TaskWords.kt` (what a page says and offers, the lists' sections as `TaskLine`, `moved`), `Queue.kt`,
  `Comments.kt` (`Remark.rows`), `Inbox.kt`, `TaskActions.kt` (what's asked of the computer); `views/TasksPage.kt` (all tasks, a project's, the finished, the activity), `TaskPage.kt`, `TaskMenu.kt`,
  `CommentRows.kt`, `InboxPage.kt`. The logic has no Compose in it: `TasksTest`.
- **Pages, not panels over a list**: a task (`Route.Task`), its chat (`Route.Session`, the task's `room`, only to read), a question (`Route.Waiting`), a project's tasks and questions. `Pages.go` never
  puts a page over itself: one comes round to the same task by its number, its question, its chat, and then what lay over it goes. So back always leads out.
- **`Pager`, `Fetched`** (`store.fetched`): lists that come by pages belong to the store, since a page under another loses all it only remembers. `fresh()` takes the first page anew and keeps what was
  read further down.
- **Inside `act { }` the store is `this`**: a `problem` of one's own there is written to the store's, which opens a dialog. Name it (`this@Pager.problem`).
- **A comment** is a `Saying`: the words and what's attached (a secret never on the disk) stay in the field and on the disk until the computer has them, and go under the same `client_id` until then. A decision (a ready answer, Allow) closes the page
  and takes the entry off the lists at once (`store.closedHere`; use `store.inbox` and `store.waiting`, not those of `store.list`); it's back, with the reason, if the computer didn't take it. A tap in
  the first 0.6 s after buttons came doesn't count (`settled`).
- **Otherwise than on the iPhone**: order is changed in the menu of a long press (first, up, down), not by dragging; switches show at once what was asked, for a second and a half, then what the
  computer says.
- **To try it**: `tools/android-tasks.py <dir>` on the emulator, three and a half minutes, 53 checks, with the data of `tools/stage-inbox.py`;
  `attached` after the port: only attachments in comments, two and a half minutes.
  All passed on Android 16 (Dec 31), looked at with the largest font and on its side too. Not tried: a real phone, TalkBack, Android 10.
  With the keyboard open the first back only puts it away, the second leaves the page: a script has to press twice.

**Not there yet**: the talk of a task from before rooms.

## The main screen and the settings

hgm-xm7pns, Dec 31. The look and the words are the iPhone's (`ListViews.swift`, `Topics.swift`, `SettingsSheet.swift`, `Devices.swift`, `ProjectSheet.swift`), what a finger does is Android's.

- **A new page**: its `Route` is in `views/Pages.kt`, all of them; `Root` (`views/Root.kt`) says which screen a route is: put yours in the `when` there and it opens from everywhere it should. Navigation 3 (`NavDisplay`) shows them, with the system's own gesture back.
  What's open is kept for each computer apart and outlives Android's ending the app (`Pages.remembered`), so a route holds IDs only, never what was read.
  A page is kept by `NavDisplay` as it was first given while what's open stays the same: what it's made of has to be read from a state (`now` in `Root`). Else, tied again, the main screen went on showing the old store with "no longer connected".
- **Parts to build from** (`views/Parts.kt`): `Page` (a title, back, a column), `Section` with `Between`, `Panel` (from below; `leave { }` closes it and then does it), `Choice` (a line of its menu), `Ask`, `Said`, `Rename`, `IconPress` (48 dp), `Bounded` (a bar on top grows with the system's font only by 1.3), `minute()`, `Every(ms)`: both stand still off the screen.
- **Decided**: settings, devices and the email are pages, not panels: back leads out of each. A long press on a row in place of the iPhone's swipes, which on Android belong to going back. The computers' menu over the list only with two or more; one more is added, and one forgotten, in the settings.
- **"Delete the email from the server"** (hgm-8mt7dj): as on the iPhone (`docs/devices.md`, Deleting the email). `tools/android-email.py <dir>` tries it against a relay of its own, with two computers.
- **An action** is a function on `Store` in `model/Actions.kt`: `act { call(...) }` shows what went wrong by itself (`store.problem`). Nothing is changed in the list by the app itself: the change comes from the computer half a second later.
- **The logic is without Compose** and tested so (`HomeTest`): `model/Home.kt` (order, search, "few projects"), `model/Agents.kt` (the card of limits). The usage page takes its windows and colors from there.
- **Not taken over from the iPhone**: the bars of finished tasks on the tasks' card; the app beginning in the only project's chat (`FewProjects.start`): not begun; "When it's done" in the settings: with the notifications (step 6).

## Which technology

Native, Kotlin with Compose. What was weighed:

| | For | Against, here |
|---|---|---|
| **Kotlin + Compose** | the system's own: back gesture, notifications, sharing, keyboards, large fonts; closest to our SwiftUI, so a screen is carried over piece by piece | a second app to keep |
| Kotlin Multiplatform, the logic shared | [Compose for iOS is stable since May 2025](https://blog.jetbrains.com/kotlin/2025/05/compose-multiplatform-1-8-0-released-compose-multiplatform-for-ios-is-stable-and-production-ready/) | sharing pays only if the iPhone's app is rewritten onto it, which is ruled out. The Android code can become the shared part later, if ever |
| Flutter, React Native | one app for both | would replace a finished iPhone app; as a second app beside it, all the cost and none of the gain, with another text engine under our most delicate part, the growing answer |

What two apps would do differently is taken off them by the server instead: whose message it is, how a task stands, quick replies (`hgm-3z9ay6`).

**Versions** (Dec 31): Kotlin 2.5.0, Android Gradle plugin 9.5.3 (it has Kotlin inside, only the Compose plugin is added), Gradle 9.9.4, JDK 21, Compose BOM 2026.12.00, `compileSdk` 37.2 (the libraries ask for more than 36), `targetSdk` 36.
Few libraries: OkHttp (WebSocket), kotlinx.serialization, Bouncy Castle, Firebase Messaging, a code scanner. No library for dependency injection, none for pictures: ours come encrypted by our own way.

**Least version: Android 10 (API 29).** By [Google's own figures of October 2026](https://www.heise.de/en/news/Android-version-distribution-in-October-2026-Android-16-leads-11504842.html): 8.0 and newer 99.1%, 9 97.1%, **10 94.0%**, 11 88.3%, 12 77.8%, 13 68.2%, 14 56.4%, 15 41.1%, 16 26.4%, 17 1.0%.
[Statcounter's](https://apilevels.com/) are a little higher (10: 96.6%). For Russia no figures could be read. Below 10 come old rules for storage, no system gesture for back and no system dark theme: a second way of doing things for 3 to 5 in a hundred. If a friend turns up with an Android 9, lowering it to 28 is small.

**`targetSdk` 36, not 37, to begin with.** Google Play takes [36 and up](https://support.google.com/googleplay/android-developer/answer/11926878?hl=en) now. With 37 an app has to ask for [`ACCESS_LOCAL_NETWORK`](https://developer.android.com/privacy-and-security/local-network-permission) before it touches the home network;
with 36 it needs nothing. That is the question iOS asks too, so `hgm-5ux259`'s explanation before it is to be carried over when we go to 37 (Play will want that in August 2027, **assumed** from its yearly rhythm).

## What the probes showed

`tools/android-probe`: a throwaway app, on emulators of Android 8.0 and 16. The Mac was very busy (load 60 to 170), so times are rough; how things compare is what counts.

**The encryption fits. Tried.** From a file of numbers our server's own code wrote, on both versions, to the byte: the keys of the handshake, a message with `deflate` (`Inflater(true)`), a message the other way, a notification's box, the nine digits (CPace: share, proof, key).
- Bouncy Castle (`bcprov-jdk18on` 1.87, the light classes, no provider) does X25519, HKDF and the points of P-256 on every version. Android's own X25519 is there [from 13 only](https://developer.android.com/reference/javax/crypto/KeyAgreement).
- ChaCha20-Poly1305: Android's own [from 9](https://developer.android.com/reference/javax/crypto/Cipher), so always for us, by the name `ChaCha20/Poly1305/NoPadding`. The same bytes, and some 5 times faster (700 to 1,000 MB/s against 170 at best, on Android 16's emulator): that matters with files of 200 MB. It takes no nonce twice for one key on the same cipher object, which we never do.
- A handshake took 17 to 27 ms, 160 ms on a slowed emulator. So `docs/protocol-review.md`, 13, was right, and nothing in the protocol changes. The vectors for all apps are in `protocol/crypto.json`; `Crypto.kt` of the probe can be taken over nearly as it is.

**A growing answer. Tried.** 400 old messages, and one growing to 5,800 letters at 300 a second. The main thread's work for a frame:

| Length so far | the answer as one text | a text for each paragraph |
|---|---|---|
| 1,900 | 1.4 ms | 1.4 ms |
| 3,900 | 1.7 ms | 1.2 ms |
| 5,800 | 2.4 ms | 1.2 ms |

As one text the cost grows with the answer; by paragraphs it doesn't. A weak phone's core is some 8 to 15 times slower than this Mac's (**assumed**): 10 to 18 ms by paragraphs, 20 to 35 in one, where a frame at 60 Hz has 16.7. Hence the rules:
1. An answer is a list of blocks, each parsed and laid out once; only the last one changes.
2. The text grows at each frame if the phone manages it, at every second or fourth one if frames come late, and the fading edge goes first. Measured by itself while it runs, no setting.
3. Memory was 30 to 38 MB for such a chat: no trouble. But a phone may give an app as little as 48 MB of heap (Android 8's emulator did; 192 on Android 16's): pictures are loaded at the size they're shown, and few are kept.

**GigaAM runs. Tried** without sound: made-up numbers in, only time and memory looked at. `ai-babai/gigaam-v4-onnx`, `rnnt-streaming-640ms`, ONNX Runtime for Android 1.32.0, processor only. Below, Dictation.

**Emulator, slowed.** Below, Building and checking.

## What goes in, in which order

**First version that one can live with** (steps 1 to 8):
- Tying by QR code, link, digits; several computers; the state of the connection; "Update the app", "Update the computer".
- The list: projects, topics, what waits; a project's chat with all kinds of messages, tools folded, code, tables, pictures; writing, sending again, stopping, quick replies, questions and permissions, model and effort.
- Tasks: the list, a task's card and page, adding, starting, cancelling, comments. The inbox.
- Notifications, with a tap that leads to the right place. Attaching pictures and files, sharing into Hegemon from other apps, secrets.
- Dictation through the computer.
- The settings, with the language. The last list and drafts kept for a start without a connection.

**Then**: a project's files and what a task changed; sites; usage and charts of what was done (all of these: done Dec 31, hgm-mbdpae); search in the history; tablets and foldables with two and three columns; dictation on the phone; installing an agent and signing it in from the phone.

**Never here**: what's the Mac app's (This Mac, the server's log and restart, the first launch on this computer). An Android begins at "connect to a computer".

**The same**: the words, colors, fonts (Exo 2, JetBrains Mono), the beacon, ◆ for tasks, mint, violet and pink with the same meanings.

**Otherwise than on the iPhone, as Android has it**:

| | On Android |
|---|---|
| Back | the system's gesture and button work everywhere: a sheet, the picture, the page, the chat, in this order, with [the system's own preview of it](https://developer.android.com/about/versions/16/behavior-changes-16) (on by default for `targetSdk` 36). No swipe of ours from the left edge |
| Long press on a message | a menu at the bottom, text selected with the system's handles |
| Notifications | channels, which the person can silence one by one: Questions (loud), Done, Quiet. An answer right in the notification for quick replies: later |
| Permissions | notifications are [off until allowed from Android 13](https://developer.android.com/develop/ui/views/notifications/notification-permission): asked after the first message is sent, with a line on why. The microphone at the first dictation |
| Sharing | Hegemon stands in the system's sheet for text, pictures and files; it asks which chat. The iPhone app doesn't have that |
| Pictures and files | the system's picker, which needs no permission |
| Edges | the app draws under the system's bars ([no way out of it](https://developer.android.com/about/versions/16/behavior-changes-16) with 36); the composer moves with the keyboard by `WindowInsets.ime` |
| Links `https://<relay>/pair#…` | open the app by themselves if the relay serves `/.well-known/assetlinks.json` with the signing key's print; without it the page's button, `hegemon://`, does |

**One source for the words.** `tr("Tasks", "Задачи")` exists in Kotlin too, both languages side by side as in Swift; no generated files, no `strings.xml` but for what the system shows itself (the channels' names, the app's). `tools/words.py` (to be written, step 1) takes the pairs out of both apps,
with what varies turned into `*`, and fails when the same English has another Russian on the other side. `backend/russian.json` and the fonts aren't copied into git: Gradle takes them from `backend/` and `ios/Hegemon/Fonts`.

## What one doesn't see from a fresh iPhone

| Case | What we do | How it's checked |
|---|---|---|
| **Weak and old phones**: slow processor, 3 to 4 GB of memory | blocks and fewer steps, above; nothing heavy on the main thread (decrypting, unpacking, JSON, Markdown); a chat in memory only while it's open | the slowed emulator, `tools/android-probe` as the measure; the user's phone; frame times in a log, as `docs/testing.md` has them |
| **Android ends the app in the background**, often after minutes, and starts it again on the same page as if nothing had been | where one was, the draft and the unsent are on disk at once, not on leaving; the start shows the last known list, then connects | `adb shell am kill`, with "Don't keep activities" on; also in the middle of a sending |
| **The phone turned, folded, the font or theme changed**: Android builds the screen anew | what's on the screen lives outside it (`ViewModel`); the answer goes on growing | UI test that turns the emulator in mid-answer; a foldable's emulator |
| **All sizes**: from 320 dp wide to a tablet; Android 16 ignores a fixed orientation on large screens | one column under 600 dp, two from there, tasks as the third from 1,000; phones both ways up | `adb shell wm size`/`wm density`: 320×640, 412×915, 673×841, 1280×800 |
| **Large system font**, up to 200% | all text in `sp`, no fixed heights, rows break into two lines; the header alone grows to 130% at most | `adb shell settings put system font_scale 2.0`, pictures of each screen, both languages |
| **No Google services** (Huawei since 2019, some Chinese phones, systems without Google) | all works but notifications; the settings and the first question about them say so plainly. The QR scanner is ours, not Google's. A connection held open by a service in the background: only when somebody has such a phone | Android 8's image without Google (`default`), which is here already |
| **Makers that end apps in the background**: [Huawei, Xiaomi, OnePlus, Samsung first](https://dontkillmyapp.com/) | Google's messages of high priority wake the app nonetheless, unless it was stopped by force. The app sees that notes came late (their time against the clock) and only then shows what to switch on this maker's phone. Not beforehand | only on real phones; the user's, whatever it is |
| **Stopped by force** in the settings | [nothing comes until it's opened](https://firebase.blog/posts/2024/07/understand-fcm-delivery-rates/), nobody can change that | `adb shell am force-stop`, then open: all that was missed is there |
| **The network changes** (Wi-Fi to mobile) all the time | `ConnectivityManager` says so: a new connection at once instead of waiting for the old to die; requests with `key` and `client_id` are sent again (`docs/protocol.md`) | `adb shell svc wifi disable` in mid-answer and mid-sending; the emulator's `-netdelay`, `-netspeed` |
| **In the background the process lives on** and would go on receiving | the socket is closed a minute after leaving the screen; an answer that's being dictated or a file being sent finishes first | the server's log: the device is gone |
| **Keyboards**: Gboard, Samsung, SwiftKey, Yandex | no work on the text while it's composed (Android's keyboards hold the last word open, and changing it doubles letters); Return is a new line, the button sends; a picture pasted from the keyboard is an attachment | Gboard on the emulator; the user's own keyboard on their phone |
| **QR by the camera**: cheap cameras, no autofocus | CameraX with ZXing (no Google services); beside it always the digits and the link | the emulator's camera shown a picture (`-camera-back virtualscene`); the user's phone |
| **The clock is wrong** | nothing in the encryption depends on it; times come from the server | the emulator's clock put off by a day |
| **The key is lost** when an app is moved to a new phone by Google's backup | the backup is off for keys (`dataExtractionRules`): a new phone is tied anew. The private key lies encrypted by one from the Keystore (an X25519 key can't be made in it below 13) | `adb shell bmgr backupnow`, restore |
| **16 KB memory pages** (new phones) | only matters for ONNX Runtime, the one thing not in Kotlin; [Play demands it](https://developer.android.com/guide/practices/page-sizes) | Android 16's image here has such pages; the probe ran on it. `zipalign -c -P 16` in the build |

## Notifications

Through Firebase Cloud Messaging. **Free**, [and no card is needed](https://firebase.google.com/pricing); Google Analytics isn't needed either and stays out.

What `docs/protocol-review.md`, 4, assumed, against Google's documents:
- **4 KB**: [true](https://firebase.google.com/docs/cloud-messaging/customize-messages/set-message-type), 4,096 bytes for a data message. Our box is 3.5 KB of base64 at most, the computer's ID 32: it fits.
- **A data message of high priority, opened by the app itself**: true. But [who gets such messages and shows nothing is demoted to normal ones](https://firebase.google.com/docs/cloud-messaging/android-message-priority), judged by the last 7 days, for each phone. Today the server sends also about the chat that is on the screen, and the iPhone's app hides it (`Push.swift`, `willPresent`). For Android that has to change: the app tells what's on its screen, and the server sends nothing about that to it (step 6).
  And the app logs when `priority` came lower than `originalPriority`. There are some seconds for it: decrypt and show, no network.
- **Replacing by a tag the app gives**: right, and more needed than thought. Google's own `collapse_key` keeps [four at once for a phone](https://firebase.google.com/docs/cloud-messaging/customize-messages/collapsible-message-types), and lets through only [20, then one in 3 minutes](https://firebase.google.com/docs/cloud-messaging/throttling-and-quotas). So `collapse` goes inside `data`, and Google's isn't used.
  Then at most 100 wait for a phone that's off; past that `onDeletedMessages` comes, and the app says "There are new messages".
- **Stopped by force, no delivery**: true.

**New, not known then: a second version is coming.** Google's [`android_v2`](https://firebase.google.com/docs/cloud-messaging/send/v2-api) has `remote_notification` with `mutable_content`: Google's part wakes ours, which has 20 s to decrypt and give the text back; if it doesn't, a general text is shown. That is exactly Apple's way, and surer than a data message.
It's a preview with a client library for trying only, and may change. The old way is called deprecated in places, but Google promises it [for years after the new one is final](https://firebase.google.com/docs/cloud-messaging/troubleshooting). So: the old way now, what's sent made in one function on the relay and what's shown in one on the phone, and go over when it's final.

**How it is** (step 6, hgm-5g9cdg). The Firebase project is `hegemon-82852`, the user's, free. Tried through the real Google too (Dec 31, the emulator with Android 16): each came within some 3 s, also with the app ended, the phone asleep and in Doze.

- **The relay** (`relay/google.go`): `GOOGLE_PUSH_KEY`, the service account's JSON in base64; without it `google_push` isn't in its `can`, and the app says nothing of notifications. An RS256 word signed with the key is changed for a token that's good for an hour. What Google gets is made in `message`, what the phone shows in `Notes.show`: the two places to change for `android_v2`.
  `UNREGISTERED`, another project's address (`SENDER_ID_MISMATCH`) and one that's none (`message.token` among the wrong fields) are 410, so the computer forgets the address; any other error is tried again. A quiet note goes with normal priority and may wait while the phone sleeps.
- **The app's half of the project**: `android/app/google-services.json`, which Firebase gives for the app; no secret, it goes into git. Four names are taken out of it by our own build script, without Google's plugin, and Firebase is started by `Notes.start`. Without the file everything builds, and `card` and the address stay silent.
- **`model/Notes.kt`**: Firebase's service, opening the box, the channels (Questions, When it's done, Quiet), showing, taking away, the address. It needs the disk and the keys only, no connection: Android starts the process for it, and nothing connects. `done` in the box tells an answer from a question; a note without it is a question.
- **The address** is told on each connection, an empty one if notifications are forbidden here: messages that come and aren't shown would cost us Google's high priority. Firebase makes an address only when it's asked, after the yes.
- **What's on the screen**: a page sets `store.page = Place(chat = …)` (or `task`, `entry`; an empty one for the list), in one place, where the pages are chosen. The store tells the server (`POST /api/screen`, `backend/looking.go`), takes it back as the app leaves the screen, and the notes about that page go from the shade.
- **A tap** goes over to the note's computer and sets `computers.arrived`; `Root` opens its page over the main screen (`Place.route`, `Pages.lead`). The other way round `Route.place` says what the page on top shows, and the computer sends nothing about that: a new page about a chat, a task or an entry of the inbox gets its line in both.
- **Each note has a group of its own** (`setGroup(tag)`): Android 16 puts two without one under a heading of its own, a tap on which only opens the app, and the computer's name isn't seen.
- **"Came late"** (`Late`): how long each took against the quickest of the last ten, so a wrong clock changes nothing; more than five minutes, twice within a week and an hour apart. A phone that was off doesn't count; one without a network does, which nobody can tell apart afterwards, so the text says "if the phone was online". The advice goes by the maker.
- **No Google services**: said once over the list, not beforehand. Android 8's image without Google is too old for the app now; the card wasn't seen on a screen.
- **Trying it**: `tools/android-push.py <dir>`, some two minutes. `tools/fake-google.py` takes the relay's message and sends the app the very broadcast Google's services send (`com.google.android.c2dm.intent.RECEIVE`, which only root may, so on an emulator with `su`), so Firebase's own code receives it, also when the app was ended. A debug build takes an address by `--es pushAddress`.
  With the real Google, some of the same checks: `hegemon secret run FIREBASE_KEY -- tools/android-push.py <dir>`; the key goes to the script's own relay only.
  What neither shows: sleep over hours, a maker's power saver. For the phone: `hegemon push-test`.

## Dictation

On the computer, and on the phone itself, both there since Dec 31: `docs/android-dictation.md`.

## On a real phone

The user's Tecno POVA 4 Pro (Android 12, HiOS, 8 GB), Dec 31 (hgm-uxjnrk); how to connect: `docs/mine.md`. It has a PIN: once its screen is off, nothing more can be tapped, so what needs the screen goes first.

- **Two apps.** The signed one is the user's, tied to the real computer: only installed over, never cleared. Everything tried goes into a build of its own beside it: `tools/android.sh gradle :app:assembleDebug -Ptrial` is `ai.semenov.hegemon.trial`, with data of its own.
- **`tools/android-phone.py <dir>`** with `ANDROID_PHONE=<serial>` and `ANDROID_ADB_SERVER_PORT=5039`, some two and a half minutes: a chat, the model's loading with the app away and ended, a dictation from a file, memory. With `ANDROID_PHONE` set the scripts touch only the trial build and none of the system's settings (`tools/android_check.py`).
- **A note to one device**: `hegemon push-test --to "<its name>" [text]`; `TOWER_PUSH_CHAT=<chat>` for where a tap leads. Without `--to` it goes to all of them, the user's iPhone too.
- **A release build's log**: `adb shell setprop log.tag.hegemon DEBUG`, then the app started anew; gone with the phone's restart, or by an empty value.
- `run-as <app> kill` can't see the app's process there, and `am kill` leaves one alone that has a job at work: `am crash`.
- **Notes** came in under a second: with the app away, ended by the system, and swiped out of the recent ones (HiOS doesn't end it by that). A tap on one opened its chat from an app that wasn't running.
- **Asleep**: the screen off for 80 minutes, not charging, adb gone too, the last 17 of them in Doze's deep idle: notes with a sound took 0.7 to 0.9 s, HiOS held none back. Quiet ones wait for Android's next window, up to nine minutes: as meant (normal priority). Not tried: a night.
- HiOS has its own switch for apps that start by themselves, Phone Master, Auto-start Management; the advice under "came late" names it.

## Building and checking

**On this Mac already** (`~/Library/Android/sdk`, 17 GB, another project uses it too: add to it, change and remove nothing): platforms 36, 37.0, 37.2; build tools 36; NDK 29; emulator 37.3.10; images of Android 8.0 without Google, 12 and 16 with it. JDK 21 and Gradle 9 from Homebrew. Another project's emulator is `allo31`: not ours.
The image of Android 10, the least we take, was added on Dec 31 by hand: `sdkmanager` (a new program under the old name) stopped in the middle of unpacking and called it a success. `adb`, `emulator` and Java aren't in PATH: `tools/android.sh`. Android Studio isn't needed.

- **Build**: `tools/android.sh build`. Gradle's daemon is off, or it keeps 1.5 GB after each build.
- **An emulator**: `tools/android.sh emulator`. Memory it really took on this Mac: Android 8 with 2 GB inside, **3.4 GB**; Android 16 with 4 GB inside, **7.7 GB**. So 2 GB inside by default (Android 16 with our app then took 3.3 GB); 16 with 4 only for the model. One at a time: this Mac was short of memory all through the probe, and a build waited up to 20 minutes.
- **A weak phone**: `taskpolicy -b -p <pid of qemu-system-aarch64>` puts the emulator onto the Mac's slow cores: 6 to 10 times slower in the probe's encryption, more when the Mac is busy. It shows what freezes, times out or comes in the wrong order. **Frames can't be judged there**: the probe ran without a window with the picture drawn by the processor too (`-gpu swiftshader_indirect`), some 3 frames a second. The script takes `-gpu host`, which works; frames weren't measured with it.
  For those count the main thread's work, as the probe does, and the real phone. Limits on the processor inside the emulator aren't possible (its kernel lacks them). Little memory: `-memory 1536`.
- **Tests**: plain ones on the JVM, in seconds, for the protocol (the vectors and recorded messages of `hgm-3z9ay6`), Markdown, the lists' changes; Compose's own UI tests on the emulator against a scratch server with the `stage-*.py`, as in `docs/testing.md`. GitHub: a build and the plain tests only.
- **Baseline profile**: the code's hot paths compiled ahead, [about 30% faster from the first start](https://developer.android.com/topic/performance/baselineprofiles/overview). With an APK that isn't from Play it may take effect only after a night: another reason for Play later.

**What's checked where.** On the emulator: everything that has a command above, Android 10 and 16, both languages. **Only on the user's phone**: smoothness of a long answer and of scrolling; the keyboard they use; the camera and the QR code; notifications with the phone locked for an hour, and overnight; Wi-Fi to mobile; the microphone; how fast the model is; battery over a day.

**Connecting the user's phone**, once, when step 2 is done (not before):

1. On the phone: Settings → About phone → tap "Build number" seven times (on a Xiaomi, "MIUI version" or "OS version").
2. Settings → System → Developer options → switch on "USB debugging". On a Xiaomi also "Install via USB".
3. Connect it to the Mac by a cable that carries data, and choose "File transfer" if the phone asks.
4. On the phone: "Allow USB debugging?" → tick "Always allow from this computer" → Allow.

From Android 11 on it works without the cable afterwards ("Wireless debugging", in the same place). The agent then sees it by `adb devices`, reads model, version and memory itself, and writes them into `docs/mine.md`; the phone is held by `hegemon use android-phone`. Installing this way [isn't touched by Google's new rules](https://developer.android.com/developer-verification/guides/faq).

## Giving it to friends

**What changes in 2027.** Google wants every app on a phone with its services to come from a developer it knows, also one installed from a file. Since Sept 30 for the shops in Brazil, Indonesia, Singapore and Thailand; [everywhere from January 2027, over several months](https://developer.android.com/blog/posts/android-developer-verification-2027), in the end for all ways of installing. No list of countries or dates is out; whether Russia is among them isn't said.
An app from an unknown one then needs [a long way round](https://developer.android.com/developer-verification/guides/faq): developer mode, a restart, a day of waiting. Not to be asked of friends.

| | Costs | Needs from the user | For friends |
|---|---|---|---|
| **A file, no account** | nothing | nothing | works today; stops being simple some time in 2027 |
| **A file, with Google's [limited account](https://developer.android.com/developer-verification/guides/limited-distribution)** | nothing | a Google account with two-step sign-in, a payments profile with legal name and address; no ID | up to 50 devices, each let in by a link or QR code |
| **Google Play, internal test** | [$25 once](https://support.google.com/googleplay/android-developer/answer/6112435?hl=en) | ID, a card that isn't prepaid, an Android phone to confirm | [up to 100 by e-mail, at once](https://support.google.com/googleplay/android-developer/answer/9845334?hl=en), updates by themselves |
| **Google Play, for all** | the same $25 | first [12 testers for 14 days on end](https://support.google.com/googleplay/android-developer/answer/14151465?hl=en) (personal accounts), a privacy page, Google's review | found in the shop |

**Proposed**: the file with the limited account for the first friends; Play's internal test once there are more than a few or updating by hand annoys; the open shop only with the public release. The $25 is asked about then, by itself. In Russia [paying in Play doesn't work](https://support.google.com/googleplay/android-developer/answer/11950272?hl=en), free apps do:
if the relay is ever paid for (`docs/friends-plan.md`), not through Play there. Whether an account can be opened from Russia isn't stated anywhere that was read.

- **The name** is `ai.semenov.hegemon`, as on the iPhone. It can never change.
- **How it's built, signed, updated and given out**: `docs/android-release.md`.
- **The signing key**: one, made by us once (Dec 31) (`keytool`, RSA 4096), for the file and for Play alike: [Play takes a key of ours](https://support.google.com/googleplay/android-developer/answer/9842756?hl=en), so nobody has to delete the app to go over from the file to Play. **Lost, no installed app can ever be updated.** It lies with the other keys (`docs/mine.md`), never in git, with a second copy off this Mac: that copy the user has to put away.
- **Updates of the file**: the relay's `/dl` has it as it has the servers (`docs/release.md`), with SHA-256; the app learns of a newer one from the versions by app (`appsOut` in the relay, `docs/versions.md`), loads it and hands it to the system, which asks once whether Hegemon may install apps and each time whether to. Android itself refuses one signed by another key. In the build for Play this is left out: Play forbids it (**assumed**, from memory).
- A release is public: only with the user's yes, as with the server.

## Steps

Each is a task or two, ends with something that works, and is checked on the emulator. "After" says what has to be there.

| | Step | What works at its end | After |
|---|---|---|---|
| 0 | The protocol: `hgm-8yyjwe`, then `hgm-3z9ay6` | versions by app and error codes (done Dec 31: the app says `client:"android"`, its `api` begins at 1, and `can` names only what it has: `docs/versions.md`); ready fields, vectors and recorded messages | done Dec 31: `role`, `stage`, `fold`, `engine`; `protocol/` |
| 1 | **The ground**: `android/`, `tools/android.sh`, colors, fonts, `tr`, `tools/words.py`, an emulator for each copy, the plain tests, the icon | an empty app in our look, in two languages, built by one command | |
| 2 | **Connection**: keys, tying (QR, link, digits), handshake, requests, subscriptions with changes, network and background, several computers, what's kept on disk | done Dec 31: tied to a scratch server; the list of projects comes and stays right through breaks | 1, 0 |
| 3 | **The chat, reading**: all kinds of messages, Markdown by blocks, code, tables, pictures, the growing answer, following the end | an answer grows evenly on a weak phone; recorded chats look as on the iPhone. Done Dec 31 (hgm-5523uj): Reading a chat, above; a weak phone itself wasn't at hand | 1; the recorded messages of 0 |
| 4 | **The chat, writing**: composer, sending again, stopping, quick replies, questions, permissions (done Dec 31, hgm-caftcf: Writing in a chat, above), model, attachments, secrets, sharing into the app (done Dec 31, hgm-v8ecsu: `docs/android-attach.md`) | a whole day's work with one project | 2, 3 |
| 5 | **Lists**: projects, topics, tasks with their card and page, the inbox, comments, settings, devices | everything of the first version but notifications and voice. Projects, topics, settings, devices: done Dec 31 (hgm-xm7pns); a new project and topic: with step 4; the tasks, the inbox, comments: done Dec 31 (hgm-cdxwxf) | 2; the card's Markdown from 3 |
| 6 | **Notifications**: the relay and the app, channels, taps, "came late" | a note comes to a locked phone, encrypted | 2; **Firebase from the user** |
| 7 | **Dictation through the computer** | the microphone in the composer. Done Dec 31 (hgm-3wp42z): `docs/android-dictation.md`; a real microphone wasn't at hand | 4, `hgm-xdr5m9` |
| 8 | **Every phone**: the whole table of cases above gone through, large fonts, sizes, dying in the background, the slowed emulator, the user's phone | the list of cases with a yes or what was mended | 4, 5, 6; **the user's phone** |
| 9 | **Giving out**: signing key, `/dl`, updating itself, `assetlinks.json`, a page on how to install | a friend installs it by a link; updates arrive; all prepared, nothing published (Dec 31, hgm-cy4p4n): `docs/android-release.md` | 8; **the limited account**; the user's yes for the release |
| 10 | **Later**, each by itself: files and changes, sites, usage: done Dec 31 (hgm-mbdpae: `docs/android-files.md`, `docs/android-usage.md`); tablets and foldables. Dictation on the phone: done Dec 31 (hgm-c9wg8p, `docs/android-dictation.md`). The direct way at home: done Dec 31 (Directly, above) | | 8 |

**At the same time**: 1 can begin now, before the protocol is done. Then 2 beside 3 (one is network, the other drawing from recorded messages). Then 4, 5 and 6 beside each other: 6 lies mostly on the relay. 7 any time after 4. Of 10 everything beside everything.
1 goes alone, since all stand on it. Two tasks that both build and run an emulator are the most this Mac bears.

**How long**: 1 to 9 are some 12 to 15 tasks; `ios/` has 36,000 lines, of which the first version needs perhaps half (**assumed**). Waiting for things that aren't ours: Google's account and, later, the 14 days of testing for the open shop.

## What's needed from the user

Nothing now. In this order, each asked for when its step comes:

1. **A project at Firebase**: given on Dec 31, both files are in place (`android/app/google-services.json` in git, the key as `GOOGLE_PUSH_KEY` on the relay).
2. **Their Android phone** on the cable (after step 2, needed by step 8): the four steps above.
3. **Google's limited account** (before step 9; free): two-step sign-in and a payments profile with their legal name and address. The name may be seen by Google only or by friends too: not said in what was read.
4. **A place for the second copy of the signing key** (made Dec 31, only on this Mac so far): a password manager or a disk of theirs.
5. **A yes to the first release** (step 9), and later, if they want Play, to the $25 and to showing their ID.

Not known, and only they can say: whether friends' phones have Google services, and in which country they are.
