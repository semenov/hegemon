# What the agents are told, and what may be written there

The user, Dec 25 (hgm-hcpdp9), on what Hegemon gives the agents: tell apart "what is tied purely to my setup, what belongs to Hegemon, what will be
useful to other users"; "I have some 150 projects there, and other people may have 1 project, 2, 3, in no way connected".

## The rule

A text for an agent goes to everybody who has Hegemon, with every chat or task. Before a sentence is written into one, ask whom it's for:

1. **Everybody**: how Hegemon works (tasks, quick replies, secrets, the background). Into the constant. Say "often on a phone", not "on a phone": some have only the Mac.
2. **Those who have a certain thing**: another project, another agent, a key of OpenRouter's, a git repository, macOS. Only to them. The conditions are in `backend/has.go`.
3. **One person**: their servers, folders, projects, tools, habits, how they've arranged things. **Never in the program.** Its place is that person's `~/.claude/CLAUDE.md` (all four agents get it: Claude and OpenCode read it themselves,
   Codex and Antigravity have it put into their instructions; Codex only where there's no `~/.codex/AGENTS.md`), the project's CLAUDE.md, the project's rules for tasks (`hegemon parallel --rules`), or the agent's memory. The user's
   `~/.claude/CLAUDE.md` isn't changed without asking them.
4. **Those who develop Hegemon**: CLAUDE.md and `docs/` here. They go to no user's agent, but the repository is open.

A wish of the user's that everybody would want is 1 or a setting; the reason for it ("they drift into other work") is a comment in the code, not in the text.
Examples in the texts are made up (`shop`, `shop-db`), and so are those in a command's `--help`, which agents read too.

What's said once or never in a project's life (how to set up tasks in parallel) goes into the answer of the command that does it, not into every chat: `parallelSteps`.

`TestNothingPersonal` looks through all the program's texts for names, addresses and folders of the user's; `~/Dev` is said as the folder the projects are in (`{projects}`, `inProjects`).
A new server or project of the user's isn't in its list: add it there when it's come up.

## What's said to whom

| | To whom |
|---|---|
| Quick replies, background, secrets, names of commands, tasks, the manager's role, `hegemon send` | everybody |
| Moving work to another project, `hegemon projects`, `task need`, work done in other projects | with another project, not archived. Else `focusAlone` (offer a new project), `linksAlone`, `managerAlone`, `agreedAlone` |
| "The projects may have nothing to do with each other" | with another project |
| `--codex`, `--opencode`, `--antigravity`, `--claude` | where that agent is installed and signed in |
| Models by example ("Carbon", "Luna") | with two agents or more; else `modelsOfOne` |
| Models paid from OpenRouter | with its key |
| How to set up tasks in parallel | in the answer of `hegemon parallel`, where copies are possible; else why they aren't |
| How to work beside others in copies (`copyRules`, `severalAtOnce`) | where more than one goes at once |
| Folders macOS guards | on a Mac; with the projects' own folder, and that it's open if it's itself in Documents or the like |

The shortened texts are made from the whole ones by swapping pieces; change the whole one, and `TestInstructionsFit` says which piece isn't found any more.

## When it changes for a chat that goes on

OpenCode and Antigravity get their instructions anew when they've changed. A session of Claude's or Codex's keeps what it began with. So:

- **The person has something new** (a second project, another agent signed in): `ChatMeta.Heard` is what the session knows of; `hasNote` tells the rest once, with the next message. What has gone isn't told, and isn't told again when it's
  back: an agent signs out for an hour. After a compact Claude's is what its program was started with (`promptHeard`), Codex's what the thread began with (`ThreadHeard`). A chat from before Dec 25 has none: it counts as knowing all.
- **The text itself has changed**, and old chats must know: `promptRev`, `docs/chat-ui.md`. On Dec 25 it stayed at 24: nothing in the change was news to the user's chats.

Tasks get their rules anew with each task (`rulesFor`), so nothing of this is needed there.

## What of the user's was in the texts, and where it is now

- "They drift into other work without noticing" (`focusPrompt`): the reason, gone from the text; the setting "Work for another project: ask" stays.
- Old notes on hangar and Remote Control being out of date (`planningPrompt`): in the memory those notes are in, that of Claude in `~/Dev`.
- "`homebase ls`" for finding a service that runs from a moved folder: "look for the job that names it".
- `~/Dev`: the folder from the settings. `homebase` in the examples of `hegemon send --help`: `shop`.

A place in Hegemon's settings for one's own instructions was thought of and not made: `~/.claude/CLAUDE.md` does it already, for all four.

## The project's own notes: what's personal in them (Dec 25; a proposal, nothing moved)

They go to nobody's agent, but the repository is public, with all its history. No passwords or keys are in them. Purely the user's:

- `CLAUDE.md`: the ids of their iPhone, iPad and simulator, the commands to install on them; `homebase deploy` and thor; how they want to be told of an install.
- `docs/credentials.md`: nearly all of it: where each key and token lies on this Mac, the Apple team, the key's id, the DNS records, names of their other services.
- `docs/dictation.md`: steno is their own service. `docs/mac-permissions.md`, `projects-list.md`, `friends-plan.md`, `history.md`: names of their other projects as examples (roboops, home-voice, hangar), `~/Dev`.
- Their words, quoted with dates, all over `docs/`: that's why things are as they are, and useful to who develops this.

Proposed: one file outside git, `docs/mine.md` in `.gitignore`, with the devices, the server, `credentials.md` and the install commands filled in; CLAUDE.md names it ("if it's there, read it") and keeps the commands with `<phone>` in place of
the ids. Copies of the project get it by themselves, as other small ignored files. The names of other projects and the quotes stay. What's in git's history stays there in any case: nothing in it opens anything, so it isn't worth rewriting.
