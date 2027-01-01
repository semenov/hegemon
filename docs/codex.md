# Codex: chats, tasks, trying it without a login

What's the same for all agents: `docs/engines.md`.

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
- **The hook against searches of `~`** (`lunokod guard`, `docs/mac-permissions.md`) runs there too, given on the command line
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
- `lunokod secret` works in the sandbox (its folder is writable), the commands that ask the server too, over the socket now that the
  network is open; where it's closed the question goes by mail, as a file into `state/mail` (`LUNOKOD_MAIL`, `askLocal`, `serveMail`).
- Limits: `account/rateLimits/read` after each turn, `codex-limits.json`, sent with the list (`codex`): the ring in a Codex chat, its panel,
  and its card on the agents' screen. No money: Codex names no price.
- Signed out: `codex login status` says "Logged in" even when the token can't be refreshed (Dec 24). A 401 becomes "Codex is
  signed out: run `codex login`…", and the server is started anew for the next message, since it keeps the login it began with.
- **Work becomes tasks in Codex chats too** (the user, Dec 24: "Yes, do it as with Claude"; hgm-nydhu2): the same `tasksPart()`, so it files
  tasks and answers questions itself. Below, "Tasks from a chat on Codex".
- **Its question tool** (`request_user_input` → the AskUserQuestion card) is in Codex's plan mode only, unless `features.default_mode_request_user_input` is on (`cxThread`, for chats; a task asks by its report).
  Codex calls the feature "under development" (0.180.0): if the cards stop coming after an update, look there first (`LUNOKOD_PARITY=codex LUNOKOD_PARITY_ONLY=question`).
- **What a chat's place is** (`placePrompt`: work for another project and `lunokod handoff`, what HQ is for) Codex, OpenCode and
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

## Tasks on Codex

The user asked for them on Dec 24. Who does a task when nobody is named is in "Who does a task" in `docs/engines.md`; here a task's `model` is `cx:<id>`.

- **Choosing**: "Who does it" on the task's page until it starts (`PATCH todos {id, model, effort}`), or by a word in the project's chat: its agent
  adds with `lunokod task add --codex` (`--claude`; the first model of Codex's list). `--after` takes the engine of the one it continues.
  A task begun on one engine goes to the other with its conversation, as a chat does. Cards say "Codex".
- **The network is open** (the user, Dec 24: "of course it's needed"), as Claude's have it. So a direct
  call to a service isn't reviewed by anyone: what holds it is the rules of every task (nothing paid, irreversible or public that it
  doesn't ask for), as with Claude.
- **What the sandbox doesn't allow, Codex's `auto_review` decides**: a second model of OpenAI's looks at the step. `.git` stays closed for writing
  (hooks in it would run outside), so each commit and push goes through it, 2-4 s; browsers, services and tools with a sandbox of their own (xcodebuild), too, by `lunokod outside` (below).
  It isn't counted in the limits. A refusal is a card in the task's session with its reason; after three in a row Codex ends the turn, which
  is an error for us. Its rules are the standard ones and ours after them ("What the agents' own reviewers are told", `docs/step-checks.md`). The caches of the build tools are writable (`cxCaches`).
- **An approved command doesn't leave the sandbox by itself: `lunokod outside -- <command>`** (hgm-7xarav, Dec 26; `backend/outside.go`). Astra on another project couldn't open a page nor start a service, never asked, and put containers in place of both.
  Asking wouldn't have helped: where a profile closes any file for reading, Codex keeps an approved command in the sandbox and only lets it write everywhere (0.180.0, `core/src/tools/sandboxing.rs`, `sandbox_override_for_first_attempt`; no setting changes it).
  Ours closes the computer's keys since Dec 25. So git worked once approved, and nothing did that needs macOS's own services: browsers (`bootstrap_check_in … Permission denied (1100)`, `Abort trap: 6`), `launchctl` (`Bootstrap failed: 5`), `sandbox_apply` in another's sandbox.
  A profile has no words for such services.
  - The server starts the command, with the asker's input, output, folder and environment. **How it knows of the approval**: `<state>/outside` is closed for writing in the sandbox (`"read"` in the profile) and open to an approved command, which has to make a file there that the server names.
    Unapproved it says what to do. Never put that folder among the writable ones.
  - A process of its own (`lunokod beyond`) runs it: it outlives a restart of the server, and ends with the one who asked, as Stop does. In `lunokod task run`: `lunokod task run … -- lunokod outside -- <command>`, approval for the whole.
  - A command run so is really outside, and can read the keys too: the reviewer's yes is what stands there, as it was meant from the start (`docs/devices.md`).
  - What Codex is told: `cxOutside`, chats from before by a note (`accessRev` 27). `TestCodexOutside` (`LUNOKOD_CODEX=1`) says so if an update of Codex lets approved commands out by itself: then all this may go. `TestOutside`; live `LUNOKOD_PARITY_ONLY=browser`.
- **The in-app browser isn't offered** (`cxNoBrowser`): the skill `browser:control-in-app-browser` needs OpenAI's desktop app, here its list of browsers is empty, and it demands to be tried first. Turned off for our server only, not in `~/.codex/config.toml`.
  As one table, `plugins={"browser@openai-bundled"={enabled=false}}`:
  with the name in a dotted key the quotes become a part of it, and nothing is turned off. The skill for Chrome stays: with OpenAI's extension it might work (not tried).
- **"Changes no files"** can't ask, so nothing gets outside there, but a screenshot works: Chromium's headless shell all in one process, `--no-sandbox --single-process`, needs none of what's closed (`cxReadBrowser`). One page per launch: closing it ends the browser. Chrome itself doesn't start so.
- **"Changes no files"** is a permission profile of ours, `lunokod-read`: reads all, writes only tmp, caches, secrets and mail; asks for nothing.
  Everything else works under `lunokod-work` since Dec 25 (`cxAccess`), `:workspace` with the same additions: "workspace-write" can't close a file for reading, and the computer's keys had to be (`docs/devices.md`, What agents can't get). To try a profile without a model:
  `codex sandbox -P <name> -- <command>` with `[permissions.<name>]` in a scratch `CODEX_HOME`. The profile is named by the config's `default_permissions`: named by `thread/start`'s `permissions`,
  Codex 0.180.0 failed its first requests, the reviewer's too ("failed to load workspace requirements"); several threads at once lost whole turns.
- **Limits are each engine's own** (`limitOf`; tasks stop a little before the end, `taskLimit`, docs/task-queue.md "Paused before the limit"): one used up holds only its tasks, and one that waits for it gives its place to the other's (`givesWay`),
  with its uncommitted work left in the folder. Signed out, a Codex task fails at once with what to run, and the queue goes on.
- The queue runs in a project whose chat is on Codex.
- After an error the first try again comes in 30 s, not 5 minutes. "failed to load workspace requirements" stayed with the loaded thread
  (twice in one, while others in the same server went on), and was gone once it was loaded anew: so it's let go of before the next try.
- Checked with the real model (GPT-5.6 Luna): steps and a report; a question, the answer, on in the same session; no files changed; commit and push to a
  git server; pip and npm; two at once in copies with merge, land and push; the server stopped midway; Stop. GitHub with the Mac's login
  from the same sandbox: `git push --dry-run`.
- Worse than with Claude: the review's seconds, and it may refuse; no descriptions on commands, so steps read as shell.
- `LUNOKOD_CODEX=1 go test -race -run TestCodexTask` with the stand-in (it answers as the reviewer: no to what has DENY, until the user approves it, and always with NEVER; a `<lunokod-note>` in the middle of its steps, as after a step left to the user, doesn't stop them);
  without Codex `TestCodexLimitQueue`,
  `TestCodexGivesWay`, `TestCodexTaskSignedOut`, `TestTaskChangesEngine`, `TestMail`. `TaskEngine` (UI) picks it on a page (`stage-tasks.py`, `LUNOKOD_RU=1`).
  `LUNOKOD_SEND_CALL='POST /api/chats/<id>/answertodo {…}'` with `TestSend` makes any request.

## Tasks from a chat on Codex

- **Who does them**: Codex, on the chat's own model, what its tasks find on the way too; `--claude` for Claude, `--after` as the one
  it continues. It goes by the engine the chat is on now; each switch starts a session with that engine's rules (`cxTasksPrompt` or `codexTasksPrompt`).
- How the tasks stand (`tasksNote`) goes with its messages as with Claude's; before, it didn't.
- Threads from before get the rules once with the next message (`cxTasksRev`). **After a compact all notes are said again**: Codex keeps a thread's
  instructions, but a note may not be in the summary. `meta.ThreadRev` and `ThreadTold` are what the thread began with; `PromptRev` and `Told` go back to them.
- Checked with the real model (GPT-5.6 Luna): work and a question in one message, a question about a finished task, a task for Claude, one not to be
  started yet. At first it put the question into the task too, hence the sentence on that in `cxTasksPrompt`.
- `TestCodexChatTasks` (no Codex needed); `TestCodex` checks what goes with which message.

## Codex, trying it

The real app-server with a stand-in model, no login and nothing spent:

```sh
python3 -u tools/codex-mock.py 8797 $S/req.jsonl &      # what it can be told to do is in its header
export CODEX_HOME=$S/codex                              # an empty folder: never the user's ~/.codex
export LUNOKOD_CODEX_ARGS='["-c","model_provider=\"mock\"","-c","model_providers.mock={name=\"mock\",base_url=\"http://127.0.0.1:8797/v1\",wire_api=\"responses\"}"]'
# then the scratch server (docs/testing.md), and as a message, with LUNOKOD_SEND_MODEL=codex:
#   Look <<<[{"cmd":"ls"},{"cmd":"git commit -am x","ask":"why"},{"say":"Done"}]>>>
```

`LUNOKOD_CODEX=1 go test -race -run 'TestCodex$'` goes through commands, cards, Stop, background, compact, rename and switching
(7 s). `CodexChat` (UI) has `testNewChat`, `testAsk`, `testSwitch`, `testRussian`; write `$S/state/codex-limits.json` before the
start to see limits.
