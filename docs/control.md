# The server, run from the Mac app (hgm-8z6cxg, Dec 25)

The user: "there should be some link between the Mac client and the Mac server, locally, so that one can manage the Mac server through a graphical interface too".

## How

Commands of the program itself, which the app is to start as it does `version` and `uninstall` (`RunHere`). No relay, no internet; all but the folder's change work with the server hung, crashed or not started. `backend/control.go`; with `--json` for the app.

- **`hegemon status [--check] --json`**: `state` `none`, `stopped` (installed, launchd doesn't have it), `failing` (launchd starts it and it ends), `starting` (under a minute old, no answer yet), `silent`, `running`; `version`, `built`, `folder`, `log`;
  `server` only if it answers: its own `version`, `since`, `online` (the relay), `working` (names for the warning), `until` (a new version waits, the restart comes by then). `--check` asks for the latest release (`latest`, `update`, or `offline`): only on opening the section, it needs the network.
  A server from before answers without `server`.
- **`hegemon restart --json`**: SIGUSR1, so all of `docs/restart.md` holds. No answer: SIGTERM, 15 s, SIGKILL. Not running: the service is registered again. Steps `waiting`, `ending`, `starting`, `running`; errors `none`, `service`, `start`, `back` (a new version that didn't start was taken back), `other`.
- **Updating** is `InstallHere.run`, there already: it works without a server too. `hegemon update` needs nothing new.
- **`hegemon folder [<folder>] --json`**: `folder`, `kept`, or `error` with an English `text`. The server does it, at once, without a restart (`moveRoot`). Not from an agent's session.
- **`hegemon log --share <file>`**: the log to give to somebody. `hegemon log` says where the real one is.

## Another folder for new projects

**What was a project stays one, where it lies**: those of the old folder become connected ones (`docs/places.md`) with the same names, chats and copies; nothing is moved. What's in the new folder becomes projects too. Back again works the same. Planning goes along, and its agent is told.
Refused: `~`, `/`, programs' folders, a git repository, and all that macOS guards (Documents, the Desktop, iCloud, other disks): the list reads that folder all the time, each new build would ask again. While Planning works: refused too.

## The log to give away

The real log has projects' names, paths, commands and the pushes' words. Taking those out would always miss something, so it's the other way round (`sharelog.go`): a line is put together anew from our own source's words (`log_formats.txt`), with numbers, IDs, times, and of an error only
phrases on a list (`harmless`). All else is "…", and lines we don't know are only counted. A new `log.Printf`: `WRITE_LOG_FORMATS=1 go test -run TestLogFormats`, or the test fails. `%d` and `%f` are shown as they are: nothing secret by those.

## One built from the sources

Restart, folder and log are the same for it. Not updating and removing: those stay `make install` and by hand, as before.

## The app: waits for the user

Drafts: `tools/server-drafts` (`draft.sh`). Proposed: all of it in the section "This Mac". Then also: the texts of `folder`'s errors in Russian (`russian.json` with the app's copy), the system's window to pick a folder, `failing` pointing to the log, a way there from the "no connection" line when it's this Mac's server that's down.

## Tried

`control_test.go`; a trial service with a scratch `HOME` and `TOWER_SERVICE`, its relay out of reach: restart, a server stopped with SIGSTOP, booted out, a broken new version with and without `hegemon.old`. Not tried: the server switched off in System Settings, Login Items; `ps` and systemd on Linux (only built).
