# The server goes over to a new version by itself

**Within ten minutes of being installed, whatever is at work** (the user, Dec 25, very angry, and not for the first time: "Restart the server, it can wait for hours like
that. Everything is supposed to start working again and restore itself. Or does it wait 10 minutes? If it waits 10 minutes, all right. If it's going to wait for hours
again, that's not. Last night my whole queue stood because of this"). It replaces what was agreed on Dec 24, "no limit on the wait, nothing is cut off": with two tasks
at once there's hardly ever a quiet moment, and that day a version installed at 04:58 still waited at 06:45. No notification of a restart. Never ask the user for one, nor offer one: write that the new
version starts working by itself, in ten minutes at most. `backend/update.go`; tests `TestUpdate*`, `TestTryNew`, `TestRevive`.

- **How it hears of it**: it looks every 3 s at the file it was started from; `make install` needs to say nothing. The same code
  signed again is no new version (`codePrint` goes by the program's sections, without the signature). The commit is stamped
  into the build, so the same code from another commit is one: harmless.
- **It's tried first** (`tryNew`): `lunokod trial` of the new file, on a copy of the chats, tasks and settings (an APFS clone, no keys or secrets):
  macOS lets it run, and it reads every chat. If not, the log says why, and the old one stays; tried again after 10 min, and when the
  file changes. An older version without `trial` doesn't pass: going back to one takes the script. Not covered: what
  goes wrong only in the loops, the relay or the migrations of a real start (`loadChats` beyond `readChats`).
- **First it looks for a quiet moment** (`atWork`, `ready`), when nothing would be cut off: no chat's or task's turn, no question waiting for the user, no messages in the queue, no background work,
  no dictation, 30 s since the user did anything in the app, 20 s since Claude's last word (it may go on by itself); then 5 s of quiet. A task that waits out a limit or its turn to merge isn't at work.
- **Then it cuts in** (`due`, `cutIn`): 8 min 50 s after the file was found (`updateCut`) it does what the restart by hand does, below: up to a minute for a moment between two commands,
  and what's cut off goes on by itself after the start. That somebody works, asks the user or has a dev server running is no reason to wait longer.
- **Only what a restart would lose** (`losing`) puts it off: a dictation, a chat, a task, a link or the inbox the disk doesn't take (`docs/storage.md`). For 5 min at most (`updateLate`), then it restarts all the same; the log says for what it waits and when it stops waiting.
  A request that never ends no longer puts it off either (it began the wait anew before).
- **Many installs in a row**: each newer version goes along with the first, and the time counts from the first one's coming (`updater.since`), also when a broken one came in between. So work is cut off once in some
  nine minutes at the most, however often something is installed. A file that comes in the very minute of cutting in isn't tried yet: that one is tried first, then it cuts in, once (`updater.wait`; on Dec 31 it cut in five and seven times in a row instead, 50 s each with no task begun, as the file was looked at too seldom: `TestUpdateCutsInOnce`).
- **It's installed once in half an hour at most** (Dec 31, hgm-e27hqd: each restart cuts off all that work, some 57 minutes of the tasks' time that day, 6%). `tools/deliver.py` counts from the last install; what lands sooner goes there by itself when the time is over, all at once,
  and the run says "server: not yet", with the minutes: a report says the same. The ten minutes count from the install, as ever. **What can't wait, lost messages or a crash: `tools/deliver.py server` installs at once**, then the usual `tools/deliver.py` for the rest.
- **The queue goes on meanwhile.** Only when a task ends and nothing else is at work, the next one starts after the restart (seconds; a minute at most, `holdMoment`, if the user goes on in the app all the while), and
  the app says so (`Auto.hold`). Never held: what the user starts or answers. Before Dec 25 it was held also while others ran (after 30 min, for 10 min of every hour): with a limit on the wait there's no need.
- **What the log says** (`grep update: ~/Library/Logs/lunokod.log`): by when it restarts in any case, every 3 min what it waits for, what it cut off.
- **No message is lost**: requests hold `serving` until they're answered. The server stops only when none is under way; one that comes
  in that second is left unanswered, and the app sends it again 2 s later (the gap is 1-2 s). Messages have a `client_id`, so not twice.
- **launchd refusing the new file** (docs/testing.md, Dec 23): `lunokod revive`, left behind by the old server, registers the job again if
  no new server is there in 30 s.
- **The new server waits for the old one's end**: only one at a time has the state folder (`serve.lock`, `docs/storage.md`, One server at a time).
- **On Linux** the same, with systemd in launchd's place (`KillMode=process`, or the reviver would die with the old server): `docs/linux.md`. A new file comes by `make linux HOST=...`.
- **A released version** comes by itself, over the network, and one that can't stay up is taken back: `docs/release.md`. Not on the user's Mac: a server built from the sources never looks.
- Scratch servers (`LUNOKOD_STATE`) don't, unless `LUNOKOD_SELF_RESTART=1`. To try it whole: a launchd job of its own label with those in
  its plist, `projects_dir` and `relay` of its own, a stand-in `claude` first in PATH, builds that differ by `go build -tags v2`.
- To try the limit: a build with a short `updateCut` (a copy of `backend`, `sed`), a stand-in agent at work, another build moved over the file; started again by hand.
- By hand, when the user doesn't want to wait: `tools/restart-serve.sh`, detached. Below.
- The first time (Dec 24): the server running then couldn't do this yet, nor leave a moment between tasks, so a one-off
  script waits outside for it to be idle, then runs `restart-serve.sh`; it says how it went in `/tmp/lunokod-first-restart.log`.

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
  - `/compact` is done anew; after Stop nothing goes on; a question that was being written is asked again; one the app holds stays (`docs/chat-ui.md`).
- A chat that waits for its limit isn't cut off by a restart: when it goes on stands in its last answer (`Item.GoesOn`, docs/engines.md).
- **A message stays in the chat until the agent has taken it** (Dec 31; before, `goOn` deleted it first, and one no agent took was nowhere). `goOn` marks it "queued" where it stands, takes `meta.cut` off and saves;
  `putMessage` moves it to the end in the same moment as the agent gets it. So the disk always has the message, or `Cut` with it, or both.
  - Refused (the folder gone or closed, no program, no server, no sign-in): "failed", with "Not answered: the agent couldn't take it. Send it again", pictures and files still there. It isn't tried twice by itself.
    One whose picture can't be read isn't sent without it, and says so. The note on the cut goes with the first message that is taken; in a task's session it waits for the next one (`takeCut`).
  - A crash in between: the next server finds it "queued" and says "Not answered: the server stopped".
    Several that waited are answered one after another and stand above the ends of all those answers, so `unanswered` counts the ends against the messages known to be taken; in doubt it's "not answered".
    `TestShuffled`: random orders of messages, ends, limits, taking back, restarts and crashes; none lost, none twice (`SHUFFLES=200`, or `SHUFFLE=<seed>` for one).
  - The same for a switch to another agent and going on after a sign-in (both by `goOn`), what was held during a compact (`sayHeldNow`), and words to a task (`resumeTalks`).
  - A link's message (`linkNotTaken`): the task that asked hears that it didn't go through; news is marked untold and comes again in a minute, under the same ID. After a crash too (`linksLeft`). A question that wasn't taken is no longer "answered" by the chat's next turn.
  - Tests: `TestCutKept*` (all four agents, a lost picture, a crash between the save and the sending, a task, links).
- A task is the queue's to go on with, as before ("Go on with the task.", some 20-30 s after the start); only the user's words to it that weren't taken are sent again here.
  - **A restart is no silence** (Dec 24: after the third one in two hours a task that calmly waited in the background was failed, "ended it
    without saying what came of it", and the user didn't know what to do with it). At the stop each job is marked (`Job.Cut`), and the message to go on
    after it isn't counted as a nudge, whether the turn was cut or had ended while its command ran. Not after a crash: a task that brings the
    server down every time has to end. What is counted, and what the failed task's page says: `docs/task-queue.md`, "The queue".
  - A long command handed over with `lunokod task run` isn't cut off, whatever happens to the server (`docs/task-queue.md`, Long commands); only the computer's own restart ends it, and its task is told so.
  - The task's session is told of the restart, and what ran in its background, with the next message, whoever sends it (`takeCut`); kept over a second
    restart that comes first.
- **A chat whose lock is held** doesn't stop the stop or the update: the others are saved first, 3 s are waited for it, then it goes without it, and the log names it (`docs/starting.md`).
- It holds for SIGTERM too, but not after a crash (nothing was noted), nor when the server was away for over 10 min (`cutFresh`): then "Not answered: the server stopped".
- **An answer cut off by a crash says so** (`crash.go`, hgm-yug38a, Dec 31; until then it just stood there, as if it were still to come). Each save notes whether the agent is at an answer (`ChatMeta.Answering`, not after Stop, nor before
  the message is taken).
  With that and no `Cut`, the next server ends the answer with "The answer broke off: the server stopped" (`Item.Cut`), a notification, and the button "Go on" (`/goon`, `goOnAsked`). Never by itself: a chat that brings the server down would do it over and over.
  - The tap goes the usual way (`goOn`): "Go on." with the note, or the message again, whole, if nothing had been done about it. The messages that waited behind it say "Not answered" and are sent by their own buttons.
  - The same where the server was away for over 10 min, and where no agent would take "Go on." after an ordinary restart: with the reason then.
  - Not in a task's conversation: the queue goes on with a task. A talk in a finished task's session that a crash cuts off is still silent.
  - `Answering` changes with the state, so `setActivity` saves when it does: else a turn's end could be on the disk with "at work" beside it.
  - Tests: `TestCrash*`, `TestShuffled` after each of its crashes, and on the screen `CrashCut` with `tools/crash-cut.sh`.
- **A panic in a `lunokod` command ends the server, on purpose** (`answerLocal`; hgm-h4dua9). Most locks are let go of without a `defer`: caught there, a chat or the whole store could stay locked for good, and a half-made change be saved.
  A crash is over in some 15 s, and what was saved is whole; a lock left held is not over till somebody notices. Nobody can tell from outside which of some hundred locks the command held.
  - Caught only where it's safe: `ordering` (`order.go`), around working out the order of the tasks. It saves and sends nothing and never lets go of the chat's lock; the list goes back to what it was, the trace into the log, an error to the agent.
  - Another such place: only by the same rules. `callAPI` (the apps' requests) does catch all, from the first days, and has that risk.
- Tests, for all that's cut off: Claude's answer, message, question, background, task (`TestCut*`), the turn to merge (`TestCutMerging`), waiting for another project (`TestLinksSite`), the news to the project's chat (`TestNewsRestart`),
  `TestWaitIdle`; Antigravity on its stand-in (`TestAntigravityRestarts`). The real programs with a stand-in model: four restarts in a row on Codex, `LUNOKOD_CODEX=1 go test -race -run TestCodexRestarts`, and OpenCode,
  `LUNOKOD_OPENCODE=1 go test -race -run TestOpenCodeRestarts`.

## Agents end with the server, however it ends

Until Dec 31 a Claude whose server was killed or crashed went on: it finished its command, asked the model again and began the next one, while the new server started a second Claude in the same session and copy (hgm-bgjwrc). `backend/leash.go`:

- **Each agent has a leash**, a small `sh` in a session of its own, whose input is a pipe only the server holds. However the server ends, the pipe closes: the leash sends TERM to the agent's group, after 2 s to what's left of its commands, after 5 s KILL to all.
  Codex and Antigravity end by themselves with their input, commands too: they get 2 s for that first. All four run in sessions of their own: in the server's group launchd would end them with it, with no time to end their commands.
- **The commands too**: each runs in its own session, so the agent's group doesn't reach them, and once the agent is dead nothing ties them to it. So the leash notes the tree under the agent before it touches it, by number and time of beginning.
- **The same way everywhere**: `endAgent`/`now` for one that doesn't listen (`claudeProc.end`, `cxServer.stop`, `agProc.stop`, `ocServer.stop`, `cutOff`) and at the server's stop. `shutdown` waits 3 s and kills nobody itself: whoever isn't gone is the leash's.
- **The next server waits** (`waitForLeashes`, before it reads the chats): each leash holds `leashes.lock` in the state folder. After a crash 1-4 s, 12 s at most; after an ordinary stop nothing.
- **What lives on**: `lunokod task run` (the leash passes by its runner, also while it's still under the agent), sites, copying and landing, `lunokod revive`: the server's own or let go of by their parent. A program an agent's command sent off for good (its parent ended) isn't found either.
- **Claude died, the server lives**: its commands are found by the files of its session they write into (`endOrphans`, `writersOf`), and ended before the task goes on. A command with all its output elsewhere isn't found. Codex and Antigravity killed by themselves leave theirs, as before: they have no such files.
- **Linux**: the same; systemd ends nobody (`KillMode=process`). Under bubblewrap TERM reaches the agent too, it's in `bwrap`'s group. Not with `--die-with-parent`: `bwrap` was gone with the server at once, and the leash, which begins from it, no longer found the agent's commands (seen on GitHub).
- Tests: `TestLeash*` (a deaf agent with a deaf command, one that leaves its command, one that ends by itself, a long command; in the sandbox too), `TestEndOrphans`. Tried on a scratch server with all four, `kill -9` in the middle of a command; on Claude also its own death and SIGTERM.
