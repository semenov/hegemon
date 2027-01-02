# How tasks work

A task is a piece of work an agent does on its own, from start to report, while you do something else. You ask for it in plain words.

## Ask for one

- In the project's chat: just say what you want. The agent writes it up as a task.
- On the screen with all tasks: tap **New task**, pick the project and say what's needed.
- In the [general chat](general-chat-and-topics.md#general-chat): for several projects at once.
- [On schedule](schedules.md): "every weekday at nine, check the site's links".

One message can become several tasks. If they depend on each other, the agent puts them one after another.

## What happens then

![From your words to a report](img/task-path.svg)

When its turn comes in [the queue](queue.md), an agent gets the task's text and the project's notes, and decides ordinary things itself. If it can't go on without you, it [asks](inbox.md) and waits, and other tasks go on.

## Look at a task

Tap its card, in the chat or in the list. The page has the same parts in every state:

![A task's page](img/task-page.webp)

- What was asked, and the pictures and files that came with it.
- **How it's going**: the steps so far, in plain words.
- **Result**: the report, once it's done.
- **What changed**: the files, line by line.
- **Task's chat**: everything the agent wrote and did, if you want the details.

You can write to the agent right on the page, while it works or after.

## Change your mind

| You want to | Do this |
| --- | --- |
| Add a detail to a task in progress | Write it on the task's page |
| Change a task that hasn't started | **Change** on its page, or say it in the chat |
| Drop it | **Cancel the task** in the page's menu |
| Take back what a finished task did | **Undo changes** on its page. **Bring changes back** reverses that |
| Bring back a cancelled task | **Return to work** |

## Find an old one

**Search all tasks** looks through names, texts and reports. **History** keeps everything that was done, with **Statistics** on how long tasks take.

Every task has a number like `t-4k2x9p`. It's in the commits too, so you can go from a line of code to the talk that led to it. In what you read, its title stands in its place: a tap opens the task. The number itself is on the task's page, where a tap copies it.

> **Good to know.** The day of "done today" begins at five in the morning, so that a late evening counts as one day.
