# An agent that hangs, and one that's starting

What one chat's agent does or doesn't do holds up that chat only (hgm-ksne2k, Dec 31). Read before touching `c.mu`, `autoMu`, `cxMu`, `ocMu`
or anything that calls an agent. The server's stop and update: `docs/restart.md`.

## The locks

- Order: `c.autoMu` (the queue), `c.settleMu` (git's work put off, `git_later.go`), `c.mu`; the project's chat's `c.mu` before the task's conversation's. `serving` is only ever tried. `cxMu`, `ocMu` and `chatsMu` for moments.
- **Nothing that waits for an agent, the network or a process runs under any of them.** What does goes beside the lock and comes back to look whether the chat is still the same.
- What looks at all chats (the list, the version, the update, `autoLoop`, `keepAwake`) takes a chat's lock by `lockSoon` and passes by one that's held.
- `roomTurnEnded` takes `autoMu` by way of `autoStep`: never under `autoMu`. There it's `taskTurnEnded` under `c.mu`.

## One that hangs

- **What's written to an agent** goes into its own line (`agent_input.go`) and from there to its input, in order, a minute at most for a piece. One that doesn't read is ended, the chat says that it didn't answer, and what it hasn't taken is kept, to be sent again.
- **The stop** saves the other chats first, waits 3 s for the lock of one that's held, and goes without it; the log says which.
- **A lock held for 30 s**: the log says once where all goroutines stand, without any text of the chats (`chat_lock.go`).
- **One `autoStep` waits per project** at most (`stepSoon`), and one round of the rest of `autoLoop` per chat (`besides`).
- Tests: `hang_test.go`.

## One that's starting (`starting.go`)

- Codex, OpenCode and Antigravity are started beside the locks (`startUp`). Meanwhile the chat has `c.starting`, its status is "starting" and it says "Starting Codex". Claude isn't waited for at its start, so there it's as before.
- **Messages** written meanwhile wait as queued ones and go in their order once it's up. One that asks for an answer over HTTP waits for the start and says why it failed (`send`); what must not wait says it with `say`.
- **Stop, cancelling, deleting, another agent, `/clear`** call the start off (`callOff`, `stopStart`): what was being started is closed (`quit`), a message that hadn't gone says "stopped before the agent had started".
- **The start and the lock**: `cxOpen`, `ocOpen` and `agOpen` run without `c.mu` and take it by `beside` for a moment. If the chat has moved on by then, `beside` says so, and what was opened is closed.
- **The queue** doesn't wait in `startTask`: the task is noted as begun (`c.opening`), and its first message goes by `whenUp` once the agent is up, under `autoMu` again. `whenUp`'s steps go one after another, before what the user wrote meanwhile.
- **Codex's and OpenCode's common server** is started once for all who ask for it at the same time (`sharedStart`). Only they wait for it; if all of them have called it off, it's closed.
- **Events** of Codex and OpenCode are sorted by one goroutine, but each chat has a lane of its own (`lanes.do`), in order: a chat that's held keeps nobody else's events. Tests that call `dispatch` get them at once.
- Tests: `starting_test.go`, with stand-ins that answer after a while or not at all. A test that looks at what a message began has to wait for it.
  With the real programs and a stand-in model: `LUNOKOD_CODEX=1`, `TestCodex*`, each by itself, and `LUNOKOD_OPENCODE=1` (`docs/codex.md`, `docs/opencode.md`).
- Between the start and the message that asked for it the chat is idle with a `TurnStart`: that isn't shown, or the app would see it at rest for a moment.
