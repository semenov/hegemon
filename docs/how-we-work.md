# How we work, in full: the reasons, checking, delivering, commands by hand

`CLAUDE.md` has the rules in short, for every session; here they are with their reasons, the commands and what happened before.
A rule that changes is changed in both.

## One way of working

Convention over configuration (the user, Dec 25: "we simply have projects… one working folder, and all the rest super simple: started it and off we go. Most settings
should be predefined, we'll change them for everybody at once, so that one can't tune them"). Every task keeps to this:

- One working folder, `~/Dev`; what's in it are the projects. A project has one chat, which is its manager; the work goes by tasks.
- **A project lies right in the working folder and has git in its own folder: then its tasks go in parallel**, each that changes files in a copy of the project (a git worktree), always, also with one at a time; the user picks how many, 1 to 12. No git
  there, for whatever reason (repositories deeper in it don't count): one after another, in the folder itself. A restriction on purpose (the user, Dec 25: "the project has to lie on the top level and have git, to be able to work in parallel. That's
  the restriction we have"): the app sees which it is by itself, and no ways around it are built for other layouts. New projects get git at once; old ones without it stay as they are (`docs/task-copies.md`, In copies).
- Beside the projects there are only **topics** (the user, Dec 26): light chats to ask or talk something over, with a folder nobody has to know of, no git, no tasks, no settings. What needs more becomes a project; a topic never grows into a small one (`docs/topics.md`).
- Circumstances (no agent, a sign-in that ran out, one project only) the app finds out itself, and shows them only to those who have them.
- **No setting for taste, no question "what if it's otherwise for somebody", no step at the first launch that one can begin without.** Choose the behavior, put it in the code; it changes for all at once.
  What the settings have, and what's fixed with which value: `docs/settings.md`, Settings.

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
- Before `hegemon task merge`: rebase onto main and run all the checks, once. The turn is for the merge only: rebase if main has moved, a quick build of what changed (`../tools/go.sh vet .`, the app for the simulator), check again only where the others changed the same, `hegemon task land`.
  That frees the turn. No builds for the phone and the Mac here: `tools/deliver.py` has its own.
- Scratch servers, builds of tests, films: in `$HEGEMON_TMP` (`mktemp -d "$HEGEMON_TMP/x.XXXXXX"`), which goes by itself after the task; stop only your servers.
- After `hegemon task land`, before the report: `tools/deliver.py`, in the background (it may wait for one under way; minutes). It installs from main, never from a branch, together with whatever else has landed; if yours went along with another's run, it says so and builds nothing.
  "server: not yet" is no failure: it goes there by itself, and the report says so. Cut off by a restart: run it again, what was under way has gone on.
  Don't install by hand beside it. The report says "installed" only of what its last lines say is in place; what isn't, with why (`docs/task-copies.md`, Merging). If only the Mac app fails to build: a task for that, and report yours.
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

## Easy to break without knowing

A few that are easy to break without knowing:

- Every text the user sees is in eight languages: `tr("English", "Русский")` in the app, `backend/russian.json` and `backend/words` for the others and the server's (`docs/language.md`).
- A text in Swift that Android has too is changed in both: `tools/words.py` says where they differ (`tools/test.sh` runs it).
- Don't list or search `~/Desktop`, `~/Documents`, `~/Downloads`, Photos or all of `~`: macOS asks the user and the command hangs (`docs/mac-permissions.md`).
- Never kill the real `hegemon serve`; it goes over to a new version by itself, in ten minutes at most (below).
- Live tests of agents and scratch servers take cheap models by themselves (`backend/cheap.go`): Claude Haiku, Codex GPT-6 Luna, OpenCode DeepSeek Flash, Antigravity Gemini Helium (Medium). Haiku doesn't file work as tasks: Sonnet for that.
  A dear one only for what can't be checked without it, and write why (the user, Dec 24; `docs/testing.md`).
- Go is run as `tools/go.sh build|test|vet` (from `backend/`: `../tools/go.sh test ...`), never as plain `go`: its cache is our own and has a limit, the Mac's shared one grew by 14 GB a day.
  `xcodebuild` always gets `-derivedDataPath build/...`, with `-xctestrun` too, and builds with `-jobs 6`: others build beside you (`docs/testing.md`, Build caches, What loads the Mac).
- `-race` not on this Mac: `tools/test-there.sh`, on GitHub's free machines, 3 minutes in the background. `tools/test.sh` runs nothing that has passed already (`docs/testing.md`, GitHub).
- Dictation is free and private: the model is on the device or, where the user chose so, on their own computer: the sound goes there sealed and is kept nowhere. Never to a cloud, to us or to a paid service, in tests either (`docs/dictation.md`).
- What only macOS has goes into `backend/platform_darwin.go`, what only Linux has into `platform_linux.go`, the same names in both; in the server's texts "Mac" is the const `computer` (`docs/testing.md`, Linux).
- A chat on disk is its `.json`, its `.tail` and, for its old part, `<id>/*.page`; `c.items` is only the end of it (`c.backward`, `c.whole`, `c.find` read further); files of ours are written with `writeAside`, never `os.WriteFile` (`docs/storage.md`).
- In a text for the agents nothing of the user's own setup (servers, `~/Dev`, their other projects, habits), and of other projects or agents only to those who have them: `backend/has.go`, `docs/instructions.md`.
- An iPhone's main thread has 1 MB of stack, the simulator 8: a large screen is cut into `Part { ... }`, or it crashes on the phone only (`docs/testing.md`, The stack).
- Changing what's appended to Claude's system prompt doesn't reach chats already going: raise `promptRev` (`docs/chat-ui.md`, Quick replies).
- Keyboard, composer and scroll animations were tuned frame by frame: read `docs/chat-ui.md` first.

New notes go to the topic's file, not here; here only what every session needs.

## The notes

Since Dec 31 (hgm-v8gsb9): CLAUDE.md took 5% of what Hegemon's own tasks spend, the notes 11%. So CLAUDE.md has a line per note, and the big
ones are split by topic: lines of 300 characters at most (a search returns whole lines), files of 30 KB at most.
`tools/notes-check.py`, part of `tools/test.sh`, says when CLAUDE.md is over 12 KB, a file is named that isn't there, or a note has no line
in CLAUDE.md and `docs/contents.md`; with `-v` which notes are over 30 KB.

## Ideas not done yet

Voice and dictation: `docs/dictation.md`.

The protocol, versions of several apps, what to do before Android: `docs/protocol-review.md` (taken up Dec 31); Android itself: `docs/android.md`.

Importing hangar/terminal sessions. Offered and not
taken up yet: confirming before deleting a chat.
