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

A wish of the user's that everybody would want is 1, not a setting (CLAUDE.md, "One way of working"); the reason for it ("they drift into other work") is a comment in the code, not in the text.
Examples in the texts are made up (`shop`, `shop-db`), and so are those in a command's `--help`, which agents read too.

What's said once or never in a project's life (how to set up tasks in parallel) goes into the answer of the command that does it, not into every chat: `parallelSteps`.

`TestNothingPersonal` looks through all the program's texts for names, addresses and folders of the user's; `~/Dev` is said as the folder the projects are in (`{projects}`, `inProjects`).
The names of private servers and projects it takes from the line `personal:` in `docs/mine.md`, where that's there: add a new one when it's come up.

## What's said to whom

| | To whom |
|---|---|
| A topic's rules in place of a project's (`topicPrompt`, `topicGrows`; `docs/topics.md`) | topics |
| Reading the projects from a topic, passing on to one (`topicProjects`) | topics of who has a project; told a going one with the first (`topicNote`) |
| Quick replies, background, secrets, names of commands, tasks, the manager's role, `hegemon send` | everybody |
| Putting right what hangs in the tasks: stopping, starting (`managePrompt`; `manageHere` for HQ) | everybody |
| The order of the tasks: moving them (`orderPrompt`; `orderHere` for HQ) | everybody |
| The line for shared things, changing its order (`linePrompt`; `lineHere` for HQ) | everybody |
| Cancelling a task and taking it up again (`cancelPrompt`; `cancelHere` for HQ) | everybody |
| How things stand in all projects, work for any of them (`planningPrompt`) | HQ, the chat over all projects, there from the second project on |
| Moving work to another project, `hegemon projects`, `task need`, work done in other projects | with another project, not archived. Else `focusAlone` (offer a new project), `linksAlone`, `managerAlone`, `agreedAlone` |
| "The projects may have nothing to do with each other" | with another project |
| `--codex`, `--opencode`, `--antigravity`, `--claude` | where that agent is installed and signed in |
| Models by example ("Carbon", "Luna") | with two agents or more; else `modelsOfOne` |
| Models paid from OpenRouter | with its key |
| How to set up tasks in parallel | in the answer of `hegemon parallel`, where copies are possible; else why they aren't |
| How to work in a copy (`copyRules`), what the chat has to know of it (`inCopies`) | where the project has git in its own folder |
| How to add tasks that go beside others (`severalAtOnce`) | where more than one goes at once |
| That a new project has git already (`newProjectNote`) | in a project just made, if it got it |
| That a private project around clean repositories can be made (`aroundPrompt`; told to going chats by `aroundRev`) | chats of projects |
| What holds in such a project (`aroundChat`; for tasks `aroundRules`, `aroundInFolder`, `aroundReads`), and to read a repository's own instructions first (`aroundOwn`) | only in a project around repositories |
| Folders macOS guards | on a Mac; with the projects' own folder, and that it's open if it's itself in Documents or the like |

A task's question to the user is read by somebody who has forgotten everything (hgm-x46w4m, Dec 25): one or two sentences on what the task is about, what's to be decided, how the answers differ for them, what the agent advises. `blockedWords`, one text for all the rules of tasks. Its last paragraph, and that of any message with a question, is to be clear alone: `wholePrompt` (`docs/chat-ui.md`, Quick replies).
What's told with the user's words on a task's page: `talkNote`, `sharedTalkNote`.

The shortened texts are made from the whole ones by swapping pieces; change the whole one, and `TestInstructionsFit` says which piece isn't found any more.

## When it changes for a chat that goes on

OpenCode and Antigravity get their instructions anew when they've changed. A session of Claude's or Codex's keeps what it began with. So:

- **The person has something new** (a second project, another agent signed in): `ChatMeta.Heard` is what the session knows of; `hasNote` tells the rest once, with the next message. What has gone isn't told, and isn't told again when it's
  back: an agent signs out for an hour. After a compact Claude's is what its program was started with (`promptHeard`), Codex's what the thread began with (`ThreadHeard`). A chat from before Dec 25 has none: it counts as knowing all.
- **The text itself has changed**, and old chats must know: `promptRev`, `docs/chat-ui.md`. On Dec 25 it stayed at 24: nothing in the change was news to the user's chats.

Tasks get their rules anew with each task (`rulesFor`), so nothing of this is needed there.

## What of the user's was in the texts, and where it is now

- "They drift into other work without noticing" (`focusPrompt`): the reason, gone from the text; the rule stays.
- Old notes on hangar and Remote Control being out of date (`planningPrompt`): in the memory those notes are in, that of Claude in `~/Dev`.
- "`homebase ls`" for finding a service that runs from a moved folder: "look for the job that names it".
- `~/Dev`: the folder from the settings. `homebase` in the examples of `hegemon send --help`: `shop`.

A place in Hegemon's settings for one's own instructions was thought of and not made: `~/.claude/CLAUDE.md` does it already, for all four.

## The project's own notes: what's personal in them

They go to nobody's agent, but the repository is public. So what is purely the user's is in `docs/mine.md`, in `.gitignore` (the user, Dec 25; hgm-efsthr): the ids of their devices with the install commands, the servers, where each key lies,
names of private projects. In a note that stays, "another project of the user's" instead of its name; public ones (homebase, hangar, steno) may be named. The user's words with dates stay: they say why things are as they are.

- The one that counts is in the project's own folder. Copies of the project get it by themselves with each task, as other small ignored files (`bring`, `backend/copies.go`); a change made in a copy doesn't go back, so change it in the project's folder.
- `tools/keep-mine.sh` keeps each version in `~/.config/hegemon/mine/`, on `make install` too. It isn't a feature of the app: Hegemon's daily copy knows nothing of it.
- What it held before Dec 25 is in git's history and stays there: the user decided not to rewrite it ("no need to clean the history"). No passwords or keys were in it.

## Steps as a list

hgm-2v636r, the user, Dec 28, of "1) … 2) … 3) …" in one paragraph on a question's page: "add an instruction to always make numbered lists in Markdown, because it's inconvenient to read like that". `backend/lists.go`:

- `listPrompt`, the same for all four agents: with `askingRules` in every chat, with the line on the report in the three rules of tasks. Chats already going hear of it by `listsRev`.
- The likely cause wasn't Russian but the shape we gave: `briefWords` showed each part as one line. It says now that steps go on the lines below.
- **What's told is forgotten, so it's checked too** (`runOn`): three items or more, numbered from 1, in one line of a question's parts, a notice or a task's report go back to the agent. A question three times at most, a report once. Code, quotes (the user's words), "steps 1) and 2)" and a pair "1) … or 2) …" pass.
  Messages in a chat can't be sent back, there only the instruction works. `TestRunOn`.

## Asking the user, and their words

Since hgm-bhm8v2 (Dec 27) every agent that can ask the user is told the same, from one place: the shape of a question (`briefWords`, `docs/inbox.md`), to take back what has become pointless, what an important notice is for, and `quotePrompt`: the user's own words go into tasks
and comments as a quote, word for word, and nothing else does. Chats already going hear of it by `inboxRev`.
