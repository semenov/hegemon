# A task: its states, text and title, its conversation, cancelling, undoing, how it's stored

## Its work and conversation

- A task's work (`backend/task_work.go`): status new, in progress, needs you (`skipped` in the code and the API: the question, or
  with `failed` what broke), done.
  - A blocked one doesn't hold up the others, only what continues it. The answer (`answertodo`) puts it first, back in its own
    session. The same on a finished one adds to it.
  - Unfinished work goes to a branch by Claude's own hand (`autoRules`); the server refuses `blocked` while the folder is on another
    branch than the task began on (`offBranch`): the next one would be built on it.
  - The question has to be seen (the user, Dec 24: three tasks waited and it wasn't clear for what, nor how to answer). The report was
    cut at 1000 characters, and the question with its answers is at its end. Now a report is kept whole, and `clipReport` cuts the middle where it's shown;
    cards, the history, the push and the note to the project's chat take `theQuestion` (the last paragraph). `lunokod task blocked` without
    a clear question at the end is refused, with why (`asksClearly`). On the page the report is read from top to bottom,
    the question with its answers last (until hgm-x46w4m they came first: "I read it and don't understand what it's about"). Reports cut before this stay cut: the whole one is in the task's session.
    `TestBlockedQuestion`, `TaskScreen/testQuestion`.
  - A push for each (`notifyTask`): done without a sound, needs you, the queue stopped or waiting; switches in the settings. A tap
    opens the task over what's on the screen (`TaskOver.show`; tried with `simctl push`). Not tried: a real push and its tap; a merge from a branch by real Claude.
  - Tests: `TestTask*`; `AutoModeTests` with real Claude, an answer included.
- Rooms (`backend/rooms.go`): a task's conversation is a `Chat` too, with `meta.Of` (the project's chat) and `meta.Task`, kept in
  `<state>/rooms/<id>.json`, loaded when asked for (`getChat`), never in the list (`allChats`). It has a Claude process of its own
  beside the chat's; `Todo.Room` names it.
  - A task that continues the previous one (`follows`; `lunokod task add --after <key>`) runs in that one's room, so it knows
    what was done, and waits for it if it isn't done.
  - Of those that change files, as many at once as the user has set, each in a copy; in a project without git one at a time, in the folder (In copies, below).
    Those that change nothing go beside them (`docs/task-queue.md`, Several at once). In the folder a task that changes files starts only when the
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

## Title and text

- Titles (`backend/todo_titles.go`; the user asked, Dec 24): whoever adds a task writes its title with it, `lunokod task add --title "..."`:
  the chats on Claude and Codex, the tasks' own sessions. The rules ask for it always, 2 to 6 words (`titleArg`); chats already going
  are told once (`titlesNote`, `promptRev` 13), the tasks' sessions get their rules with each task. For a day it was DeepSeek's work, from
  the text alone: the chat knows what the talk was about and the title is there at once.
  - Without `--title` a task is added all the same, and the command's answer asks for one next time. Nothing makes up a title then: the
    text is shown in its place, as for a task added over the app's API. A text changed without `--title` keeps the old one.
  - It's shown wherever a task is named (`Todo.name`, `title ?? text` in the app), and the task's session gets it too (`keyNote`).
  - `TestTodoTitles`, `TestTitleRules`, `Tasks/testTitle`. On a scratch server Codex runs commands in the login shell's PATH, so it finds the
    installed `lunokod`, not the one being tried (`ZDOTDIR` in `docs/testing.md`).
- A task's text is changed by the project's chat, not by hand (`backend/task_edit.go`; the user, Dec 24: it's rare, the chat writes the text
  anyway). Until then the page had a text field and a box that added to the text.
  - Change on a new task's page (a capsule where the box is on the others, and in the menu) opens the chat with "hgm-…: " in its box, the keyboard
    up (`Push.mention`, `Composer.mention`). What was typed there stays, before the number; a number that's there already isn't put twice.
    The chat opens as from a notification (`Push.opened`), so the pages over it go; one borrowed for the page isn't closed with it then.
  - The chat reads the task whole (`lunokod task show <key>`) and rewrites it (`lunokod task edit <key> --title "..."`, all the new text on
    standard input): `editPrompt`, told to chats already going by `promptRev` 14. Attachments stay, those of the user's last message are added.
    The card comes at the chat's end (`showCard`).
  - Only a task that waits is rewritten. For one being done, asking or done, `edit` isn't the way: the user's words go with `task answer`. If it starts
    while the chat writes, `edit` still works and the new text goes to its session: at once, or by `startTask` after the first message
    (`Todo.Changed`, `tellChanged`). `TestEditTask`, `TestEditAsItStarts` (the two at the same moment, 25 times).
  - Who does it, its model and level: `lunokod task model <key>`, for a task under way too (`docs/engines.md`, "Who does a task").
  - In HQ there's no Change.
  - `PATCH todos {text}` stays for apps from before. `TaskChange` (UI tests): `testDraft` staged by `stage-tasks.py`, `testChange` with a real model.

## Cancelling and undoing

- **Cancelling a task** (`backend/cancel.go`, `Views/TaskCancel.swift`; hgm-4cb2f4, the user, Dec 25: "a task was made, then things changed and it had to be closed. And there's no such mechanism, to close, I mean cancel it, so that it isn't
  done"). It never starts by itself and stays in the list, the history and the search with when, by whom and why. Deleting is another thing, and leaves nothing. How it works in detail was left to us.
  - Who can: the user (the page's menu, a swipe left in the project's list; a reason may be given), the project's chat (`lunokod task cancel <ID>`, the reason on standard input and required) when the user says so or it follows directly
    from their words, HQ for any project. Not a task's own session: it has `blocked` and `stop`.
  - Any that isn't finished: waiting, at work, waiting for the user, for others or to be merged. One at work is ended that moment with all it runs (`cutOff`), before the rest: giving up the copy takes seconds and goes apart (`clearAfter`); till then no
    other task starts there (`Chat.clearing`). A merge isn't torn in the middle (`landMu`). A long command it had handed over (`docs/task-queue.md`, Long commands) is stopped too, and the copy isn't anybody else's until that has really ended (`runsEnded`).
  - What it did: in a copy, committed or not, it stays on the branch named after the task, and the copy is free. A branch with nothing on it goes. In the project's folder itself the changes stay, and the page and the chat are told (`Left`). What was
    merged stays.
  - Stored among the finished ones with the status `done` and the mark `cancelled`, so that an older server, after going back, doesn't take it for work to do. How it stood is in `Was`, for the way back.
  - It counts neither as done nor as failed: not in Done today, the days, the statistics, "usually 5–20m". The history has it on its day, uncounted. In the feed it's a quiet line. It doesn't move its project up the list.
  - The one that was to continue it (`--after`) doesn't start by itself any more, since it mostly made sense only then: `Lost`, said on its card and page; Start or cancel it. The chat is told and has to decide.
  - Done with others in one session: the others go on; that session is told to take out what was for the cancelled one, which is kept on a branch of its ID, and `lunokod task land` refuses commits that name only cancelled tasks (`cancelledIn`).
  - A task of another project that waits for it wakes: "Cancelled in …", with why. What it had asked others for itself: cancelled along with it if nobody has begun it and nobody else waits for it; what's begun goes on there.
  - The last one of a shared session: all that's left on `<lead>-together`, uncommitted too, goes to the branch of its own ID (`freeShared`, `ownBranch`), which is what the texts name and where "Return to work" looks. While others of that group are at work on the shared branch,
    only what's committed for it is copied (`keepOwn`); if its own branch has something else on it already, the shared one stays and is shown on the page. `TestCancelLastTogether`.
    A server that ended before `keepOwn` does it at the next start (`lookAfterStart`): the others are told to take those commits out of theirs. `TestSeamCancelTogetherCrash`.
  - "Return to work" (the page, a swipe right, `lunokod task restore`): in its own session from where it stopped, told that it had been cancelled and why. One that waited for the user asks the same again. What was to continue it does so again,
    unless it was started meanwhile. Until then it's closed: no box to write to its agent.
  - `TestCancel*`; `CancelTask` (UI tests), staged by `tools/stage-cancel.py`; probe `cancel` (`docs/parity.md`).
- **Undoing what a task changed** (`backend/undo.go`, `Views/TaskUndo.swift`; hgm-n65yh2, Dec 31: tasks merge by themselves, and there was no way back in the app).
  On a finished task's page, ••• › "Undo changes" («Убрать изменения»; never "cancel", which is for one that isn't finished): a panel says what goes and what doesn't, then one button.
  - **One new commit** that reverses the task's own commits, history is never rewritten. Made from the pieces of `task_changes.go`, file by file, three ways (`reverse`, `takeBack`), in git's store alone: no working folder, so the panel's look is the real thing done and thrown away.
    Others' later work in the same files stays (`kept`).
    Last line of the commit: `Undoes: hgm-…` or `Returns: hgm-…`, deliberately not `Task:`, or it would count as the task's own work.
  - It moves main and the project's folder by the tasks' own way (`workplace.move`), so what isn't committed stays on top. It waits while a task has the turn to merge or works in the folder itself (`Undoing`, done by `stepUndos` before the next one gets the turn); it can be called off.
    If it then doesn't go: a card on the page and a notification.
  - **Can't be done cleanly: nothing is touched**, the panel says why and offers the task's agent, which takes the task up again in its own chat (`undoNote`). The app knows it was done by the commit's last line (`undoneByAgent`).
    Why: the same lines changed since, or not committed there; a commit shared with another task; done in the folder itself with commits that don't name it; commits git lost; over 100.
  - **Not promised**: what was installed, deployed, sent or made outside stays, and the panel says so. Nothing is pushed or installed by it; if the commits were pushed, the panel says the remote stays as it is till the next push. Checks aren't run on the result either.
  - It can be brought back, and undone again, any number of times (`Todo.Undos`). A task gone on with after its undoing has its new work in the project: then that is what can be undone (`toReverse`).
  - The project's chat is told (`newsUndone`, `newsReturned`), with the tasks that go on from it and the project that had asked for it; its list of tasks says so too, and so does the note of a session that goes on from there (`undoneBefore`).
    The panel warns of tasks that go on from it (`builtOn`), it doesn't touch them.
  - No button: no commits of its own in the project itself (no git, nothing changed, work left on a branch in `repos/`). The commits are there but not in main any more: the panel says there's nothing to undo.
  - `TestUndo*`; `UndoTask` (UI tests), staged by `tools/stage-undo.py`; probe `undo` (`docs/parity.md`).

## The task store

- The task store (`backend/tasks.go`; the user asked, Dec 23, step 1 of the plan's "Next"): a task belongs to its project
  (`folderKey`: `lunokod`, `idea/<name>`, "" for HQ), one file each in `<state>/tasks/<key>.json`, kept with its whole
  history: no limit of 30 done or 40 steps. The chat still holds its project's open and done tasks in memory
  (`c.todos`, `c.doneTodos`) and works on them as before; `todosChanged` writes them (`saveTasks`, only what changed), the
  chat's file no longer has them. The app's list still gets the last 30 done (`doneList`), and steps made from the timeline (`forApp`).
  - Key `t-k7f3xq`, always with a digit, so that no word is taken for one (why: `docs/tasks-plan.md`); until Jan 2, 2027 `hgm-k7f3xq`. Those stay and
    work everywhere: both kinds are in `keyPattern` (`backend/tasks.go`), and whatever looks for a key uses it. It's on the task's page; Claude is told it with the task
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
    - **What's shown is the title, not the key** (the user, Jan 2, 2027; hgm-nxkxb5): "◆ The camera for the code", violet, in the text's own font, and it goes on in the
      next line as the words around it do. Of an unknown one (another computer's, deleted) the key stays. What's copied, quoted or stored has the key.
      - The names come by `GET /api/tasks/names` (`backend/task_names.go`): all of them once, kept by the app, then only what has changed, each time the whole
        list comes; over them the list's own. `TaskNames.swift`, `web/src/model/names.ts`, `android/shared/kotlin/model/TaskNames.kt`. Not asked key by key: each text would jump.
      - A notification gets them from the server (`keysNamed`). Read aloud, an unknown key is left out.
      - Where the title stands already (cards, headers, news, linked tasks) there's no number; the title is what leads to the task. In the history "key title" loses its title on the way (`keysOnce`).
      - The agents are told to write the key alone (`keyNamed`, `keyRev`), or the title would stand there twice.
      - An app from before shows `t-…` as plain text, `hgm-…` as its link.
    - The key's own look, where it's seen (the user, Dec 24: a color and maybe an icon): ◆ and the key in JetBrains Mono, violet, no underline;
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
    On Dec 23 that was two new tasks of lunokod's chat. `TestTaskStore`, `TestTaskMigration`, `TestFindKeys`, `TaskScreen/testKey`.
