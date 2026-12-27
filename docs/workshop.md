# Projects around clean repositories (hgm-kgkaz2, Dec 27)

Called "workshop" (мастерская) while it was an idea; in the app it's **"Around repositories" / «Вокруг репозиториев»**. The first version: the base. Pull requests are a step of their own, below.

## What for

The user: somebody has a project at work, can't commit anything of their own there, and still wants notes, tools and the rest around it in Hegemon;
the project may be several repositories; several agents should work at once. And not only work: a public repository has the same trouble.

So the question isn't how many repositories, or whose, but: **may anything of one's own go into the repository?** If yes, it is the project, as ever. If not, a private project goes around it.
An ordinary project and a topic are as they were; Hegemon itself isn't turned into one (the user's own decision, not taken).

## How it lies

    ~/Dev/work/          the project: a private git, on the top level as the rule wants
      CLAUDE.md notes/ tools/
      hegemon.json       says that it's such a project, and where the repositories come from
      repos/             in .gitignore, and in .git/info/exclude for a branch from before
        backend/         clean repositories, each with its own git
        frontend/

- `repos/` is a convention, with one repository too: a second is put beside it and no path changes; which repositories are meant needn't be guessed (a downloaded example, somebody's library).
- `hegemon.json`: `{"repos": {"backend": {"url": "..."}}}`, no url for one that's only here. What others wrote in the file is kept. **The key `repos` makes the project such a one** (`isAround`); a file of that name with other things in it doesn't.
  A name and a password in an address never get into the file, the log or a text (`cleanLink`).
- Nested git needs nothing special, no submodules (each commit inside would need one outside).
- **Nothing is tied to GitHub** (the user, Dec 27: "it may be on some GitLab, or on something else"): any address, ssh or https, another port, a folder, or none. The main branch has any name: tasks begin from the one the repository is on in the project's
  folder (`innerBase`), unless that's a task's; then from what its server calls the main one.

## Making one

- **New, "Around repositories"**, the addresses, Create (`AroundSheet`, `POST /api/chats` with `idea` and `repos`). The folder is named after the repository. An address that isn't one is said there and the typed stays.
  The agent runs `hegemon repos clone`, looks at what's come, writes CLAUDE.md.
- **By the chat**: `hegemon repos add <address>`.
- **A project that's there** (`makeAround`): `hegemon repos around` changes nothing and says what would go where and what's in the way; the chat looks for what the new paths would break, tells the user and asks; on their yes `--agreed`.
  The folder is itself a repository: all that's in it moves one level down as it is, with what isn't committed, what git ignores, its branches. Several side by side and no git: they move into `repos/`. Nothing is copied or deleted; name, chat and tasks stay.
  Not while a task or a command runs there. `.git` goes last (`moveDown`), so that cut off halfway it's still seen as what it was, and the same command goes on.
- **Cloning is the server's** (`bringRepos`), not the agent's: Codex's sandbox closes `.git`, and a clone outlives a turn. Plain git with the sign-in the computer has; it never asks (`quietGit`: no prompt, ssh in batch mode), one that's silent for long is stopped, and
  `cloneTrouble` says in plain words what's wrong (no sign-in, no such repository, no connection), then git's own.

**The hint**, one, unobtrusive, not at the first launch: a card in the draft and the panel of a project (`AroundCard`), put away for good with the cross; and a sentence in the chats' instructions (`aroundPrompt`): offer it once, when it's plainly the case. The card shows
for (`aroundHint`): a repository that has an address and in whose last 200 commits most are others' ("shared"); a folder without git that holds two repositories or more ("several"). By what git here knows; no server is asked.

## Tasks

- A task's copy is a worktree of the project and, in the same places inside it, a worktree of each repository, all on the task's branch (`openInner`). What git doesn't have is brought into each as into the copy (`docs/projects-list.md`, In copies).
- What a branch began from is kept in the repository's own config (`branch.<task>.hegemonBase`), whatever the user switches to there meanwhile.
- **The end**: the project's own files are merged by themselves, as ever. What was done in a repository **stays on the task's branch there: not merged, not sent**. `hegemon task done` isn't taken until the report names each changed repository and its branch
  (`unnamed`); the task's page shows them too, as not merged. Branches with nothing on them are removed.
- **Going on**: `hegemon task answer`, or a task continued in the same session, has the same branch, or begins from it. A new task begins without others' work; with `--after` it has it. The agent is told which branches wait.
- **Merging**, only when the user has said so in so many words: the chat with git, or the task with `hegemon task land <repository>`; on this computer only.
- **Nothing gets lost**: before a copy goes to another task or is removed, what isn't committed in its repositories is committed to their branches (`parkInner`); a repository the task cloned into `repos/` itself goes to the project's (`bringHome`), what can't go there is kept
  aside with the project's kept things. Deleting a project names what in its repositories is only here (`FolderInfo.repos`).
- Two tasks done together in one session aren't formed in such a project (`together.go`): one branch would hold the work of both.
- Rules in the note that go before the usual ones: nothing of one's own into the repositories, commits in the style of their log and without the `Task:` line.

## Instructions for the agents

The user asked (Dec 27) whether all agents understand CLAUDE.md. The one in the project's folder all four get by themselves or by us (`docs/instructions.md`). One in `repos/backend/` lies deeper than the folder they work in: Claude Code takes a CLAUDE.md from there
only once it opens a file beside it, and no AGENTS.md; Codex takes only what's in its folder and above. So nobody is left to that: all are told (`aroundOwn`) to read a repository's own before changing anything in it, with the paths of those it
has (`ownNotes`), in the chat, in a task in a copy, in the folder and in one that only reads (`TestAroundInstructions`). Where a repository's rules say to push or open a request, ours go first.

Notes useful to all who work on the code belong in the repository; servers, plans, drafts, own rules in the project.

## In the app

`Around.swift`. In the panels one row, "Repositories", since the session's panel doesn't scroll; tapped, a sheet with each one's address, branch and the tasks' branches that wait. With API below 10 nothing of it shows (`docs/versions.md`).

## Trying it

- `TestAround*`, `TestRepos*`, `TestMakeAround*`, `TestClone*` (`around_test.go`): local repositories only.
- Live, with nothing leaving the computer: a scratch server (`docs/testing.md`) started with `GIT_CONFIG_GLOBAL` naming a file with `[url "/tmp/x/far/"] insteadOf = git@gitlab.corp.example:`, and bare repositories in `/tmp/x/far`. Agents then clone, fetch and push to these.
- A card that's no view until the server has answered can't have a `.task` of its own, it never runs: what holds an `AroundCard` asks (`asksRepos`), and again once the server's version is known.
- `AroundRepos` (UI tests): `testNew`, `testWord` (`TOWER_PROJECT`: a project with the hint and no chat), `testPanel` (`TOWER_CHAT`, `TOWER_REPONAME`); `TOWER_SHOTS=<dir>`, `TOWER_RU=1`.
- Done live on Dec 27, on Haiku: a project made around two repositories; a task over both (the rules in one's AGENTS.md kept: the commits' style, docstrings), its notes merged into the project, its branches left; the same task gone on with, in the same branches; a repository
  turned into such a project after the plan and a yes. On GPT-6 Luna: a task in one repository, with `.git` closed. It reported the commit as merged, since `hegemon task land` had said "Everything of yours is in main already"; so `merge` and `land` now add what is NOT merged
  (`workplace.stays`). Tried again after that, its report said "not merged". OpenCode and Antigravity weren't tried: they get the same texts, and the copies are the server's.

## Next: a request for the branch

Not built (the user, Dec 27: "pull requests are a separate topic; first the base").

- **What's common to all servers is a branch sent by a plain `git push`.** Opening the request depends on the server: a pull request on GitHub, a merge request on GitLab, others have their own ways, some none. So first: push the task's branch after one yes, and show the
  address the server answers with. Opening it from here, server by server, after that.
- From a fresh main, one per repository that was changed, linked to each other, after one yes for all of them.
- Then the task isn't done but in review: a new state that holds no copy; what the reviewers say goes on in the same task and branch.
- Whose repository it is and whether its main is protected would matter only for merging by itself; until then the user says.

## To mind

- Claude's trailer in commits may be out of place in others' repositories: they're made in the style of the log, the trailer is the agent's own habit. Whether a company lets agents see its code Hegemon can't know.
- What was published stays in a public repository's history, also once the notes have moved.
- Several repositories in one project were built on Dec 24 and taken out on Dec 25 (`loose.go`, in git's history before hgm-yfupc3): nobody used it. This doesn't go against the rule of that day: the project is on the top level with git of its own.
- Turned down: notes hidden in the repository by `.git/info/exclude` (no history, easily lost, no good for several); a project for each repository (no place for what they share, a task over two is torn apart).
