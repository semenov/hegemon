# Projects, sketches, the list, moving tasks between chats

- One chat per project for now: the project name is the chat's name (no generated titles), and
  picking a project that has a chat opens it. Several chats per project would need git worktrees:
  offered on Dec 8 (tasks in worktrees, merged back) and declined by the user for now, too many
  assumptions: a project may have several git repositories, or none.
- Sketches (`backend/ideas.go`; called ideas until Dec 8, when the user picked "sketch" over
  scratch, errand, seed: something rough that may grow into a project. The code and the saved
  chats still say idea: `meta.Idea`, `"idea"` in the API, `idea/<name>` in folders.json,
  `draft:*idea`): chats for something to research or try before it has a name or a folder,
  and tasks on the Mac that belong to no project. New in the list starts one. Each is its own
  chat in its own folder named from the first message by DeepSeek Flash on OpenRouter
  (`sketchName`, ~1 s, $0.00005; 1-3 English words, `~/Sketches/mac-cpu-usage`; the user
  asked, Dec 11), the folder's name is the chat's (`sketches_dir`, `ideas_dir` read too;
  `moveIdeasToSketches` moved ~/Ideas there once, with Claude's files). Before that, made-up
  names (an adjective and an animal, purple-unicorn; Haiku's titles before those were long and
  cut off in the header): still the fallback with no text or no answer, and
  `renameRandomSketches` names those at startup (OpenRouter chats stay: opencode's session
  lives in the folder). `TOWER_NAME_LIVE=1 go test -run TestSketchNameLive -v` asks for a few.
  `~/Sketches/CLAUDE.md` tells Claude what these are. They're in the one list with the
  projects, by recency, marked with a scribble (the user asked: a section of their own below
  the projects put one in use under last week's project). "Make it a project"
  in the session panel moves the folder to `~/Dev/<name>` and Claude's transcript folder with
  it (`~/.claude/projects/<real path, non-alphanumerics as ->`), so the conversation goes on.
  Any chat can be renamed from its panel (`POST /api/chats/:id/rename`, the user asked): its
  folder in ~/Dev or ~/Sketches and Claude's files move the same way, so the conversation goes on
  (checked: Claude still knew a word from before); only paths Claude remembers are the old ones.
  `TOWER_SEND_IDEA=1` / `TOWER_SEND_PROMOTE=<name>` / `TOWER_SEND_RENAME=<name>` in `TestSend`; `-openChat 'draft:*idea'`.
- Project descriptions are Tower's own (`backend/describe.go`, ported from hangar;
  the user asked to drop the dependency): `descriptions.json` in the state folder, started once
  from hangar's file; the server describes projects without one with `claude -p --model haiku`
  an hour after start and every 6 hours, and a promoted idea right away; `hegemon describe
  [project...]` does it now. Folders with only dotfiles show "Empty project".
- The list (the user asked, Dec 8: chats piled up, projects without a chat had no place but a
  picker): every folder, with a chat or not (`ListEntry`: a chat, or a `ProjectRow` with its
  description). Recent: the pinned (on top) and those whose chat spoke in the last 14 days;
  the rest under "All projects · N", folded (`showAllProjects`); archived ones under
  "Archived · N" (archiving unpins: out of Recent too, the user asked). Sorted by the time the row
  shows (`ListEntry.active`): a chat's last message, not its folder's changes (they put a chat
  from 12 Dec above today's; the user asked, Dec 20); only a project without a chat goes by its
  files. The times are redrawn every minute (`RowTime`). Search in the list
  ranks (`ListEntry.rank`): name starts with it, a word of the name does, the name has it, a
  word of the description, a word of the last message (only at a word's start: "ho" found
  "iPhone" everywhere); "New project <name>" last (`SearchOrder` checks it), the only way to a new project. New
  (`NewButton`) starts a sketch at once (the user asked, Dec 16; before that it opened a panel
  with New sketch and New project, and earlier a system menu); `NewSketch` drives it. A row's menu (press and hold): Pin, Archive, About the project (`ProjectSheet`:
  description, Describe again, folder, Start/Open the chat, Pin, Rename, Archive, Delete; also
  the draft's info button). Pin and archive are the folder's (`backend/projects.go`,
  `folders.json`: the project's name or `idea/<name>`), copied into its chat's meta;
  `/api/projects/:name/{pin,archive,folder,rename,describe}`, `DELETE /api/projects/:name`
  (with a chat they act on it), `POST /api/chats/:id/pin`. `ProjectList` drives it
  (`TEST_RUNNER_TOWER_PROJECT=<chatless, unpinned project>`). A hangar-like "Running · N"
  section was tried and dropped (the user): Tower stops an idle Claude after a day (`reapIdle`,
  `idleFor`; 20 minutes until Dec 17, when the user asked for a day; opening the chat counts as use) and `--resume` loses nothing that matters, so whether Claude is up says little.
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
  iPad; the Mac keeps `.searchable` and New at the bottom. `ListSearch` drives it
  (`TEST_RUNNER_TOWER_QUERY`, `TEST_RUNNER_TOWER_ROW`).

- Archive and Delete (`backend/archive.go`; the user asked, Dec 8), at the bottom of the
  session panel. Archive (`POST /api/chats/:id/archive`, `meta.archived`) hides the chat under
  "Archived · N" at the end of the list, unfolded in place (`ArchivedRow`); a message to it
  brings it back (archive state is the folder's now, see the list in this file). Delete first asks
  the Mac about the folder (`GET /api/chats/:id/folder`: path, size, uncommitted changes, commits
  on no remote) and says so in the confirmation; then `DELETE /api/chats/:id?trash=1` moves the
  folder to the Mac's Trash with `/usr/bin/trash` (Put Back works; the user chose the Trash over
  deleting for good) and the history to `chats/deleted/`; pictures, files and Claude's
  transcript stay. Only a folder right under ~/Dev or ~/Sketches can go (`trashable`).
  `ArchiveDelete` drives it (`TEST_RUNNER_TOWER_DELETE=1` deletes); `TOWER_SEND_ARCHIVE=1|0`,
  `TOWER_SEND_DELETE=1` in `TestSend`. ~/.Trash can't be listed from here (privacy), ask the user. Swipes on the list (the user
  asked, Dec 8): right pins, left archives (full swipe) or More (the project's panel, a sketch's too: `ProjectSheet(sketch:)`
  with Make it a project, `SketchMore` drives it; Delete stays there, with its confirmation); `ListSwipes` drives them (`TEST_RUNNER_TOWER_PROJECT=<a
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
  X" / "Do it here"; quick questions it just answers), and in a long chat (over 100k tokens:
  `longNote` goes before each message then) to offer a fresh start for a new task, not for a follow-up.
  Both only after the user's tap, both by a command with the task on stdin: `hegemon handoff
  <project>|--sketch` sends it to that chat (made if there's none) as a message with `from`, "Moved
  from X", and leaves a link here (a notice with `chat`); `hegemon fresh` starts a new session with the task when
  the turn ends (`freshTask`, `runFresh`; Stop or another message calls it off, running background tasks refuse it),
  after Claude has put what matters in the project's notes. The commands reach the server through
  `local.sock` in the state folder and know their chat from `HEGEMON_CHAT`, set for each Claude.
  `hegemon projects` lists where things can go. Claude chats only; an OpenRouter chat can receive a task. Agents (a coordinator in ~/Dev, side
  chats that only read) were talked over the same day and not built. `TestHandoff`, `TestFresh`;
  `MovedLink` taps the link (`TEST_RUNNER_TOWER_CHAT=<a chat a task was moved from>`, `TEST_RUNNER_TOWER_TO=<the other's name>`). To see the offer for a long
  chat on a scratch server, set `meta.context_tokens` in its file (`docs/testing.md`).

- Settings (`backend/settings.go`, `Views/SettingsSheet.swift`; the user asked, Dec 23: to switch themselves whether
  Claude asks about a new session when a new task comes up; what else is in it is our choice, not theirs yet): the gear over the
  list, in place of the "…" menu, whose lines (the Mac, the limits, Forget this Mac, now confirmed) are at its end.
  One set for all devices, `settings.json` in the state folder, sent with the list (`settings`), changed one at a time by
  `PATCH /api/settings`; a server from before sends none, and the panel says so.
  - A new task in a long chat: ask, start fresh without asking, stay. The system prompt has Claude offer only when a
    message comes with `longNote`, so "stay" is no note, and "fresh" another text of it (`freshNote`). A chat is long from: 100k tokens, or as set.
  - Work for another project: ask, or do it here. Quick replies: on, off. The system prompt always describes the
    defaults (it can't change in a session under way: `promptRev`), so these go as a note before the next message
    (`choicesNote`); `meta.Told` is what the session was told, emptied by a new session and by a compact.
    Changing the text of the prompts there: look whether these notes still fit.
  - Start on a task: Claude decides, a new session, here; the task's details still override it.
  - The model for new chats (Claude's only: a task moved to a new chat needs `hegemon` there). The draft's pill shows
    it; "Default" picked by hand goes as `default`.
  - Notifications: "Claude needs you" (a question, also an answer that ends with quick replies, or it stopped), answers,
    and whether the text shows.
  Thought of and left out: the permission mode (a slip there is unsafe), how long an idle Claude stays up, dictation's engine, text size
  (`Fonts.scale` is fixed at launch), different notifications per device.
  Tried with real Claude on a scratch server: fresh by itself, another project's work done here, quick replies off, the model. Not tried: a real push with the
  settings changed, the "long from" and "Start on a task" choices beyond the unit tests and code.
  `TestSettings*`, `TestChoicesTold`, `TestLongNote`; `SettingsScreen` drives it on a scratch server (`TEST_RUNNER_TOWER_LOOK=1` only
  looks); `-demoSettings YES` opens it at launch (the Mac).

- Planning (`backend/planning.go`; the user asked, Dec 23: while Claude works in a project's chat there was
  nowhere to talk over a new idea, whether it's worth doing and how): one lasting chat in ~/Dev itself
  (`meta.Project` is ""; `isPlanning`), always the list's first row, before its first message too
  (`PlanningRow`), with a light bulb; no swipes, no menu, no Pin, Archive or Delete in its panel. A sketch
  was the nearest thing, but each starts from nothing in its own folder. Its Claude has `planningPrompt` in
  place of `focusPrompt`: it looks at the projects, does no work in them, and once the user agrees moves
  the task with `hegemon handoff`, where only this chat may use `--new <name>` (makes the project and
  starts its chat, "From Planning"). Ideas that go nowhere yet are kept in `~/Dev/IDEAS.md`, never in
  a CLAUDE.md there: every project under it would read it. The app sends the project as `*planning`:
  a server from before refuses that name instead of starting the chat without its prompt. Both devices
  starting it get the same chat. A secret given there can be used from every project (`secretsFor`: the
  folder and all under it). It isn't the control chat below: it hands tasks out but gets no results back.
  The composer's unsent text is kept by project name, so the draft screen gives it `*planning`, not "":
  with "" it shared a draft with New sketch.
  Installed on the phone and the Mac on Dec 23, server restart asked for then; the user hasn't said yet what they
  think. The name "Planning" is ours, offered to change. Tried on a scratch server: an idea talked over, then
  a new project made with `--new`. Not tested: its look on the Mac, `hegemon fresh` and IDEAS.md there,
  "+ Task" in it, an OpenRouter chat (gets no prompt). The iPad hasn't got this build.
  `TestPlanning`; `Planning` drives it (`TEST_RUNNER_TOWER_SEND=<text>` on a scratch server without the chat).

- Tasks (`backend/todos.go`, `Views/TaskList.swift`; the user asked, Dec 23): something unrelated comes
  up while Claude works; as a message it's folded into that work, and both end up in one conversation.
  "+ Task" above the composer (`TasksLine`; there while Claude works or the chat has tasks) turns the
  composer to a task: the button, at the right end, becomes a violet tab of the box, one with its
  violet outline (the user asked for "an ear", so it's quite plain; `TabShape`), "New task", and Send turns
  violet with an arrow into a tray (save, not send; the checklist there told them nothing); tapped again it's off and the text
  stays; off by itself once the task is added, and kept with an unsent draft. The user wants to know it's
  a task before dictating, not after. Tried and dropped the same day: press and hold Send, first with a
  menu ("a menu of one item"), then adding on release (the finger covers the icon that changes, and
  nothing showed that sliding off cancels). Once added, "Tasks · N" lights up and it waits in the chat's list,
  unseen by Claude, with its pictures, files and secrets (`todos/<id>.json`). "Tasks · N" above the
  composer opens the list (edit, drag, delete, Start), the chat's row shows the count. Todo in the code and the API: "task" is taken by
  background tasks and `freshTask`. Start is always the user's tap, once Claude is idle: after an
  answer they often go on with it. In a new session: one more turn in the old one saves the notes
  (`saveNote`, `nextTodo`), then `runFresh` sends the task, "From tasks"; Stop, an error or another
  message in between leaves it in the list. With nothing to save it starts at once. Start leaves the place to Claude (`decideTodo`):
  the task goes into the current conversation with a note; Claude does it there if it continues it, or saves the notes and runs
  `hegemon fresh` with what the task needs to know from here (`brief`); the app then sends the task itself, word for word, in a new session (`moveDecided`).
  Doubtful, or over 100k tokens: a new session. The way there: always a new session; then a menu asking each time (the user picked that on Dec 23, and
  the same day: "I don't want to think about it, I want it automatic"). Both can still be said in the task's details. An OpenRouter chat, a task that
  is a slash command, and auto mode start a new session as before.
  In the list a task is a row as a track in a playlist: a tap opens its details (`TaskDetails`: the text to change in place, Start, the rest), the round
  button at the right starts it. The wide "Start" under each task looked odd to the user; starting on a tap was considered: too easy by accident. One after another, never two at a time in a folder (worktrees
  were declined, above). Something urgent stays Stop and write, as the user does.
  Talked over the same day and put off: a control chat over all projects (hands out tasks, gets result
  cards back; about 1-2% of the weekly limit, against 10-20% for one that runs work by itself), a task
  added to another project from here, a screen with all tasks. Look again after a couple of weeks of
  using tasks. A handoff's result still doesn't come back to the chat it came from.
  What decides the next step (asked the user to notice): often stopping Claude for something that
  can't wait → parallel tasks again; often tasks for another project → choose the project when adding.
  In use since Dec 23. "+ Task" is on the phone and the Mac since later that day; the tab and the
  tray icon the user found "all clear". Not tested by us: the tab's look on the Mac, with slash commands
  listed (they're now above the Tasks line, not under it) and while dictating, adding with attachments from the app, an
  unsent task after leaving the chat, an OpenRouter chat. The iPad hasn't got this build.
  "+ Task" listened at once for an evening (Dec 23), the user doubted it; now it opens the tasks (step 2 of `docs/tasks-plan.md`).
- All projects' tasks (Dec 23, step 3; `Views/AllTasks.swift`, `allTasks` in `backend/task_work.go`): the list message carries
  them (`tasks`: each chat's own, then the last 30 finished of the week, texts clipped, no steps). A row at the top of the main list,
  above Planning (pink when something needs the user), opens a screen with Needs you, In progress, Next (by project), Done. A task opens
  in its own chat's task screen, on its page (`Push.openedTask`, as a notification's tap): one place to answer, add or start.
  Adding a task there, with a choice of project, isn't done yet. `AllTasks` drives it on a scratch server with tasks.
- The tasks' screen (Dec 23, step 2): full screen on the phone (in a sheet a drag to reorder pulled the sheet down), a sheet on the
  Mac (`taskScreen`). Its own composer at the bottom (`Composer` with `draftID: "tasks:<chat>"`, task mode: tray icon, violet) adds
  one, typed or dictated; "+ Task" and the count both open it, nothing listens by itself. A task opens as a page in it
  (`NavigationStack`, `TaskDetails`), with the same composer (`draftID: "task:<id>"`, no plus): on a new task it adds to the text
  (after a blank line), on one that needs the user it answers, on a finished one it adds more. The text can still be edited by hand
  (Save). New tasks show a grip: press and hold, then drag (the list's own move). The chat's composer no longer has a task mode.
  Test ids: `composer.field|mic|send` + `.tasks` / `.task`; `tasks.close`. `Tasks/testTasks`, `testDictates`, `AutoModeTests`.
  Not tried by hand on the Mac.
  Since later on Dec 23 the line is one tab of the composer's box, at its right end, always there: the number of
  tasks (opens the list; a double play sign in auto mode: Start is a single one; the first icon, a moon, said nothing of "auto" to the user) and "+ Task"; writing a task, the whole tab is violet. The user missed
  the button while reading an answer, and found the two capsules at opposite ends scattered. "Tasks · N" is now only the
  number's accessibility label (the UI tests find it by that). What's above about when it shows and the capsules is how it was.
  `TasksLine` is laid out inside `Composer`, right before the box. Later on Dec 23 the tab went (the user: with "+ Task"
  no longer a mode of the box, it didn't fit): of three looks (a capsule over the box, a round
  button in it by the microphone with the count as a badge, a quiet line of words) the user picked the capsule: one button,
  the count and "+ Task", at the box's right end; it opens the screen.
  On the tasks' screen (the user, Dec 23): a tap or a drag on the list puts the box's keyboard away (`.interactively` never
  did: the box follows the keyboard itself; a tap on a row also opens it), on a task's page a tap off the fields; a lifted
  row is drawn by its own rounded shape (`.contentShape(.dragPreview, ...)`; without it, black the whole width); a new
  task's page box adds with a plus, "Add to the task" (`sendAs`), not Send's arrow. `TaskScreen` drives all three
  (`TEST_RUNNER_TOWER_CHAT=<a chat with two new tasks>`; record video for the drag). Don't fix the page's content to the
  screen's height (`containerRelativeFrame`) to widen the tap: it squashed the task's text field to nothing.
  In `TasksLine`, keep `.geometryGroup()` outside its animations: without it "+ Task" left the composer
  as the keyboard closed. A `withAnimation` on and a delayed one off in the same update cancel out.
  Titles (`backend/todo_titles.go`; the user asked, Dec 23): a text over 60 characters or of several lines
  gets one from DeepSeek Flash on OpenRouter, in its own language, about a second after it's added or
  edited ($0.00002); at startup those without one get theirs. The list shows the title and two lines
  of the text, a tap opens it all; a short text, or no answer, is shown as before. Claude gets only the text.
  In use since Dec 23, server restarted, their own tasks titled. A title's first line may break early: most
  likely iOS keeping a lone word off the last line; the user chose to leave it. The list with titles wasn't
  looked at on the Mac; the iPad hasn't got this build.
  `TestTodoTitles`, `TestTodoTitleLive` (`TOWER_NAME_LIVE=1`), `Tasks/testTitle`.
  The UI tests leave tasks and messages in the scratch chat: stop its server and empty `todos` in the
  chat's file before `testTasks` again.
  `TestTodos`, `TestTodoDecide`; `Tasks` drives it (`testDecides`: real Claude keeps a follow-up here and moves another task) (`TEST_RUNNER_TOWER_CHAT=<an idle chat with an answer and no tasks>`).

- The task's card (`Views/TaskCard.swift`; the user, Dec 23, evening: one look everywhere): the same in all projects' list, a
  project's, and the chat. Of three (`tools/task-card-drafts`) they picked the colored edge: title and text on top, to scan;
  state, time and ID on a quiet line below, the project's name over the title only where projects are mixed. No play button ("what is
  it, and why does it push everything aside"): they mean to use auto mode. One alone starts by a swipe to the right or from its page's
  menu. The grip is on the last line, so it moves nothing. This replaces what's said of rows, play and grips below.
  - The page: the card's head larger, the text as plain text, a field only after a tap on it (Cancel, Save at the top), the
    history (`TaskHistory`, from `events`), all else in the ••• menu. No big Start: it took all the attention.
  - The page's commits and session (`backend/task_session.go`, `Views/TaskSession.swift`; of two mockups, `tools/task-page-drafts`,
    the user picked sections, not commits as lines of the history): `work` in the app's task, made from `runs`: commits by repository
    (its name only if it isn't the folder itself), those left on a branch apart ("Unfinished", "Not merged" once done), the time of all runs.
    A branch counts if it was made or moved during the run, or was unfinished after the one before, and HEAD doesn't have it.
  - "Session" shows the task's part of the project's chat, not Claude's transcript: each `fresh` item names the session that begins
    there (since Dec 23; older ones don't, so their conversations aren't found). `GET /api/chats/:id/session?todo=`. In the app it's a `ChatModel` of its own
    (`conversation(of:)`) that gets the chat's events while the chat is in the task's session. What's written there is an answer to the
    task (`answertodo`): next in the queue, in its session. While Claude works on the task there's no box, as on the page; Stop is in the menu.
    With tasks in parallel the conversation will have to come from somewhere else than the one chat; the ids stay.
    `TestTaskPage`; `TaskScreen/testSession`, staged by `tools/stage-task-page.py`, with real Claude on its `demo`.
  - In the chat: a task Claude adds (`hegemon task add`) puts an item of kind `task` with the task in it, kept up to date by
    `showTasks`; it stays as it was last once the task is deleted or off the list. A tap opens the page.
  - Claude in a project's chat is told of `hegemon task add` since then (`tasksPrompt`, `promptRev` 4; not in Planning), only for
    what the user asks to put aside. Real Claude did it. `TestTaskCard`, `TaskScreen/testChatCard`, `testSwipe`.
- The task store (`backend/tasks.go`; the user asked, Dec 23, step 1 of the plan's "Next"): a task belongs to its project
  (`folderKey`: `hegemon`, `idea/<name>`, "" for Planning), one file each in `<state>/tasks/<key>.json`, kept with its whole
  history: no limit of 30 done or 40 steps. The chat still holds its project's open and done tasks in memory
  (`c.todos`, `c.doneTodos`) and works on them as before; `todosChanged` writes them (`saveTasks`, only what changed), the
  chat's file no longer has them. The app's list still gets the last 30 done (`doneList`), and steps made from the timeline (`forApp`).
  - Key `hgm-k7f3xq` (why: `docs/tasks-plan.md`), on the card's last line, copied from the page's menu; Claude is told it with the task
    and puts `Task: <key>` in its commits (`keyNote`). `findKeys` finds them in text, not inside base64.
  - Timeline (`events`): added (by `claude`, or `talk`), edited, started, step, asked, failed, answered, done, reopened, chat.
  - Runs (`runs`): each go at the task, its session, how it ended, and per git repository in the folder (the folder itself,
    or up to two levels down: `findRepos`) the branch, HEAD at the start and the commits since. `blocked` is refused while any
    of them is on another branch than it began on (`offBranch`). None without git.
  - A task started by hand into the conversation leaves the list as before, kept with the status `chat` (`leftForChat`).
    Delete removes its file. A project renamed or made from a sketch takes its tasks (`moveFolderState`); its folder put in
    the Trash leaves them under `trash/<key>@<time>`; a chat deleted alone leaves them to the folder's next chat.
  - `GET /api/tasks?project=&status=&key=`: the store, whole, the latest first (for the task's page and Today, next).
  - Moved from the chats' files once at startup (`migrateTasks`; a copy of each file as it was in `chats/pre-tasks/`).
    On Dec 23 that was two new tasks of hegemon's chat. `TestTaskStore`, `TestTaskMigration`, `TestFindKeys`, `TaskScreen/testKey`.
- A task's work (`backend/task_work.go`; the user asked, Dec 23; the whole plan and what's left of it: `docs/tasks-plan.md`): a task keeps
  Claude's session (`TaskSession`), its steps and what came of it, and has a status: new, in progress, needs you (`skipped` in the
  code and the API: the question, or with `failed` what broke), done (`done_todos`; all kept, the store above).
  - A blocked one doesn't hold up the others: the next begins at once; only what continues it waits (`waits`). The answer
    (`POST /api/chats/:id/answertodo`) puts it first in the queue, back in its own session (`openFor`, `--resume`), with auto mode off too. The same
    call on a finished one adds to it.
  - A question at the end of the user's own conversation isn't run over: it becomes such a task (`holdQuestion`, `talk`), found
    by quick replies or a "?" at the end. AskUserQuestion in that conversation is turned down while auto mode is on: ask in the text instead.
  - Claude reports with `hegemon task done|blocked|stop` and logs with `step`; `add` puts a bug found on the way into the list, at most 10
    waiting. `skip` still works, for sessions that know only that. `stop` ends the whole list: the project is broken.
  - Unfinished work goes to a branch by Claude's own hand (`autoRules`); the server only refuses `blocked` while the folder is on another branch
    than the task began on (`gitBranch`): the next one would be built on it.
  - The user writes into a running task's session: auto mode goes off as before, the task stays under "Needs you", and Claude's
    later `task done` in that session settles it (`taskNow`). To change with step 4 of the plan.
  - A push for each (`notifyTask`): done without a sound, needs you, the list stopped; three switches in the settings. Its
    `task` opens the task on a tap (`Push.openedTask`). No push at the end of auto mode any more, a summary in the chat still.
  - A task started by hand still leaves the list as it begins, with no status.
  `TestTask*`; `AutoModeTests` with real Claude, the answer included. Not tried: a real push and its tap; a merge from a branch by real Claude.

- Auto mode (`backend/auto.go`; the user asked, Dec 23: jot down tasks, for the night or any time they're busy (the texts mustn't say it's for the night), and have them done one
  after another, no questions asked, a task done or skipped with a reason, then the next). A switch in the
  chat's task list; `meta.auto` (replaced whole, never changed in place). Each task gets a new session, unless
  it's marked "Continues the previous one" (`follows`, in the task's details). Claude is told the rules with the task (`autoRules`) and must end
  it with `hegemon task done|blocked` on stdin (above); the task stays in the list until then. A blocked one, edited, is taken again too.
  Claude itself saves the notes at a task's end, so only the user's own conversation gets the turn for notes.
  Permission requests and questions are denied at once while it's on (`autoAnswer`).
  At the end one summary in the chat; the summary goes to Claude with the user's next message (`meta.handoff`), since
  the last session knows only its own task.
  Off by itself: the user writes, Stop, a new session, two failed in a row, nothing left. Written before its first task began, it stays on.
  A limit is waited out (paid extra usage counts as used up), but not the week's (over 12 h). An error: 3 more tries, 5 min apart. A turn that ends without a
  report: "Go on with the task", 3 times, then failed. `autoLoop` looks every 10 s, which also covers a server restart mid-task
  (`restarting`: while the server waits for idle chats, nothing more is started).
  `caffeinate -i` holds the Mac awake while it's on; a closed lid still sleeps. Claude chats only.
  Declined by the plan: two tasks at a time (one folder). The risk told to the user: a mistake early on carries into later tasks.
  `TestAuto*`; `AutoModeTests` drives it with real Claude (`TEST_RUNNER_TOWER_CHAT=<an idle chat with no tasks>`); the scratch server
  needs the new `hegemon` first in PATH, or Claude runs the installed one.
