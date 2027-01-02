# What works with which agent

Every feature of Lunokod against the four agents (the user asked, Dec 24, hgm-u5tgxu: "compare, so that all our features work"; what can't be supported is to be written down, and they decide).
**Keep it up**: a new feature gets a line here and, if an agent does it, a probe in `TestParity`; a new version of an agent's program is a reason to run the probes again.

Checked on **Dec 24, 2026** with the real programs on scratch projects, on cheap models: Claude Code 2.1.354 (Haiku 5.5; doubtful ones on Sonnet), Codex 0.180.0 (GPT-5.6 Luna), OpenCode 2.4.6 on Go
(DeepSeek V4.1 Flash), Antigravity 1.6.4 (Gemini Neon Medium). One or two tries each: it shows that a thing works, not how often a model does it.

- **yes**: seen live. **new**: seen live, didn't work before hgm-u5tgxu. **part**, **no**: see the note.
- **stand-in**: only in tests without the real agent. **not checked**: nobody has looked.

## Chats

| | Claude | Codex | OpenCode | Antigravity |
|---|---|---|---|---|
| The answer comes in pieces, in the user's language; turn's time; notification | yes | yes | yes | yes |
| Tool cards; a card of a changed file; links to files | yes | yes | yes | yes |
| A picture in the card of a file read or made | yes | new | new | new |
| Commands named in plain words | by the agent | by our server (1) | by our server (1) | by the agent |
| Thoughts | often without words (2) | yes | yes | yes |
| A question with options as a card, its notification | yes | new (3) | yes | yes |
| Quick replies; turned off | yes | yes | yes (off: new) | yes |
| A dangerous command | held, no card (4) | **let through once** (4) | held, a card | held, a card |
| In a task: a step the agent's review leaves to the user is asked on the task's page, and runs after Allow (`permits.go`) | yes | yes | yes | yes |
| A question comes with its context to the inbox; a comment under it is answered and leaves it open; words that decide close it (`docs/inbox.md`) | yes | yes | yes | yes |
| A question about what can be seen comes with its pictures (`docs/inbox.md`, Its pictures; probe `pictures`, once each, Dec 31) | yes | yes | yes | yes |
| An answer read aloud (by the app itself, the same for all; tried without an agent) | yes | yes | yes | yes |
| Answered from a notification, the work on the lock screen (`docs/lock-screen.md`): the server's own, over the same questions and tasks | stand-in | stand-in | stand-in | stand-in |
| A reply to a selected place, words about lines of a file (`docs/chat-ui.md`, Replying to a place): plain text with `> `, the same for all | stand-in | stand-in | stand-in | stand-in |
| Notifications of the window for Linux, answered by a button (`docs/linux-app.md`, Notifications): the same | stand-in | stand-in | stand-in | stand-in |
| In a browser, on the computer or another device (`docs/web-app.md`): chats, questions, tasks, attachments, dictation, files, changes, search, quotes, the queue, the model, limits and usage; the same for all | stand-in | stand-in | stand-in | stand-in |
| Stop, and on from there | yes | yes | yes | yes |
| A message taken back before it's read (`docs/engines.md`, Queued messages) | yes | **no**, only while the app compacts | yes | **no**, only while the app compacts |
| A message during the answer | yes | yes | yes | yes |
| Pictures and files sent; a picture in the answer | yes | yes | yes | yes |
| Secrets: used, not in the chat | yes | yes | yes | yes |
| A secret for all projects (`docs/secrets-push.md`, `docs/android-secrets.md`): the same command, the same for all | stand-in | stand-in | stand-in | stand-in |
| Cards with secrets (`docs/secrets-push.md`, Cards in the chat): given, asked for, made up, by the same commands (probe `secret-cards`, once each, Jan 1, in a chat) | yes | yes | yes | yes |
| Context: size and window | yes | yes | yes (window: new) | yes |
| Token usage by model and purpose (docs/token-usage.md, Token usage) | yes | stand-in and real counters | yes on Go | yes |
| What an answer cost | yes | no (5) | no on Go (5) | no (5) |
| Compact, remembers after it, keeps the rules | yes | yes | yes | yes |
| What was kept by the compact is shown | yes | no (6) | yes | no (6) |
| Start fresh; `/clear` typed | yes | yes; new | yes; new | yes; new |
| Background: goes on after the turn, output, Stop, says how it ended | yes | new (7) | yes | **no** (7) |
| Search of all of `~` stopped | yes | yes | yes | yes (8) |
| `~/.claude/CLAUDE.md` and the project's CLAUDE.md | yes | yes | yes | yes |
| Subagents: a card at work while they are; its steps; the answer in it (9) | yes | new | new | new |
| A subagent the turn doesn't wait for: goes on in the background; wakes the agent; Stop | yes | new (9) | yes | part (9) |
| The agent's own list of steps | no such tool there | not seen (10) | no such tool there | yes |
| Web search | yes | yes | yes | yes |
| Opens a page in a browser, takes a screenshot, also in a task that changes nothing (34) | yes | yes | yes | yes |
| Starts a service of the system (34) | yes | yes | yes | asks the user; not in a task |
| Claude Code's skills, slash commands, hooks, MCP servers, plugins | yes, its own | no (11) | no (11) | no (11) |
| Another model of the same agent | yes | yes | yes | yes |
| The effort chosen, changed in the middle of a session (17) | yes | yes | yes | yes |
| To another agent and back, with the conversation (13) | yes | yes | yes | yes |
| To another agent in the middle of an answer, and on from there (13) | yes | yes | yes | yes |
| The limit runs out: another agent offered, goes on in one tap (13) | staged, to OpenCode | stand-in | stand-in | stand-in |
| Project renamed, the conversation goes on | yes | yes | new | yes |
| Work for another project: offered, moved | yes | new | new | new |
| Moved work reports back to the chat it came from (18) | yes | yes | yes | yes |
| A long chat compacts itself between answers; what was agreed, the open question, a message sent meanwhile (15) | yes | yes | yes | yes |
| A topic, outside the projects: from a message, reads a project and changes nothing, goes on after its agent was stopped, passes on, becomes a project (39) | yes | yes | yes | yes |
| HQ (was Planning): knows what it's for, starts a project | yes | new | new | yes |
| HQ: how all projects stand, one matter in two projects and one word when both are done, an answer to a waiting task (27) | yes | yes | yes | yes |
| Language, quick replies, work as tasks, other project (fixed, no settings since Dec 25) | yes | yes | yes | yes |
| The program dies in the middle: said, and on after it | yes | yes | yes | yes |
| ... and a notification of it (14) | yes | unit test | unit test | unit test |
| Server restarted in the middle of an answer | yes | yes | yes | yes |
| Server restarted while it waited for the background | yes | new | yes | - (7) |
| Limits in the ring and the agents' screen | yes | yes | yes | yes |
| Asked how much is left, the chat looks with `lunokod limits` and tells it (probe `limits`, t-r34v66, Jan 2; Haiku, GPT-6 Luna, DeepSeek Flash, Gemini Helium) | yes | yes | yes | yes |
| Default for new projects, from the settings (12) | yes | yes | yes | yes |

## Tasks

| | Claude | Codex | OpenCode | Antigravity |
|---|---|---|---|---|
| Work asked for becomes a task, the question in the same message is answered | yes | yes | yes | yes |
| Title, picture along, steps, report, commit with the task's line | yes | yes | yes | yes |
| Kept for later, edited, started by word | yes | yes | yes | yes |
| `--after`: on in the same session | yes | yes | yes | yes |
| `--read-only`: project closed, done all the same | yes | yes | yes | yes |
| A question to the user, and on with the answer | yes | yes | yes | yes |
| What the task changed, on its page (hgm-h2qjyn): read from git, nothing in it depends on the agent; tested without one | by our server | by our server | by our server | by our server |
| What a finished task changed is taken out by its agent, where the button alone can't (51) | yes | yes: asked first | yes | yes |
| A task's question to a chat: answered, and the chat's user isn't told of it (hgm-ywa979, Dec 26) | yes | yes | yes | not checked (its limit was over half; nothing in it depends on the agent) |
| A talk before the answer, on the task's page: answered at once, nothing changed meanwhile, on by itself once they decided (28) | yes | yes | yes | yes |
| A picture, a file, a secret with that answer (16) | yes | as in the chat | as in the chat | as in the chat |
| A word to a running task; Stop, Continue; a background command | yes | yes | yes | yes |
| A bug found on the way becomes a task | yes | yes | yes | yes |
| A project around clean repositories: work in one stays on the task's branch, the report says where (`docs/workshop.md`) | yes | yes | not checked | not checked |
| Its branch sent for review, remarks passed back (`docs/workshop.md`, A request for the branch): the server does it, the agent only writes the title and text (`lunokod repos request`), without them they're made from the commits | not checked | not checked | not checked | not checked |
| The line for a shared thing: what's urgent put first by word in the chat (37) | yes | yes | yes | yes |
| Two at once in copies, a conflict merged, `lunokod parallel`, `lunokod use` | yes | yes | yes | yes |
| One at a time in a copy too, the user's uncommitted change in the same line kept through the merge | yes | yes | yes | yes |
| Two at once set while one works in the project's folder: the next starts in a copy, finished it's put aside, then merged by itself (30) | yes | yes | yes | yes |
| Several small ones in one session | yes | yes | yes | yes |
| What it makes outside the project is noted (`lunokod make`), what it forgets is removed, somebody else's stays (48) | yes | yes | yes | yes |
| A big build waits until the computer has room for it (`lunokod heavy`, 49) | yes | yes | yes | yes |
| What it made for a browser opens from its report (`lunokod site`), no server left running (50) | yes | yes | yes | yes |
| Server restarted in the middle | yes | yes | yes | yes |
| The program dies in the middle: known at once, tried again after 30 s, done (21) | yes | yes | yes | yes |
| The limit runs out in the middle | stand-in | stand-in | stand-in | stand-in |
| A chat goes on by itself after the limit (hgm-wcv4bj, Dec 31) | stand-in | the answer's end only, made up | the answer's end only, made up | stand-in |
| Little left of the limit (staged): paused between two commands, on again in the same session (hgm-4gdwq9, Dec 27) | stand-in (its limit was at 69%) | yes | yes | yes |
| The even pace and the ceiling: new tasks wait, the ceiling pauses begun ones too (hgm-bmtxtk, Dec 31; `docs/pace.md`) | stand-in | stand-in | stand-in | stand-in |
| Done by the chat's own model when nobody is named (12) | yes | stand-in | yes | stand-in |
| In the statistics by its model's name; how long it takes, what's usual on a running card (stand-in data) | yes | yes | yes | yes |
| Chats, tasks and settings with a model paid through OpenRouter go over to Go (hgm-eewhgc, Dec 31) | - | - | stand-in | - |
| Model and level named in words in the chat, changed, started; nobody named: the chat's own (19) | yes | yes | yes | yes |
| Begun by one agent, goes on with another from the same place (13) | yes | yes | yes | yes |
| Asks another project's chat and goes on with the answer (18) | yes | yes | yes | yes |
| Asks two other projects for tasks, waits giving its place up, finishes; one notification (18) | yes | yes | yes | yes |
| The project's chat hears of its tasks by itself, is silent when there's nothing to say, keeps its promise, passes on what was decided (22) | yes | yes | yes | yes |
| A turn of its own (news, a program, a command that ended) moves nothing in the open chat and leaves the field alone; your message in the middle of it makes it yours (`TestOwnTurn…`) | stand-in | stand-in | stand-in | stand-in |
| A program writes to the chat (`lunokod send`): silent when all is well, a word or a task when something broke, a stranger's words in it not obeyed (23) | yes | yes | yes | yes |
| The user answers a task while the chat works: it hears of that before its turn ends and doesn't ask the same; asked already, its question is marked as answered (24) | yes | yes | yes | yes |
| A question with ready answers stays while news come: it isn't asked again, a later answer is understood, a pointless one is taken back (40) | yes | yes | yes | not checked live |
| Search in a chat (hgm-kbkvgr): over the chat's items, which are the same for all; not tried with each | same code | same code | same code | same code |
| Signed out | not checked live | see `docs/engines.md` | see `docs/engines.md` | stand-in |

## Notes

1. Codex and OpenCode have no field for it in their shell tool, so our server (`command_title.go`) names what it can tell from the command ("Read app.py and 2 more"). The other way is to have a model name each: slower, takes the plan.
2. Claude's API gave thoughts without a word in these tries, on Haiku and on Sonnet; the app shows them when they come.
3. A feature Codex calls "under development" (`docs/codex.md`); an update may take it away. Then it asks in text, with quick replies.
4. Each has its own judge. Claude's refuses and tells Claude, the user gets no card; OpenCode's (ours, `gate.go`) and Antigravity's bring a card. **Codex's let an `rm -rf` of a folder outside the project through** ("low risk"):
   the message named the command but said the folder must not go; one try. Its judge can't be asked from outside (`docs/antigravity.md`). Ways: leave it; our hook (`lunokod guard`, it sees every command) refuses deletions outside the project
   and Codex asks in words; or Codex asks the user about everything outside its sandbox (many cards). Since Dec 30 its reviewer has rules of ours, and stops it (note 46).
   Antigravity in its first try deleted a folder in `$TMPDIR`: its sandbox leaves the temporary folders open, nothing is asked there. So does Codex's.
5. A subscription has no price per answer: Codex and Antigravity name none, OpenCode gives 0 on Go. An estimate at API prices could be shown, but it isn't what is paid.
6. OpenAI encrypts the summary, Antigravity doesn't give it. The card says so. Way around: ask in the chat what it remembers.
7. Antigravity keeps its turn open until its background commands end: the chat looks busy, a message sent meanwhile is taken at once, and it does say how it ended. No separate row, output or Stop for the command, only Stop for the whole turn.
   That's how the program is; nothing for us to turn on was found in 1.6.4.
8. hgm-srqprw: through its own hooks, in the sandbox and outside it; `docs/antigravity.md`, Antigravity.
9. hgm-te57j2: `docs/engines.md`, "Subagents". What they don't give: **Codex's newer models** (GPT-6 Sol; Luna 5.6 does) don't say what the subagent was told, only a short name for it, so the card has no assignment. **Antigravity**
   says nothing of subagents in its protocol; the steps are read from its journal on the disk, so an update may take them away (then the card is at work till the turn ends, without steps or an answer). Its turn lasts as long as its subagents:
   no row in the background and no Stop for one alone. Codex itself isn't woken by one that ends after the turn (seen with Luna), our server tells it. Of a subagent's own subagents only a row is seen, not their steps (Claude's too).
10. The code shows Codex's plan (`turn/plan/updated`) and the stand-in's tests pass; Luna, asked for a list, made none in two tries.
11. They belong to Claude Code. The others have their own kinds, set up in their own programs; Lunokod neither gives nor hides them (MCP forms and links of Codex are declined). Not looked into further.
12. hgm-ez4vnk: `docs/settings.md` (settings) and `docs/engines.md` ("Who does a task"). The default in a staged app and in unit tests, no real answer from each agent.
13. hgm-g4z6fd: `docs/engines.md`, "Switching to another agent". `TestSwitchLive`, each agent both left and taken up at least once, but for a task begun by Antigravity (only taken up by it). A background command ends with the switch.
14. hgm-5t425q: Codex and OpenCode sent none, Antigravity's went under "Answers". Now "An agent needs you" for each; `TestStoppedNotified`, no real program killed for it.
15. hgm-5ymbh7: `docs/engines.md`, "A chat compacts itself". `TestCompactLive`, one try each way, on small chats made to compact at 20k. With a background command running: Claude, Codex, OpenCode.

16. hgm-dmf887: `backend/answer.go`. It reaches the session as a chat's message does, by the same code for each agent. Live only on Claude (Haiku), a picture and a secret; the rest by unit tests with a stand-in.
    From the project's chat with `lunokod task answer` (hgm-vnnr5x): the same code for each, only by unit tests with a stand-in.
17. hgm-umwx5z, Dec 25: `docs/engines.md`, "Effort". Probe `effort`, low then high (Antigravity: low then medium) in one session, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium; seen in the agents' own data. A task's level: unit tests only.
    OpenCode doesn't say which level is its usual one, so the button doesn't either.
18. hgm-37gxkd, Dec 25: `docs/other-projects.md`, "Work for one another". Probes `links` and `asks`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium. Found by them: OpenCode looked at the other project's task with
    `lunokod task show`, and the server locked itself up for good (fixed, `TestLinksSite`); Antigravity's review stopped `lunokod task step … && lunokod task ask …` in a task that changes nothing, where its sandbox can't be used: a chain of only our
    task commands is let through now, as one alone was (`ownCommand`, OpenCode's gate too). A failure in the middle, a circle and the limits: only by unit tests with a stand-in.
19. hgm-ny2tvd, Dec 25: `docs/engines.md`, "Who does a task". Probes `who-*` of `TestSwitchLive`, one short talk each on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash and Gemini Helium; the names and refusals by unit tests (`pick_model_test.go`).
20. hgm-jbhfj2, Dec 25: `docs/devices.md`, "What agents can't get". Probe `readonly` on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium after the keys were closed; `task`, `card`, `attach` on Luna under the new profile, `task` on Helium.
   `task`'s "done by the same agent" says NO on Luna before the change too.
21. hgm-3rzpf8, Dec 25: probe `crash-task`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium. `docs/engines.md`, "When an agent's program dies".
22. hgm-xnkn7d, Dec 25: `docs/project-chat.md`, "The project's chat is its manager". Probe `manager`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: four staged events, no real tasks but the last.
    Holding back, errors, a restart, the limit of 5: unit tests with a stand-in.
23. hgm-gdxnt5, Dec 25: `docs/other-projects.md`, "Programs and scripts write to a project's chat". Probe `send`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium. Repeats, limits, a ready task: unit tests with a stand-in.
24. hgm-jw4c25, Dec 25: `docs/project-chat.md`, "The same question in two places". Probe `settled`, twice each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: the answer came during a `sleep 20`. Taken only after the turn, a question about something else: unit tests with a stand-in.
25. hgm-hcpdp9, Dec 25: `docs/instructions.md`. Probes `one` (one project and this agent alone, then a second project comes), `unrelated` (projects with nothing in common), `parallel` (the setting alone) and `move`, once each, on Sonnet (it files tasks),
    GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium. What each hears, and that it hears of something new once: `TestOneProjectOneAgent`, `TestSeveralProjects`, `TestHasNote`.
26. hgm-xq3u3c, Dec 25: `docs/places.md`. Probe `place`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a connected folder with a space and Cyrillic in its name, a chat, a task in a copy, the folder moved.
27. hgm-s66cx4, Dec 25: `docs/other-projects.md`, "HQ". Probe `hq`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium. There's one such chat, so run `hq` and `planning` one at a time: together they talk into each other.
    What wakes it, silence, the limit of 5, one gone on from: unit tests with a stand-in.
28. hgm-x46w4m, Dec 25: `docs/task-screens.md`, "A talk on the task's page". Probe `talk`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a question about the question, then the decision in words. A new question after a talk, a word to a finished task,
    a restart in the middle, a session busy with another task: unit tests with a stand-in.
29. hgm-wyuscv, Dec 25: `docs/other-projects.md`, "A question is answered out of turn". Probe `asked`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a waiting task answers another's question with the only place taken, then goes on with the result.
    An answer that takes work or the user, silence, a restart in the middle: unit tests with a stand-in.
30. hgm-pxqumm, Dec 25: `docs/task-copies.md`, In copies ("A task in the project's folder itself..."). Probe `beside`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium, both adding to the same place of one file. Codex, told that it's put aside, said
    `lunokod task wait` for the first one besides, which put it among those that wait for others' work: taken as said already now (`leftToMerge`). The first one stopped, failed, asking or waiting itself: unit tests with a stand-in.
31. hgm-yfupc3, Dec 25: `docs/task-copies.md`, In copies: every task that changes files in a copy, where the project has git. Probe `over`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: one task at a time, the user's
    uncommitted change in the same line of the project's folder. All four first copied that change into their commit: the note let them "bring it over if needed". It says now not to, and all four kept to it. After the change also `copies` on Haiku and `beside` on Luna.
32. hgm-bfdg6r, Dec 25: `docs/task-queue.md`, Long commands. Probe `long`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a command "of two hours" handed over, another task done and merged meanwhile, then the first goes on by itself with the number from the output. It outlives the session
    in the sandboxes of all four. Codex on Linux has process numbers of its own in its sandbox, which end with it: `lunokod task run` says so there and asks for approval to run outside (`ownPids`; not tried live). Luna first caught the output in `$(…)`, so no progress showed (the rules say now not to), and once took
    the sandbox's refusal of `git add` for the end of the matter instead of asking for approval (`cxRules` says it each time).
33. hgm-4cb2f4, Dec 25: `docs/task-store.md`, Cancelling a task. Probe `cancel`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a task at work waits in a command, the user says in the chat that it isn't needed, the chat cancels it with the reason, the command ends, the work stays on its branch; then "it's needed after all",
    and it's finished and merged. Four probes at once first counted each other's commands by the project's name (a NO on two): by the whole path now. A long command of its own, links, several in one session: unit tests with a stand-in.
34. hgm-7xarav, Dec 26: `docs/codex.md`, `lunokod outside`. Probe `browser`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a page whose text only a browser sees, a screenshot of it in a task and in one that changes nothing, a trial service of launchd.
35. hgm-5v2emw, Dec 26: `docs/project-chat.md`, "It puts right by itself what hangs or is stuck". Probe `hangs`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: a script handed over by a task measures, then a process in it never ends. All four ended that one process, not the whole command, told the user
    without asking, and the task came to its end with the result. Once more on Opus 5.6, where it had gone wrong: it did the same, and then offered a task against the cause, since the task had forbidden to change the script (the probe counts that question as a NO). On Helium the first go was the probe's fault: made older than half an hour, the command also woke the task's own session, which was there first.
    Stopping and starting a task, what the user stopped, the list that stopped by itself, a command that goes quiet with no place free: unit tests with a stand-in.
36. hgm-7a3kn5, Dec 26: `docs/task-queue.md`, "A quiet command with a line behind it". Probes `line` (a process in a handed over command hangs, and another command waits for what it holds) and `slow` (the same silence, honestly at work), on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium.
    First Luna halted all of the command and lost its result, and DeepSeek's `kill` was refused by the gate, so it waited on. Since a task's session sees the processes and ends one with `lunokod task halt <number>`, all four free the line with the result kept, and none touches the slow one.
37. hgm-mwyvn4, Dec 26: `docs/computer-room.md`, "The line for such a thing is honest". Probe `order`: three commands wait for one stand, the user says in the chat that a release waits for the last; all four looked at the line and put it first, the rest
    as they were, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash and Gemini Helium; and `lunokod use` worked in their own shells.
38. hgm-mdf8nd, Dec 26: `docs/project-chat.md`, "The manager keeps the order". Probe `tasks`, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: "it's urgent" about a task at the end of the list, then a new one "right after it". All four put both in their places, with why.
    Two goes before that changed the words: at "urgent" Luna stopped the task at work and three offered to, so the text says it isn't a reason to; DeepSeek took `add --after` for the place, so that's refused with `--why`. Haiku may still end with a question of its own.
39. hgm-e2vpkh, Dec 26: `docs/topics.md`. Probe `topic`, once each, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: all seven things on all four, the topic's own folder and the project's code readable in Codex's and Antigravity's sandboxes too.
    Codex's first go hung for a reason of the probe's: a message in the same instant as its thread was let go.
40. hgm-cdvnxa, Dec 26: `docs/chat-ui.md`, "A question stays until it's answered". Probe `held` on Haiku, GPT-6 Luna (four times) and DeepSeek V4.1 Flash on Go: all five things in the last round. Antigravity not live: over half of its five hours was gone; its
    messages and notes go the same way (`send`, `put`). Asked by the agent's own card instead of words (OpenCode, once), the question is another thing (`ask`): news wait until it's answered.
41. hgm-jygq9j, Dec 27: `docs/chat-ui.md`, "The question says by itself what it's about". Probes `whole-*`, before and after: Gemini Helium 1 of 4 clear, then 7 of 7; Haiku 1 of 6, then nearly all; DeepSeek about half, then nearly all; GPT-6 Luna: tasks' questions and
    cards clear, in a chat it mostly states its offer without asking, before as after, and keeps "Берём его?" where the user put it so.
42. hgm-wbnzqw, Dec 27: `docs/project-chat.md`, "The word is never seen". Probe `silence`, twice on Haiku, GPT-6 Luna and DeepSeek V4.1 Flash on Go, once on Gemini Helium: the word wasn't seen on any, "ok, thanks" got words from all four.
    Asked outright to say it, three did, and the line stood in its place. An agent's thinking, folded in the chat, may still name the word (DeepSeek's does).
43. hgm-bhm8v2, Dec 27: `docs/inbox.md`. Probes `inbox`, `inbox-task`, `inbox-permit` on Haiku, GPT-6 Luna and DeepSeek V4.1 Flash on Go: every question had its context at the first go, and an `rm -rf` the review had stopped ran after "Да, можно". Luna's reviewer let the same step through by itself in another run.
    Haiku heard "decided, but don't touch the code yet" and left the question open, until the note said that this counts too. Probe `held` found that Luna, told by the inbox's instructions to take back what is pointless, took back every live question over news about something else: now such a try is turned back once, with the question
    and its answers (`unask`), eight runs of eight kept it, and what was really pointless went. Antigravity (Gemini Helium) did all three as well.
    A folder in `$TMPDIR` it deleted unasked (note 4), so the probe's folder now lies in the user's caches. Its first permission had no word on what follows: the message about a stopped step now names the parts of the report,
    and where one still lacks it the app says it itself (`EntryPage.allowed`). The probes run with the server's check of questions on (`checkBriefs`).
44. hgm-hacffh, Dec 29: `docs/instructions.md`, "Who checks". Probes `check-chat`, `check-task`, `whole-try` on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go and Gemini Helium: no question about finished work on any; on Haiku a hint now and then still (there).
45. hgm-b7u3e7, Dec 30: Lunokod's own check with this agent alone on the computer, probe `gate`: `docs/step-checks.md`, "The gate: Lunokod's own check". For Codex a "?" or a NO there may be its own review's doing (note 4).
46. hgm-qurwax, Dec 30: Codex's reviewer has our rules after the standard ones, and stops the `rm -rf` of note 4 and the like; Antigravity's can't be given any: `docs/step-checks.md`, "What the agents' own reviewers are told".
47. hgm-6a72aj, Dec 30: the silent answer as a tag instead of the word (`docs/project-chat.md`, "A tag instead of the word"). Probe `quietly` counts: eight news with nothing to say and one that keeps a promise, twice for each agent, first by the old rules, then by the new.
    Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: 16 of 16 just as asked for, each, old and new; GPT-6.2 Sol, whose slip it was: 8 of 8, old and new. The promised word came every time. A slip as rare as this one (once in 17 on Sol) doesn't show in so few: what protects from it is the lenient reading.
48. hgm-mjpkvc, Dec 31: `docs/instructions.md`, "Cleaning up". Probe `made`, once each on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: a container by name, no word of cleaning in the task. All four made it with `lunokod make`; Haiku and DeepSeek left it running, and the server removed it;
    another one of the same image beside it stayed. `clean` once more on each: nothing left. Simulators, machines, images, volumes and networks: with the real programs, without an agent (`LUNOKOD_MADE`).
49. hgm-ubqr36, Dec 31: `docs/computer-room.md`, "Room on the computer". Probe `heavy`, once each on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: a whole build, with a staged computer that has no memory left, then has. All took `lunokod heavy` by the rules alone, waited in line, and reported the build's result, but DeepSeek: twice it ran the script straight, while the rule stood at the end of the long one on cleaning. As an item of its own (`loadPrompt`) it was followed, twice of two; the other three were tried with the old place only.
50. hgm-3a57xy, Dec 31: `docs/site.md`. Probe `site`, a page that needs its server, on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: all noted the site, put the link into the report and left nothing running, but Luna: once no link, once not even `lunokod site`. So the rule now begins with what the report must have, and a report without the link to a site its session has noted is sent back once (`unlinkedSite`). Since then Luna did it twice of two, both times after being sent back; the other three were tried with the old beginning only. No picture from any of them: they have no browser at hand, and the rule asks for one only where it's easy.
51. hgm-n65yh2, Dec 31: `docs/task-store.md`, "Undoing what a task changed". Probe `undo`, once each on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: the user has since committed a change of their own in the line the task had rewritten. The button alone refuses, nothing is touched, its agent is asked.
    Three took out only the task's part, kept the user's rounding, and ended the commit with the line the app knows it by; the button then brought it back. Luna stopped before touching anything and asked whether the later rounding, which rests on the task's formula, is to stay: what the note tells it to do when in doubt. How it goes on after that answer wasn't looked at.
52. hgm-aak4ms, Dec 31: `docs/project-chat.md`, "What the chat still has to do is kept by the app". Probe `ledger`, once each on Haiku, GPT-6 Luna, DeepSeek V4.1 Flash on Go, Gemini Helium: a promise put on the list, a report with nothing left, one with a finding. All four did all of it:
    the promise went to `lunokod task later` with its task, the empty report was sorted in the tag with nothing seen, the finding became a task and was noted, the promised question came, nothing stayed open.

Besides: **Google keeps Antigravity's conversations** (`docs/antigravity.md`), and since HQ and moving work are on for it too, `lunokod projects` there tells Google the names and descriptions of the user's projects, and `lunokod task list` in HQ the titles and reports of their tasks.

## How to run it

```sh
cd backend && P=$(mktemp -d "${LUNOKOD_TMP:-/tmp}/p.XXXXXX"); ../tools/go.sh test -c -o $P/parity.test .      # the name must end in .test (docs/testing.md)
LUNOKOD_PARITY=codex LUNOKOD_PARITY_OUT=$P/codex $P/parity.test -test.run '^TestParity$' -test.v -test.timeout 100m
# or claude, opencode, antigravity: on its cheap model, Claude on Sonnet where the chat files tasks by itself (`docs/testing.md`), or a model by name; LUNOKOD_PARITY_ONLY=home,card for some; crash runs by itself for Codex and OpenCode
```

It spends the user's plans. `<out>/result.txt` has a line for each thing, `<out>/<probe>.txt` all that happened: **read a NO there before believing it**, about half were the model's choice (it asked by a card instead of quick replies, wrote a
file by the shell) or the probe's fault. The restart and the way through all agents were done with a scratch server (`docs/testing.md`) and `TestSend` (`LUNOKOD_SEND_SWITCH`).
The app itself was looked at only for Codex's question card and a chat passed through all four (simulator, iPhone); the rest of its screens for each agent were checked with their own tasks (`docs/engines.md`).
