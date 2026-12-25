# The server goes over to a new version by itself

The user (Dec 24) asked whether asking for every restart was necessary, heard that a restart is safe and what it
risks, and took the offer: after `make install` the server restarts by itself once nothing is at work. No limit on the wait, nothing is cut
off, no notification (they didn't ask for one). So never ask the user for a restart, nor offer one: write that the new version
starts working by itself once nothing is at work. `backend/update.go`; tests `TestUpdate*`, `TestTryNew`, `TestRevive`.

- **How it hears of it**: it looks every 3 s at the file it was started from; `make install` needs to say nothing. The same code
  signed again is no new version (`codePrint` goes by the program's sections, without the signature). The commit is stamped
  into the build, so the same code from another commit is one: harmless.
- **It's tried first** (`tryNew`): `hegemon trial` of the new file, on a copy of the chats, tasks and settings (an APFS clone, no keys or secrets):
  macOS lets it run, and it reads every chat. If not, the log says why, and the old one stays; tried again after 10 min, and when the
  file changes. An older version without `trial` doesn't pass: going back to one takes the script. Not covered: what
  goes wrong only in the loops, the relay or the migrations of a real start (`loadChats` beyond `readChats`).
- **What it waits for** (`atWork`): any chat's or task's turn, a question waiting for the user, messages in the queue, background work of Claude's,
  a dictation, 30 s after the user did anything in the app, 20 s after Claude's last word (it may go on by itself). Then 5 s
  of quiet. A task that waits out a limit or its turn to merge isn't at work: it goes on after a restart as well. A dev server
  left running in a chat, or a question nobody answers, puts it off for as long as it lasts: agreed ("waits as long as needed").
  The log names what it waits for every 10 min (`grep update: ~/Library/Logs/hegemon.log`).
- **The queue** leaves it a moment (`holdTasks`), always for a limited time. When a task ends and nothing else is at work, the next one
  starts after the restart (seconds; a minute at most, `holdMoment`, if the user goes on in the app all the while). With several going
  at once there's hardly ever such a moment, so after 30 min of waiting no more are started for 10 min, then for 10 min of every hour.
  Not at all while a chat is busy, or while a task at work has something in its background for over 10 min: no telling when it's over.
  Never held: what the user starts or answers, and, while others run, a task added after the new version came (a server's
  breakdown, or what a running task asked for). The times are our guesses.
  - Why (Dec 24): it held with no limit until all that ran was over. One gremlin task waited in the background for hours, and every project's
    queue stood; that task waited for a roboops one, itself held: a circle. Such a circle can last 10 min now, and only if the
    task waited for is older than the new version and the one waiting does so for less than 10 min at a time.
  - The price: with long work always going, the restart comes later, at the first moment with nothing at work. Nothing is cut off for it.
  - The app says so (`Auto.hold`: what it waits for, until when at most): under Auto in the project's tasks, on a waiting task's page, above
    the open ones in all the tasks. Start goes at once.
- **A chat that isn't saved** (a full disk) holds the restart too: `docs/storage.md`.
- **No message is lost**: requests hold `serving` until they're answered. The server stops only when none is under way; one that comes
  in that second is left unanswered, and the app sends it again 2 s later (the gap is 1-2 s). Messages have a `client_id`, so not twice.
- **launchd refusing the new file** (docs/testing.md, Dec 23): `hegemon revive`, left behind by the old server, registers the job again if
  no new server is there in 30 s.
- **On Linux** the same, with systemd in launchd's place (`KillMode=process`, or the reviver would die with the old server): `docs/linux.md`. A new file comes by `make linux HOST=...`.
- **A released version** comes by itself, over the network, and one that can't stay up is taken back: `docs/release.md`. Not on the user's Mac: a server built from the sources never looks.
- Scratch servers (`TOWER_STATE`) don't, unless `TOWER_SELF_RESTART=1`. To try it whole: a launchd job of its own label with those in
  its plist, `projects_dir` and `relay` of its own, a stand-in `claude` first in PATH, builds that differ by `go build -tags v2`.
- By hand, when the user doesn't want to wait: `tools/restart-serve.sh`, detached. Below.
- The first time (Dec 24): the server running then couldn't do this yet, nor leave a moment between tasks, so a one-off
  script waits outside for it to be idle, then runs `restart-serve.sh`; it says how it went in `/tmp/hegemon-first-restart.log`.

## The restart by hand: a minute at most

It was 10 minutes. The user (Dec 24): "what's the point of waiting those 10 minutes? If we restart and everything goes on working, why wait?
Let's wait a minute, say". A task works for tens of minutes in one turn, so it was cut off all the same.

- **The wait** (`waitIdle`, `shutdown.go`): until nothing is busy for 3 s; from the 30th second on, also at a moment **between two commands** of all that
  work at once (`lullNow`: no command runs, no answer is being written in a chat), so a commit or an install isn't torn in the middle; at the
  50th second in any case. The rest of the minute is for requests under way (`stopServing`) and the engines' end. Background work isn't waited for.
  With several at work such a moment may not come, and one of them is cut in the middle of a command. Stopping each at its own moment was left out:
  a chat stopped before the others would lose what's sent to it meanwhile.
- **What was cut off goes on by itself** (`cut.go`). At the stop each chat notes what it had under way (`meta.cut`), and from then on nothing its engine says is saved
  (`Chat.down`): "Stopped" and the like came in by that. After the start (`goOnAfterRestart`), on any engine:
  - an answer cut off: "Go on.", from "After a restart", with a note to Claude or Codex on what happened;
  - a message not taken yet is sent again as it was, with its pictures, files and secrets, under its own id; into an answer cut off, with that note;
  - the turn is over but it waited for a command in the background: told that the command is gone (Codex too since it's woken by one, hgm-u5tgxu);
  - `/compact` is done anew; after Stop nothing goes on; a question to the user is asked again.
- A task is the queue's to go on with, as before ("Go on with the task.", some 20-30 s after the start); only the user's words to it that weren't taken are sent again here.
  - **A restart is no silence** (Dec 24: after the third one in two hours a gremlin task that calmly waited in the background was failed, "ended it
    without saying what came of it", and the user didn't know what to do with it). At the stop each job is marked (`Job.Cut`), and the message to go on
    after it isn't counted as a nudge, whether the turn was cut or had ended while its command ran. Not after a crash: a task that brings the
    server down every time has to end. What is counted, and what the failed task's page says: `docs/projects-list.md`, "The queue".
  - The task's session is told of the restart, and what ran in its background, with the next message, whoever sends it (`takeCut`); kept over a second
    restart that comes first.
- It holds for SIGTERM too, but not after a crash (nothing was noted), nor when the server was away for over 10 min (`cutFresh`): then "Not answered: the server stopped".
- Tests: `TestCut*`, `TestWaitIdle`; four restarts in a row on the real Codex with a stand-in model: `TOWER_CODEX=1 go test -race -run TestCodexRestarts`.
