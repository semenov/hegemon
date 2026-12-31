# Hegemon (was Tower)

Experimental iPhone chat for Claude Code sessions on the Mac, a sibling of `~/Dev/hangar` (the
same E2E crypto; its own relay `wss://hegemon.semenov.ai` in `relay/`, which began as hangar's). If
it turns out well it may be merged into hangar. README.md has setup and the architecture; this file is what a new session needs to keep
working the way we have been.

Was called Tower until Dec 7: "Tower" and "tower" in the notes, `TOWER_*` variables, the Go module and
the relay's volume mean this project (`docs/history.md`).

## One way of working

Convention over configuration (the user, Dec 25: "we simply have projects… one working folder, and all the rest super simple: started it and off we go. Most settings
should be predefined, we'll change them for everybody at once, so that one can't tune them"). Every task keeps to this:

- One working folder, `~/Dev`; what's in it are the projects. A project has one chat, which is its manager; the work goes by tasks.
- **A project lies right in the working folder and has git in its own folder: then its tasks go in parallel**, each that changes files in a copy of the project (a git worktree), always, also with one at a time; the user picks how many, 1 to 12. No git
  there, for whatever reason (repositories deeper in it don't count): one after another, in the folder itself. A restriction on purpose (the user, Dec 25: "the project has to lie on the top level and have git, to be able to work in parallel. That's
  the restriction we have"): the app sees which it is by itself, and no ways around it are built for other layouts. New projects get git at once; old ones without it stay as they are (`docs/projects-list.md`, In copies).
- Beside the projects there are only **topics** (the user, Dec 26): light chats to ask or talk something over, with a folder nobody has to know of, no git, no tasks, no settings. What needs more becomes a project; a topic never grows into a small one (`docs/topics.md`).
- Circumstances (no agent, a sign-in that ran out, one project only) the app finds out itself, and shows them only to those who have them.
- **No setting for taste, no question "what if it's otherwise for somebody", no step at the first launch that one can begin without.** Choose the behavior, put it in the code; it changes for all at once.
  What the settings have, and what's fixed with which value: `docs/projects-list.md`, Settings.

## Notes by topic

This file is read at the start of every session, so it's kept short. The rest is in `docs/`, with the
reasons, what the user chose or turned down, and what broke before. **Read the topic's file before
changing anything in it**, and search `docs/` when something looks odd: it may be on purpose.

- `docs/testing.md`: a scratch server and the simulator, the check on GitHub, `TestSend`, `-demo...` arguments, each UI test and its variables, the phone's probe log, frame times.
- `docs/vm.md`: the virtual Mac, a clean macOS for trying the installation, updates, the Mac app's first launch and connecting devices: `tools/vm.sh test`, held by `hegemon use mac-vm`.
- `docs/mac-ipad.md`: the Mac app and the iPad (sidebar, the tasks as a third column, header, Return key, screenshots, UI tests there).
- `docs/chat-ui.md`: the chat's bar and session panel, composer and keyboard, quick replies, attachments, pictures, answers, code, tables, times, scrolling, search in a chat.
- `docs/inbox.md`: the inbox: questions, permissions and notices from all projects, what a question has to say, comments under questions and tasks, who wrote what (authors), a yes that's carried out.
- `docs/projects-list.md`: projects, the chat as the project's manager, messages from scripts (`hegemon send`), New and the old sketches, tasks in copies of the project (which projects, how many at once, the rules, merging over uncommitted changes, old copies), room on the computer for heavy commands (`hegemon heavy`), HQ (the chat over all the projects, once Planning), the list and its search, archive, delete, unread, a chat's task list, cancelling a task, undoing what a finished one changed, tasks by the clock, moving a task to another chat or a fresh session, the settings.
- `docs/files.md`: a project's files to look at: the tree, git's branch and colors, what's left out of git, a file's page and its highlighting, what the server may read and how it asks git; what a task changed.
- `docs/share.md`: Hegemon in other apps' "Share": the extension that sends by itself, the shared folder, what goes later and how, never twice.
- `docs/site.md`: a project's site or HTML page opened on the phone from a chat or a report: which ports may be, `hegemon site`, starting and ending it, the way of the bytes, what it can't do.
- `docs/topics.md`: topics, the chats outside the projects: the switch on the main screen, "Discuss separately", passing on to a project, becoming one, old ones, what their agent is told.
- `docs/places.md`: projects from other folders, only by `hegemon add` in a terminal (the app connects none): how it's kept, folders macOS guards. A project's path is `dirOf(name)`, not `~/Dev` + name.
- `docs/tasks-plan.md`: where tasks are going (agreed Dec 23), in four steps, and which are done.
- `docs/workshop.md`: projects around clean repositories (work, public ones) in `repos/`, "Around repositories" in the app: `hegemon.json`, `hegemon repos`, how one is made, tasks over several of them, whose work stays on branches there, and goes from there for review (a pull or merge request) by one yes.
- `docs/friends-plan.md`: Hegemon for the user's friends (Dec 24): what's decided, the sign-in by email and code, what in the code is still tied to one person or the Mac, Linux, the steps, what the user has to decide.
- `docs/linux.md`: the server on Linux: putting it on a machine, the systemd service, the Trash, pictures, bubblewrap, signing the agents in without a browser, trying it in a virtual machine.
- `docs/release.md`: the one command that installs the server on others' computers, its JSON for the app, updates by itself, taking a bad version back, removing, making a release (only with the user's yes), Apple's signature.
- `docs/protocol.md`: the protocol between an app, the relay and the computer, told so that another app (Android) can be written from it: connection, keys, requests, events, types, markup. `TestProtocolDoc` stops a path or a field that isn't in it: change it with the code. What goes to the apps has types of its own, `backend/wire.go`; recorded examples for all apps' tests: `protocol/`.
- `docs/protocol-review.md`: what's wrong with the protocol and what to change before a second app, what of it is done, what not to touch.
- `docs/versions.md`: versions of several apps, the server and the relay: the rules in force (what may change, names for what each can, how long the old is kept), "Update the computer" and "Update the app", which numbers to raise when, a request sent twice.
- `docs/first-launch.md`: the first launch (this Mac or another computer, an agent if none is ready), "This Mac" in the settings, trying it on a Mac without touching the real server.
- `docs/control.md`: the server run from the Mac app: its state, restart, the log to give to somebody (a new `log.Printf` goes into `log_formats.txt`); "Report a problem" in the app and where it goes; why `Log.add` takes no plain String.
- `docs/agent-setup.md`: installing an agent and signing in from the app, the card in a chat whose agent can't work, going on after the sign-in, the warning that a sign-in ends soon, why Claude and Antigravity don't sign in from a phone.
- `docs/few-projects.md`: the app for somebody with one project and an agent or two: it begins in the chat, what shows only with the second project, how to look at it.
- `docs/devices.md`: the computer's email, tying a phone by QR code or digits, the list of devices, what the relay keeps, its limits; the direct way in one network, past the relay, and the system's permission for it.
- `docs/engines.md`: OpenCode chats (models paid through OpenRouter), the gate (our check of steps, its judges and tokens), Codex chats and tasks, trying them without a login, Antigravity (Google: what its terms allow, what it must not be shown), switching to another agent (with the tasks, after a limit), models, compaction, queued messages, background tasks.
- `docs/parity.md`: what works with which of the four agents, how it was checked, and what can't be; a new feature gets a line there.
- `docs/dictation.md`: GigaAM on the device itself, iPhone, iPad and Mac (how it's loaded, kept, what happens in the background), on the person's computer for a device that doesn't manage (`voice/`, `hearing*.go`, what's measured), the models to choose from and how one is added, the old way through the computer (steno, Whisper), which recordings are kept, the voice gate, how the text is typed in, answers read aloud, voice ideas.
- `docs/secrets-push.md`: secrets from the phone; push notifications.
- `docs/lock-screen.md`: answers right from a notification, the work on the lock screen and in the Dynamic Island, the widget: what goes where sealed, how often, how an answer isn't lost or sent twice.
- `docs/mac-permissions.md`: macOS's questions about Photos, Documents...: the command's signature, what agents are told, the hook that stops searches of `~`.
- `docs/storage.md`: how chats, tasks and keys are saved, the chats' tails, their old parts in pages, what's in memory and how much, damaged files, the daily copy and how to restore from it, going back to an older server, the log's size.
- `docs/restart.md`: how the server restarts by itself onto a new version, what it waits for, how to try that.
- `docs/mine.md`: the user's own, not in git: the ids of their phone and iPad, the install commands filled in, the servers, where each key lies. Read it before installing, deploying or touching a key. How it's kept: `docs/instructions.md`.
- `docs/credentials.md`: signing, app ids, which keys there are.
- `docs/instructions.md`: what the agents are told: what may go to everybody, what only to those who have it (another project, another agent), what never (the user's own setup).
- `docs/language.md`: the interface in English and Russian: how every new text is written, in the app and on the server; the words the app uses and the ones it no longer does (HQ is "General chat" there, the manager the "Project chat").
- `docs/traffic.md`: what goes through the relay and how much, the list and the tasks sent as changes, how to measure, a device on a bad network.
- `docs/android.md`: the app for Android, begun (`android/`): how to build and check it (`tools/android.sh`), what there is, the connection, the main screen and the settings (with the pages and their navigation), reading a chat (and the demo with recorded messages), why Kotlin and Compose, the least version, what the probes showed (encryption, a growing answer, the speech model), cases a fresh iPhone hides, Google's notifications, building and the slowed emulator, giving it to friends under Google's rules of 2027, the steps, what the user has to do. The probe: `tools/android-probe`.
- `docs/similar-apps.md`: other apps in the same niche (Dec 31): what they have, what their users complain of, what was taken from them and what wasn't, with why.
- `docs/history.md`: the rename from Tower.
- `docs/architecture.html`: slides for the user, in Russian: how it all works from above (what lies where, how chats and tasks are tied, the markup, the paths of a message and of a task). Told from the code of Dec 29; when one of those changes, so does its slide. One file with nothing from outside, the fonts at its end hold only the letters it uses. After a change: `uv run --with playwright python tools/check-slides.py docs/architecture.html <folder>`: what's cut off or overlaps in six sizes, and screenshots to look at.

A few that are easy to break without knowing:

- Every text the user sees is in two languages: `tr("English", "Русский")` in the app, `backend/russian.json` for the server's (`docs/language.md`).
- A text in Swift that Android has too is changed in both: `tools/words.py` says where they differ (`tools/test.sh` runs it).
- Don't list or search `~/Desktop`, `~/Documents`, `~/Downloads`, Photos or all of `~`: macOS asks the user and the command hangs (`docs/mac-permissions.md`).
- Never kill the real `hegemon serve`; it goes over to a new version by itself, in ten minutes at most (below).
- Live tests of agents and scratch servers take cheap models by themselves (`backend/cheap.go`): Claude Haiku, Codex GPT-6 Luna, OpenCode DeepSeek Flash, Antigravity Gemini Helium (Medium). Haiku doesn't file work as tasks: Sonnet for that. A dear one only for what can't be checked without it, and write why (the user, Dec 24; `docs/testing.md`).
- Go is run as `tools/go.sh build|test|vet` (from `backend/`: `../tools/go.sh test ...`), never as plain `go`: its cache is our own and has a limit, the Mac's shared one grew by 14 GB a day. `xcodebuild` always gets `-derivedDataPath build/...`, with `-xctestrun` too, and builds with `-jobs 6`: others build beside you (`docs/testing.md`, Build caches, What loads the Mac).
- `-race` not on this Mac: `tools/test-there.sh`, on GitHub's free machines, 3 minutes in the background. `tools/test.sh` runs nothing that has passed already (`docs/testing.md`, GitHub).
- Dictation is free and private: the model is on the device or, where the user chose so, on their own computer: the sound goes there sealed and is kept nowhere. Never to a cloud, to us or to a paid service, in tests either (`docs/dictation.md`).
- What only macOS has goes into `backend/platform_darwin.go`, what only Linux has into `platform_linux.go`, the same names in both; in the server's texts "Mac" is the const `computer` (`docs/testing.md`, Linux).
- A chat on disk is its `.json`, its `.tail` and, for its old part, `<id>/*.page`; `c.items` is only the end of it (`c.backward`, `c.whole`, `c.find` read further); files of ours are written with `writeAside`, never `os.WriteFile` (`docs/storage.md`).
- In a text for the agents nothing of the user's own setup (servers, `~/Dev`, their other projects, habits), and of other projects or agents only to those who have them: `backend/has.go`, `docs/instructions.md`.
- An iPhone's main thread has 1 MB of stack, the simulator 8: a large screen is cut into `Part { ... }`, or it crashes on the phone only (`docs/testing.md`, The stack).
- Changing what's appended to Claude's system prompt doesn't reach chats already going: raise `promptRev` (`docs/chat-ui.md`, Quick replies).
- Keyboard, composer and scroll animations were tuned frame by frame: read `docs/chat-ui.md` first.

New notes go to the topic's file, not here; here only what every session needs.

## How we work

- The user tests on their iPhone. After every change that touches the app: build, check it in the
  simulator when it is visual, commit, then `tools/deliver.py`: it puts what's in main on GitHub, the phone, the Mac
  (once an hour at most, the last one by itself) and the server (once in half an hour, likewise), as far as it changed, and says of each whether it's in place.
  A fix for lost messages or a crash doesn't wait: `tools/deliver.py server` first, at once, then the whole. Say in a line what is installed, only what it says is; don't ask them to look or try, they write if something is wrong (`docs/instructions.md`, Who checks).
- Verify motion and layout from the simulator, not by guessing: screenshots, and for animations
  record video (`xcrun simctl io <sim> recordVideo`), extract frames with ffmpeg and measure
  positions frame by frame with PIL (numpy is not installed). This found several real bugs.
- Gestures (drags, swipes, pulls) can't be made with simctl: write an XCUITest in
  `ios/HegemonUITests` that drives them (`press(forDuration:thenDragTo:withVelocity:...)`), record
  video while it runs, and look at the frames. Values for the test go in as `TEST_RUNNER_<NAME>`:
  `TEST_RUNNER_TOWER_CHAT=<id> xcodebuild test -scheme Hegemon -destination ... -derivedDataPath build/sim -only-testing:HegemonUITests/ViewerGestures`
- After every change of the app run `tools/test-app.sh`: its logic (reading what the server sends, lost connections, answers, tasks, encryption) in some 20 s, without a simulator. A new rule in the logic gets a test there (`docs/testing.md`).
- Commit after each finished change, message in the existing style, with the attribution
  trailers the session gives.
  Then push (github.com/semenov/hegemon; the user asked, Dec 8): `tools/deliver.py` does.
- The real `hegemon serve` runs from launchd (the user asked, as hangar does): `make install` puts
  the command in `~/.local/bin/hegemon`, `hegemon install` wrote `~/Library/LaunchAgents/ai.semenov.hegemon.plist`
  (KeepAlive, at login; PATH taken from the installing shell, so Claude's tools find node, cargo),
  log `~/Library/Logs/hegemon.log`, config `~/.config/hegemon`, state `~/Library/Application
  Support/hegemon`, projects `~/Dev`. Never kill it on your
  own (sessions from the phone are its children, this one too). After a backend change
  `tools/deliver.py` runs `make install`, only of finished, committed work: the server restarts onto it by itself, at a
  quiet moment or, if none comes, ten minutes after the install, and what that cuts off goes on by itself (`docs/restart.md`). The user, Dec 25, after a night when a version waited for hours
  and the queue stood: "If it waits 10 minutes, all right. If it's going to wait for hours again, that's not." So don't ask them for a restart: write that it starts
  working by itself, in ten minutes at most. If the log (`grep update:`) shows it waiting for longer, that's a bug: restart it yourself, and look why. For that, and when they don't want to wait at all, run `tools/restart-serve.sh` detached: it
  sends SIGUSR1, and the server waits until no chat has been busy for 3 s (a minute at most, then what it cuts off goes on by itself after the start),
  saves every chat, ends the Claudes and exits; launchd starts it again (`backend/shutdown.go`).
  SIGTERM saves and ends them at once; that goes on by itself too. Before Dec 18 the script killed it after a fixed 30 s: a
  message sent in that second was lost (saves wait a second) and its Claude, in a session of its
  own (Setsid), answered on into nothing. A message the server took and Claude never answered
  is sent again after a start; after a crash it shows "Not answered: the server stopped". Only kill test servers started
  with a scratch `TOWER_STATE` (check `ps eww <pid> | grep scratch`).

## In a copy of the project

A task may work in a copy (`~/.hegemon/copies/hegemon-<n>`, a git worktree; its note says so, `HEGEMON_COPY` is set),
beside others. Then what's above and below holds with these differences:

- `cd ios && xcodegen generate` first: the Xcode project isn't in git. Builds go to the copy's own `ios/build`.
- The simulator is `$(tools/sim.sh)`, an iPad `$(tools/sim.sh ipad)`: the copy's own, never the project folder's, and make no others.
  It's shut down after five minutes unused, or within a minute when something waits for memory (what's installed stays), and may wait before it starts: build first, then run the script, anew before each piece of work, with a long timeout. The same for Android's emulator.
- Before `hegemon task merge`: rebase onto main and run all the checks, once. The turn is for the merge only: rebase if main has moved, a quick build of what changed (`../tools/go.sh vet .`, the app for the simulator), check again only where the others changed the same, `hegemon task land`. That frees the turn. No builds for the phone and the Mac here: `tools/deliver.py` has its own.
- Scratch servers, builds of tests, films: in `$HEGEMON_TMP` (`mktemp -d "$HEGEMON_TMP/x.XXXXXX"`), which goes by itself after the task; stop only your servers.
- After `hegemon task land`, before the report: `tools/deliver.py`, in the background (it may wait for one under way; minutes). It installs from main, never from a branch, together with whatever else has landed; if yours went along with another's run, it says so and builds nothing.
  "server: not yet" is no failure: it goes there by itself, and the report says so. Cut off by a restart: run it again, what was under way has gone on.
  Don't install by hand beside it. The report says "installed" only of what its last lines say is in place; what isn't, with why (`docs/projects-list.md`, Merging). If only the Mac app fails to build: a task for that, and report yours.
- The relay is deployed from the project's own folder (`~/Dev/hegemon/relay`), after landing, held: `hegemon use hegemon-relay -- ...`: the user's uncommitted `homebase.toml` is there.

## Build and deploy

`tools/deliver.py` does the phone, the Mac app, the server and the push (above); by hand, when it can't:

```sh
cd ios && xcodegen generate            # after adding files or changing project.yml
# simulator (iPhone, iOS 18+): <sim> is what tools/sim.sh prints
xcodebuild -jobs 6 -scheme Hegemon -configuration Debug -destination 'platform=iOS Simulator,id=<sim>' -derivedDataPath build/sim build
# the user's iPhone: <phone> is in docs/mine.md, with these commands filled in
xcodebuild -jobs 6 -scheme Hegemon -configuration Debug -destination 'id=<phone>' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device <phone> build/device/Build/Products/Debug-iphoneos/Hegemon.app
xcrun devicectl device process launch --device <phone> --terminate-existing ai.semenov.hegemon
# the user's iPad: the same three commands with its id, from there too
# (a new device needs -allowProvisioningDeviceRegistration on the first build)
# the Mac app (Mac Catalyst, iPad idiom so the navigation bar stays in the window as on the phone)
xcodebuild -jobs 6 -scheme Hegemon -configuration Debug -destination 'platform=macOS,variant=Mac Catalyst' -derivedDataPath build/mac -allowProvisioningUpdates build
pkill -f Applications/Hegemon.app; rm -rf /Applications/Hegemon.app && ditto build/mac/Build/Products/Debug-maccatalyst/Hegemon.app /Applications/Hegemon.app && touch /Applications/Hegemon.app && open /Applications/Hegemon.app
# (touch: ditto keeps the build's dates, and the Dock kept the Dec 7 icon cached by them)
# (that pkill -f also kills background jobs of the same shell command, their command line has the
# path in it: install on the phone in a separate command)
cd backend && ../tools/go.sh build -o hegemon . && ../tools/go.sh vet ./...   # then `make install` from the root for the real one
tools/android.sh test && tools/android.sh run   # the app for Android, on this copy's own emulator (docs/android.md, What there is); `stop` when done
cd relay && ../tools/go.sh test -race ./... && homebase deploy      # the relay, to hegemon.semenov.ai
```

The relay is deployed with homebase (`relay/homebase.toml`, files in the `/data` volume).
`homebase status --prod` / `homebase logs --prod` from `relay/`; the log's last "here now" line says how many computers, devices and
stored files there are (when that changes, every ten minutes); `/healthz` says only that it's up.
If the deploy's build stops at "exec format error", Docker on this Mac has lost its amd64 emulation (Dec 29): `docker run --rm --privileged tonistiigi/binfmt --install amd64`.

## Look (keep it consistent)

- Dark graphite, not black: ground `#161618`, surface `#212125`, raised `#2C2C31`, user bubble
  `#2E2E34`, code background `#0F0F11`. Colors: mint `#5CF2CF` (alive/working, bullets, list
  numbers), violet `#9D8CFF` (project names, glow, quote bars), pink `#FF6BA8` (waiting for you),
  task numbers violet with ◆ (`TaskKey`), link blue `#79B8FF`, inline code lavender `#C9B8FF`; green, yellow and red only for the
  context levels and errors, and for git's changes in a project's files (`docs/files.md`). Mint→violet gradient (`Theme.aurora`) only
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
- Streaming should feel smooth: text is revealed on a CADisplayLink (`FrameTicker`, 60 times a second, the scroll at 120 Hz,
  `CADisableMinimumFrameDurationOnPhone`) by time, with a fading newest edge (`ItemBox.fade`,
  `Prose.applyFade`); the chat follows growth with a spring of its own (`ChatEnd`; `docs/chat-ui.md`, Going along with a long answer) and stops following while the user
  reads above.

## Ideas not done yet

Voice and dictation: `docs/dictation.md`.

The protocol, versions of several apps, what to do before Android: `docs/protocol-review.md` (taken up Dec 31); Android itself: `docs/android.md`.

Importing hangar/terminal sessions. Offered and not
taken up yet: confirming before deleting a chat, and a "Deleted" section to bring chats back
from `chats/deleted/`.
