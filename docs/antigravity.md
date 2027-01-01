# Antigravity

What's the same for all agents: `docs/engines.md`.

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
  "filter of Lunokod's" and made up its reason). agy's request gets a no, the step is kept with the task (`Todo.Permits`), and the agent is told whose review it was, that nobody has refused, and to do what doesn't depend on it.
  When it reports `blocked` (or stops twice without a report) the task waits as any blocked one, with no place taken and no agy running. `permitReport` puts the question together: the agent's words, that the review was
  Antigravity's own and gave no reason, the very command, what's in `Agreed`, Allow and Deny. It's in the task's language and an ordinary question with replies, so every version of the app shows it.
  - Allow is for that step, to the letter (`Permit.sameWhere`; the project's folder may be another copy by then), and for one run: when agy asks again, `agReviewOver` says `allow_once`. A changed command is asked about anew. A denied one is refused at once.
  - Only the user's own answer in the app counts: the buttons, or a bare "yes" as long as nothing was said since the question. Not the chat's `lunokod task answer`, another agent's, or `lunokod task go` out of a talk.
  - Three steps at most in one question. A question for a task done for another project goes to the user too, not to the task that asked.
  - In a talk with a task that isn't being done such a step is refused as before, and so is one whose review couldn't run five times.
  - The same for Claude, Codex and OpenCode since hgm-bhm8v2 (`permits_agents.go`): Claude by a hook of ours in tasks, `lunokod guard --ask` (PermissionDenied tells of auto mode's refusal; PreToolUse says "allow" for the step the user has allowed, and that goes before the classifier);
    Codex is told of the yes before the task goes on (`approveGuardianDeniedAction`), and its reviewer looks again; OpenCode's gate is ours and isn't asked again about it.
  - **Soft automatic check for all four agents** (`backend/gate.go`, `softGate`, hgm-8u4t5g): when Antigravity's, Codex's, or Claude's own review leaves a step to the user (or refuses it), Lunokod's soft gate judges it first using the user's request/task, `Agreed`,
    and the project's `CLAUDE.md`/`AGENTS.md` (in chats as well as tasks). Routine dev work (builds, `xcodebuild`, simulators, `devicectl` install/launch on the user's devices, `make install`, replacing the project's own `.app` in `/Applications`,
    and normal `git push` when requested or in `CLAUDE.md`) goes ahead automatically: `allow_once` on `agy acp` for Antigravity, `allow` on `can_use_tool` for Claude, `accept` or a single `thread/approveGuardianDeniedAction` + retry for Codex.
    Credentials, force pushes, unrelated deletes outside the project, and unrequested paid/public actions stay blocked and go to the user with the gate's reason (`Permit.Gate`). Who judges, and how little it takes: "The gate" below.
  - Tried on the stand-in, all the way in the simulator; with the real agy not yet (its five hours were used up).
- Since the sandbox lets nothing through to our server, `lunokod task …` goes by mail, as a file (`agMailDir`, `LUNOKOD_MAIL`, `serveMail`).
- **The hook against searches of `~`** (`lunokod guard`, hgm-srqprw): agy's documented `hooks.json`, `PreToolUse`, matcher `run_command` (the model has no search tool of its own). It runs before every
  command, sandboxed or not. No output means no objection: agy's review still looks at the command (an `rm -rf` came as a card with the hook as without).
  - The file is in a settings folder of ours, `<state>/antigravity`, given with `--gemini-dir` (`agHome`, at each start): links to all that's in `~/.gemini`, so the sessions, login and settings are the
    user's own, and `config/hooks.json` with their hooks and ours. Nothing is written to `~/.gemini`. If it can't be made, agy starts without it, with a line in the log.
  - **Not in a folder of the session** (`additionalDirectories` with `.agents/hooks.json`): it works, but the sandbox lets commands write there, and agy reads hooks anew at every turn, so a command could
    put in its own, which runs outside the sandbox (tried: it did). The settings folder is closed to them: no read, write, rename or chflags.
  - **agy has that hole itself**: a sandboxed command can make `.agents/hooks.json` in the project, and from the next message it runs outside the sandbox, with no review.
    Tried again on 1.6.7 (hgm-ctg3pz, Dec 31): `.agent`, `_agents`, `_agent` too, plugins in them, and MCP servers of `mcp_config.json`, which start by themselves. Within the same turn nothing of it ran. No setting against it was found.
    **So we put it aside** (`antigravity_held.go`): before each message and each start, what's there of `hooks.json`, `plugins`, `plugins.json`, `mcp_config.json`, `mcp.json` and isn't in the last commit to the letter goes to `.agents-held/<time>/` in the project,
    the chat says so and the agent is told. If it can't be moved, the message isn't sent.
    A commit counts since `.git` is closed in the sandbox, so it went past the review; skills and rules are only words and stay.
    In a folder without git nothing counts, also if git comes later (`antigravity-nogit.json`): there a command in the sandbox made the repository itself and committed (tried).
    Not closed: a committed hook that runs a script of the project's, which the agent may have changed; a command left running after its turn that writes just between our look and Antigravity's.
- **"Changes no files"**: the program itself runs in `sandbox-exec` with the project closed for writing (`guarded`), as OpenCode's.
  Its own sandbox can't start inside that (`sandbox_apply: Operation not permitted`, code 71), so such a task is told to set BypassSandbox on every command (`agReadOnlyPrompt`):
  its review still looks at each, and ours holds the project.
- **A browser and `launchctl`** go with BypassSandbox, really outside; it's told so since hgm-7xarav. Its review let the browser through and left `launchctl bootstrap` to the user, though the task asked for it: a card in a chat, in a task the same question on its page (`permits.go`).
  Google's policy, not ours.
- Questions: `elicitation/create`, with the client's `elicitation: {form: {}}` → the AskUserQuestion card.
- A prompt during a turn steers it: the first prompt's call returns at once (`end_turn`, no usage), the last one's return is the turn's end. `session/cancel` ends its commands too.
- A turn stays open until its background commands end, and it's woken itself: nothing for us to do.
- **"No capacity available for model" (503)** is frequent. It waits and tries again itself, without a word in the protocol, only in its log: so we
  give it a log of its own (`--log-file`) and read it (`agWatch`): the chat says that Google's servers are full.
- Compact works, its summary isn't given: the card says so, and a handoff takes the messages from before it too. Pictures work. No prices.
- Links come as `[a.go](file:///path#L1-L2)`: `agShown` makes them ordinary, one not yet whole is held back.
- Tasks: "Who does it" (each model once, its levels apart), `lunokod task add --antigravity` (the first model of the list; another with `--model`), `--after`; a chat on it adds its own, on its model (`agTasksPrompt`).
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
  - Two at once: each in its copy, `lunokod task merge` and `land` by mail from the sandbox; the second resolved a real conflict and kept both changes. A remote with a relative path isn't
    found from a copy; one of them worked around it with `-c url.….insteadOf`, for a folder of the same project.
  - Neon is the first in agy's list, so `--antigravity` takes it. The Orchestrators, Opus and Helium on this plan weren't tried through Lunokod.
  - agy shows commands' output with CRLF: Sonnet took the project's files for CRLF ones and looked again when its edit didn't match.
  - Carbon keeps a list of steps (`update_steps`), shown as TodoWrite.
- Without the model: `tools/agy-mock.py`, first in PATH as `agy`; what it can be told to do is in its header. `go test -race -run Antigravity .` (4 s) runs on it:
  `TestAntigravity` (cards, a question, Stop, a second message, compact, errors, a lost session, a switch), `TestAntigravityTasks`, `TestAntigravityPermit`, `TestAntigravityReviewFull`, `TestAntigravityNewPlan`. `AntigravityChat` (UI) on a scratch server with
  it: `testNewChat`, `testSwitch`, `testTask`, `LUNOKOD_RU=1`; a file `paid` beside the stand-in makes the plan a paid one. With the model: `TestPlay`, `"model": "antigravity"`.
