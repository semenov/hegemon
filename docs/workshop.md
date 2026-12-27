# A workshop around clean repositories (an idea, Dec 27; nothing built)

Talked over with the user in the project's chat; they asked to keep it as an idea. Not a task yet. What's below is the chat's proposal; what the user
said themselves is marked.

## What for

The user: somebody has a project at work, can't commit anything of their own there, and still wants notes, tools and the rest around it in Hegemon;
the project may be several repositories; several agents should work at once. It would mostly end with a pull request of the task's branch in one or several repositories.
And not only work: a public repository has the same trouble, the notes for agents have to be kept, but the public project doesn't need them (Hegemon itself is one:
`docs/mine.md` lies outside git, so it has no history).

So the question isn't how many repositories, or whose, but: **may anything of one's own go into the repository?** If yes, it is the project, as now. If not, a workshop goes around it.

## How it lies

    ~/Dev/work/          the project: a private git of the user's own, on the top level as the rule wants
      CLAUDE.md notes/ tools/
      repos/             in the workshop's .gitignore, one line, which Hegemon can add
        backend/         clean repositories, each with its own git
        frontend/

- `repos/` is a convention, with one repository too: a second one is put beside it and no path changes; Hegemon needn't guess which repositories are meant
  (a downloaded example, somebody's library).
- Nested git needs nothing special: a command belongs to the nearest `.git` upwards. No submodules: each commit inside would need one in the workshop.
- Notes on the code itself, useful to anybody, stay in the repository beside it; servers, devices, plans, drafts and own rules go to the workshop.
- One could begin in the chat: "here are the links", and the agent clones them into `repos/`.

## Tasks at once

- A task's copy is a worktree of the workshop and, in the same places inside it, a worktree of each repository in `repos/`, on the task's branch. History is shared, nothing is
  cloned anew. Git has no command for all of them together: Hegemon makes them, and removes them, the inner ones first.
- What git doesn't have (dependencies, builds, databases, ports) each copy has for itself: small ignored files are brought already, for the rest a script in `tools/`.

## How a task ends

- The workshop's own files are merged by themselves, as now.
- A repository of the user's own: merged into main, as now. Somebody else's, an organization's, or with a protected main: a branch and a pull request. Hegemon would ask GitHub which it is;
  the user can say otherwise in the chat.
- Pull requests: from a fresh main, one per repository that was changed, linked to each other, after one yes for all of them.
- Then the task isn't done but in review: a new state. It holds no copy meanwhile; comments in the review go on in the same task and branch. This is the larger part of the work, not the worktrees.

## Now, and what to mind

- Today: a workshop without git works, its tasks go one at a time. With git a copy lacks what's in `repos/` (`docs/projects-list.md`, In copies).
- Several repositories in one project were built on Dec 24 and taken out on Dec 25 (`loose.go`, in git's history before hgm-yfupc3): nobody used it. This doesn't go against the rule of
  that day: the project is still on the top level with git of its own.
- Claude's trailer and task numbers in commits may be out of place in others' repositories. Whether a company lets agents see its code Hegemon can't know.
- What was published stays in a public repository's history, also once the notes have moved.
- Weaker: notes hidden in the repository by `.git/info/exclude` (no history, easily lost, no good for several); a project for each repository (no place for what they share, a task over two is torn apart).
- To begin with: worktrees of the inner repositories, and a branch instead of a merge.
