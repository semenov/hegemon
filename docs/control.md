# The server, run from the Mac app (hgm-8z6cxg, Dec 25)

The user: "there should be some link between the Mac client and the Mac server, locally, so that one can manage the Mac server through a graphical interface too".

## How

Commands of the program itself, which the app starts as it does `version` and `uninstall` (`RunHere`). No relay, no internet; all but the folder's change work with the server hung, crashed or not started. `backend/control.go`; with `--json` for the app.

- **`hegemon status [--check] --json`**: `state` `none`, `stopped` (installed, launchd doesn't have it), `failing` (launchd starts it and it ends), `starting` (under a minute old, no answer yet), `silent`, `running`; `version`, `built`, `folder`, `log`;
  `server` only if it answers: its own `version`, `since`, `online` (the relay), `working` (names for the warning), `until` (a new version waits, the restart comes by then). `--check` asks for the latest release (`latest`, `update`, or `offline`): only on opening the section, it needs the network.
  A server from before answers without `server`.
- **`hegemon restart --json`**: SIGUSR1, so all of `docs/restart.md` holds. No answer: SIGTERM, 15 s, SIGKILL. Not running: the service is registered again. Steps `waiting`, `ending`, `starting`, `running`; errors `none`, `service`, `start`, `back` (a new version that didn't start was taken back), `other`.
- **Updating** is `InstallHere.run`, there already: it works without a server too. `hegemon update` needs nothing new.
- **`hegemon folder [<folder>] [--check] --json`**: `folder`, `kept`, with `--check` only what would come of it, or `error` with an English `text`. The server does it, at once, without a restart (`moveRoot`). Not from an agent's session.
- **`hegemon log --share <file>`**: the log to give to somebody. `hegemon log` says where the real one is.

## Another folder for new projects

**What was a project stays one, where it lies**: those of the old folder become connected ones (`docs/places.md`) with the same names, chats and copies; nothing is moved. What's in the new folder becomes projects too. Back again works the same. Planning goes along, and its agent is told.
Refused: `~`, `/`, programs' folders, a git repository, and all that macOS guards (Documents, the Desktop, iCloud, other disks): the list reads that folder all the time, each new build would ask again. While Planning works: refused too.

## The log to give away

The real log has projects' names, paths, commands and the pushes' words. Taking those out would always miss something, so it's the other way round (`sharelog.go`): a line is put together anew from our own source's words (`log_formats.txt`), with numbers, IDs, times, and of an error only
phrases on a list (`harmless`). All else is "…", and lines we don't know are only counted. A new `log.Printf`: `WRITE_LOG_FORMATS=1 go test -run TestLogFormats`, or the test fails. `%d` and `%f` are shown as they are: nothing secret by those.

## One built from the sources

Restart, folder and log are the same for it. Not updating and removing: those stay `make install` and by hand, as before.

## The app (the user picked, Dec 25: "Yes, variant 1", all of it in the section at once; drafts in `tools/server-drafts`)

- `Views/ThisMacRows.swift`, `Net/ServerHere.swift` (one shared state, asked every 3 s while it's on the screen; what's out, every 10 min, since that takes the network). Rows: the server, New projects, Log, voice, Remove. On a Mac that's only a screen: one row, Install.
- **Restart asks only when somebody is at work**, and names them, as of that moment. Update: with nobody at work the server goes over at once, else by itself in ten minutes, and the row says by when.
- **The same server's row is under "No connection"** in the list when it's this Mac's (`OfflineNote`, `here`), so there's no looking for the settings when it's down. The note's advice ("check that it's on, awake…") is left out there: one sits at it.
- The folder: the system's window, `hegemon folder <it> --check` says whether it will do and how many projects stay, then the question. Only with the server running.
- A server from before `status` (0.1.0): the row as it was, with its version and Remove, nothing else.
- `folder`'s errors are in `russian.json`; `TestMoveRoot` looks after that.

## Tried

`control_test.go`; a trial service with a scratch `HOME` and `TOWER_SERVICE`, its relay out of reach: restart, a server stopped with SIGSTOP, booted out, a broken new version with and without `hegemon.old`. Not tried: the server switched off in System Settings, Login Items; `ps` and systemd on Linux (only built).
The app: `tools/vm.sh test server`, the whole section in the virtual Mac with real clicks: a restart with nobody at work and with an agent at work, another folder, Documents refused, the log saved and opened, the server hung, stopped, with a new version out, without a network, ending at its start.
