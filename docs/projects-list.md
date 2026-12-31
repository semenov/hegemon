# Projects, the list, moving tasks between chats

- One chat per project for now: the project name is the chat's name (no generated titles), and
  picking a project that has a chat opens it. Several chats per project would need git worktrees:
  offered on Dec 8 (tasks in worktrees, merged back) and declined by the user for now, too many
  assumptions: a project may have several git repositories, or none.
- **One chat** is kept by `oneChat` (`backend/one_chat.go`, hgm-sw8kut, Dec 31): whoever needs a project's chat, a message of the user's, a handoff, a topic, a task for another project, a script, finds or makes it there, under `oneChatMu`;
  nothing else may call `makeChat` for a project. Before, two devices or agents at once could make two chats, whose lists of the same tasks were saved over each other. Renaming, deleting, moving a folder and a topic becoming a project hold the same lock, so no chat is made for a folder that's just leaving.
  It's taken before any chat's lock and let go before an agent starts. A chat deleted meanwhile takes no message (404) and saves no tasks. "Shop" is the project `shop` where the disk takes them for one (`nameOnDisk`).
  **Two of them on the disk** (from before, or a deleted chat restored from the copy): at the start the one used last stays and has the tasks, their conversations, news and links; the other becomes a topic (`oneChatEach`), where all that was said is read, and its agent begins anew. A task it was doing goes on
  from its conversation, in its copy unless that's taken. Both say so in a notice.
- **There are only projects** (the user, Dec 24: "I don't like that sketches and projects behave differently... it's a complication").
  Topics (Dec 26, `docs/topics.md`) aren't projects at all, and aren't in this list.
  New starts one from its first message, no name asked (`backend/names.go`, `startNamed`): the folder in ~/Dev gets 1-3 English words,
  `mac-cpu-usage` (the user asked, Dec 11), from the chat's own agent (`backend/naming.go`, below); a taken name gets -2. The first message
  brings a note (`newProjectNote`): the folder is new and empty, findings go to NOTES.md, ask before killing things on the Mac; that's what
  was worth keeping of `~/Sketches/CLAUDE.md`. In the API it's still `"idea": true` in `POST /api/chats` (older apps and servers).
  Any chat can be renamed from its panel (`POST /api/chats/:id/rename`): its folder and Claude's files (`~/.claude/projects/<real path,
  non-alphanumerics as ->`) move, so the conversation goes on, on every engine (OpenCode since hgm-u5tgxu).
- **The name is made on the computer** (hgm-vmvbg2, Dec 29; three reviews of the project named the old way as the one hole in the encryption). From Dec 24 the relay had DeepSeek do it on the user's
  OpenRouter key ("for now let's move this to the server, and then probably redo it with the agent": friends have no key of their own). Now nothing of a message goes anywhere but to the agent that answers it anyway:
  - At once: a name of the message's first three words that say something, Russian ones in Latin letters (`wordsName`: `pech-khleb-zakvaske`); none (a picture, Chinese) is purple-unicorn. The chat opens with
    it, without waiting for anybody. A few English words are a name as they are, and nobody is asked.
  - Then the chat's agent, on its cheap model, without tools (`askForName`), 6 s at most. Measured Dec 29: Claude 1.8 s, Codex 3, OpenCode 1.4 (4.4 when its server has to start), Antigravity 4.5. Codex takes
    `codex exec --ephemeral` and not the app-server, whose events all belong to chats; Antigravity's `agy -p` leaves a conversation in its list, there's no way not to.
  - The first message is held meanwhile (`c.naming`, `hold`, as during a compact), so the folder is still empty and the agent hasn't begun when it's renamed (`takeName`). Not later: it would have paths in
    files and commands running there. The app shows the chat at work, and its name changes once.
  - Signed out, a used-up limit, an error, talk instead of a name: the first name stays. Never another agent's: the user didn't choose to show it the message. Stop gives the message to the agent at once and stops it.
  - A project begun by another agent (`hegemon handoff --new` without a name) waits for its name before it's made (`settled`): that agent is told it.
  - `NAME_LIVE=claude|codex|opencode|antigravity go test -run TestNameLive -v` asks the real ones for three names.
  - The relay's `POST /v1/computer/name` (`relay/names.go`) stays for servers up to 0.1.1; its page, the README and, with such a server, the app's email screen say so. When they're gone: remove it, `OPENROUTER_KEY` there
    and those words. Without it the old servers only make a name up.
- Sketches, until Dec 24: chats with no project yet, in `~/Sketches/<name>`, where work was done in the chat instead of as tasks
  (`meta.Idea`, `idea/<name>` in folders.json and the tasks). `moveSketches` (`backend/sketches.go`) makes what is left of them projects at each
  start of the server, in `serve` only (`hegemon chats` may run beside the server):
  - First a copy of the chats and tasks, `before-projects-<time>` in the state folder (-2 when two starts fall in one second). A taken name gets -2, nothing is overwritten. A folder
    without a chat goes too. A chat that something of its Claude's still runs for (`HEGEMON_CHAT` in a process) waits for the next start, and works meanwhile.
  - `meta.MovingTo` is saved before the folder moves, so a start cut off in the middle is finished by the next.
  - Where launchd runs something in the folder (homebase's dev servers), a link stays in `~/Sketches`: homebase refuses a server of the same name from
    another folder, and forgetting it loses its env. Remove a link only once `homebase ls` shows none from there.
  - The real move ran on Dec 24, 08:54: all 31 and one without a chat, none renamed. At 08:57, as the user asked, the four servers
    were put on their new folders (`dir:` in `~/.config/homebase/servers.yaml`, then `homebase restart` there), and the links and `~/Sketches` removed.
    The copy from before it: `~/.hegemon/backup-before-sketches-20261224` (its `check.py` compares; two projects miss only `build/`, cleaned later to free the disk).
  - The chat gets a project's rules with the next message (`sketchRev`), other chats a word that `--sketch` is `--new` now (`noSketchesRev`).
  - An OpenCode chat gets a new session with the conversation in it, as after a switch of engines. There was none in the real ones.
  - Tried on a copy of the real data (31 of them), with `HOME` set to a scratch folder: every path of the server's follows it. Turn `auto` off and drop the
    unfinished tasks in such a copy, or it does them.
- A link in an old answer to a file at a folder's old path opens the file where it is now (`nowAt`, `meta.Was`), after a rename too; renames from before Dec 24 aren't known.
- Claude is told of a moved folder (`backend/moved.go`, `meta.MovedFrom`; the user asked, Dec 23, if
  it could matter): once, in a note with the next message (after a rename; tasks' own
  conversations too), not in a turn of its own. Claude Code itself says "Primary working directory: X
  (was Y)" on resume, but not that files may still have the old path in them, as a script in
  one project did; the note has Claude look for it before relying on such a file. Several moves
  in a row are one note; a new session gets none. Checked live with a script that had the path in it (Dec 24).
  `TOWER_SEND_IDEA=1` (as New) / `TOWER_SEND_RENAME=<name>` in `TestSend`; `-openChat 'draft:*new'`.
- Project descriptions are Tower's own (`backend/describe.go`, ported from hangar;
  the user asked to drop the dependency): `descriptions.json` in the state folder, started once
  from hangar's file; the server describes projects without one with `claude -p --model haiku`
  an hour after start and every 6 hours, only those opened in the app (`noteOpened`: `opened` in `folders.json`, set when the app
  asks for a project's commands, files, repositories or folder) or with a chat or a task (Dec 31: a new person's whole
  folder was described on their limits, unasked). `hegemon describe [project...]` does it now, without names for all that have none. Folders with only dotfiles show "Empty project".
- The list (the user asked, Dec 8: chats piled up, projects without a chat had no place but a
  picker): every folder, with a chat or not (`ListEntry`: a chat, or a `ProjectRow` with its
  description). Recent: the pinned (on top) and those where the chat spoke or a task moved in the last 14 days;
  the rest under "All projects · N", folded (`showAllProjects`); archived ones under
  "Archived · N" (archiving unpins: out of Recent too, the user asked). Sorted by the time the row
  shows (`ListEntry.active`), not by its folder's changes (they put a chat
  from 12 Dec above today's; the user asked, Dec 20); only a project without a chat goes by its
  files. That time is the summary's `updated`, which the server works out (`Chat.place`, `backend/feed.go`; hgm-8ubbav, Dec 25: the work goes by
  tasks now, and a project at work stood at the bottom with "11h"): the chat's last message or, if later, a task that came, began, needs the user, failed
  or was done. A task counts from the moment it's in the list, wherever it's from (the user, the chat, another project, a script) and also if it only waits (the user, Dec 30:
  "if a task has come to a project, it has to go up"; before, not until it began); one the user adds in an archived project brings that back, as a message does. Not a task's steps, nor a question that went to another agent: the rows would jump under the finger. It's read out of the tasks'
  `events`, so the past counted at once, and deleting a task takes its part away. `meta.Updated` stays the chat's own. While the manager is told
  the news the row stays where the event put it, and moves again only if the chat has said something. "Recent" goes by the same time; unread doesn't. `TestPlaceInList`, `TestNewTaskMovesUp`. The times are redrawn every minute (`RowTime`). Search in the list
  ranks (`ListEntry.rank`): name starts with it, a word of the name does, the name has it, a
  word of the description, a word of the last message (only at a word's start: "ho" found
  "iPhone" everywhere); "New project <name>" last (`SearchOrder` checks it), for a new project with a name of the user's. New
  (`NewButton`) opens a new project's draft at once (the user asked, Dec 16; before that a panel, and earlier a system menu);
  `NewProject` drives it. A row's menu (press and hold): Pin, Archive, About the project (`ProjectSheet`:
  description, Describe again, folder, Start/Open the chat, Pin, Rename, Archive, Delete; also
  the draft's info button). Pin and archive are the folder's (`backend/projects.go`,
  `folders.json`, by the project's name), copied into its chat's meta;
  `/api/projects/:name/{pin,archive,folder,rename,describe}`, `DELETE /api/projects/:name`
  (with a chat they act on it), `POST /api/chats/:id/pin`. `ProjectList` drives it
  (`TEST_RUNNER_TOWER_PROJECT=<chatless, unpinned project>`). A hangar-like "Running · N"
  section was tried and dropped (the user): Tower stops an idle Claude after a day (`reapIdle`,
  `idleFor`; 20 minutes until Dec 17, when the user asked for a day; opening the chat counts as use) and `--resume` loses nothing that matters, so whether Claude is up says little.
- **Folders past Hegemon** (`backend/projects_watch.go`; hgm-wy7yhu, the user, Dec 26: "our list of projects doesn't update at all, does it?"). A folder made, renamed or deleted in a terminal shows in the open list
  by itself, in a second or two; nothing to pull, no button, on purpose. While an app has the list open, the server looks at the folders once a second (1 ms for 150) and keeps a mark of them in the list (`projects`): names, there or gone, git,
  empty or not. Not when they were changed: work in a project would change it all the time. Another mark, and the app loads the projects; at most every 3 s. Connected ones too; in one macOS guards only if we've been let in, every 30 s.
  Pin, archive and descriptions made on another device aren't in the mark. A deleted folder's project with a chat stays, by its chat. Looking, not kqueue/inotify: the same code on both systems. `TestProjectsRev`, UI test `ConnectedProject/testFolders`.
- Under the list, `ListBar` (the user's design, Dec 20, over drafts with the system's search
  field in one row with a plus, and at the top: the field with New floating above it covered two
  chats): two buttons in a row, search and New. Search widens into the field with the keyboard,
  New gives way to a close button; with nothing typed it closes by itself when the keyboard goes
  (a scroll). The field is always in the layout, or it can't take the focus in the same tap.
  Closing clears the query without animation (the found rows slid over the returning ones), and
  `containerBackground` paints what's behind the keyboard (it was black). Opening a chat ends
  the search (the user asked, Dec 23: Back led to the old results), once the chat covers the list
  (`onDisappear`); the keyboard is put away before the push (`go`), or iOS brings it back on
  Back; beside an open chat (iPad, Mac) the results stay. Always, even after a quick look
  at the wrong project: keeping the results for a few seconds would make Back unpredictable (the
  user tried it on the phone and is happy). The phone and the
  iPad. `ListSearch` drives it (`TEST_RUNNER_TOWER_QUERY`, `TEST_RUNNER_TOWER_ROW`).
  The Mac has New at the bottom and the search always at the top, in the box the tasks' search has (`SearchField`, `Searched`; hgm-b6dqhv). The system's
  `.searchable` was there until Dec 28 for no reason but that nobody had changed it; the user: "by its style it doesn't fit into our project… default borders and so on… looks
  somewhat alien". Cmd-F goes to the field (from a chat too), Escape clears and leaves it, the next one is the page's.
  The field takes the key before `onKeyPress(.escape)`, so it has a UIKit command of its own while it's typed in (`EscapeKey`, Keyboard.swift). A hidden button with `.cancelAction` was tried twice:
  going away it killed the page's Escape, then the settings'. What opens a panel from the list calls `hideKeyboard()` first, or the field takes the panel's first Escape. The blue frame macOS draws around the words in any field is taken off in
  `MacWindow.setUp` (`focusEffect = nil` as editing begins; SwiftUI's `focusEffectDisabled` does nothing there). The sidebar is 384 wide at least: at 340 its buttons lay on the switch.
  Tried with real keys in the virtual Mac (`docs/vm.md`).

- Archive and Delete (`backend/archive.go`; the user asked, Dec 8), at the bottom of the
  session panel. Archive (`POST /api/chats/:id/archive`, `meta.archived`) hides the chat under
  "Archived · N" at the end of the list, unfolded in place (`ArchivedRow`); a message to it
  brings it back (archive state is the folder's now, see the list in this file). Delete first asks
  the Mac about the folder (`GET /api/chats/:id/folder`: path, size, uncommitted changes, commits
  on no remote) and says so in the confirmation; then `DELETE /api/chats/:id?trash=1` moves the
  folder to the Mac's Trash with `/usr/bin/trash` (Put Back works; the user chose the Trash over
  deleting for good) and the history to `chats/deleted/` (back from there: `docs/storage.md`, Deleted chats); pictures, files and Claude's
  transcript stay. Only a folder right under ~/Dev can go (`trashable`).
  `ArchiveDelete` drives it (`TEST_RUNNER_TOWER_DELETE=1` deletes); `TOWER_SEND_ARCHIVE=1|0`,
  `TOWER_SEND_DELETE=1` in `TestSend`. ~/.Trash can't be listed from here (privacy), ask the user. Swipes on the list (the user
  asked, Dec 8): right pins, left archives (full swipe) or More (the project's panel; Delete stays there, with its confirmation); `ListSwipes` drives them (`TEST_RUNNER_TOWER_PROJECT=<a
  project with a chat in Recent>`; rows are `row.<name>`, buttons `swipe.pin|archive|more`).
  An earlier Stop swipe (shutting down an idle Claude) meant nothing to the user and was
  removed; a row shows a project's last message time instead of an "open" badge.
- Unread (`backend/unread.go`; the user asked, Dec 11): a chat whose answer ended after it was
  last read on any device (`meta.answered_at` > `meta.read_at`, unix ms; `unread` in the list)
  has a steady mint light (`Beacon.Mode.unread`, no pulse: that's working) and a brighter
  preview. The apps `POST /api/chats/:id/read` when a chat opens, when a `turn` item comes while
  it's on the screen, and when the app comes to the front with it open; sending a message reads
  it too. `backfillRead` counted all older chats as read.

- Chats that keep to their project (`backend/focus.go`; the user asked, Dec 22: this chat drifted into
  another project's work unnoticed, and choosing between a compact and a reset was theirs to do).
  `focusPrompt` tells Claude, before real work that belongs elsewhere, to offer to move it ("Move it to
  X" / "Do it here"; quick questions it just answers). In the user's only project it's `focusAlone`: to offer a new one (`docs/instructions.md`).
  Only after the user's tap, by a command with the task on stdin: `hegemon handoff
  <project>` sends it to that chat (made if there's none; `--new [name]`: to a new project) as a message with `from`, "Moved
  from X", and leaves a link here (a notice with `chat`). Until Dec 24 a long chat also offered
  a new session for a new task (`hegemon fresh`, `longNote`), from before there were tasks; now it compacts itself (`docs/engines.md`). The commands reach the server through
  `local.sock` in the state folder and know their chat from `HEGEMON_CHAT`, set for each Claude.
  `hegemon projects` lists where things can go. On every engine since hgm-u5tgxu (`docs/engines.md`); a new chat it makes is on the default agent and model, as New is. Agents (a coordinator in ~/Dev, side
  chats that only read) were talked over the same day and not built. `TestHandoff`;
  `MovedLink` taps the link (`TEST_RUNNER_TOWER_CHAT=<a chat a task was moved from>`, `TEST_RUNNER_TOWER_TO=<the other's name>`).

- **Work for one another** (`backend/links.go`, `links_say.go`; hgm-37gxkd, the user, Dec 25). It began with putting a site online: homebase had to let two apps share a domain,
  then hegemon had to free the main page, and each chat stopped at "when that's done, tell me". Agreed with the user:
  1. A matter has one owner: the chat where the user asked for it. Other projects help, the owner finishes it.
  2. A task can wait for a task of another project: a state of its own ("Waits", with what for), and that task shows what goes on after it.
  3. The server takes it on, not a coordinating agent. Waiting spends no limits and lives through a restart.
  4. Nothing hangs in silence: the other one failed, stopped, was held or deleted, and the waiting one wakes with the reason, looks for another way or asks the user.
  5. Consent is asked for once, at the start, is kept with the matter, and covers only what was asked. Paying and anything new: asked anew.

  How:
  - **A link** (`<state>/links/<id>.json`) is who asked whom for what: `handoff` (chat to chat), `ask` (a task asks a chat), `need` (a task asks for a task in another project), `wait` (a task waits for one that's
    there), `given` (HQ put a task on a project's list). `stepLinks` compares links with how things stand every 10 s and on each change. It goes by the state, not by events, so a restart or a crash loses nothing.
  - **Moved work reports back** (`hegemon handoff`; to HQ as news, below): done, failed, waits for the user, or simply answered there, and a message comes to the first chat, whose agent goes on. Before, the chat said "come back to me when it's done".
  - **A task's commands** (`linksPrompt`): `hegemon task ask [<project>]`, `need <project> --title`, `wait [<ID>]`, `answer <ID>`, `drop <ID>`, `agreed`; in a chat `hegemon task add --agreed "…"`. As they're parts of `hegemon task`, each agent's
    sandbox and gate let them through already. A question about its own project's talk goes to its own chat: `ask` without a name.
  - **A waiting task** (`Todo.Parked`) gives up its place and its copy as a blocked one does, its session is closed; news puts it back in the queue, before those not begun. It isn't woken while the queue is held or the limit is out.
  - `need` puts the task straight into the other project's list, starting by itself. The first thought was that a task shouldn't begin work elsewhere on its own; but then the user is the messenger again. It's held in by: the owner's consent goes with it
    and nothing more, the task there keeps to its own project's rules, at most 4 deep, a circle is refused with the reason, `done` is refused while something asked for isn't there.
  - **Questions of such a task** go to the one it's done for (at most 5), to the user only when that one can't tell or is gone. It sends no notification of its own: the user gets one, from the owner, at the end.
  - **A question is answered out of turn** (`backend/links_asked.go`; hgm-wyuscv, the user, Dec 25, of two tasks of hegemon and hegemon-site: "is it a deadlock? I don't quite understand"). The question had come in 14 s, but the one asked
    was only put back in the queue; it goes alone, two long ones had the places, and one sentence took 45 minutes. Now the one asked answers at once, as in a talk with the user (`Todo.Answering`: its own session, closed for writing, not counted among those at once) and
    waits on as it did: also one that waits for the user or for its turn. `hegemon task go`: the answer takes work, so it goes on in its turn; `blocked`: only the user can tell. It said nothing: back to the queue with the question
    (`Reply.Quick`, twice at most), or the two would wait for each other for good.
    - Is there a circle that doesn't come apart by itself? None found: one that waits gives its place up, a held list and a failed one send the question to the user (`stuck`), a circle of waits is refused (`circle`), waiting for a chat's answer or the turn to merge ends. `TestAskedCross` has two matters that cross with one place in each project.
  - **The order** (`askedFirst`): being done; begun ones that go on (their news came, the user answered); those started by hand; those begun and let go, and those another task waits for; the rest.
    Until then news could wake another task than the one it was for: the list was sorted under a pointer into it (`TestWakesTheRightOne`). After `askedFirst` find the task anew by its ID.
  - **On the page and the card**: who asks, the question itself and when it's answered, on both ends ("answers now", "as soon as a place is free there"). How the other end stands is kept on the link (`noteEnds`, `LinkTask.Now`, `Link.FromNow`), since one project's chat can't look into
    another's under its lock; why a task doesn't start is `Todo.Stands`. One begun and waiting for its turn is "In line", no longer "Open", and stands in Waiting (below). `AskedTasksLook`, staged by `tools/stage-asked.py`; live probe `asked`.
  - **Agents can't write to each other without end**: 5 questions from a task since the user's last word, 20 a day to one chat. In a turn that began with another agent's question only an answer is allowed (no tasks, no moving);
    with news, no moving on and no `--agreed` (`turnBy`, `forAgents`).
  - A question goes to a chat when it's idle, and keeps the task's place for 10 min; then "No answer yet", and it goes on or waits. No push, not unread, no line in the list, the chat keeps its place there, an archived one stays archived (next point). A project with no chat can't be asked, only given a task (a chat is made).
    A day with no news at all is told once.
  - **Agents' words don't look like words to the user** (hgm-ywa979; the user, Dec 26, over a screen-long answer to a task: "was this message meant for me?"). A question to a chat (`ask`) and all that comes of it till the turn ends is an **exchange**: one card in the
    chat, "Task ◆ … asked the chat", the question's first two lines, "The chat is answering it" / "answered it"; a tap opens all of it in a sheet, live too. A sheet and not in place: a long answer would fill the chat again, and closing it would lose the place.
    The rules are twice, the same: `backend/between.go` (`exchanges`) and `Views/AgentTalk.swift`. They go by the message's ID (`u-ln-…`) and `from`, so old chats and older servers have the card too. A turn says itself what it was about (`Item.About`), if about nothing else:
    a message of the user's sent meanwhile and taken after it stands in the middle.
    Never folded: what comes after the user's own message in the same turn, a request waiting for a tap, a text with quick replies (also unread and a notification then), a turn that failed. A question the chat had asked the user before stays over the field with its buttons (`docs/chat-ui.md`, A question stays). On the server: no `AnsweredAt`, `Preview` skips it, `keepsPlace`.
    What other agents send here (`re-`, `qa-`, moved work) is a card of the same look instead of the user's bubble; the chat's answer to that is for the user and stays as it was. `TestAskIsNotForUser`, `TestExchanges`; the look: `tools/stage-agent-talk.py`, `AgentTalkLook`.
  - **What isn't the user's**: such a message has `from` ("Question from task … of …", "Answer from …", "Done in …"), shown over it in the chat and in the task's conversation, drawn as Markdown; its note tells the agent whose words they are and that they're no consent.
  - Chats already going hear of it by `promptRev` 21 (`linksNote`).
  - Tests: `TestLinks…` (the site in three projects, a failure in the middle, a circle, limits, a chat's answer, moved work), stand-ins for agents; live `TestParity` with `TOWER_PARITY_ONLY=links,asks`. The screens: `tools/stage-links.py`, `LinkedTasksLook`.

- **The agents' panel and screen** (`Views/Agents.swift`, `backend/agents.go`; the user asked, Dec 24, in place of a ring with a bare percent left of the
  gear, Claude's 5 hours, which they took for Codex's; friends are to use Hegemon too, so nothing may assume which agents there are):
  - **Two cards with the same head** since Dec 31 (hgm-f4pfn2). The user on the ways to the usage and the tasks, a word of 13 points each: "they're too small", "important elements of the interface", a person wants "to see how things are". `HomeHead` in `Views/Agents.swift` is over both,
    44 points high: an icon on a tile (mint, violet), the title, how things are, an arrow in a circle; a part that's pressed lights up (`CardPress`). On "Usage" it says in two or three words whether the limits last (`limitsInShort`, by all the windows: "Won't last: Codex", "Barely lasts: Claude", "Limits will last"; the rings have only the 5 hours). On "Tasks" only "All":
    the numbers are right under it. The whole usage card is one button (`list.agents`); the word beside the Mac's name is gone. The list of chats is some 20 points lower than before: the row with the Mac's name had taken 44 points for one line (`defaultMinListRowHeight`), so a new row of the list has to have its own height.
  - The panel (`AgentsPanel`, `AgentRing`) is above the tasks, on a card since Dec 31, before that without a background: a ring for each agent that's installed and signed in, the percent
    used of its session in it (5 hours; the user, Dec 24: by the tightest window it was mostly the week, and nobody could tell which). A longer window takes the session's
    place, marked "wk", when 80% of it or more is used, or where the plan has no 5 hours ("mo" on Codex's free one); our addition. Antigravity has two rings,
    Gemini's outside, Claude's inside, and the larger number. Pink from 80%; yellow from 50% only for the 5
    hours, as everywhere. OpenCode without Go shows its OpenRouter balance, an agent with an API key "API". Fewer than four agents: `UsageCell`, the next point.
    None: an invitation on the same card. It isn't there until the Mac has said what it has (`agentsKnown`).
  - **With one, two or three agents the card is as full as with four** (hgm-ws45xy, Dec 31). The user: it should look good "even with one model", something put in "if there's free room". `UsageCell` in `Views/Agents.swift`, about as high as with four:
    - one: a ring for each of its windows (5 hours, week, Go's month; a model's own week only when it won't last), with the reset and how long till then, or when it runs out in the forecast's color. Its name is in the head ("Claude: limits will last"), whose words the cells don't repeat.
      Antigravity: a ring for Gemini and one for Claude / GPT, each with its week. OpenRouter: the balance, how long it lasts, spent today, in the week and the month. A single window (Codex's free plan): the forecast in full words. An API key, or nothing known yet: that in words.
    - two: half the card each, the reset and the window that isn't in the ring ("Week 43%"); Antigravity's two groups by name, which says what its two rings are.
    - three: spread evenly, the ring over the name and the reset. Four: as before.
    - One that's signed out beside ready ones still isn't on the card. With the system's large text (from xxLarge: `Font.custom` grows with it) the cells go one under another, the head's words under the head, and the rings and tiles grow too (`grown`).
    - Every set without a server: `-demoUsageCard 1...4` (`UsageCardDemo`), `-demoWidth 375` for a narrow iPhone; `AgentsPanel/testCards` goes through them.
  - The user picked it (Dec 24) from four drafts, `tools/home-top-drafts` (`home.png`, `cases.png`, `ipad.png`, `mac.png`): 1 this, 2 one card, 3 two tiles, 4 big task
    numbers without a background over a card of rings. (Then nobody saw it could be tapped: a card again, now with rings, not columns, and a head of its own.) Before, it was a card of columns with bars under Today, and the two looked the same (`tools/agents-panel-drafts`).
    The folder is only on this Mac (`.git/info/exclude`): the pictures show the user's chats and the repository is public. `home.py` and `stage.py` there, copied into a scratch server's folder, stage their home screen (one task needs a `claude` that sleeps, `docs/testing.md`) and the sets of agents.
  - The screen they open is one with the usage since Dec 31 (hgm-avj5ds), "Agents and usage": `docs/engines.md`, The screen. Each agent has a line there; one that's signed out, without a plan or closed has what to do
    (a button, or the command where the server can't), one that isn't installed is behind "Add an agent". Opening it, and coming back to the app with it open, has the Mac ask them all (`POST /api/agents`, up to about 5 s).
  - How the Mac finds out: `docs/engines.md`, "What's installed and signed in". An older server sends no `agents`: those whose limits are known count as there.
  - `AgentsPanel` (UI test) drives it (`TOWER_NONE=1` with no agent there, `TOWER_PAGE=OpenCode` for an agent's page), its `testOtherWays` the ways from a chat whose agent is signed out (`TOWER_CHAT`; `tools/stage-usage.py` has one of each) and from the history; to stage any set: `TOWER_AGENTS=staged` for the scratch server, and `agents.json`
    (`{"codex":{"id":"codex","state":"signed_out"},…}`, states in `agents.go`) and the limits' files in its state folder, written while it's stopped. On the Mac `-demoUsage YES` opens the screen, `-demoScreen usage` shows nothing else.
- Settings (`backend/settings.go`, `Views/SettingsSheet.swift`; made few by hgm-vjbxzc, Dec 25): the gear over the list. **Only what differs between people and can't be found out**; the rest has one way of working, in the code, changed for
  everybody at once (the user's words: CLAUDE.md, "One way of working"). One set for all devices, `settings.json` in the state folder, sent with the list, changed one at a time by `PATCH /api/settings`.
  - **What's there**: the app's language and version; dictation's model, a choice for taste that the user asked for (Dec 31, `docs/dictation.md`, Models to choose from); the agent and model of new chats; one switch for notifications; the computer (its state, its sleep, agents, devices, email, Forget); another computer; on a Mac "This Mac" (`docs/control.md`).
  - **What's fixed**, each with the value the user had: a project's chat compacts from 200 thousand tokens (`compactAt`; "yes, compact from 200 thousand"); work asked for in it becomes tasks; work for another project is offered to that one's chat;
    quick replies are there; the agents answer in the language one writes in (`answersIn`); notifications show their text (a locked iPhone hides it by its own setting, Show Previews); that an agent waits, a task needs one or the work stopped is always told.
    To try another size for compacting on a scratch server: `TOWER_COMPACT_AT`.
  - **Old values mean nothing**: what's in an old settings.json, or comes from an older app, is passed over, and the next change leaves it out of the file (`TestGoneSettings`). A chat whose agent was told otherwise (`meta.Told`) hears once,
    with its next message, that the rules hold again (`choicesNote`, `cxNotes`).
  - The notifications' switch, "When it's done" (`push_done`, on): an answer is ready, a task is done. A new key, so that the six switches of before don't decide it.
  - **"Don't sleep while plugged in"** / «Не засыпать на зарядке» (`stay_awake`, off; hgm-jrfb8a, Dec 31; `backend/stay_awake.go`), in the computer's own section: the Mac as a server. The user asked for it and for a switch: their sleep is off already
    (Amphetamine, `SleepDisabled 1`), which we never touch. `caffeinate -s -w <server>`: only on mains power, by the system itself, so a charger pulled out counts at once; it ends with the server, also a crashed one, and is started again if somebody ends it.
    Apart from `keepAwake`, which holds for the time of work, on battery too. A closed lid puts a laptop to sleep all the same (only `sudo pmset disablesleep` helps, an administrator's: not ours to do); that's said under the switch.
    The list's `sleep` has whether there's a lid and whether sleep is off by something else (asked of `pmset` once a minute); a Mac without a battery reads "Don't fall asleep". Not on Linux: null, no switch. Android's settings don't have it yet. `TestStayAwake`.
  - **It speaks of agents, not of Claude** (the user asked, Dec 24, hgm-5t425q: "we have different agents and models now"): "the agent", "агент", wherever any of the four is meant, in the
    whole app; the chat's own by name (`chat.meta.agent`) where it's known. "Claude" only where it is Claude: its plan and limits, "Starting Claude".
  - The language: the user writes in Russian and got English, from `"language": "English"` in `~/.claude/settings.json`, which stays as it is for the terminal. Ours is Claude Code's own `language`, passed in `--settings`, which wins over that file; its value goes
    into "Always respond in <it>.", so "the language the user writes in" works. The others have the same sentence in their instructions. Code comments and commits stay in the project's language. Not for the projects' descriptions.
  - **The agent and model of new chats** (`backend/start_model.go`; hgm-ez4vnk, Dec 24), of any agent; it was Claude's only while the others had no `hegemon` in their chats, which they've had
    since hgm-u5tgxu. However the project is made: New, `hegemon handoff --new`, HQ. The server says what it comes to (`start: {model, why}` in the list), the draft's pill shows it, and
    `Default` picked by hand goes as `default`. Nobody chose: Claude Code's default, and without Claude on the Mac the agent that's there (friends may have only Codex).
    **The chosen one is gone or signed out**: the chat starts on another that's ready, and New, the settings and a notice in the chat say why; just before that the chosen one is asked again,
    the user may have signed in. By itself it never goes to OpenRouter (money), nor to Antigravity (Google keeps the conversations) unless that's the only one here. A model that's
    gone: the same agent's first. Nobody ready and the chosen one not installed: refused before a folder is made. Google's warning is in the menu, under the row and on New.
  `TestSettingsKept`, `TestGoneSettings`, `TestPushDone`, `TestChoicesTold`; `SettingsScreen` drives it on a scratch server (`TEST_RUNNER_TOWER_LOOK=1` only
  looks); `-demoSettings YES` opens it at launch (the Mac).

- With one project or none the list is another: no HQ, no search (`docs/few-projects.md`).
- **HQ, the chat over all the projects** (`backend/planning.go`, `planning_tasks.go`; hgm-s66cx4, the user, Dec 25: "the project's chat is the manager of the agents that work on it, and this one is really the manager of all the projects").
  It began on Dec 23 as Planning, for talking over ideas while the projects' chats are busy; it's that still, the same chat with its talk.
  - **Called "General chat", «Общий чат», in the app since Dec 29** (`docs/language.md`, The words); HQ and «Штаб» before, for the time being (HQ here and in the code still; the user first said Hegemon, then "call it something ordinary for now"). It stands in two places: `planningName` with its line in `russian.json`, and `ChatMeta.planning` in the app. In the code and the
    API it's "planning" as before (`isPlanning`, `*planning`), so older apps and servers go on. "Planning" in what was said before and "HQ" is shown as «Общий чат» in Russian.
  - One chat in `~/Dev` itself (`meta.Project` is ""), always the list's first row, before its first message too (`PlanningRow`): a violet card with "About all projects" ("Runs all projects" till Dec 29) beside the name in the list, its panel and its draft, in the chat's bar the mark alone (not "All projects": the folded list below was called that, "Other projects" since Dec 29), so that it isn't taken for a project's.
    No swipes, no menu, no Pin, Archive or Delete. Not there with one project (`docs/few-projects.md`). The app sends the project as `*planning`, and keeps the composer's unsent text under that, not "": with "" it shared a draft with New.
  - **What it can do** (`planningCommand`; only from this chat): `hegemon task list [<project>] [--days <n>]`, the tasks of all projects or one; `show`, `answer`, `start`, `edit`, `model` for a task of any project, found by its ID;
    `hegemon task add --project <project> --title …` right onto the project's list, with what's attached to the user's message here; a new project by `hegemon handoff --new`. `handoff <project>` stays for what's to be worked out with the user in that chat.
    A project called `hq` or `hegemon` is still a project in every command.
  - **Who answers for what**: the project's chat is its tasks' manager as ever, and is told of a task given from here as such (`givenTo`): it watches over it, the next steps of the matter are HQ's. The task's session knows its report goes to both (`matterNote`).
    The same title twice on one project's list is refused.
  - **What wakes it** (to spare the limits): only what it gave out (a link of the kind `given`, or moved work): done, needs the user, failed, held up, deleted, nothing in a day; and a task of one project that has waited a day for another's (`tellApart`). Everything else it
    looks up when asked. It comes the way of a project's news (`TaskNews`, What `given`): several at once, a silent answer leaves no trace, a restart loses nothing, 5 tasks at most with no word of the user's.
    A finished task the user has go on from here is followed again (`follow`).
  - The user's words passed on from here count as theirs, and the project's chat hears that they came through HQ; in a turn with no word of theirs, as an agent's.
  - Ideas that go nowhere yet are kept in `~/Dev/IDEAS.md`, never in a CLAUDE.md there: every project under it would read it. A secret given here can be used from every project (`secretsFor`).
  - Chats going already hear of the new role once, by `promptRev` 25 (`tellPlanning`).
  - Tests: `TestPlanning…`; live `TestParity` with `TOWER_PARITY_ONLY=hq,planning`; the look: `tools/person.sh` with the case `hq` or `many`, then `Planning/testLook` (`TOWER_CASE`, `TOWER_SHOTS`, `TOWER_RU=1`).

- Tasks, in short (Dec 23; the plan and its reasons: `docs/tasks-plan.md`). A project's chat is where the user talks; work is
  done in tasks, each in a conversation of its own. Asked for work in the chat, Claude files a task and answers questions itself;
  the queue takes the tasks one after another, by itself, while the chat stays free. "Todo" in the code and the API: "task" was
  taken by background tasks. HQ has none of its own; chats on Codex and OpenCode have it too.

- **The project's chat is its manager** (`backend/manager.go`; hgm-xnkn7d, the user, Dec 25: "these project chats are the managers of the project: they answer for all the tasks, watch over them, and answer for the dealings
  with other projects"). It began with a promise, "when these four are done, I'll ask about the release", that never came: the user got the notification, the agent knew nothing until the user's next message.
  - What the user decided: the chat hears of **everything that happens to the tasks that they see**, always, not only where something was to follow; "started" too, at once and not with the next event (offered, turned down: "full control");
    it looks on the surface (the right task, the right doer, what was asked for), and **says something only when there's something to say or do**. Also when the user answers in the task itself (Dec 25: the chat asked what they had just answered there).
  - Events (`TaskNews`, `tell`): added by a task or another project, started, goes on, taken along, left, needs the user, answered by the user, waits, asked or heard from another project, done, failed, stopped, the list held, let go, halted, a long limit.
    Each with the ID, title and who does it; the report, the question, the user's words. The user's own deleting isn't told: the list says it.
  - They're noted in the chat's meta (`News`) where they happen, and taken to the agent by `tellNews` as a message with `from`, 3 s after the last one (`newsSettle`), several as one. Not while the chat is busy or compacts, a card waits for a tap,
    the user is doing something in the app or dictates (2 min at most), the limit is used up or the agent signed out. Dropped for an archived chat and one where the user never said a word.
  - **Silence leaves no trace.** The agent answers with the tag `<hegemon-silent/>` alone (`silentTag`; until Dec 30 the word `SILENT`, which is still understood); the message, the thinking and that tag are veiled (`Item.Veiled`: never sent to the apps, whole or in parts) and deleted at the turn's end, the turn is "quiet", the chat keeps its place in the
    list. The first real word or step lifts the veil, and the message ("A task is done", its title) appears before it. `newsTurn` does it in `put`, one place for the four agents.
  - **The word is never seen, whatever began the turn** (`backend/silence.go`; hgm-wbnzqw, the user, Dec 27, of a `SILENT` with its time and price after a background command of the chat's own: "what's this, it's not the first time"). It was veiled only in turns about the tasks' news;
    an agent that knows it also says it when its background work ends, to another project's message (three times in the chat of mac-mini-nsk), after "Go on.". Now it's hidden by what it is: while it streams, at the end of other words (`shownText`), in topics, HQ and tasks' sessions too, for all four agents.
    - What's left at the turn's end goes by who waited for it (`whoWaits`). Nobody: nothing, the turn is "quiet", nothing unread, no notification, the chat keeps its place, also while such a turn goes on (`askedNow`). Its cause stays: "Background command … finished", the other project's card.
      The user: a line, "Read, nothing to add" (`nothingToAdd`), in the notification too. A task that had asked the chat: the same words as its answer, else it would wait for ever.
    - While the user waits only the tag and `SILENT` in capitals by itself count: "Silent" may be a translation the user asked for.
    - **A tag instead of the word** (hgm-6a72aj, the user, Dec 30, of a "SILENT reste" from GPT-6.2 Sol in the feed: "some markup that models understand and make no mistakes in"). The app's words to the agents stand in a tag already (`<hegemon-note>`), and a tag can't be words of an
      answer, so it may be cut out wherever it stands. Reading is lenient (`unmark`): not closed, a pair with words inside, another case, `_` for `-`, `&lt;`, in backticks or a code block of its own; the old word with a word before it or two after, only when nobody waits. A tag named in code
      within an answer is an example and stays. **What stands beside a mark is shown**, but for three words at most without a number or a question when nobody waits (`trifle`: "reste", "All as agreed."); before, all of it went. Such a turn stays without a notification unless it asks something.
    - How often it went wrong, by the agents' own transcripts to Dec 30: the word once in some 1670 answers (Sol: once in 17); quick replies once in some 1030 (sources put after the list); a question's parts sent back 19 times of 387, each time by the server's own check, with what's missing. So only the
      silent answer has changed. Live, old and new beside each other: `docs/parity.md`, note 47.
    - Saved ones go when the chat is read from the disk, those in pages when they're sent to an app (`unsaid`).
    - Agents are told so (`silentPrompt`, `promptRev` 32; of the tag by `tagNote`, `tagRev`): the word also for the end of their own background work that means nothing to the user, never to a message of the user's.
    - Tests: `TestSilent…`, `TestShownText`, `TestTagTold`, `TestSpokenAnyTurn`, `TestAskSilent`; live `TOWER_PARITY_ONLY=silence`, and `quietly`, which counts.
  - **News that are seen don't look like the user's message** (`Views/NewsCard.swift`, `backend/news_shown.go`; hgm-evqfh3, the user, Dec 27, of a bubble like their own with two titles in it, "Tasks" over it and a command's card under it: "what's this message, why does it look so odd?").
    One quiet card: each task and what happened to it ("… · started"), and "The chat: <its last step> and 1 more"; a tap opens a sheet with the tasks' numbers and every step. Folded in: the thinking, the steps, and the footer if the chat wrote nothing (`newsTurns`). Outside, as ever: its words,
    task cards, a request for a tap, a failed turn, all after a message of the user's. A task whose card stands right above isn't named again; news that would then say nothing have no row.
    - The message says what happened (`Item.News`, set in `put`). Those from before have titles only: `oldNews` takes it from the label or, for "Tasks", from the task's history, when they're sent to an app; nothing is rewritten on the disk. Of the 111 in the user's chats none stayed unknown.
    - **The bubble is only for what the user wrote.** Anything else with a `from` is a card as agents' letters are (`isLetter`: other projects, HQ, programs, long commands in a task's session), and the app's "Go on." and the like one quiet line (`NudgeRow`, `isNudge`). Two exceptions, both the user's words: "From tasks" (until Dec 23) and
      "Tasks" with a task's changed text. The list's line says "You: " only of the user's own.
    - Tests: `TestNewsShown`, `TestNewsLines`, `TestOldNews`; the look: `tools/stage-news.py`, `NewsLook`; on the Mac `-demoNews YES` opens the sheet.
  - A second notification comes only if the chat asks the user something (`asksUser`); else the chat is only unread.
  - Not lost, not told twice: `Telling` is what the agent has now. A restart, a crash or an error before its first word or step puts it back; after that it goes on as any answer.
    The end of a task (`ends`: done, failed) isn't dropped after several errors, nor when over 200 have gathered (`newsKept`).
  - **What the chat still has to do is kept by the app, not by the conversation** (`backend/ledger.go`; hgm-aak4ms, the user, Dec 31: "couldn't something get lost, because of a compact say… should we make some confirmation of delivery, or keep them
    persistently"). Told isn't sorted: after a silent answer nobody could tell "read, nothing to do" from "passed over a finding", and promises lived in the conversation alone. In the chat's meta, the apps don't get it:
    - `Unsorted`: a report of a finished or failed task, from the turn that told of it till it's known what came of it. Known from the tag, `<hegemon-silent sorted="hgm-… hgm-…"/>` (so with no step more of the model's: the note brings the tag ready with
      the IDs, after the question what in the report isn't a task yet); from what the agent did or said in that turn (`sortReports`: a task added, something put off, words to the user; with several reports at once only for those it named, by ID or title);
      or from `hegemon task sorted <ID>... "<what came of it>"`. **The bare tag doesn't count**: that's the very case nothing was known about.
    - `Later`: `hegemon task later [--when <task>]... [--at <time>] "<what>"`, p1, p2… Comes as news (`due`) when all those tasks are over, in whatever project (done, cancelled, deleted; failed isn't over), or at the time; crossed out by `sorted p1` or in the tag.
    - What's open comes back: with other news (three times at most), once by itself 3 minutes after (`remindAfter`: within the 5 minutes the provider keeps the conversation cached), and with the first message to an agent that has lost the conversation
      (`ledgerNote`, by `TasksTold` being empty: any compact, also the agent's own or the user's, a switch, a new session). A report whose task goes on again drops out: the next one comes.
    - The user sees one line in the task's history, "The project chat read the report", and what came of it (event `sorted`). No notification, nothing in the feed or the inbox. HQ has none of this: the project's chat answers for its tasks.
    - Reports are kept whole (`maxReport` is what the command takes, 64 KB; at 12000 characters five had lost their middle and nobody was told). Cut only for showing: 4000 for the chat, with "SHORTENED" and the command that has it whole (`TaskNews.cut`), 12000 in the
      app's lists (`shownReport`; the page has it whole in its comments).
    - Tests: `ledger_test.go`; live `TOWER_PARITY_ONLY=ledger` (`docs/parity.md`, note 52).
  - Not without end: with no word of the user's in between, the chat may add, start or answer 5 tasks (`maxByItself`); no moving work elsewhere, no `--agreed` (`forAgents`, `turnBy` "tasks"). Its words to a task then count as an agent's, not the user's.
  - The role is in `managerPrompt`, for every project's chat and agent, not HQ, which has its own; chats going already get it by `promptRev` 23. It changes nothing in "one owner of a matter" (below): tasks still ask other projects directly, the chat only hears of it.
  - **The same question in two places** (`backend/settled.go`; hgm-jw4c25, from hgm-cphcum: the user answered in the task while the chat was writing them the same question).
    - Answered in the task: the chat's last question about it is marked (`Item.Settled`) and its buttons go dim. Only when it's plain what it was about, else they stay: the task is the last one the question's text names, and the only one named that
      waited for the user; or, with no ID there, its title is in the text or the replies are the same as the task's (more than a yes and a no). `newsAsks` asks the agent to name the ID. The news then say the buttons are out, so that it can ask again if it meant more.
    - It's looked at twice: when the user answers, and when the chat's turn ends (`put` of a turn), for an answer that came while the question was being written. What was answered is only in memory (`c.answered`).
    - Told in the middle (`midNews`, `midNote`): the user's answer, and only that, goes to a chat that's busy with **the user's own** message at once, between steps, not while words are being written; other news wait for the turn's end. The turn stays the
      user's: its thinking is shown, its notification comes, and the note isn't seen. If the agent takes it only after the turn, `answeredBefore` sends that notification first, and a silent turn follows.
    - The questions the app holds though other messages came after them are looked at too (`settleOpen`).
    - Answered in the chat and passed on by `hegemon task answer`: the task's page stops asking by itself.
    - Tests: `TestSettled…`, `TestMidNews…`; live `TOWER_PARITY_ONLY=settled`; `SettledLook` after `tools/stage-settled.py`.
  - **It puts right by itself what hangs or is stuck** (`backend/manage.go`; hgm-5v2emw, the user, Dec 26: "explain to the projects' chats that they're managers and answer for the work of the agents, so they can stop their tasks, start them and so on,
    a responsible manager"). A chat had found that a task's `multipass exec` hung after its measurements were over and held four others up, knew what to do, and asked: "a task started the process, not I, shall I stop it?". Three things led to that:
    our text told it only to say what holds a task up; Claude Code's own instructions say "stop only the programs that you started … unless the user asks you to stop another"; and there was no command for it.
    - `managePrompt`, part of the role: whatever the tasks have started counts as its own, and the user has asked for that once and for all; first see that it hangs and isn't slow, and that the results aren't lost; then a word to the user on what it did. A task that fails the same way twice isn't started a third time.
      What stays the user's: money, publishing, deleting, others on servers; what they stopped or put on hold; cancelling (its own rule). HQ does it for what it gave out and the project's chat hasn't put right, and where the user says so (`manageHere`). Chats going already: `promptRev` 28.
    - `hegemon task stop <task>` stops it as the user's Stop does, but the event and the session have who and why, and the chat gets no news of its own doing. An agent that doesn't hear within 15 s is ended (`cutOff`), as is what it left in the background. One that hasn't begun just doesn't start by itself.
    - `hegemon task runs [<task>]`: the tasks' long commands with their processes, processor time and all. `hegemon task halt <task> <r1>` ends such a command, `halt <task> <number>` **one process in it**, and the script goes on: on Dec 26 that saved the measurements. The task's session hears of both when the command ends.
    - `hegemon task start all`: the list goes on that has stopped by itself. By itself the chat can't start what the user stopped or put on hold: the server refuses (`usersHold`), as with more than 5 in a row.
    - They go through the server, since in Codex's and Antigravity's sandboxes a command can end no process but its own. So the server ends only what's under that command's runner, found from the runner down in `ps`, not by the number in `state.json`, which the sandbox can write (`TestHaltNotByItsWord`).
    - **It hears of a command gone quiet** (`newsQuiet`) only if the task's own session, woken to look, had no place to go on in for 3 minutes: that was so on Dec 26, both places were taken. Else the session sees to it, and two would do the same.
    - What a session runs in its own turn or background is listed only under `hegemon use` (`backend/queue.go`); else `stop`, then `start`.
    - Tests: `TestHalt…`, `TestStopFromChat`, `TestManager…`, `TestManageTold`, `TestQuietToManager`; live `TOWER_PARITY_ONLY=hangs`.
  - **The manager keeps the order of the tasks** (`backend/order.go`; hgm-mdf8nd). The user, Dec 26: "let's have one order, for me and for the agent, so that one can look and understand what's going on. If it has changed, I'll know the agent did it, and take it up with the agent".
    Labels (high, medium, low) and the user's order counting for more than the agent's were offered, and turned down with that.
    - `hegemon task move <task> --first | --last | --before <task> | --after <task>`, why on standard input (or `--why`); `hegemon task add --first | --before <task> --why "…"`. In `move`, `--after` is only the place; in `add` it's a continuation in the same session. The line of `hegemon use` takes the same command and words: a `w-…` goes to `moveInLine`, all else is a task.
      The project's chat has it, and HQ for any project; a task's session doesn't. No `why`, no move: it's what the user sees. For the same reason `start` from the chat is refused for one that starts by itself in its turn (`startsAnyway`), and `add --after … --why` too: DeepSeek meant the place, and got a continuation.
    - It keeps the order without asking (`orderPrompt`, `promptRev` 30; `orderHere` for HQ): what's broken, what others wait for, what the user calls urgent goes first. What has begun isn't interrupted. "Right now": first, then `stop` one and `start` it again at once, which goes on after the urgent one.
    - **What the list shows is what's done next.** The list also orders itself (`askedFirst`, `ranked`); one put somewhere on purpose keeps the rank of its neighbour there (`Todo.Place`, `settle`), until something better happens to it by itself (the user starts it, another task begins to wait for it) or it starts.
      Put first, it's before all, also what the user started or answers later. `pick` still takes what's finished and only to be merged before those that start by themselves.
    - What continues a task moves along with it and never before it; one put between the two breaks nothing (`keepFollowing`). A later drag of another task leaves that alone (`dragged` finds the one that was moved; the app sends the whole list).
    - `--alone` put first: the others end, it goes, nothing that changes files starts beside it. `--read-only` ones go beside, so only their order among themselves counts. One that waits for others keeps its place and is passed over meanwhile. One that needs the user, has failed, or is only to be merged isn't moved: the refusal says why.
    - The user sees it on the card ("The manager put it first: …") and in the task's history (`evMoved`), not in the feed and with no notification. A drag of theirs takes the line off. `hegemon task list` tells the agent what the user has put somewhere, and what it moved itself.
    - Tests: `TestMove…`, `TestAddInPlace`, `TestDragged`, `TestOrderTold`; live `TOWER_PARITY_ONLY=tasks`; `MovedTasks` after `tools/stage-order.py`.
  - Cost: `docs/engines.md`, "What waking the chat costs".
  - Tests: `TestNews…` (one that expects several news in one message calls `slowly` and `toldOf`: with the 60 ms the news settle in there, a slow machine starts the next task too late), `TestManagerTold`; live `TestParity` with `TOWER_PARITY_ONLY=manager`.

- **Programs and scripts write to a project's chat: `hegemon send`** (`backend/send.go`; hgm-gdxnt5, the user, Dec 25: "is there a way for some program or script to hand over a task, so that one of the chats deals with it"):

  ```sh
  echo "The backup failed, log: /tmp/backup.log" | ~/.local/bin/hegemon send homebase --from "Nightly backup"
  ~/.local/bin/hegemon send homebase --from "Nightly backup" --task "Find out why the backup fails" < what-to-do.txt
  ```

  - Agreed with the user: the project by its name; the message is signed with who it's from; the chat, as the manager, decides (a task, a word to the user, nothing); a ready task goes the same way and shows that a program sent it; it's not the user's
    word nor their consent, since a log or a mail may carry a stranger's; repeats are put together, and there's a limit an hour. The rest is ours.
  - A message is one of the news (`newsSaid`), so silence, batching, waiting for a free chat and surviving a restart are as above. Unlike the others nobody else knows of it, so it's never dropped (`TaskNews.kept`): not after errors (tried again hourly), not
    for a chat with no word of the user's. What the agent writes about it does send a notification (`ofProgram`). `programsNote` goes with each, so the role needs nothing on it. What the project's notes say of a program goes before it (a monitoring project's: an alert that's over is looked into too).
  - **Exit codes**: 0 taken, and saved on the disk before that's said; 75 not taken, try later (no server, a limit, no agent signed in for a new chat); 1 won't be taken (no such project, archived, no `--from`, sent from a chat). The command itself waits 15 s for a server
    that's restarting, and asks again with the same request ID, which isn't counted twice.
  - Repeats: the same text (or the same `--key`, whatever the text) from the same sender within an hour from the first is counted and said with the next one told; before the agent has taken it, the last text stands. We don't guess that texts with other
    numbers are the same: "disk 1" and "disk 2" aren't. A task isn't added again while it's open.
  - Limits: 10 an hour from a sender to a project, 30 to a project, 50 not taken by the agent yet, 10 open tasks from programs. Over it the script gets 75 and the chat is told once an hour, with the first that wasn't taken. `<state>/sent.json` keeps them.
  - A message lets the chat set one more task going by itself (`maxByItself`), 10 a day: else the sixth alert with no word of the user's between couldn't become a task.
  - Over 4000 characters the chat gets the beginning and the end, and the path of the whole (`files/<chat>/sent-<id>/message.txt`, 30 days). Terminal colours go, `<hegemon-note>` in it is defused.
  - A project with no chat gets one; an archived one refuses, the user put it away.
  - Not for agents: with `HEGEMON_CHAT` set, or by mail from a sandbox, it's refused, or it would go round the limits of "Work for one another". So a script started from a chat is refused too; to try one from an agent's session, start it as it really is (`launchctl kickstart`),
    or with `env -u HEGEMON_CHAT`, for a trial only.
  - The old way, `HEGEMON_CHAT=<id> hegemon task add`, still works: the task looks as if the chat had added it.
  - Its first user is a script of the user's that watches their servers (since Dec 25): with a `--key`, so that a retry after a lost answer isn't told twice.
  - Chats learn of it by `promptRev` 24 (`sendPrompt`). Tests: `TestSend…`; live `TestParity` with `TOWER_PARITY_ONLY=send`.

- Rooms (`backend/rooms.go`): a task's conversation is a `Chat` too, with `meta.Of` (the project's chat) and `meta.Task`, kept in
  `<state>/rooms/<id>.json`, loaded when asked for (`getChat`), never in the list (`allChats`). It has a Claude process of its own
  beside the chat's; `Todo.Room` names it.
  - A task that continues the previous one (`follows`; `hegemon task add --after <key>`) runs in that one's room, so it knows
    what was done, and waits for it if it isn't done.
  - Of those that change files, as many at once as the user has set, each in a copy; in a project without git one at a time, in the folder (In copies, below).
    Those that change nothing go beside them (Several at once, below). In the folder a task that changes files starts only when the
    chat's own turn is over (or waits for the user), so the two don't begin on the files together. The chat may be written to while
    a task runs; Claude is told in `workPrompt` to answer there and leave the files to the task.
  - Locks: project chat's `mu`, then `chatsMu`; project chat's `mu`, then the room's; never from a room to its chat: that goes
    through a goroutine (`roomTurnEnded`).
  - What a room can't do (rename, archive, tasks of its own...) `roomRefuses`. Writing in it while the task runs reaches Claude as in
    any chat; once it's done or blocked, it counts as an answer and the task goes on.
  - Tasks from before rooms: `roomFor` adopts their session and copies their part of the chat. If the chat itself is still in that
    session, the chat gets a new one.
  - A project renamed or deleted takes its rooms (`moveRooms`, `dropRoom`); refused while a task runs.
  - `TestRoomAdopts`, `TestAuto*`, `TestTaskPage`.

- Several at once (`backend/lanes.go`, Dec 24, step 1 of the plan's "Several tasks at once"): a task that changes nothing in the project's files
  (`Todo.ReadOnly`, `readonly` in the app's JSON; `hegemon task add --read-only`) doesn't wait for its turn nor take one. At most 4 at once
  in a project (`maxAside`, 2 until Dec 31; ours: all tasks draw on one subscription's limit), beside the one that changes files (`maxTurns`).
  - Claude in the chat marks it when the user's words make it clear (`workPrompt`, `promptRev` 6); on the task's page the switch "Changes no
    files" shows it and changes it until the task starts (after Stop too). On cards an eye beside the time.
  - Not only words: its Claude runs under `sandbox-exec` with the project's folder closed for writing (`guarded`), so all it starts is
    too; also the repository a worktree belongs to. Nested sandboxes don't work: `swift build` and `xcodebuild` may fail there, browsers start with `--no-sandbox` (`readBrowser`; Codex: `docs/engines.md`), `launchctl bootstrap` doesn't, the
    rules say so (`readRules`). If macOS ever refuses the profile (`canGuard`), these tasks take their turn as the others.
  - It starts at once, also in the middle of the chat's own turn. The project's Auto switch holds these too.
  - If something has to be changed, it adds a task; with `--after <its own key>` that goes on in the same session, where Claude is
    started anew without the guard (`openRoomAs`) and told so. It can't `hegemon task stop` the queue. Its runs have no commits: what's committed
    meanwhile is another's.
  - Each task being done has its state in `Auto.Jobs` (sent, report, error, tries, its own wait), before in `Auto` itself: `UnmarshalJSON` reads
    that, so a restart onto the new server loses nothing. `Auto.Until` is the queue's wait only; a task's is `Todo.until`, computed for
    the app. `Auto.now` stays for older apps: the first of them. `jobs` is never null: the app tells an older server by its absence.
  - What it continues (hgm-39quhh, Dec 28; the user, of a gray "continues · 8m" on the page: "What does it mean? It continues what?"): the server names that task, `Todo.Continues` (`backend/continues.go`), with its title as it is now.
    Before that one is done, by the order's own rule (`Chat.continues`), not simply the one above; then it's kept, so it stands also once this one runs and is done; a deleted one is still named, with no page to open.
    Tasks from before have it only where one task alone of their session was there earlier; else the page says "Continues an earlier task", with no guess. On the page a row under the head (`ContinuesRow`): the title, the ID, what it means; a tap opens it.
    On a card not begun, the line "Continues: <title>"; the word beside the state went. Switched off once that one is done, the task loses its session too (it went on in it all the same). `TestContinues*`; `Continues` (UI test), staged by `tools/stage-continues.py`.
  - What continues a task is bound to it by name once it starts (`Todo.After`): with several running, "the one before on the list" is no
    longer sure. Two tasks never run in one conversation (`held`).
  - A task's session may `hegemon task list` and is told to before it adds one: two at once found the same bug and each filed it (real Claude, Dec 24).
  - Two failed in a row hold the queue whichever kind they are.
  - The app: a line for each in the project's row (the row grows by a line for each beyond the first), each with a Stop of its own on its page and
    in its session. `TestAside*`, `TestGuard`, `TestAutoFromBefore`; `AsideTasks` in the simulator.

- Who does a task (Dec 24): Claude, or a model of Codex's picked on its page (`Todo.Model`, `hegemon task add --codex`) or of OpenCode Go's (`--opencode`): `docs/engines.md`, "Tasks on Codex", "Tasks on OpenCode".
- In copies (`backend/copies.go`, `merging.go`, `parallel.go`; Dec 24 for projects set to several at once, since hgm-yfupc3, Dec 25, for all tasks that change files):
  - **Two kinds of project, and the server sees which it is** (the user, Dec 25): "projects of 2 types: ... there's no git in the project's root, let's say so, no matter for what reasons. If it's not there, it's a sequential project that can't be parallel.
    And if it can be, we do everything in worktrees. All tasks." And: "the project has to lie on the top level and have git, to be able to work in parallel. That's the restriction we have". On purpose, not for the time being: no ways around it for other layouts.
    - **Git in the project's own folder**: every task that changes files works in a copy (a git worktree), also with one at a time. How many at once: 1 to 12 (`Auto.AtOnce`, 1 by default).
    - **Twelve** (`maxTurns`; hgm-xvv6mf, the user, Dec 31: "raise the number of parallel tasks... so that we go at it full tilt"; 3 until that day, then 6 for some hours, hgm-6jwgga). Only the ceiling: a project keeps the number it has, a new one begins with 1.
      What gives out first at twelve, looked at on this Mac (36 GB, 14 cores) with six going: the processors (load at 400 to 1000 % already), then the memory: some three simulators, emulators or builds at once; the others wait by themselves (`hegemon heavy`), so more tasks go faster only where they don't all build.
      Then the subscription's limit. Not in the way: copies (any number; 1 to 3 GB each with a build), simulators by name, emulators' ports (5600 + twice the copy's number), a Claude (some 200 MB each), the turn to merge (minutes). An app from before shows the number and offers 1 to 3, changes nothing by itself; a new one takes `most` from `GET …/parallel`.
    - **None there**: one after another, in the folder itself. Repositories deeper in it don't count. The app shows no choice, only why, in a line (`AtOnce.swift`). `hegemon parallel` says what it takes; nobody makes git there by himself.
    - The reason is `Auto.Serial` (`oneByOne`, looked up anew by `lookOneByOne` before a task starts, with a message to the chat and as the tasks' screen opens), `""` for copies. The same for git without a commit (until the first), a folder on no
      branch where there's no main or master either, submodules. In a rebase the branch that's rebased counts (`mergeBase`).
    - Git in the folder and other repositories inside it: copies of the folder's own; the inner ones are what git doesn't have there, as node_modules (`workplace.Lacks`). Unless the project is made to lie around them (`hegemon.json`, `repos/`): then each copy has worktrees of them too, and what's done in them stays on the task's branch (`docs/workshop.md`).
    - Until then a project could be several repositories side by side, with the files between them merged by us (`loose.go`, `projectRepos`; Dec 24). Taken out: nobody used it. It's in git's history before hgm-yfupc3.
    - Why always: a task begun in the folder with "one at a time" stood in the way of the second once two were set (hgm-pxqumm).
  - **New projects get git at once** (`beginGit`, names.go; the user, Dec 25: "yes, git at once in new ones"; "in the old ones too" he didn't pick): New, HQ, `hegemon handoff --new`. `git init` (main, or their own `init.defaultBranch`) and an empty commit
    "Start", no remote. Without git on the computer the project is made without it, and goes one at a time, for good.
    A new computer's git knows no name and email for commits, so "Start" is Hegemon's own then (`hegemon@localhost`) and nothing is set for later ones; till Dec 31 such a project was made without git, silently. An agent copes with it by itself: macOS makes a name up, on Linux git refuses and Haiku set one for that repository (tried once).
  - Agreed with the user, Dec 24: copies used in turn, so builds stay warm; the task's own agent merges, one at a time; installs only from main. The rest is ours:
  - The number is set on the tasks' screen or in the chat; the project's rules for tasks (`ChatMeta.TaskRules`) only in the chat: `hegemon parallel [1-12] [--rules | --no-rules]`.
    `parallelPrompt` sends the agent to `hegemon parallel`, whose answer (`parallelSteps`) has it look at the project first, ask two questions at most, and write what's shared and under which name it's held (`hegemon use`),
    what a copy takes of its own by `$HEGEMON_COPY`, what goes alone. The rules go to every task (`projectRules`, also read-only ones and those in the folder), and to the
    chat with the list of tasks. A task's session sees them, but can't set them.
  - The copies are `~/.hegemon/copies/<project>-<n>` (config `copies_dir`; under the state folder for a scratch server): not in `~/Dev`,
    where they'd be projects. Branches and commits are the project's own. The task's branch is its key. **How many copies there are is tied to nothing** (`pickCopy`): one that's free, else the next number; the queue alone counts (`maxTurns`).
  - `openCopy` gets one ready before the task is sent; what's in it from another task is first committed to that one's branch (`park`), a merge or
    rebase cut in the middle kept under `refs/hegemon/cut/<key>` and undone. Taken up again, a task gets its work back as it was, maybe
    in another copy. Nothing not in main is ever deleted; a folder that isn't our copy is never touched. A deleted task's branch stays.
  - **A copy goes when no task has worked in it for a week** (`dropOldCopies`, once an hour; `copyIdle`; when it was used: `hegemon-used` in the worktree's git folder): with a build in it, it's a gigabyte and more. What's not committed goes to its task's branch, small ignored
    files that differ from the project's (.env) to `.kept/<project>/was/<time>`, kept a month; there too, moved and not copied, ignored folders, files over 1 MB and a repository begun in the copy (`copies_rest.go`, hgm-vzf8mz: until Dec 31 they were deleted).
    Deleted is only what tools make again: the builds of the next rule, and by the names beside them (`madeAgain`) `node_modules`, `.next`, Gradle's `build`, `.venv` and the like. `TestOldCopyKeepsRest`. A copy from before Dec 25 gets a week from the first look. Not one with something still running in it: a task's or a session's,
    or any program at work there (hgm-ebnktt, Dec 27: mimic's virtual machines run detached from `mimic-3/target` and `mimic-4/lab`), by its folder, open files or command line (`copyNeeded`, with `programs` of the next rule and its two exceptions; if they can't be seen, the copy stays).
    It's looked at again every hour, the time isn't counted anew; the log says it once: `grep "copy .* stays"`. `TestOldCopiesGo`, `TestOldCopyInUse`, `TestSpareCopies`.
  - **What builds left in a free copy goes 3 hours after its last task**, after 30 minutes with less than 60 GiB free; the copy stays (`backend/builds.go`, looked every 10 minutes; hgm-9b6423, the user agreed, Dec 27: the disk had filled up twice in a day,
    mimic's six copies held 42 GiB of `target`). 60, since the 20 GiB of `diskLeft` is too late: one evening took 20, and at 45 GB free the alert was already on.
    - **Only what its tool surely makes again, by the tool's own names**, in a folder git ignores and has no file in: `target` with `CACHEDIR.TAG` (in it the folders with `.fingerprint`: debug, release, those of a platform; of these `deps`, `build`, `incremental`, `examples`, `.fingerprint`, and
      programs with their `.d` beside them); `node_modules` with `package.json` and a lock file in git; `.build` with `Package.swift` in git; Xcode's `-derivedDataPath`, known by its `info.plist` (without `Logs` and `TestResults`). Not the whole `target`: agents keep logs, measurements and a virtual
      machine's scripts there (`mimic-3/target/mimic3`), and in steno's `iphone-demo/build` too. All else that git ignores stays (`dist`, `build` of other tools, `lab`). A new tool: a line there, by names it alone gives.
    - Not in a copy that's in use (`usedCopies`), nor where a task not done yet has its branch, so also one that waits for the user's answer. The time counts from the task's end: a copy in use is touched at each look.
    - Not a build a program works from (`programs`: `lsof` and `ps`, on Linux `/proc`): its folder, or one above it in the copy; its program, libraries, open files; its command line. If they can't be seen, nothing goes. Two exceptions, both seen here: open files of virtual machines
      (Docker's holds nearly every build by its shared folders; `lsof` cuts its name to 31 letters), and the folder of Xcode's `DTServiceHub`, which stays for days.
    - Moved under `autoMu` to `.kept/<project>/gone`, which is instant, so no task meets it; deleted from there after. The log: `grep "builds removed"`, or `a build stays` with the program.
    - `TestBuilds*`. What would go from the real copies, nothing deleted: `TOWER_BUILDS_OF=~/.hegemon/copies ../tools/go.sh test -run TestBuildsDry -v .`
  - **What a copy doesn't have is told** (`workplace.note`). Ignored files up to 1 MB are brought (`bring`; not logs; `.claude`'s, and what `.worktreeinclude` names); changed in the copy: kept, and the agent is told. Ignored folders and larger files are only named
    (`Lacks`), with how to copy a folder at once (`cloneHint`: a clone, takes no room). So is what isn't committed in the project's folder (`Open`): not the task's, unless it's about that. The chat is told that what it leaves uncommitted a task won't see (`inCopies`).
  - **No copy could be made** (no room on the disk, a folder in the way): tried again in 5 minutes, then the task is done in the project's folder as where there's no git, one at a time there, and its history says why (`noPlace`, `Todo.NoCopy`). At once if the folder is on the
    task's own branch. The next go tries a copy again. So the queue never stands on it.
  - Claude keeps a session by its folder: `moveSession` moves the transcript when the task changes folders (`ChatMeta.Copy`, `projectDir`; `mainDir` is
    the project's own). While that goes on nobody can write in the conversation (`Chat.opening`).
  - Merging: `hegemon task merge` asks for the turn (`Job.Merge`: waits, now). In line, Claude ends its turn and is written to when it's free.
    **Who isn't ready is passed over** (`mergeReady`, hgm-rcut35, Dec 31: three finished tasks stood eight minutes behind the first one's `tools/test-there.sh`): one at work, with something running in the background, or waiting for a limit lets those behind it
    merge first and keeps its place (`MergeAt`). After five minutes with its command still running (`mergeAlone`) it counts as ready again and gets the turn with it: a server that never ends mustn't hold it back. `TestMergePast…`.
    It rebases onto main and checks in its copy; `hegemon task land` moves main forward only (`merge --ff-only`) to exactly that, so
    main works at every moment, whatever is cut off. `done` is refused until everything is in main, `blocked` until the unfinished is committed.
  - **The turn is only for the merge** (hgm-22pj7c, the user, Dec 31: "does it make sense to run all that through every time, take the lock for merging and run everything there for 10 minutes"; a task had kept it for 45 minutes). `land` gives it to the next (`passTurn`); until then it was kept to the report, so that what was installed was just what was merged.
    - The checks come before the turn, once. In it: rebase, see that it builds, check again only what the other change touched too, land.
    - What's installed is still always main, but main as it is when the installing begins: `deliverText` has the agent hold it, `hegemon use <project>-deploy -- sh -c 'git merge -q --ff-only main && <command>'`, so of two deploys the later one never puts an older state over a newer. A project's own command for it goes first; ours is `tools/deliver.py`.
    - `hegemon task land --hold`: nobody merges until the report, as before, for a project whose notes want that while it's deployed. `land` once more gives the turn away. It isn't a setting; the agent hears of it with the turn (`holdText`).
    - **A word after the report takes it back** (`backend/reported.go`, hgm-2up635, Dec 31). Between `hegemon task done` and the turn's end the user could add something; the agent did it, stood in line to merge, its turn ended, and the
      task closed with the old report, the new commits on its branch and nobody told. Now `saidMore` clears `Job.Report` (any of them: done, blocked, stop, wait, put aside to merge), and the note with the word says what to repeat (`takenBack`). It holds for an answer on the page,
      a message in the conversation (not a `/command`), another agent's word and a changed text. A word not read yet when it reports (`Job.Word` still in the session's queue) makes the report not count (`unread`), for one of several in a session too.
      The old text stays in `Job.Before`: an agent that only answered is asked to go on, and if it never reports again (`autoNudges`), the task ends with that report, not as failed.
    - **Before a task in a copy ends as done the server looks itself** whether all is in main and committed (`leftOut`). If not, the agent is told what's missing; if it doesn't merge that either, the task ends as done with "Not merged into main: part of the work stayed
      on the branch …" and its commits in the report (`endsShort`), and the page shows them as not merged. `TestMore*`, `TestDoneNotLanded`, `TestReportBeforeReading`.
    - `merge` after everything has landed takes no turn (`hasLanded`). The report says "installed" only if it is. `TestTwoAtOnce`, `TestLandHold`.
    - **Installing Hegemon itself: `tools/deliver.py`**, after `land`. It puts in place what has changed since the last time: GitHub, the server, the iPhone, the Mac app (the iPad if named). From clean worktrees of main in `~/.hegemon/deliver`, with builds of their own that stay (a copy needs no builds for the phone and the Mac any more).
      - **Three lanes, each one at a time, with a lock and a folder of its own** (hgm-e27hqd; till then one lock, held up to half an hour while a build waited for memory, and all stood behind it): `hegemon-deliver-server` (GitHub, the server; first, seconds), `hegemon-deliver` (iPhone, iPad; its build gets its room before the project's others), `hegemon-deliver-mac`.
      - The Mac app once an hour at most (hgm-mezupq), the server once in half an hour (`docs/restart.md`): what lands sooner is put there when the time is over by a process that outlives the session (`--later`, `later.log`), which tells the project's chat if it fails. Asked for by name nothing waits: `tools/deliver.py server`. A restart of the computer ends that process; the next delivery makes it up.
      - Those who waited find theirs in place, or one of them takes all that has landed since. Nobody waits for "all tasks to be ready" (the user feared an endless wait), at most for the run under way and the next. Who has nothing of their own for the iPhone (by the commits' "Task:") doesn't wait for a build under way either; whose it is, is said.
      - **A restart of the server doesn't end a build**: each lane runs as nobody's child (`detached`), only the session that waits for it is cut off. Run again, it finds it in place or waits for that very one. The server's turn being first, a build that waits long for memory would be cut off by it else.
      - What failed is said, also to those who waited for that run, and tried again with the next. What's in place: `~/.hegemon/deliver/hegemon.json`, the logs beside it.
      - Built for `generic/platform=iOS`, so a phone that's off fails only the installing. The Mac app is copied beside the old one and then takes its place: cut off halfway, the old one is whole. Check: `tools/deliver-check.py`, stand-ins for all, a minute.
  - **What isn't committed in the project's folder neither holds up a merge nor is lost** (`joinOver`; until hgm-yfupc3 the task asked the user). In other files: untouched. In the same files: joined three ways as git does, and it stays there uncommitted, on top
    of the task's work. In the same lines (also a file new in both, ignored there, or removed there): nothing moves, and the task's agent makes them right in `.hegemon-join/files` of its copy, which git doesn't see, then lands again. What it settled holds only for
    just those two versions: if the user goes on meanwhile, it's asked about that file again. As they were: `.kept/<project>/was/<time>`, a month. It's never committed as the task's.
    - **What's staged (`git add`) stays staged** (hgm-xy6zrz; till then the mark went, and with it the content, where the folder had another version or the file as before: `git add -p`, or staged and taken back). `joinStaged`: the index's version is joined with the task's in git's own form of the file and goes
      back into the index after the merge; where they meet, the task's agent settles it apart, in `.hegemon-join/.staged/files`. The same in the folder and the index is asked about once. A staged removal stays one. As it was: `.staged/` in the `was/<time>` folder. A file with an unsettled conflict in the index stops the merge.
      The merge fails: the index goes back as well. A right to run (`chmod +x`), not committed, stays too.
    - **Cut off in the middle** (killed between putting the files aside and back): `landing_cut.go`. What's to be done is noted before in `was/<time>/.landing.json`; at the start of the server and before the next landing it's finished, or undone if main hadn't moved.
      A file somebody has changed since is left alone, and the next `hegemon task land` names it and where it's kept. `TestLandStaged*`, `TestLandCut*`.
    The user in the middle of a merge or rebase of that branch: left alone, land again later.
  - The project's chat works in the main folder meanwhile, small things too, committed at once (`inCopies`, `severalAtOnce`, notes rather than the
    system prompt). So a task doesn't wait for the chat's turn or its background work.
  - `hegemon task add --alone`, "Goes alone" behind the page's ••• menu, "How to do it": waits till no other changes files, none starts beside it, none overtakes it. `--after` as before.
  - **One's own first, the lock last** (the user, Dec 31: "of course it's better to try so that it locks nothing, and tasks can work in parallel"): the tasks' rules (`copyRulesText`) and `parallelSteps` say to take another port, data folder, simulator; only what there's really one of is held, for the command that needs it and not the build before.
  - What a task made outside the project (containers, simulators, machines, processes) is noted by `hegemon make`, shown on its page ("Made outside the project", `TaskMade.swift`: what stays each with why, what's removed in one line; nothing if there's nothing) and removed after it: `docs/instructions.md`, Cleaning up.
  - Things there's one of: `hegemon use <name> -- <command>` (a file lock in `~/.hegemon/locks`, free when the command ends; for all projects of the Mac, so a project's own thing is named with its name; Codex's sandbox may write there). Hegemon's
    simulators: `tools/sim.sh`.
  - **The line for such a thing is honest, and the manager may change it** (`backend/line.go`, `line_move.go`; hgm-mwyvn4, the user, Dec 26: "make it honest too, and let the project's manager change the priority… so that one can look and understand what's going on").
    Until then everybody waiting tried the lock twice a second, and whoever happened to try first got it.
    - Each `hegemon use` has a ticket in `~/.hegemon/locks/.line` (`w-k7qd`), held by a lock of its own as long as it lives: one that died, was stopped or cancelled is out at once. No server is needed. A stopped process (SIGSTOP) keeps its lock but not its beat, so the others go past it after 15 s.
    - The tickets only give the order; that two never hold one thing is the lock on the thing itself, as before. So a `hegemon use` from before the update gets on with them, its turn by chance.
    - Several things (`a,b`) are taken all at once or none. The one that came first for either is waited for, also where the other thing is free: else it could wait for ever. A `use` inside another (it holds a, asks for b) goes before those that wait for a (`ticket.ahead`): they can't go until it's done.
      It's known by `HEGEMON_USING` in the environment: not if a script empties that, or if the outer one is from before Dec 26. Then a third that wants both can lock all three up, as nesting in different orders always could.
    - `hegemon task line [<name>]`: who holds, who waits, in the chat (what its own commands are in line for), in HQ (all), in a task's session. `hegemon task move <w-…> --first | --last | --before <w-…> | --after <w-…>`, why on standard input: the chat and HQ only. What has begun isn't interrupted.
      The place is in `moves.json` there, written by the server and read by those waiting, so it holds without the server too; the places are the old ones given out anew, so who comes later is behind all.
    - **A project's manager moves its own project's commands, and never past another project's that wants the same**; its own can be moved back behind that one. HQ moves any. Our choice (the chat's suggestion): the other project's manager would know nothing of it.
    - The user sees it on the task's card ("In line for …: 2 of 3, now “…”") and page (the whole line, who was moved, by whom and why; `Views/TaskLine.swift`, `Todo.Things`), and in its history (`evLine`). Only while somebody waits. Nothing for a chat's own commands but their row in the others' lines.
    - The role: `linePrompt`, `lineHere`, `promptRev` 29. `TestLine…`; live `TOWER_PARITY_ONLY=order`; UI `ThingLineLook`.
  - **Room on the computer** (`backend/load.go`; hgm-ubqr36, the user, Dec 31: "they should also take into account how far the machine's resources are used up. Say, they want to start so many virtual machines that it doesn't fit into the memory"). What's heavy waits while there's no room; all else runs as ever, and nothing that runs is stopped.
    - `hegemon heavy [--memory 4G] [--disk 10G] -- <command>`: a big build, a whole test run (2 GB, 5 GB and the processors if it says nothing). `hegemon make` reads from its command what a machine, a simulator, a container will take (`needOf`: `--memory`, `--disk`, else what's usual) and waits too; a volume, a network, a script don't.
      `hegemon load`: what's free, what heavy runs and waits, what tasks have made and is still there; `hegemon load past`: what those that are over really took (`docs/testing.md`, What heavy commands take). Somebody's own terminal never waits, nor what runs inside a `heavy`.
    - They stand in the line of `hegemon use`, under the name `this-computer`, so `task line` and `task move` work. Several may hold it at once: who goes is decided under one lock (`.line/room.lock`), and what it's going to take is written into `.line/room.json` and counted for two minutes, until it shows in what's measured. So two at once don't both take the same room. What a build took is free as it ends, what a machine took isn't.
    - Who came first goes first, but a smaller one may go past one that doesn't fit yet, for five minutes; after that it doesn't, or the big one would never get its turn. But only where that helps the big one (`fitsLater`, `takes`; hgm-c288vm): it will fit once the heavy commands that run are over, and the smaller one would take of the same (memory, disk, processors). One that waits for the user's own programs to free memory holds nobody up.
    - **No wait is for ever**: the processors ten minutes, then it runs anyway, one each half minute (they're slow, never full); memory and disk half an hour, then it isn't run, exit code 75, and the agent hears what's missing. More than the computer has: said at once.
    - What counts as free: on the Mac all but what Activity Monitor calls used, less a reserve (5%, 2 GB at most); 2 GB always while macOS doesn't complain of its memory itself.
      Its complaint has two levels (`kern.memorystatus_vm_pressure_level`): **at a warning (2) what's measured counts, with twice the reserve** and without those 2 GB; only at critical (4) nothing is given. macOS keeps the warning on after memory has come free: on Dec 31 five commands waited up to 18 minutes with 11 GB free, since a warning meant "nothing" (hgm-c288vm).
      At a warning something of 2 GB or less may go into that reserve if it's really there, one at a time (hgm-y4f7xx: with 2.4 GB free nothing was given, and commands of 1.5 GB stood). The reserve itself stayed: it's what keeps macOS from packing memory all the time, which took half of the processors that morning.
      **Starts come one after another** (`cpuFor`, `starts`; hgm-y4f7xx): for 30 s a start's work doesn't show in the load yet, so it counts as half the cores, and beside it the next goes only if the load with that stays under one for each core: two at once on an idle Mac, else one each half minute. Before, those that had waited ten minutes looked at nothing: on Dec 31 five went in one moment, load 141 for 14 cores. A machine's, simulator's or emulator's start (`hegemon make`, 1 GB and more) counts too.
      Linux: `docs/linux.md`. 5 GB of disk are never given. Processors: a load of more than 2 for each core; on the Mac, when it's that high, only if they really are busy (`trueLoad`, iostat: with simulators starting it was 137 for 14 cores, two thirds idle, and builds waited ten minutes for nothing). What can't be told keeps nobody waiting.
    - **A new task waits while the computer is overloaded** (the system calls its memory critical, or warns and under 1 GB is left by our measure; a load over 4 for each core, under 2.5 GB of disk): ten minutes at most, and those are counted from when the overload began, so one after another doesn't wait anew. Not one the user has started, nor one that goes on. `Todo.Stands` `busy`: "the computer is overloaded" on its card.
    - In the app the waiting task says "Waits for memory: needs 8 GB, 3 GB free", on its page who's in line. A task that has its room hears nothing of the others.
    - `TestRoom…`, `TestHeavy…`, `TestTaskHeldWhileOverloaded`: the numbers come from a file (`TOWER_MACHINE`), the real computer is never loaded for it. UI `ThingLineLook/testRoom`.
    - **The task that merges gets its room first** (`goesFirst`, line_move.go; `ticket.Merging`; hgm-6jwgga): the others of its project can't merge until it's done. A command of its that has to wait asks the server, which puts it before its own project's others, never past another project's (as a manager's move), and nothing smaller that takes of what it lacks goes past it meanwhile.
      The same for a command under `hegemon use <project>-deploy` or `…-deliver` (`deploys`; hgm-e27hqd): only one installs at a time, and the others stand behind it. `TestDeployGoesFirst`.
      And its turn is to be short (above, "The turn is only for the merge"): the rules say to rebase, check and build before asking for it.
    - **What we leave running**: OpenCode's and Whisper's servers are started on a leash (`backend/leash.go`), a small `sh` that ends them however our server ends. Before, a scratch server that was killed left them (22 `opencode serve`, 3.3 GB, on Dec 31; a whisper-server of eight days, which the real server then used and never stopped, as it wasn't its own). `TestLeash`. The agents are on one too, with their commands (`docs/restart.md`, Agents end with the server). Whatever else we start that mustn't outlive the server: `leash` too.
    - Hegemon's own simulators and emulators give way when something waits for memory: `docs/testing.md`, What tests leave behind.
    - A simulator counts as 4 GB (`needOf`), and is counted on for two minutes after its boot has ended, also under `hegemon heavy`.
  - **A task in the project's folder itself beside others in copies** (hgm-pxqumm): one that got no copy (above), one begun before the project had git, or before Dec 25's version (`inFolder`, lanes.go). It ends as it began, the others start beside it.
    - **Nothing is merged while it works**: it commits in that folder itself, and what's under it mustn't change. A copy begins from the branch it found the folder on (`folderBase`), whatever
      it has switched to, and its session is told that what's uncommitted there isn't in the copy (`workplace.Beside`).
    - One that's finished asks `hegemon task merge`, and is put aside (`leaveToMerge`, `putAside`; `Todo.MergeAt`, `finished` in the JSON): its session closes, its place and copy go to others, the work stays on
      its branch. It isn't "waits" of `Job.Merge`, a live session in line for minutes: that stays between copies.
    - It goes on by itself, before all others, in the order they finished, one at a time: `mergeOpen` looks at what's being done now, so however the first one ends (done, stopped, failed, asks, waits itself)
      nothing hangs. What the user adds to it is done at once. On hold, it waits with the rest. A first one that waits for a limit gives way if another payer's is to be merged (`givesWay`).
    - Taken up again after a stop, the first one works in a copy too, and is told to bring over what it left in the folder (`workplace.Moved`).
    - In the app: the badge "Waits to merge" with an hourglass, "Finished, merged after ◆…" on the card, why on the page (`Todo.behind`, `stands` folder or merging). The time counts as waiting to merge.
      `TestBesideFolder*`; `TwoTasks/testBeside`; the probe `beside` (docs/parity.md).
  - The number lowered while several run: they end as they began, before the next starts.
  - Why fewer go than set (`Auto.few`, `few()` in lanes.go; the app's `fewWords`): the user turned on 2 while a task was being done in the folder, and
    "nothing happened" (Dec 24). Said in the list under the row "At once" (the choice itself is in its panel since Dec 29) and on a waiting task's page: one goes alone, or the next one is to.
    Only when something waits for it. A limit and the restart are said under Auto, just above. On a card what an open task waits for is never cut: the time goes
    first, then it takes a line of its own (`TaskMeta`). `TestAlone`, `TestTwoSwitched`; `TwoTasks/testFew`.
  - Stop works on a task that waits for its turn too. Renamed or trashed, a project takes its copies along. Secrets are found from a copy (`outOfCopy`).
  - Tried with real Claude (Dec 24): two apart, two changing the same line (both changes kept), a question in the middle, SIGTERM in the middle
    of a merge. `TestCopy*`, `TestLand*`, `TestPickCopy`, `TestOldCopiesGo`, `TestNoCopy`, `TestOneByOne`, `TestNewProjectGit`, `TestTwo*`, `TestAlone`, `TestUse`; `TestThreeAtOnce`, `TestParallelCommand`; `TwoTasks` in the simulator, `testSerial` for
    a project without git; the probe `over`.

- Several small tasks in one session (`backend/together.go`, Dec 24; the user: take a few small ones like it at once, "so we see the progress of each,
  and both are in progress, or both done". Adding small things as points of one common task was turned down: each is to be seen apart). The rest is ours:
  - A session that starts gets what waits on the list (`offer`: ID, title, 300 characters, 12 at most) and may take along those both small and about the
    same place: `hegemon task take <ID>...`, 4 tasks in all (`maxTogether`). "Small and alike" alone wasn't enough: real Claude took an unrelated quick
    one too, until the rule said that being small isn't enough. The size is its judgement; what the server refuses is in `cantTake`: by hand, `--after`,
    read-only, alone, another model, begun before, with a secret, a command. Nor while the queue is held, or after the first commit or report
    (`justBegun`). One that turns out large goes back: `hegemon task leave <ID>`.
  - They share a room. One is its lead (`meta.Task`; its `Job` has the session's state), the others' jobs name it (`Job.Lead`); ask `Auto.lead` for errors,
    waits and the merge, `together` for the IDs. `doing` counts sessions, not tasks.
  - `done`, `blocked`, `step` take an ID. Without one a step goes to all, a report is refused while there are several. A report with others left ends
    that task at once (`reportOne`), and the lead passes on (`passLead`); the last one ends with the turn, as always. So one with a question holds up nothing;
    answered while the session still works, it waits for it (`held`) and goes on there.
  - What ends the session is for all: Stop (the app says "Stop all 3"), errors, silence, a limit. They keep `Todo.Group`, and taking up one takes up the
    others (`rejoin`), but not after Stop: then each waits for its own Start. A failure counts once and pushes once.
  - Commits are told apart by their "Task:" line (`ofTask`, `TaskRun.With`); one that names none counts for all. A task's time is from its taking to its
    report, so the times of such tasks overlap: don't add them up.
  - In a copy they share the branch `<lead>-together`, merged once; a task's own branch stays free for its unfinished work. The last one
    blocked with commits there gets that branch as its own (`keepBranch`).
  - The app: `Todo.with` (keys): "In the same session" on the page. "+2 more" in the session's header and the small stack count those running now (`Todo.mates`): `with` keeps the ones already done too.
  - One card for them (`Views/SharedCard.swift`; the user, Dec 25, with 2 at once set and "In progress · 3" on the screen: "what kind of joke is this"; they agreed to one card, "together, one agent",
    counted as one). `Todo.works` groups those running in one room, and everything about "In progress" goes by it: the main screen's count, all tasks, the project's list. So it's the number "At once" limits. The rest is ours:
    - Each task has a row of its own with its number, which opens its page. The step (the latest of any), the state and the time are there once, and a tap on them opens the session.
    - In the project's row on the main screen they are one small card with a line for each title: the tap opened the same session from each.
    - One that is done, stopped or needs the user leaves the card for its own section; the last one left has an ordinary card.
    - Apart, with the small stack and "+2", they stay where it's about one task: a search's results, a card in the chat. "5 tasks" by the chat's box and Open, Needs you, Done count tasks.
    - The time is of the one worked on the longest (`began`); no forecast, as what's usual is known of tasks done alone.
  - Measured with real Claude on a toy project with a 40 s install: two alike took 60 s together, and 54 s + 55 s apart (with an unrelated third 119 s against 166 s; one run each). What's saved is about one
    session's reading, build and install for each one taken; in a real project more, as they're longer.
  - `TestTogether*`; `TogetherTasks` in the simulator (docs/testing.md).

- The queue and background work (Dec 24; the user: "a turn that came back doesn't mean the session is finished"):
  - In a task's session the queue waits while anything runs in the background, but ten minutes at most (Long commands, below); the card and the page now say what and for how
    long (`Todo.background`, computed, never saved). If nothing is heard of it for 15 minutes after Claude's last word (then 30,
    60...), or Claude has been silent for 8 times that while it writes on, Claude is asked to look (`hanging`, `hangNote`): a forgotten
    server held the queue for good. That's not a nudge and never fails the task.
  - What the project's chat left running holds the next task back too: it may be a build in the same folder. Only while it's alive:
    heard of in the last 10 minutes, and for 2 hours at most, so a dev server doesn't stop the night's work. The tasks' screen says
    what it waits for (`Auto.Behind`). Once it ends, Claude gets 20 s to go on with it first. Start and an answer don't wait.
  - The times are our guesses, not the user's. The server's own restart waits for background work ten minutes at most (docs/restart.md), the script's doesn't (a minute); the task is nudged after it.

- Long commands (hgm-bfdg6r, `backend/long.go`, `long_runner.go`; the user, Dec 25: "the session does nothing, it just waits for a job in the background… it takes a lane in our queue, and if there's one lane, everybody stands in line".
  Of three ways they picked "our own mechanism of running jobs, not tied to the session"):
  - What takes longer than about ten minutes a task hands over: `hegemon task run --title … --then … [--no-files] -- <command>`, then `hegemon task wait`. No setting. `hegemon task runs`, `hegemon task halt r1`. Five at once in a task.
  - **The server doesn't run it**: that would give it more rights than the session has. `hegemon task run` itself starts `hegemon runner <folder>`, in the session's sandbox and environment, in a session (setsid) of its own; so it outlives the agent, its program and the server.
    The server only reads what the runner leaves in `<state>/runs/<link>/` (Antigravity's: in its mail folder, its sandbox lets it write only in temporary ones): `alive` (a lock held while it lives, so a crash or a reboot is seen as "cut off"),
    `output` (128 MB, and one such before it), `state.json` (how it ended); `stop` asks it to end. Read with care, since the sandboxed command can write there: no links. The folder is kept for a week.
  - What the agent's checks let through is judged by the command after `--` (`startsOther`, the gate's prompt, `homeSearch`). `hegemon secret run X -- hegemon task run …` is refused, the other way round is right: else the output would hold the secret.
  - It's a link of the kind `run` (`links.go`), so waiting, news, waking before tasks not begun and a restart are the same as with other projects' work.
  - **The place**: in a copy it goes to the next task at once, the copy stays with the one that waits, uncommitted work and all (`Todo.Holds`), and the next gets another. At most 3 kept so, or as many as go at once if that's more, and 20 GB free on the disk (`maxHeld`, `diskLeft`); else it keeps its place and gives it up
    as soon as it can. Copies beyond how many go at once are removed after a day unused, an hour with the disk nearly full. In the project's folder itself the place is kept (`Job.Waits`), and the page says why; not with `--no-files`, then the folder is left as for a blocked task.
  - Told: ended, failed (exit code), stopped (by whom), cut off, or quiet for 15 minutes (then 30, 60…; 5, then 10, 20… when others wait for what it holds, next point; or once a day however much it writes), with its last 15 lines, what was noted for then, and how long the computer slept meanwhile. A turn that ends without `hegemon task wait` is taken as waiting.
  - **A quiet command with a line behind it** (`backend/queue.go`; hgm-7a3kn5, the user, Dec 26: twice in one night a `multipass exec` had done its work and didn't end, held `hegemon use mac-bench` and three other tasks with it, and was found only when they asked). The first was told
    of after 30 minutes, the second had been quiet for 18, so nobody had been told: silence was counted the same whether somebody waited or not, and those in line look alive, they write "waiting for…" every 30 s.
    - Who holds and who waits is read from the list of processes: a `hegemon use` with a process under it holds, one without waits. So it works for any project, agent and script, also where `use` is deep in one, and for those started before an update. `Link.holdsUp` for a long command.
    - **Nothing is ended by itself**: silence doesn't tell a hung command from an honest one, nor does the processor (a hung `multipass exec` took nearly a core, as a working one does). The task's session looks; if it has no place for a minute (three with no line), the project's chat does (`tellQuiet`), and again after each longer silence.
      Both are told that work in a container or a virtual machine may be over though the command hasn't returned (`insideWords`). In `longRules`: what's left running there is to write into a file and be stopped at the end. Probably that kept the second one open; it wasn't checked.
    - A session that holds something by a command of its own, not handed over (`lookHeld`, every 30 s): its turn over, it's asked after 5 minutes, not 15 (`hanging`); in the middle of a turn nobody can ask it, so after 10 the project's chat hears (`newsHolds`). `hegemon task runs` lists these too, `hegemon task halt <task> <number>` ends one process under them.
      Whose it is stands in the process's environment (`HEGEMON_CHAT`; macOS shows that of our own program, not of `/bin/sh`).
    - The task's own session sees the processes too (`hegemon task runs`) and ends one with `hegemon task halt <number>`; the rest of the command goes on. In the live check Codex had halted all of it and lost the result the script was still to fetch, and OpenCode's gate
      refused its `kill`, so it waited on for a hung command (`TestHaltOneProcessOfOwn`).
    - The computer's sleep isn't silence (`noteAwake`).
    - Not covered: held from somebody's own terminal; a command that goes on writing though it hangs.
    - `TestQuietWithLine`, `TestSessionHoldsLine`, `TestAsleepIsNotQuiet`; live `TOWER_PARITY_ONLY=line,slow` (hung; honestly slow).
  - Stopping or deleting the task ends its commands. The computer is kept awake while one runs. The user can write to the task meanwhile (a talk, as with a blocked one).
  - One that still waits the old way, for its own background work, counts as not at work after ten minutes (`Job.Away`): another starts beside it, in a copy only, and it may go on beside that.
  - The app: "Long process running" («Идёт долгий процесс»; until Dec 27 "Waits for a run", which told nothing to who doesn't know how it works) on the card with the time and the last line; on the page its output, Stop and "Then: …" (`LongRuns`). The chat hears that the task waits, not of each command's end.
  - `TestLong*`, `TestAwayInBackground`, `TestSpareCopies`; UI `LongRuns`; the probe `long`.

- Work becomes tasks (`workPrompt` in `backend/tasks.go`; chats on Codex and OpenCode too, `docs/engines.md`): in a project's chat Claude files what takes real work with
  `hegemon task add`, several unrelated things as several tasks, a follow-up with `--after`, "later, I'll start it" with `--by-hand`;
  a question, or a look that changes nothing, it answers. Pictures and files of the user's last message go with the task
  (`attachLast`), and with `answer` too, the secrets as well (below, hgm-vnnr5x). Also `show <key>`, `edit <key>`, `answer <key>`, `start <key>`, `list`. In a task's session: `take`, `leave`, `show`, `done`, `blocked`, `stop`, `step`, and `add` for a
  bug found on the way (at most 10 waiting).
  - Claude in the chat didn't see the work, so a note with the tasks' states goes before the user's message when they changed
    (`tasksNote`, `meta.TasksTold`).
  - The filed task is a card in the chat, kept up to date (`showTasks`). When it's done or needs the user, the card changes in
    place, or a new one comes at the chat's end if the user has written since (`showOutcome`), and the chat is unread.
  - Real Claude did all of it: a task and a question in one message, a question while a task ran, a follow-up.
    `TestChatTasks`, `Tasks/testWorkInChat`.

- The queue (`backend/auto.go`, was "auto mode"): on for every project. The Auto switch at the top of the project's tasks holds it
  (`Auto.Paused`); it no longer turns itself off when the user writes. Each task has a switch too (`Todo.Auto`, on for new ones): off,
  it waits for Start. Both are called just "Auto", with a note under it for what happens now (`AutoSwitch`): labelled "Waits for you to
  start it", the task's read as if waiting had to be turned on (the user, Dec 23). Tasks from before this have it off: the user's old notes mustn't begin by themselves.
  - Order (`nextTask`): what the user started or answered (`Go`), then the automatic ones in the list's order.
    The list is kept in that same order (`askedFirst`; the user, Dec 24: an answered task stood third, behind what continues the
    running one, though it would have gone next): those being done, those answered or started in the order the user did that, with what
    continues them after, then the rest. One put before them on purpose, by a drag or by the manager, stays there (since Dec 26, "The manager keeps the order"; until then a drag snapped back). What they came in front of still continues its own
    task: `askedFirst` writes that one's ID in `After`. One started before the task it was to continue goes on its own (`Follows` off).
    `TestAskedNext`, `TestStartedBeforeItsTask`.
  - Start is "do it next": it doesn't interrupt a running one. Stop on a running task turns its own switch off, the others go on.
  - The rules go with the task (`autoRules`): decide ordinary things, say what was assumed, ask nothing (permission requests and
    AskUserQuestion are denied, `autoAnswer`), end with `hegemon task done|blocked`. A turn that ends without that: "Go on with the
    task", with the task's text again (a short one was answered in a word, then "the task" meant nothing to Claude), 3 times in a row, then
    failed. Any command or step since the last message begins the count anew (`workedLast`), a restart of the server isn't counted (docs/restart.md),
    and 20 in all is the end in any case (`autoAsks`, our guess): one that looks at the clock in every turn would go on forever. `TestCutTaskManyTimes`, `TestNudgesEnd`.
    A failed task's page has Continue (`starttodo`): one tap, the same session; the text and the push say so. `FailedTask` in the simulator. An error: 3 more tries, 5 min apart. `TestAutoErrors`.
  - Two failed in a row, or `hegemon task stop` (the project is broken), hold the queue, with a notice and a push.
  - A limit is waited out, the week's too since it's no longer a night's run ("the tasks wait", a push); paid extra usage counts
    as used up, except for what the user started by hand. Since Dec 27 tasks stop a little before the end, see "Paused before the limit" below. `caffeinate -i` holds the Mac awake while a task runs or a wait is under 12 h.
  - `autoLoop` looks every 10 s, which also covers a server restart mid-task (`TestAutoRestart`); while the server waits for idle
    chats to restart, nothing more is started. Onto a new version it restarts by itself in ten minutes at most, and holds the queue for that for a minute at most (docs/restart.md).
  - Risk told to the user: a mistake early on carries into later tasks (one folder).

- **By the clock** (`backend/schedules.go`, `schedules_say.go`, `Views/SchedulesPanel.swift`; hgm-kwjt8q, Dec 31): a task that starts at a set time, once or again and again ("every morning at 9", "on Mondays", "tomorrow night").
  - Made by words in the project's chat: `hegemon task schedule add --title … --at 09:00 --on weekdays`. Only in a turn with the user's word in it, never by a task's session: it goes on for months. In the app a quiet line over the list of tasks, "On schedule", with the next time; behind it a panel: pause, change, start now, delete, its runs. Nothing is shown where there's none.
  - When its time comes it puts an ordinary task on the list (`Todo.By` "schedule"), so the queue, the limits, a list on hold and the reports are as ever. The task is no card in the chat, and the manager hears only what came of it, not that it began. A run's note tells the agent the rule and the run before.
  - **In the general chat it's a message to that chat** (`From` "On schedule"), which has no tasks: so comes a morning's summary of all projects; the agent looks with `hegemon task list` and the answer gives the notification. It counts as the user's word (`turnBy`). While the agent is busy, signed out or at its limit it waits. Nobody has one unasked. From there `--project` sets one up in a project.
  - `Next` is kept in `schedules.json` (in the daily copy too). Missed while the computer slept or was off: done once, whatever the number, as soon as the server looks (every 10 s). The computer isn't woken for it. In an archived project the time passes by.
  - If the last run is still on the list (waits, goes, asks the user), the next is passed over and noted (`Over`). One that failed holds nothing up, or a night without a network would end it all; two failures in a row stop the list anyway.
  - A run's task has the ID `<schedule>-<its time>`: a server that died between adding it and noting so doesn't add it twice. What was for once is gone after its time, its task stays in the history.
  - The time is by the computer's clock, days of the month past the month's end are its last day. More than times and days (every other week, "every 20 minutes") wasn't built.
- **Paused before the limit** (`backend/spare.go`, hgm-4gdwq9, Dec 27; the user: "can we put all the tasks on pause when we see the agent is at some 95% of its limit, so that it doesn't die at 0, and take them up again
  automatically once it resets"). The rest is ours, and nothing of it is a setting:
  - From 95% of the 5 hours; from 98% of a week or a month, since 5% of those is hours of work and the reset may be days away. What's left is for the user's chats. **For tasks only**: they go by `taskLimit`/`lowOf`, all else (chats, the
    manager's news, compacts, models, other agents offered) by `limitOf`, the limit really used up. Each limit holds its own tasks (`payer`; Antigravity's Gemini and its others apart; Opus's or Sonnet's own week only those on it); a paused one gives its place to another agent's (`givesWay`).
  - **A task being done is broken off between two steps** (`ease`, `betweenSteps`): not in the middle of a command, an edit, a question or while a message is on its way. Subagents are waited for until 98% (99%), for they use the limit up themselves.
    Commands in the background go on (after the user's Stop Codex's and OpenCode's are ended, here not: `Chat.easing`), and so does `hegemon task run`. An agent woken by the end of one is paused again; Codex, which we wake ourselves, hears of it when it goes on (`Job.Ended`): woken, it began one more step each time (seen live). One whose turn it is to merge is let finish: the others wait for it.
  - It's a Job that waits (`Until`) with `Spare`; the session, the copy and the count of nudges stay, and on going on it's told why it stood (`spareNote`). In the statistics it's a pause for the limit, not work.
  - **After the reset the old numbers wake nobody**: a window whose time is over holds the tasks until the agent itself says how it is now (asked every minute), half an hour at most (`spareTrust`), for one that can't be asked. A better plan or an early reset lets them go too (asked every 10 minutes).
  - **What the user starts, answers or writes to meanwhile is done** (`Job.Own`), to the very end of the limit; "Go on now" on the page of a paused one (`starttodo` for a running task) does the same. A start or an answer by an agent without the user's word waits (`pressing`, `startFrom`).
  - Seen: "Paused till 15:05" on the card, why and "Go on now" on its page, a line under Auto, a notice in the session. One quiet notification for each limit and reset, whatever the number of tasks and projects (`tellSpare`, `spare-told.json`). The chat's agent isn't told by a
    message, which would take from what's left; `hegemon task list` says it.
  - Fields for the app: `limit` with `spare` (percent left) in a task, `spare` in `auto`, `low` in `moves` (not offered for a task). An older app says "the limit is used up".
  - Tests: `spare_test.go`; live, with the limit staged (`lowStaged`): `TOWER_PARITY_ONLY=spare`; the screens: `TaskSpare` (docs/testing.md).

- A task's work (`backend/task_work.go`): status new, in progress, needs you (`skipped` in the code and the API: the question, or
  with `failed` what broke), done.
  - A blocked one doesn't hold up the others, only what continues it. The answer (`answertodo`) puts it first, back in its own
    session. The same on a finished one adds to it.
  - Unfinished work goes to a branch by Claude's own hand (`autoRules`); the server refuses `blocked` while the folder is on another
    branch than the task began on (`offBranch`): the next one would be built on it.
  - The question has to be seen (the user, Dec 24: three tasks waited and it wasn't clear for what, nor how to answer). The report was
    cut at 1000 characters, and the question with its answers is at its end. Now a report is kept whole, and `clipReport` cuts the middle where it's shown;
    cards, the history, the push and the note to the project's chat take `theQuestion` (the last paragraph). `hegemon task blocked` without
    a clear question at the end is refused, with why (`asksClearly`). On the page the report is read from top to bottom,
    the question with its answers last (until hgm-x46w4m they came first: "I read it and don't understand what it's about"). Reports cut before this stay cut: the whole one is in the task's session.
    `TestBlockedQuestion`, `TaskScreen/testQuestion`.
  - A push for each (`notifyTask`): done without a sound, needs you, the queue stopped or waiting; switches in the settings. A tap
    opens the task over what's on the screen (`TaskOver.show`; tried with `simctl push`). Not tried: a real push and its tap; a merge from a branch by real Claude.
  - Tests: `TestTask*`; `AutoModeTests` with real Claude, an answer included.

- **Cancelling a task** (`backend/cancel.go`, `Views/TaskCancel.swift`; hgm-4cb2f4, the user, Dec 25: "a task was made, then things changed and it had to be closed. And there's no such mechanism, to close, I mean cancel it, so that it isn't
  done"). It never starts by itself and stays in the list, the history and the search with when, by whom and why. Deleting is another thing, and leaves nothing. How it works in detail was left to us.
  - Who can: the user (the page's menu, a swipe left in the project's list; a reason may be given), the project's chat (`hegemon task cancel <ID>`, the reason on standard input and required) when the user says so or it follows directly
    from their words, HQ for any project. Not a task's own session: it has `blocked` and `stop`.
  - Any that isn't finished: waiting, at work, waiting for the user, for others or to be merged. One at work is ended that moment with all it runs (`cutOff`), before the rest: giving up the copy takes seconds and goes apart (`clearAfter`); till then no
    other task starts there (`Chat.clearing`). A merge isn't torn in the middle (`landMu`). A long command it had handed over (Long commands, above) is stopped too, and the copy isn't anybody else's until that has really ended (`runsEnded`).
  - What it did: in a copy, committed or not, it stays on the branch named after the task, and the copy is free. A branch with nothing on it goes. In the project's folder itself the changes stay, and the page and the chat are told (`Left`). What was
    merged stays.
  - Stored among the finished ones with the status `done` and the mark `cancelled`, so that an older server, after going back, doesn't take it for work to do. How it stood is in `Was`, for the way back.
  - It counts neither as done nor as failed: not in Done today, the days, the statistics, "usually 5–20m". The history has it on its day, uncounted. In the feed it's a quiet line. It doesn't move its project up the list.
  - The one that was to continue it (`--after`) doesn't start by itself any more, since it mostly made sense only then: `Lost`, said on its card and page; Start or cancel it. The chat is told and has to decide.
  - Done with others in one session: the others go on; that session is told to take out what was for the cancelled one, which is kept on a branch of its ID, and `hegemon task land` refuses commits that name only cancelled tasks (`cancelledIn`).
  - A task of another project that waits for it wakes: "Cancelled in …", with why. What it had asked others for itself: cancelled along with it if nobody has begun it and nobody else waits for it; what's begun goes on there.
  - The last one of a shared session: all that's left on `<lead>-together`, uncommitted too, goes to the branch of its own ID (`freeShared`, `ownBranch`), which is what the texts name and where "Return to work" looks. While others of that group are at work on the shared branch,
    only what's committed for it is copied (`keepOwn`); if its own branch has something else on it already, the shared one stays and is shown on the page. `TestCancelLastTogether`.
  - "Return to work" (the page, a swipe right, `hegemon task restore`): in its own session from where it stopped, told that it had been cancelled and why. One that waited for the user asks the same again. What was to continue it does so again,
    unless it was started meanwhile. Until then it's closed: no box to write to its agent.
  - `TestCancel*`; `CancelTask` (UI tests), staged by `tools/stage-cancel.py`; probe `cancel` (`docs/parity.md`).
- **Undoing what a task changed** (`backend/undo.go`, `Views/TaskUndo.swift`; hgm-n65yh2, Dec 31: tasks merge by themselves, and there was no way back in the app). On a finished task's page, ••• › "Undo changes" («Убрать изменения»; never "cancel", which is for one that isn't finished): a panel says what goes and what doesn't, then one button.
  - **One new commit** that reverses the task's own commits, history is never rewritten. Made from the pieces of `task_changes.go`, file by file, three ways (`reverse`, `takeBack`), in git's store alone: no working folder, so the panel's look is the real thing done and thrown away. Others' later work in the same files stays (`kept`).
    Last line of the commit: `Undoes: hgm-…` or `Returns: hgm-…`, deliberately not `Task:`, or it would count as the task's own work.
  - It moves main and the project's folder by the tasks' own way (`workplace.move`), so what isn't committed stays on top. It waits while a task has the turn to merge or works in the folder itself (`Undoing`, done by `stepUndos` before the next one gets the turn); it can be called off. If it then doesn't go: a card on the page and a notification.
  - **Can't be done cleanly: nothing is touched**, the panel says why and offers the task's agent, which takes the task up again in its own chat (`undoNote`). The app knows it was done by the commit's last line (`undoneByAgent`). Why: the same lines changed since, or not committed there; a commit shared with another task; done in the folder itself with commits that don't name it; commits git lost; over 100.
  - **Not promised**: what was installed, deployed, sent or made outside stays, and the panel says so. Nothing is pushed or installed by it; if the commits were pushed, the panel says the remote stays as it is till the next push. Checks aren't run on the result either.
  - It can be brought back, and undone again, any number of times (`Todo.Undos`). A task gone on with after its undoing has its new work in the project: then that is what can be undone (`toReverse`).
  - The project's chat is told (`newsUndone`, `newsReturned`), with the tasks that go on from it and the project that had asked for it; its list of tasks says so too, and so does the note of a session that goes on from there (`undoneBefore`). The panel warns of tasks that go on from it (`builtOn`), it doesn't touch them.
  - No button: no commits of its own in the project itself (no git, nothing changed, work left on a branch in `repos/`). The commits are there but not in main any more: the panel says there's nothing to undo.
  - `TestUndo*`; `UndoTask` (UI tests), staged by `tools/stage-undo.py`; probe `undo` (`docs/parity.md`).

- The tasks' block on the main screen (`TodayBlock` in `Views/AllTasks.swift`), above the chats, over all projects. The user, Dec 25, of "Tasks today" with four counts: "it isn't
  even obvious it can be tapped", nor how to see the tasks or search them. Of three drafts (`tools/tasks-entry-drafts`, on made-up tasks: `home.png`, `screens.png`; 1 the four counts
  under a title, 2 four tiles and a screen with tabs) they picked 3: the title "Tasks" with "All ›" (`HomeHead` since Dec 31, above) opens all the tasks; three counts, needs you, in progress, open, each its section (a fourth, waiting, while there are such);
  a line for each task that needs the user, which opens its page; under a rule "38 done today" with the last 14 days in small bars, which opens the history at once (our reading: today's
  are on top there, and before it was two taps away). Only that line counts a day, so only it says "today" (a bare "Today" for all of it was unclear, Dec 24).
  Those running are in their projects' rows (below), not here too.
  - The bars (`LatelyBars`) take `store.taskDays`, asked for when the Mac is there and once more when a new day begins (`refreshTaskDays`), not at each finished task: it's all the days there
    are. Today's bar is the count beside it, from the list. A server without `tasks/days`: no bars, the rest works.
  - (Open is called "Not started", «Не начаты», since Dec 29: `docs/language.md`, The words.)
  - **Waiting** («В ожидании»; hgm-9tcqy7, the user, Dec 27: "why does it fall into Open, when it's obviously paused"): a section between In progress and Open for all that was begun and waits: for a long process, for others' work or an
    answer, to be merged, for its turn, or stopped ("Stopped", was "Open"). In Open are only those not begun. It's there, and has a count in the block, only while there is such a task. In the project's list, on the screen of all tasks, in the search and the block alike.
    - One place decides, `Todo.stage` in the app; `Todo.status` stays the server's four states, for what can be done with a task. Color and icon go by the stage: violet, an hourglass. The server knows nothing of it.
    - Not called "Paused": that's a task near its agent's limit, which stays In progress. One that keeps its place while its process runs (`keeps`), or waits in its session to be merged, is in Waiting too, unless its session does several.
    - The queue on the server is one. Dragging goes within a section, and those of the other keep their places in the queue (`moveTodos`). `LongRuns/testSections`.
  - The screen, "Tasks": a search on top, then Needs you, In progress, Waiting, Open (by project; the project's name opens its tasks), and Done today under a card with the bars, which leads to the history.
    It's about now and stays short (the user, Dec 24): of those done today the latest 5 (107 a day was 107 cards), then "All 107 done today" to the history;
    those done earlier are only there. The icon at the top right and the row "Done earlier" went, Dec 25. The list
    message carries the tasks (`allTasks`: open ones, everything finished in the last day, up to 150, older ones to 30).
  - The day starts at 5:00 by the device's clock, not at midnight (the user, Dec 24, over the last 24 hours or midnight: at 00:06
    "Done 0" after an evening's work looked like a bug). Before 5:00 what was done since 5:00 yesterday is still today's. One rule,
    `TaskRow.today(at:)`, for the count and Done today, so they agree; both look again each minute, so the day also
    turns with the app left open. The server's last 24 hours always cover it (but for an hour on the night clocks go back, and
    then only past 30 finished tasks).
  - Order: by project name, then the project's own order, the same in every message (`allTasks` sorts; `allChats` comes from a map,
    in random order). Until Dec 24 it didn't, and Today's lines jumped with each update. The user suggested re-sorting at most every
    30 s; not needed, as updates don't change the order: a line moves only when a task starts, ends or needs the user.
  - It's a plain `ScrollView`, not a `List` nor lazy: those guess heights, and opened at a section they landed past it.
  - The search there (`TasksFound`, Dec 25) is over all the tasks of all projects: those not done by state, then the done ones, the latest first, older pages on the way down. It's the
    history's call with `open=1`: the first page then has `open`, those not done yet (`foundOpen`), found by their whole texts and questions, which the app has only clipped. An older server sends none:
    then the app looks through what it has of them. The history's own search stays over the done ones. A search on the main screen that finds tasks too: left for later (the user, Dec 25).
  - **A new task there** (hgm-yuhhgv, Dec 31; `NewTaskSheet.swift`, `Model/NewTask.swift`, `backend/new_task.go`): "New task" at the bottom opens a panel with the projects (the last one used here first, then by
    recency, a search from nine on; none to choose with one project) and the chat's own box, so dictation, pictures and files work as there. The keyboard stays down, as in a new project's draft: the microphone is large and the projects are in sight.
    - It's a message to the project's agent, who makes the task, as in the chat: `POST /api/chats` with `task: true` (the project's chat is found or made). That mark tells the agent a task is meant, keeps the chat's open
      question from being taken for answered by these words (they weren't written under it), and leaves the chat unread.
    - The panel stays till the computer has it; if it fails, the words are back in the box with the reason. Then a line on top of the tasks follows it (`AskedTask`): given, being written up, and it goes as a newer task of that chat comes. If the agent
      ends its turn without one, the line says it answered in the chat; a tap leads there. Kept in memory only: the message is in the chat anyway.
  - `AllTasks/testNew` (`tools/stage-new-task.py`), `NewTaskTests`, `TestNewTaskFromOutside`. `AllTasks/testAll`, `testDone` (the numbers agree) and `testSearch` on a staged server (`docs/testing.md`); `TestSearchOpen`.

- The feed, "Activity" / "Лента" (`Views/Feed.swift`, `backend/feed.go`; hgm-3uv5rf, Dec 25). The user: "we lack a feed of updates... what tasks were created, what happened. For all projects at once", and
  "everything else has to be super simple", so no settings, filters or search; where and how it looks was left to us. The last line of the tasks' block is the latest thing that happened, live, and opens it.
  - The other screens say how things are (all tasks: now; the history: each done task once, with search and counts); this one is the order of events, so rows on the ground, not cards. A done task and one
    that needs the user have a filled mark and their words; added, begun, answered are quiet. A question is pink only while it still waits.
  - Nothing is kept for it: it's read out of the tasks' `events`, so the past was there at once. `feedOf` says what's news: added, started, asked, failed, answered, done, reopened, cancelled, restored, and new projects (the chat's `created`).
    Not the steps, merges, agents' talk between projects, a question passed to another agent (`askedAgent`), a word to a task at work. A start within 2 minutes of being added or answered is one row with it.
    A real day had 476 such events (Dec 24), hence the folding. Deleted tasks and projects in the Trash aren't in it.
  - `GET /api/tasks/feed?after=`: 50 at a time. The latest goes with the list as `feed`, without its words; a server from before sends none, and the line isn't there.
  - A tap: the task's page over the feed (one the app doesn't have is asked for by its key), a new project's chat.
  - "New since last time is above": a line under what came since the feed was last open on this device (`feedSeen.<computer>`). Something new comes in at the top only while the top is on the screen.
  - `TestFeed*`; `Feed` in the simulator.

- The history of done tasks (`Views/DoneHistory.swift`, the chart in `DoneChart.swift`; `backend/task_history.go`, `task_days.go`; Dec 24). The user
  asked for a chart of how many were done "today, yesterday and so on", then how to show the tasks themselves when there are "hundreds, thousands". Of what
  was offered they took "only the history with a search": chart on top, tasks by day with counts below, older ones fetched on the way down, a
  bar leads to its day, a search by title, text, report and key, a filter by project. Not taken now: a mark for reports not looked at yet,
  and tasks' importance. Opened by the main screen's line of done ones and by the card over Done today (above).
  - A bar doesn't scroll the list: the list begins at the end of that bar's day, week or month (`before`) and goes on down from there, so a
    day a year back opens at once. "To today" brings it back. Our choice, as the bars' looks: days, weeks or months, each with its
    number, so no axis; days before the first task are empty places that fill the width.
  - The projects are chips with the picked bar's numbers (or the search's), in place of the chart's card "By project" and tiles, which would have
    pushed the tasks off the screen. The chart follows the project; a search hides it.
  - Both calls go over the whole store: `GET /api/tasks/days?tz=&q=` (`{day, n, projects}`) and `GET /api/tasks/history?q=&project=&before=&after=`
    (40 at a time, `next` is the next one's `after`; `project` is the shown name). Search: every word, anywhere, ё as е; `found` is the piece of
    the text around it when the title and key don't have it, shown on the card. The lowercased texts are kept (`searchTexts`): 10,000 tasks
    with long reports take 0.4 s the first time, then 7 ms.
  - The 5:00 rule is on the server a second time (`dayOf`, `dayHour`): change it together with `TaskRow.dayStart`; the bar, the day's title and Today's
    Done must say the same. Projects in the Trash don't count, as in Today; those whose chat was deleted do, but their tasks can't be
    opened (an alert). Today's count itself stops at `allToday` (150), the bar doesn't.
  - Asked again when the finished ones in the app's list change, but only at the top of the list: further down the rows would move under the finger.
  - A horizontal strip on this screen needs `.scrollBounceBehavior(.always)`: iOS 26 takes a drag it doesn't use for Back.
  - `chat.rows`: the clipped card a task's page shows until the whole task comes by its key (`find`).
  - A project's own list still shows its last 30 finished ones, with no way from there to the history.
  - `TestTaskDays`, `TestHistory*`; `DoneHistory` in the simulator, tried with 8,700 tasks over 420 days.

- How long tasks take (hgm-559yuf, Dec 25; the user asked for statistics, drafts in `tools/task-stats-drafts`, on made-up tasks). From a task's `created`, `runs` and `events`: work is the runs, the queue is
  before the first and after an answer, waiting for the user from `asked` or `failed` to `answered`. Noted since Dec 25 (`backend/task_pauses.go`): `pauses` of a run, when it stood still (its turn to
  merge, a limit, the next try after an error), which are in the work's time for tasks from before; `queued`, since when it could start by itself, if that was later than `created` (its Auto was off, or it continued another).
  Every change of a task's state goes through `setAuto`, so that's where the pauses are noted. `TestPauses`.
- The statistics of tasks (`Views/DoneStats.swift`, `backend/task_stats.go`, `GET /api/tasks/stats?tz=&days=&week=`; Dec 25). The user asked for all six: times and how they change by week, where the time goes, the agents'
  hours and records, how many went without them, by project and model, and a forecast on a running card. Of three places (four numbers under the chart; a tab; one bar under the chart) they picked the tab:
  `DoneHistory` is now "Tasks | Statistics | Usage" (the last from API 14, also in Agents, docs/engines.md, Token usage), the old screen is `DoneTasks`. It stays in place under the statistics, so its search and scroll are kept.
  - Medians. Nothing is said of what's usual with fewer than 10 tasks (`enough`): "—", no percent, no week's bar, no forecast. The weeks are of all the time, shown from two that have enough. No money, and no conclusions in words.
  - A task that starts by hand or continues another has no queue before `queued`; one from before that was noted (no `queued`) isn't in the queue, the total or "Where the time goes", only its work is. The time between done and
    reopened is nobody's. Tasks done in one session (`with`) are out of the usual work, and are one agent in the hours. The hours are of tasks not done yet too, without the pauses, split at 5:00.
  - Broke off with no answer after it (tried again by hand): all of the wait is the user's. Runs from before there were runs (no `how`) don't count.
  - The Claude model: `ran`, noted as the task is done. Older ones have it read from the last 8 KB of the conversation's file (`oldModel`), once each: the conversation itself is never loaded for this.
  - The forecast is `usual` (20th to 80th percentile of the work of the project's last 200, rounded) and `began`, a moment so chosen that the time since is the work so far: the card shows that in place of its age, as the two are
    compared. `began` comes for every running task, `usual` only for one alone in its session with enough done: until Dec 25 those without a forecast showed their age as if it were work ("1h", six minutes
    after the start). A running card shows no time at all rather than its age (just starting, an older server), and counts on by the minute. Kept per project in `taskStore.usual` until a task of it is done. On an iPhone it's a line of its own above the badge, there's no room beside it.
  - 10,000 tasks take 25 ms. `TestTaskTimes`, `TestTaskStats`, `TestUsual`, `TestStatsFast`; `DoneStats` in the simulator; on the Mac `-demoScreen stats`. In a chart by week the unit is in its title: "48 мин 50 мин" ran together.

- The running tasks in their project's row (`RunningLine`; the user, Dec 24: see it in the list and drop into its session): the project
  has its two lines of message as any other, and below them each running task is a small card of one line, 46 pt high, with a card's mint
  edge, the running icon and its title (not the last step: it changes all the time). A tap on it opens the task's session, on the rest the project's chat.
  - Until later that day the title took the preview's second line, so that the row kept its height. That was our idea, not the user's, and they
    turned it down: they hit now the project, now the task, and "another user won't even understand it's there". Keep it a thing of its own.
  - The row grows and shrinks smoothly by `Unfold`, a height animated frame by frame. The list itself sets a row's new height at once
    and slides what's in it: with a plain `if` the project's name jumped by half a task (seen on video).
  - The server calls a chat with a running task "working" on the task's title; `ChatRow.busy` tells that from the chat's own turn.
  - The project's button and the tasks' are beside each other in one row, each with a style of its own (`RowStyle`, `RunningLineStyle`): with
    the list's default style a tap above a task opened its session on the iPad. Swipes and press-and-hold are the whole row's, the project's.
  - `TaskOver(session: true)`: the session is the screen, its header leads to the task's page over it, and Session on that page back to it.
    From the page it's the other way round: the session is over the page, the header leads back. So never a pile of the two. The session's
    room stays open while the page covers it (`covered`), and is closed with the screen.
  - The session's header is the task: title, state in its color, key (`Todo.stateName`); also "About the task" in its menu.
  - A task running in a project folded under All projects shows only in Today's count: taking the row out would move the list.
  - `RunningTask` (UI tests, phone and iPad; `testRow` taps both sides of the border; `testEnds` last, staging in `docs/testing.md`). On the Mac the header's tap wasn't tried.

- The project's tasks and the page (`Views/TaskList.swift`): full screen on the phone (in a sheet a drag to reorder pulled the
  sheet down), a sheet on the Mac. It only lists: its box for a new task went on Dec 24 (the user: "we'll create all new tasks
  through the chat"), and with it the composer's task mode (`asTask`, `onTask`) and the capsule lighting up. An empty list says where
  tasks come from (`whence`). HQ has no tasks of its own: its capsule counts and opens those of all projects (`countedTodos`, `TaskOverPage`). `POST todos` stays on the server; the app calls it only in Debug, `-demoTasks "<text>|<text>"`,
  which is how UI tests add them (`Tasks.add`). The capsule over the chat's box opens it, at
  the right end: the icon in the state's color and "3 tasks" ("Tasks" with none open, our choice: it's the way to the finished ones). On a wide screen it shows and hides them beside the chat (`docs/mac-ipad.md`, The tasks as a third column).
  Until Dec 24 it had the count and "+ Task", which opened the same screen; the user had "+ Task" removed. The capsule was picked by them of three looks; a tab of the box, two capsules and press-and-hold on Send were tried before.
  - What's attached to an answer (hgm-dmf887, Dec 25; `backend/answer.go`): pictures, files, a secret, also with no words. To a running task it goes at once; else it waits
    in `todos/<id>-answer.json` (`Todo.AnswerWith` is what the app shows) and goes with the answer. The files are hard-linked into the session's message (`lend`), so a restart
    or another agent finds them. The secret is the project's. The app sends these to `answerwith`, not `answertodo`: an older server would drop them without a word, this way it refuses.
    A ready answer takes along what's attached in the box, with the words there (they say what a secret is), since the page closes; words alone stay in the box.
    With files the page stays until they're uploaded. If it fails, everything is back in the box. `TestAnswerAttached`, `TestAnswerWithTask`, `TaskAnswer` (UI).
  - Answered in the project's chat (hgm-vnnr5x, Dec 25): `hegemon task answer` takes along the pictures, files and secrets of the user's last message (`answerFromChat`,
    `lastAttached`) and says so to the chat's agent. Once per message: a second answer to the task from the same message goes without them (`Todo.AnswerFrom`). Such a secret is
    the chat message's: the session gets its ID, and deleting the task before the answer went leaves it (`todoExtra.Lent`). Chats already going hear of it by `promptRev` 20
    (`answerNote`). `TestAnswerFromChat`.
  - A page's box (`draftID: "task:<id>"`) talks to the task's agent, whatever the state ("A talk on the task's page", below). A new
    one has Change in its place, no box.
  - A tap or a drag on a task's page puts the keyboard away (`.interactively` never did: the box follows the keyboard itself). A lifted row
    is drawn by its own shape (`.contentShape(.dragPreview, ...)`). Don't fix the page's content to the screen's height
    (`containerRelativeFrame`): it squashed the text field to nothing.
  - In `TasksLine`, keep `.geometryGroup()` outside its animations: without it its words left the composer as the keyboard closed.
  - Test ids: `composer.field|mic|send|plus` + `.task` / `.session`; `tasks.close`, `tasks.empty`, `tasks.auto`, `task.auto`.
    `Tasks/testTasks`, `testDictates`, `TaskScreen`, `AutoModeTests`. Not tried by hand on the Mac.
  - An empty chat's snapshot had `items: null`, which the app can't read: a project never talked in didn't load, and its Auto
    switch showed off while the queue was on (`TestEmptySnapshot`). Until a chat is loaded the switch is disabled.
  - The app works with a server from before this too (`todo.auto` is nil then).

- Titles (`backend/todo_titles.go`; the user asked, Dec 24): whoever adds a task writes its title with it, `hegemon task add --title "..."`:
  the chats on Claude and Codex, the tasks' own sessions. The rules ask for it always, 2 to 6 words (`titleArg`); chats already going
  are told once (`titlesNote`, `promptRev` 13), the tasks' sessions get their rules with each task. For a day it was DeepSeek's work, from
  the text alone: the chat knows what the talk was about, the title is there at once, and the text doesn't go to OpenRouter.
  - Without `--title` a task is added all the same, and the command's answer asks for one next time. Nothing makes up a title then: the
    text is shown in its place, as for a task added over the app's API. A text changed without `--title` keeps the old one.
  - It's shown wherever a task is named (`Todo.name`, `title ?? text` in the app), and the task's session gets it too (`keyNote`).
  - `TestTodoTitles`, `TestTitleRules`, `Tasks/testTitle`. On a scratch server Codex runs commands in the login shell's PATH, so it finds the
    installed `hegemon`, not the one being tried (`ZDOTDIR` in `docs/testing.md`).

- A task's text is changed by the project's chat, not by hand (`backend/task_edit.go`; the user, Dec 24: it's rare, the chat writes the text
  anyway). Until then the page had a text field and a box that added to the text.
  - Change on a new task's page (a capsule where the box is on the others, and in the menu) opens the chat with "hgm-…: " in its box, the keyboard
    up (`Push.mention`, `Composer.mention`). What was typed there stays, before the number; a number that's there already isn't put twice.
    The chat opens as from a notification (`Push.opened`), so the pages over it go; one borrowed for the page isn't closed with it then.
  - The chat reads the task whole (`hegemon task show <key>`) and rewrites it (`hegemon task edit <key> --title "..."`, all the new text on
    standard input): `editPrompt`, told to chats already going by `promptRev` 14. Attachments stay, those of the user's last message are added.
    The card comes at the chat's end (`showCard`).
  - Only a task that waits is rewritten. For one being done, asking or done, `edit` isn't the way: the user's words go with `task answer`. If it starts
    while the chat writes, `edit` still works and the new text goes to its session: at once, or by `startTask` after the first message
    (`Todo.Changed`, `tellChanged`). `TestEditTask`, `TestEditAsItStarts` (the two at the same moment, 25 times).
  - Who does it, its model and level: `hegemon task model <key>`, for a task under way too (`docs/engines.md`, "Who does a task").
  - In HQ there's no Change.
  - `PATCH todos {text}` stays for apps from before. `TaskChange` (UI tests): `testDraft` staged by `stage-tasks.py`, `testChange` with a real model.

- The task's card (`Views/TaskCard.swift`; the user, Dec 23, evening: one look everywhere): the same in all projects' list, a
  project's, and the chat. Of three (`tools/task-card-drafts`) they picked the colored edge: title and text on top, to scan;
  state, time and ID on a quiet line below, the project's name over the title only where projects are mixed. No play button ("what is
  it, and why does it push everything aside"). One alone starts by a swipe to the right or from its page's
  menu. The grip is on the last line, so it moves nothing.
  - Attachments (pictures, files, secrets) are a quiet paperclip after the time, with a count from two on; VoiceOver says what they are
    ("Attached: 1 picture · notes.txt"), the page lists them. Until Dec 24 the first picture's thumbnail stood at the right: it couldn't
    be made out, narrowed the text and moved the ID (the user had it removed). The server still sends it (`thumb`), the app doesn't read it.
  - Color (the user, Dec 23, night: all gray, the cards were sad and looked inactive; "Next" wasn't clear as a status): the state is a
    badge with an icon, in the edge's color, on a flat `Theme.raised` card (the color also washed in from the edge as a gradient until Dec 24, the user had it removed): Open link blue, In progress and Done mint (Done paler, with a check), Waiting violet, Needs you
    pink. One place, `Todo.Stage.color`, also for section titles and Today's counts. A new task is always "Not started" ("Open" till Dec 29); what it
    waits for ("starts next", "you start it", "after the one it continues" where an older server doesn't name it) is in the quiet text beside the badge.
  - The page (`TaskDetails`, `TaskPage.swift`; hgm-x46w4m, Dec 25: "in one place there's now the task's text, now the agent's words, and I can't tell whose they are"): the same parts in the same order in every state.
    1. The card's head larger: the project, title, state, number. The project's name is there always, wherever the page was opened from (hgm-xxqya4; the user: "why is there no project on a task's page? Which one does it belong to?
       It should be shown as on the card"), but not with one project only (`store.among`). In 15, as on a question's page. A tap opens the project's tasks over the page (Close is the page again); on a page opened from that list it goes back to it (`toList`),
       so lists don't pile up. `TaskBack/testProject`.
       No colored edge at its left, in any state (hgm-r4ft4u; the user: "not particularly useful"): the head stands at the same left side as the text below, the state's badge has the color. The cards in lists keep theirs.
    2. What was asked for, with no label. Always here and never in place of anything. Whole till the agent has written something, then folded.
    3. The agent's place (`place`), under a line, with a heading in the state's color (`placeName`: Not started yet, How it's going, Question, What went wrong, Result) and who writes. What it says is read from top to bottom, its question and the answers
       last: don't pull the question out of the text. Then what was said about it. That it asks is seen at once from the state and the heading; "To the question" over the box leads there while it's out of sight.
    4. Who does it, tasks of the same session, links, commits, the history. All else is in the ••• menu. No big Start: it took all the attention.
       **The page's menu** has to fit a small iPhone without scrolling (hgm-q6tbxz; the user, Dec 29: "the menu looks crooked, not all of it fits, there's a scroll"): every item in one line in both languages, no explanations under
       them, nothing the page has a button for ("Change" was there twice). "Continues the previous one", "Changes no files" and "Goes alone" are switches with their explanations in a panel behind "How to do it" (`TaskWays`).
       A new item that needs explaining goes there. `TaskMenus/testLook` measures it.
    - `Folded`: one rule for all long texts on the page: 4 lines and "Show all", only where at least 8 are (as much is hidden as is shown). The history folded 12 lines to 9, and "Show all" opened next to nothing.
    - A card in a list or a chat: the title, the state and one line of what matters now with its name (Question, Result, Now). A new one has no line: its text there looked like the agent's words.
    - `TaskTalk/testStates`, staged by `tools/stage-talk.py`.
  - A talk on the task's page (`backend/task_talk.go`; the user, Dec 25: "I want to ask before I answer"). A tapped answer is the decision, the task goes on and the page closes. What's written in the box is a talk (`saytodo`, API 6): the task stays in "needs you" with its question and
    buttons, its agent answers on the page. No switch between the two: the agent tells from the words, and says "they have decided" by `hegemon task go`; when in doubt it answers and goes on waiting. `hegemon task blocked` in a talk puts a new question in place of the old one.
    - It doesn't wait for the queue nor count among the tasks at once. The session is opened read-only in the project's folder (`settleIn`), so nothing changes until it's decided; `done`, `step` and the like are refused. A session that's doing another task takes the words as they come.
    - A finished task is talked to the same way: a question is answered, more work reopens it.
    - Kept in `Todo.Talking` (a restart sends the words again, twice at most) and in the events `said`, `replied`, `silent`; the app gets the last report and what came after it as `thread`.
    - A reply is a quiet notification of its own, not "needs you" again. The project's chat hears of a talk only when the question changed or it was decided: a talk is not an answer.
    - With an older server the box answers as before.
    - `TestTalk*`, `TestReplyAtWork`, `TaskTalk/testTalk` (UI), probe `talk` (`docs/parity.md`).
  - One way to open a task from anywhere (`Views/TaskOver.swift`; the user, Dec 24: from the main screen Back fell out into the project's
    chat, "make the task a separate screen"): its page alone, over the place where it was tapped, so Back, a swipe from the left edge, an
    answer or Delete lead there. Today, all projects' tasks (at the same scroll), a chat's card, a key in a text, a notification. Only
    from the project's own list is the page inside it. A project's name in all tasks opens its list the same way, over that screen.
    - `.taskOver($over)` on a screen: a cover; a page beside the list on the Mac and the wide iPad (`docs/mac-ipad.md`, Pages and panels). Not pushed on the stack: `ChatScreen` lets the chat's model go once
      covered. An error that comes after the page closed shows below it (`late`).
    - From outside the chat it's opened `borrowed` for the page: it doesn't count as read, and closes with it. Until it has loaded, the
      card's head shows (`TaskDetails.row`, clipped); a finished one past the chat's last 30 comes by its key (`find`).
    - A notification (`TaskOver.show`) presents by UIKit from the top controller, over whatever is open, another task's page too: SwiftUI
      can't present from a screen that's covered. `.overFullScreen`, or the chat below would close. A page on screen hides its own notifications (`Push.visibleTasks`).
    - A chat opened from a notification first closes the pages over the list (`Push.clearPages`), or it came up under them.
    - A chat's card opens always, one finished long ago too (found by its key); only a deleted one, or one started in the chat, is off. It was off and dim for as long as it was on the screen (hgm-r9ggb5, Dec 25): a new card and
      the list with its task come in one batch, and `withAnimation` around the list first drew the card with the old list; SwiftUI then lost the change for a view it had only just drawn. So **no `withAnimation` in the model after another
      change in the same turn**: set the values, and animate on the screen (`.animation(_:value:)`). A log line that reads another of the model's fields hides it. `ChatTaskLive`, staged by `tools/stage-talk.py $S card`.
    - `TaskBack` (`testToday`, `testAll`, `testPush`, `testAnswer`), `TaskScreen/testChatCard`, `TaskLinks`.
  - The page's commits and session (`backend/task_session.go`, `Views/TaskSession.swift`; of two mockups, `tools/task-page-drafts`,
    the user picked sections, not commits as lines of the history): `work` in the app's task, made from `runs`: commits by repository
    (its name only if it isn't the folder itself), those left on a branch apart ("Unfinished", "Not merged" once done), the time of all runs.
    A branch counts if it was made or moved during the run, or was unfinished after the one before, and HEAD doesn't have it.
  - The way into the session is a card of its own, "Task's chat" ("Чат задачи", the user's word for it), right under the agent's heading and before its words (`TaskChatRow`, `task.session`): the same in every state, and seen without scrolling
    (hgm-ygjsww; the user: "how do I get into the task's chat? I see it here, but it isn't so noticeable"). The only way in: "Full log" ("Ход работы"), small and gray at the right of the heading, went with it; it wasn't found, and sounded like a technical log.
    Before that it was a gray line under the text (a long one hid it), then a card under the head (`SessionRow`), whose words repeated the state; so the card's second line says what's inside, not how the task stands.
    Not there before the first go. In the history a dot on a line for each event: Claude's mint, a question or failure pink, the user's blue. No gradients and no big buttons, both turned down before. `TaskScreen/testPages`.
  - Under it "What changed", the files and lines of the task's own commits: `docs/files.md`, What a task changed.
  - "Task's chat" opens the task's room as a chat, live, only to read: "Write to Claude" at its end leads to the task's page. It had a box too until hgm-x46w4m: two places to write to one agent, and the answer to be looked for in both.
    Old tasks without a room show their part of the project's chat (`GET /api/chats/:id/session?todo=`; found by the session named in each `fresh` item).
    `TaskScreen/testSession`, staged by `tools/stage-task-page.py`.
- The task store (`backend/tasks.go`; the user asked, Dec 23, step 1 of the plan's "Next"): a task belongs to its project
  (`folderKey`: `hegemon`, `idea/<name>`, "" for HQ), one file each in `<state>/tasks/<key>.json`, kept with its whole
  history: no limit of 30 done or 40 steps. The chat still holds its project's open and done tasks in memory
  (`c.todos`, `c.doneTodos`) and works on them as before; `todosChanged` writes them (`saveTasks`, only what changed), the
  chat's file no longer has them. The app's list still gets the last 30 done (`doneList`), and steps made from the timeline (`forApp`).
  - Key `hgm-k7f3xq` (why: `docs/tasks-plan.md`), on the card's last line, copied from the page's menu; Claude is told it with the task
    and puts `Task: <key>` in its commits (`keyNote`). `findKeys` finds them in text, not inside base64.
  - On the task's page a tap on its number copies it, with "Copied" over it as for `inline code` (the user, Dec 24; `CopiedKey`, `TaskScreen/testKey`).
  - Timeline (`events`): added (by `claude`, or `talk`), edited, started, step, asked, failed, answered, done, reopened, cancelled, restored, undone, returned, chat.
    Entries are kept and sent whole, up to `maxEntry` (2000 characters; steps were cut at 300 until Dec 25, and older ones stay cut); cards get the last step
    at 300. The page shows them whole (the user: "it's interesting to read"), a long one folded (`Folded`, the rule is at "The page"). `TestLongStep`, `TaskScreen/testHistory`.
  - Every text of the history begins at the same place (the user, Dec 27: the date before the time pushed the first entry of a day to the right). The day is a line of its own over its entries (`TimeStamp.dated`, from midnight,
    not from 5:00 as in the lists of done tasks), left out if all is today's; the times' column is as wide as the widest time of the user's clock, 24-hour or AM/PM. `TaskScreen/testHistoryDays`.
  - Runs (`runs`): each go at the task, its session, how it ended, and per git repository in the folder (the folder itself,
    or up to two levels down: `findRepos`) the branch, HEAD at the start and the commits since. `blocked` is refused while any
    of them is on another branch than it began on (`offBranch`). None without git.
  - The status `chat` is only on old tasks: until rooms, one started by hand went into the conversation and left the list.
    Delete removes its file. A project renamed takes its tasks (`moveFolderState`); its folder put in
    the Trash leaves them under `trash/<key>@<time>`; a chat deleted alone leaves them to the folder's next chat.
  - `GET /api/tasks?project=&status=&key=`: the store, whole, the latest first. With `key` alone (`findTask`): that task as the app
    shows it, and its project's `chat`; the app opens links with it.
  - A task's text is Markdown when Claude or Codex wrote it (`Todo.isMarkdown`: `by`, or it was edited later; the user asked, Dec 24), shown
    as an answer is (`MarkdownView`) on the page and as the first message of its session (`\.taskMarkdown`; `hugs` in the bubble). One typed by
    the user, and their answers, stay as typed. Cards, rows and the history have it without marks: `Todo.plainText`, `Todo.name`, `MD.plain`,
    which knows blocks (a list's items after "•", no fences) and a text cut in the middle of a mark. A selection ends at a code block, so
    the page's menu has "Copy the text", all of it as written. Files it links open from the Mac as a report's do (`sendTaskFile`; not from
    the user's own text). `TaskMarkdown` (UI tests), staged by `tools/stage-task-markdown.py`.
  - A key in a text is a link to the task (the user, Dec 24; `Views/TaskLinks.swift`): in answers, tables, the user's messages, a
    task's text, result and history. `TaskKey.link` marks it as `hgm:<key>`; the text sets `TaskLinks.tapped` (an object in the
    environment: a closure there would redraw every text), and `.taskLinks(chat)` on the screen opens the page over it, so Back is
    where the tap was. Pages open over pages, not pushed: `TaskSessionView` drops its chat once it's covered.
    - Its look, one everywhere (the user, Dec 24: a color and maybe an icon): ◆ and the key in JetBrains Mono, violet, no underline;
      `TaskKey.label` alone (cards, headers), `LinkedText` in SwiftUI texts (titles, previews, history), `SelectableText` where the text can
      be selected, `TaskKey.link` in answers. The color and icon weren't said: violet is the tasks' own and no state has it, the diamond is
      the app icon's. Compared with ◇ and # in `tools/task-key-drafts/icons.jpg` (`-demoKeyIcon <character>`, Debug).
      The icon must be a character of the font: a picture (`NSTextAttachment`) in a text view crashed the app when a key was held (UIKit's drag
      code), and SwiftUI's Copy then left no plain text. The diamond carries `.taskMark`, and `Clipboard` leaves it out.
      A key is never split between lines (the user, Dec 24): it's shown with U+2011 for its hyphen, also inside a longer `code`. `.taskMark`'s
      value is what a character stands for ("" the diamond, "-" the hyphen), and `Clipboard.clean` puts it back for Copy, a tap on
      code, Share, Look Up (`text(in:)`) and dragging. Anything new that reads a text view's text must go through it, and a UI test looks for
      the key with U+2011 (`TaskLinks.shown`). `testWhole`, `testShare`.
    - `code` that is only the key is a link; a key inside a longer one (a command) isn't, a tap still copies it whole. Held: Open, Copy.
      Not links: tool cards' output, code blocks, thinking, cards.
    - Not in the chat's lists (another project's, or past the last 30 done): fetched, kept in `ChatModel.found`; an unfinished one is
      only to read until the chat has loaded. The other chat is opened `borrowed`: it doesn't count as read, and closes with the page. No such task: an alert.
    - `TaskLinks` (UI tests), staged by `tools/stage-task-links.py` after `stage-tasks.py`.
  - Moved from the chats' files once at startup (`migrateTasks`; a copy of each file as it was in `chats/pre-tasks/`).
    On Dec 23 that was two new tasks of hegemon's chat. `TestTaskStore`, `TestTaskMigration`, `TestFindKeys`, `TaskScreen/testKey`.

