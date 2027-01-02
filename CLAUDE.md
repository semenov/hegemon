# Lunokod (was Hegemon, before that Tower)

Chat for Claude Code (and Codex, OpenCode, Antigravity) sessions on the Mac from an iPhone, a sibling of `~/Dev/hangar`; its own relay
`wss://lunokod.semenov.ai` in `relay/` (`hegemon.semenov.ai` is the same one, never remove it); the site is https://lunokod.app, `~/Dev/lunokod-site`. Setup and architecture: `docs/from-source.md`; README.md is for newcomers. People see "Lunokod" (in Russian too), nothing else.
Inside too since Jan 1, 2027. What is still "hegemon", "tower" or `hgm-` is so on purpose: `docs/renaming.md`.

This file is read with every request, so it stays under 12 KB: what each session needs. Everything else, with the reasons, is in `docs/`.
**Read the topic's file before changing anything in it**, and search `docs/` when something looks odd: it may be on purpose.
New notes go to the topic's file, not here: lines of 300 characters at most, a file of 30 KB at most (then split it).

## One way of working

Convention over configuration (the user, Dec 25; `docs/how-we-work.md`):

- One working folder, `~/Dev`; what's in it are the projects. A project has one chat, its manager; the work goes by tasks.
- A project right in the working folder with git in its own folder runs its tasks in parallel, each that changes files in a copy (a git
  worktree). Without git: one after another, in the folder itself. No ways around that are built for other layouts.
- Beside the projects only **topics**: light chats with no git, tasks or settings.
- Circumstances (no agent, a sign-in that ran out) the app finds out itself, and shows them only to those who have them.
- **No setting for taste, no question "what if it's otherwise for somebody", no step at the first launch that one can begin without.**
  Choose the behavior, put it in the code.

## Notes by topic

What each holds in full: `docs/contents.md`.

- `how-we-work.md`: checking, delivering, restarting, commands by hand, with reasons; ideas not done yet
- `from-source.md`: building, settings, where things are kept, how it works, for people
- `testing.md`: scratch server, simulator, UI tests, build caches, checks on GitHub
- `vm.md`: a clean macOS for trying the installation
- `renaming.md`: what has the old name; `history.md`
- `manual.md`: the docs for people, `manual/`, on lunokod.app/docs: **what a person sees or does changes, so does its page there**, in all eight languages at once (`tools/manual.py --changed`)
- `film.md`: the film, `tools/film.py`: its words, voice, shots
- `look.md`: colors, fonts, icon; before anything visible
- `chat-ui.md`: the chat's screen: composer, keyboard, replies, answers, scrolling, search in it
- `mac-ipad.md`: the Mac app and the iPad; `duo.md`: iPhone Duo
- `inbox.md`: questions, permissions and notices from all projects
- `projects-list.md`: projects, names, the list, archive
- `project-chat.md`: the chat as the project's manager, news of tasks
- `other-projects.md`: work between projects, HQ, `lunokod send`
- `task-queue.md`: the queue, several at once, long commands, by the clock
- `task-copies.md`: tasks in copies, merging
- `computer-room.md`: `lunokod use`, `lunokod heavy`, the line, room on the computer
- `task-store.md`: a task's states, text, cancelling, undoing, storage
- `task-screens.md`, `task-history.md`: tasks on the screen; the feed, done tasks, statistics
- `settings.md`: the settings, the agents' panel
- `files.md`: a project's files, git's colors, what a task changed
- `share.md`: Lunokod in other apps' "Share"
- `site.md`: a project's site or page opened on the phone
- `topics.md`: chats outside the projects
- `places.md`: projects from other folders (`lunokod add`); a project's path is `dirOf(name)`, not `~/Dev` + name
- `workshop.md`: projects around repositories in `repos/`
- `tasks-plan.md`: where tasks are going; `hosts.md`: several computers, people; project IDs
- `engines.md`: the agents: models, compaction, queued messages, switching, who does a task
- `starting.md`: the server's locks, an agent that hangs or is starting; before anything that waits for an agent
- `opencode.md`, `codex.md`, `antigravity.md`: each agent's own: chats, tasks, sandbox, trying it
- `token-usage.md`: tokens, limits, the forecast; `pace.md`: how much of them tasks may use; `step-checks.md`: the gate, the agents' reviewers
- `parity.md`: what works with which agent; a new feature gets a line there
- `agent-setup.md`: installing an agent and signing in from the app; no prices or calls to pay on an iPhone
- `instructions.md`: what the agents are told, and what never
- `protocol.md`: the protocol, changed with the code (`TestProtocolDoc`); `protocol-review.md`: what's wrong with it
- `versions.md`: versions of the apps, the server and the relay together
- `devices.md`: tying devices, what the relay keeps, the direct way
- `traffic.md`: how much goes through the relay; `speed.md`: how fast, memory, processor, measuring it
- `bad-network.md`: breaks, slow ways, what waits and goes by itself; `tools/bad-net.sh`
- `storage.md`: how chats, tasks and keys are saved, deleted chats and back, backups, the log
- `restart.md`: how the server goes over to a new version
- `control.md`: the server run from the Mac app, "Report a problem"
- `secrets-push.md`: secrets, push notifications; `lock-screen.md`: answers from a notification, Dynamic Island, widget
- `dictation.md`: speech on the device, begun from the Action button, reading aloud
- `mac-permissions.md`: macOS's questions about folders
- `credentials.md`: signing, app ids
- `mine.md`: the user's own, not in git: device ids, servers, where keys lie; before installing, deploying or touching a key
- `language.md`: the interface's eight languages, a new text, the tone and the app's words
- `first-launch.md`, `few-projects.md`: the first launch; the app with one project
- `example.md`: the example without a computer, for Apple's reviewer too; `app-store/`: the card; the privacy policy is `relay/privacy.*.md` (what the relay keeps or sends changes: so does it)
- `linux.md`: the server on Linux; `linux-app.md`: the window for Linux, of Android's code (`android/shared`): after a change there build both
- `electron-app.md`: `web/` in Electron, to choose one of the two
- `web-app.md`: the page, `web/`, built by `tools/web.sh` into `backend/web`; `web-calls.md`: who may come in; `web/host/`, for other devices; `web-parity.md`: beside the app, `tools/pairs.py`; `web-inbox.md`; `web-speech.md`: why no speech model; `web-dictation.md`
- `android.md`: the app for Android; `android-attach.md`: attachments, the model, "Share"; `android-secrets.md`: secrets, Linux too; `android-chat.md`: search, quotes, signing an agent in there; `android-dictation.md`: dictation there; `android-consent.md`: consent there; `android-release.md`: its file, signing, updating itself; `android-files.md`: files, changes, sites there; `android-usage.md`: usage, pace, charts there; `android-cases.md`: hard cases, sizes, the real phone
- `release.md`: installing for others, a release (only with the user's yes), the archive for TestFlight (`tools/archive.py`)
- `friends-plan.md`, `similar-apps.md`; `letters.md`: mail, invitations, the first friend
- `architecture.html`: slides for the user on how it all works; changes with what it tells of

## Easy to break without knowing

- Every text the user sees is in eight languages: `tr("English", "Русский")` in the app, `backend/russian.json` for the server's, and the six
  others at once by whoever adds it: `tools/words.py --missing`, then `--put` (`docs/language.md`, A new text; `tools/test.sh` fails without).
  A text in Swift that Android has too is changed in both. Never a sentence glued with `+`, nor the app's name in a translation: `{app}`.
- Don't list or search `~/Desktop`, `~/Documents`, `~/Downloads`, Photos or all of `~`: macOS asks the user and the command hangs.
- Never kill the real `lunokod serve`: this session is its child. Only test servers started with a scratch `LUNOKOD_STATE`
  (`ps eww <pid> | grep scratch`).
- Live tests take cheap models by themselves (`backend/cheap.go`): Haiku, GPT-6 Luna, DeepSeek Flash, Gemini Helium. Haiku doesn't file work as
  tasks: Sonnet for that. A dear one only for what can't be checked without it, and write why.
- Go only as `tools/go.sh build|test|vet` (from `backend/`: `../tools/go.sh`), never plain `go`: the cache is our own. `xcodebuild` always with
  `-derivedDataPath build/...` and `-jobs 6`.
- `-race` not on this Mac: `tools/test-there.sh`. `tools/test.sh` runs nothing that has passed already.
- Dictation is free and private: on the device or the user's own computer, never a cloud or a paid service, in tests either.
- What only macOS has: `backend/platform_darwin.go`, only Linux: `platform_linux.go`, the same names in both; in the server's texts "Mac" is
  the const `computer`.
- A chat on disk is its `.json`, its `.tail` and `<id>/*.page`; `c.items` is only the end of it (`c.backward`, `c.whole`, `c.find` read
  further). Our files are written with `writeAside`, never `os.WriteFile`.
- In a text for the agents nothing of the user's own setup, and of other projects or agents only to those who have them (`backend/has.go`).
- An iPhone's main thread has 1 MB of stack, the simulator 8: a large screen is cut into `Part { ... }`, or it crashes on the phone only.
- What's appended to Claude's system prompt doesn't reach chats already going: raise `promptRev`.
- Keyboard, composer and scroll animations were tuned frame by frame: read `docs/chat-ui.md` first.
- A new library, font, picture or copied text: its license must fit Apache 2.0, and it gets a line in `THIRD-PARTY.md` (`docs/release.md`).
- A new `log.Printf` goes into `log_formats.txt` (`docs/control.md`).

## How we work

Reasons and commands: `docs/how-we-work.md`.

- After every change of the app: `tools/test-app.sh` (its logic, 20 s; a new rule gets a test there), build, look at it in the simulator when
  it's visual. Motion and layout are measured from screenshots and recorded frames, not guessed; gestures by an XCUITest.
- Commit each finished change, in the existing style, with the session's trailers. Then `tools/deliver.py`, of finished, committed work only:
  it pushes main to GitHub and installs on the phone, the Mac (once an hour at most) and the server (once in half an hour; the last one goes
  by itself), and says of each whether it's in place. Lost messages or a crash: `tools/deliver.py server` first, at once.
- Say in a line what is installed, only what it says is; don't ask the user to look or try.
- The server restarts onto a new version by itself, in ten minutes at most: never ask the user for a restart. If the log
  (`grep update: ~/Library/Logs/lunokod.log`) shows it waiting longer, that's a bug: `tools/restart-serve.sh` detached, and look why.
- Only when `tools/deliver.py` can't, by hand, as `docs/how-we-work.md` (Build and deploy) has it: `git push origin main`, `make install` for the
  server, `xcrun devicectl device install app` for the phone, and for the Mac `pkill -f Applications/Lunokod.app`,
  `rm -rf /Applications/Lunokod.app` and `ditto` of the new build there. Never by hand beside a `tools/deliver.py` that's running.
- The relay: `homebase deploy` from the project's own `relay/`, after landing, held: `lunokod use lunokod-relay -- ...`.

## In a copy of the project

`LUNOKOD_COPY` is set: `~/.lunokod/copies/lunokod-<n>`, beside other tasks.

- `cd ios && xcodegen generate` first. The simulator is `$(tools/sim.sh)`, an iPad `$(tools/sim.sh ipad)`, no others: build first, then run
  the script anew before each piece of work, with a long timeout. Android: `tools/android.sh`.
- Scratch servers, test builds, films: in `$LUNOKOD_TMP`; stop only your own.
- Before `lunokod task merge`: rebase onto main and run all the checks, once. In the turn only: rebase if main has moved, a quick build of what
  changed, `lunokod task land`. No builds for the phone and the Mac here.
- After landing, before the report: `tools/deliver.py` in the background, from main. "server: not yet" is no failure, it goes there by itself.
  The report says "installed" only of what its last lines say is in place. If only the Mac app fails: a task for that, and report yours.
