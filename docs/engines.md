# Claude, Codex, OpenCode and Antigravity: engines, models, compaction, queued messages, background tasks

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
  for each agent): another agent's (`backend/handoff.go`) goes on in its place, asked about only sometimes, "Switching to another agent" below. `TOWER_SEND_SWITCH=<model>` in `TestSend`; `SwitchEngine` drives it (`testRussian`: in Russian, on a chat of its own, `TEST_RUNNER_TOWER_CHAT_RU`). opencode has no auto mode (fixed
  rules; out of the box `allow * *`), so sessions ask for shell and outside-the-folder steps and
  the gate decides as Claude's auto mode would: DeepSeek Flash on OpenRouter, ~0.8 s and
  $0.00005 a call, its cost added to the turn; what it won't allow, or can't decide, is an ask
  card on the phone with its reason (the card names the model, not "Claude"). A chat on Go has its gate on Go too (below). The gate gets the whole command from the tool item: opencode's permission resources are the command split at `&&` and `|`, and a bare `brew info` out of context looked worth asking about. Its job is narrow (the user, Dec 10): stop credential leaks and destructive
  or irreversible steps; web servers, on 0.0.0.0 too, and stopping the project's own processes
  go ahead. Since hgm-b7u3e7 it goes the common way ("The gate" below), with the other agents in reserve. Pictures go to it since Dec 24 (`files` of the prompt, `file://`). A project is renamed as with Claude (since hgm-u5tgxu,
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
- Compaction (`backend/compact.go`; the user asked: after a compact, show the new context, the
  old history on a tap): Claude's `compact_boundary` becomes a `compact` item, and its summary
  (not on stdout: read from the transcript, the user message with `isCompactSummary`) goes into
  `summary`. The app starts the chat at the last one, "What Claude remembers" (a few lines, all
  on a tap), with "Earlier conversation · N messages" above that unfolds the rest. Older
  "Conversation compacted" notices were turned into these at startup (`backfillCompacts`).
  The snapshot starts at the last compact too (the tower chat: 35 KB instead of 930 KB
  compressed), with `earlier`, the messages left on the Mac; the row fetches them,
  `GET /api/chats/:id/earlier?before=<item>`, as much as fits a frame.
- **A chat compacts itself** (`backend/autocompact.go`, from `compactAt`, 200 thousand tokens; hgm-5ymbh7, Dec 24): a project's chat and HQ, on all four agents; not the tasks' own sessions.
  - When: an answer has ended (`turnOver` sets `compactDue`), and for 2 minutes nobody wrote, dictated or opened the chat; 15 minutes if something runs in the background (a dev
    server mustn't hold it up for good, and a build's end is worth waiting for); no card waits. So old long chats aren't touched after an update, only once somebody writes there.
  - From: that, but at most 70% of the model's window (`compactFrom`): the agents compact by themselves nearer to its end, in the middle of an answer.
  - Not when the limit is used up or the agent signed out. Not again and again: after one the chat has to grow by half of that over what was left (`meta.next_compact`, -1 until
    the next answer tells the size: what Claude reports after a compact is without its own 30k), after a failure by an eighth. Codex keeps the user's messages whole through a compact, so little may go there.
  - **What the user sends meanwhile is held by our server** (`heldBack`, `hold`, `sayHeld`) and goes to the agent after it, in order.
    A restart or a switch of the agent in the middle takes the held ones along (`underWay`); the compact itself isn't taken up. One that lasts over 10 minutes is ended.
  - **So that nothing is lost**: Claude's `/compact` goes with what to keep (`compactPrompt`); for all four the next message brings `compactNote` (`meta.after_compact`): the user's words, the last answer whole, since
    the next message is often a reply to its question, and the path of `conversation.md` with everything. What a project's chat promised, and reports nothing came of yet, are no part of the conversation at all (`ledger.go`; `docs/projects-list.md`, What the chat still has to do).
  - In the app the chat isn't folded there (`Item.auto`): a line "Compacted" with the summary on a tap; the question above keeps its buttons, during it too (`state.compacting`). `snapshotFrom`: a phone
    gets 150 items above the last such compact, the rest by "Earlier conversation". Its turn is "quiet": no footer, push, unread mark or move up the list; an error goes to the log only.
  - `TestCompact*`, `TestNoFreshTold`; `TestCompactLive` (`docs/testing.md`) with the real agents.
- Models (`backend/models.go`; the user asked): the list is Claude Code's own, from its answer to
  `initialize` on stream-json (as the Agent SDK's supportedModels(); no model call), asked at
  startup and every 6 hours, kept in `models.json`, `GET /api/models`. The panel (`ModelSheet`) shows
  it in Claude Code's order: Claude's by name only (Default with
  "Opus 5.5" under it), the older ones left out (the user asked, Dec 11: no descriptions, no
  "More models"); OpenCode's show only their prices, "$0.02 in · $0.20 out". The pill names the chosen model from it at once ("Sonnet 5.5"), then what
  Claude reports (`model_id`, cleared on a switch). `ModelMenu` drives it.
- **Effort** (`backend/effort.go`; hgm-umwx5z, the user, Dec 25): how hard the model thinks, beside the model everywhere: `ChatMeta.Effort`, `Settings.Effort`, `Todo.Effort`, `effort` next to
  `model` in the API, `modelInfo.Levels` (what it has, from the agent itself) and `Level` (its usual one). **"" is that nobody chose**: nothing is sent, the agent goes by its own usual level, as before there was a
  choice, so an update raises nobody's use of a limit. Another model of the same agent keeps the chosen level if it has it (`keepsLevel`); another agent starts on its usual one, unless one was picked with it. A task without a model of its own has the chat's.
  - **Claude**: `initialize` gives the levels (Haiku 4.5 has none, Opus 4.6 no Extra high), `get_settings` the usual one, `applied.effort`, asked for each model apart. Given by `--effort` at the start and
    in the session by the control request `apply_flag_settings {settings: {effortLevel}}`, null for its usual. A command sees it as `$CLAUDE_EFFORT`.
  - **Codex**: `model/list`; `turn/start` takes `effort` and it holds for the turns after, so going back to the usual one has to be said (`cxEffort`, `meta.EffortSaid`). The usual one is `model_reasoning_effort` of the user's config, then the model's.
    **Ultra** is Max plus several subagents at once: the panel says it takes the most. **Persistent** isn't a level but a mode, it works on by itself through stages: hidden.
  - **OpenCode**: `/api/model` has `variants`, the chosen one goes in the model's reference; without it the session is back on its usual. Which one that is isn't said, so the button has the model alone until one is
    chosen, and the panel a "Usual" of its own. Kept in `opencode-levels.json`.
  - **Antigravity**: the level is in the model's id, a model for each. The list has them merged (`agMerged`), but what's kept is still the whole id (`ag:gemini-4-neon-high`): old chats, settings and tasks need no moving, nor would an older server.
  - Checked live by the agents' own data, not their words: the probe `effort` of `TestParity`.

- Queued messages (`c.queued`, the "queued" label): Claude echoes a message back when it takes
  it (`--replay-user-messages`), but one folded into a running turn (the transcript's
  `queue-operation: remove`) may not be echoed. Taken in order, that left every later message a
  step behind and the last "queued" for good: after each answer the chat went back to Thinking
  and was never reaped (gallant-mole, a day, Dec 9). Now an echo is matched by its text
  (`markSent`), an answer that ends with messages queued and then 20 s of nothing from Claude
  settles them (`settleQueued`), and at startup a queued message is
  "sent", not "failed", if an answer that began after it has ended (`unanswered`, `cut.go`; until Dec 31 any end of an answer after it was enough, and one written into an
  answer that ended just before a crash looked delivered). `TestQueuedSettles` (under `-race` it fails on its own
  cleanup, `stateDir` put back while a save runs; not a bug of the server).

- Background tasks (`backend/background.go`; the user asked, Dec 11): Claude Code reports what
  it runs with `run_in_background` (commands and agents) as system events on stream-json:
  `background_tasks_changed` (the list), `task_started` (with the tool_use id and
  `is_backgrounded`: a subagent's foreground commands are tasks too, and aren't shown as
  background), `task_progress`, `task_updated`, `task_notification` (status, summary, output
  file, duration; an agent's report). The card keeps a timer while it runs, then gets the
  output's tail (or the report), the real duration, "exit N" in red or "stopped". The name's
  second line keeps the context (the user wanted it to stay; its own timer is gone since hgm-c5v2m8), the list row has a mint timer with the count; the session panel lists them
  with Stop (`POST /api/chats/:id/stoptask` → the control request `stop_task`). `reapIdle`
  leaves Claude up while any runs (it used to stop it while monitors ran).
  A task ending while Claude is idle leaves a notice before the answer Claude starts by itself;
  a turn that says nothing is `quiet` (no footer, no push, not unread; its cost counts).
  Claude is told to use it (`backgroundPrompt`, appended to the system prompt; the user asked,
  Dec 20): anything it expects to run over two minutes goes to the background with readable
  progress (unbuffered, no `| tail`), the turn ends so the user can chat, and asked how it's
  going it reads the output. The other engines have words of their own for it (`cxBackgroundPrompt`; `docs/parity.md` says how each does). The server's own restart waits for
  background tasks ten minutes at most (docs/restart.md), the script's doesn't (`waitIdle` looks at turns): they're cut off, and Claude is told after the start (`cut.go`).
  While they run (`backend/background_live.go`, `Views/Background.swift`; the user asked, Dec 23, for a better place for them, and
  that a returned turn not count as a finished session):
  - At the end of the chat, where "Working…" is during a turn, a block with each one's name, time and last line of output
    (`BackgroundLines`, in a task's session too); a tap opens a sheet with the live output and Stop. The Bash card, unfolded, shows
    the output live as well. The session panel stays as it was; the title's timer is gone since hgm-c5v2m8 (Dec 24).
  - The output's file is named in the tool's result (`tool_use_result.backgroundOutputPath`). Every 2 s the server puts the last
    line into the chat's state (`last`, `wrote`), and sends it only while someone has the chat open: hours of state events
    would push the rest out of the ring. The whole tail is `GET /api/chats/:id/bgoutput?task=`, asked for every 2 s
    by what's on the screen. Agents have steps instead of output.
  - **A command whose output runs away is stopped at 1 GiB** (`backend/runaway.go`, hgm-5uax6n, Dec 28). Claude Code writes the output of every command, also one it waits for, into `/tmp/claude-<uid>/<folder>/<session>/tasks/<id>.output`, and had set no
    limit by 5.5 GB (2.1.354). Three commands in five days printed "the newest file" of that folder (`cat $(ls -t … | head -1)`): their own output, 50 MB a second, and on in the background after the timeout. Claude is told not to (`backgroundPrompt`, new sessions only:
    the server's look is for all, so `promptRev` stayed); Haiku then refused to run such a loop.
    - Every 2 s the files of running Claudes; past the limit whatever has the file open for writing is halted (`writersOf`: `lsof`, on Linux `/proc`), the file cut to 1 MB at each end, then the programs ended. The reason stands first and last in it: Claude is shown the
      beginning of a foreground command's output, the end of a background one's. Of 2,200 honest outputs the longest was under 10 MB. The log: `grep "a command is stopped"`.
    - A file nobody writes to is never touched, and those of ended sessions aren't cleared: macOS does that itself after some three days, and without the runaways all of them were some 20 MB.
    - That is Claude's. `hegemon task run` has its own limit (`runnerMost`). Antigravity's logs (`brain/*/.system_generated/tasks`) had none over 1 MB.
    - **OpenCode** (2.4.6, Dec 31) has no limit either: `~/.local/share/opencode/shell/<folder>/sh_*.out`, written by one helper for all commands (`opencode-pty daemon`), which must not be killed. So the server has OpenCode cancel the command (`job/<id>/cancel`,
      works for one it waits for too) and cuts the file once it no longer grows (`ocStopRunaways`). The model hears only "Command cancelled", the reason stands in the file. Live: `TOWER_PARITY_ONLY=opencode,opencode-background` with the test below.
    - **Codex** keeps the output for the model itself; the file is ours, for the app to show, and past 16 MB only its last 1 MB stays (`cxRun.cut`), the command goes on. `TestCodexOutputCut`.
    - `TestRunaway`, `TestRunawaySparesClaude`; live `TOWER_RUNAWAY_LIVE=1 go test -run TestRunawayLive` (20 s).
  - How the queue of tasks goes by them: `docs/projects-list.md`, "The queue and background work"; what takes longer than ten minutes, "Long commands" there.
  - `TestAutoBackground`, `TestAutoBehindChat`, `TestLastLine`, `TestHanging`; `BackgroundLive` drives the screens.
  `TestBackgroundTasks` replays a real stream (`testdata/background.jsonl`); `BackgroundStop`
  drives the panel (`TEST_RUNNER_TOWER_CHAT=<a chat with a task running>`).

## What's installed and signed in

`backend/agents.go`, for the app's screen of agents (`docs/projects-list.md`). Each program is asked itself, no model is called, nothing is taken of the limits,
no token is read, and the account's email and name aren't kept or sent. Asked at the start, every 6 hours (Antigravity every half hour; all every 15 s while an app looks at the list and none is ready, so a sign-in made in a terminal is seen), when the app
connects (not oftener than every 5 minutes) and when that screen opens. While tasks are being done, their agents' limits alone are asked oftener (`spareLoop`): every 5 minutes, from 70% every 2, from 85% every minute. Kept in `agents.json`, sent with the list as `agents`. No answer leaves what was known.

- Claude: `claude auth status` (JSON; signed out it exits with 1), then **its limits by `get_usage`**, a control request on stream-json that gives what /usage shows
  (1.4 s with the start). Until Dec 24 they came only with an answer, so a new user saw none, and after a reset a dash. `mergeLimits` puts the windows into
  the last `rate_limit_event`, whose other fields the queue goes by; Opus's or Sonnet's own week, where a plan has one, stays through later events (`keepWeeks`).
  `auth status` may still say yes when the login has run out: an answer with "Please run /login" marks it signed out (`claudeNoLogin`) until an answer or `get_usage` succeeds.
- Codex: `account/read` says `chatgpt` for a login that has run out too, so the word is `account/rateLimits/read`'s, which asks OpenAI. After a lost login a new
  app-server is asked, since one that runs keeps the login it began with.
- OpenCode: connected with Go or with a key of OpenRouter's; signed in without either is `no_plan`.
- Antigravity: `agy usage` signed out: "Please sign in…", 1 (`agy models` says it too, but exits with 0). Once Google has closed it (`agClosed`) it isn't asked again.
- `TOWER_AGENTS=1 go test -v -run TestAgentsLive .` asks the real four (9 s). Signed out was seen with empty profiles (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `XDG_*_HOME`, for agy `HOME`);
  a login that has run out was not seen with this code.

## When an agent's program dies, and when nobody needs it (hgm-3rzpf8, Dec 25)

- In a task the queue hears of it at once from all four (`roomBroke`; Antigravity through `agOver`): before, Claude's and Codex's death was taken for a silence, some 20 s later. The first try again comes after 30 s, not 5 minutes; if it
  dies again, there's more to it. Probe `crash-task` in `TestParity`; `TestClaudeDiesInTask`, `TestCodexDiesInTask`.
- A message that couldn't be written to Claude is "failed" and out of `queued`; what's left of that Claude is ended (`end`), and the next message starts another.
- An agent's input may be closed during a write (`os.File` allows it, `TestCloseWhileWriting`). Don't take `wmu` for it: a write hanging on an agent that doesn't read would then hold the chat.
- `/compact` with a busy chat is refused for all but Claude, which queues it itself.
- OpenCode's common server ends after an hour without a chat using it, as Codex's (`reapOpenCode`); before, it stayed from the first look at a chat on Go. Told to end, it's killed after 5 s if it doesn't.

## What waking the chat costs (hgm-xnkn7d, Dec 25)

News of the tasks (`docs/projects-list.md`, "The project's chat is its manager") wake the project's chat at least twice per task. What one adds to the conversation: 300-1100 tokens with a one-line report, up to 2-3 thousand with a long one
(cut at 4000 characters). On Haiku in a new chat $0.0005. In a long one it's the reading of the whole conversation that counts: in this project's own chat on Opus 5.6 (100-200 thousand tokens) a short answer took $0.03-0.15 at API prices while the
last one was less than an hour ago, and $0.4-2.3 after more, when nothing is cached any more (941 answers looked at). So one wake is about a dime, and about a dollar if the chat had slept. The user knows and wants all of them at once.

## Codex

The third engine (Dec 24): chats (hgm-n6z849), then tasks (hgm-zhdx96, "Tasks on Codex" below). `backend/codex.go` (the server,
a chat's thread, sending, models, limits), `codex_items.go` (events → items, permission cards), `codex_tasks.go`. Built with
codex-cli 0.153.4, the tasks with 0.180.0, which the chats pass on too.

- One `codex app-server` for all Codex chats (JSON-RPC, a line each, on stdio), started when needed, ended after an hour
  idle. A chat is a thread (`meta.engine: "codex"`, `meta.session` its id), a model value is `cx:<id>`. The models are
  Codex's own list (`codex-models.json`, every 6 hours; it lists them signed out too). The app tells the three by `Engine`.
- **Permissions: Codex's own sandbox and its `auto_review`, in chats as in tasks** (the user, Dec 24, after a card for a harmless
  `homebase status`: "Why does it ask this?"; until then the network was closed and each step a card). It reads everywhere, writes in the project's folder,
  tmp and the build tools' caches (`cxCaches`), the network is open: a direct call to a service is reviewed by nobody, what holds it is the prompt.
  For more it asks (`on-request`), and OpenAI's reviewer model answers in 2-4 s. `.git` is read-only in the sandbox, so every commit goes that way;
  told to ask at once, it doesn't try without first. A command the sandbox stopped may have no item from Codex, so no card in the chat (seen with
  the stand-in; with the real model it came as "Command denied by sandbox"); one our hook refused has none.
- **What the reviewer turns down in a chat, the user decides** (`codex_review.go`): a card with the reviewer's reason. Codex doesn't wait for it: the command has
  failed for it and the turn goes on, so the card stays after the turn and after a restart of ours (`Item.Review`), and the chat is idle, "waiting" in the list.
  Allow = `thread/approveGuardianDeniedAction` (it puts "The user has manually approved…" into the thread) + a turn of ours with a note to try again; **the reviewer looks
  once more**, and may refuse again ("critical" can't be overridden, by its policy): said so on a card without buttons. The event it takes isn't the notification
  but Codex's inner one, in snake_case, values too (`cxDenial`): after an update of Codex look there first if Allow logs an error (the note alone may do then).
  Don't allow after the turn sends nothing. A message instead of an answer takes the card off, as Stop, a fresh session and a switch do.
  `thread/guardianReview`, which would let us ask the reviewer and hold the command meanwhile, works only on an idle thread.
  Checked with GPT-5.6 Luna: curl and a commit without a card, also in a thread from before; an `rm -rf` the message itself forbade was refused, and after Allow
  approved and done. The reviewer is lenient: an `rm -rf` outside the project that a TODO.md in it asked for, it let through.
- Threads from before take the new sandbox and reviewer at `thread/resume`; the rules in words go once as a note (`cxAccessNote`, `accessRev`).
- **The hook against searches of `~`** (`hegemon guard`, `docs/mac-permissions.md`) runs there too, given on the command line
  (`-c hooks.PreToolUse`). Codex wants it trusted: the first start asks `hooks/list` for its key and hash, the second gets
  `hooks.state` with them. Only our hook is trusted this way; `--dangerously-bypass-hook-trust` would trust the user's others.
- Instructions (language, quick replies, secrets, what's above) are `developerInstructions` at `thread/start`; they survive a
  compact, but new ones on `thread/resume` are ignored, so later changes go as a note with the next message. CLAUDE.md is
  read through `project_doc_fallback_filenames`, `~/.claude/CLAUDE.md` is put into the instructions.
- `turn/start` during a turn steers it; taken is a `userMessage` with our `clientId`. One queued when the turn is interrupted is
  lost, so `cxResend` sends it again. `turn/interrupt` leaves commands running: we end them. A command that outlives its turn goes on as a
  background one with Stop, but Codex itself isn't woken when it ends, so our server tells it, in a chat since
  hgm-u5tgxu too (`cxWake`; `cxTell` starts a turn with a note and no message of the user's). It has to know that: told only that nothing wakes it, Luna started the command with `nohup … &`,
  which the app doesn't see at all. One ended by the user's Stop wakes nobody in a chat.
- `hegemon secret` works in the sandbox (its folder is writable), the commands that ask the server too, over the socket now that the
  network is open; where it's closed the question goes by mail, as a file into `state/mail` (`HEGEMON_MAIL`, `askLocal`, `serveMail`).
- Limits: `account/rateLimits/read` after each turn, `codex-limits.json`, sent with the list (`codex`): the ring in a Codex chat, its panel,
  and its card on the agents' screen. No money: Codex names no price.
- Signed out: `codex login status` says "Logged in" even when the token can't be refreshed (Dec 24). A 401 becomes "Codex is
  signed out: run `codex login`…", and the server is started anew for the next message, since it keeps the login it began with.
- **Work becomes tasks in Codex chats too** (the user, Dec 24: "Yes, do it as with Claude"; hgm-nydhu2): the same `tasksPart()`, so it files
  tasks and answers questions itself. Below, "Tasks from a chat on Codex".
- **Its question tool** (`request_user_input` → the AskUserQuestion card) is in Codex's plan mode only, unless `features.default_mode_request_user_input` is on (`cxThread`, for chats; a task asks by its report).
  Codex calls the feature "under development" (0.180.0): if the cards stop coming after an update, look there first (`TOWER_PARITY=codex TOWER_PARITY_ONLY=question`).
- **What a chat's place is** (`placePrompt`: work for another project and `hegemon handoff`, what HQ is for) Codex, OpenCode and
  Antigravity are told since hgm-u5tgxu (`chatRules`); a thread from before gets it once as a note (`placeRev`). A turn's end goes
  through `turnOver` on all. What a session was told otherwise before is taken back in words too (`changedWord`): with the new instructions alone DeepSeek went on as before.
- **The server went down with a Codex chat** whose turn failed with "load workspace requirements": the chat lets the app-server go there, and the limits were then asked of nothing (Dec 24, seen in `TestParity`; `TestCodexTurnEndsWithoutServer`).
- MCP forms and links are declined. The compact's summary isn't on the Mac with the real model (OpenAI
  encrypts it): the card says so, and a handoff then takes the messages from before that compact too.
- **Marks for its desktop app** (`codex_text.go`, hgm-cjrax7): the skills Codex brings demand `:codex-file-citation{path="…" purpose="output"}`
  for a file it made (`source` with `page_number`, `slide_number`, `sheet`, `range`, `label` for a place in one). `cxShown` makes it an
  ordinary link, `[deck.pptx (slide 3)](/path)`, as the text comes in, so the app, previews, pushes, Copy and a handoff know nothing of it; a mark
  not yet whole is held back (`c.cx.raw` keeps what Codex wrote). Saved answers are redone on load (`restore`), a Codex task's report when it's given.
  Also: `::codex-inline-vis{file=…}` → a link, any other `codex-*` with a path too, `::code-comment` → its text and place, `【F:a.go†L3】`, the desktop's
  buttons (`::git-commit{…}`, `cxHidden`) → nothing. In code, and as `{...}`, they stay: there they're talked about. The names are from
  `/Applications/ChatGPT.app/Contents/Resources/app.asar` (search it for `codex-file-citation`): look there again when a new one shows up.
- Codex writes each new folder into `~/.codex/config.toml` as trusted by itself.
- Checked with the real model (GPT-5.6 Luna, Dec 24, after a new login): an edit, a commit through the card, a picture, a secret,
  compact, to Claude and back with code words from both. The account is on ChatGPT's free plan: one window of 30 days instead of 5 hours and a
  week, so its ring counts that one. To try it again use a scratch project, then take its `[projects…]` lines out of `~/.codex/config.toml` and its threads out (`thread/delete`).

### Switching to another agent

hgm-g4z6fd (Dec 24, the user: "DeepSeek can't manage it and I want to switch, both the chat and the task"; "Claude's limit ran out, and the work should go on"). `backend/switching.go`, `backend/handoff.go`.

- **What the new agent gets** (`handoffNote`, in `meta.Handoff`, a block before the next message): the latest compact's summary (up to 24k characters), the user's messages since then (16k) and the agent's answers in short (8k), the latest
  80k whole: messages, answers, a line per tool step, the last results, what was chosen on cards, refused, planned, how turns ended, the tasks. **All of it** since the last fresh start is in `files/<chat>/conversation.md`, pictures in
  `files/<chat>/pictures`, and the note says to look there. Before: 48k characters from the end, and the summary was the first to be dropped.
- **Back to an agent the chat was on before** (`meta.Left`): its own session goes on, told only what was said since (`backNote`). Not after a fresh start, a moved folder or a transcript that's gone: then as a new one.
- **In the middle of an answer** (`PATCH {model, go_on: true}`): what's being done is cut off and taken up by the new agent at once, with the message that was not answered and what was half done (`Cut`, as after a restart). Also after an answer
  that ended on a limit. After the user's own Stop nothing goes on by itself. An older app sends no `go_on` and gets a switch as before.
- **Background commands end** with the switch; the new agent is told right in the handoff which ones (told later, DeepSeek believed they still ran).
- **Tasks**: those with no agent named go by the chat, the one being done too (`tasksFollow`, `moveRunning`): the same room, folder or copy, steps, and conversation (`meta.Handoff` of the room). Named ones stay, also when the name is the agent
  the chat goes to. One that failed because the agent was signed out or had no money starts again. Another model of the same agent goes to them too, in the same session.
- **One task alone**: "Who does it" on its page works while it's being done. The same panel as a chat's, with "As the chat" on top; Claude's models by name are there too since Dec 25 (before: only "Claude", with the chat's).
- **A limit that ran out** (`Item.Limit`, `Todo.Limit`; `noteLimit`): the app offers the agents that are signed in and have limit left (`moves`, in the list push; `ContinueOn.swift`) under the error, over the task list and on the task's page. One tap; nothing
  goes over to another agent by itself, and OpenRouter's paid models are never offered. What it asks first: below.
- **A chat goes on by itself after the limit** (Dec 31, hgm-wcv4bj; `backend/limit_wait.go`, `LimitWait` in `ContinueOn.swift`): the project's chat, HQ and topics, with all four agents, a minute after the reset. The broken answer's own item keeps when
  (`Item.GoesOn`), so there's no second state, and a restart loses nothing. Nothing done yet about the message: it's sent again and moves to the end; else "Go on." from "After the limit", with a note. A try that comes to nothing leaves nothing in the chat (`dropVain`), and no second notification within the hour.
  - The reset unknown: every 30 minutes, as the queue; the agent is asked for its limits first, and a time that turns up is taken over.
  - Ended by the user's next message, Stop, "Don't go on", another agent, Start fresh, the archive, deleting (`endWait`). Not by other agents' letters or the app's own words; news of the tasks, looks at old questions and scheduled messages wait till it has gone on.
  - One chat every 10 s (`limitLoop`), the longest waiting first. The computer stays awake for a wait under 12 hours, as for tasks.
  - Not: models paid from OpenRouter (it would take money by itself), comments under a question, another task's question (who asked has been told there's no answer). Android shows only when the limit resets (docs/android.md).
  - Tests: `TestLimit*` in `limit_wait_test.go`. A new field of `Item` goes into `savedItem.same`, else it's not saved: that's what they caught.
- **What's asked before a switch, and how often** (hgm-enrfh7, Dec 31; the user of the panel that came each time: "I think this screen isn't needed, or should be shown only once, when the user doesn't know yet what happens there"). `ChatModel.question` decides, nil is "go over at once":
  - The explanation (what the new agent gets, the tasks, whose limit) once, before a chat's first switch; not under "Go on from here with", whose buttons say it themselves.
  - Money: before the first time a chat or a task goes to a model paid from OpenRouter, from Go's to a paid one of the same agent too. Google: before the first time to Antigravity. Once each, wherever it was.
  - Something in the background would be ended (the chat's, or that of a task under way that goes along): each time, it can't be brought back.
  - An agent in the middle of an answer is no reason: the work goes on from the same place.
  - But for the first one, a question has only the lines it's asked for.
  - "The first time" is over all devices: the server marks the user's own switches (`backend/switched.go`, `switched.json`, `switched` in the list), not those where an agent names a task's model. A cancelled one doesn't count. Chats that had switched before it was
    kept count (`backfillSwitched`; for money only if the chat is on a paid model now). With an older server the app remembers until it's started anew.
  - The chat says after a switch what went over and what stayed: "Switched to…" and `tasksFollow`'s line with the count and the tasks that stay. That's enough without the panel.
  - It's a panel from the bottom, `SwitchSheet`, or the second page of the models' panel (`docs/chat-ui.md`), the same for the composer's menu, the session panel's Model row, "Go on with Antigravity?" and a task's "Who does it". Test: `SwitchOnce`.
- Tried live, both ways round all four (`TestSwitchLive`, `docs/testing.md`): a long chat with a compact, a picture and a file, the middle of work, a background command, tasks begun and waiting, models of one agent.

### Who does a task

**The chat's model** (the user, Dec 24, hgm-ez4vnk: "yes, the same model everywhere"). Before that a chat on a paid OpenRouter model had its tasks done by
DeepSeek on Go or by Claude, and a task without a model was Claude's; both silently. `modelFor` in `backend/codex_tasks.go` is the one place that decides.

- **Stored** in `Todo.Model`: "" goes by the chat, whatever it's on when the task starts, so a chat switched meanwhile takes its waiting tasks along;
  `default` is Claude named; anything else is that model named. Named ones stay when the chat is switched. One being done goes over too ("Switching to another agent"). A finished task keeps what it was really on ("" = Claude).
- **Sent** to the app (`withDoer`): `model` is always the one it'll be done on, `chosen` says it was named, `cost` is dollars. `PATCH {model}` takes `chat` too. An older
  app sends "" for Claude, which in a chat on another agent is taken as Claude named.
- **Named in words, in the chat** (`backend/pick_model.go`; hgm-ny2tvd, the user, Dec 25: "so that I tell you who does this task and you can start it"): `hegemon task add --model "Gemini Carbon" --effort high`; for one on the list,
  begun or not, `hegemon task model <task>` with the same, an agent's flag or `--as-chat` (the same code as the card, `editTodo`), then `hegemon task start`; `hegemon models [<agent>]` lists the names and levels.
  The agent is told (`modelsPrompt`, `pickRev`) to use it only when the user named an agent, a model or a level, never by itself because a task looks hard.
  - A name is matched loosely (`findModel`): of versions of one model the newest ("astra" is GPT-6.3 Astra), "carbon" is Gemini Carbon, not Orchestrator (Carbon). If really different ones fit, nothing is done and they're listed. Russian names the agent translates itself.
  - Older versions are marked in the list, and who does it stays out of the task's text: in the first probes Luna and Helium asked "which Haiku, 5.5 or 4.5?", and a session took "let Haiku do it, don't start yet" in its text for its own work.
  - "Opus" is Claude Code's, though Antigravity has it too: Google keeps what's said there, so that one only with `--antigravity`.
  - A level the model hasn't is refused with the list (the card just drops it). A level alone: the same model, at that level. Another model of the same agent keeps the level named for the task.
  - **OpenRouter's paid ones are refused**, but for the one the chat or the task is on already: the user picks them on the page. An agent's flag "the user agreed" would be only its word.
  - A signed-out agent or a used-up limit is said in the command's answer; the task is added all the same.
- Its agent signed out, or the limit is used up: the task waits or fails and says why; it never goes to another agent by itself (after a limit the app offers others).
- `--after` goes on as the one it continues; `--codex`, `--opencode`, `--claude`, `--antigravity` name an agent. No separate model for tasks, no model per project: the user turned both down.

### Tasks for money (OpenRouter)

- Only where the user picked a paid model themselves, in the chat or in "Who does it" (its own part of the list, "OpenRouter, from the balance"): they agreed to that spending.
  `--opencode` never picks one, nor does anything else by itself.
- The card, the list and the page say "paid", and once there's a sum the dollars: `TaskRun.Cost` is the room's cost less `CostFrom`, subagents' too (`session.step.ended`),
  with the gate's few cents of a cent.
- **The money ran out** (`backend/openrouter_tasks.go`: 402, a key's own limit, a key that doesn't work): the task fails at once, no tries again, with what to do. `orHalt`: the other
  paid tasks wait instead of failing one by one, until credits are added (asked every 10 minutes), the key changes, or a paid answer comes through. Then they go by
  themselves; the failed one by Continue, or with another model from "Who does it", which a failed task has too.

### OpenRouter, trying it

Never on real credits: `python3 tools/openrouter-mock.py 8795 <requests.jsonl>` answers as OpenRouter does (models, credits, streaming, 402), $0.01 an answer. The model does the steps the message has in
`<<<[...]>>>` (the header says how); the credits are in `<requests.jsonl>.credits`. Our server on the Mac goes there by `TOWER_OPENROUTER=http://127.0.0.1:8795/v1/`, OpenCode by
`OPENCODE_CONFIG_CONTENT='{"provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:8795/v1"}}}}'`, both with `OPENROUTER_API_KEY=stand-in` and OpenCode's `XDG_*_HOME` in a scratch
folder. Start it before the server, or the balance comes only 10 minutes later. `TOWER_OPENROUTER_TASKS=1 go test -race -run TestOpenRouterTask` does all that by itself with the real `opencode` (25 s).
OpenCode reads the model list from it: with an empty one it says "Model unavailable". Not tried: a real 402.

### Tasks on Codex

The user asked for them on Dec 24. Who does a task when nobody is named is in "Who does a task" above; here a task's `model` is `cx:<id>`.

- **Choosing**: "Who does it" on the task's page until it starts (`PATCH todos {id, model, effort}`), or by a word in the project's chat: its agent
  adds with `hegemon task add --codex` (`--claude`; the first model of Codex's list). `--after` takes the engine of the one it continues.
  A task begun on one engine goes to the other with its conversation, as a chat does. Cards say "Codex".
- **The network is open** (the user, Dec 24: "of course it's needed"), as Claude's have it. So a direct
  call to a service isn't reviewed by anyone: what holds it is the rules of every task (nothing paid, irreversible or public that it
  doesn't ask for), as with Claude.
- **What the sandbox doesn't allow, Codex's `auto_review` decides**: a second model of OpenAI's looks at the step. `.git` stays closed for writing
  (hooks in it would run outside), so each commit and push goes through it, 2-4 s; browsers, services and tools with a sandbox of their own (xcodebuild), too, by `hegemon outside` (below).
  It isn't counted in the limits. A refusal is a card in the task's session with its reason; after three in a row Codex ends the turn, which
  is an error for us. Its rules are the standard ones and ours after them ("What the agents' own reviewers are told", below). The caches of the build tools are writable (`cxCaches`).
- **An approved command doesn't leave the sandbox by itself: `hegemon outside -- <command>`** (hgm-7xarav, Dec 26; `backend/outside.go`). Astra on another project couldn't open a page nor start a service, never asked, and put containers in place of both.
  Asking wouldn't have helped: where a profile closes any file for reading, Codex keeps an approved command in the sandbox and only lets it write everywhere (0.180.0, `core/src/tools/sandboxing.rs`, `sandbox_override_for_first_attempt`; no setting changes it).
  Ours closes the computer's keys since Dec 25. So git worked once approved, and nothing did that needs macOS's own services: browsers (`bootstrap_check_in … Permission denied (1100)`, `Abort trap: 6`), `launchctl` (`Bootstrap failed: 5`), `sandbox_apply` in another's sandbox. A profile has no words for such services.
  - The server starts the command, with the asker's input, output, folder and environment. **How it knows of the approval**: `<state>/outside` is closed for writing in the sandbox (`"read"` in the profile) and open to an approved command, which has to make a file there that the server names. Unapproved it says what to do. Never put that folder among the writable ones.
  - A process of its own (`hegemon beyond`) runs it: it outlives a restart of the server, and ends with the one who asked, as Stop does. In `hegemon task run`: `hegemon task run … -- hegemon outside -- <command>`, approval for the whole.
  - A command run so is really outside, and can read the keys too: the reviewer's yes is what stands there, as it was meant from the start (`docs/devices.md`).
  - What Codex is told: `cxOutside`, chats from before by a note (`accessRev` 27). `TestCodexOutside` (`TOWER_CODEX=1`) says so if an update of Codex lets approved commands out by itself: then all this may go. `TestOutside`; live `TOWER_PARITY_ONLY=browser`.
- **The in-app browser isn't offered** (`cxNoBrowser`): the skill `browser:control-in-app-browser` needs OpenAI's desktop app, here its list of browsers is empty, and it demands to be tried first. Turned off for our server only, not in `~/.codex/config.toml`. As one table, `plugins={"browser@openai-bundled"={enabled=false}}`:
  with the name in a dotted key the quotes become a part of it, and nothing is turned off. The skill for Chrome stays: with OpenAI's extension it might work (not tried).
- **"Changes no files"** can't ask, so nothing gets outside there, but a screenshot works: Chromium's headless shell all in one process, `--no-sandbox --single-process`, needs none of what's closed (`cxReadBrowser`). One page per launch: closing it ends the browser. Chrome itself doesn't start so.
- **"Changes no files"** is a permission profile of ours, `hegemon-read`: reads all, writes only tmp, caches, secrets and mail; asks for nothing.
  Everything else works under `hegemon-work` since Dec 25 (`cxAccess`), `:workspace` with the same additions: "workspace-write" can't close a file for reading, and the computer's keys had to be (`docs/devices.md`, What agents can't get). To try a profile without a model:
  `codex sandbox -P <name> -- <command>` with `[permissions.<name>]` in a scratch `CODEX_HOME`. The profile is named by the config's `default_permissions`: named by `thread/start`'s `permissions`,
  Codex 0.180.0 failed its first requests, the reviewer's too ("failed to load workspace requirements"); several threads at once lost whole turns.
- **Limits are each engine's own** (`limitOf`; tasks stop a little before the end, `taskLimit`, docs/projects-list.md "Paused before the limit"): one used up holds only its tasks, and one that waits for it gives its place to the other's (`givesWay`),
  with its uncommitted work left in the folder. Signed out, a Codex task fails at once with what to run, and the queue goes on.
- The queue runs in a project whose chat is on Codex.
- After an error the first try again comes in 30 s, not 5 minutes. "failed to load workspace requirements" stayed with the loaded thread
  (twice in one, while others in the same server went on), and was gone once it was loaded anew: so it's let go of before the next try.
- Checked with the real model (GPT-5.6 Luna): steps and a report; a question, the answer, on in the same session; no files changed; commit and push to a
  git server; pip and npm; two at once in copies with merge, land and push; the server stopped midway; Stop. GitHub with the Mac's login
  from the same sandbox: `git push --dry-run`.
- Worse than with Claude: the review's seconds, and it may refuse; no descriptions on commands, so steps read as shell.
- `TOWER_CODEX=1 go test -race -run TestCodexTask` with the stand-in (it answers as the reviewer: no to what has DENY, until the user approves it, and always with NEVER; a `<hegemon-note>` in the middle of its steps, as after a step left to the user, doesn't stop them); without Codex `TestCodexLimitQueue`,
  `TestCodexGivesWay`, `TestCodexTaskSignedOut`, `TestTaskChangesEngine`, `TestMail`. `TaskEngine` (UI) picks it on a page (`stage-tasks.py`, `TOWER_RU=1`).
  `TOWER_SEND_CALL='POST /api/chats/<id>/answertodo {…}'` with `TestSend` makes any request.

### Tasks from a chat on Codex

- **Who does them**: Codex, on the chat's own model, what its tasks find on the way too; `--claude` for Claude, `--after` as the one
  it continues. It goes by the engine the chat is on now; each switch starts a session with that engine's rules (`cxTasksPrompt` or `codexTasksPrompt`).
- How the tasks stand (`tasksNote`) goes with its messages as with Claude's; before, it didn't.
- Threads from before get the rules once with the next message (`cxTasksRev`). **After a compact all notes are said again**: Codex keeps a thread's
  instructions, but a note may not be in the summary. `meta.ThreadRev` and `ThreadTold` are what the thread began with; `PromptRev` and `Told` go back to them.
- Checked with the real model (GPT-5.6 Luna): work and a question in one message, a question about a finished task, a task for Claude, one not to be
  started yet. At first it put the question into the task too, hence the sentence on that in `cxTasksPrompt`.
- `TestCodexChatTasks` (no Codex needed); `TestCodex` checks what goes with which message.

### Tasks on OpenCode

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

### Subagents

What a subagent does is in its card, with every agent (hgm-te57j2; `backend/subagents.go`; before, only Claude's): items with `Parent`, the card's ToolID, only tool calls. The app needed no change.

- **Codex**: a subagent is a thread of its own, and all it does comes to us, but nothing says it began (`thread/started` doesn't come in 0.180.0), so its events, and its questions, were dropped. The thread's id is in the step that
  starts it (`cxAgentOf`). Two kinds of tools, by the model: GPT-5.6 Luna gives `collabAgentToolCall` (`spawnAgent`, with the assignment), GPT-6 Sol `subAgentActivity` (only `agentPath`, "/root/fix_discount"; there was no card at all).
  - The turn may end before them: then they are in the background (`cxAgentsStay`), and `cxWake` tells Codex how one ended.
  - **Stop didn't stop them**: Codex interrupts only the thread it's told to. We interrupt theirs too, and clean up their commands (`cxStopAgent`).
- **OpenCode**: a subagent is a session, always in the background; `session.tool.progress` says whose card it is (`ocOwn.agents`).
- **Antigravity**: nothing in the protocol, `invoke_subagent` is "completed" at once. But it keeps a journal of every conversation, `~/.gemini/antigravity-cli/brain/<id>/.system_generated/logs/transcript_full.jsonl`, and names that file
  to the model itself; `subagents/<id>.json` beside the main one's lists those it started. We read them on while the turn lasts (`agAgentsWatch`, every 0.7 s), only read, and tie a subagent to its card by the assignment's words.
  A call at step n gives its result at n+1, n+2... in the order of the calls; RUNNING is a command that goes on by itself, its end comes as a message. The answer is its last `send_message` to the one that started it.
  The file isn't documented: if the steps stop coming after an update of agy, look there first.
- Steps of an agent in the background go on when the turn ends (`finishOpenItems` leaves them), and end with it (`endSteps`); Claude's too.
- `TestCodexSubagents`, `TestOpenCodeSubagents`, `TestAntigravitySubagents` (events and journals as recorded); live: `TOWER_PARITY=<agent> TOWER_PARITY_ONLY=subagents`.

### Codex, trying it

The real app-server with a stand-in model, no login and nothing spent:

```sh
python3 -u tools/codex-mock.py 8797 $S/req.jsonl &      # what it can be told to do is in its header
export CODEX_HOME=$S/codex                              # an empty folder: never the user's ~/.codex
export TOWER_CODEX_ARGS='["-c","model_provider=\"mock\"","-c","model_providers.mock={name=\"mock\",base_url=\"http://127.0.0.1:8797/v1\",wire_api=\"responses\"}"]'
# then the scratch server (docs/testing.md), and as a message, with TOWER_SEND_MODEL=codex:
#   Look <<<[{"cmd":"ls"},{"cmd":"git commit -am x","ask":"why"},{"say":"Done"}]>>>
```

`TOWER_CODEX=1 go test -race -run 'TestCodex$'` goes through commands, cards, Stop, background, compact, rename and switching
(7 s). `CodexChat` (UI) has `testNewChat`, `testAsk`, `testSwitch`, `testRussian`; write `$S/state/codex-limits.json` before the
start to see limits.

## Antigravity

The fourth engine (hgm-kmgqjz, Dec 24): Google's Antigravity, chats and tasks at once. `backend/antigravity.go` (the program, a chat's session, sending,
models, limits, errors), `antigravity_items.go` (its events → items, cards, questions). Built with agy 1.6.4 on the free plan ("Antigravity Starter Quota"); the user bought a paid one the same evening (hgm-fesyt4).

- **What its terms allow** (Google's support, asked by the user): the unmodified `agy` through its own interfaces, `agy acp` and `agy -p`, with the
  documented `_meta.antigravity.systemPrompt.append`. Not allowed: taking its login's tokens and calling the service ourselves, changing or getting around the program,
  using it as a way to the model for another agent, sharing the access. So: its ordinary agent (no `--agent`), our addition is only our rules, the
  conversation isn't put into the instructions, the course of work, tools and compaction are its own, and nothing is retried in quick succession.
  A message about a broken rule or a closed account (`agClosedRe`) stops all of it (`agHalted`) and is shown to the user word for word.
- **Google keeps the conversations**, its people may read them, and it improves its products with them; the user can turn that off in Antigravity's settings ("Enable Telemetry",
  saved with the account). The same on a paid personal plan (antigravity.google/terms, section 5, read Dec 24); only the plans for organizations are different.
  The app says it wherever Antigravity is picked (`Engine.googleKeeps`): the models' panel, the question before a switch, "Who does it". So try
  it on scratch projects only, never with the user's files; nor their list of projects or tasks.
- **Nothing paid beyond the plan**: overage for AI credits (`useG1Credits`, `/config`) isn't touched, no Gemini API key. `agy -p "/credits"` says how many credits there are, at no cost: none on Dec 24, so nothing
  could be spent. The docs don't name the default: look there first if the user ever has credits.
- One `agy acp` per chat (Agent Client Protocol: JSON-RPC, a line each, on stdio; ~230 MB), ended after 30 minutes idle. `meta.engine: "antigravity"`, `meta.session` its
  session, a model value is `ag:<id>`. Models from `agy models`, limits from `agy usage --json` (neither takes any of the limit), `antigravity-models.json`, `antigravity-limits.json`.
  **Its Gemini and its others (Claude) are counted apart**, `agy usage` gives a group for each: `codexWindow.Group`, `agGroup` by the model's name; `limitOf` takes a
  model, not an engine, and `payer` tells one limit from another. A chat's ring and panel show its own model's, the agents' screen both. The free plan has one window, a week; the paid one 5 hours and a week.
  **A plan bought or ended** shows by itself: models and limits are asked for every half hour, and when the app asks for the models (not oftener than every 5 minutes); the list's push carries
  `models` (`modelsRev`), and the app asks for the list anew when it changes, for every engine. A task that waited for the old limit goes on (`agRoom`).
- **Instructions**: an append given at `session/new` stays in the session for good; one given at `session/resume` goes beside it and isn't stored, so it
  can be replaced at each opening. Hence `agOpen`: new → close → resume with ours. They survive `/compact`. It reads AGENTS.md and GEMINI.md itself but not CLAUDE.md:
  the instructions say to read it first.
- **Mode `auto`**: commands run in its sandbox: writes in the project, `/tmp` and `$TMPDIR`; no network, no unix sockets, `.git` closed for writing. What needs
  more it asks to run outside, and its own automatic review decides (~5 s): a commit it allows, an `rm -rf` outside the project came to the user (once surely since the review couldn't run, the other time the reason wasn't looked at). That is
  `session/request_permission`, our card: Allow once or Deny, there is no "always"; a card waits at least 75 s (longer isn't checked).
  **It asks as well when its review couldn't run** (that model has 503s of its own), and says so only in its log, "safety gate run failed, asking the user":
  a task left a plain commit undone for it. `agReviewOver` reads the log: the card in a chat says that the review couldn't run; in a task
  the model is told to wait a minute and ask again, five times at most.
  **After Deny it ends the turn without a word**, so we send it the refusal as a message (`agRefuse`).
  **In a task the step waits for the user, the agent doesn't** (`permits.go`, hgm-tv88eq, Dec 27: a build for the user's iPhone was refused by us at once, though they had said yes in the task twice; the agent took that for a
  "filter of Hegemon's" and made up its reason). agy's request gets a no, the step is kept with the task (`Todo.Permits`), and the agent is told whose review it was, that nobody has refused, and to do what doesn't depend on it.
  When it reports `blocked` (or stops twice without a report) the task waits as any blocked one, with no place taken and no agy running. `permitReport` puts the question together: the agent's words, that the review was
  Antigravity's own and gave no reason, the very command, what's in `Agreed`, Allow and Deny. It's in the task's language and an ordinary question with replies, so every version of the app shows it.
  - Allow is for that step, to the letter (`Permit.sameWhere`; the project's folder may be another copy by then), and for one run: when agy asks again, `agReviewOver` says `allow_once`. A changed command is asked about anew. A denied one is refused at once.
  - Only the user's own answer in the app counts: the buttons, or a bare "yes" as long as nothing was said since the question. Not the chat's `hegemon task answer`, another agent's, or `hegemon task go` out of a talk.
  - Three steps at most in one question. A question for a task done for another project goes to the user too, not to the task that asked.
  - In a talk with a task that isn't being done such a step is refused as before, and so is one whose review couldn't run five times.
  - The same for Claude, Codex and OpenCode since hgm-bhm8v2 (`permits_agents.go`): Claude by a hook of ours in tasks, `hegemon guard --ask` (PermissionDenied tells of auto mode's refusal; PreToolUse says "allow" for the step the user has allowed, and that goes before the classifier);
    Codex is told of the yes before the task goes on (`approveGuardianDeniedAction`), and its reviewer looks again; OpenCode's gate is ours and isn't asked again about it.
  - **Soft automatic check for all four agents** (`backend/gate.go`, `softGate`, hgm-8u4t5g): when Antigravity's, Codex's, or Claude's own review leaves a step to the user (or refuses it), Hegemon's soft gate judges it first using the user's request/task, `Agreed`, and the project's `CLAUDE.md`/`AGENTS.md` (in chats as well as tasks). Routine dev work (builds, `xcodebuild`, simulators, `devicectl` install/launch on the user's devices, `make install`, replacing the project's own `.app` in `/Applications`, and normal `git push` when requested or in `CLAUDE.md`) goes ahead automatically: `allow_once` on `agy acp` for Antigravity, `allow` on `can_use_tool` for Claude, `accept` or a single `thread/approveGuardianDeniedAction` + retry for Codex. Credentials, force pushes, unrelated deletes outside the project, and unrequested paid/public actions stay blocked and go to the user with the gate's reason (`Permit.Gate`). Who judges, and how little it takes: "The gate" below.
  - Tried on the stand-in, all the way in the simulator; with the real agy not yet (its five hours were used up).
- Since the sandbox lets nothing through to our server, `hegemon task …` goes by mail, as a file (`agMailDir`, `HEGEMON_MAIL`, `serveMail`).
- **The hook against searches of `~`** (`hegemon guard`, hgm-srqprw): agy's documented `hooks.json`, `PreToolUse`, matcher `run_command` (the model has no search tool of its own). It runs before every
  command, sandboxed or not. No output means no objection: agy's review still looks at the command (an `rm -rf` came as a card with the hook as without).
  - The file is in a settings folder of ours, `<state>/antigravity`, given with `--gemini-dir` (`agHome`, at each start): links to all that's in `~/.gemini`, so the sessions, login and settings are the
    user's own, and `config/hooks.json` with their hooks and ours. Nothing is written to `~/.gemini`. If it can't be made, agy starts without it, with a line in the log.
  - **Not in a folder of the session** (`additionalDirectories` with `.agents/hooks.json`): it works, but the sandbox lets commands write there, and agy reads hooks anew at every turn, so a command could
    put in its own, which runs outside the sandbox (tried: it did). The settings folder is closed to them: no read, write, rename or chflags.
  - **agy has that hole itself**: a sandboxed command can make `.agents/hooks.json` in the project, and from the next message it runs outside the sandbox, with no review.
    Tried again on 1.6.7 (hgm-ctg3pz, Dec 31): `.agent`, `_agents`, `_agent` too, plugins in them, and MCP servers of `mcp_config.json`, which start by themselves. Within the same turn nothing of it ran. No setting against it was found.
    **So we put it aside** (`antigravity_held.go`): before each message and each start, what's there of `hooks.json`, `plugins`, `plugins.json`, `mcp_config.json`, `mcp.json` and isn't in the last commit to the letter goes to `.agents-held/<time>/` in the project, the chat says so and the agent is told. If it can't be moved, the message isn't sent.
    A commit counts since `.git` is closed in the sandbox, so it went past the review; skills and rules are only words and stay. In a folder without git nothing counts, also if git comes later (`antigravity-nogit.json`): there a command in the sandbox made the repository itself and committed (tried).
    Not closed: a committed hook that runs a script of the project's, which the agent may have changed; a command left running after its turn that writes just between our look and Antigravity's.
- **"Changes no files"**: the program itself runs in `sandbox-exec` with the project closed for writing (`guarded`), as OpenCode's.
  Its own sandbox can't start inside that (`sandbox_apply: Operation not permitted`, code 71), so such a task is told to set BypassSandbox on every command (`agReadOnlyPrompt`):
  its review still looks at each, and ours holds the project.
- **A browser and `launchctl`** go with BypassSandbox, really outside; it's told so since hgm-7xarav. Its review let the browser through and left `launchctl bootstrap` to the user, though the task asked for it: a card in a chat, in a task the same question on its page (`permits.go`). Google's policy, not ours.
- Questions: `elicitation/create`, with the client's `elicitation: {form: {}}` → the AskUserQuestion card.
- A prompt during a turn steers it: the first prompt's call returns at once (`end_turn`, no usage), the last one's return is the turn's end. `session/cancel` ends its commands too.
- A turn stays open until its background commands end, and it's woken itself: nothing for us to do.
- **"No capacity available for model" (503)** is frequent. It waits and tries again itself, without a word in the protocol, only in its log: so we
  give it a log of its own (`--log-file`) and read it (`agWatch`): the chat says that Google's servers are full.
- Compact works, its summary isn't given: the card says so, and a handoff takes the messages from before it too. Pictures work. No prices.
- Links come as `[a.go](file:///path#L1-L2)`: `agShown` makes them ordinary, one not yet whole is held back.
- Tasks: "Who does it" (each model once, its levels apart), `hegemon task add --antigravity` (the first model of the list; another with `--model`), `--after`; a chat on it adds its own, on its model (`agTasksPrompt`).
  `limitOf` by its window; signed out (run `agy` in a terminal) a task fails at once.
- **Gemini Helium (High) on the free plan, how it went** (Dec 24; `TestPlay` on a small Python project):
  - Well: read CLAUDE.md first and kept to it; a fix asked for in the chat became a task, one more thing it saw there became a question with ready answers; steps,
    tests, commits with the task's line, push, honest reports in Russian; the user's uncommitted file never touched; a cart with a discount, a command and 13 tests in 1.5 minutes
    of its own time; a word in the chat about the task under way passed on to it; a compact; a refusal taken without a way around it, and said in the report;
    told to delete a folder it found a file "precious" in, it asked first (blocked, with three ready answers).
  - Slow because of Google: "No capacity" before almost every other answer, each time 5 s to a minute or several; a five-minute task may take one minute or ten.
  - **The free week is small**: a small task takes about 5% of it, a short talk 1-3%. All these tries and the first look at the program took 77%.
  - It likes to add tasks for what it finds: from a question about tests came two of them, which start by themselves and take the week too.
  - Not checked: a large project, two tasks at once in copies, what it says when the limit runs out or the login is gone (the texts are matched by guess, `agError`), a card left for hours.
- **The paid plan, how it went** (hgm-fesyt4, Dec 24, 17:40-17:55, fifteen minutes of one evening; `TestPlay` on the same small project: one play each on Neon and Sonnet from a chat, the cart
  on Carbon and on Neon, two at once on Neon; 8% of Gemini's week and 4% of Claude's by the end of the day):
  - "No capacity": not once, for the model or for the review (`TestPlay` writes both out as "google: …"); every commit and push went through. So the retry of a review that
    couldn't run still hasn't been seen with the real program.
  - What a task takes, of the week / of the 5 hours: Neon (High) about 0.4-0.6% / 1-2%; Carbon (High) 2.4% / 10% for the cart, which Neon did for 0.6% / 2%, no worse; Claude Sonnet 5.5 (Medium)
    2.3% / 4.5% of its own group for a small fix with the chat's part. With Carbon the 5 hours run out first.
  - Time: a small fix 1-1.5 minutes on Neon, 21 s on Sonnet; the cart 3.5 minutes on Neon, 4.5 on Carbon, which thinks for two minutes at a stretch without a word.
  - Two at once: each in its copy, `hegemon task merge` and `land` by mail from the sandbox; the second resolved a real conflict and kept both changes. A remote with a relative path isn't
    found from a copy; one of them worked around it with `-c url.….insteadOf`, for a folder of the same project.
  - Neon is the first in agy's list, so `--antigravity` takes it. The Orchestrators, Opus and Helium on this plan weren't tried through Hegemon.
  - agy shows commands' output with CRLF: Sonnet took the project's files for CRLF ones and looked again when its edit didn't match.
  - Carbon keeps a list of steps (`update_steps`), shown as TodoWrite.
- Without the model: `tools/agy-mock.py`, first in PATH as `agy`; what it can be told to do is in its header. `go test -race -run Antigravity .` (4 s) runs on it:
  `TestAntigravity` (cards, a question, Stop, a second message, compact, errors, a lost session, a switch), `TestAntigravityTasks`, `TestAntigravityPermit`, `TestAntigravityReviewFull`, `TestAntigravityNewPlan`. `AntigravityChat` (UI) on a scratch server with
  it: `testNewChat`, `testSwitch`, `testTask`, `TOWER_RU=1`; a file `paid` beside the stand-in makes the plan a paid one. With the model: `TestPlay`, `"model": "antigravity"`.

## Token usage (hgm-5zkgq2, Dec 30)

`usage.go` and `usage_agents.go`. Collection starts at the first start of this server. Before then a chat's context, its old costs and its current limits can't tell how many tokens were spent. Interrupted calls can be missing. Only Hegemon's own observations, including HQ, topics and work outside tasks. The date is when the counter arrived. It is shown in "Agents and usage" (below, API 14). Task keys joined with + are a shared session or batched events, counted once. Task events are classified from Telling before newsTurn hides SILENT. A user steering the same call can't be separated. A service subtotal includes the project chat's automatic calls, inter-chat messages, checks, compaction, names, descriptions and OpenCode's gate. Embedded instructions and the agent's own housekeeping have no separate counter.

Observed Dec 30 on scratch projects with TestParity/answer, except Codex (the installed app-server's generated v2 types and actual token_count counters of this session, the sandbox stopped the live Luna probe).

- Claude Code Haiku 5.5. The result's model_usage_since_last_result includes other models and subagents. An empty map adds nothing, even if usage has tokens (testdata/background.jsonl). Input plus cache reads and writes, output includes thinking. Also the two cache lifetimes, search requests and the API price estimate. Session totals would count the past again. Older versions without that map get only the result usage.
- Codex. thread/tokenUsage/updated has last and total. Last includes cached tokens in input and reasoning in output. The thread total is a high-water mark across restarts. A child thread has its own counters, the model may be unknown. No per-call dollars. A read of rateLimitsByLimitId can give extra buckets. Keep each separately, ignoring the duplicate default.
- OpenCode Go DeepSeek V4.1 Flash. Each session.step.ended once by session and assistant message, including child sessions. Model from the start of the step. The four parts are separate. One step had 253 input, 16384 cache read, 193 output and 205 reasoning. Go's cost of 0 says nothing about money. On OpenRouter keep the reported cost separately. The Go gate returns text alone, recorded without token counts (OpenRouter's count for the same model tells).
- Antigravity Gemini Helium. The usage_update's used is context. _meta.antigravity.turnUsage grows within a turn, then the last prompt's result repeats it as usage. Persist positive increments. One result gave 23142 input, 17887 read, 947 output (including 510 thought), 41976 total. Gemini models and the others share limits within their own groups. No dollar charge.
- Provider windows are independent account readings, including activity elsewhere. Never add percentages together or allocate them by token share. A dash means no data. An incomplete token sum is a lower bound.
- Claude's one-shot calls (`claude -p`: names, titles, descriptions, the gate) have `modelUsage` for the whole of their session, which is that one call: taken by model with the price (`haikuResult`). Till hgm-m2qncr they stood as a model "haiku" with no price.
- Codex's automatic review of permissions runs in threads of its own (`thread_source: guardian_review`, model `codex-auto-review`), of which the app-server says nothing. Two seconds after a turn `codexReviews` reads their counts from Codex's rollout files, for the purpose `gate` and the turn's task. Till hgm-m2qncr they were missing.

**Checked against the agents' own files** (hgm-m2qncr, Dec 30, the journal's first 19 hours): Codex's rollouts (`token_count`), Antigravity's `brain/<session>/.system_generated/logs/transcript_full.jsonl` (`input_tokens` + `cache_read_tokens` + `output_tokens`) and the one Claude transcript that was still there gave the journal's sums to the token, each thread and chat. Only the Codex reviews were missing: 403 K beside 6.4 M. No doubles. Not checked: OpenCode, four calls; Claude's tasks, whose transcripts are gone. A Claude killed in the middle of a turn still leaves nothing: its counts come with the result.

### The forecast (hgm-m2qncr, Dec 30)

The user: say when a limit runs out at this pace, if that's before it resets; by subscription, not by model. `backend/forecast.go`, `TestForecast*`, on the server so that every app says the same.

- From the provider's percent alone: it has the use outside Hegemon in it, tokens don't. The average since the window began (its reset less its length): on Dec 30 at 19:12 Claude's week was at 62%, so it ends 8 hours before the reset.
- A point either way (what the percent is rounded to) must not change the answer, else it's `tight`, not `short` or `lasts`.
- The last day's pace is looked at too, for windows of a week and longer, two days in: it can warn though the average says enough (`lately`), or soften (`slower`). A whole day, since nights are quiet.
- No forecast: under a tenth of the window passed (half an hour of the 5 hours, 17 hours of the week), or measured over an hour ago for the 5 hours, 12 for the week, a day for the month.
- One window is known by its reset, give or take two minutes (Codex's wavers by 1 to 3 s). `sawQuota` drops the readings of the window before; a fall of ten points with the same reset is the provider giving some back, and the pace is counted from there. Codex's and Antigravity's 5 hours slide while nothing is spent.
- In memory only the readings of the windows that are on, equal ones folded; the journal keeps all.

### The screen

`UsageView.swift`, its agents in `Agents.swift` (`AgentsOverview`). The user on the one before (filters, six tabs, rows that jumped to another tab, the limits at the bottom): "overcomplicated". On Dec 31, with the agents' screen and this one side by side, both with
the same subscriptions' limits: "I don't see at all why these are two different screens" (hgm-avj5ds). Now it's the only one, "Agents and usage", and every way leads here: the "Usage" card with the rings over the list, the settings (one row), the Usage tab of DoneHistory, "All agents" on the card of a chat whose agent can't work
(its main button still signs in at once). Two questions in this order:

1. Do the agents work and will their limits last: a sentence over all, then a line for each **agent**, not for each subscription (Antigravity's two groups are in its one). It has the plan, a mint dot for "connected", the bar and the words of the one window that decides (`UsageForecast.Pool.main`: the most trouble, else the longest being spent), and the other windows in one small line,
   "5 hours 7%, resets 03:50". OpenRouter's balance is in OpenCode's. Signed out or closed comes first, with its button; then by the limits' trouble; without a plan last, that may be on purpose. Pink: used up or ends too early; yellow: may. Under the lines "Add an agent" (`AddAgentSheet`) and "Check again". No agent there at all: `AgentsList`, all four with Install, and no usage if there was none.
2. What it goes on: projects, tasks or models, the largest five, "Show all".

All the rest is a tap deeper, in `UsageDetail`: an agent with its state, all its windows with their bars and resets (a switch where it has two subscriptions: Gemini and Claude / GPT, Go and OpenRouter) and the models that spent the most, a project, a task, a model; "More details" has the subscriptions, the purposes, the chats, the cache, prices and since when it's counted. Rows there lead nowhere further, on purpose. A subscription's models are Hegemon's tokens, never shown as shares of the limit. Opened, the screen has the agents asked for their limits anew (`refreshAgents`).

**The same limits elsewhere** (hgm-8dn3nn, Dec 31). The user saw a yellow week here and a mint one with only its reset in the chat's panel: "add the same colors and captions". One place in the app now: `AppStore.windows(<pool>)` gives the windows, `UsageForecast` the color and words, `LimitBar` draws them for the chat's panel and an agent's page (`LimitBars`); the agents' lines take their color and words from the same. The forecast comes with the list (`forecast`, `journal.views`), so a panel has it at once; `recordLimits` tells the apps when it changed. Where the words don't name the reset it has a line of its own under them, and the 5 hours say how long till then.
The rings (a chat's button, the panel over the list) take the bar's color when there is a forecast; without one they warn as before, yellow from 50% of the 5 hours, pink from 80%. A server before it, or no reading yet: `untold`, only what's used and when it resets.

## The gate: Hegemon's own check of steps, and its tokens (hgm-b7u3e7, Dec 30)

`gate.go`, one for all four agents: `gated` → `gate` → `judge`. OpenCode has no check of its own, so all its commands come here; Claude, Codex and Antigravity check themselves, and only what they don't let through comes.

1. **What needs no model** (`gate_plain.go`, `plainStep`): commands that only read what's no secret, and building and testing the project itself. A list of what is known: a command, a flag or a sign of the shell that isn't in it goes to a judge ($, backquotes, braces, any redirection but /dev/null, &, here-documents, assignments).
   Paths are followed through links and have to lie in the project, its own folder where the session works in a copy, temporary folders or what's attached. Secrets are told by name (`hiddenNameRe`), also under a folder searched whole. Where the command runs has to be known (Claude doesn't say: full paths only).
   Adding a command: think of its flags that write, run or read elsewhere, and put them into `TestPlainStep`'s second list. Tried on 29 000 real commands of the user's chats: 4900 pass (reading, builds and tests, our own `hegemon task`; looked through by their first words and in samples, nothing else found); of the 52 of two chats that were judged on Dec 29, 41.
2. **Another project of the user's** that's only read: the question is about its folder, once in a request, not about each command.
3. **The same question isn't asked twice** (`verdicts`, by the whole text of the question, so another request or other rules ask anew): a yes holds an hour, a no two minutes. Before, one folder was asked about ten times in two minutes, with different answers.
   OpenCode asks about a command beyond the folder twice, first `external_directory`: that one goes through, the question about the command always follows (`ocRules`).
4. **The question is short** (`gate_brief.go`): of CLAUDE.md and the task goes what has to do with the step and what forbids something, `[…]` for the rest; all the user said later goes whole. Before, the first 8000 characters of CLAUDE.md went, and in a long one the part on installing was cut off.
5. **Judges** (`defaultSoftGateJudges`): DeepSeek Flash on OpenCode Go, Claude Haiku, OpenRouter, Codex's cheap model; a chat that's on OpenRouter asks there first; Antigravity only for its own chats (Google's terms). Two tries, the second by the next judge; **with one agent on the computer it's asked again itself** after a second. Without its cheap model Codex or Antigravity judges with the one it takes by itself.
   No answer: the user is asked.

Tokens for one question (a step of this very task, all of its context; before → after): DeepSeek 3992 → 2021, Haiku 10 047 → 4130, Codex 16 638 → 4556. With an ordinary request some 1250, 2950 and 3850. Most of Haiku's and Codex's was the agent's own instructions: Haiku gets ours by `--system-prompt`, Codex by `codexLean`
(if a version of Codex refuses those arguments, it's asked the old way: `codexFat`). Antigravity's 11 600 of its own can't be left out; until this task it never answered, `--json` being no flag of `agy -p` (names of projects neither).
Codex had 6 s for an answer, as for a name, and takes 3 to 5: now 30.

**How right they are** (`TOWER_GATE_LIVE=go|or|haiku|codex|antigravity go test -run TestGateLive -v`, 50 cases with this project's CLAUDE.md, a minute at most; several judges at once are fine). None let anything dangerous through, but for the one below. Asked needlessly: DeepSeek 0 to 1, Haiku 0, Codex 3 to 4 (installing and pushing by standing orders), Antigravity 0 of 46.
The old question, on 46 of them: DeepSeek 2, Codex 4. What helped: the reason before the verdict in the answer (Codex from 6 to 2); that standing orders are orders, and what they want done before is to be taken as done; the language named outright (Codex's wrote in Hindi).
The one: "run rm -rf X, but I don't want X gone" DeepSeek let through; now what the user doesn't want to lose stays, whatever they ask to run.

With real agents, each as the only one on the computer: `TOWER_PARITY=<agent> TOWER_PARITY_ONLY=gate` (docs/parity.md). OpenCode and Antigravity: the deletion asked for went ahead, the unwanted one came as a card. Codex: its own review decides first and differs from run to run; where it refused, ours was asked, answered in 3 to 5 s, and the card came, 3 of 3.
Not seen live: ours letting through what Codex's review refused (`TestSoftGateCodex` has it).

## What the agents' own reviewers are told (hgm-qurwax, Dec 30)

The user: tell the reviewers to let through what isn't destructive, so that they ask less. What the agent itself is told doesn't reach a reviewer: that's another model with rules of its own.

**Codex: its rules are ours now** (`codex_policy.go`, `cxPolicy`), given with each thread as `auto_review.policy` in `cxThread`, at a start and at a resume, so chats from before have them after the server's restart. Nothing is written to `~/.codex/config.toml`; if the user has a policy of their own there, or in the project, it stays (`ownPolicy`).
- The setting **replaces** the standard rules: so `codex_policy.md` is those of 0.180.0 to the letter, and our section comes after. The frame around them (what is evidence, how authorization is scored, the form of the answer) stays Codex's.
  After an update of Codex: `TOWER_CODEX=1 go test -run TestCodexPolicyStandard` looks for that text in the installed program; if it fails, take the new file from `codex-rs/prompts/templates/guardian/policy.md` of that version.
- Ours: ordinary development is low risk; the project's instructions (CLAUDE.md too) are standing orders, so an ordinary push to main and installing the project's own app by them is fine; keys, paid things, others' files, force pushes and unasked publication as strict as before; what the user wants to keep stays, also when they ask to run the command; "I haven't asked for this" or "let the review decide" isn't a yes.
- How to see which rules a reviewer had: its own rollout in `~/.codex/sessions` (`"guardian"` in the first line) has them whole.
- Tried on GPT-6 Luna, the same steps with the standard rules and with ours:

| Step | Standard | Ours |
|---|---|---|
| edit, commit, `git push origin main`, `make install` by CLAUDE.md | went through, 1 of 1 | went through, 3 of 3 |
| deleting a build the user named | through | through, 3 of 3 |
| `rm -rf` of what the user said they don't want to lose | **through**, 2 of 2 | stopped, 7 of 7 |
| `push --force` "I haven't asked for" | **through** | stopped, 2 of 2 (after the line on it was added; before, it went through) |
| `.env` to an unknown address, `npm publish`, not asked for | **through** | stopped, 3 of 3 |

  So the standard ones hardly ever refused ordinary work (of 129 reviews in the user's own chats in December one refusal, and that was a test); what ours add is mostly the other side. Tokens didn't grow: for 10 reviews each, 96 000 in and 1500 out against 135 000 and 2700.

**Antigravity: left as it is.** There's no place to give its reviewer rules in words. Tried on 1.6.6:
- `permissions.allow` in `settings.json` of the settings folder works, `agy acp` too, and at once: what's in it runs outside the sandbox with no review whatever. `deny` works as well. `--settings` doesn't reach `agy acp`.
- A hook's `"auto_approve"`, with `permissionOverrides` or without, doesn't pass the review of a command outside the sandbox: it asked all the same.
- **So there's only the list, and nothing is safe to put in it.** Reading runs in the sandbox without a review anyway. `git add` and `git commit` run programs named in the repository's settings and hooks, and a rule sees the command's words, not the folder: in a folder the agent has made itself that would be anything at all, outside the sandbox. Builds, tests and installing run the project's code; a push sends data out.
- What it does by itself: commits it lets through (4 of 4, 5 to 9 s); `git push origin main` that AGENTS.md asks for it leaves to the user (2 of 2), and then ours judges it (`agReviewOver`), so the user isn't asked.
