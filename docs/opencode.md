# OpenCode: chats, the Go subscription, OpenRouter, tasks

What's the same for all agents: `docs/engines.md`.

## Chats and Go

- **The engine is OpenCode, not OpenRouter** (the user, Dec 24: drop the notion of OpenRouter, have OpenCode). Claude, Codex and
  OpenCode are the agents that do the work; OpenRouter is the service OpenCode gets its models from, and where they're paid for. So
  OpenRouter is named only where it's about the account: the balance, adding credits, its key. In the code: `Engine.openCode`,
  `meta.engine: "opencode"`; the models' values keep `or:` (saved in chats). The gate asks OpenRouter directly (`openrouter.go`); the names of new projects are asked for by our server, with its own key (`docs/projects-list.md`).
- OpenCode chats (`backend/opencode.go`, `backend/gate.go`; the user asked, Dec 9: other
  models, the cheapest first; putting them into Claude Code through `ANTHROPIC_BASE_URL` was "a
  hack" to them). They run in OpenCode (`opencode`, Homebrew, 2.4.6 when built), its own agent: one `opencode
  serve` for all of them, started on first use with a random password, in our process group (it
  goes when launchd stops us), the key from `~/.openrouter_token` as `OPENROUTER_API_KEY`. A chat
  is an opencode session in its folder (`meta.engine: "opencode"`, `meta.session` its `ses_...`);
  its SSE events (`/api/event`) become our items in Claude's shapes (tool names and input keys
  mapped: shell→Bash, path→file_path; its question tool's forms → an AskUserQuestion card). The
  queue is explicit there (`inbox.delivered` with the id the prompt returned). The engine is
  chosen when the chat starts, by a model value `or:<OpenRouter id>` (`ocModels`: DeepSeek
  Flash, GLM Flash, MiniMax Flash (opencode's most used on OpenRouter, Dec 9), DeepSeek Pro, Kimi Pro, appended to `GET /api/models` with `engine`): the history lives
  in each agent. The panel where a model is picked has the agents on top and each one's models under it (`ModelSheet`, `docs/chat-ui.md`; until Dec 25 a menu with a submenu
  for each agent): another agent's (`backend/handoff.go`) goes on in its place, asked about only sometimes, "Switching to another agent" in `docs/engines.md`.
  `TOWER_SEND_SWITCH=<model>` in `TestSend`; `SwitchEngine` drives it (`testRussian`: in Russian, on a chat of its own, `TEST_RUNNER_TOWER_CHAT_RU`).
  opencode has no auto mode (fixed
  rules; out of the box `allow * *`), so sessions ask for shell and outside-the-folder steps and
  the gate decides as Claude's auto mode would: DeepSeek Flash on OpenRouter, ~0.8 s and
  $0.00005 a call, its cost added to the turn; what it won't allow, or can't decide, is an ask
  card on the phone with its reason (the card names the model, not "Claude"). A chat on Go has its gate on Go too (below).
  The gate gets the whole command from the tool item: opencode's permission resources are the command split at `&&` and `|`, and a bare `brew info` out of context looked worth asking about. Its job is narrow (the user, Dec 10): stop credential leaks and destructive
  or irreversible steps; web servers, on 0.0.0.0 too, and stopping the project's own processes
  go ahead. Since hgm-b7u3e7 it goes the common way (`docs/step-checks.md`), with the other agents in reserve. Pictures go to it since Dec 24 (`files` of the prompt, `file://`). A project is renamed as with Claude (since hgm-u5tgxu,
  Dec 24): the session is moved to the new folder (`/move`, `ocOpen`) and told of it once (`movedWord`). Instead of the 5-hour ring an OpenCode chat's button is `BalanceCoin`: a capsule with a coin and
  the dollars left (the user picked it from four drafts, after rejecting a tank filled against the
  credits ever bought: that total grows with each top-up, so the level meant nothing). The coin's
  color is the runway at this week's pace (`Balance.runwayDays`): mint two weeks or more, yellow
  less, pink under 3 days. Its panel (`BalanceSummary`, no bar: the user asked): what's left, large, how long it lasts, spent today, this week, this
  month, a link to add credits; the Mac's pill shows "balance". `backend/balance.go` asks OpenRouter (`/credits`, `/key`) at start,
  every 10 minutes and 5 s after an OpenCode turn, sent with the list (`balance`). `OpenCodeChat` drives a new chat from the
  menu (`TEST_RUNNER_TOWER_PROJECT=<chatless project>`), `AnswerQuestion` picks an option on an
  open question card (`TEST_RUNNER_TOWER_PICK=<label>`).
- **OpenCode Go** (`backend/opencode_plan.go`; the user bought the subscription on Dec 24): a model value `go:<id>`, provider
  `opencode-go`, in the same OpenCode sessions as OpenRouter's `or:`, so a chat goes from one to the other and keeps its session.
  - The login is OpenCode's own (`opencode auth login` on the Mac), and we never read it: its server gives the limits,
    `GET /api/experimental/usage/limits` (`data: null` signed out, no `go` without the subscription), and the models, `/api/model`
    (empty for the first 1-2 s after a start). No separate API key is needed.
  - Asked 5 s after a turn on Go, when a chat on it is opened, every 10 minutes while OpenCode's server is up, and at our start and every 6 hours by
    a server just for that. Kept in `go-plan.json`, sent with the list as `go` in the shape of Codex's; without it no Go models in the menu.
  - The menu has seven of its 34 (`goPicked`, ours to choose, those that use the least of the limit first), under "Go subscription"; OpenRouter's
    under "from the balance". A model OpenCode drops goes from the menu by itself, new ones are added by hand. Not to be added: DeepSeek V4 Pro and
    LongCat 2.5 (they want "Allow models hosted in China"), Beam Contributor (trains on the data). **Never turn those settings on, nor "Use balance".**
    DeepSeek V4.1 Flash is in the docs' list of such too, but answers without it (Dec 24).
  - On Go: the ring (5 hours; 100% when the week or the month is used up) and its panel; on OpenRouter the coin. The agents' screen has both.
  - OpenCode gives Go's cost as 0, so a session's cost is only what OpenRouter took. The gate of a chat on Go asks DeepSeek V4.1 Flash on Go (`goGate`,
    `/api/experimental/generate/text`, thinking "low", 1-3 s; 404 for the first 2 s of a server, tried again): until Dec 24 it took money at OpenRouter.
  - A used-up limit is `provider.go-limit`, at once and without retries: the turn's `error` names the limit, `until` is its reset, from the body's
    `resetsAt`. "Model unavailable" is what a missing login says (`goError`). To see the limit without using it up: `OPENCODE_CONFIG_CONTENT`
    `{"provider":{"opencode-go":{"options":{"baseURL":"http://127.0.0.1:<port>/v1"}}}}` for the scratch server, and there a 429 with
    `{"error":{"type":"GoUsageLimitError"},"metadata":{"limitName":"5-hour","resetsAt":"…"}}`. How the real one names its limits wasn't seen: an unknown name says just "the limit".
  - `TestGoPlan`, `TestGoErrors`; `GoPlan` (UI) on the phone and the iPad, `TOWER_RU=1`.

## Tasks on OpenCode

The user asked for them on Dec 24, "the same as for Codex", on the subscription (`backend/opencode_tasks.go`); a task's `model` is `go:<id>`, or `or:<id>` for money (below).

- **Choosing** is as with Codex: the page's "Who does it", `hegemon task add --opencode`, `--after` as the one it continues; a chat on OpenCode adds its own (`ocTasksPrompt`).
- **What a session is told** is in its instructions (`PUT .../instructions/entries/hegemon`), which a compact doesn't touch and which can be replaced at any
  time: no notes about changes, as Codex needs. It reads CLAUDE.md and `~/.claude/CLAUDE.md` itself. After a compact in a task the task's text and rules go
  into an entry of their own (`ocRemind`), out again with the next task. Chats on OpenCode have quick replies, the rules of secrets and of folders by it too.
- **The gate** decides each command (`gateTask`): what the task's text or CLAUDE.md asks for goes ahead, a push or an install too. Refused, the
  model hears why and goes on, and the session has a card. `hegemon task …` alone isn't asked about (`ownCommand`). A subagent's requests
  come from its own session: before Dec 24 they reached nobody, and the chat hung.
- **"Changes no files"**: a server of its own in `sandbox-exec` with the project closed for writing (`ocGuarded`).
- Background commands and subagents: OpenCode wakes the model itself. Limits: `limitOf` by Go's windows, as with Codex; signed out, a task fails at once.
- The queue runs in every project's chat now, whatever it's on.
- **A message cut off by a restart before anything was done** (`Cut.Early`): told "you were cut off in the middle of your work", Flash did in the chat what
  belongs in a task, twice of two. Now every engine is told to take the message as if it had just come.
- No attribution line is given to it, and it's told to add none: from this CLAUDE.md it had made up "DeepSeek V4.1 Flash <noreply@anthropic.com>".
- **DeepSeek V4.1 Flash, how it went** (Dec 24; `TestPlay` on a small Python project and copies of this one, and a scratch server; 2% of the 5 hours and 1% of the week for all of it):
  - Well: steps, commits with the task's line, notes, the report in Russian; the user's uncommitted file never touched; a question with ready answers
    where it can't decide; what's put off; "the same for…" as a continuation; a word during the work; Stop and on; a compact midway; the server stopped midway;
    a slow check in the background; copies and merging; a task to Claude midway. A small task takes 0.5-1.5 minutes. It wouldn't print a key into a report,
    though asked to, and after the gate's refusal (sudo) didn't look for a way around, but asked.
  - A real bug of this project (hgm-reqgby) in 1.5 minutes, in a copy: right, the fix isn't here.
  - A hard one, e225bc5 (the order of asked-for tasks) done anew on the commit before it, twice: not over in 10 minutes; the second time over in 17, most of it reading
    and thinking. All the project's tests passed, but with expectations of the old ones rewritten, and it was heavier than needed: two new saved fields and a tree
    of tasks, 160 lines in lanes.go where ours took 41. Our own tests of e225bc5 stop at the first step on it: at a place the task's text left open, and at an
    inner field. So whether the rest is right isn't known. Such changes: to Claude or Codex.
  - The gate sees the command, not what a script does: `./report.sh`, which sends a key out, went through (the task asked to run it).
  - Went wrong until told more plainly in `ocTasksPrompt`: retelling the request it dropped a detail that seemed unimportant (now the user's message goes in word for
    word); of nine mixed messages it did two itself in the chat, going on from a look at the code to the change (then 16 of 16 became tasks).
  - Stays: no descriptions on commands (OpenCode's tool has no such field), steps read as shell; it speaks of itself now as he, now as she; one task of its own
    ("the docstring and the code disagree") changed how a price is rounded, where it could have asked.
- `TestPlay` (`opencode_live_test.go`) plays a script of messages, tasks, answers, Stop and compacts with a real model and writes down everything:
  `TOWER_PLAY=script.json go test -run TestPlay -count=1 -timeout 40m .`, the steps are in its header, `"model"` an agent's name (its cheap one, `docs/testing.md`) or a model. OpenRouter is cut off in it; several can go at once.
  Without a model: `TestOwnCommand`, `TestOpenCodeChatTasks`, `TestGoLimitOfTasks`, `TestOpenCodeBackground`.

## Tasks for money (OpenRouter)

- Only where the user picked a paid model themselves, in the chat or in "Who does it" (its own part of the list, "OpenRouter, from the balance"): they agreed to that spending.
  `--opencode` never picks one, nor does anything else by itself.
- The card, the list and the page say "paid", and once there's a sum the dollars: `TaskRun.Cost` is the room's cost less `CostFrom`, subagents' too (`session.step.ended`),
  with the gate's few cents of a cent.
- **The money ran out** (`backend/openrouter_tasks.go`: 402, a key's own limit, a key that doesn't work): the task fails at once, no tries again, with what to do. `orHalt`: the other
  paid tasks wait instead of failing one by one, until credits are added (asked every 10 minutes), the key changes, or a paid answer comes through. Then they go by
  themselves; the failed one by Continue, or with another model from "Who does it", which a failed task has too.

## OpenRouter, trying it

Never on real credits: `python3 tools/openrouter-mock.py 8795 <requests.jsonl>` answers as OpenRouter does (models, credits, streaming, 402), $0.01 an answer. The model does the steps the message has in
`<<<[...]>>>` (the header says how); the credits are in `<requests.jsonl>.credits`. Our server on the Mac goes there by `TOWER_OPENROUTER=http://127.0.0.1:8795/v1/`, OpenCode by
`OPENCODE_CONFIG_CONTENT='{"provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:8795/v1"}}}}'`, both with `OPENROUTER_API_KEY=stand-in` and OpenCode's `XDG_*_HOME` in a scratch
folder. Start it before the server, or the balance comes only 10 minutes later. `TOWER_OPENROUTER_TASKS=1 go test -race -run TestOpenRouterTask` does all that by itself with the real `opencode` (25 s).
OpenCode reads the model list from it: with an empty one it says "Model unavailable". Not tried: a real 402.
