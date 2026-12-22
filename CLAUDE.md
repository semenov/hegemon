# Hegemon (was Tower)

Experimental iPhone chat for Claude Code sessions on the Mac, a sibling of `~/Dev/hangar` (the
same E2E crypto; its own relay `wss://hegemon.semenov.ai` in `relay/`, which began as hangar's). If
it turns out well it may be merged into hangar. README.md has setup and the architecture; this file is what a new session needs to keep
working the way we have been.

Renamed from Tower on Dec 7 (the user asked; first the app and the folder). Hegemon now: the app's
name and icon, the Xcode project, target and scheme (`ios/Hegemon`, `HegemonUITests`),
`/Applications/Hegemon.app`, the folder `~/Dev/hegemon`. On Dec 8 the rest followed (the user
asked, though it meant pairing again: iOS kept showing "Tower" with the old icon on
notifications, cached per bundle id): the bundle id `ai.semenov.hegemon` (was `ai.semenov.tower`;
a new app to iOS, so a new keychain key, push topic and Mac app settings), `hegemon://` pair links
(`tower://` still opens the app), the command `hegemon` (`tower` a link to it), the launchd job
`ai.semenov.hegemon` (`hegemon install` replaces `ai.semenov.tower`), `~/.config/hegemon`,
`~/Library/Application Support/hegemon`, `~/Library/Logs/hegemon.log`. The first start moved the
old folders there (`moveFromTower`) and left symlinks at the old paths: chats and Claude's
memory name files by them. The Mac app keeps its key in `Application Support/ai.semenov.hegemon/keys`
(not `Hegemon/`: the disk ignores case, that's the server's folder). Still "tower": the relay's
volume on thor (`ship-tower-data`), `TOWER_*` variables, the Go module.
The relay moved to `hegemon.semenov.ai` on Dec 8 (`homebase rename`, homebase 0.9.0);
`tower.semenov.ai` was an alias of it for the switch (not a redirect: WebSockets don't follow
one) and was removed the same night (`homebase alias rm`); the Mac's config and the apps' saved
Macs move to the new address by themselves (`oldRelays`). Only this Mac deploys with homebase. Prose below still
says "Tower" for the whole thing.
## How we work

- The user tests on their iPhone. After every change that touches the app: build, check it in the
  simulator when it is visual, then install on the phone and launch it, and rebuild and
  reinstall the Mac app too (the user uses both; commands below), and commit. Tell the user it is installed and what to look at.
- Verify motion and layout from the simulator, not by guessing: screenshots, and for animations
  record video (`xcrun simctl io <sim> recordVideo`), extract frames with ffmpeg and measure
  positions frame by frame with PIL (numpy is not installed). This found several real bugs.
- Gestures (drags, swipes, pulls) can't be made with simctl: write an XCUITest in
  `ios/HegemonUITests` that drives them (`press(forDuration:thenDragTo:withVelocity:...)`), record
  video while it runs, and look at the frames. Values for the test go in as `TEST_RUNNER_<NAME>`:
  `TEST_RUNNER_TOWER_CHAT=<id> xcodebuild test -scheme Hegemon -destination ... -derivedDataPath build/sim -only-testing:HegemonUITests/ViewerGestures`
- Commit after each finished change, message in the existing style, with the attribution
  trailers the session gives.
  Then push (`git push origin main`, github.com/semenov/hegemon; the user asked, Dec 8).
- The real `hegemon serve` runs from launchd (the user asked, as hangar does): `make install` puts
  the command in `~/.local/bin/hegemon`, `hegemon install` wrote `~/Library/LaunchAgents/ai.semenov.hegemon.plist`
  (KeepAlive, at login; PATH taken from the installing shell, so Claude's tools find node, cargo),
  log `~/Library/Logs/hegemon.log`, config `~/.config/hegemon`, state `~/Library/Application
  Support/hegemon`, projects `~/Dev`. Never kill it on your
  own (sessions from the phone are its children, this one too); after a backend change run
  `make install`, and when the user asks for a restart, run `tools/restart-serve.sh` detached: it
  sends SIGUSR1, and the server waits until no chat has been busy for 3 s (at most 10 minutes),
  saves every chat, ends the Claudes and exits; launchd starts it again (`backend/shutdown.go`).
  SIGTERM saves and ends them at once. Before Dec 18 the script killed it after a fixed 30 s: a
  message sent in that second was lost (saves wait a second) and its Claude, in a session of its
  own (Setsid), answered on into nothing. A message the server took and Claude never answered
  shows "Not answered: the server stopped" after a start. Only kill test servers started
  with a scratch `TOWER_STATE` (check `ps eww <pid> | grep scratch`).

## Build and deploy

```sh
cd ios && xcodegen generate            # after adding files or changing project.yml
# simulator (iPhone, iOS 18+): BF984ED2-4F94-481B-8814-49C17566C708
xcodebuild -scheme Hegemon -configuration Debug -destination 'platform=iOS Simulator,id=<sim>' -derivedDataPath build/sim build
# the user's iPhone: 00008140-0011744E3EDB001C
xcodebuild -scheme Hegemon -configuration Debug -destination 'id=00008140-0011744E3EDB001C' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device 00008140-0011744E3EDB001C build/device/Build/Products/Debug-iphoneos/Hegemon.app
xcrun devicectl device process launch --device 00008140-0011744E3EDB001C --terminate-existing ai.semenov.hegemon
# the user's iPad (2018 iPad Pro 12.9"): 00008027-0018511C1E11002E, the same three commands with its id
# (registered Dec 10; a new device needs -allowProvisioningDeviceRegistration on the first build)
# the Mac app (Mac Catalyst, iPad idiom so the navigation bar stays in the window as on the phone)
xcodebuild -scheme Hegemon -configuration Debug -destination 'platform=macOS,variant=Mac Catalyst' -derivedDataPath build/mac -allowProvisioningUpdates build
pkill -f Applications/Hegemon.app; rm -rf /Applications/Hegemon.app && ditto build/mac/Build/Products/Debug-maccatalyst/Hegemon.app /Applications/Hegemon.app && touch /Applications/Hegemon.app && open /Applications/Hegemon.app
# (touch: ditto keeps the build's dates, and the Dock kept the Dec 7 icon cached by them)
# (that pkill -f also kills background jobs of the same shell command, their command line has the
# path in it: install on the phone in a separate command)
cd backend && go build -o hegemon . && go vet ./...   # then `make install` from the root for the real one
cd relay && go test -race ./... && homebase deploy      # the relay, to hegemon.semenov.ai on thor
```

The relay is deployed with homebase (`relay/homebase.toml`, files in the `/data` volume).
`homebase status --prod` / `homebase logs --prod` from `relay/`; `curl https://hegemon.semenov.ai/healthz`
shows connected Macs, phones and stored files.

Test setup without touching the real one: a separate server with its own state, paired to the
simulator, and messages sent from the Go test client.

```sh
S=<scratch dir>; cd backend
TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json nohup ./hegemon serve > $S/serve.log 2>&1 &
LINK=$(TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json ./hegemon pair --no-wait | grep -o 'hegemon://[^ ]*')
xcrun simctl launch <sim> ai.semenov.hegemon -pairLink "$LINK"          # pair the simulator
TOWER_E2E_LINK="$LINK" TOWER_SEND_CHAT=<id> TOWER_SEND_TEXT="..." go test -run TestSend -count=1   # or TOWER_SEND_PROJECT=<name> for a new chat;
# TOWER_SEND_IMAGE=<jpeg> attaches a picture and checks it comes back full size;
# TOWER_SEND_FILE=<path> (with TOWER_STATE) sends a file through the relay and checks the Mac saved it
```

Debug launch args (Debug builds only): `-pairLink <link>`, `-openChat <id>|draft:<project>`,
`-demoKeyboard YES` (opens then closes the keyboard, for recording), `-demoPaste <text>` (the pairing screen's field filled; the app must be unpaired), `-demoPicker YES` (keyboard,
then the attach panel, then closes it), `-demoAttach YES` (two generated pictures in the composer; `-demoFile YES` adds a text file,
`-demoSend YES` sends them with `-demoText <text>`), `-demoViewer YES` (opens a
message's picture full screen), `-demoCopy YES` (prints the
clipboard plain text and HTML for the last answer). `TOWER_DEBUG=1` on the server logs requests
and pushes.

UI tests that drive whole features (each needs `TEST_RUNNER_TOWER_CHAT=<id>`; with
`TEST_RUNNER_TOWER_SHOTS=<dir>` they write screenshots there to look at):
`AttachPanel` (opens the panel, holds a photo and screenshots the peek mid-press, picks three,
adds them), `ChatMenu` (on the phone opens the limits from the ring, then the session panel from the name, and presses Start fresh, which resets that
chat's Claude session; `TEST_RUNNER_TOWER_NO_RESET=1` stops after the panel), `ComposerMenu`
(the panel's Files button opens the file picker), `ViewerGestures`, `SavePicture` (opens the first picture in an answer, `![alt](path)`, and saves it to the
library), `MacFileLink` (opens a tool card's picture, then taps the last answer's first link to a
file on the Mac, `[name](path)`, and waits for Quick Look, or Tower's own `MarkdownDoc` for `.md`), `WriteCard` (opens the last Write card and
scrolls it into view), `PushTap` (with `TEST_RUNNER_TOWER_SHOTS`: writes `push-a|b|c` there, and the shell answers each
with `xcrun simctl push`: the open chat's push hidden, another's shown, a tap from the home
screen opens the chat), `StatusBarTap` (taps the status bar: the chat must not jump to its first message; `NoScrollToTop` turns that off, the user asked), `ModelMenu` (opens the composer's model menu, picks Sonnet, checks there is no "More models"), `CompactFold` (scrolls a compacted chat to the top, opens the summary, unfolds the earlier
history). The simulator's photo
library has sample photos; give the app access with
`xcrun simctl privacy <sim> grant photos ai.semenov.hegemon` (`reset` first if it was denied).

The scratch server reads chats at startup: to stage a state (say a big context), stop the
scratch server, edit `$S/state/chats/<id>.json` (`meta.context_tokens` and so on), start it
again. A scratch project needs its folder, `$S/projects/<name>`. `hegemon pair --no-wait` gives a
fresh link for every `TestSend`; an old one fails.

The Mac app pairs by pasting the link (no QR scanner there); it keeps its key in a file
(`~/Library/Application Support/ai.semenov.hegemon/keys`, 0600): a development build has no keychain
entitlement (-34018). There's no screen-recording or accessibility permission here, so to look
at it launch it with `-shot <png>` (Debug): it writes its window every 2 s (glass backgrounds
don't come out). Mac-only bits are under `#if targetEnvironment(macCatalyst)`: borderless buttons
(the Mac draws a bezel otherwise), the window's size limits, Stop on right-click in the list, and
`WideSplit` (the user asked; was MacSplit): the chat list as a sidebar beside the open chat; the list's `path`
binding there replaces the chat instead of pushing. The iPad uses it too when its width is
regular (full screen, a wide half), the phone's stack when compact; the chat keeps its phone bar
there, and the chat is a column of 820 pt as on the Mac (`readable()`; the pairing screen
`readable(560)`). The iPad turns every way, the phone stays upright
(`UISupportedInterfaceOrientations_iPad`); `WideChat` opens a chat in landscape
(`TEST_RUNNER_TOWER_HOLD=1` holds it 20 s for `simctl io screenshot`: XCUITest's own screenshot
of landscape comes out sideways and cut). The user's iPad is a 2018 iPad Pro 12.9" (3rd gen, A12X) on iPadOS 26, its last; the
simulator "iPad Pro 12.9 (3rd gen)" (iOS 26.5) is it. The app needs iOS 18 (ScrollPosition,
zoom transitions); an iOS 17 port was started for a 2017 iPad and dropped when it turned out
to be the 2018 one.
On the Mac the chat has its own header (`macHeader`) instead of the navigation bar, which turned
custom items into system buttons (a pill showed only "208k"). Since Dec 10 it looks as the phone's
bar (the user asked): the list button in a glass circle where Back is, `titleButton` (the name's
capsule) in the middle, `menu` (the ring or the balance coin) on the right; `SessionPill` is gone. Sheets get a
close button and Escape there (`macCloseButton`), since they don't swipe away. With the header
instead of the bar, the split view's "show the list" button is gone too: the header draws it
(`macSidebar` in the environment, Ctrl-Cmd-S). XCUITest clicks on
the Mac don't reach that header's pill (the user's real clicks do): for clicks there, launch the
app, let the user click, and read the log.
Return sends on the Mac, Shift- or Option-Return makes a new line. The text view takes Return
before onKeyPress, keyboardShortcut, UIKeyCommand and even UIApplication.sendEvent, so the
composer catches the "\n" once it's typed and reads Shift/Option from the keyboard
(`MacKeys`, GameController). XCUITest's synthetic Shift doesn't show there, so `ReturnSends`
checks only plain Return. Iterate on a test with `xcodebuild build-for-testing` once, then
`test-without-building` (no rebuild of the app and runner). UI tests run on the Mac too (`-destination 'platform=macOS,variant=Mac
Catalyst'`), but they share the app's settings: back them up (`defaults export ai.semenov.hegemon`)
before pairing it with a scratch server, and import them after.
Debug builds write a probe log on the phone, `Documents/probe.log` (`Log.probe`, and every
`Log.add`): the app's state, screenshots, the keyboard, the composer's focus, `hideKeyboard`
with its caller, scroll phases. The phone's own log needs root, so copy this one off:
`xcrun devicectl device copy from --device <phone> --domain-type appDataContainer
--domain-identifier ai.semenov.hegemon --source Documents/probe.log --destination /tmp/probe.log`.
It showed a screenshot hiding the keyboard is iOS 26's full-screen preview taking focus (and
giving it back), not Tower.
`-demoScroll YES` (Debug, Mac) scrolls the chat by itself after 6 s and logs frame times
(`log show --info --predicate 'subsystem == "ai.semenov.hegemon"' | grep probe`); run `sample <pid>`
alongside for a profile. A chat lays out only its last `ChatView.page` items ("Show earlier"
adds more): the stack isn't lazy, and an 83k-pt chat scrolled at ~40 fps with 1 s stalls.

## Credentials and signing

Where each key lives and what it can do (no secrets here; checked on Dec 8):

- Apple team `5453DCJL87` (`apns_team` in `~/.config/hegemon/config.json`). Signing is
  automatic (`-allowProvisioningUpdates`) through the Apple ID signed in to Xcode → Settings →
  Accounts. Registering a new App ID or capability needs that login: with "No Accounts"
  xcodebuild falls back to the wildcard profile, which has no push. After an Xcode update the
  session can expire; signing in again in the GUI wasn't always enough for the command line
  (censorship's `12-hiddify-client-build.md`): remove the account and add it back.
- App ids: `ai.semenov.hegemon` (push, development), `ai.semenov.hegemon.uitests`. The old
  `ai.semenov.tower` App ID is still registered, unused.
- `AuthKey_Y7LQW83QTG.p8`: the team's APNs key (push only), a copy in `~/.config/hegemon/`
  (0600; the original in `~/Downloads`). It is not an App Store Connect API key and can't sign
  or upload. The team has no App Store Connect API keys (Team Keys: none on Dec 8); making one
  is App Store Connect → Users and Access → Integrations, with its Issuer ID for
  `-authenticationKeyIssuerID`.
- The Mac's identity (its key pair for the relay) and the paired devices: `identity.json`,
  `devices.json` in `~/Library/Application Support/hegemon` (0600). `hegemon devices` lists
  them, `hegemon devices revoke <name|id>` removes one.
- The phone keeps its key in the keychain (service `ai.semenov.hegemon`); the Mac app in files,
  `~/Library/Application Support/ai.semenov.hegemon/keys` (a development build has no keychain).
- `~/.openai_token`: the user's OpenAI key, for dictation only (paid by the minute).
- The relay's host, thor, is reached with homebase from this Mac only (its SSH key);
  `homebase deploy` from `relay/` (the auto-mode classifier asks for the user's word first).

## Design (keep it consistent)

- One chat per project for now: the project name is the chat's name (no generated titles), and
  picking a project that has a chat opens it. Several chats per project would need git worktrees:
  offered on Dec 8 (tasks in worktrees, merged back) and declined by the user for now, too many
  assumptions: a project may have several git repositories, or none.
- Sketches (`backend/ideas.go`; called ideas until Dec 8, when the user picked "sketch" over
  scratch, errand, seed: something rough that may grow into a project. The code and the saved
  chats still say idea: `meta.Idea`, `"idea"` in the API, `idea/<name>` in folders.json,
  `draft:*idea`): chats for something to research or try before it has a name or a folder,
  and tasks on the Mac that belong to no project. New in the list starts one. Each is its own
  chat in its own folder named from the first message by DeepSeek Flash on OpenRouter
  (`sketchName`, ~1 s, $0.00005; 1-3 English words, `~/Sketches/mac-cpu-usage`; the user
  asked, Dec 11), the folder's name is the chat's (`sketches_dir`, `ideas_dir` read too;
  `moveIdeasToSketches` moved ~/Ideas there once, with Claude's files). Before that, made-up
  names (an adjective and an animal, purple-unicorn; Haiku's titles before those were long and
  cut off in the header): still the fallback with no text or no answer, and
  `renameRandomSketches` names those at startup (OpenRouter chats stay: opencode's session
  lives in the folder). `TOWER_NAME_LIVE=1 go test -run TestSketchNameLive -v` asks for a few.
  `~/Sketches/CLAUDE.md` tells Claude what these are. They're in the one list with the
  projects, by recency, marked with a scribble (the user asked: a section of their own below
  the projects put one in use under last week's project). "Make it a project"
  in the session panel moves the folder to `~/Dev/<name>` and Claude's transcript folder with
  it (`~/.claude/projects/<real path, non-alphanumerics as ->`), so the conversation goes on.
  Any chat can be renamed from its panel (`POST /api/chats/:id/rename`, the user asked): its
  folder in ~/Dev or ~/Sketches and Claude's files move the same way, so the conversation goes on
  (checked: Claude still knew a word from before); only paths Claude remembers are the old ones.
  `TOWER_SEND_IDEA=1` / `TOWER_SEND_PROMOTE=<name>` / `TOWER_SEND_RENAME=<name>` in `TestSend`; `-openChat 'draft:*idea'`.
- Project descriptions are Tower's own (`backend/describe.go`, ported from hangar;
  the user asked to drop the dependency): `descriptions.json` in the state folder, started once
  from hangar's file; the server describes projects without one with `claude -p --model haiku`
  an hour after start and every 6 hours, and a promoted idea right away; `hegemon describe
  [project...]` does it now. Folders with only dotfiles show "Empty project".
- The list (the user asked, Dec 8: chats piled up, projects without a chat had no place but a
  picker): every folder, with a chat or not (`ListEntry`: a chat, or a `ProjectRow` with its
  description). Recent: the pinned (on top) and those whose chat spoke in the last 14 days;
  the rest under "All projects · N", folded (`showAllProjects`); archived ones under
  "Archived · N" (archiving unpins: out of Recent too, the user asked). Sorted by the time the row
  shows (`ListEntry.active`): a chat's last message, not its folder's changes (they put a chat
  from 12 Dec above today's; the user asked, Dec 20); only a project without a chat goes by its
  files. The times are redrawn every minute (`RowTime`). Search in the list
  ranks (`ListEntry.rank`): name starts with it, a word of the name does, the name has it, a
  word of the description, a word of the last message (only at a word's start: "ho" found
  "iPhone" everywhere); "New project <name>" last (`SearchOrder` checks it), the only way to a new project. New
  (`NewButton`) starts a sketch at once (the user asked, Dec 16; before that it opened a panel
  with New sketch and New project, and earlier a system menu); `NewSketch` drives it. A row's menu (press and hold): Pin, Archive, About the project (`ProjectSheet`:
  description, Describe again, folder, Start/Open the chat, Pin, Rename, Archive, Delete; also
  the draft's info button). Pin and archive are the folder's (`backend/projects.go`,
  `folders.json`: the project's name or `idea/<name>`), copied into its chat's meta;
  `/api/projects/:name/{pin,archive,folder,rename,describe}`, `DELETE /api/projects/:name`
  (with a chat they act on it), `POST /api/chats/:id/pin`. `ProjectList` drives it
  (`TEST_RUNNER_TOWER_PROJECT=<chatless, unpinned project>`). A hangar-like "Running · N"
  section was tried and dropped (the user): Tower stops an idle Claude after a day (`reapIdle`,
  `idleFor`; 20 minutes until Dec 17, when the user asked for a day; opening the chat counts as use) and `--resume` loses nothing that matters, so whether Claude is up says little.
- Under the list, `ListBar` (the user's design, Dec 20, over drafts with the system's search
  field in one row with a plus, and at the top: the field with New floating above it covered two
  chats): two buttons in a row, search and New. Search widens into the field with the keyboard,
  New gives way to a close button; with nothing typed it closes by itself when the keyboard goes
  (a scroll). The field is always in the layout, or it can't take the focus in the same tap.
  Closing clears the query without animation (the found rows slid over the returning ones), and
  `containerBackground` paints what's behind the keyboard (it was black). The phone and the
  iPad; the Mac keeps `.searchable` and New at the bottom. `ListSearch` drives it
  (`TEST_RUNNER_TOWER_QUERY`, `TEST_RUNNER_TOWER_ROW`).
- OpenRouter chats (`backend/opencode.go`, `backend/gate.go`; the user asked, Dec 9: other
  models, the cheapest first; putting them into Claude Code through `ANTHROPIC_BASE_URL` was "a
  hack" to them). They run in opencode (Homebrew, 2.4.6 when built), its own agent: one `opencode
  serve` for all of them, started on first use with a random password, in our process group (it
  goes when launchd stops us), the key from `~/.openrouter_token` as `OPENROUTER_API_KEY`. A chat
  is an opencode session in its folder (`meta.engine: "opencode"`, `meta.session` its `ses_...`);
  its SSE events (`/api/event`) become our items in Claude's shapes (tool names and input keys
  mapped: shell→Bash, path→file_path; its question tool's forms → an AskUserQuestion card). The
  queue is explicit there (`inbox.delivered` with the id the prompt returned). The engine is
  chosen when the chat starts, by a model value `or:<OpenRouter id>` (`ocModels`: DeepSeek
  Flash, GLM Flash, MiniMax Flash (opencode's most used on OpenRouter, Dec 9), DeepSeek Pro, Kimi Pro, appended to `GET /api/models` with `engine`): the history lives
  in each agent (a new chat's menu is two items, Claude › and OpenRouter ›, the user asked). A
  chat's menu has its own engine's models and the other's in a submenu (the user asked, Dec 11;
  `backend/handoff.go`): picking one is confirmed, then the other engine starts a session of its
  own in the same folder, and the conversation since the last fresh start (from the last
  compact's summary, the latest ~48k chars: messages, answers, a line per tool step) goes to it
  as `meta.handoff`, a block before the next message (for Claude a separate text block, so its
  echo still matches the user's text). Checked both ways: each knew a code word and a file the
  other had made. `TOWER_SEND_SWITCH=<model>` in `TestSend`; `SwitchEngine` drives the menu. opencode has no auto mode (fixed
  rules; out of the box `allow * *`), so sessions ask for shell and outside-the-folder steps and
  the gate decides as Claude's auto mode would: DeepSeek Flash on OpenRouter, ~0.8 s and
  $0.00005 a call, its cost added to the turn; what it won't allow, or can't decide, is an ask
  card on the phone with its reason (the card names the model, not "Claude"). The gate gets the whole command from the tool item: opencode's permission resources are the command split at `&&` and `|`, and a bare `brew info` out of context looked worth asking about. Its job is narrow (the user, Dec 10): stop credential leaks and destructive
  or irreversible steps; web servers, on 0.0.0.0 too, and stopping the project's own processes
  go ahead. `TOWER_GATE_LIVE=1 go test -run TestGateLive` asks it about eleven commands. Not yet: pictures, rename/promote (they'd move the folder under the
  session), limits. Instead of the 5-hour ring an OpenRouter chat's button is `BalanceCoin`: a capsule with a coin and
  the dollars left (the user picked it from four drafts, after rejecting a tank filled against the
  credits ever bought: that total grows with each top-up, so the level meant nothing). The coin's
  color is the runway at this week's pace (`Balance.runwayDays`): mint two weeks or more, yellow
  less, pink under 3 days. Its panel (`BalanceSummary`, no bar: the user asked): what's left, large, how long it lasts, spent today, this week, this
  month, a link to add credits; the Mac's pill shows "balance". `backend/balance.go` asks OpenRouter (`/credits`, `/key`) at start,
  every 10 minutes and 5 s after an OpenRouter turn, sent with the list (`balance`). `OpenRouterChat` drives a new chat from the
  menu (`TEST_RUNNER_TOWER_PROJECT=<chatless project>`), `AnswerQuestion` picks an option on an
  open question card (`TEST_RUNNER_TOWER_PICK=<label>`).
- Compaction (`backend/compact.go`; the user asked: after a compact, show the new context, the
  old history on a tap): Claude's `compact_boundary` becomes a `compact` item, and its summary
  (not on stdout: read from the transcript, the user message with `isCompactSummary`) goes into
  `summary`. The app starts the chat at the last one, "What Claude remembers" (a few lines, all
  on a tap), with "Earlier conversation · N messages" above that unfolds the rest. Older
  "Conversation compacted" notices were turned into these at startup (`backfillCompacts`).
  The snapshot starts at the last compact too (the tower chat: 35 KB instead of 930 KB
  compressed), with `earlier`, the messages left on the Mac; the row fetches them,
  `GET /api/chats/:id/earlier?before=<item>`, as much as fits a frame.
- Models (`backend/models.go`; the user asked): the list is Claude Code's own, from its answer to
  `initialize` on stream-json (as the Agent SDK's supportedModels(); no model call), asked at
  startup and every 6 hours, kept in `models.json`, `GET /api/models`. The composer's menu shows
  it in Claude Code's order (`.menuOrder(.fixed)`): Claude's by name only (Default with
  "Opus 5.5" under it), the older ones left out (the user asked, Dec 11: no descriptions, no
  "More models"); OpenRouter's show only their prices, "$0.02 in · $0.20 out". The pill names the chosen model from it at once ("Sonnet 5.5"), then what
  Claude reports (`model_id`, cleared on a switch). `ModelMenu` drives it.
- Archive and Delete (`backend/archive.go`; the user asked, Dec 8), at the bottom of the
  session panel. Archive (`POST /api/chats/:id/archive`, `meta.archived`) hides the chat under
  "Archived · N" at the end of the list, unfolded in place (`ArchivedRow`); a message to it
  brings it back (archive state is the folder's now, see the list above). Delete first asks
  the Mac about the folder (`GET /api/chats/:id/folder`: path, size, uncommitted changes, commits
  on no remote) and says so in the confirmation; then `DELETE /api/chats/:id?trash=1` moves the
  folder to the Mac's Trash with `/usr/bin/trash` (Put Back works; the user chose the Trash over
  deleting for good) and the history to `chats/deleted/`; pictures, files and Claude's
  transcript stay. Only a folder right under ~/Dev or ~/Sketches can go (`trashable`).
  `ArchiveDelete` drives it (`TEST_RUNNER_TOWER_DELETE=1` deletes); `TOWER_SEND_ARCHIVE=1|0`,
  `TOWER_SEND_DELETE=1` in `TestSend`. ~/.Trash can't be listed from here (privacy), ask the user. Swipes on the list (the user
  asked, Dec 8): right pins, left archives (full swipe) or More (the project's panel, a sketch's too: `ProjectSheet(sketch:)`
  with Make it a project, `SketchMore` drives it; Delete stays there, with its confirmation); `ListSwipes` drives them (`TEST_RUNNER_TOWER_PROJECT=<a
  project with a chat in Recent>`; rows are `row.<name>`, buttons `swipe.pin|archive|more`).
  An earlier Stop swipe (shutting down an idle Claude) meant nothing to the user and was
  removed; a row shows a project's last message time instead of an "open" badge.
- Unread (`backend/unread.go`; the user asked, Dec 11): a chat whose answer ended after it was
  last read on any device (`meta.answered_at` > `meta.read_at`, unix ms; `unread` in the list)
  has a steady mint light (`Beacon.Mode.unread`, no pulse: that's working) and a brighter
  preview. The apps `POST /api/chats/:id/read` when a chat opens, when a `turn` item comes while
  it's on the screen, and when the app comes to the front with it open; sending a message reads
  it too. `backfillRead` counted all older chats as read.
- The chat's bar on the phone (the user asked, after Telegram): the name in a glass capsule with
  a second line, what Claude is doing or the context's size in its level's color; top right a
  round button, `LimitRing`, the 5-hour limit's ring with the percent inside. The name opens the
  session panel without the limits, the ring only the limits (`SessionSheet.Part`). The Mac's header is the same since Dec 10. The context is colored by `ContextLevel` from its size in tokens, not
  its share of the window: green under 100k, blue to 250k, yellow to 500k, red above, because
  every step re-reads the whole context (from the cache, at 5% of the input price on Opus 5.5,
  which has no long-context price tier), so a step's cost to the limits grows with the size.
  The thresholds are our judgement, not Anthropic's. The 5-hour limit: mint, yellow from 50%,
  pink from 80%.
- The pill opens the session panel, `SessionSheet` (the user wanted it more serious than a
  system menu): the model, meters for the context (ticks at the level boundaries, a note per
  level), the 5-hour and the weekly limit with when they reset, Compact (sends `/compact`) and
  Start fresh (confirmed; `POST /api/chats/:id/reset`: a new Claude session in `meta.session`,
  a `fresh` item, and the history above it folds as above a compact: "Earlier conversation · N",
  the snapshot starts there too; the user asked). A `/clear` typed in the chat is followed too.
  Older "New session" notices became `fresh` items at startup (`backfillFresh`). What the session has cost
  (`tallySession`, the user asked, Dec 10): the answers' own costs since the last `fresh` item,
  through compacts (a compact goes on in the same session, and its summary was paid for), not
  reset by a model switch or a restart; `meta.session_cost|turns|since`, recounted when a turn or
  a fresh item is put and at startup. The panel's "This session" (≈ and "at API prices" for
  Claude, whose subscription pays; real money for OpenRouter); each `fresh` item keeps what the
  session above it cost (`cost_usd`, `turns`), shown under "New session". `TestTallySession`. Where the numbers
  come from: the context from Claude's last message usage, the window from the result's
  `contextWindow` (remembered per model; at startup the context is read from Claude's
  transcript, `backend/context.go`), the limits from `rate_limit_event` (kept in `limits.json`
  across restarts).
- Unsent text (`Drafts` in ChatView.swift; the user asked, Dec 11): what's typed in a composer
  is kept per chat (`new:<project>` for a new chat) in UserDefaults on every change, put back
  when the chat opens, cleared on send. Text only, not pictures or files. `DraftKeeps` checks it
  (`TEST_RUNNER_TOWER_PROJECT=<the chat's name>`).
- Quick replies (`backend/replies.go`, `Views/QuickReplies.swift`; the user asked, Dec 18:
  Claude's closing questions took typing): Claude gets `--append-system-prompt repliesPrompt`,
  so a message ending with a question that takes a short answer ends with a list whose items start
  with an arrow, `- → Yes, restart it` (the user picked it, Dec 22, over a plain list, which can't be
  told from an ordinary one, and a line in italics: the same chat is read in Claude's own clients,
  where the ```` ```replies ```` block used until then was an ugly code box; old chats still have
  it and it's still read; `splitReplies` and `QuickReplies.split` are the same parser). The apps hide the list (`MarkdownView`, also while it streams, and
  in the copied answer). The answer's last paragraph, the question, is set apart
  (`QuestionBlock`: medium, 17 pt, a little above the text (19 semibold was too big and bold), the gradient bar beside it) until the next message, then it's ordinary text again (`isLastWord`; the user asked, Dec 22: old questions got in the way), and while that answer is the
  chat's last word and Claude is idle the lines are buttons under it (`ChatModel.repliesLive`):
  gradient-filled with dark text, one per row on the right, like your messages (two in a row and one under looked uneven) (the user picked a draft with outlined pills, then asked for
  bright ones, found them too bright, saw three calmer tones and kept these; a card and bubble-style drafts lost; `-demoQuestion YES [-questionStyle 1|2|3]`).
  A tap sends the line. A request to do something and report back ("install it and tell me")
  gets the same (the user asked): "Done", "Still broken". The prompt asks for the question or
  request last, right before the replies (once a remark came after it and got set apart); a "?"
  check was tried and dropped, since requests have none. When the last block isn't a paragraph
  the buttons go under the answer alone.
  `splitReplies` keeps it out of the list's preview and pushes. Claude chats only: opencode's
  prompt API has no system text. Claude Code records the
  system prompt with a conversation's first request and resumes with that record until a compact,
  so a changed `--append-system-prompt` doesn't reach old chats: `promptRev` and `repliesNote`
  send the change once before their next message. `TestSplitReplies`, `TestSplitArrows`; `QuickReply` taps one
  (`TEST_RUNNER_TOWER_CHAT=<a chat whose last answer has them>`).
- Secrets (`backend/secrets.go`, `Views/SecretSheet.swift`; the user asked, Dec 22): the plus,
  Secret, Paste (attached at once; typed, with Add), and the message says what it is ("the token from
  Telegram"): no name to type, the user didn't want one. On the Mac app: right click on the plus. The value goes beside
  the text (`secrets` in the message, end to end encrypted as the rest) into
  `secrets/<id>.json` in the state folder (0600; not the Mac's keychain: its dialogs would wait on
  the Mac), the chat keeps only the ID (`Item.secrets`), Claude gets `secretsNote` with the ID, names it
  and uses it by `hegemon secret run NAME -- command`: an environment variable, `•••` in the output
  (`redactor`: also in pieces, base64, URL-escaped). `secret write NAME .env` only where git ignores
  the file; `list`, `rm`, `name --replace`. A secret belongs to the chat's folder and moves with a
  rename (`moveFolder`); deleting a project leaves its secrets. `secretsPrompt` (new chats, old ones after a
  compact) tells Claude of them. It stops leaks by accident, not a Claude set on reading the file.
  Talked over and not built: a card when Claude needs one, a list in the project's panel, asking before each use, a
  warning when a message looks like it has a key in it. `TestSecrets`, `TestRedactor`;
  `TOWER_SEND_SECRET=<value>` in `TestSend`; `SecretAttach` drives it (`TEST_RUNNER_TOWER_SECRET`).
- Chats that keep to their project (`backend/focus.go`; the user asked, Dec 22: this chat drifted into
  another project's work unnoticed, and choosing between a compact and a reset was theirs to do).
  `focusPrompt` tells Claude, before real work that belongs elsewhere, to offer to move it ("Move it to
  X" / "Do it here"; quick questions it just answers), and in a long chat (over 100k tokens:
  `longNote` goes before each message then) to offer a fresh start for a new task, not for a follow-up.
  Both only after the user's tap, both by a command with the task on stdin: `hegemon handoff
  <project>|--sketch` sends it to that chat (made if there's none) as a message with `from`, "Moved
  from X", and leaves a link here (a notice with `chat`); `hegemon fresh` starts a new session with the task when
  the turn ends (`freshTask`, `runFresh`; Stop or another message calls it off, running background tasks refuse it),
  after Claude has put what matters in the project's notes. The commands reach the server through
  `local.sock` in the state folder and know their chat from `HEGEMON_CHAT`, set for each Claude.
  `hegemon projects` lists where things can go. Claude chats only; an OpenRouter chat can receive a task. Agents (a coordinator in ~/Dev, side
  chats that only read) were talked over the same day and not built. `TestHandoff`, `TestFresh`;
  `MovedLink` taps the link (`TEST_RUNNER_TOWER_CHAT=<a chat a task was moved from>`, `TEST_RUNNER_TOWER_TO=<the other's name>`). To see the offer for a long
  chat on a scratch server, set `meta.context_tokens` in its file as above.
- Pictures pasted into the composer (`Views/PasteImages.swift`; the user asked, Dec 18): the
  TextField's UITextView pastes text only and offers no Paste for a picture alone, so its
  `paste:` and `canPerformAction` are swapped once at launch for every editable UITextView; with
  pictures on the clipboard Paste posts them and the focused `Composer` attaches them (up to 4),
  otherwise the original runs. Cmd-V on the Mac too. `PasteImage` checks a picture and plain text
  (no server needed).
- The composer at rest (one row) has 44 pt buttons, 36 with the keyboard up, and while it's empty
  no Send: the mic is alone at the right edge, easier to hit (`showSend`; the user asked, Dec 22),
  in the gradient (`micBright`) until there's something to send.
  Focus, text, attachments, dictation, or Claude working (Stop) bring it in, and the mic moves left.
- The composer's plus opens `AttachSheet` (the user wanted it more serious than a system menu, with
  the latest photos right there): a strip of the last 40 library photos (tap to pick, numbered in
  order, up to 4 per message), Files, Photos (the system picker) and Camera; press and hold a photo to see it whole only while the finger is down (`PeekArea`/`PeekOverlay`, UIKit over the window; the user didn't want a context menu). The panel goes
  first, then the picker it asked for opens (`afterAttach`, one sheet at a time).
- The picture viewer (`ImageViewer`) closes with a swipe down or up. Down is the system's zoom
  transition's own gesture; it has none for up, so `ZoomView.lift` is ours (the user asked,
  Dec 20): the picture follows the finger, and past 120 pt or with a flick `dismiss()` takes it
  to its thumbnail. Not while zoomed in: there a drag pans. `ViewerGestures` drives both.
- Dark graphite, not black: ground `#161618`, surface `#212125`, raised `#2C2C31`, user bubble
  `#2E2E34`, code background `#0F0F11`. Colors: mint `#5CF2CF` (alive/working, bullets, list
  numbers), violet `#9D8CFF` (project names, glow, quote bars), pink `#FF6BA8` (waiting for you),
  link blue `#79B8FF`, inline code lavender `#C9B8FF`; green, yellow and red only for the
  context levels and errors. Mint→violet gradient (`Theme.aurora`) only
  on primary buttons. All in `Views/Theme.swift`.
- Fonts: Exo 2 for everything, JetBrains Mono for code (OFL, `ios/Hegemon/Fonts`, registered via
  `UIAppFonts` in project.yml). All sizes go through `Fonts.scale` (1.12; 1.25 on the Mac, which draws the app at 77%): use `.ui(size)` /
  `.code(size)` and `Fonts.ui/italic/code`, never `.system`.
- Motif: the tower beacon (`Beacon` in Theme.swift). The icon is rendered by
  `swift tools/Icon.swift ios/Hegemon/Assets.xcassets/AppIcon.appiconset/icon.png`: a bold flat
  monogram, black on mint, an H whose bar is a diamond touching the posts, a mint facet in its
  heart. The user picked it from five directions (`tools/icon-drafts`: `swift Drafts.swift` writes
  them and a sheet to /tmp/icons), after rejecting as cheap or "way off": glossy glass columns, a
  1970s sci-fi poster (noise on the home screen), a white bubble with a crown. Show options side
  by side with a home-screen-size row, and let the user pick, rather than iterating on one guess.
- Streaming should feel smooth: text is revealed on a CADisplayLink (`FrameTicker`, 120 Hz,
  `CADisableMinimumFrameDurationOnPhone`) by time, with a fading newest edge (`ItemBox.fade`,
  `Prose.applyFade`); the chat follows growth with a spring and stops following while the user
  reads above.

## Things that bit us (don't undo them)

- Composer and keyboard: the chat and draft screens `ignoresSafeArea(.keyboard)`; `Composer`
  lifts itself by `keyboard` from `keyboardWillChangeFrame`, animated with `.keyboardOpen`
  (fitted to the real keyboard) and `.keyboardClose` (the same curve reversed, which the user
  asked for). The state change must be in `DispatchQueue.main.async`: inside the keyboard's
  animation block UIKit takes it over. `expanded` (two-row composer) changes in the same
  transaction, or it re-animates the position on another curve.
- A view removed with a transition fades where it was instead of moving with its parent: keep
  such views in the layout and fold them (the model pill in the composer).
- Answer prose is one UITextView (`RichText`) per run of prose blocks so selection spans
  paragraphs and lists; code, tables and quotes are separate views. Quotes are parsed
  recursively (`MD.Block.quote([Block])`). Bullets are a drawn `●`, so `PlainCopyTextView.copy`
  writes plain text ("• ", "1. ") and HTML (`Clipboard.render`) to the pasteboard.
  A selection can't span the separate views, so the answer's footer has a copy button (the user
  asked): the whole answer's prose items, your message to the footer, as Markdown
  (`answerMarkdown(endingAt:)`), code keeping its fences, so it pastes whole into another chat.
  A tap on `inline code` copies the whole span (the user couldn't select it: a long press picks
  one word, a path breaks at every slash): `.inlineCode` marks it in Prose, `PlainCopyTextView`
  flashes it mint with "Copied", as Telegram does with monospace. `CodeSelect` drives it
  (`-demoTables YES -demoSelect YES`; `xcrun simctl pbpaste <sim>` shows what was copied).
- Models.swift uses explicit CodingKeys: a snake_case decoding strategy would rewrite the keys of
  tool-input dictionaries.
- The relay frame limit is 4 MB; Relay.swift decrypts each frame once (the nonce counter is
  strict).
- Times: a tool card shows how long it ran (`duration_ms`, counted on the Mac from the moment
  its input is complete; live after 3 s). Every message has its time under it (your bubble;
  the answer's footer: time · duration · cost; the cost is that answer's own, from the result's
  `model_usage_since_last_result`: `total_cost_usd` is the session's running total, restored on
  `--resume`; `fixTurnCosts` and `fixResumedCosts` redid the saved chats once), and a quiet day label ("Today", "Yesterday",
  a weekday, a date) sits above the first message of each day (`TimeStamp` in ChatView.swift). Inside an answer,
  a step that ends a minute or more after the last time shown gets its end time under it. Times
  are always under what they belong to (the user asked for one place).
- Code colors (`Syntax.swift`): our own small tokenizer per language family, no grammars; unknown
  languages stay plain. Code is drawn by `CodeText` (a UITextView with an NSAttributedString),
  not a SwiftUI Text: building an AttributedString was ~10x slower (13 ms for 8 KB), and code that
  streams in is colored again every frame.
- Tables (`Views/Tables.swift`; the user picked A+B from three drafts, Dec 11: they were cut off
  with "…" in a sideways scroll, inline code bigger than the text): up to four columns a table
  fits the answer's width (`ColumnsLayout`: narrow columns take what they need, the rest share
  and wrap, never below their longest word); wider, or when its words don't fit, a card per row
  (the first cell its title, the others under it with their column's name). `-demoTables YES`
  (Debug) shows samples. Each cell is a text view like the prose's (`RichText(hugs:)`; the user
  asked, Dec 20: a SwiftUI Text can't be selected), so a selection stays in its cell, and a tap
  on `code` copies it. Parsed cells and their longest words are cached: a streaming table is
  drawn again at every step (`-demoStream YES` prints the step times, ~6 ms for 25 rows in the
  simulator). `TableSelect` drives it; a UI test that reads the clipboard itself hangs on iOS's
  paste question, so the shell reads it (`simctl pbpaste`).
- Thinking: while it streams the status line says "Thinking"; the thinking row only appears with
  text, without its own header, and becomes "Thought for N s" after.

- Adding the earlier part above ("Earlier conversation", "Show earlier"): the scroll doesn't
  keep its bottom by itself (`defaultScrollAnchor(.bottom)` is only for the start), and
  scrolling to the old top item jerked (the user saw it). Now: no insert animation (`quiet`),
  and when the content height changes the offset moves by as much (`keep`, `ScrollGeo`).
  `scrollTo(y:)` counts from under the bar, the geometry's offset from the screen's top: add
  `contentInsets.top`. `CompactFold` with a recording checks nothing moves.

- Queued messages (`c.queued`, the "queued" label): Claude echoes a message back when it takes
  it (`--replay-user-messages`), but one folded into a running turn (the transcript's
  `queue-operation: remove`) may not be echoed. Taken in order, that left every later message a
  step behind and the last "queued" for good: after each answer the chat went back to Thinking
  and was never reaped (gallant-mole, a day, Dec 9). Now an echo is matched by its text
  (`markSent`), an answer that ends with messages queued and then 20 s of nothing from Claude
  settles them (`settleQueued`), and at startup a queued message with an answer after it is
  "sent", not "failed". `TestQueuedSettles` (under `-race` it fails on its own
  cleanup, `stateDir` put back while a save runs; not a bug of the server).

- Background tasks (`backend/background.go`; the user asked, Dec 11): Claude Code reports what
  it runs with `run_in_background` (commands and agents) as system events on stream-json:
  `background_tasks_changed` (the list), `task_started` (with the tool_use id and
  `is_backgrounded`: a subagent's foreground commands are tasks too, and aren't shown as
  background), `task_progress`, `task_updated`, `task_notification` (status, summary, output
  file, duration; an agent's report). The card keeps a timer while it runs, then gets the
  output's tail (or the report), the real duration, "exit N" in red or "stopped". The name's
  second line keeps the context and adds a mint timer with the count (the user wanted the
  context to stay), the list row the same timer; the session panel lists them
  with Stop (`POST /api/chats/:id/stoptask` → the control request `stop_task`). `reapIdle`
  leaves Claude up while any runs (it used to stop it while monitors ran).
  A task ending while Claude is idle leaves a notice before the answer Claude starts by itself;
  a turn that says nothing is `quiet` (no footer, no push, not unread; its cost counts).
  Claude is told to use it (`backgroundPrompt`, appended to the system prompt; the user asked,
  Dec 20): anything it expects to run over two minutes goes to the background with readable
  progress (unbuffered, no `| tail`), the turn ends so the user can chat, and asked how it's
  going it reads the output. Claude chats only. A restart doesn't wait for background tasks
  (`waitIdle` looks at turns): check for running ones before asking for it.
  `TestBackgroundTasks` replays a real stream (`testdata/background.jsonl`); `BackgroundStop`
  drives the panel (`TEST_RUNNER_TOWER_CHAT=<a chat with a task running>`).

- Files linked in answers (`[name](path)`) open in Quick Look, except Markdown: `MarkdownDoc`
  (MacFiles.swift) shows it as answers are, with soft line breaks (`MD.parse(softBreaks:)`;
  answers keep theirs, Claude puts them there on purpose).

- Push notifications (`backend/push.go`, `Net/Push.swift`): the Mac sends them to APNs itself
  (no relay) with the team's APNs key, `~/.config/hegemon/AuthKey_<key id>.p8` (picked up within a minute, no restart; the team key `Y7LQW83QTG` from `~/Downloads`; an APNs key, not an App Store Connect API key: the team has none, so signing a new App ID needs Xcode signed in to the Apple ID), and `apns_team` in the
  config; `hegemon push-test` checks it. The phone gives its token on every connect
  (`POST /api/push`, kept per device in `devices.json`; "sandbox" for Debug builds). Sent when an
  answer ends (not after Stop), when Claude waits for you, and when it stopped unexpectedly; the
  text is a plain preview, the project and the start of the answer (the user chose that over an
  encrypted one). The open chat's own pushes don't show while the app is in front; a tap opens
  the chat. The delegate uses the completion-handler methods: the async ones crashed on a tap.
  Not on the Mac app; the entitlement is only for `iphoneos`, so the simulator gets no token
  (`xcrun simctl push` still works, `PushTap` drives it).

- Dictation (`backend/dictation.go`, `Net/Dictation.swift`, the mic in `Composer`): the phone
  streams 16 kHz PCM in 0.15 s pieces (`POST /api/dictation/:id` {offset, audio}), each
  answered with the text so far. The Mac gives them to GigaAM v4 (`backend/dictation_giga.go`, the
  user asked, Dec 22): Sber's model, free, on this Mac's graphics chip, in a Python process
  (`dictation_giga.py`, ~2 GB, 4 s to start, loaded with the server, ended after 3 idle hours),
  installed by `tools/giga-setup.sh` into `gigaam/` in the state folder. It was compared on the
  user's own 21 recordings of that day (10 min): words ~0.5 s after they're said and never
  rewritten (OpenAI ~1.0 s), the text about as good as OpenAI's; its weak spot is English, written
  in Russian letters ("Лайф Транскрайб от Опен Аай"), which `gigaTerms` / `fixTerms` puts right: add
  what turns up. When it fails, Whisper goes on. ElevenLabs' Scribe v3 Live ($0.22 an hour) lost: it
  rewrites all the time and writes every "э-э-э"; with `no_verbatim` it drops real words. Soniox
  ($0.12 an hour) wasn't tried: its least top-up is $10. `"dictation"` in the config: empty is
  GigaAM, `"openai"`, `"whisper"`. `TestGiga*` run against a stand-in process; for the real one give
  `TestDictation` a scratch `TOWER_STATE` with `gigaam` linked there.
  With `"dictation": "openai"` (the default for a few hours on Dec 22) they go to OpenAI's
  `gpt-live-transcribe` (`backend/dictation_live.go`; the key in `~/.openai_token`, $0.017 a
  minute): words come as they're said and shown ones are never rewritten, "commit" and "Claude"
  come out in English. Only the audio, a fixed word list (`liveTerms`) and a fixed prompt (`livePrompt`: finish sentences with a full stop) go there: the user said
  not to send the chat's hints (`chatTerms`), so never add anything from a chat. On any failure
  (no network, no money, a dropped connection, no final text in 8 s) the same dictation goes on
  with Whisper, below, from its start; the log says which one did it. **Tests don't spend money on OpenAI** (the user asked, Dec 22): under `go test` and on
  a scratch server (`TOWER_STATE` set) dictation is Whisper's (`mayPay`). Only when OpenAI's
  dictation itself is being worked on, set `TOWER_DICT_OPENAI=1`, on short clips, and say what it
  cost. `TestLive*` run against a fake server, for free; `TOWER_DICT_URL=ws://127.0.0.1:1` checks
  the fallback; give `TestDictation` a
  scratch `TOWER_STATE` (with `models` linked there), or its clips land in the real archive.
  Quiet isn't sent to either live model (`backend/dictation_gate.go`; the user asked, Dec 22): their TV was
  written down as their words when they stopped to think. Their voice is at -30...-45 dB, the TV at
  -57...-68, the line at -50 (`"dictation_gate"` in the config); 0.3 s before a voice and 0.8 s
  after it go too, then 1 s of pure silence (the model writes a word ~1 s after it's said, and only
  while sound comes: the last word before a pause stayed out until the next one, and the user said
  it twice), the first 0.2 s doesn't open it (the tap clicks, as loud as a voice), and with no
  voice at all everything goes at Stop. A word missing? Look at its loudness in the kept recording
  first: "Это было интересно" turned out to be the TV's. `TestVoiceGate`.
  Every dictation is kept (`backend/dictation_log.go`; the user asked, Dec 22): the original audio
  and a .json (text, engine, seconds, what OpenAI billed, our cost count) in `dictations/<day>/` in the state
  folder, dropped ones too; `hegemon dictations [days]` sums up the days. ~2 MB a minute, never
  deleted. Real recordings to try settings on: that costs the user money, ask first.
  From a word said to a word shown (measured Dec 22): the model ~1.0-1.3 s after the word's end
  (the user's own four dictations: 1.04 s), the pieces' step half of itself each way (it was 0.5 s, now 0.15),
  the relay ~33 ms there and back from the Mac; typing lasts as long as the usual gap between bunches.
  Tried and not taken: `delay: low` (0.3 s sooner, the first word 0.4 s, but new mistakes on the
  user's recordings: "So есть получается" for "То есть получается"), and a connection to OpenAI
  opened ahead (it takes 0.75 s, but the model catches up with the backlog: 0.15 s gained).
  The phone logs its round trips after each dictation (`probe.log`: "dictation: N pieces").
  Whisper: the Mac runs whisper.cpp's `whisper-server` (started on demand
  on port 8188, stopped after 15 idle minutes; the model, large-v3-turbo q5 as in
  `~/Dev/voice-assistant`, in `~/Library/Application Support/hegemon/models`), forced to Russian.
  Past 20 s it commits a part at the quietest moment, so a pass re-reads only the tail. The hint
  (`chatTerms`) is the chat's code words, written as a sentence: as a bare list, Whisper copied
  it and wrote everything in lowercase without full stops. The microphone starts before the Mac
  answers (nothing lost to the round trip). The composer's box itself becomes
  the dictation (`DictationText`, `DictationStatus` in `Views/DictationPanel.swift`): large text in
  place of the field, a row with the cross, the voice's
  bars and time, Stop and Send. In the field as it was, it was hard to see; a panel over the empty
  field looked silly (the user, Dec 22). The words go where the cursor was when the mic was tapped,
  or replace the selection (`Splice`, the user asked, Dec 22; `FieldCursor` reads UITextView's own
  range, SwiftUI's TextSelection keeps stale indices), the text around shown dimmer; there, in the
  middle of a sentence, a Russian word loses its capital (unless only the capitalized form is in
  iOS's dictionary: a name) and the words their last full stop. At the end of the text they go in as
  heard. `DictationPanel/testCursor` and `testSelected`. Stop puts the text into the field, the cross drops it; what's heard is kept in `Drafts`
  meanwhile. A bunch of words is typed out letter
  by letter, evenly (`Typing`; the user asked: whole bunches came in jerks), starting at once; a
  correction takes the old text's place with no effect. Whisper re-reads up to 20 s
  at every pass and rewrote finished sentences (stop to comma, Russian to English and back), so
  each reading is laid over the shown text (`SteadyText`, in the app): the last 3 words and new
  ones at once, further back case and punctuation never change and another word needs 3-5 readings
  in a row; Stop gives Whisper's own final text. It types in an overlay on a box of
  a set height: in the layout, each frame measured the composer's field again (6 fps with a long
  text in it). Tried the same day and taken back (the
  user: it jumps, then: it's slower too): words as views that glide and flash mint, and showing
  only what two readings agree on (~0.7 s later).
  The panel's text isn't a
  ScrollView: following growing text, it left the last line cut in half; the layout holds the
  bottom and a drag pulls older lines back. After a part is committed the Mac answers with the
  text from before it (`settling`) until the tail is read again, or the last lines vanished for a
  moment. `DictationPanel` drives it (`TEST_RUNNER_TOWER_WAV=<16 kHz mono wav, 25 s or more, a
  plain 44-byte header>`; `say -v Milena -o` makes one silently). Recording stays in
  `.measurement`, iOS's least processed: Apple's voice processing with Voice Isolation was tried
  (a371fe1, 7a2ff2e; the user asked, Dec 22) and taken out, it picked up a YouTube video the plain
  microphone left alone (likely its automatic gain raising quiet sounds between words). The Mac app needs the audio-input entitlement
  (hardened runtime, `HegemonMac.entitlements`). `-demoDictate <s> -demoDictateFile <wav>` (Debug)
  dictates a file in the simulator; don't play test audio through the speakers (the user hears
  it). `TOWER_DICT_WAV=<wav> [TOWER_DICT_CHAT=<id>] go test -run TestDictation -v` streams one
  through the server at real pace.

## Ideas not done yet

Dictation and voice, talked over on Dec 22 (prices of that day; the user is happy with how it
works, not with the price: about $4 a month at 8 minutes a day, before quiet was left out):

- A second pass after Stop with OpenAI's `gpt-transcribe` over the whole recording ($0.0045 a
  minute more): better full stops, 1-2 s of waiting, the text may change once. The user: not for
  now. It's on OpenRouter too (`/api/v1/audio/transcriptions`, finished recordings only), with
  others (Voxtral, Scribe); the live model isn't. The cheaper kind, Whisper live and
  `gpt-transcribe` at the end, brings the jumping text back.
- `gpt-live-transcribe` settings not tried: `noise_reduction` (near_field, strength 0-1). It bills
  the seconds sent, returns no price, and never corrects what it wrote. A full stop after a pause in
  mid-thought is sometimes missing; the prompt helped a little at most, and the user let it be.
- A pause button.
- The phone straight to the Mac over Wi-Fi, past the relay: a round trip is 0.10 s now, so nothing
  for dictation; it would help with large files, and at home when the relay is down.
- Claude's answers read aloud: a play button under an answer, without code and tables; iOS's own
  voices first (free). OpenAI's read-aloud models (`gpt-4o-mini-tts`, `tts-1`) shut down on
  Jan 6, 2027; `gpt-realtime-2.1-mini`, their replacement, converses and may reword.
- Talking to Claude hands-free, `gpt-live-1.2` as the voice ($0.05 a minute): a large project, and
  what Claude says would go to OpenAI.

Importing hangar/terminal sessions. A warning when Claude's login on the Mac runs out: the
result event's `credential_expires_at` doesn't predict it (it said 2026-12-10T17:38Z on Dec 5, the
login ran out on Dec 7, "Login expired · Please run /login"). After the new login the keychain's
`Claude Code-credentials` has `refreshTokenExpiresAt` 2027-01-05T21:23Z (the access token itself
lasts hours and refreshes). Catching that error and pushing "log in on the Mac" would be surer. Offered and not
taken up yet: confirming before deleting a chat, and a "Deleted" section to bring chats back
from `chats/deleted/`.
