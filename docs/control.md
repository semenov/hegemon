# The server, run from the Mac app (hgm-8z6cxg, Dec 25)

The user: "there should be some link between the Mac client and the Mac server, locally, so that one can manage the Mac server through a graphical interface too".

## How

Commands of the program itself, which the app starts as it does `version` and `uninstall` (`RunHere`). No relay, no internet; all but the folder's change work with the server hung, crashed or not started. `backend/control.go`; with `--json` for the app.

- **`lunokod status [--check] --json`**: `state` `none`, `stopped` (installed, launchd doesn't have it), `failing` (launchd starts it and it ends), `starting` (under a minute old, no answer yet), `silent`, `running`; `version`, `built`, `folder`, `log`;
  `server` only if it answers: its own `version`, `since`, `online` (the relay), `working` (names for the warning), `until` (a new version waits, the restart comes by then). `--check` asks for the latest release (`latest`, `update`, or `offline`): only on opening the section, it needs the network.
  A server from before answers without `server`.
- **`lunokod restart --json`**: SIGUSR1, so all of `docs/restart.md` holds. No answer: SIGTERM, 15 s, SIGKILL. Not running: the service is registered again. Steps `waiting`, `ending`, `starting`, `running`; errors `none`, `service`, `start`, `back` (a new version that didn't start was taken back), `other`.
- **Updating** is `InstallHere.run`, there already: it works without a server too. `lunokod update` needs nothing new.
- **`lunokod folder [<folder>] [--check] --json`** (only in a terminal since hgm-vjbxzc: one working folder, the app doesn't offer another): `folder`, `kept`, with `--check` only what would come of it, or `error` with an English `text`. The server does it, at once, without a restart (`moveRoot`). Not from an agent's session.
- **`lunokod log --share <file>`**: the log to give to somebody. `lunokod log` says where the real one is.

## Another folder for new projects

**What was a project stays one, where it lies**: those of the old folder become connected ones (`docs/places.md`) with the same names, chats and copies; nothing is moved. What's in the new folder becomes projects too. Back again works the same. HQ goes along, and its agent is told.
Refused: `~`, `/`, programs' folders, a git repository, and all that macOS guards (Documents, the Desktop, iCloud, other disks): the list reads that folder all the time, each new build would ask again. While HQ works: refused too.

## The log to give away

The real log has projects' names, paths, commands and the pushes' words. Taking those out would always miss something, so it's the other way round (`sharelog.go`): a line is put together anew from our own source's words (`log_formats.txt`), with numbers, IDs, times, and of an error only
phrases on a list (`harmless`). All else is "…", and lines we don't know are only counted. A new `log.Printf`: `WRITE_LOG_FORMATS=1 go test -run TestLogFormats`, or the test fails. `%d` and `%f` are shown as they are: nothing secret by those.

## A report of a problem (hgm-kmntg4, Dec 31)

Settings, App, "Report a problem"; also a quiet line on the first screen, where there's no computer yet (`PairView`). The person writes what happened, an email if they want an answer, sees all that goes with it word for word, and sends.
`Views/ReportSheet.swift`, `Model/ProblemReport.swift`, `relay/reports.go`; the server's part is `GET /api/log`, the same text as `lunokod log --share`, its last 48 KB.

- **The way**: from the app straight to the relay over HTTPS, `POST /v1/report`, so no computer is needed; from there by Resend, as the sign-in letters, to `REPORT_MAIL` in the relay's environment (`docs/mine.md`). No new service. The relay can read it: the only thing an app sends it in the open, on the person's own tap; its page says so.
- **None is lost on the way**: it lies in `<data>/reports` until its letter is out (tried every ten minutes), a month at most, 200 of them. Without `REPORT_MAIL` they wait. The relay's log says "report: one came", nothing of it.
- **Limits**: 5 at once from a network, then one in ten minutes; at most 10 letters at once and 20 more over a day, since Resend's free 100 a day are the sign-ins' first.
- **The app's log is clean by itself**: `Log.add` takes `LogWords`, not a String. What's written out in the source is ours, what's put in by `\(…)` is "…" in the clean line, unless it's a number, an error (domain and code) or said to be ours: `\(ours: …)`, only for words of this source.
  So a new line in the log can't let out a name by forgetting something. It's in memory only: after a crash it begins anew.
- When it can't be sent, the words stay (`report.words`), and "Copy it all" gives the whole. A relay from before it answers 404, said as "doesn't take reports yet".
- Sent again after a lost answer it comes once: the ID is made from the words.
- Not on Android yet: `docs/protocol.md`, Reports.
- Tried: `relay/reports_test.go`, `ReportTests`, the UI test `Report` (`testFirst` with no computer, `testSettings`) with a scratch relay started with `REPORT_MAIL=x@example.com` beside `MAIL_FILE`.

## One built from the sources

Restart, folder and log are the same for it. Not updating and removing: those stay `make install` and by hand, as before.

## The app (the user picked, Dec 25: "Yes, variant 1", all of it in the section at once; drafts in `tools/server-drafts`)

- `Views/ThisMacRows.swift`, `Net/ServerHere.swift` (one shared state, asked every 3 s while it's on the screen; what's out, every 10 min, since that takes the network). Rows: the server, Log, Remove, and the old voice input where the app had put it (`docs/dictation.md`, The Mac app). On a Mac that's only a screen: one row, Install.
- **Restart asks only when somebody is at work**, and names them, as of that moment. Update: with nobody at work the server goes over at once, else by itself in ten minutes, and the row says by when.
- **The same server's row is under "No connection"** in the list when it's this Mac's (`OfflineNote`, `here`), so there's no looking for the settings when it's down. The note's advice ("check that it's on, awake…") is left out there: one sits at it.
- A server from before `status` (0.1.0): the row as it was, with its version and Remove, nothing else.
- `folder`'s errors are in `russian.json`; `TestMoveRoot` looks after that.

## Tried

`control_test.go`; a trial service with a scratch `HOME` and `LUNOKOD_SERVICE`, its relay out of reach: restart, a server stopped with SIGSTOP, booted out, a broken new version with and without `lunokod.old`. Not tried: the server switched off in System Settings, Login Items; `ps` and systemd on Linux (only built).
The app: `tools/vm.sh test server`, the whole section in the virtual Mac with real clicks: a restart with nobody at work and with an agent at work, the log saved and opened, the server hung, stopped, with a new version out, without a network, ending at its start.

## The commands' help

- `--help`, `-h` or `help` after any `lunokod` command only prints its help (`backend/help.go`): `main` looks for it before anything else, since `logout --help` once signed out.
- After `--` it's another program's (`lunokod use phone -- make --help`). A new command needs a line in `helpText` or a case in `helpMore`; `TestHelpOfEvery` reads the names from `main.go`.
- `logout`, `install` and `update` refuse any word after them.
