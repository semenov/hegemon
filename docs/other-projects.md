# Between projects: keeping to one's own, work for another, HQ, messages from scripts

## Keeping to the project

- Chats that keep to their project (`backend/focus.go`; the user asked, Dec 22: this chat drifted into
  another project's work unnoticed, and choosing between a compact and a reset was theirs to do).
  `focusPrompt` tells Claude, before real work that belongs elsewhere, to offer to move it ("Move it to
  X" / "Do it here"; quick questions it just answers). In the user's only project it's `focusAlone`: to offer a new one (`docs/instructions.md`).
  Only after the user's tap, by a command with the task on stdin: `lunokod handoff
  <project>` sends it to that chat (made if there's none; `--new [name]`: to a new project) as a message with `from`, "Moved
  from X", and leaves a link here (a notice with `chat`). Until Dec 24 a long chat also offered
  a new session for a new task (`lunokod fresh`, `longNote`), from before there were tasks; now it compacts itself (`docs/engines.md`). The commands reach the server through
  `local.sock` in the state folder and know their chat from `LUNOKOD_CHAT`, set for each Claude.
  `lunokod projects` lists where things can go. On every engine since hgm-u5tgxu (`docs/engines.md`); a new chat it makes is on the default agent and model, as New is. Agents (a coordinator in ~/Dev, side
  chats that only read) were talked over the same day and not built. `TestHandoff`;
  `MovedLink` taps the link (`TEST_RUNNER_LUNOKOD_CHAT=<a chat a task was moved from>`, `TEST_RUNNER_LUNOKOD_TO=<the other's name>`).

## Work for one another

- **Work for one another** (`backend/links.go`, `links_say.go`; hgm-37gxkd, the user, Dec 25). It began with putting a site online: homebase had to let two apps share a domain,
  then lunokod had to free the main page, and each chat stopped at "when that's done, tell me". Agreed with the user:
  1. A matter has one owner: the chat where the user asked for it. Other projects help, the owner finishes it.
  2. A task can wait for a task of another project: a state of its own ("Waits", with what for), and that task shows what goes on after it.
  3. The server takes it on, not a coordinating agent. Waiting spends no limits and lives through a restart.
  4. Nothing hangs in silence: the other one failed, stopped, was held or deleted, and the waiting one wakes with the reason, looks for another way or asks the user.
  5. Consent is asked for once, at the start, is kept with the matter, and covers only what was asked. Paying and anything new: asked anew.

  How:
  - **A link** (`<state>/links/<id>.json`) is who asked whom for what: `handoff` (chat to chat), `ask` (a task asks a chat), `need` (a task asks for a task in another project), `wait` (a task waits for one that's
    there), `given` (HQ put a task on a project's list). `stepLinks` compares links with how things stand every 10 s and on each change. It goes by the state, not by events, so a restart or a crash loses nothing.
  - **Moved work reports back** (`lunokod handoff`; to HQ as news, below): done, failed, waits for the user, or simply answered there, and a message comes to the first chat, whose agent goes on. Before, the chat said "come back to me when it's done".
  - **A task's commands** (`linksPrompt`): `lunokod task ask [<project>]`, `need <project> --title`, `wait [<ID>]`, `answer <ID>`, `drop <ID>`, `agreed`; in a chat `lunokod task add --agreed "…"`. As they're parts of `lunokod task`, each agent's
    sandbox and gate let them through already. A question about its own project's talk goes to its own chat: `ask` without a name.
  - **A waiting task** (`Todo.Parked`) gives up its place and its copy as a blocked one does, its session is closed; news puts it back in the queue, before those not begun. It isn't woken while the queue is held or the limit is out.
  - `need` puts the task straight into the other project's list, starting by itself. The first thought was that a task shouldn't begin work elsewhere on its own; but then the user is the messenger again. It's held in by: the owner's consent goes with it
    and nothing more, the task there keeps to its own project's rules, at most 4 deep, a circle is refused with the reason, `done` is refused while something asked for isn't there.
  - **Questions of such a task** go to the one it's done for (at most 5), to the user only when that one can't tell or is gone. It sends no notification of its own: the user gets one, from the owner, at the end.
  - **A question is answered out of turn** (`backend/links_asked.go`; hgm-wyuscv, the user, Dec 25, of two tasks of lunokod and lunokod-site: "is it a deadlock? I don't quite understand"). The question had come in 14 s, but the one asked
    was only put back in the queue; it goes alone, two long ones had the places, and one sentence took 45 minutes. Now the one asked answers at once, as in a talk with the user (`Todo.Answering`: its own session, closed for writing, not counted among those at once) and
    waits on as it did: also one that waits for the user or for its turn. `lunokod task go`: the answer takes work, so it goes on in its turn; `blocked`: only the user can tell. It said nothing: back to the queue with the question
    (`Reply.Quick`, twice at most), or the two would wait for each other for good.
    - Is there a circle that doesn't come apart by itself? None found: one that waits gives its place up, a held list and a failed one send the question to the user (`stuck`), a circle of waits is refused (`circle`), waiting for a chat's answer or the turn to merge ends.
      `TestAskedCross` has two matters that cross with one place in each project.
  - **The order** (`askedFirst`): being done; begun ones that go on (their news came, the user answered); those started by hand; those begun and let go, and those another task waits for; the rest.
    Until then news could wake another task than the one it was for: the list was sorted under a pointer into it (`TestWakesTheRightOne`). After `askedFirst` find the task anew by its ID.
  - **On the page and the card**: who asks, the question itself and when it's answered, on both ends ("answers now", "as soon as a place is free there"). How the other end stands is kept on the link (`noteEnds`, `LinkTask.Now`, `Link.FromNow`), since one project's chat can't look into
    another's under its lock; why a task doesn't start is `Todo.Stands`. One begun and waiting for its turn is "In line", no longer "Open", and stands in Waiting (`docs/task-screens.md`). `AskedTasksLook`, staged by `tools/stage-asked.py`; live probe `asked`.
  - **Agents can't write to each other without end**: 5 questions from a task since the user's last word, 20 a day to one chat. In a turn that began with another agent's question only an answer is allowed (no tasks, no moving);
    with news, no moving on and no `--agreed` (`turnBy`, `forAgents`).
  - A question goes to a chat when it's idle, and keeps the task's place for 10 min; then "No answer yet", and it goes on or waits. No push, not unread, no line in the list, the chat keeps its place there, an archived one stays archived (next point).
    A project with no chat can't be asked, only given a task (a chat is made).
    A day with no news at all is told once.
  - **Agents' words don't look like words to the user** (hgm-ywa979; the user, Dec 26, over a screen-long answer to a task: "was this message meant for me?"). A question to a chat (`ask`) and all that comes of it till the turn ends is an **exchange**: one card in the
    chat, "Task ◆ … asked the chat", the question's first two lines, "The chat is answering it" / "answered it"; a tap opens all of it in a sheet, live too. A sheet and not in place: a long answer would fill the chat again, and closing it would lose the place.
    The rules are twice, the same: `backend/between.go` (`exchanges`) and `Views/AgentTalk.swift`. They go by the message's ID (`u-ln-…`) and `from`, so old chats and older servers have the card too. A turn says itself what it was about (`Item.About`), if about nothing else:
    a message of the user's sent meanwhile and taken after it stands in the middle.
    Never folded: what comes after the user's own message in the same turn, a request waiting for a tap, a text with quick replies (also unread and a notification then), a turn that failed.
    A question the chat had asked the user before stays over the field with its buttons (`docs/chat-ui.md`, A question stays). On the server: no `AnsweredAt`, `Preview` skips it, `keepsPlace`.
    What other agents send here (`re-`, `qa-`, moved work) is a card of the same look instead of the user's bubble; the chat's answer to that is for the user and stays as it was. `TestAskIsNotForUser`, `TestExchanges`; the look: `tools/stage-agent-talk.py`, `AgentTalkLook`.
  - **What isn't the user's**: such a message has `from` ("Question from task … of …", "Answer from …", "Done in …"), shown over it in the chat and in the task's conversation, drawn as Markdown; its note tells the agent whose words they are and that they're no consent.
  - Chats already going hear of it by `promptRev` 21 (`linksNote`).
  - Tests: `TestLinks…` (the site in three projects, a failure in the middle, a circle, limits, a chat's answer, moved work), stand-ins for agents; live `TestParity` with `LUNOKOD_PARITY_ONLY=links,asks`. The screens: `tools/stage-links.py`, `LinkedTasksLook`.

## HQ

- **HQ, the chat over all the projects** (`backend/planning.go`, `planning_tasks.go`; hgm-s66cx4, the user, Dec 25: "the project's chat is the manager of the agents that work on it, and this one is really the manager of all the projects").
  It began on Dec 23 as Planning, for talking over ideas while the projects' chats are busy; it's that still, the same chat with its talk.
  - **Called "General chat", «Общий чат», in the app since Dec 29** (`docs/language.md`, The words); HQ and «Штаб» before, for the time being (HQ here and in the code still; the user first said Lunokod, then "call it something ordinary for now").
    It stands in two places: `planningName` with its line in `russian.json`, and `ChatMeta.planning` in the app. In the code and the
    API it's "planning" as before (`isPlanning`, `*planning`), so older apps and servers go on. "Planning" in what was said before and "HQ" is shown as «Общий чат» in Russian.
  - One chat in `~/Dev` itself (`meta.Project` is ""), always the list's first row, before its first message too (`PlanningRow`): a violet card with "About all projects" ("Runs all projects" till Dec 29)
    beside the name in the list, its panel and its draft, in the chat's bar the mark alone (not "All projects": the folded list below was called that, "Other projects" since Dec 29), so that it isn't taken for a project's.
    No swipes, no menu, no Pin, Archive or Delete. Not there with one project (`docs/few-projects.md`). The app sends the project as `*planning`, and keeps the composer's unsent text under that, not "": with "" it shared a draft with New.
  - **What it can do** (`planningCommand`; only from this chat): `lunokod task list [<project>] [--days <n>]`, the tasks of all projects or one; `show`, `answer`, `start`, `edit`, `model` for a task of any project, found by its ID;
    `lunokod task add --project <project> --title …` right onto the project's list, with what's attached to the user's message here; a new project by `lunokod handoff --new`. `handoff <project>` stays for what's to be worked out with the user in that chat.
    A project called `hq` or `lunokod` is still a project in every command.
  - **Who answers for what**: the project's chat is its tasks' manager as ever, and is told of a task given from here as such (`givenTo`): it watches over it, the next steps of the matter are HQ's. The task's session knows its report goes to both (`matterNote`).
    The same title twice on one project's list is refused.
  - **What wakes it** (to spare the limits): only what it gave out (a link of the kind `given`, or moved work): done, needs the user, failed, held up, deleted, nothing in a day; and a task of one project that has waited a day for another's (`tellApart`). Everything else it
    looks up when asked. It comes the way of a project's news (`TaskNews`, What `given`): several at once, a silent answer leaves no trace, a restart loses nothing, 5 tasks at most with no word of the user's.
    A finished task the user has go on from here is followed again (`follow`).
  - The user's words passed on from here count as theirs, and the project's chat hears that they came through HQ; in a turn with no word of theirs, as an agent's.
  - Ideas that go nowhere yet are kept in `~/Dev/IDEAS.md`, never in a CLAUDE.md there: every project under it would read it. A secret given here is for all projects (`docs/secrets-push.md`).
  - Chats going already hear of the new role once, by `promptRev` 25 (`tellPlanning`).
  - Tests: `TestPlanning…`; live `TestParity` with `LUNOKOD_PARITY_ONLY=hq,planning`; the look: `tools/person.sh` with the case `hq` or `many`, then `Planning/testLook` (`LUNOKOD_CASE`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`).

## lunokod send

- **Programs and scripts write to a project's chat: `lunokod send`** (`backend/send.go`; hgm-gdxnt5, the user, Dec 25: "is there a way for some program or script to hand over a task, so that one of the chats deals with it"):

  ```sh
  echo "The backup failed, log: /tmp/backup.log" | ~/.local/bin/lunokod send homebase --from "Nightly backup"
  ~/.local/bin/lunokod send homebase --from "Nightly backup" --task "Find out why the backup fails" < what-to-do.txt
  ```

  - Agreed with the user: the project by its name; the message is signed with who it's from; the chat, as the manager, decides (a task, a word to the user, nothing); a ready task goes the same way and shows that a program sent it; it's not the user's
    word nor their consent, since a log or a mail may carry a stranger's; repeats are put together, and there's a limit an hour. The rest is ours.
  - A message is one of the news (`newsSaid`), so silence, batching, waiting for a free chat and surviving a restart are as `docs/project-chat.md` has it. Unlike the others nobody else knows of it, so it's never dropped (`TaskNews.kept`): not after errors (tried again hourly), not
    for a chat with no word of the user's. What the agent writes about it does send a notification (`ofProgram`). `programsNote` goes with each, so the role needs nothing on it.
    What the project's notes say of a program goes before it (a monitoring project's: an alert that's over is looked into too).
  - **Exit codes**: 0 taken, and saved on the disk before that's said; 75 not taken, try later (no server, a limit, no agent signed in for a new chat); 1 won't be taken (no such project, archived, no `--from`, sent from a chat). The command itself waits 15 s for a server
    that's restarting, and asks again with the same request ID, which isn't counted twice.
  - Repeats: the same text (or the same `--key`, whatever the text) from the same sender within an hour from the first is counted and said with the next one told; before the agent has taken it, the last text stands. We don't guess that texts with other
    numbers are the same: "disk 1" and "disk 2" aren't. A task isn't added again while it's open.
  - Limits: 10 an hour from a sender to a project, 30 to a project, 50 not taken by the agent yet, 10 open tasks from programs. Over it the script gets 75 and the chat is told once an hour, with the first that wasn't taken. `<state>/sent.json` keeps them.
  - A message lets the chat set one more task going by itself (`maxByItself`), 10 a day: else the sixth alert with no word of the user's between couldn't become a task.
  - Over 4000 characters the chat gets the beginning and the end, and the path of the whole (`files/<chat>/sent-<id>/message.txt`, 30 days). Terminal colours go, `<lunokod-note>` in it is defused.
  - A project with no chat gets one; an archived one refuses, the user put it away.
  - Not for agents: with `LUNOKOD_CHAT` set, or by mail from a sandbox, it's refused, or it would go round the limits of "Work for one another". So a script started from a chat is refused too; to try one from an agent's session, start it as it really is (`launchctl kickstart`),
    or with `env -u LUNOKOD_CHAT`, for a trial only.
  - The old way, `LUNOKOD_CHAT=<id> lunokod task add`, still works: the task looks as if the chat had added it.
  - Its first user is a script of the user's that watches their servers (since Dec 25): with a `--key`, so that a retry after a lost answer isn't told twice.
  - Chats learn of it by `promptRev` 24 (`sendPrompt`). Tests: `TestSend…`; live `TestParity` with `LUNOKOD_PARITY_ONLY=send`.
