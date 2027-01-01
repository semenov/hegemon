# Testing: scratch server, debug arguments, UI tests, logs

Test setup without touching the real one: a separate server with its own state, paired to the
simulator, and messages sent from the Go test client.

```sh
S=$(mktemp -d "${LUNOKOD_TMP:-/tmp}/hgm.XXXXXX"); cd backend   # stop the server and remove it when you're done
LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json nohup ./lunokod serve > $S/serve.log 2>&1 &
LINK=$(LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json ./lunokod pair --no-wait | grep -o 'lunokod://[^ ]*')
xcrun simctl launch <sim> app.lunokod -pairLink "$LINK"          # pair the simulator
LUNOKOD_E2E_LINK="$LINK" LUNOKOD_SEND_CHAT=<id> LUNOKOD_SEND_TEXT="..." ../tools/go.sh test -run TestSend -count=1   # or LUNOKOD_SEND_PROJECT=<name> for a new chat;
# LUNOKOD_SEND_IMAGE=<jpeg> attaches a picture and checks it comes back full size;
# LUNOKOD_SEND_FILE=<path> (with LUNOKOD_STATE) sends a file through the relay and checks the Mac saved it
```

A server with a `LUNOKOD_STATE` of its own takes cheap models wherever none is named (next section); `TestSend`'s new chat is on Haiku, `LUNOKOD_SEND_MODEL=codex` (or `opencode`, `antigravity`, a model by name) for another,
`none` leaves it to the server.

## Which models tests run on

The user, Dec 24: tests take a cheap model by default ("or they'll run Claude on Opus and spend the limit"); a clever one, without asking, where the test really needs it ("why take a dear model if we don't care about the result?").

| | Cheap, by default | Where the chat has to follow our rules by itself |
|---|---|---|
| Claude | `haiku` | `sonnet` |
| Codex | `cx:gpt-6-luna` (else `cx:gpt-5.6-luna`) | the same |
| OpenCode | `go:deepseek-v4.1-flash` | the same |
| Antigravity | `ag:gemini-helium-medium` (else `-low`) | the same |

- **The one place** is `cheapModels` in `backend/cheap.go`. All but the real server goes by it (`onCheap`: another state folder): a chat with no model, a task for a named agent (`--codex` took Astra, the first of the list), a moved
  chat. In the program, since a scratch server is the program. Its log says so at the start. `LUNOKOD_MODELS=app` gives it the app's own defaults, for a look at those. A model named by the chat, the settings or `config.json` stays.
- Subagents run on their chat's model (seen with Claude and Codex). Asked for "a subagent on opus" Claude does take Opus, whatever `CLAUDE_CODE_SUBAGENT_MODEL` says: don't ask for it.
- A live test takes its model from `liveModel("<agent>")` (`cheap_test.go`), or `liveRulesModel` where the chat has to file tasks by itself; for another one of the same agent, `cheapOther`. It fails if the account no longer has the model,
  rather than go on on a dear one: then put a new one in `cheapModels`. Ask of each test whether it matters how clever the answer is. No (connection, cards, Stop, compact, looks): cheap. Yes (a real piece of work): name the model, and write beside it why.
- The UI tests don't choose: they go by the scratch server's chat. `Tasks/testWorkInChat` wants one that files tasks: `LUNOKOD_SEND_MODEL=sonnet`.
- Look at the agent's limit first (`agy usage`; Antigravity's five hours run out quickly): over half gone, don't begin.

**Are the cheap ones up to our rules?** (hgm-qykefq, Dec 24; `LUNOKOD_PARITY=<agent> LUNOKOD_PARITY_ONLY=follow-1,follow-2,follow-3`, each a question, a choice to put to the user, and a small piece of work.) How many times it went as it should:

| | A question: answered, no task | A choice: ready answers | Work: a task with a title | It ends with a report |
|---|---|---|---|---|
| Haiku 5.5 | 3 of 3 | 3 of 3 | **0 of 3**, did it in the chat | tasks added by hand: 3 of 3, a question to the user and a bug found on the way too |
| Sonnet 5.6 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| GPT-6 Luna | 5 of 5 | 4 of 5, once only the question | 5 of 5 | 5 of 5 |
| DeepSeek V4.1 Flash | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| Gemini Helium (Medium) | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3; all of it 3% of the 5 hours, 2% of the week |

**With a relay of its own** (signing in, codes, limits: `docs/devices.md`), no real letters and nothing on the real relay:

```sh
cd relay && ../tools/go.sh build -o $S/relayd . && mkdir -p $S/data
P=$((18471 + 100 * ${LUNOKOD_COPY:-0})) # each copy's own
PORT=$P DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$P $S/relayd > $S/relay.log 2>&1 &   # letters are written to MAIL_FILE
# in the server's config.json: "relay": "ws://127.0.0.1:$P"; in the app: -relay ws://127.0.0.1:$P (the number itself)
```

`Connecting` (`testFirst`, `testCamera`, `testDigits`, `testDevices`, `testEmail`) goes through it, with `LUNOKOD_RELAY`, `LUNOKOD_DIGITS` (from `lunokod pair --no-wait`), `LUNOKOD_OTHER`, `LUNOKOD_RU`, `LUNOKOD_SHOTS`.
`Connecting/testWhy` (why there's no connection, connecting a removed device again) needs `tools/break-connection.sh <dir> <port> <sim>` beside it, with `relayd` and `lunokod` built into `<dir>`:
it starts both, ties the simulator, and stops, starts and revokes what the test asks for; `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_RELAY=ws://127.0.0.1:<port>`; `touch <dir>/stop` ends it. In a newly installed app the page about working directly comes after the code, and the test taps Continue there (`why-direct`).
`DirectWay` (tied and working without the relay, then out of the house and back in the middle of an answer): `tools/two-ways.sh <dir> <port>` beside it, `<dir>` with `relayd` and `lunokod`; `LUNOKOD_RELAY=ws://127.0.0.1:<port>`, `LUNOKOD_LINK=<dir>/link.txt`, `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_RU=1`; the app newly installed. Which way it went is in the app's `probe.log`. `LUNOKOD_E2E_WAY=ws://<address>:<port>` takes the Go client past the relay.
The card about the local network stands over the list of every scratch server: `-directAsked YES` takes it away.
`SeveralComputers` (`testTwo`, and `testMenu` with `LUNOKOD_RELAY=ws://127.0.0.1:<port>`, on the iPhone, `testWide` on the iPad) goes through two: `tools/two-computers.sh <dir> <port> <sim>` beside it, as `break-connection.sh`, with `LUNOKOD_SHOTS=<dir>/shots`; the app newly installed. Its chats come from `tools/stage-two.py`.
`ConnectedProject/testFolders` (a folder made, renamed and deleted beside the open list) and `testAll` (one connected by `lunokod add`: its row, renaming, moved, removing; docs/places.md): `tools/stage-places.sh <dir> <port>` beside it, `<dir>` with `relayd` and `lunokod`; the app newly installed, `LUNOKOD_RELAY`, `LUNOKOD_DIGITS` (`<dir>/digits.txt`), `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_RU=1`.
**A bad network**: `tools/bad-net.sh`, a table of cases in some 4 minutes without a simulator, and `--screen`, the same stand for the UI test `BadNet` (`docs/bad-network.md`, The stand). After any change of the connection, the relay's way or sending.

`NotSent` (a message sent without a connection, left, the app started anew, gone by itself): `tools/break-connection.sh` with `tools/stage-chat.py <dir>` run before it and `claude-mock.py` as `claude` first in PATH; it stops the server, not the relay, since the app goes past that by the direct way.
`ConsentAsk` (the card before the first words to an agent, `-demoConsent YES`): the same script, chat and mock.
`QuickDictate` (dictation from the Action button; `testControl` adds it to the Control Center and presses it there; Shortcuts in the simulator shows no app's own): the same stand as `NotSent`, `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_WAV=<16 kHz mono wav>`.
`CrashCut` (the server killed in the middle of an answer, "Go on"): `tools/crash-cut.sh <dir with relayd and lunokod> <port> <simulator>` beside it, the app newly installed; `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_RU=1`.
`Versions` (an old server, a change whose answer is lost): `tools/versions.sh`, `docs/versions.md`.
`Seams` (`testQueue`: the server killed under three messages; `testNotes`: notifications answered too late, the app closed; `testDelete`: deleted and brought back): `tools/seams.sh <dir> <port> <sim>` beside it, `<dir>` with `relayd` and `lunokod`; `LUNOKOD_SHOTS=<dir>/shots`.
  `simctl push` doesn't start the extension that opens a notification and makes its buttons: these come as it leaves them, and `-demoButtons <answers with |>` tells iOS the buttons.
**From outside**: `FromOutside` (`testLinks`, `testFirst` in a new app, with `LUNOKOD_ASKS=1` through "another" server, `testPictures`): a scratch relay and server as above, `LUNOKOD_LINK=<a fresh link>`, `LUNOKOD_SHOTS=<dir>/shots`; for the pictures `python3 tools/stage-web.py <dir> <port>`
  first, with the server stopped: it makes the chat and is the site. Run them in the order testFirst, testPictures, testLinks: the first ties the app.
`SpeechModel` (the model on the device: `testLoad` in a new app, with `LUNOKOD_KILL=1` ending it in the middle; `testAway`, `testAwayInStep`, `testFails`, `testLook`; `testRaw`, the model's text untouched, with raw.wav and `LUNOKOD_RAW`; `testBreak` with a script that cuts the network once `LUNOKOD_BREAK` is there): a scratch relay with the model in
  `<data>/models/`, a server tied to it, `LUNOKOD_WAVS` with short.wav (~8 s) and long.wav (~16 s). Put a slow proxy between the two and the app (14 MB/s), or the loading is over at once. Debug arguments: `-speechLoad YES` (load it, not the Mac's copy), `-speechFails <n>`, `-speechSlow YES`.
`SpeechThere` (recognized on the computer: chosen, its model loaded, the computer gone in the middle, a slow phone, too little memory, the list of models and the one suggested by the phone's language): `tools/speech-there.sh <dir> <port> <sim>` beside it, `<dir>` with `relayd` and `lunokod`, the app newly installed;
  `LUNOKOD_CHAT` as it prints, `LUNOKOD_WAVS` as above, `LUNOKOD_SHOTS=<dir>/shots`; `touch <dir>/stop` ends it. The files: `~/.lunokod/speech-model/`, made by `tools/hear.sh`. The model alone, over recordings: `TestHearingArchive`.
  `DictationCut` (a call in the middle of a dictation) wants the same script and long.wav; `testGivesUp` takes over two minutes.
  All the other tests that dictate go through the device's model too, the Mac's copy in `~/.lunokod/speech-model`.
A question about notifications left on a simulator's screen stays there for the next runs, and the app never becomes active: restart the simulator.
Debug arguments: `-demoScreen devices|deleted|add|account` opens that screen alone, `-demoPanel devices|account` with `-demoSettings YES` from the settings, `-demoCode YES` logs the check of the exchange.
The Mac app on the same Mac ties itself to the *real* server: try it in a copy with another bundle id. `CFFIXED_USER_HOME` moves its files but not its settings, they land in the real
`~/Library/Preferences` under that id: `defaults delete <id>` afterwards.

After `-pairLink`, wait about 10 s (until `currentMac` in the app's preferences plist is the new
Mac) before a UI test: the test installs the app again, and a pairing not yet on disk is lost
(the app then shows Offline, on an older "Scratch").

`go test -race ./...` in `backend/` is clean (Dec 22) and should stay so. Tests share one scratch
state folder (`TestMain`, `emptyState`, `testChat` in `main_test.go`); never set `stateDir` in a
test: a chat's save comes a second later, and test chats got into the user's own list that way.
`TestStateStays` fails on a test that does; give the function the folder instead (`pairAllowed(state)`, `cheapIn(state)`), and take a real chat by `copyChat`.
Every chat made in a test is ended when its folder is emptied (`madeChats`, `endChat`; `chatMade` in `saving.go`): also one that another with the same ID has taken the place of in the lists.
Before (Dec 27, hgm-hd93nd) such a one saved itself during the next test, and two wrote one file: "invalid character 'f' after top-level value" from `diskIsKept`, once in three runs of all.
A test that plays a restart ends the old chat itself (`endChat(c)`), or it fails with "two chats save in it" (`oneOwner`).
A loop started in a test ends with it: `mailFor(t)`, never a bare `go serveMail(...)`. One that lived on raced with `TestPairInSession`, which had put the real server's
folder in for a moment (Dec 26), and could have taken the letters there and answered them in the server's place: tried in a made-up home folder, it did.
In the queue's tests (`autoRig`) `autoQuiet` keeps its real 20 s: with 0, a leftover `autoStep`
could nudge Claude between a turn's end and the queue hearing of it (flaky `TestAutoErrors`, Dec 24).
A turn that ended without a report is made old with `r.quiet()`.
Nearly every call leaves a `go autoStep` and a `go keepAwake` behind. What such a step must not see half done (a new version, the
queue switched on again) is changed in `r.between(...)`; a restart is played with `r.restart()` or `loadAgain()`, never a bare `loadChats()`,
which takes no locks (flaky `TestUpdateNoCircle`, `TestAsideRestart`, Dec 24). To find such a race, put a `time.Sleep` in the suspected gap: it then fails every time.
With two at once, a test that lifts the pause has no say over what starts in the free place: the queue's step after the last call may still be going on (flaky `TestCancelTogether`, Dec 26; `letGoOne` lifts it with one at a time).
What was sent to the stand-in for Claude is in its file (`allSent`, `sentText`) a moment after the chat is busy: wait for the text with `waitFor`, don't look once (flaky `TestPauseBeforeLimit`, Dec 28).
A task is busy a moment before it takes words ("just starting", `openingOf`): wait till that's over before answering it (flaky `TestAuthors`, Dec 29).
`doing` (since Jan 1) waits for that by itself: `TestReportBeforeReading` got a 409. `waitFor` waited 10 s then: 2 s weren't enough for seven `lunokod use` in turn, each looking twice a second (`TestLineMoved`), or a landing's git (`TestSeam2SrvGoesWhileLanding`).
On a loaded Mac all goes ten times slower, and steadily: a task's start takes 3 s, taking changes out 4 s. So whatever waits in the tests waits for `patience` (30 s, `focus_test.go`), and `doing`
as long as tasks still come or go (`TestTwelveAtOnce`, `TestUndoInTurn`, Jan 1, hgm-asrhk5: the server was right in both, B was done a second after the test gave up). Never a count of looks (`for range 150`).
`Running` is true before the agent has got the task: a turn's end said then finds nobody, and the task is busy for good (`TestAside`). `lineIn`, `report` and `reportIn` wait for that by themselves (`given`).
**A test that falls now and then: `tools/test-slow.sh TestA TestB`**, 4 of each at once on the slow cores, half a minute, and other tasks don't feel it. All three above fell there nearly every time.
What a test leaves asleep can fail the next one on a fast machine rather than a slow one: a sweeper with its 30 s (`TestSeamHeardForgotten`). To play a loaded Mac without loading it: `tools/test-slow.sh`.
A "never: …" of `waitFor` isn't a slow machine by itself: if the log is silent for its whole time, what's waited for never comes, and more time won't help (flaky on GitHub, Dec 31, hgm-qmqmzr; both were the tests' own):
`TestLinksAsks` deleted a task whose turn had just ended, was refused (409, still `Running`) and didn't look: wait till `deleteTodo` says 200. `TestPlanningGives`: without git a task waits for its chat's turn, also one with news
of tasks, and nobody ended that. To find such: a `time.Sleep` in `autoStep` for one chat only, by its ID; for all of them the order stays as it was.
A chat made in a test without `focusSetup` mustn't get items by `put`: it's saved a second later, into the state of whichever test runs then, over a chat with the same ID (Dec 24); `restore` saves nothing.
`TestCutTaskManyTimes` failed on Linux up to half the time (Dec 24) for a fault of the server's: an item's ID is the millisecond and a count that begins anew with each start, so a restart within one millisecond gave a new
message an old one's ID, and `put` laid it in the old one's place. `newID` skips the taken ones now (`TestNewIDAfterRestart`).
`fakeSteno` must do what steno's `docs/protocol.md` says, not only what a test needs: it kept quiet on a resumed session, where the real one
says the text so far at once, so a word never came when a busy Mac had put the last pieces into one message (flaky `TestStenoLost`, Dec 24).

`TestParity` (`backend/parity_live_test.go`) goes through what Lunokod can do with a real agent, on scratch projects: what works with which is in `docs/parity.md`, with how to run it.
Its binary has to be named `*.test`: else the guard hook runs it for every command of an agent (`selfCommand`).

Debug launch args (Debug builds only): `-pairLink <link>`, `-openChat <id>|draft:<project>`,
`-demoKeyboard YES` (opens then closes the keyboard, for recording), `-demoPaste <text>` (the pairing screen's field filled; the app must be unpaired), `-demoPicker YES` (keyboard,
then the attach panel, then closes it), `-demoAttach YES` (two generated pictures in the composer; `-demoFile YES` adds a text file,
`-demoSend YES` sends them with `-demoText <text>`), `-demoViewer YES` (opens a
message's picture full screen), `-demoSettings YES` (the settings open), `-demoTasks "<text>|<text>"` (with `-openChat`: adds tasks to that chat's project, once a launch; the app has no box for it), `-demoCheckList YES` (the list and tasks the app made from changes compared with the whole, `docs/traffic.md`), `-demoCopy YES` (prints the
clipboard plain text and HTML for the last answer). `LUNOKOD_DEBUG=1` on the server logs requests
and pushes.

`UnknownItems` (what the app can't show or read: `docs/protocol-review.md`, 9 and 10): `testDemo` and `testRussian` need no server, `-demoUnknown YES` reads broken lists and chats by itself and says on the screen what didn't come out as it should. With a server:
`python3 tools/stage-unknown.py $S`, which also makes one that sends broken rows (how to build it stands in the script), `testReal` with `LUNOKOD_CHAT=e0e0e0e0-1111-4222-8333-444444444444`, `LUNOKOD_UNKNOWN=2` (how many lines there have to be; 0 for a copy of a real chat, `tools/stage-real-chat.py`, first), and `testList` with `LUNOKOD_LIST=1`.

`Topics` (chats outside the projects): `docs/topics.md`, Trying it. `SiteLook` (a project's sites and pages): `docs/site.md`, Trying it. `ProjectFiles` (the tree, a file, git's changes): `docs/files.md`, Trying it.

UI tests that drive whole features (each needs `TEST_RUNNER_LUNOKOD_CHAT=<id>`; with
`TEST_RUNNER_LUNOKOD_SHOTS=<dir>` they write screenshots there to look at):
`PicturesMemory` (a chat of big pictures read through, what memory it takes): `tools/stage-pictures.py $S`, `relayd` and `lunokod` in `$S/bin`,
then `tools/pictures-memory.sh $S <port> <sim> <Build/Products>`, which also sends the simulator a memory warning,
`AttachPanel` (opens the panel, holds a photo and screenshots the peek mid-press, picks three,
adds them), `ChatMenu` (on the phone opens the limits from the ring, then the session panel from the name, and presses Start fresh, which resets that
chat's Claude session; `TEST_RUNNER_LUNOKOD_NO_RESET=1` stops after the panel), `ComposerMenu`
(the panel's Files button opens the file picker), `ViewerGestures`, `SavePicture` (opens the first picture in an answer, `![alt](path)`, and saves it to the
library), `AroundRepos` (New around repositories, the hint, the panel; `docs/workshop.md`, Trying it), `MacFileLink` (opens a tool card's picture, then taps the last answer's first link to a
file on the Mac, `[name](path)`, and waits for its text (`PaperText`) or Quick Look; `TEST_RUNNER_LUNOKOD_LINKS="<words>|<words>"`: several, each closed again; `TEST_RUNNER_LUNOKOD_LINK=<its words>` taps that link instead; `testInside`: a link in a project's own document; a file of thousands of lines is looked at from outside, `simctl io <sim> screenshot`, XCTest reads all of it for minutes; `testTask`: the same
from a task's page, from the project's list or the history), `WriteCard` (opens the last Write card and
scrolls it into view), `PushTap` (with `TEST_RUNNER_LUNOKOD_SHOTS`: writes `push-a|b|c` there, and the shell answers each
with `xcrun simctl push`: the open chat's push hidden, another's shown, a tap from the home
screen opens the chat; `testReal`: real pushes through Apple, run by `tools/push-check.sh`; `testAnswer`, `testWidget`: answers from notifications, the lock screen, the widget, the same script with `answer`; `testOver`: taps in the open app with all kinds of things over the chat, `tools/push-tap.sh <dir> <port> <sim>` beside it, `<dir>` with `relayd` and `lunokod`, the app newly installed, `LUNOKOD_SHOTS=<dir>/shots`, `LUNOKOD_ONLY=<case,case>` for some of them), `StatusBarTap` (taps the status bar: the chat must not jump to its first message; `NoScrollToTop` turns that off, the user asked), `ModelMenu` (the composer's model panel: agents, levels, a pick that holds; `ModelPanel.pick` in it is what other tests pick a model with), `ModelAtRest` (the model picked with the keyboard closed), `CompactFold` (scrolls a compacted chat to the top, opens the summary, unfolds the earlier
history). The simulator's photo
library has sample photos; give the app access with
`xcrun simctl privacy <sim> grant photos app.lunokod` (`reset` first if it was denied).

A chat file written by hand needs `meta.created` and `meta.updated` as RFC 3339 strings, not numbers, or
it's skipped without a word ("loaded 0 chats" in the log). `simctl launch` takes
`--terminate-running-process` before the device (`--terminate-existing` is devicectl's).

The scratch server reads chats at startup: to stage a state (say a big context), stop the
scratch server, edit `$S/state/chats/<id>.json` (`meta.context_tokens` and so on), start it
again. A scratch project needs its folder, `$S/projects/<name>`. `lunokod pair --no-wait` gives a
fresh link for every `TestSend`; an old one fails.

Debug builds write a probe log on the phone, `Documents/probe.log` (`Log.probe`, and every
`Log.add`): the app's state, screenshots, the keyboard, the composer's focus, `hideKeyboard`
with its caller, scroll phases. The phone's own log needs root, so copy this one off:
`xcrun devicectl device copy from --device <phone> --domain-type appDataContainer
--domain-identifier app.lunokod --source Documents/probe.log --destination /tmp/probe.log`.
How soon the app was connected again each time: `tools/returns.py <probe.log>` (`docs/bad-network.md`, Measured).
It showed a screenshot hiding the keyboard is iOS 26's full-screen preview taking focus (and
giving it back), not Lunokod.
**How fast the chat scrolls** (hgm-367xp2, Dec 25). Debug builds measure frames while a chat is scrolled (`Net/Frames.swift`) and write into the probe log: each
over 100 ms as it happens ("slow frame: 763 ms; chat 5, events 4, measured 756, ..."), and a line at the end of each scroll. The words are what was done meanwhile:
`chat`, `row`, `card`, `prose` are bodies drawn again, `measured` a text measured anew (all the chat's at once is the sign of trouble), `updated` a text view
updated, `events`, `tasks came`, `list came` what the Mac sent. `Frames.note("...")` counts another thing. `-demoScroll YES` (iPhone's simulator too) scrolls by itself after 6 s for 8 s
(`-demoScrollAfter`, `-demoScrollFor <s>`), its line begins with "probe:"; while an answer streams the chat's own scrolls end it early, so read the "frames:" lines too. `sample <pid>` alongside for a profile (it stops the app for 0.3 s as it starts).
On the user's own chat: `tools/stage-real-chat.py $S <chat id> [--to <time>] [--no-cards]` makes a scratch state of a copy with its project's tasks made harmless and three that
write their steps; start the server with `$S/bin` first in PATH, pair the app. Then `tools/scroll-check.py <sim> $S <chat id>` starts a counter in the chat, scrolls it for 6 s and fails if a frame took over 250 ms (hgm-sewyq8; some 20 s).
An answer that streams: `TestSend` with `<<<[{"say": "..."}]>>>` (`tools/claude-mock.py`).
One run says little: that lag came and went by the minute with the times on the cards. Shift the clock (`Date.short`) and compare several minutes, or a "fix" is luck.
**How smoothly the chat follows an answer** (hgm-ktk8y3): `python3 -u tools/follow-check.py <sim> [text|list|code|table|mixed ...]`, no server: `-demoAnswer` writes an answer into a chat of its own as the server sends it, and the place of the scroll at each frame goes
into `Documents/follow.csv` (`Net/AnswerProbe.swift` has the arguments; `--before 40` is a long chat). What the numbers mean is at the script's top; a line of 4500 characters takes some 20 s. Before and after: frames over 25 ms 35% → 0.2 to 6%, in a long chat 75% → 2%; main thread's
median 11–17 → 4–7 ms, in a long chat 34 → 8. `lag 0..0` with `still 85%` and `leap 28` is the chat jumping by lines. `-demoAnswerKeyboard YES` moves the field as over a keyboard: look at `view` and `shown_offset` in the file. `FollowAnswer` (UI) reads above in the middle of it and comes back.
On a phone each such glide writes "following: ..." into the probe log.
**The stack** (hgm-mfnsfp, Dec 29: a tap on any task's card ended the app on the phone, "Thread stack size exceeded"). An iPhone's main thread has 1008 KB, the simulator's and the Mac's 8 MB: that a screen opens there says nothing. It wasn't endless nesting: a screen
written as one `body` (its functions and `@ViewBuilder`s are the same body) is one value, and each of some 200 calls of SwiftUI's holds it on the stack once more; without optimization our own functions take three to four times as much too. The task's page took 916 KB in
the simulator, in every state, and more on the phone with a chat under it. Now:
- A large screen is cut into `Part { ... }` (`Views/Part.swift`), each a view of its own: to what's around it it's a pointer. A new section of the task's page goes into one. A `Todo` (825 bytes) or an `Item` (1.5 KB) in `@State` or in `.animation(value:)` goes in `Boxed`.
- The phone, the iPad and the Mac get optimized code, with `DEBUG` and its logs still in it (`SWIFT_OPTIMIZATION_LEVEL` in `project.yml`; the commands are as before, a whole build is 47 s). The simulator's stays unoptimized, so what's measured there is the worse case.
- `Net/StackWatch.swift` (Debug) knows the deepest the stack has ever been, whatever its size: "stack: 516 KB of 1008" in the probe log, on the phone too. In the simulator the app ends with a message saying so at 800 KB: any UI test or look at a screen finds it. `-deepStack YES` only measures.
- `python3 -u tools/stack-check.py <sim> $S [screens]`: every large screen and a task in each state, in KB, in about 80 s; fails over 700. Stage: `tools/stage-stack.py $S`, the server with `$S/bin` first in PATH, the app paired. `TaskStack` (UI, `LUNOKOD_STACK=1`) taps the cards in the
  chat (`testChat`) and in the list (`testList`). `tools/stack-frames.py <app> [n] [words]` reads from the built app what each function takes, with nothing running.
- Measured Dec 29, KB, unoptimized / optimized as on the devices: the list 271 / 238, settings 337 / 238, a chat 537 / 373, a task's page 271 without a box and up to 539 with one / 238 to 381, that page over a chat 574; the inbox, all tasks, feed, limits, a new project, the models and a
  task's chat are no deeper than 542 (`TaskStack/testScreens`). Of all these the `Composer` is the deepest: if it grows, it's the next to cut.
- `-quietPush YES`: the app doesn't ask about notifications (the question stands over everything in a new simulator).

**When the app freezes** (`Net/HangWatch.swift`, hgm-gc4zcs): once the main thread hasn't answered for 2 s (again at 10 and 30 s) the probe log gets "hang: ...": how busy it is, what of ours ran meanwhile (`Frames.note`), the chat's state, 20 stacks. `-demoHang <s>` makes one.
The system's functions in it, and in iOS's own `.ips` reports, are named by `atos -arch arm64e -o "<~/Library/Developer/Xcode/iOS DeviceSupport/<device>/arm64e/Symbols/...>" -offset 0x...`. `-openChat <id> -demoReopen <times> [-demoReopenChats <id,id>]` opens chats from the list and closes them again.
**What a second costs** (hgm-cwsswm): slow frames exactly a second apart with nothing after them ("slow frame: 736 ms; ") are a counter's tick (`TimelineView`) that goes through all of SwiftUI's graph. It needs no scrolling: open the chat on the copy, let it be, and compare the
process's `ps -o cputime=` over 6 s: 5 ms a second is right, it was 760. To find which view does it, switch parts off by a launch argument and measure each. A ticking counter in an idle chat: the step `{"bg": "..."}` of `tools/claude-mock.py`. The Mac app didn't have it (8 ms).
On a stand, programs' messages have a limit an hour (`$S/state/sent.json`, server stopped), and a new simulator's question about notifications keeps the app from connecting: such a run measures an empty chat, look at its picture.
`ChatSearching` (UI, search in a chat): `python3 tools/stage-search.py $S`, the server with `$S/bin` (`claude-mock.py` as `claude`) first in PATH and `LUNOKOD_AGENTS=staged`; `LUNOKOD_SHOTS`.
`ScrollStays` (UI): `testReading` (what's read above doesn't move while items come; send a chat of many small steps beside it), `testEarlier` (two pictures around "Show earlier"). `EarlierPages`: a chat with pages (docs/storage.md) read back to its first message.
A chat lays out only its last `ChatView.opening` items ("Show earlier"
adds more): the stack isn't lazy, and an 83k-pt chat scrolled at ~40 fps with 1 s stalls.

The restart (`tools/restart-serve.sh`) waits for the old server to go and for launchd to start the new one; on Dec 23 launchd
refused the binary `make install` had just put in place (70 tries, "spawn failed", exit code 78), and the server stayed down
until `lunokod install` registered the job again. The script now does that itself after 30 s, and logs it in
`/tmp/lunokod-restart.log`. Not seen happen with the script yet: if it comes back, look there first. `lunokod install` leaves
`~/.claude/...` folders out of the PATH it writes (a Claude session's rm-guard got in on Dec 23; the plist written then still has
it until the next install).

**The app's logic without a screen** (`ios/LunokodTests`, Dec 31): **`tools/test-app.sh`, after every change of the app**. 15 to 20 s after a change, of which the tests take 2; the first time in a copy, when all is compiled, a minute or two. `tools/test-app.sh LostTests` (or `LostTests/testAway`): only these.

- No simulator, no server and no app: the app's sources are compiled into the tests as a Mac Catalyst bundle under the module's name (`LunokodTests` in project.yml, a scheme of its own, so that builds of the app don't build it too) and run on the Mac, unsigned, with a home folder of their own. So no `@testable` tricks are needed, and nothing touches the installed Mac app, its keys or the real server.
- `ProtocolTests`: the recorded examples in `protocol/` (what's sent, the encryption's vectors), which `TestExample…` holds on the server's side; how they're written anew: `protocol/README.md`. `ReadingTests`: an older and a newer server, any one field broken, links for connecting. `ConfirmedTests`: an answer to a request, Stop, a model, not shown as done before the computer says so. `ConnectionTests` and `LostTests`: a connection that breaks, over `PretendComputer`, which shakes hands, seals, and answers a repeated request as `backend/repeat.go` does: a request is done once, a message is neither lost nor there twice. `DirectTests`: the direct way with a stranger at the computer's address. `AnswerTests`: Markdown, ready answers (`protocol/replies.json`, the server's test too), an answer being written. `TaskTests`: how a task stands. `SitePlaceTests`: what a place of a site says of itself, and that nothing typed is in it.
- What only the iPhone's build has (the keychain, notifications) isn't in it: that's compiled out for the Mac. Looks, motion and text views stay with the UI tests and the simulator. A `store` in a test has to be kept: a chat holds it weakly, and without it `send` does nothing.
- `[error] … AddressBook` in its log is macOS's own library asking and being refused; no question comes up.

The backend's tests: `tools/test.sh [-race]`, 6 processes at once, about 25 s (each has a state folder of its own). By hand:
`../tools/go.sh test -c -o /tmp/heg.test .` (a name without `.test` fails `TestLanguage`: `claudeSettings`), then `/tmp/heg.test -test.run '^(TestA|TestB)$'` for each part at once, from `backend/` (4 parts; also with `-race`).
In an agent's session `../tools/go.sh test .` or `./...` in `backend/`, without `-run`, `-c` or the like, hands over to `tools/test.sh`; with `-race` it runs nothing and names `tools/test-there.sh` (hgm-t573fr: 50 such runs in five days, 171 s each).
If it hangs with no CPU used, `sample <pid>` first: all in `_dyld_start` means macOS never let the new program begin (its `syspolicyd` had restarted in that very second, Dec 26), nothing of ours. Kill it and run again.

What the backend's tests start and don't wait for (long commands' runners, stand-ins for agents) is ended once, after the last of them: `endLeft` in `main_test.go`; a runner also ends by itself when the tests broke off (`endWithTests`). So a test needn't wait for its end. Not with `LUNOKOD_STATE`. To look: `pgrep -fl "test runner"`.

How well a model follows our rules: `TestPlay` with `LUNOKOD_PLAY=<script>` (`docs/opencode.md`, "Tasks on OpenCode"), run from `backend/`.

UI tests of tasks with real Claude want a git project whose queue isn't held: `Tasks/testWorkInChat`, `AutoModeTests/testAuto` (nothing
waiting in its list). `Tasks/testTasks` holds the queue itself. To put the keyboard away drag, don't tap: a tap opens a card, even one a little beside it.

`TaskBack/testToday` and `testAnswer` look for a task's line in Today, which since the inbox shows only with a server without one: they fail now, on every device (seen Dec 28). `TaskBack/testPush` asks the shell for pushes: it writes `back-push-<step>` into `LUNOKOD_SHOTS`; answer each with `xcrun simctl push` titled
"Push <step>.", with `"chat"`, and `"task"` for the `task-*` steps (`T-m2xf7c` for `task-home` and `task-list`, `T-uuzmj6` for the rest). `stage-task-page.py` renames
hgm-r4wq8n, and `TaskLinks` wants its first title (Напоминания на часах): put it back after. The iPad's simulator runs these too, at once with the phone's.

Tasks in every state, in two projects, with a card in a chat: `python3 tools/stage-tasks.py $S` with the scratch server
stopped (needs `$S/state/{chats,tasks}` and `$S/projects/{lunokod,meds}`; `tools/stage-task-page.py $S` after it adds commits and a session, `tools/stage-task-links.py $S` task keys in texts), then `TaskScreen`, `AllTasks`. Its chats have no Claude
session behind them ("No conversation found" on a message): for real Claude start a chat with `LUNOKOD_SEND_PROJECT`, the
new `lunokod` first in PATH. The scratch server's `projects_dir` starts as the real `~/Dev`: set it in `$S/config.json` and restart
before anything can run. For a card in progress for free: a `claude` that only sleeps, first in PATH, and `"go": true` in a new task's file. For Codex there to find
the new `lunokod`, start the server with `ZDOTDIR=<a folder>` whose `.zprofile` and `.zshrc` put it first in PATH. Find the scratch server with `pgrep -x lunokod` and its `LUNOKOD_STATE` (`ps eww`): `pgrep -f` also
finds your own shell, the kill fails, and two servers on one state answer "no such chat".

`SwitchOnce` (when a switch is asked about: the first, Google, the background): `python3 tools/stage-doer.py $S --switch`, the server as for `TaskEngine/testLooks`, afresh for each run, both tests in order; `LUNOKOD_SWITCH=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.
`TaskEngine/testLooks` ("Who does it" with short and long names, in every state) wants only `python3 tools/stage-doer.py $S`, the server started with `$S/bin` first in PATH and `LUNOKOD_AGENTS=staged`; `LUNOKOD_DOER=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`TaskSpare` (tasks paused with little left of the limit) wants only `python3 tools/stage-spare.py $S` in an empty folder before each run, the server started as for `testLooks`; `LUNOKOD_SPARE=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`TaskPaced` (new tasks wait for the even pace; the settings on the agent's page) wants `python3 tools/stage-pace.py $S` in an empty folder before each run, the server as for `testLooks`; `LUNOKOD_PACE=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`ListModels` (the model in the list's rows) wants only `python3 tools/stage-list.py $S [<model new chats start on>]`, the server started as for `testLooks`; `LUNOKOD_LIST=1` (`codex` with `cx:gpt-6-luna` as that model), `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`. On the Mac: a copy with its own
bundle id (`docs/mac-ipad.md`) opened with `-localSocket $S/state/local.sock -shot <png>` ties itself to the scratch server in seconds, never to the real one.

`tools/stage-permit.py $S <projects dir>` (scratch server stopped, `tools/agy-mock.py` first in PATH as `agy`): a task whose step only the user can allow; the question comes in some 40 s, `TaskScreen/testQuestion` with `LUNOKOD_TAP=Разрешить` presses the button, and the task ends done. Tasks put into the state by hand need a key that begins with `hgm-`, others aren't read.
`TaskScreen/testAttached` (`LUNOKOD_CHAT`: lunokod's chat of `stage-tasks.py`) checks the paperclip on cards and that the IDs line up.

`AgentTalkLook` (a task's question to a chat) wants `python3 tools/stage-agent-talk.py $S`, the server started as for `SettledLook`; `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`. On the Mac, in a copy of the app: `-demoTalk YES` opens the card. For `testLive` start relay's task while it waits (`TestSend` with `LUNOKOD_SEND_CALL`, in the test's header).

`Inbox` (questions of all projects, their pages with comments, cards in the feed, a task's page) wants `python3 tools/stage-inbox.py $S [ru]` before each run, the server started with `$S/bin` first in PATH; `LUNOKOD_SHOTS`. atlas: a chat's question; garden: a chat's and a task's; steno: a request that holds; mimic: an important notice. `testSignIn` wants more, as is written over it.
`testPictures`, `testPicturesInChat` (a question's pictures): `stage-inbox.py $S ru pictures`, which needs Pillow.
Each on a stage of its own (the first answers a question). An app just tied shows the first launch again if `xcodebuild` puts it in anew at once: iOS writes the settings to the disk some 12 s later. Wait until `macs` is in the app's `Library/Preferences/app.lunokod.plist`.
Its texts are checked in Russian only. The app has to be uninstalled before it's tied to a newly staged server: put over the old one, it goes on looking for the server of before. Live: `LUNOKOD_PARITY_ONLY=inbox,inbox-task,inbox-permit,lists` (`docs/parity.md`).

`WideChat/testTurns` (an iPad with iOS 26: a scrolled chat stays over the field when the screen is turned and the window made narrower) uses booster of the same stage: `LUNOKOD_TURNS=1`, `LUNOKOD_CHAT=ffffffff-4444-4222-8333-444444444444`, `LUNOKOD_SHOTS`.
`WideChat/testColumn` and `testColumnWindow` (the tasks as a third column): `docs/mac-ipad.md`, The tasks as a third column.

`NewsLook` (news of the tasks in the chats) wants `python3 tools/stage-news.py $S`, the server started as for `SettledLook`; `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`python3 tools/quiet-check.py $S <sim> [case ...]` (nothing moves in a chat while its agent works by itself): films `QuietTurns/testStill` at the chat's end, a little above, far above, in a short chat, with a question's card, under a task's card that gets lower and higher above the screen (`end-card`, `near-card`, `end-card-silent`, chat `lab`), gives the agent a turn of
its own meanwhile and compares every frame with the one before, all in some five minutes; `still` or what changed and where. `end-bg`, `end-bg-over` and `asks` say CHANGED: that's the command's line and the card themselves, look at the pictures. Before it: `python3 tools/stage-quiet.py $S`, the server started
as for `SettledLook`, and `lunokod send` to mimic, meds, steno, so that their agents run (`claude-mock-now.json` in the project's folder begins a turn by itself). An iPad's simulator, upright, too. Each case has a film of its own, from one change of the clock on the screen to the next: one long film lost seconds while the screen was still (5 of 60), and cases were looked at after they were over, all "still". The words in `lunokod send` have to be new each time:
a repeat within an hour is only counted. `QuietTurns/testWrites` (your message in the middle of such a turn) and `testStops` (Stop in the panel) want `LUNOKOD_PROJECTS=$S/projects`, `LUNOKOD_SHOTS`. On the Mac: a copy of the app with its own id, `-shot` patched to numbered pictures at
scale 1 (at 2 one takes over a second and nothing else gets its turn). A second scratch server needs its own `config.json`: without `projects_dir` it takes the real `~/Dev`, whatever `LUNOKOD_PROJECTS` says.

`QuestionStays` (a chat's question, a card in the feed, while news come) wants `python3 tools/stage-questions.py $S` before each run, the server started as for `SettledLook`; `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`. `testLive`: some 14 s after its start
`LUNOKOD_SOCKET=$S/state/local.sock lunokod send steno --from "Check <time>" "<new words>"`, with `LUNOKOD_CHAT` unset. **In an agent's session `LUNOKOD_SOCKET` is the real server's and wins over `LUNOKOD_STATE`**: without setting it the message went to the user's own
project of that name (Dec 26). The on-screen keyboard comes in a simulator with iOS 26.5, not in the copy's own.

`SettledLook` (a question answered in the task and in the chat) wants `python3 tools/stage-settled.py $S` before each run, the server started with `$S/bin` first in PATH (`claude-mock.py` as `claude`, the new `lunokod`), `LUNOKOD_AGENTS=staged`; `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`ReviewTask` (a task's branch sent for review, a remark passed back): `tools/stage-review.py`, its head says how.
`UndoTask` (a finished task's changes undone and brought back): `tools/stage-undo.py`, its head says how; `testWaits` staged with `busy`. `-demoUndo YES` beside `-demoTask` opens the panel, for the Mac.
`CancelTask` (cancelled tasks everywhere; cancelling and taking up again) wants only `python3 tools/stage-cancel.py $S [en]`, `git init` with a commit in `$S/projects/garden`, the server started with `$S/bin` first in PATH and `LUNOKOD_AGENTS=staged`;
`LUNOKOD_CANCEL=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1` (staged without `en`). `testCancel` once a staging.

`Continues` (what a task continues, on cards and pages) wants `python3 tools/stage-continues.py $S [en]`, `git init` with a commit in `$S/projects/garden`, the server with `$S/bin` first in PATH and `LUNOKOD_AGENTS=staged`; `LUNOKOD_CONTINUES=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1` (staged without `en`).

`MovedTasks` (what the manager has moved, in the list and the history; a drag takes the mark off): `python3 tools/stage-order.py $S` in an empty folder, its server with `$S/bin` first in PATH and `LUNOKOD_AGENTS=staged`; `LUNOKOD_MOVED=1`, `LUNOKOD_SHOTS`. Stage it anew for each run.

`ChatTaskLive` (a card that comes into the open chat, tapped as the task goes on, and one of a task finished long ago): `python3 tools/stage-talk.py $S card`, the server as for `TaskTalk`; `LUNOKOD_CARD=1`.
`TaskTalk` (a task's page in every state, a talk on it, for free): `python3 tools/stage-talk.py $S [ru]` in an empty folder, its server with `$S/bin` first in PATH; `LUNOKOD_TALK=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1` if staged with `ru`. What the agent was told is in `$S/heard.txt`.

`TaskScreen/testHistory` (long entries of a task's history): `python3 tools/stage-task-history.py $S` with the scratch server stopped, `LUNOKOD_CHAT=dddddddd-1111-4222-8333-444444444444`.
`testHistoryDays` (texts at one place, days as headings, both clocks): the same script with `days` after `$S`, the same chat, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`; iPad too. A 12-hour clock in a test is `-AppleLocale en_US`: `-AppleICUForce12HourTime` does nothing here.

`TaskScreen/testPages` shoots the pages of the tasks named in `LUNOKOD_TASKS` ("<title>=<words in the heading of the agent's place, or none>|..."). `LUNOKOD_RU=1` for the app in Russian.

`RunningTask` wants lunokod's hgm-uuzmj6 running: `"go": true` in its file after `stage-tasks.py` and the sleeping `claude`. For `testEnds`
that `claude` waits for a file, then prints one line, `{"type":"result","subtype":"success","is_error":false,"result":"ok","session_id":"s"}`, and
sleeps on; when `running-finish` appears in `LUNOKOD_SHOTS`, run `lunokod task done` and make the file (the task closes 20 s later). From a Claude
session `lunokod task ...` goes to the real server whatever `LUNOKOD_STATE` says: set `LUNOKOD_SOCKET=$S/state/local.sock` and `LUNOKOD_CHAT=<the room>`.
`StepNames/testChat` wants a chat whose last screen has a long thinking row (a copy of a real room's items does), `testSession` a running task.
`AsideTasks` (several at once) wants the same with, in the tasks' files, `"go": true` for hgm-uuzmj6, `"go": true, "readonly": true` for hgm-xtz35c and for
a new hgm-aa22bb titled "Why the list jumps", and a new hgm-cc33dd, "Compare speech models", only `readonly`. hgm-xtz35c shows "Goes on later": its
staged file can't be fetched. An older server for the app: `git archive <commit> backend | tar x -C <dir>`, build there, a scratch state of its own.
`TwoTasks` (in parallel) wants `stage-tasks.py`, the sleeping `claude`, `projects/lunokod` a git repository with a commit, no pictures and files in
hgm-xtz35c, and in lunokod's chat `auto`: `{"paused":true,"two":true,"jobs":[{"task":"T-uuzmj6","copy":1,"base":"main","merge":"now","merge_at":1},{"task":"T-xtz35c","copy":2,"base":"main","merge":"waits","merge_at":2}]}`.
For `testTwo` and `testRussian` also `"task_rules": "<Markdown>"` in the meta; With an older server `LUNOKOD_OLD=1`, one that knows only two `=2`.
`LUNOKOD_SEND_CALL='POST /api/chats/<id>/auto {"at_once":3}'` with `TestSend` sets it for a real project.
`TwoTasks/testFew` (why fewer go than set), `testOptions` (the switches in a task's menu), `testSerial` (without git no choice) `testTwelve` (as many as the server lets) and `testBeside` (work beside a task in the folder itself, finished ones that wait to be merged; on a fresh stage) want only `python3 tools/stage-few.py $S`, `projects_dir` `$S/projects`, and the server started with `$S/bin` first in PATH.
`TaskMenus/testLook` (every state's ••• menu fits and has one line for each item, and the switches of "How to do it") wants only `python3 tools/stage-menus.py $S`, the server with `$S/bin` first in PATH and `LUNOKOD_AGENTS=staged`; `LUNOKOD_MENUS=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`; on an iPhone SE too (`simctl create`, and delete it after).
`LongRuns` (tasks that wait for a long command) wants only `python3 tools/stage-long.py $S` with the new `lunokod` in `$S/bin`, `projects_dir` `$S/projects`, the server started with `$S/bin` first in PATH; `LUNOKOD_LONG=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`. For `testFolder` first say `lunokod task wait` from the room of
hgm-bb11bb (`LUNOKOD_SOCKET`, `LUNOKOD_CHAT`, as below). The commands really run, some 25 minutes: end the stage's `lunokod runner` too.
`MadeLook` (what a task made outside the project): `python3 tools/stage-made.py $S`, `projects_dir` `$S/projects`; `LUNOKOD_MADE=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.

`ThingLineLook` (the line for a shared thing, `docs/computer-room.md`): `stage-long.py` as above, the server also with `LUNOKOD_LOCKS=$S/locks`, then `python3 tools/stage-line.py $S` beside it (`touch $S/stop` ends it); `LUNOKOD_LINE=1`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.
`testRoom` there (what waits for memory, and a new task an overloaded computer holds): `stage-long.py $S room`, the server also with `LUNOKOD_MACHINE=$S/machine.json`, then `stage-line.py $S room`; `LUNOKOD_ROOM=1`.

**To walk through the app and shoot it** without writing a test: `tools/drive.sh` (hgm-8v6uwu, Dec 31). Started once in the background, it
takes commands (`tap row.bakery`, `up`, `shot list`, `tree`) and answers each; the words are in its head. The example has nearly every screen without a server:
`launch -startAtList|YES|-AppleLanguages|(ru)`, `to pair.example`, `tap pair.example`. Send the first commands only after `drive.log` says the test has started.

**In a task**, `tools/test.sh` waits for room on the computer by itself; a whole `xcodebuild` of the app or its UI tests: `lunokod heavy --memory 3G -- xcodebuild -jobs 6 …`. Tests see an idle computer (`LUNOKOD_MACHINE`, `main_test.go`), `setMachine` changes it.
`TogetherTasks` (several in one session) wants only `tools/stage-together.sh <empty dir> <sim>` running beside it (the app newly installed first, `simctl uninstall` before it: the script ties the simulator, and one tied to an earlier scratch server stays on that), `LUNOKOD_SHOTS=<dir>/shots`;
`testEnds` last, it ends two of the three. `touch <dir>/stop` ends it. `LUNOKOD_RU=1` for Russian.
In iPad landscape `ListSearch` fails on its drag (it's over the open chat, not the list). `AllTasks/testAll` wants `stage-tasks.py` alone, nothing
running (any height of screen: where the list ends before Open is at the top, it checks that it can't go further); `ListSwipes` another archived project.
`TaskMarkdown` wants `stage-tasks.py` (its five tasks push rows off the screen for `TaskScreen/testAttached`), then `tools/stage-task-markdown.py`, and the sleeping `claude`; `LUNOKOD_CHAT` is lunokod's.
`TaskPictures` (UI) opens every picture on the pages of the tasks in `LUNOKOD_TASKS` ("<title>=<how many>|...") full screen: tasks with
`"by": "chat"` and `![name](/a/path.png)` in `text`, `skipped` or `result`; `LUNOKOD_LINK`, the words of a link to an .md; `testSession` (`LUNOKOD_TASK`, one being done): the first message of its session.
`AllTasks/testNew` wants `python3 tools/stage-new-task.py $S` after `stage-tasks.py`, the server started with `$S/bin` first in PATH (`claude-mock.py` as `claude`, the new `lunokod`), `LUNOKOD_AGENTS=staged`; `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.
`AllTasks/testDone`, `testSearch` (without `stage-task-page.py`, which renames the task it looks for) and `DoneHistory` want `python3 tools/stage-days.py $S <days> [most a day]` after `stage-tasks.py` (420 days for `testSearch` and `testFar`, 2 for how it
looks at first); `testOlder` (`LUNOKOD_OLD=1`) a server from before it (`git archive 153bcc8 backend`, from the root).
`Feed` wants `python3 tools/stage-feed.py $S [tasks]` after `stage-tasks.py`; `testSeen` also `LUNOKOD_MAC` (the computer's id) and `LUNOKOD_SEEN` (unix ms, a while ago). `testLive`: `LUNOKOD_LIVE`, a task added from another simulator meanwhile (its comment).
`DoneStats` wants `python3 tools/stage-stats.py $S 45` after `stage-tasks.py`, for `testCard` also hgm-uuzmj6 running (`"go": true`, the sleeping `claude`), for `testFew` days 1 and 4 at most, for `testOlder` (`LUNOKOD_OLD=1`) a server of `f0678d4`.
`DictationStop` (the box after Stop, in the chat and on a task's page) wants `stage-tasks.py`, hgm-uuzmj6 running, the sleeping `claude`
and `LUNOKOD_WAVS`, a folder with `short.wav`, `long.wav`, `huge.wav` (what they need is in the test). `-composerDrafts "{}"` starts the app with no unsent
text.
`PictureThenWords` (the mic and Send with only a picture) wants the same as `DictationStop`, but `short.wav` and `quiet.wav` (8 s of silence), and `LUNOKOD_CHAT` a chat at rest; run `testSend` last, on its own.

A move of code that must change nothing (ChatView's split, Dec 24): build the old commit apart (`git archive <commit> ios backend/russian.json`, the
`ios/*.xcconfig` copied, `xcodegen generate`), then the same chat in both apps: `simctl io screenshot` compared with PIL, `-demoKeyboard YES` on video and
the box's edge measured per frame. A test that fails is run on the old build too before it's looked into.
`SessionEarlier` ("Show earlier" in a task's conversation) wants `python3 tools/stage-session.py $S`, run with the server stopped; `LUNOKOD_CHAT` is the id it prints; `testReading` wants `--going` and `claude-mock.py` as `claude`. `CompactFold` works on the same chat, without `--going`.
`CompactFold` wants the compact within the chat's last 60 items. `ModelMenu` wants the model list in `$S/state/models.json` (a stand-in `claude` gives none;
copy the real one), any version of Sonnet in it, and a chat on Claude (`AntigravityChat/testSwitch` moves its chat to Gemini).
The message's box in a test is `app.textFields["composer.field"]`, never the first text field: on the iPad that's the list's search. "Paste" is on the iPad
in the bar over the keyboard too, not only in the edit menu (`PasteImage`). Simulators share the clipboard through the Mac: run `PasteImage` on one at a time.
`StatusBarTap` compares the place of an answer and wants a chat longer than a screen; with `scrollsToTop` on in `NoScrollToTop` it fails on both, as it should (Dec 24).
`TaskAnswer` (what's attached to an answer to a task) wants `tools/task-answer.sh <dir> <port> <sim>` beside it, as `two-computers.sh`: `<dir>` with `relayd` and `lunokod`, the app newly installed, `LUNOKOD_SHOTS=<dir>/shots`;
`testBack` last, it stops the server. What the sessions got is in `<dir>/sent`. In a copy of the Mac app give `-localSocket <dir>/state/local.sock` and clear its defaults first: only an app with no computer ties itself.
Not with `-composerDrafts "{}"`: an argument stands over what's saved, so no draft is kept in that run.
`FieldKeys` (task numbers colored in the composer) wants `stage-tasks.py`, then `tools/stage-task-links.py`; `testDictated` also `LUNOKOD_WAVS`.
`DictationPanel` takes `LUNOKOD_WAV`, one file of 25 s or more (`huge.wav` will do), not `LUNOKOD_WAVS`: without it all three tests fail. Two
simulators can run tests at once from one build: `build-for-testing`, then a `test-without-building` for each with its own `-resultBundlePath` and `-derivedDataPath` (`build/sim2`; Build caches, below).
`ConnectAgents` (UI): agents installed and signed in from the app, with `tools/stage-agents.sh <dir> "claude codex"` (stand-ins, `agent-mock.py`, signed in by a file) for `testFirst`, `testTask`, `testChat` in that order, and `""` for
`testInstall` (Codex's real installer and a real code, nobody signs in; into the stage's own HOME) and `testDraft`. `LUNOKOD_STAGE=<dir>`, pictures in its `shots`; `LUNOKOD_LINK` for the first of each, with the app just removed; `LUNOKOD_OPEN` (`draft:lunokod`,
or the stage's chat `aaaaaaaa-1111-4222-8333-444444444444` for `testChat`), `LUNOKOD_RU=1`. `-demoLaunch agents` with `-pairLink`: the first launch's page of agents.

`DefaultAgent` (UI; hgm-ez4vnk): `testPick` goes through the agents in the settings' "Agent and model" and puts Claude back, wants all four staged (`LUNOKOD_AGENTS=staged`, the real `models.json`, `codex-models` and
the like copied); `testLook` shoots New and the settings in a staged state (Codex picked and signed out, no Claude), `LUNOKOD_NAME` names the pictures.
OpenCode's tasks without the subscription: `docs/opencode.md`, "Trying it without the subscription".
`ContinueElsewhere` (UI; a used-up limit, hgm-g4z6fd): `testLook` (the buttons under the error, Antigravity's question, the question before a switch; both come only on a state without `switched.json` where no chat has switched), `testTasks` (the list and the task's page), `testGo` (really goes on, with OpenCode Go; run it last).
Wants `LUNOKOD_AGENTS=staged`, `stage-tasks.py`, `limits.json` with Claude at 100% and the last turn of the chat with `"error": "You've hit your session limit · resets 3pm", "limit": true, "until": <ms>`; `LUNOKOD_CHAT`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`.
`testLook` goes on the iPad too, and opens the question with the keyboard up (composer) and without (session panel).
`TestSwitchLive` (`LUNOKOD_SWITCH_LIVE=1`, `LUNOKOD_PARITY_ONLY=long-1,mid`, `LUNOKOD_PARITY_OUT=<dir>`; build it as `TestParity`, docs/parity.md) switches real agents on scratch projects: `long-*`, `tour-*`, `mid-*`, `task-*`, `back-*`, `models-*`. It spends the
plans; `<dir>/result.txt` has a line for each check.
`TestCompactLive` (`LUNOKOD_COMPACT_LIVE=1`, `LUNOKOD_PARITY_ONLY=claude,during-codex,back-open`, or `rules-*` for a task's rules given once and after Claude's own compact, `LUNOKOD_PARITY_OUT=<dir>`; build it as `TestParity`): chats of the four real agents compact themselves at 20k tokens, and are asked
what was agreed before it. About 3 minutes, all at once.
`SelfCompact` (UI): `testStaged` wants a chat whose last items are a question with quick replies, its `turn` and `{"kind":"compact","auto":true,"text":"Conversation compacted: 212.0k → 9.1k tokens","summary":"…"}`; `testReal` a scratch
server with `LUNOKOD_COMPACT_AT=20000` and a real chat on Haiku that has just asked something with replies: it waits for the compact (2 minutes) and taps a reply in the middle.

## Build caches

**Go: `tools/go.sh`, never plain `go`** (hgm-tg8qtt, Dec 26: the Mac's disk was filling up). One changed line of the backend, built, vetted and its tests built, leaves about 70 MB of new files (the package of 29 and 44 MB, once for the server and once for its tests), and
Go's cache has no limit, it only drops what nobody used for 5 days: `~/Library/Caches/go-build` grew by 14 GB a day. The script gives Go a cache of our own, `~/Library/Caches/lunokod-go-build`, one for the project's folder and all its copies (libraries are compiled once),
and before each run removes what was used longest ago beyond 3 GB. What was used in the last hour stays, so that a build beside it doesn't lose its files; a very busy hour or two may therefore go over the limit. Times are the same as with plain `go`: 2.0 s after a change, 0.16 s without one, 6 s with an empty cache, 0.04 s of it the look at the size.
The other `go test` and `go build` commands in the notes and in the tests' headers mean the script too. Tests that build the server themselves take the same cache (`ownCache` in `main_test.go`), and a plain `go test` from a Lunokod session is refused with a word about the script.
GitHub's check and `tools/test-linux.sh` have caches of their own. Don't clean the shared cache: other projects use it.

**Xcode: `-derivedDataPath` with every `xcodebuild`**, `test-without-building -xctestrun <file>` too: without it each run's logs and results go to a new `~/Library/Developer/Xcode/DerivedData/Lunokod-*` (97 of them on Dec 23-25, 1.6 GB, all from such UI tests).

## What loads the Mac

hgm-mezupq, Dec 31: six tasks at once kept the 14 cores full, and builds stood in the line of `lunokod heavy` for minutes. Measured in seconds of processors (user + system), which don't depend on what else runs:

| What | Before | Now |
|---|---|---|
| The app for the simulator from nothing, `generic/platform=iOS Simulator` | 405 | 195: Intel's half isn't built any more |
| The app for the Mac: from nothing / one view changed / nothing changed | 326 / 35 / 2 | the same |
| `tools/test.sh` | 377 | 308; 0 when just this has passed |
| `tools/test.sh -race` | 539 | 0 here, by `tools/test-there.sh` |

- **What makes Xcode compile everything anew**: a file taken out of the project (154 files, 220 s; Swift's own rule). Not a new file (3 files), another `PATH` or other variables of a session, another `-jobs`, or the date of `Local.xcconfig`: each tried by itself, nothing was compiled. To see why something is: `OTHER_SWIFT_FLAGS=-driver-show-incremental`.
  `-jobs 6` is for those who build beside: the work is the same, but one build no longer takes all 14 cores.
- **The simulator's architecture** is set in `project.yml`: a build for no simulator in particular was for Intel too.
- **Xcode's cache of compiled files** (`COMPILATION_CACHE_ENABLE_CACHING`, one folder for all copies, with the prefix mapping) was tried and left: 378 instead of 405 in another folder, for 1 GB. A copy keeps its `ios/build` from task to task, that's the cache that works. Gradle has one for all copies already.
- **Gradle** gets four cores (`android/gradle.properties`): alone it took six and a half.
- **`tools/test.sh`** remembers what has passed (`~/Library/Caches/lunokod-tests-passed`, a week), by the contents of all the project but the apps' own files, for all copies: after a rebase that brought only the app nothing runs. `--again` runs it all the same. A test that reads another file of `ios/`, `android/` or `docs/` has to have it in `state()` there (`TestPassedKey`).
  Of 65 runs of a day in the sessions' records 42 had failures (how many by the load isn't known; of two measured here, one had only that). Now up to five that fail are tried three times more by themselves, and only all three passes count; it names them, and such a run isn't remembered. Never after a data race, a crash or a hang.
- **The Mac app** is built once an hour at most (`tools/deliver.py`), the last one goes there by itself; the server likewise, once in half an hour (`docs/restart.md`). A change of the app's tests alone builds nothing for the devices any more; one of `backend/russian.json` does, the app has it inside.
- What starts at once does the most harm: `lunokod heavy` lets them go one after another (`docs/computer-room.md`, Room on the computer).
- The gate itself (`backend/load.go`) goes by how busy the processors really are, not by the load average alone (`trueLoad`): 100% busy it was.

## What heavy commands take

hgm-t573fr, Dec 31. What a command asks of `lunokod heavy` keeps others waiting, so it's set by measure, with some 10 to 20% over the most seen, everything built from nothing:

| What | Most memory at once | It asks for |
|---|---|---|
| The app, `-jobs 6`: simulator / iPhone / Mac | 2.5 / 2.4 / 2.6 GB | 3 GB (the simulator's was 4) |
| `tools/test-app.sh`, the first time in a copy | 3.0 GB | 3.3 GB (was 3) |
| `tools/test.sh` | 1.3 GB, compiling; the tests themselves 0.8 | 1.5 GB (was 3); with `-race`, not measured, 3 |
| Android, debug build and tests | 1.6 GB | 2 GB (was 3) |
| Android, `release` and `measure` | 3.0 GB | 3.4 GB (was 3) |

- 2 GB or less never waits for memory while macOS itself doesn't complain of it (`memoryGives`), so these limits matter more than their size says.
- **`lunokod load past`** sums up all that has run since: asked, most, usual, how long it ran and waited. When a peak there goes over what's asked, raise it in the script and here; when it stays far under for days, lower it.
- Each run is a line of `~/.lunokod/locks/.line/heavy.jsonl` (`backend/heavy_log.go`; 1 MB, then `heavy.old.jsonl`): `waited_for_s` by what was missing, `peak_mb`, `xcode_mb` of it for Xcode's services that aren't children of the command, `most`, the largest programs. Looked at once a second, by the count of Activity Monitor (packed memory too); on Linux by `Pss`.
  What left the command's tree is found by `LUNOKOD_HEAVY` in its environment, a mark of its own for each run. Xcode's services are shared: with two builds at once both count what they grew by. A command stopped with SIGKILL together with `lunokod heavy` leaves no line, a simulator's or a machine's own memory isn't in it.

## What tests leave behind

hgm-qtajz6, Dec 28: 142 programs of `tools/test.sh` (40 MB each, 5 GB), some 400 folders of tests that were killed, 1600 empty ones for Antigravity's mail lay in the temporary folder. Now:

- `tools/test.sh` removes its folder; when tests fail it stays without the program, for reading.
- All that a test process makes lies in one `lunokod-tests-<pid>-…` (`TestMain` sets `TMPDIR` to it), removed at its end; what a killed one left the next run removes (`dropLeft`).
- Simulators: only by `tools/sim.sh`, for an iPad `tools/sim.sh ipad`. A copy's two stay for its next tasks, for 3 hours (`docs/task-copies.md`, A free copy's simulators); those of a copy that's gone the script deletes. Never `simctl create` by hand.
  - **A copy's is shut down when unused** (`tools/sim-idle.py`, one for all copies and for Android's emulators too; hgm-6jwgga, hgm-y4f7xx, Dec 31: eight simulators held 45 GB, some of tasks long done; later that day 13 commands waited for memory that two simulators and three emulators held, most of them idle, their own tasks among those that waited).
    After five minutes while there's room for all. **While something waits for memory** (`lunokod heavy`'s line, or a fourth that is to start): after a minute, and after 20 s if a command of its own copy waits. One at a time, those first whose own task waits; then it looks again whether that was enough.
    Used: a running program has its id or name in its command line (not what only waits for its turn, nor the shell around it), or `sim.sh` / `android.sh` was asked for it. Never those of the project's folder before the five minutes, and never the user's or other projects'.
    Its apps and data stay; on again in 3 s. So **build first, then `$(tools/sim.sh)`** before each piece of work: one started before a build that waits is off when the build is done. "current state: Shutdown" from simctl means just this. What it has shut down: `~/.lunokod/sims/log`.
    With iOS 27.3 one is 9 GB by Activity Monitor's count right after the start and 13 after half an hour (most of it compressed; iOS 26.5: under 4), an emulator 4 to 5.
  - **Three at most are on together** in the copies, simulators and emulators (`MOST` there; the Mac's 36 GB: 3 × 5 to 9, two builds of 3, some 8 for the system and the agents). The next one waits in `sim.sh` or `android.sh`, ten minutes at most, then only for memory as before.
  - Changed the script: raise its `VERSION`, or an older one that still runs, from another copy, goes on in its place. Its rules: `python3 tools/sim-idle-check.py` (`tools/test.sh` runs it). To try it for real on one only: `SIM_ONLY=<id>` before `tools/sim.sh`, or it watches everybody's.
  - Starting one waits for room as a build does (4 GB), in an agent's session: give it a long timeout.
- A stand (scratch server, a built test program, films, pictures) goes into `$LUNOKOD_TMP`, not right into `/tmp`: Lunokod removes that folder after the task.

## A virtual Mac

`tools/vm.sh test [terminal|app|other|site]` makes a clean macOS on this Mac, without a window, tries the installation, updates, removing, the Mac app's first launch and connecting devices in it, with real clicks, and throws it away. Run it in the background; there's one
for everybody (`lunokod use mac-vm`, the script does it by itself). By hand: `tools/vm.sh up`. All about it: `docs/vm.md`.

## GitHub

`.github/workflows/check.yml`: `go vet` and `go test -race` of the server and the relay on Linux, and the app's Release build for the simulator. **Nothing starts it by itself**, only by hand: `gh workflow run check.yml --ref main`, then
`gh run list`, `gh run watch <id>`, `gh run view <id> --log-failed`. **It's for a release only**: `tools/release.sh --publish` wants it passed on the very commit (`docs/release.md`). The user, Dec 25: "why on earth do we need tests on GitHub now, if they
hold us up?" So a task doesn't start it or wait for it, unless it's about the check itself or a release. Till then it ran at each push, on macOS too; that went (a Mac there takes 5 to 15 minutes to be found, and the tests run on this one anyway).

**`tools/test-there.sh`: the server's tests with `-race` for a task's branch** (`.github/workflows/server.yml`, hgm-mezupq, Dec 31), instead of `tools/test.sh -race` on this Mac: 2 min 44 s from the command to its "ok", on three Linux machines, which are there in seconds. In the background, before merging, when what goes at once was changed.
It takes what's committed, pushes it as `check/<branch>` (public from then on, as main is), waits, prints what failed and removes the branch. Cut off (a restart of the server), start it again: a commit that has passed is told at once. What only macOS has (`platform_darwin.go`) it doesn't see: that's for `tools/test.sh` here. The app isn't built there: a Mac at GitHub takes up to 15 minutes to be found, and has 3 cores.
It ends within ten seconds of the run. If `gh` fails it says so each time, and gives up after six in a row. On Dec 31 it waited 13 minutes past the end: after a cancelled run of the same commit zsh's `${$(runs)%% *}` split the words, "<number> cancelled" was taken for the new run,
and the errors of asking about it went to `/dev/null` (hgm-rcut35). A command's output goes into a variable first, then `%%`.
Twenty jobs at once are free, so six tasks can do it at the same time.

GitHub's standard machines are free for a public repository, macOS too, without a limit of minutes (their billing page, Dec 25 and 31): never a `-large` or `-xlarge` one, which cost money there too. No secrets are in it, and none are needed: `ios/Local.xcconfig` is made from the example,
nothing is signed. The app wants Xcode 27: the machine is `xcode-27`, `macos-latest` still has 26. The actions are named by commit, not by tag.
"Not acquired by Runner" or a job cancelled after 15 minutes isn't a failure of ours: GitHub had no free Mac, `gh run rerun <id> --failed`.
All tests PASS and still FAIL at the end, "can't write testlog.txt: file too large" (Dec 25): a test had set a limit on the whole process, under which `go test`'s own log fell now and then. What changes the process (limits, signals) goes
into a child, as in `TestSaveHalfWritten`. Timers of the server's that outlive their test are put off in `TestMain` (`agLimitsAfter`).

## Linux

`tools/test-linux.sh [<regexp>]` runs the backend's tests on Linux in a container (Docker; about a minute, the first time more), 4 processes at once. With less than 20 GB free in Docker's disk a waiting task's copy is kept with its place (`diskLeft`), and what counts on the next task starting fails (`TestQuietWithLine`: "being done: [A], not [B]"). What needs macOS is skipped there, and what needs systemd or bubblewrap: for those a virtual machine, `docs/linux.md`, "Trying it".
One is unsteady on Linux and was so before the split (Dec 24, run alone, 6 at a time): `TestStenoLost` some 40%; on the Mac 0 of 40. A dictation left over by it can
fail `TestUpdateHangs` or another after it. So look at what fails, run it again by name. By itself `go test` only checks
that it builds (`TestLinuxBuilds`: `go vet` for amd64 and arm64, tests included). `TestPlatformKept` fails when something of macOS's, or the word "Mac" in a text, turns up outside `platform_darwin.go`
(use the const `computer`; `TestRussianComputer` wants the Russian for both).

Token usage and the limits' forecast. Run `python3 tools/stage-usage.py "$S"` (`fine` after it: all limits last) before the scratch server's first start, with `LUNOKOD_AGENTS=staged`. Pair the simulator, then `DoneStats/testUsage` with TEST_RUNNER_LUNOKOD_USAGE_RELAY pointing at its local relay. `LUNOKOD_RU=1`, `LUNOKOD_SHOTS`. `-demoScreen usage` opens it directly. `DoneStats/testLimits`, the same server: the limits in a chat of each agent, over the list and on the agents' lines; staged with `plain` (no forecast) also `LUNOKOD_PLAIN=1`. TestUsage* covers the meters, replay, shared tasks and silent news. TestParity's answer also checks the recorded total.
