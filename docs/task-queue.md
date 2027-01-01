# The queue of tasks: several at once, long commands, by the clock, limits

Copies and merging: `docs/task-copies.md`.

## The queue

- The queue (`backend/auto.go`, was "auto mode"): on for every project. The Auto switch at the top of the project's tasks holds it
  (`Auto.Paused`); it no longer turns itself off when the user writes. Each task has a switch too (`Todo.Auto`, on for new ones): off,
  it waits for Start. Both are called just "Auto", with a note under it for what happens now (`AutoSwitch`): labelled "Waits for you to
  start it", the task's read as if waiting had to be turned on (the user, Dec 23). Tasks from before this have it off: the user's old notes mustn't begin by themselves.
  - Order (`nextTask`): what the user started or answered (`Go`), then the automatic ones in the list's order.
    The list is kept in that same order (`askedFirst`; the user, Dec 24: an answered task stood third, behind what continues the
    running one, though it would have gone next): those being done, those answered or started in the order the user did that, with what
    continues them after, then the rest. One put before them on purpose, by a drag or by the manager, stays there (since Dec 26, "The manager keeps the order"; until then a drag snapped back). What they came in front of still continues its own
    task: `askedFirst` writes that one's ID in `After`. One started before the task it was to continue goes on its own (`Follows` off).
    No two have the same `After`: one switched to "Begins after it" in between takes the place, and the other goes on after it (`editTodo`, `TestSeamCancelContinuedTwice`).
    `TestAskedNext`, `TestStartedBeforeItsTask`.
  - Start is "do it next": it doesn't interrupt a running one. Stop on a running task turns its own switch off, the others go on.
  - The rules go with the task (`autoRules`): decide ordinary things, say what was assumed, ask nothing (permission requests and
    AskUserQuestion are denied, `autoAnswer`), end with `lunokod task done|blocked`. A turn that ends without that: "Go on with the
    task", with the task's text again (a short one was answered in a word, then "the task" meant nothing to Claude), 3 times in a row, then
    failed. Any command or step since the last message begins the count anew (`workedLast`), a restart of the server isn't counted (docs/restart.md),
    and 20 in all is the end in any case (`autoAsks`, our guess): one that looks at the clock in every turn would go on forever. `TestCutTaskManyTimes`, `TestNudgesEnd`.
    A failed task's page has Continue (`starttodo`): one tap, the same session; the text and the push say so. `FailedTask` in the simulator. An error: 3 more tries, 5 min apart. `TestAutoErrors`.
  - Two failed in a row, or `lunokod task stop` (the project is broken), hold the queue, with a notice and a push.
  - A limit is waited out, the week's too since it's no longer a night's run ("the tasks wait", a push); paid extra usage counts
    as used up, except for what the user started by hand. Since Dec 27 tasks stop a little before the end, see "Paused before the limit" below. `caffeinate -i` holds the Mac awake while a task runs or a wait is under 12 h.
  - `autoLoop` looks every 10 s, which also covers a server restart mid-task (`TestAutoRestart`); while the server waits for idle
    chats to restart, nothing more is started. Onto a new version it restarts by itself in ten minutes at most, and holds the queue for that for a minute at most (docs/restart.md).
  - Risk told to the user: a mistake early on carries into later tasks (one folder).
- The queue and background work (Dec 24; the user: "a turn that came back doesn't mean the session is finished"):
  - In a task's session the queue waits while anything runs in the background, but ten minutes at most (Long commands, below); the card and the page now say what and for how
    long (`Todo.background`, computed, never saved). If nothing is heard of it for 15 minutes after Claude's last word (then 30,
    60...), or Claude has been silent for 8 times that while it writes on, Claude is asked to look (`hanging`, `hangNote`): a forgotten
    server held the queue for good. That's not a nudge and never fails the task.
  - What the project's chat left running holds the next task back too: it may be a build in the same folder. Only while it's alive:
    heard of in the last 10 minutes, and for 2 hours at most, so a dev server doesn't stop the night's work. The tasks' screen says
    what it waits for (`Auto.Behind`). Once it ends, Claude gets 20 s to go on with it first. Start and an answer don't wait.
  - The times are our guesses, not the user's. The server's own restart waits for background work ten minutes at most (docs/restart.md), the script's doesn't (a minute); the task is nudged after it.

## Several at once

- Several at once (`backend/lanes.go`, Dec 24, step 1 of the plan's "Several tasks at once"): a task that changes nothing in the project's files
  (`Todo.ReadOnly`, `readonly` in the app's JSON; `lunokod task add --read-only`) doesn't wait for its turn nor take one. At most 4 at once
  in a project (`maxAside`, 2 until Dec 31; ours: all tasks draw on one subscription's limit), beside the one that changes files (`maxTurns`).
  - Claude in the chat marks it when the user's words make it clear (`workPrompt`, `promptRev` 6); on the task's page the switch "Changes no
    files" shows it and changes it until the task starts (after Stop too). On cards an eye beside the time.
  - Not only words: its Claude runs under `sandbox-exec` with the project's folder closed for writing (`guarded`), so all it starts is
    too; also the repository a worktree belongs to. Nested sandboxes don't work: `swift build` and `xcodebuild` may fail there, browsers start with `--no-sandbox` (`readBrowser`; Codex: `docs/codex.md`), `launchctl bootstrap` doesn't, the
    rules say so (`readRules`). If macOS ever refuses the profile (`canGuard`), these tasks take their turn as the others.
  - It starts at once, also in the middle of the chat's own turn. The project's Auto switch holds these too.
  - If something has to be changed, it adds a task; with `--after <its own key>` that goes on in the same session, where Claude is
    started anew without the guard (`openRoomAs`) and told so. It can't `lunokod task stop` the queue. Its runs have no commits: what's committed
    meanwhile is another's.
  - Each task being done has its state in `Auto.Jobs` (sent, report, error, tries, its own wait), before in `Auto` itself: `UnmarshalJSON` reads
    that, so a restart onto the new server loses nothing. `Auto.Until` is the queue's wait only; a task's is `Todo.until`, computed for
    the app. `Auto.now` stays for older apps: the first of them. `jobs` is never null: the app tells an older server by its absence.
  - What it continues (hgm-39quhh, Dec 28; the user, of a gray "continues · 8m" on the page: "What does it mean? It continues what?"): the server names that task, `Todo.Continues` (`backend/continues.go`), with its title as it is now.
    Before that one is done, by the order's own rule (`Chat.continues`), not simply the one above; then it's kept, so it stands also once this one runs and is done; a deleted one is still named, with no page to open.
    Tasks from before have it only where one task alone of their session was there earlier; else the page says "Continues an earlier task", with no guess. On the page a row under the head (`ContinuesRow`): the title, the ID, what it means; a tap opens it.
    On a card not begun, the line "Continues: <title>"; the word beside the state went. Switched off once that one is done, the task loses its session too (it went on in it all the same). `TestContinues*`; `Continues` (UI test), staged by `tools/stage-continues.py`.
  - What continues a task is bound to it by name once it starts (`Todo.After`): with several running, "the one before on the list" is no
    longer sure. Two tasks never run in one conversation (`held`).
  - A task's session may `lunokod task list` and is told to before it adds one: two at once found the same bug and each filed it (real Claude, Dec 24).
  - Two failed in a row hold the queue whichever kind they are.
  - The app: a line for each in the project's row (the row grows by a line for each beyond the first), each with a Stop of its own on its page and
    in its session. `TestAside*`, `TestGuard`, `TestAutoFromBefore`; `AsideTasks` in the simulator.
- Who does a task (Dec 24): Claude, or a model of Codex's picked on its page (`Todo.Model`, `lunokod task add --codex`) or of OpenCode Go's (`--opencode`): `docs/codex.md`, "Tasks on Codex", `docs/opencode.md`, "Tasks on OpenCode".
- Several small tasks in one session (`backend/together.go`, Dec 24; the user: take a few small ones like it at once, "so we see the progress of each,
  and both are in progress, or both done". Adding small things as points of one common task was turned down: each is to be seen apart). The rest is ours:
  - A session that starts gets what waits on the list (`offer`: ID, title, 300 characters, 12 at most) and may take along those both small and about the
    same place: `lunokod task take <ID>...`, 4 tasks in all (`maxTogether`). "Small and alike" alone wasn't enough: real Claude took an unrelated quick
    one too, until the rule said that being small isn't enough. The size is its judgement; what the server refuses is in `cantTake`: by hand, `--after`,
    read-only, alone, another model, begun before, with a secret, a command. Nor while the queue is held, or after the first commit or report
    (`justBegun`). One that turns out large goes back: `lunokod task leave <ID>`.
  - They share a room. One is its lead (`meta.Task`; its `Job` has the session's state), the others' jobs name it (`Job.Lead`); ask `Auto.lead` for errors,
    waits and the merge, `together` for the IDs. `doing` counts sessions, not tasks.
  - `done`, `blocked`, `step` take an ID. Without one a step goes to all, a report is refused while there are several. A report with others left ends
    that task at once (`reportOne`), and the lead passes on (`passLead`); the last one ends with the turn, as always. So one with a question holds up nothing;
    answered while the session still works, it waits for it (`held`) and goes on there.
  - What ends the session is for all: Stop (the app says "Stop all 3"), errors, silence, a limit. They keep `Todo.Group`, and taking up one takes up the
    others (`rejoin`), but not after Stop: then each waits for its own Start. A failure counts once and pushes once.
  - Commits are told apart by their "Task:" line (`ofTask`, `TaskRun.With`); one that names none counts for all. A task's time is from its taking to its
    report, so the times of such tasks overlap: don't add them up.
  - In a copy they share the branch `<lead>-together`, merged once; a task's own branch stays free for its unfinished work. The last one
    blocked with commits there gets that branch as its own (`keepBranch`).
  - The app: `Todo.with` (keys): "In the same session" on the page. "+2 more" in the session's header and the small stack count those running now (`Todo.mates`): `with` keeps the ones already done too.
  - One card for them (`Views/SharedCard.swift`; the user, Dec 25, with 2 at once set and "In progress · 3" on the screen: "what kind of joke is this"; they agreed to one card, "together, one agent",
    counted as one). `Todo.works` groups those running in one room, and everything about "In progress" goes by it: the main screen's count, all tasks, the project's list. So it's the number "At once" limits. The rest is ours:
    - Each task has a row of its own with its number, which opens its page. The step (the latest of any), the state and the time are there once, and a tap on them opens the session.
    - In the project's row on the main screen they are one small card with a line for each title: the tap opened the same session from each.
    - One that is done, stopped or needs the user leaves the card for its own section; the last one left has an ordinary card.
    - Apart, with the small stack and "+2", they stay where it's about one task: a search's results, a card in the chat. "5 tasks" by the chat's box and Open, Needs you, Done count tasks.
    - The time is of the one worked on the longest (`began`); no forecast, as what's usual is known of tasks done alone.
  - Measured with real Claude on a toy project with a 40 s install: two alike took 60 s together, and 54 s + 55 s apart (with an unrelated third 119 s against 166 s; one run each). What's saved is about one
    session's reading, build and install for each one taken; in a real project more, as they're longer.
  - `TestTogether*`; `TogetherTasks` in the simulator (docs/testing.md).

## Long commands

- Long commands (hgm-bfdg6r, `backend/long.go`, `long_runner.go`; the user, Dec 25: "the session does nothing, it just waits for a job in the background… it takes a lane in our queue, and if there's one lane, everybody stands in line".
  Of three ways they picked "our own mechanism of running jobs, not tied to the session"):
  - What takes longer than about ten minutes a task hands over: `lunokod task run --title … --then … [--no-files] -- <command>`, then `lunokod task wait`. No setting. `lunokod task runs`, `lunokod task halt r1`. Five at once in a task.
  - **The server doesn't run it**: that would give it more rights than the session has. `lunokod task run` itself starts `lunokod runner <folder>`, in the session's sandbox and environment, in a session (setsid) of its own; so it outlives the agent, its program and the server.
    The server only reads what the runner leaves in `<state>/runs/<link>/` (Antigravity's: in its mail folder, its sandbox lets it write only in temporary ones): `alive` (a lock held while it lives, so a crash or a reboot is seen as "cut off"),
    `output` (128 MB, and one such before it), `state.json` (how it ended); `stop` asks it to end. Read with care, since the sandboxed command can write there: no links. The folder is kept for a week.
  - What the agent's checks let through is judged by the command after `--` (`startsOther`, the gate's prompt, `homeSearch`). `lunokod secret run X -- lunokod task run …` is refused, the other way round is right: else the output would hold the secret.
  - It's a link of the kind `run` (`links.go`), so waiting, news, waking before tasks not begun and a restart are the same as with other projects' work.
  - **The place**: in a copy it goes to the next task at once, the copy stays with the one that waits, uncommitted work and all (`Todo.Holds`), and the next gets another.
    At most 3 kept so, or as many as go at once if that's more, and 20 GB free on the disk (`maxHeld`, `diskLeft`); else it keeps its place and gives it up
    as soon as it can. Copies beyond how many go at once are removed after a day unused, an hour with the disk nearly full. In the project's folder itself the place is kept (`Job.Waits`), and the page says why; not with `--no-files`, then the folder is left as for a blocked task.
  - Told: ended, failed (exit code), stopped (by whom), cut off, or quiet for 15 minutes (then 30, 60…; 5, then 10, 20… when others wait for what it holds, next point;
    or once a day however much it writes), with its last 15 lines, what was noted for then, and how long the computer slept meanwhile. A turn that ends without `lunokod task wait` is taken as waiting.
  - **A quiet command with a line behind it** (`backend/queue.go`; hgm-7a3kn5, the user, Dec 26: twice in one night a `multipass exec` had done its work and didn't end, held `lunokod use mac-bench` and three other tasks with it, and was found only when they asked). The first was told
    of after 30 minutes, the second had been quiet for 18, so nobody had been told: silence was counted the same whether somebody waited or not, and those in line look alive, they write "waiting for…" every 30 s.
    - Who holds and who waits is read from the list of processes: a `lunokod use` with a process under it holds, one without waits. So it works for any project, agent and script, also where `use` is deep in one, and for those started before an update. `Link.holdsUp` for a long command.
    - **Nothing is ended by itself**: silence doesn't tell a hung command from an honest one, nor does the processor (a hung `multipass exec` took nearly a core, as a working one does).
      The task's session looks; if it has no place for a minute (three with no line), the project's chat does (`tellQuiet`), and again after each longer silence.
      Both are told that work in a container or a virtual machine may be over though the command hasn't returned (`insideWords`). In `longRules`: what's left running there is to write into a file and be stopped at the end. Probably that kept the second one open; it wasn't checked.
    - A session that holds something by a command of its own, not handed over (`lookHeld`, every 30 s): its turn over, it's asked after 5 minutes, not 15 (`hanging`); in the middle of a turn nobody can ask it, so after 10 the project's chat hears (`newsHolds`).
      `lunokod task runs` lists these too, `lunokod task halt <task> <number>` ends one process under them.
      Whose it is stands in the process's environment (`LUNOKOD_CHAT`; macOS shows that of our own program, not of `/bin/sh`).
    - The task's own session sees the processes too (`lunokod task runs`) and ends one with `lunokod task halt <number>`; the rest of the command goes on. In the live check Codex had halted all of it and lost the result the script was still to fetch, and OpenCode's gate
      refused its `kill`, so it waited on for a hung command (`TestHaltOneProcessOfOwn`).
    - The computer's sleep isn't silence (`noteAwake`).
    - Not covered: held from somebody's own terminal; a command that goes on writing though it hangs.
    - `TestQuietWithLine`, `TestSessionHoldsLine`, `TestAsleepIsNotQuiet`; live `LUNOKOD_PARITY_ONLY=line,slow` (hung; honestly slow).
  - Stopping or deleting the task ends its commands. The computer is kept awake while one runs. The user can write to the task meanwhile (a talk, as with a blocked one).
  - One that still waits the old way, for its own background work, counts as not at work after ten minutes (`Job.Away`): another starts beside it, in a copy only, and it may go on beside that.
  - The app: "Long process running" («Идёт долгий процесс»; until Dec 27 "Waits for a run", which told nothing to who doesn't know how it works) on the card with the time and the last line; on the page its output, Stop and "Then: …" (`LongRuns`).
    The chat hears that the task waits, not of each command's end.
  - `TestLong*`, `TestAwayInBackground`, `TestSpareCopies`; UI `LongRuns`; the probe `long`.

## By the clock

- **By the clock** (`backend/schedules.go`, `schedules_say.go`, `Views/SchedulesPanel.swift`; hgm-kwjt8q, Dec 31): a task that starts at a set time, once or again and again ("every morning at 9", "on Mondays", "tomorrow night").
  - Made by words in the project's chat: `lunokod task schedule add --title … --at 09:00 --on weekdays`. Only in a turn with the user's word in it, never by a task's session: it goes on for months.
    In the app a quiet line over the list of tasks, "On schedule", with the next time; behind it a panel: pause, change, start now, delete, its runs. Nothing is shown where there's none.
  - When its time comes it puts an ordinary task on the list (`Todo.By` "schedule"), so the queue, the limits, a list on hold and the reports are as ever. The task is no card in the chat, and the manager hears only what came of it, not that it began.
    A run's note tells the agent the rule and the run before.
  - **In the general chat it's a message to that chat** (`From` "On schedule"), which has no tasks: so comes a morning's summary of all projects; the agent looks with `lunokod task list` and the answer gives the notification. It counts as the user's word (`turnBy`).
    While the agent is busy, signed out or at its limit it waits. Nobody has one unasked. From there `--project` sets one up in a project.
  - `Next` is kept in `schedules.json` (in the daily copy too). Missed while the computer slept or was off: done once, whatever the number, as soon as the server looks (every 10 s). The computer isn't woken for it. In an archived project the time passes by; one for once is paused then.
  - If the last run is still on the list (waits, goes, asks the user), the next is passed over and noted (`Over`). One that failed holds nothing up, or a night without a network would end it all; two failures in a row stop the list anyway.
  - `Next` is worked out anew at each look (`anew`): else one worked out while the clock was years ahead, or in the time zone before a flight, was waited for. Go looks at the zone once, at the start: `zone.go` follows `/etc/localtime`. `TestSeam2SrvClockBack`, `TestSeam2SrvZone`.
  - A run's task has the ID `<schedule>-<its time>`: a server that died between adding it and noting so doesn't add it twice. What was for once is gone after its time, its task stays in the history.
  - The time is by the computer's clock, days of the month past the month's end are its last day. More than times and days (every other week, "every 20 minutes") wasn't built.

## Paused before the limit

- **Paused before the limit** (`backend/spare.go`, hgm-4gdwq9, Dec 27; the user: "can we put all the tasks on pause when we see the agent is at some 95% of its limit, so that it doesn't die at 0, and take them up again
  automatically once it resets"). The rest is ours, and nothing of it is a setting (a lower ceiling and an even pace are: `docs/pace.md`):
  - From 95% of the 5 hours; from 98% of a week or a month, since 5% of those is hours of work and the reset may be days away. What's left is for the user's chats. **For tasks only**: they go by `taskLimit`/`lowOf`, all else (chats, the
    manager's news, compacts, models, other agents offered) by `limitOf`, the limit really used up. Each limit holds its own tasks (`payer`; Antigravity's Gemini and its others apart; Opus's or Sonnet's own week only those on it); a paused one gives its place to another agent's (`givesWay`).
  - **A task being done is broken off between two steps** (`ease`, `betweenSteps`): not in the middle of a command, an edit, a question or while a message is on its way. Subagents are waited for until 98% (99%), for they use the limit up themselves.
    Commands in the background go on (after the user's Stop Codex's and OpenCode's are ended, here not: `Chat.easing`), and so does `lunokod task run`.
    An agent woken by the end of one is paused again; Codex, which we wake ourselves, hears of it when it goes on (`Job.Ended`): woken, it began one more step each time (seen live). One whose turn it is to merge is let finish: the others wait for it.
  - It's a Job that waits (`Until`) with `Spare`; the session, the copy and the count of nudges stay, and on going on it's told why it stood (`spareNote`). In the statistics it's a pause for the limit, not work.
  - **After the reset the old numbers wake nobody**: a window whose time is over holds the tasks until the agent itself says how it is now (asked every minute), half an hour at most (`spareTrust`), for one that can't be asked.
    A better plan or an early reset lets them go too (asked every 10 minutes).
  - **What the user starts, answers or writes to meanwhile is done** (`Job.Own`), to the very end of the limit; "Go on now" on the page of a paused one (`starttodo` for a running task) does the same. A start or an answer by an agent without the user's word waits (`pressing`, `startFrom`).
  - Seen: "Paused till 15:05" on the card, why and "Go on now" on its page, a line under Auto, a notice in the session. One quiet notification for each limit and reset, whatever the number of tasks and projects (`tellSpare`, `spare-told.json`). The chat's agent isn't told by a
    message, which would take from what's left; `lunokod task list` says it.
  - Fields for the app: `limit` with `spare` (percent left) in a task, `spare` in `auto`, `low` in `moves` (not offered for a task). An older app says "the limit is used up".
  - Used up to the end meanwhile (the chats do that): `Left` is 0, `spare` isn't sent, and every place says "used up", with "Goes on later" on the card, not "1% is left" (hgm-5dscyx). `laterTill` in the apps is the time without `spare`.
  - Tests: `spare_test.go`; live, with the limit staged (`lowStaged`): `LUNOKOD_PARITY_ONLY=spare`; the screens: `TaskSpare` (docs/testing.md).
