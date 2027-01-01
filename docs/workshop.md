# Projects around clean repositories (hgm-kgkaz2, Dec 27)

Called "workshop" (мастерская) while it was an idea; in the app it's **"Around repositories" / «Вокруг репозиториев»**. The first version: the base. Sending the branch for review came on Dec 31, below.

## What for

The user: somebody has a project at work, can't commit anything of their own there, and still wants notes, tools and the rest around it in Lunokod;
the project may be several repositories; several agents should work at once. And not only work: a public repository has the same trouble.

So the question isn't how many repositories, or whose, but: **may anything of one's own go into the repository?** If yes, it is the project, as ever. If not, a private project goes around it.
An ordinary project and a topic are as they were; Lunokod itself isn't turned into one (the user's own decision, not taken).

## How it lies

    ~/Dev/work/          the project: a private git, on the top level as the rule wants
      CLAUDE.md notes/ tools/
      lunokod.json       says that it's such a project, and where the repositories come from
      repos/             in .gitignore, and in .git/info/exclude for a branch from before
        backend/         clean repositories, each with its own git
        frontend/

- `repos/` is a convention, with one repository too: a second is put beside it and no path changes; which repositories are meant needn't be guessed (a downloaded example, somebody's library).
- `lunokod.json`: `{"repos": {"backend": {"url": "..."}}}`, no url for one that's only here. What others wrote in the file is kept. **The key `repos` makes the project such a one** (`isAround`); a file of that name with other things in it doesn't.
  A name and a password in an address never get into the file, the log or a text (`cleanLink`).
- Nested git needs nothing special, no submodules (each commit inside would need one outside).
- **Nothing is tied to GitHub** (the user, Dec 27: "it may be on some GitLab, or on something else"): any address, ssh or https, another port, a folder, or none. The main branch has any name: tasks begin from the one the repository is on in the project's
  folder (`innerBase`), unless that's a task's; then from what its server calls the main one.
  A base renamed or deleted while a task went on: its changes are shown, landed and undone against `innerBase`, with none against the commit it began from (`RepoMark.baseNow`).

## Making one

- **New, "Around repositories"**, the addresses, Create (`AroundSheet`, `POST /api/chats` with `idea` and `repos`). The folder is named after the repository. An address that isn't one is said there and the typed stays.
  The agent runs `lunokod repos clone`, looks at what's come, writes CLAUDE.md.
- **By the chat**: `lunokod repos add <address>`.
- **A project that's there** (`makeAround`): `lunokod repos around` changes nothing and says what would go where and what's in the way; the chat looks for what the new paths would break, tells the user and asks; on their yes `--agreed`.
  The folder is itself a repository: all that's in it moves one level down as it is, with what isn't committed, what git ignores, its branches. Several side by side and no git: they move into `repos/`. Nothing is copied or deleted; name, chat and tasks stay.
  Not while a task or a command runs there. `.git` goes last (`moveDown`), so that cut off halfway it's still seen as what it was, and the same command goes on.
- **Cloning is the server's** (`bringRepos`), not the agent's: Codex's sandbox closes `.git`, and a clone outlives a turn. Plain git with the sign-in the computer has; it never asks (`quietGit`: no prompt, ssh in batch mode), one that's silent for long is stopped, and
  `cloneTrouble` says in plain words what's wrong (no sign-in, no such repository, no connection), then git's own.

**The hint**, one, unobtrusive, not at the first launch: a card in the draft and the panel of a project (`AroundCard`), put away for good with the cross; and a sentence in the chats' instructions (`aroundPrompt`): offer it once, when it's plainly the case. The card shows
for (`aroundHint`): a repository that has an address and in whose last 200 commits most are others' ("shared"); a folder without git that holds two repositories or more ("several"). By what git here knows; no server is asked.

## Tasks

- A task's copy is a worktree of the project and, in the same places inside it, a worktree of each repository, all on the task's branch (`openInner`). What git doesn't have is brought into each as into the copy (`docs/task-copies.md`, In copies).
- What a branch began from is kept in the repository's own config (`branch.<task>.lunokodBase`), whatever the user switches to there meanwhile.
- **The end**: the project's own files are merged by themselves, as ever. What was done in a repository **stays on the task's branch there: not merged, not sent** (until the person sends it: A request for the branch). `lunokod task done` isn't taken until the report names each changed repository and its branch
  (`unnamed`); the task's page shows them too, as not merged. Branches with nothing on them are removed.
- **Going on**: `lunokod task answer`, or a task continued in the same session, has the same branch, or begins from it. A new task begins without others' work; with `--after` it has it. The agent is told which branches wait.
- **Merging**, only when the user has said so in so many words: the chat with git, or the task with `lunokod task land <repository>`; on this computer only.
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
- `AroundRepos` (UI tests): `testNew`, `testWord` (`LUNOKOD_PROJECT`: a project with the hint and no chat), `testPanel` (`LUNOKOD_CHAT`, `LUNOKOD_REPONAME`); `LUNOKOD_SHOTS=<dir>`, `LUNOKOD_RU=1`.
- Done live on Dec 27, on Haiku: a project made around two repositories; a task over both (the rules in one's AGENTS.md kept: the commits' style, docstrings), its notes merged into the project, its branches left; the same task gone on with, in the same branches; a repository
  turned into such a project after the plan and a yes. On GPT-6 Luna: a task in one repository, with `.git` closed. It reported the commit as merged, since `lunokod task land` had said "Everything of yours is in main already"; so `merge` and `land` now add what is NOT merged
  (`workplace.stays`). Tried again after that, its report said "not merged". OpenCode and Antigravity weren't tried: they get the same texts, and the copies are the server's.

## A request for the branch (hgm-2ys2gu, Dec 31)

`backend/requests.go`; in the app `TaskReview.swift`: a card on a finished task's page and its panel.

**The way of it**: the task leaves a title and a text (`lunokod repos request <repository> --title …`, nothing is sent by it; without one they're made from the commits) → the page says that the work is only on this computer → the panel shows where to, the words, the commits, and
warns of files that may have keys and commits that name Lunokod or the task → one button sends all the repositories → the task is in review → the reviewers' remarks come to the page, and by a tap to the task's own session, same branch → after its report "Send the new commits", a yes of its own.

- **The yes is the person's**: that button, with the commit of each repository that was shown (`heads`; anything else has changed: 409), or their word in the project's chat, `lunokod repos send <task>` and then `--agreed`, refused in a turn without a word of theirs (`forAgents`). A task's session can't send.
- **The server pushes, not an agent** (`farGit`): plain git with the computer's sign-in, asks nobody, 90 s at most. **Nothing that the repository itself names runs**, no hook, `credential.helper`, merge driver or a remote's program:
  agents could have written them, and this is outside their sandbox (`gitViewEnv`, `docs/files.md`; `TestRequestRunsNothing`). So a sign-in set up only in that repository doesn't count, the person's `~/.gitconfig` does. A folder as the address is refused (`farWays`): its hooks would run.
  Git LFS's own hook, which uploads the files, is done by hand (written, never tried: no git-lfs on this Mac).
- **Never over somebody's work**: `--force-with-lease` with the commit seen there a moment before; a branch of that name that isn't ours stops it, and so do commits others added to ours. Never to the main branch (`branchFit`). A task that has rebased may write over its own.
- **What stops it** (`trouble`), nothing is mended behind one's back: no address, no sign-in, no right to write, no connection; and what the task can put right (`agent`, the button "Have Claude do it"): commits of the local main branch that its server hasn't got and that would go along, a conflict with the main branch there, a name that's taken.
  Being merely behind the main branch is no trouble. What a task took in from `origin/<main>` isn't counted as its work (`notTheirs`).
- **Which server** is seen by its answer to the push first, then by its name (`serverKind`). *Any*: the address it answers with is the link. *GitHub*: opened by `gh api`, with the sign-in `gh` has. *GitLab*: by push options with the push itself, no program needed; state and remarks only with `glab`.
  Without `gh` or `glab` the link opens the request's page, and the person ends the review themselves ("The review is over").
- **Several repositories**: one request for each, the later ones name the earlier; both servers show that on the earlier ones too.
- **A fork**: git's own word for it, `remote.pushDefault`: the branch goes there, the request from there into origin. Lunokod makes none: that's public, the chat asks first.
- **In review** (`Todo.inReview`, `stage: "review"`): a finished task with a request that isn't over. It holds no copy, stays on the lists however old it is, and is counted as done. Older apps, and Android so far, show it as done.
- **Remarks**: every ten minutes (`watchRequests`) and when the panel is opened; a notification for people's, not for bots'. They go to the task as strangers' words, in quotes: anybody can write under a public request. That's why they don't go by themselves.
- Turned down: Lunokod rebasing by itself (untested work would go out), merging the request from here (whose repository it is, only the person knows).

Trying it: `TestRequest*` (a bare repository as the server, a `gh` made up; `PATH` without the real one), `tools/stage-review.py` with the UI test `ReviewTask`. Never tried with a real GitHub or GitLab: nothing was to be sent to others' repositories.

## To mind

- Claude's trailer in commits may be out of place in others' repositories: they're made in the style of the log, the trailer is the agent's own habit. Whether a company lets agents see its code Lunokod can't know.
- What was published stays in a public repository's history, also once the notes have moved.
- Several repositories in one project were built on Dec 24 and taken out on Dec 25 (`loose.go`, in git's history before hgm-yfupc3): nobody used it. This doesn't go against the rule of that day: the project is on the top level with git of its own.
- Turned down: notes hidden in the repository by `.git/info/exclude` (no history, easily lost, no good for several); a project for each repository (no place for what they share, a task over two is torn apart).
