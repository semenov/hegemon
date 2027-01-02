# Tasks: the plan (agreed with the user, Dec 23)

The aim, in the user's words: as much work as possible done by itself from the list, then they come and check.
How tasks work now: `docs/task-queue.md`, Tasks and Auto mode. Strike out here what's done, and describe it there.

- A task is a conversation of its own (its Claude session) with a status: New, In progress, Needs you, Done. Claude
  sets it and logs its main steps in the task.
- A question must not get lost: auto mode only looked whether Claude had finished, so the next task ran over it. The task
  goes to Needs you, the next one starts at once (they're mostly unrelated); the answer puts the task first in the queue, and it
  goes on in its own session. Only tasks that continue the blocked one wait.
- Before blocking, Claude decides ordinary things and writes down what it assumed, adds a clear bug found on the way as a new task
  instead of asking (debatable: waits for the user), and finishes all that doesn't depend on the answer.
- Blocked: what's finished and works is committed as usual; the unfinished goes to the task's own branch, and the folder
  back to a working state (without git: to a separate folder). On the answer Claude takes it up and merges.
- The whole queue of a project stops only when the project is broken and can't be put back, or no task can run (login expired).
  A limit is waited out. Purchases and the irreversible block their own task only.
- Notifications: Done (quiet, a line of result), Needs you (sound, the question), Queue stopped (sound, why). A tap opens the
  task; each can be turned off in the settings.
- Messages that ask for work become tasks by themselves (Claude files them); questions are just answered. Unrelated while
  Claude works: into the queue. Auto by default for every task, with a switch per task. One at a time per project.
- "+ Task" listening at once is to be undone: the user doubts it. The tab opens the task list, where a large mic adds one. (Dec 24: both gone, new tasks come only from the chat.)
- Editing a task needs dictation; drag handles in the list (press and hold works, but nothing shows it).
- Our instructions go only with Lunokod's own launch of Claude (`--append-system-prompt`, notes with messages), never into
  CLAUDE.md or ~/.claude: the standard client must keep working.

Order: 1. statuses, a session per task, blocking with branches, notifications (built Dec 23). 2. The task screen (full screen, not a sheet)
with dictation, handles, the new "+ Task" (built Dec 23). 3. A Tasks tab on the main screen, all projects: Needs you, In progress, Next, Done (built Dec 23).
4. ~~Messages become tasks, auto by default.~~ Built Dec 23, night.

## Next: tasks as the app's center, a local issue tracker (agreed Dec 23, evening)

The user wants to see from the main screen what was done today, what is being done, what's ahead, across all projects,
and open any task to see what went on in it, kept for history. Chats stay for conversation. Their worry was tokens: a
fresh session per task costs about the same or less than a long conversation (every turn of a 100k one reads 100k;
a new one starts at ~20-30k and rereads the files it needs; steps are a few hundred tokens each). The overlap of two tasks
on the same code is what "Continues the previous one" is for.

1. ~~Tasks belong to a project, not a chat: a store of their own on the Mac, full history, an id each.~~ Built Dec 23
   (`backend/tasks.go`; `docs/task-store.md`, The task store). The id was `hgm-k7f3xq`, now `t-k7f3xq`, not #1, #2: the user's call (below).
2. ~~A task's page as an issue~~ (built Dec 23; `docs/task-screens.md`, The task's page): status, the text, a timeline (Claude's steps and comments, the user's answers, the result,
   the commit or branch), and "Session" to open its whole transcript as a chat (read, or go on).
3. ~~The main screen: a "Today" block (done today, in progress, next, needs you) with counts, into a project's tasks or a task.~~ Built Dec 23, night.
4. ~~Every task in its own session, by hand too (no longer into the current conversation); a task that plainly continues the
   one before stays in its session.~~ Built Dec 23, night (`docs/task-store.md`, Rooms).
Step 4 of the earlier plan (messages become tasks, auto by default) was built with these: the user wanted all at once.

~~Left for later: adding a task from the all-tasks screen with a choice of project.~~ Built Dec 31 (`docs/task-screens.md`, A new task there).

## Several tasks at once (agreed Dec 24)

The user: "let's think how to do it so that several tasks can work on a project in parallel". They chose steps 1 and 2 together, as two tasks.

1. ~~Tasks that change nothing in the files (research, finding a cause) go at once, beside the one being done.~~ Built Dec 24
   (`backend/lanes.go`; `docs/task-queue.md`, Several at once).
2. ~~Two tasks that change files at once, each in a copy of the project of its own (a git worktree, its own branch), merged into main
   one at a time; turned on per project, off by default, tried on Lunokod first.~~ Built Dec 24 (`backend/copies.go`;
   `docs/task-copies.md`, In copies).
3. ~~A number per project, 1 to 3, also set through the project's chat with the project's rules; projects of several repositories.~~ Built Dec 24 (the user: "it depends on the
   project what can be done in parallel there, what's shared"; "I don't think there'll be trouble if something gets merged"). Each copy of Lunokod takes about 1.3 GB, its simulator more.
4. ~~All tasks in copies, also one at a time.~~ Built Dec 25 (`docs/task-copies.md`, In copies). Projects without git in their own folder go one at a time, for good: the user's restriction, Dec 25. Several repositories in one folder were taken out again with it.

Small tasks about one place are done in one session (built Dec 24, `backend/together.go`; `docs/task-queue.md`, Several small tasks in one session).

Turned down: several tasks in one folder without copies. They break each other's builds and commit each other's work.

The id (the user, Dec 23): it must be found in any text, log or commit and be ours beyond doubt, typed on a keyboard,
copied and said aloud, short. Turned down: `#17` (GitHub's), `HG-17` (a project could be called so; Jira's form; `hg` is
Mercurial), `◆17` (no key for it), `hgm17` (two people's Macs both have a 17), `hgm-vs17` with the person's initials
(has to be typed and agreed on, two people may have the same ones; git's name isn't there on every machine), a
random tag per machine plus a counter (hidden state). Taken: `hgm-` and 6 random characters without 0/o/1/l/i
(887 million; on one Mac never twice). Order is by date. Commits carry a `Task: <id>` line.

Since Jan 2, 2027 (hgm-nxkxb5) `t-` and six of the same characters, at least one a digit: `hgm-` was left from the first name, and a number must not hang on
the app's name. Random still: later several computers will make and take tasks of one project without agreeing on the next number. Turned down by the
user: `lun-`, `#`, `@`, `~`, `+` and other signs, `project-214`, no prefix, words. The old ones, some thousand, stay as they are for good.
People see the title in its place (`docs/task-store.md`), so the number needn't be a pretty one.

Also from the user, for what comes later: each project gets a control session (its chat: where the user talks and
tasks come from), and each task a session of its own; later several at once (worktrees or the like), so a task keeps
a list of runs, not one session. Projects are mostly one git repository, but a folder may hold several, or none.

## Commands of hours (agreed Dec 25)

~~A task hands a long command to Lunokod, leaves the queue and goes on by itself when it ends.~~ Built Dec 25 (`docs/task-queue.md`, Long commands). Of the ways offered the user picked this one, not tied to the session.

## Projects that work for one another (agreed Dec 25)

~~A matter that takes several projects is finished by itself: moved work reports back, a task asks another project's chat, asks for a task there and waits for it.~~ Built Dec 25
(`docs/other-projects.md`, Work for one another).

## Several computers, several people (agreed Jan 2, 2027)

The scheme, its words, what's laid down for it and what's put off: `docs/hosts.md`.
