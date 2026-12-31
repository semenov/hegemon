# The tasks on the screen: the main screen's block, the project's tasks, a task's page and card

**Tasks that haven't come yet** are never "No tasks" (hgm-5dscyx): the lists show what a chat does, a wheel or why there's no connection (`ChatComes` on iOS, `coming` on Android, `Coming` on the page). "No tasks" only once the list has loaded.

## On the main screen

- The tasks' block on the main screen (`TodayBlock` in `Views/AllTasks.swift`), above the chats, over all projects. The user, Dec 25, of "Tasks today" with four counts: "it isn't
  even obvious it can be tapped", nor how to see the tasks or search them. Of three drafts (`tools/tasks-entry-drafts`, on made-up tasks: `home.png`, `screens.png`; 1 the four counts
  under a title, 2 four tiles and a screen with tabs) they picked 3: the title "Tasks" with "All ›" (`HomeHead` since Dec 31, `docs/projects-list.md`) opens all the tasks; three counts, needs you, in progress, open, each its section (a fourth, waiting, while there are such);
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

## The project's tasks and the page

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

## The card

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
