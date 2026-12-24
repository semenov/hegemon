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
- **The queue** leaves it a moment (`holdTasks`): when a task ends and nothing else is at work, the next one starts after the
  restart. With several going at once there's hardly ever such a moment, so after 30 min of waiting (our guess) no more are started until those
  that run are over. What the user starts or answers isn't held, and while a chat is busy nothing is.
- **No message is lost**: requests hold `serving` until they're answered. The server stops only when none is under way; one that comes
  in that second is left unanswered, and the app sends it again 2 s later (the gap is 1-2 s). Messages have a `client_id`, so not twice.
- **launchd refusing the new file** (docs/testing.md, Dec 23): `hegemon revive`, left behind by the old server, registers the job again if
  no new server is there in 30 s.
- Scratch servers (`TOWER_STATE`) don't, unless `TOWER_SELF_RESTART=1`. To try it whole: a launchd job of its own label with those in
  its plist, `projects_dir` and `relay` of its own, a stand-in `claude` first in PATH, builds that differ by `go build -tags v2`.
- By hand, not waiting for background work and 10 minutes at most: `tools/restart-serve.sh`, detached, when the user doesn't want to wait.
- The first time (Dec 24): the server running then couldn't do this yet, nor leave a moment between tasks, so a one-off
  script waits outside for it to be idle, then runs `restart-serve.sh`; it says how it went in `/tmp/hegemon-first-restart.log`.
