# Projects and their list

Until Dec 31 this file held all about projects and tasks. The rest is now in:

- `docs/project-chat.md`: the project's chat as its manager, work becomes tasks, news of tasks
- `docs/other-projects.md`: chats that keep to their project, work for one another, HQ, `lunokod send`
- `docs/settings.md`: the settings, the agents' panel and screen
- `docs/task-queue.md`: the queue, several at once, long commands, by the clock, the pause before a limit
- `docs/task-copies.md`: tasks in copies of the project, merging
- `docs/computer-room.md`: things there's one of, the line for them, room on the computer
- `docs/task-store.md`: a task's states, text, title, conversation, cancelling, undoing, the store
- `docs/task-screens.md`: tasks on the main screen, the project's tasks, a task's page and card
- `docs/task-history.md`: the feed, the history and statistics of done tasks

## One chat per project

- One chat per project for now: the project name is the chat's name (no generated titles), and
  picking a project that has a chat opens it. Several chats per project would need git worktrees:
  offered on Dec 8 (tasks in worktrees, merged back) and declined by the user for now, too many
  assumptions: a project may have several git repositories, or none.
- **One chat** is kept by `oneChat` (`backend/one_chat.go`, hgm-sw8kut, Dec 31): whoever needs a project's chat, a message of the user's, a handoff, a topic, a task for another project, a script, finds or makes it there, under `oneChatMu`;
  nothing else may call `makeChat` for a project. Before, two devices or agents at once could make two chats, whose lists of the same tasks were saved over each other.
  Renaming, deleting, moving a folder and a topic becoming a project hold the same lock, so no chat is made for a folder that's just leaving.
  It's taken before any chat's lock and let go before an agent starts. A chat deleted meanwhile takes no message (404) and saves no tasks. "Shop" is the project `shop` where the disk takes them for one (`nameOnDisk`).
  **Two of them on the disk** (from before, or a deleted chat restored from the copy): at the start the one used last stays and has the tasks, their conversations, news and links; the other becomes a topic (`oneChatEach`), where all that was said is read, and its agent begins anew.
  A task it was doing goes on
  from its conversation, in its copy unless that's taken. Both say so in a notice.
- **There are only projects** (the user, Dec 24: "I don't like that sketches and projects behave differently... it's a complication").
  Topics (Dec 26, `docs/topics.md`) aren't projects at all, and aren't in this list.
  New starts one from its first message, no name asked (`backend/names.go`, `startNamed`): the folder in ~/Dev gets 1-3 English words,
  `mac-cpu-usage` (the user asked, Dec 11), from the chat's own agent (`backend/naming.go`, below); a taken name gets -2. The first message
  brings a note (`newProjectNote`): the folder is new and empty, findings go to NOTES.md, ask before killing things on the Mac; that's what
  was worth keeping of `~/Sketches/CLAUDE.md`. In the API it's still `"idea": true` in `POST /api/chats` (older apps and servers).
  Any chat can be renamed from its panel (`POST /api/chats/:id/rename`): its folder and Claude's files (`~/.claude/projects/<real path,
  non-alphanumerics as ->`) move, so the conversation goes on, on every engine (OpenCode since hgm-u5tgxu).

## Names and folders

- **The name is made on the computer** (hgm-vmvbg2, Dec 29; three reviews of the project named the old way as the one hole in the encryption). From Dec 24 the relay had DeepSeek do it on the user's
  OpenRouter key ("for now let's move this to the server, and then probably redo it with the agent": friends have no key of their own). Now nothing of a message goes anywhere but to the agent that answers it anyway:
  - At once: a name of the message's first three words that say something, Russian ones in Latin letters (`wordsName`: `pech-khleb-zakvaske`); none (a picture, Chinese) is purple-unicorn. The chat opens with
    it, without waiting for anybody. A few English words are a name as they are, and nobody is asked.
  - Then the chat's agent, on its cheap model, without tools (`askForName`), 6 s at most. Measured Dec 29: Claude 1.8 s, Codex 3, OpenCode 1.4 (4.4 when its server has to start), Antigravity 4.5. Codex takes
    `codex exec --ephemeral` and not the app-server, whose events all belong to chats; Antigravity's `agy -p` leaves a conversation in its list, there's no way not to.
  - The first message is held meanwhile (`c.naming`, `hold`, as during a compact), so the folder is still empty and the agent hasn't begun when it's renamed (`takeName`). Not later: it would have paths in
    files and commands running there. The app shows the chat at work, and its name changes once.
  - Signed out, a used-up limit, an error, talk instead of a name: the first name stays. Never another agent's: the user didn't choose to show it the message. Stop gives the message to the agent at once and stops it.
  - A project begun by another agent (`lunokod handoff --new` without a name) waits for its name before it's made (`settled`): that agent is told it.
  - `NAME_LIVE=claude|codex|opencode|antigravity go test -run TestNameLive -v` asks the real ones for three names.
  - The relay named projects for servers up to 0.1.1 (`POST /v1/computer/name`); out of its code since Dec 31, those servers make a name up themselves.
- Sketches, until Dec 24: chats with no project yet, in `~/Sketches/<name>`, where work was done in the chat instead of as tasks
  (`meta.Idea`, `idea/<name>` in folders.json and the tasks). `moveSketches` (`backend/sketches.go`) makes what is left of them projects at each
  start of the server, in `serve` only (`lunokod chats` may run beside the server):
  - First a copy of the chats and tasks, `before-projects-<time>` in the state folder (-2 when two starts fall in one second). A taken name gets -2, nothing is overwritten. A folder
    without a chat goes too. A chat that something of its Claude's still runs for (`LUNOKOD_CHAT` in a process) waits for the next start, and works meanwhile.
  - `meta.MovingTo` is saved before the folder moves, so a start cut off in the middle is finished by the next.
  - Where launchd runs something in the folder (homebase's dev servers), a link stays in `~/Sketches`: homebase refuses a server of the same name from
    another folder, and forgetting it loses its env. Remove a link only once `homebase ls` shows none from there.
  - The real move ran on Dec 24, 08:54: all 31 and one without a chat, none renamed. At 08:57, as the user asked, the four servers
    were put on their new folders (`dir:` in `~/.config/homebase/servers.yaml`, then `homebase restart` there), and the links and `~/Sketches` removed.
    The copy from before it: `~/.lunokod/backup-before-sketches-20261224` (its `check.py` compares; two projects miss only `build/`, cleaned later to free the disk).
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
  `LUNOKOD_SEND_IDEA=1` (as New) / `LUNOKOD_SEND_RENAME=<name>` in `TestSend`; `-openChat 'draft:*new'`.
- Project descriptions are Lunokod's own (`backend/describe.go`, ported from hangar;
  the user asked to drop the dependency): `descriptions.json` in the state folder, started once
  from hangar's file; the server describes projects without one with `claude -p --model haiku`
  an hour after start and every 6 hours, only those opened in the app (`noteOpened`: `opened` in `folders.json`, set when the app
  asks for a project's commands, files, repositories or folder) or with a chat or a task (Dec 31: a new person's whole
  folder was described on their limits, unasked), and none before there's any chat or task at all (`anyTalk`; `docs/first-launch.md`, Consent). `lunokod describe [project...]` does it now, without names for all that have none. Folders with only dotfiles show "Empty project".

## The list and its search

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
  (`TEST_RUNNER_LUNOKOD_PROJECT=<chatless, unpinned project>`). A hangar-like "Running · N"
  section was tried and dropped (the user): Lunokod stops an idle Claude after a day (`reapIdle`,
  `idleFor`; 20 minutes until Dec 17, when the user asked for a day; opening the chat counts as use) and `--resume` loses nothing that matters, so whether Claude is up says little.
- **Folders past Lunokod** (`backend/projects_watch.go`; hgm-wy7yhu, the user, Dec 26: "our list of projects doesn't update at all, does it?"). A folder made, renamed or deleted in a terminal shows in the open list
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
  iPad. `ListSearch` drives it (`TEST_RUNNER_LUNOKOD_QUERY`, `TEST_RUNNER_LUNOKOD_ROW`).
  The Mac has New at the bottom and the search always at the top, in the box the tasks' search has (`SearchField`, `Searched`; hgm-b6dqhv). The system's
  `.searchable` was there until Dec 28 for no reason but that nobody had changed it; the user: "by its style it doesn't fit into our project… default borders and so on… looks
  somewhat alien". Cmd-F goes to the field (from a chat too), Escape clears and leaves it, the next one is the page's.
  The field takes the key before `onKeyPress(.escape)`, so it has a UIKit command of its own while it's typed in (`EscapeKey`, Keyboard.swift). A hidden button with `.cancelAction` was tried twice:
  going away it killed the page's Escape, then the settings'. What opens a panel from the list calls `hideKeyboard()` first, or the field takes the panel's first Escape. The blue frame macOS draws around the words in any field is taken off in
  `MacWindow.setUp` (`focusEffect = nil` as editing begins; SwiftUI's `focusEffectDisabled` does nothing there). The sidebar is 384 wide at least: at 340 its buttons lay on the switch.
  Tried with real keys in the virtual Mac (`docs/vm.md`).
- With one project or none the list is another: no HQ, no search (`docs/few-projects.md`).

## Archive, delete, unread

- Archive and Delete (`backend/archive.go`; the user asked, Dec 8), at the bottom of the
  session panel. Archive (`POST /api/chats/:id/archive`, `meta.archived`) hides the chat under
  "Archived · N" at the end of the list, unfolded in place (`ArchivedRow`); a message to it
  brings it back (archive state is the folder's now, see the list in this file). Delete first asks
  the Mac about the folder (`GET /api/chats/:id/folder`: path, size, uncommitted changes, commits
  on no remote) and says so in the confirmation; then `DELETE /api/chats/:id?trash=1` moves the
  folder to the Mac's Trash with `/usr/bin/trash` (Put Back works; the user chose the Trash over
  deleting for good) and the history to `chats/deleted/` (back from there: `docs/storage.md`, Deleted chats); pictures, files and Claude's
  transcript stay. Only a folder right under ~/Dev can go (`trashable`).
  `ArchiveDelete` drives it (`TEST_RUNNER_LUNOKOD_DELETE=1` deletes); `LUNOKOD_SEND_ARCHIVE=1|0`,
  `LUNOKOD_SEND_DELETE=1` in `TestSend`. Before macOS 15 there's no `/usr/bin/trash`: a script asks the system's Foundation for the same (`moveToTrash`; AppleScript, as JavaScript crashed after the folder had gone). What can't go stays whole, nothing is erased instead.
  Tried on a clean macOS 13.7 (Dec 31), from ssh and as a LaunchAgent: there and back, and the system asks nothing. ~/.Trash can't be listed from here (privacy), ask the user. Swipes on the list (the user
  asked, Dec 8): right pins, left archives (full swipe) or More (the project's panel; Delete stays there, with its confirmation); `ListSwipes` drives them (`TEST_RUNNER_LUNOKOD_PROJECT=<a
  project with a chat in Recent>`; rows are `row.<name>`, buttons `swipe.pin|archive|more`).
  An earlier Stop swipe (shutting down an idle Claude) meant nothing to the user and was
  removed; a row shows a project's last message time instead of an "open" badge.
- Unread (`backend/unread.go`; the user asked, Dec 11): a chat whose answer ended after it was
  last read on any device (`meta.answered_at` > `meta.read_at`, unix ms; `unread` in the list)
  has a steady mint light (`Beacon.Mode.unread`, no pulse: that's working) and a brighter
  preview. The apps `POST /api/chats/:id/read` when a chat opens, when a `turn` item comes while
  it's on the screen, and when the app comes to the front with it open; sending a message reads
  it too. `backfillRead` counted all older chats as read.
