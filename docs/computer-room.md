# What tasks share on the computer: things there's one of, the line for them, room for heavy commands

Part of "In copies" (`docs/task-copies.md`) until Dec 31.

## What there's one of, and the line for it

- **One's own first, the lock last** (the user, Dec 31: "of course it's better to try so that it locks nothing, and tasks can work in parallel"): the tasks' rules (`copyRulesText`) and `parallelSteps` say to take another port, data folder, simulator;
  only what there's really one of is held, for the command that needs it and not the build before.
- What a task made outside the project (containers, simulators, machines, processes) is noted by `lunokod make`, shown on its page ("Made outside the project", `TaskMade.swift`: what stays each with why, what's removed in one line; nothing if there's nothing) and removed after it:
  `docs/instructions.md`, Cleaning up.
- Things there's one of: `lunokod use <name> -- <command>` (a file lock in `~/.lunokod/locks`, free when the command ends; for all projects of the Mac, so a project's own thing is named with its name; Codex's sandbox may write there). Lunokod's
  simulators: `tools/sim.sh`.
- **The line for such a thing is honest, and the manager may change it** (`backend/line.go`, `line_move.go`; hgm-mwyvn4, the user, Dec 26: "make it honest too, and let the project's manager change the priority… so that one can look and understand what's going on").
  Until then everybody waiting tried the lock twice a second, and whoever happened to try first got it.
  - Each `lunokod use` has a ticket in `~/.lunokod/locks/.line` (`w-k7qd`), held by a lock of its own as long as it lives: one that died, was stopped or cancelled is out at once. No server is needed. A stopped process (SIGSTOP) keeps its lock but not its beat, so the others go past it after 15 s.
  - The tickets only give the order; that two never hold one thing is the lock on the thing itself, as before. So a `lunokod use` from before the update gets on with them, its turn by chance.
  - Several things (`a,b`) are taken all at once or none. The one that came first for either is waited for, also where the other thing is free: else it could wait for ever.
    A `use` inside another (it holds a, asks for b) goes before those that wait for a (`ticket.ahead`): they can't go until it's done.
    It's known by `LUNOKOD_USING` in the environment: not if a script empties that, or if the outer one is from before Dec 26. Then a third that wants both can lock all three up, as nesting in different orders always could.
  - `lunokod task line [<name>]`: who holds, who waits, in the chat (what its own commands are in line for), in HQ (all), in a task's session. `lunokod task move <w-…> --first | --last | --before <w-…> | --after <w-…>`, why on standard input: the chat and HQ only. What has begun isn't interrupted.
    The place is in `moves.json` there, written by the server and read by those waiting, so it holds without the server too; the places are the old ones given out anew, so who comes later is behind all.
  - **A project's manager moves its own project's commands, and never past another project's that wants the same**; its own can be moved back behind that one. HQ moves any. Our choice (the chat's suggestion): the other project's manager would know nothing of it.
  - The user sees it on the task's card ("In line for …: 2 of 3, now “…”") and page (the whole line, who was moved, by whom and why; `Views/TaskLine.swift`, `Todo.Things`), and in its history (`evLine`). Only while somebody waits. Nothing for a chat's own commands but their row in the others' lines.
  - The role: `linePrompt`, `lineHere`, `promptRev` 29. `TestLine…`; live `LUNOKOD_PARITY_ONLY=order`; UI `ThingLineLook`.

## Room on the computer

- **Room on the computer** (`backend/load.go`; hgm-ubqr36, the user, Dec 31: "they should also take into account how far the machine's resources are used up. Say, they want to start so many virtual machines that it doesn't fit into the memory").
  What's heavy waits while there's no room; all else runs as ever, and nothing that runs is stopped.
  - `lunokod heavy [--memory 4G] [--disk 10G] -- <command>`: a big build, a whole test run (2 GB, 5 GB and the processors if it says nothing).
    `lunokod make` reads from its command what a machine, a simulator, a container will take (`needOf`: `--memory`, `--disk`, else what's usual) and waits too; a volume, a network, a script don't.
    `lunokod load`: what's free, what heavy runs and waits, what tasks have made and is still there; `lunokod load past`: what those that are over really took (`docs/testing.md`, What heavy commands take). Somebody's own terminal never waits, nor what runs inside a `heavy`.
  - They stand in the line of `lunokod use`, under the name `this-computer`, so `task line` and `task move` work. Several may hold it at once:
    who goes is decided under one lock (`.line/room.lock`), and what it's going to take is written into `.line/room.json` and counted for two minutes, until it shows in what's measured. So two at once don't both take the same room. What a build took is free as it ends, what a machine took isn't.
  - Who came first goes first, but a smaller one may go past one that doesn't fit yet, for five minutes; after that it doesn't, or the big one would never get its turn.
    But only where that helps the big one (`fitsLater`, `takes`; hgm-c288vm): it will fit once the heavy commands that run are over, and the smaller one would take of the same (memory, disk, processors). One that waits for the user's own programs to free memory holds nobody up.
  - **No wait is for ever**: the processors ten minutes, then it runs anyway, one each half minute (they're slow, never full); memory and disk half an hour, then it isn't run, exit code 75, and the agent hears what's missing. More than the computer has: said at once.
  - What counts as free: on the Mac all but what Activity Monitor calls used, less a reserve (5%, 2 GB at most); 2 GB always while macOS doesn't complain of its memory itself.
    Its complaint has two levels (`kern.memorystatus_vm_pressure_level`): **at a warning (2) what's measured counts, with twice the reserve** and without those 2 GB; only at critical (4) nothing is given.
    macOS keeps the warning on after memory has come free: on Dec 31 five commands waited up to 18 minutes with 11 GB free, since a warning meant "nothing" (hgm-c288vm).
    At a warning something of 2 GB or less may go into that reserve if it's really there, one at a time (hgm-y4f7xx: with 2.4 GB free nothing was given, and commands of 1.5 GB stood).
    The reserve itself stayed: it's what keeps macOS from packing memory all the time, which took half of the processors that morning.
    **Starts come one after another** (`cpuFor`, `starts`; hgm-y4f7xx): for 30 s a start's work doesn't show in the load yet, so it counts as half the cores, and beside it the next goes only if the load with that stays under one for each core:
    two at once on an idle Mac, else one each half minute. Before, those that had waited ten minutes looked at nothing: on Dec 31 five went in one moment, load 141 for 14 cores. A machine's, simulator's or emulator's start (`lunokod make`, 1 GB and more) counts too.
    Linux: `docs/linux.md`. 5 GB of disk are never given. Processors: a load of more than 2 for each core; on the Mac, when it's that high, only if they really are busy (`trueLoad`, iostat:
    with simulators starting it was 137 for 14 cores, two thirds idle, and builds waited ten minutes for nothing). What can't be told keeps nobody waiting.
  - **A new task waits while the computer is overloaded** (the system calls its memory critical, or warns and under 1 GB is left by our measure; a load over 4 for each core, under 2.5 GB of disk):
    ten minutes at most, and those are counted from when the overload began, so one after another doesn't wait anew. Not one the user has started, nor one that goes on. `Todo.Stands` `busy`: "the computer is overloaded" on its card.
    It's measured beside the queue (`loadKnown`; it takes 2 s and more under load, and reports and merges waited for it): the queue goes by what was seen in the
    last 30 s, and if there's nothing so new, takes its step when the measure is ready.
  - In the app the waiting task says "Waits for memory: needs 8 GB, 3 GB free", on its page who's in line. A task that has its room hears nothing of the others.
  - `TestRoom…`, `TestHeavy…`, `TestTaskHeldWhileOverloaded`: the numbers come from a file (`LUNOKOD_MACHINE`), the real computer is never loaded for it. UI `ThingLineLook/testRoom`.
  - **The task that merges gets its room first** (`goesFirst`, line_move.go; `ticket.Merging`; hgm-6jwgga): the others of its project can't merge until it's done.
    A command of its that has to wait asks the server, which puts it before its own project's others, never past another project's (as a manager's move), and nothing smaller that takes of what it lacks goes past it meanwhile.
    The same for a command under `lunokod use <project>-deploy` or `…-deliver` (`deploys`; hgm-e27hqd): only one installs at a time, and the others stand behind it. `TestDeployGoesFirst`.
    And its turn is to be short (above, "The turn is only for the merge"): the rules say to rebase, check and build before asking for it.
  - **What we leave running**: OpenCode's and Whisper's servers are started on a leash (`backend/leash.go`), a small `sh` that ends them however our server ends.
    Before, a scratch server that was killed left them (22 `opencode serve`, 3.3 GB, on Dec 31; a whisper-server of eight days, which the real server then used and never stopped, as it wasn't its own). `TestLeash`.
    The agents are on one too, with their commands (`docs/restart.md`, Agents end with the server). Whatever else we start that mustn't outlive the server: `leash` too.
  - Lunokod's own simulators and emulators give way when something waits for memory: `docs/testing.md`, What tests leave behind.
  - A simulator counts as 4 GB (`needOf`), and is counted on for two minutes after its boot has ended, also under `lunokod heavy`.
