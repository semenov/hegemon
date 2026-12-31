# Several tasks at once

By default a project does one task at a time. Allow more, and each works in a copy of the project, so they don't get in each other's way.

## Turn it on

Open the project's tasks, then **Tasks at once**, and choose a number, up to 12. Or tell the chat: "do three tasks at once".

Two or three is a good start. More tasks use your [limits](limits.md) faster and need more of the computer: builds take memory.

## How they don't collide

![Three tasks work in copies and are merged one at a time](img/copies.svg)

1. Each task that changes files gets its own copy of the project and its own git branch.
2. It works and commits there. Your folder isn't touched.
3. When it's finished, it brings in what others have done meanwhile and checks itself again.
4. Then its work is merged into your main branch, one task at a time. Those in line show {violet|Waits to merge}.

If you've changed something in the project's folder yourself and haven't committed it, it stays yours. Tasks don't overwrite it.

> **It needs git.** The project's own folder has to be a git repository. New projects made in Lunokod are. Without git tasks go one after another, right in the folder.

## Two special kinds

- **Changes no files**: the task only looks into something. Such tasks don't wait for the others.
- **Goes alone**: the task would get in everybody's way, a big renaming for example. It starts when the others are done, and those that change files wait for it.

The agent marks tasks itself. You can change it on the task's page, under **How to do it**.

## Rules for all tasks

Is there something that only one task may use at a time, or a check that must always run? Tell the project's chat. It keeps **The project's rules for tasks**, and every task gets them.
