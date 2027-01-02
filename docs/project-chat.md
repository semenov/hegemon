# The project's chat is its manager: tasks from a talk, and their news

How tasks are queued: `docs/task-queue.md`; work for other projects and HQ: `docs/other-projects.md`.

## Work becomes tasks

- Tasks, in short (Dec 23; the plan and its reasons: `docs/tasks-plan.md`). A project's chat is where the user talks; work is
  done in tasks, each in a conversation of its own. Asked for work in the chat, Claude files a task and answers questions itself;
  the queue takes the tasks one after another, by itself, while the chat stays free. "Todo" in the code and the API: "task" was
  taken by background tasks. HQ has none of its own; chats on Codex and OpenCode have it too.
- Work becomes tasks (`workPrompt` in `backend/tasks.go`; chats on Codex and OpenCode too, `docs/engines.md`): in a project's chat Claude files what takes real work with
  `lunokod task add`, several unrelated things as several tasks, a follow-up with `--after`, "later, I'll start it" with `--by-hand`;
  a question, or a look that changes nothing, it answers. Pictures and files of the user's last message go with the task
  (`attachLast`), and with `answer` too, the secrets as well (`docs/task-screens.md`, hgm-vnnr5x). Also `show <key>`, `edit <key>`, `answer <key>`, `start <key>`, `list`. In a task's session: `take`, `leave`, `show`, `done`, `blocked`, `stop`, `step`, and `add` for a
  bug found on the way (at most 10 waiting).
  - Claude in the chat didn't see the work, so a note with the tasks' states goes before the user's message when they changed
    (`tasksNote`, `meta.TasksTold`).
    While the list told before is still in the conversation, only what has changed comes (`listSince`, `backend/list_changes.go`; hgm-4x59s7, Dec 31: all of it went 1237 times a week):
    new and changed lines, the keys of those gone, the order where it doesn't follow. How to add a task and the project's rules come again only when they've changed.
    The whole list: after a compact, in a new session, when more than half has changed, or it's put on hold or let go. `TestListChanges` makes the list anew from the changes.
  - The filed task is a card in the chat, kept up to date (`showTasks`). When it's done or needs the user, the card changes in
    place, or a new one comes at the chat's end if the user has written since (`showOutcome`), and the chat is unread.
  - Real Claude did all of it: a task and a question in one message, a question while a task ran, a follow-up.
    `TestChatTasks`, `Tasks/testWorkInChat`.

## The manager

- **The project's chat is its manager** (`backend/manager.go`; hgm-xnkn7d, the user, Dec 25: "these project chats are the managers of the project: they answer for all the tasks, watch over them, and answer for the dealings
  with other projects"). It began with a promise, "when these four are done, I'll ask about the release", that never came: the user got the notification, the agent knew nothing until the user's next message.
  - What the user decided: the chat hears of **everything that happens to the tasks that they see**, always, not only where something was to follow; "started" too, at once and not with the next event (offered, turned down: "full control");
    it looks on the surface (the right task, the right doer, what was asked for), and **says something only when there's something to say or do**. Also when the user answers in the task itself (Dec 25: the chat asked what they had just answered there).
  - Events (`TaskNews`, `tell`): added by a task or another project, started, goes on, taken along, left, needs the user, answered by the user, waits, asked or heard from another project, done, failed, stopped, the list held, let go, halted, a long limit.
    Each with the ID, title and who does it; the report, the question, the user's words. The user's own deleting isn't told: the list says it.
  - They're noted in the chat's meta (`News`) where they happen, and taken to the agent by `tellNews` as a message with `from`, 3 s after the last one (`newsSettle`), several as one. Not while the chat is busy or compacts, a card waits for a tap,
    the user is doing something in the app or dictates (2 min at most), the limit is used up or the agent signed out. Dropped for an archived chat and one where the user never said a word.
  - **Silence leaves no trace.** The agent answers with the tag `<lunokod-silent/>` alone (`silentTag`; until Dec 30 the word `SILENT`, which is still understood); the message, the thinking and that tag are veiled (`Item.Veiled`: never sent to the apps, whole or in parts)
    and deleted at the turn's end, the turn is "quiet", the chat keeps its place in the
    list. The first real word or step lifts the veil, and the message ("A task is done", its title) appears before it. `newsTurn` does it in `put`, one place for the four agents.
  - **The word is never seen, whatever began the turn** (`backend/silence.go`; hgm-wbnzqw, the user, Dec 27, of a `SILENT` with its time and price after a background command of the chat's own: "what's this, it's not the first time"). It was veiled only in turns about the tasks' news;
    an agent that knows it also says it when its background work ends, to another project's message (three times in the chat of mac-mini-nsk), after "Go on.".
    Now it's hidden by what it is: while it streams, at the end of other words (`shownText`), in topics, HQ and tasks' sessions too, for all four agents.
    - What's left at the turn's end goes by who waited for it (`whoWaits`). Nobody: nothing, the turn is "quiet", nothing unread, no notification, the chat keeps its place, also while such a turn goes on (`askedNow`). Its cause stays: "Background command … finished", the other project's card.
      The user: a line, "Read, nothing to add" (`nothingToAdd`), in the notification too. A task that had asked the chat: the same words as its answer, else it would wait for ever.
    - While the user waits only the tag and `SILENT` in capitals by itself count: "Silent" may be a translation the user asked for.
    - **A tag instead of the word** (hgm-6a72aj, the user, Dec 30, of a "SILENT reste" from GPT-6.2 Sol in the feed: "some markup that models understand and make no mistakes in"). The app's words to the agents stand in a tag already (`<lunokod-note>`), and a tag can't be words of an
      answer, so it may be cut out wherever it stands. Reading is lenient (`unmark`): not closed, a pair with words inside, another case, `_` for `-`, `&lt;`, in backticks or a code block of its own; the old word with a word before it or two after, only when nobody waits. A tag named in code
      within an answer is an example and stays. **What stands beside a mark is shown**, but for three words at most without a number or a question when nobody waits (`trifle`: "reste", "All as agreed."); before, all of it went. Such a turn stays without a notification unless it asks something.
    - How often it went wrong, by the agents' own transcripts to Dec 30: the word once in some 1670 answers (Sol: once in 17); quick replies once in some 1030 (sources put after the list); a question's parts sent back 19 times of 387, each time by the server's own check, with what's missing.
      So only the
      silent answer has changed. Live, old and new beside each other: `docs/parity.md`, note 47.
    - Saved ones go when the chat is read from the disk, those in pages when they're sent to an app (`unsaid`).
    - Agents are told so (`silentPrompt`, `promptRev` 32; of the tag by `tagNote`, `tagRev`): the word also for the end of their own background work that means nothing to the user, never to a message of the user's.
    - Tests: `TestSilent…`, `TestShownText`, `TestTagTold`, `TestSpokenAnyTurn`, `TestAskSilent`; live `LUNOKOD_PARITY_ONLY=silence`, and `quietly`, which counts.
  - **News that are seen don't look like the user's message** (`Views/NewsCard.swift`, `backend/news_shown.go`; hgm-evqfh3, the user, Dec 27, of a bubble like their own with two titles in it, "Tasks" over it and a command's card under it: "what's this message, why does it look so odd?").
    One quiet card: each task and what happened to it ("… · started"), and "The chat: <its last step> and 1 more"; a tap opens a sheet where each leads to its task, with every step. Folded in: the thinking, the steps, and the footer if the chat wrote nothing (`newsTurns`). Outside, as ever: its words,
    task cards, a request for a tap, a failed turn, all after a message of the user's. A task whose card stands right above isn't named again; news that would then say nothing have no row.
    - The message says what happened (`Item.News`, set in `put`). Those from before have titles only: `oldNews` takes it from the label or, for "Tasks", from the task's history, when they're sent to an app; nothing is rewritten on the disk. Of the 111 in the user's chats none stayed unknown.
    - **The bubble is only for what the user wrote.** Anything else with a `from` is a card as agents' letters are (`isLetter`: other projects, HQ, programs, long commands in a task's session), and the app's "Go on." and the like one quiet line (`NudgeRow`, `isNudge`).
      Two exceptions, both the user's words: "From tasks" (until Dec 23) and
      "Tasks" with a task's changed text. The list's line says "You: " only of the user's own.
    - Tests: `TestNewsShown`, `TestNewsLines`, `TestOldNews`; the look: `tools/stage-news.py`, `NewsLook`; on the Mac `-demoNews YES` opens the sheet.
  - A second notification comes only if the chat asks the user something (`asksUser`); else the chat is only unread.
  - Not lost, not told twice: `Telling` is what the agent has now. A restart, a crash or an error before its first word or step puts it back; after that it goes on as any answer.
    The report is on the disk at once, the news a second later: a job whose task is done already (`stepJob`) means a crash in between, and the news is told then.
    The end of a task (`ends`: done, failed) isn't dropped after several errors, nor when over 200 have gathered (`newsKept`).
  - **What the chat still has to do is kept by the app, not by the conversation** (`backend/ledger.go`; hgm-aak4ms, the user, Dec 31: "couldn't something get lost, because of a compact say… should we make some confirmation of delivery, or keep them
    persistently"). Told isn't sorted: after a silent answer nobody could tell "read, nothing to do" from "passed over a finding", and promises lived in the conversation alone. In the chat's meta, the apps don't get it:
    - `Unsorted`: a report of a finished or failed task, from the turn that told of it till it's known what came of it. Known from the tag, `<lunokod-silent sorted="hgm-… hgm-…"/>` (so with no step more of the model's: the note brings the tag ready with
      the IDs, after the question what in the report isn't a task yet); from what the agent did or said in that turn (`sortReports`: a task added, something put off, words to the user; with several reports at once only for those it named, by ID or title);
      or from `lunokod task sorted <ID>... "<what came of it>"`. **The bare tag doesn't count**: that's the very case nothing was known about.
    - `Later`: `lunokod task later [--when <task>]... [--at <time>] "<what>"`, p1, p2… Comes as news (`due`) when all those tasks are over, in whatever project (done, cancelled, deleted; failed isn't over), or at the time; crossed out by `sorted p1` or in the tag.
    - What's open comes back: with other news (three times at most), once by itself 3 minutes after (`remindAfter`: within the 5 minutes the provider keeps the conversation cached), and with the first message to an agent that has lost the conversation
      (`ledgerNote`, by `TasksTold` being empty: any compact, also the agent's own or the user's, a switch, a new session). A report whose task goes on again drops out: the next one comes.
    - The user sees one line in the task's history, "The project chat read the report", and what came of it (event `sorted`). No notification, nothing in the feed or the inbox. HQ has none of this: the project's chat answers for its tasks.
    - Reports are kept whole (`maxReport` is what the command takes, 64 KB; at 12000 characters five had lost their middle and nobody was told). Cut only for showing: 4000 for the chat, with "SHORTENED" and the command that has it whole (`TaskNews.cut`), 12000 in the
      app's lists (`shownReport`; the page has it whole in its comments).
    - Tests: `ledger_test.go`; live `LUNOKOD_PARITY_ONLY=ledger` (`docs/parity.md`, note 52).
  - Not without end: with no word of the user's in between, the chat may add, start or answer 5 tasks (`maxByItself`); no moving work elsewhere, no `--agreed` (`forAgents`, `turnBy` "tasks"). Its words to a task then count as an agent's, not the user's.
  - The role is in `managerPrompt`, for every project's chat and agent, not HQ, which has its own; chats going already get it by `promptRev` 23. It changes nothing in "one owner of a matter" (`docs/other-projects.md`): tasks still ask other projects directly, the chat only hears of it.
  - **The same question in two places** (`backend/settled.go`; hgm-jw4c25, from hgm-cphcum: the user answered in the task while the chat was writing them the same question).
    - Answered in the task: the chat's last question about it is marked (`Item.Settled`) and its buttons go dim. Only when it's plain what it was about, else they stay: the task is the last one the question's text names, and the only one named that
      waited for the user; or, with no ID there, its title is in the text or the replies are the same as the task's (more than a yes and a no). `newsAsks` asks the agent to name the ID. The news then say the buttons are out, so that it can ask again if it meant more.
    - It's looked at twice: when the user answers, and when the chat's turn ends (`put` of a turn), for an answer that came while the question was being written. What was answered is only in memory (`c.answered`).
    - Told in the middle (`midNews`, `midNote`): the user's answer, and only that, goes to a chat that's busy with **the user's own** message at once, between steps, not while words are being written; other news wait for the turn's end. The turn stays the
      user's: its thinking is shown, its notification comes, and the note isn't seen. If the agent takes it only after the turn, `answeredBefore` sends that notification first, and a silent turn follows.
    - The questions the app holds though other messages came after them are looked at too (`settleOpen`).
    - Answered in the chat and passed on by `lunokod task answer`: the task's page stops asking by itself.
    - Tests: `TestSettled…`, `TestMidNews…`; live `LUNOKOD_PARITY_ONLY=settled`; `SettledLook` after `tools/stage-settled.py`.
  - **It puts right by itself what hangs or is stuck** (`backend/manage.go`; hgm-5v2emw, the user, Dec 26: "explain to the projects' chats that they're managers and answer for the work of the agents, so they can stop their tasks, start them and so on,
    a responsible manager"). A chat had found that a task's `multipass exec` hung after its measurements were over and held four others up, knew what to do, and asked: "a task started the process, not I, shall I stop it?". Three things led to that:
    our text told it only to say what holds a task up; Claude Code's own instructions say "stop only the programs that you started … unless the user asks you to stop another"; and there was no command for it.
    - `managePrompt`, part of the role: whatever the tasks have started counts as its own, and the user has asked for that once and for all; first see that it hangs and isn't slow, and that the results aren't lost; then a word to the user on what it did.
      A task that fails the same way twice isn't started a third time.
      What stays the user's: money, publishing, deleting, others on servers; what they stopped or put on hold; cancelling (its own rule). HQ does it for what it gave out and the project's chat hasn't put right, and where the user says so (`manageHere`). Chats going already: `promptRev` 28.
    - `lunokod task stop <task>` stops it as the user's Stop does, but the event and the session have who and why, and the chat gets no news of its own doing. An agent that doesn't hear within 15 s is ended (`cutOff`), as is what it left in the background.
      One that hasn't begun just doesn't start by itself.
    - `lunokod task runs [<task>]`: the tasks' long commands with their processes, processor time and all. `lunokod task halt <task> <r1>` ends such a command, `halt <task> <number>` **one process in it**, and the script goes on: on Dec 26 that saved the measurements.
      The task's session hears of both when the command ends.
    - `lunokod task start all`: the list goes on that has stopped by itself. By itself the chat can't start what the user stopped or put on hold: the server refuses (`usersHold`), as with more than 5 in a row.
    - They go through the server, since in Codex's and Antigravity's sandboxes a command can end no process but its own.
      So the server ends only what's under that command's runner, found from the runner down in `ps`, not by the number in `state.json`, which the sandbox can write (`TestHaltNotByItsWord`).
    - **It hears of a command gone quiet** (`newsQuiet`) only if the task's own session, woken to look, had no place to go on in for 3 minutes: that was so on Dec 26, both places were taken. Else the session sees to it, and two would do the same.
    - What a session runs in its own turn or background is listed only under `lunokod use` (`backend/queue.go`); else `stop`, then `start`.
    - Tests: `TestHalt…`, `TestStopFromChat`, `TestManager…`, `TestManageTold`, `TestQuietToManager`; live `LUNOKOD_PARITY_ONLY=hangs`.
  - **The manager keeps the order of the tasks** (`backend/order.go`; hgm-mdf8nd). The user, Dec 26: "let's have one order, for me and for the agent, so that one can look and understand what's going on. If it has changed, I'll know the agent did it, and take it up with the agent".
    Labels (high, medium, low) and the user's order counting for more than the agent's were offered, and turned down with that.
    - `lunokod task move <task> --first | --last | --before <task> | --after <task>`, why on standard input (or `--why`); `lunokod task add --first | --before <task> --why "…"`. In `move`, `--after` is only the place; in `add` it's a continuation in the same session.
      The line of `lunokod use` takes the same command and words: a `w-…` goes to `moveInLine`, all else is a task.
      The project's chat has it, and HQ for any project; a task's session doesn't. No `why`, no move: it's what the user sees.
      For the same reason `start` from the chat is refused for one that starts by itself in its turn (`startsAnyway`), and `add --after … --why` too: DeepSeek meant the place, and got a continuation.
    - It keeps the order without asking (`orderPrompt`, `promptRev` 30; `orderHere` for HQ): what's broken, what others wait for, what the user calls urgent goes first. What has begun isn't interrupted.
      "Right now": first, then `stop` one and `start` it again at once, which goes on after the urgent one.
    - **What the list shows is what's done next.** The list also orders itself (`askedFirst`, `ranked`); one put somewhere on purpose keeps the rank of its neighbour there (`Todo.Place`, `settle`), until something better happens to it by itself (the user starts it,
      another task begins to wait for it) or it starts.
      Put first, it's before all, also what the user started or answers later. `pick` still takes what's finished and only to be merged before those that start by themselves.
    - `askedFirst` sorts `c.todos` in place: a `*Todo` taken before it points at another task after it. Find the task anew by its ID. On Dec 31 that crashed the server (hgm-h4dua9): put first past one that waits for the user. `TestMovePastBlocked`.
    - What continues a task moves along with it and never before it; one put between the two breaks nothing (`keepFollowing`). A later drag of another task leaves that alone (`dragged` finds the one that was moved; the app sends the whole list).
    - `--alone` put first: the others end, it goes, nothing that changes files starts beside it. `--read-only` ones go beside, so only their order among themselves counts. One that waits for others keeps its place and is passed over meanwhile.
      One that needs the user, has failed, or is only to be merged isn't moved: the refusal says why.
    - The user sees it on the card ("The manager put it first: …") and in the task's history (`evMoved`), not in the feed and with no notification. A drag of theirs takes the line off. `lunokod task list` tells the agent what the user has put somewhere, and what it moved itself.
    - Tests: `TestMove…`, `TestAddInPlace`, `TestDragged`, `TestOrderTold`; live `LUNOKOD_PARITY_ONLY=tasks`; `MovedTasks` after `tools/stage-order.py`.
  - Cost: `docs/engines.md`, "What waking the chat costs".
  - Tests: `TestNews…` (one that expects several news in one message calls `slowly` and `toldOf`: with the 60 ms the news settle in there, a slow machine starts the next task too late), `TestManagerTold`; live `TestParity` with `LUNOKOD_PARITY_ONLY=manager`.
