# The agents: Claude, Codex, OpenCode and Antigravity: models, compaction, queued messages, background tasks, switching

What's the same for all of them is here. Each one's own, and what grew beside it, has been apart since Dec 31:

- `docs/opencode.md`: OpenCode chats, the Go subscription, OpenRouter and tasks for money, tasks on OpenCode
- `docs/codex.md`: Codex chats and tasks, its sandbox and reviewer, `hegemon outside`, trying it without a login
- `docs/antigravity.md`: Antigravity: what its terms allow, instructions, the sandbox, how it went
- `docs/token-usage.md`: tokens counted, the forecast of limits, the screen of agents and usage
- `docs/step-checks.md`: the gate (our check of steps) and its tokens, what the agents' own reviewers are told

## Models, compaction, messages, background


- Compaction (`backend/compact.go`; the user asked: after a compact, show the new context, the
  old history on a tap): Claude's `compact_boundary` becomes a `compact` item, and its summary
  (not on stdout: read from the transcript, the user message with `isCompactSummary`) goes into
  `summary`. The app starts the chat at the last one, "What Claude remembers" (a few lines, all
  on a tap), with "Earlier conversation · N messages" above that unfolds the rest. Older
  "Conversation compacted" notices were turned into these at startup (`backfillCompacts`).
  The snapshot starts at the last compact too (the tower chat: 35 KB instead of 930 KB
  compressed), with `earlier`, the messages left on the Mac; the row fetches them,
  `GET /api/chats/:id/earlier?before=<item>`, as much as fits a frame.
- **A chat compacts itself** (`backend/autocompact.go`, from `compactAt`, 200 thousand tokens; hgm-5ymbh7, Dec 24): a project's chat and HQ, on all four agents; for the tasks' own sessions `docs/token-usage.md`, What a task's session carries along.
  - When: an answer has ended (`turnOver` sets `compactDue`), and for 2 minutes nobody wrote, dictated or opened the chat; 15 minutes if something runs in the background (a dev
    server mustn't hold it up for good, and a build's end is worth waiting for); no card waits. So old long chats aren't touched after an update, only once somebody writes there.
  - From: that, but at most 70% of the model's window (`compactFrom`): the agents compact by themselves nearer to its end, in the middle of an answer.
  - Not when the limit is used up or the agent signed out. Not again and again: after one the chat has to grow by half of that over what was left (`meta.next_compact`, -1 until
    the next answer tells the size: what Claude reports after a compact is without its own 30k), after a failure by an eighth. Codex keeps the user's messages whole through a compact, so little may go there.
  - **What the user sends meanwhile is held by our server** (`heldBack`, `hold`, `sayHeld`) and goes to the agent after it, in order.
    A restart or a switch of the agent in the middle takes the held ones along (`underWay`); the compact itself isn't taken up. One that lasts over 10 minutes is ended.
  - **So that nothing is lost**: Claude's `/compact` goes with what to keep (`compactPrompt`); for all four the next message brings `compactNote` (`meta.after_compact`): the user's words, the last answer whole, since
    the next message is often a reply to its question, and the path of `conversation.md` with everything. What a project's chat promised, and reports nothing came of yet, are no part of the conversation at all (`ledger.go`; `docs/project-chat.md`, What the chat still has to do).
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
  - **Taken back** (`take_back.go`, hgm-x3bx4b). Claude: the control request `cancel_async_message {message_uuid}`, the `uuid` being one we give the message as we write it (a new one each time: Claude drops a second with the same); `cancelled: true` or
    `false` (tried with 2.1.354 and Haiku; a message is read after the step under way, so there's as long as that step takes). Its echo has the `uuid` too. OpenCode: `DELETE /api/session/:id/inbox/:inboxID`, which says 204 in any case; what became of it
    is the event, `session.inbox.cancelled` or `.delivered`. Codex: none for what `turn/start` put into a turn (`thread/queue/*` is another queue, which waits for the turn's end). Antigravity: none either, `session/cancel` stops all. While a conversation is compacted we hold the messages ourselves, and give them back with any agent.
  - Notes of ours that went along (tasks, choices) count as not told again (`toldSo`). If the agent lets go when nobody waits for that any more, the message stays as "failed", with Send again.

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
  - How the queue of tasks goes by them: `docs/task-queue.md`, "The queue and background work"; what takes longer than ten minutes, "Long commands" there.
  - `TestAutoBackground`, `TestAutoBehindChat`, `TestLastLine`, `TestHanging`; `BackgroundLive` drives the screens.
  `TestBackgroundTasks` replays a real stream (`testdata/background.jsonl`); `BackgroundStop`
  drives the panel (`TEST_RUNNER_TOWER_CHAT=<a chat with a task running>`).

## What's installed and signed in

`backend/agents.go`, for the app's screen of agents (`docs/settings.md`). Each program is asked itself, no model is called, nothing is taken of the limits,
no token is read, and the account's email and name aren't kept or sent. Asked at the start, every 6 hours (Antigravity every half hour; all every 15 s while an app looks at the list and none is ready, so a sign-in made in a terminal is seen), when the app
connects (not oftener than every 5 minutes) and when that screen opens. While tasks are being done, their agents' limits alone are asked oftener (`spareLoop`): every 5 minutes, from 70% every 2, from 85% every minute. Kept in `agents.json`, sent with the list as `agents`.
No answer leaves what was known.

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

News of the tasks (`docs/project-chat.md`, "The project's chat is its manager") wake the project's chat at least twice per task. What one adds to the conversation: 300-1100 tokens with a one-line report, up to 2-3 thousand with a long one
(cut at 4000 characters). On Haiku in a new chat $0.0005. In a long one it's the reading of the whole conversation that counts: in this project's own chat on Opus 5.6 (100-200 thousand tokens) a short answer took $0.03-0.15 at API prices while the
last one was less than an hour ago, and $0.4-2.3 after more, when nothing is cached any more (941 answers looked at). So one wake is about a dime, and about a dollar if the chat had slept. The user knows and wants all of them at once.

## Switching to another agent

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
  (`Item.GoesOn`), so there's no second state, and a restart loses nothing. Nothing done yet about the message: it's sent again and moves to the end; else "Go on." from "After the limit", with a note.
  A try that comes to nothing leaves nothing in the chat (`dropVain`), and no second notification within the hour.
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

## Who does a task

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

## Subagents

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
