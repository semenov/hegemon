# One project, one agent (hgm-v8b3wf, Dec 25)

The user: many will have one agent, two at most, and one or two projects; "the main screen is practically useless" to somebody with one, who doesn't switch.
Theirs (four agents, many projects) has to stay as it is unless they pick otherwise.

## What the app did already

- The limits: a ring for each agent that's ready; fewer than four have more said beside them (since Dec 31, `docs/settings.md`, With one, two or three agents). The model panel has no tabs with one agent, and none of an absent one (`offered`): seen with Claude alone and with Claude and Codex.

## What was wrong (looked at with `tools/person.sh`)

- **A project nobody has talked in yet is hidden**: with the only folder there, the list shows zeros, Planning and a folded "All projects · 1".
- No projects: "No chats yet" stands above the limits, and under it a block of zeros and Planning; what to do first isn't plain.
- One project: Planning, for choosing among projects, is above the only one; search has nothing to find; the project's name is on every task; one more tap to the only chat on each launch.
- The iPad and the Mac with one project: "Pick a chat, or start a new one" beside a list of one (seen on the iPad's simulator; the Mac has the same `WideSplit`, not looked at).

## What the user picked, and how it works

Three questions with pictures (`tools/few-drafts`: `start.png` what opens at launch, `home.png` the main screen, `limits.png` the limit of one agent); "Да, делай как советуешь", Dec 25:

- **The app begins in the only project's chat**, Back is the list. Only at a cold start (`FewProjects.start`): from the background it's where it was. Which chat is kept on the device
  (`fewProjects.<computer>`), so nothing waits for the list. Not with several computers: the list is the way to the others. The list's title came out small after
  the first Back: the large one stays only if the chat was opened with the animation over a list already full (tried: a cover, a delay, a new list). So `TitleOpens` scrolls it open once, in 0.25 s after that Back.
- **No general chat (HQ until Dec 29, Planning until Dec 25) and no search till the second project**; New says "New project". The order on the screen is as with many, so nothing moves when the second comes. One already begun stays.
- **The limit as it was.** Turned down: a project's own screen in place of the list, the project over the tasks, the limit in the computer's row, two bars with the week. (On Dec 31 the user asked for the free room to be used after all: an only agent has its week beside the 5 hours, as a second ring.)
- Along with it: a project nobody has talked in is never folded away when there's nothing recent above it; no Tasks card till there's a chat or a task; with no projects the screen begins with
  "Your first project"; no project's name on tasks and their pages (`store.among`); beside an empty right side the iPad and the Mac open the only chat.

The switch to topics (`docs/topics.md`) isn't there before the first project; with one it's on the list, behind the chat the app begins in.

Two counts in `Model/FewProjects.swift`: `total` has the archived ones too, so HQ and search don't go when the second is archived; `chat` is of the only one that isn't archived.
Until the projects have come (`few` is nil, a first launch only) it's taken for few, so that nothing shows and goes. Folders in the projects' folder count as projects: somebody with twenty in `~/Dev` has the usual list.

## Hints for somebody new (hgm-338b65, Dec 29)

The user, on three reviewers' proposals: "Да, сделай всё". No tour, no mode, no setting: each hint comes from how things are (`Model/Newcomer.swift`), so it goes by itself and nobody who works already sees it.

- **Examples of a first task** (hgm-cvhk6s, Dec 31; one example before), three cards over the empty box of a draft (`Composer.examples`), till a first task is done, with one computer only. A tap puts one into the box to be changed,
  sending is up to them; they go as soon as there's text and come back when it's cleared. A new or empty project has general ones, one with files has what the project is, then what fits its kind: a site, code, a table, a document, pictures (`Model/FirstTasks.swift`).
  - The kind comes from the names at the top of the folder (`GET /api/projects/:id/files`), by plain rules in the app. No agent is asked: the user, "don't spend the person's limits on it unasked". Keys and what git leaves out aren't named.
  - "Done" is kept on the device by computer (`firstTasks.over`), since the list has finished tasks for a week only; three chats or more also end it, so that a new device after a quiet week doesn't take somebody for new.
  - A row that scrolls sideways, not a column: with the keyboard up a column of three would push the project's name off the screen.
- **Under the first task's card in the chat**: the work goes on apart, one can keep writing. Which task that is, is settled once (`FirstTask`, kept on the device by computer): the earliest, if none has been finished.
  It stays under that one till it's done, never under another: an answer often brings two or three tasks at once.
- **"Around repositories" isn't beside the very first project**, only once there's a folder in the projects.
- The first launch says what works where, without "server": `docs/first-launch.md`.

UI test `Newcomer/testHints` (`LUNOKOD_CASE` empty, fresh, begun, one or many).

## Looking at it

`tools/person.sh <dir with relayd and lunokod> <port> <simulator> <case>` stages and starts a relay and a server (`tools/stage-person.py`: empty, fresh, begun, one, three, two, many) and ties the app;
then `FewProjects` with `LUNOKOD_CASE`, `LUNOKOD_SHOTS`, `LUNOKOD_RU=1`: `testLook` shoots, `testOne` (case one) goes from the launch in the chat to a second project.
A UI test that begins at the list on a server with one project wants `-startAtList YES`. With `-` for the simulator the next case comes to the app tied already.
