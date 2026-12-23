# Tasks: the plan (agreed with the user, Dec 23)

The aim, in the user's words: as much work as possible done by itself from the list, then they come and check.
How tasks work now: `docs/projects-list.md`, Tasks and Auto mode. Strike out here what's done, and describe it there.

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
- "+ Task" listening at once is to be undone: the user doubts it. The tab opens the task list, where a large mic adds one.
- Editing a task needs dictation; drag handles in the list (press and hold works, but nothing shows it).
- Our instructions go only with Hegemon's own launch of Claude (`--append-system-prompt`, notes with messages), never into
  CLAUDE.md or ~/.claude: the standard client must keep working.

Order: 1. statuses, a session per task, blocking with branches, notifications (built Dec 23). 2. The task screen (full screen, not a sheet)
with dictation, handles, the new "+ Task" (built Dec 23). 3. A Tasks tab on the main screen, all projects: Needs you, In progress, Next, Done (built Dec 23).
4. Messages become tasks, auto by default.
