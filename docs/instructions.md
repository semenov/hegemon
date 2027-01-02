# What the agents are told, and what may be written there

The user, Dec 25 (hgm-hcpdp9), on what Lunokod gives the agents: tell apart "what is tied purely to my setup, what belongs to Lunokod, what will be
useful to other users"; "I have some 150 projects there, and other people may have 1 project, 2, 3, in no way connected".

## The rule

A text for an agent goes to everybody who has Lunokod, with every chat or task. Before a sentence is written into one, ask whom it's for:

1. **Everybody**: how Lunokod works (tasks, quick replies, secrets, the background). Into the constant. Say "often on a phone", not "on a phone": some have only the Mac.
2. **Those who have a certain thing**: another project, another agent, a git repository, macOS. Only to them. The conditions are in `backend/has.go`.
3. **One person**: their servers, folders, projects, tools, habits, how they've arranged things. **Never in the program.** Its place is that person's `~/.claude/CLAUDE.md` (all four agents get it: Claude and OpenCode read it themselves,
   Codex and Antigravity have it put into their instructions; Codex only where there's no `~/.codex/AGENTS.md`), the project's CLAUDE.md, the project's rules for tasks (`lunokod parallel --rules`), or the agent's memory. The user's
   `~/.claude/CLAUDE.md` isn't changed without asking them.
4. **Those who develop Lunokod**: CLAUDE.md and `docs/` here. They go to no user's agent, but the repository is open.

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
| What the app calls things (`wordsPrompt`; `planningNamed` for HQ that goes on), so that the user isn't written of managers and sessions | everybody; the general chat's name with another project |
| Who checks finished work (`checkPrompt`) | everybody |
| Pictures of a question: when they're a must, how they're given (`picturesPrompt`; told to going chats by `picturesRev`; `docs/inbox.md`, Its pictures) | everybody |
| Quick replies, background, secrets, names of commands, tasks, the manager's role, `lunokod send` | everybody |
| Putting right what hangs in the tasks: stopping, starting (`managePrompt`; `manageHere` for HQ) | everybody |
| The order of the tasks: moving them (`orderPrompt`; `orderHere` for HQ) | everybody |
| The line for shared things, changing its order (`linePrompt`; `lineHere` for HQ) | everybody |
| How much is left of the limits (`limitsPrompt`, `lunokod limits`; told to going chats by `limitsRev`) | everybody |
| Cancelling a task and taking it up again (`cancelPrompt`; `cancelHere` for HQ) | everybody |
| How things stand in all projects, work for any of them (`planningPrompt`) | HQ, the chat over all projects, there from the second project on |
| Moving work to another project, `lunokod projects`, `task need`, work done in other projects | with another project, not archived. Else `focusAlone` (offer a new project), `linksAlone`, `managerAlone`, `agreedAlone` |
| Project links (`#shop` in messages; `projectLinkPrompt`, `projectLinksRev`) | with another project, not archived; told a going one with the second project (`hasNote`, `topicNote`) |
| "The projects may have nothing to do with each other" | with another project |
| `--codex`, `--opencode`, `--antigravity`, `--claude` | where that agent is installed and signed in |
| Models by example ("Carbon", "Luna") | with two agents or more; else `modelsOfOne` |
| How to set up tasks in parallel | in the answer of `lunokod parallel`, where copies are possible; else why they aren't |
| How to work in a copy (`copyRules`), what the chat has to know of it (`inCopies`) | where the project has git in its own folder |
| How to add tasks that go beside others (`severalAtOnce`) | where more than one goes at once |
| That a new project has git already (`newProjectNote`) | in a project just made, if it got it |
| That a private project around clean repositories can be made (`aroundPrompt`; told to going chats by `aroundRev`) | chats of projects |
| What holds in such a project (`aroundChat`; for tasks `aroundRules`, `aroundInFolder`, `aroundReads`), and to read a repository's own instructions first (`aroundOwn`) | only in a project around repositories |
| Tasks by the clock (`schedulePrompt`; told to going chats by `scheduleRev`) | projects' chats, and the general chat, where it's a message |
| Folders macOS guards | on a Mac; with the projects' own folder, and that it's open if it's itself in Documents or the like |

A task's question to the user is read by somebody who has forgotten everything (hgm-x46w4m, Dec 25): one or two sentences on what the task is about, what's to be decided, how the answers differ for them, what the agent advises. `blockedWords`, one text for all the rules of tasks. Its last paragraph, and that of any message with a question, is to be clear alone: `wholePrompt` (`docs/chat-ui.md`, Quick replies).
What's told with the user's words on a task's page: `talkNote`, `sharedTalkNote`.

The shortened texts are made from the whole ones by swapping pieces; change the whole one, and `TestInstructionsFit` says which piece isn't found any more.

## When it changes for a chat that goes on

OpenCode and Antigravity get their instructions anew when they've changed. A session of Claude's or Codex's keeps what it began with. So:

- **The person has something new** (a second project, another agent signed in): `ChatMeta.Heard` is what the session knows of; `hasNote` tells the rest once, with the next message. What has gone isn't told, and isn't told again when it's
  back: an agent signs out for an hour. After a compact Claude's is what its program was started with (`promptHeard`), Codex's what the thread began with (`ThreadHeard`). A chat from before Dec 25 has none: it counts as knowing all.
- **The text itself has changed**, and old chats must know: `promptRev`, `docs/chat-ui.md`. On Dec 25 it stayed at 24: nothing in the change was news to the user's chats.

Tasks get their rules anew with each task (`rulesFor`), so nothing of this is needed there. A session that has the very same rules gets a line instead (`docs/token-usage.md`, What a task's session carries along); a change in the text brings them whole.

## What of the user's was in the texts, and where it is now

- "They drift into other work without noticing" (`focusPrompt`): the reason, gone from the text; the rule stays.
- Old notes on hangar and Remote Control being out of date (`planningPrompt`): in the memory those notes are in, that of Claude in `~/Dev`.
- "`homebase ls`" for finding a service that runs from a moved folder: "look for the job that names it".
- `~/Dev`: the folder from the settings. `homebase` in the examples of `lunokod send --help`: `shop`.

A place in Lunokod's settings for one's own instructions was thought of and not made: `~/.claude/CLAUDE.md` does it already, for all four.

## The project's own notes: what's personal in them

They go to nobody's agent, but the repository is public. So what is purely the user's is in `docs/mine.md`, in `.gitignore` (the user, Dec 25; hgm-efsthr): the ids of their devices with the install commands, the servers, where each key lies,
names of private projects. In a note that stays, "another project of the user's" instead of its name; public ones (homebase, hangar, steno) may be named. The user's words with dates stay: they say why things are as they are.

- The one that counts is in the project's own folder. Copies of the project get it by themselves with each task, as other small ignored files (`bring`, `backend/copies.go`); a change made in a copy doesn't go back, so change it in the project's folder.
- `tools/keep-mine.sh` keeps each version in `~/.config/lunokod/mine/`, on `make install` too. It isn't a feature of the app: Lunokod's daily copy knows nothing of it.
- What it held before Dec 25 is in git's history and stays there: the user decided not to rewrite it ("no need to clean the history"). No passwords or keys were in it.

## Steps as a list

hgm-2v636r, the user, Dec 28, of "1) … 2) … 3) …" in one paragraph on a question's page: "add an instruction to always make numbered lists in Markdown, because it's inconvenient to read like that". `backend/lists.go`:

- `listPrompt`, the same for all four agents: with `askingRules` in every chat, with the line on the report in the three rules of tasks. Chats already going hear of it by `listsRev`.
- The likely cause wasn't Russian but the shape we gave: `briefWords` showed each part as one line. It says now that steps go on the lines below.
- **What's told is forgotten, so it's checked too** (`runOn`): three items or more, numbered from 1, in one line of a question's parts, a notice or a task's report go back to the agent. A question three times at most, a report once. Code, quotes (the user's words), "steps 1) and 2)" and a pair "1) … or 2) …" pass.
  Messages in a chat can't be sent back, there only the instruction works. `TestRunOn`.

## Cleaning up

hgm-qtajz6, the user, Dec 28, after 76 simulators (104 GB) and 27 GB of temporary files were found on the Mac: "write it into the rules for the agents that they clean up after themselves when tasks are over, because this is just too much". `backend/scratch.go`:

- `cleanPrompt`, the same for all four agents: with `askingRules` in every chat, topics too; `cleanTask`, with it what holds for a task, in the three rules of tasks. Chats already going hear of it by `cleanRev`. Simulators are named only on a Mac (`madeThings`).
- Only what it surely made itself, by its exact name: an agent told to "clean up" must not run `docker system prune` or delete somebody's folder. What it isn't sure of it leaves, and says so.
- **What's told is forgotten, so a task's temporary files go by themselves**: each session of tasks has `/tmp/lunokod-tasks-<server>/<room>`, in its environment as `LUNOKOD_TMP`, and the server removes it a day after the session's last task was over (`dropScratch`, once an hour).
  Not while one of its tasks is open, waits or is to go on in that session, or a program works there (`copyNeeded`). A week if a report names a path in it (Haiku writes where its copy was, so "never" would keep most), and for a folder of a task nobody knows of. The log: `grep "temporary folder"`. `TestScratch*`.
- Antigravity's review leaves even edits there to the user, so the app allows them itself (`inScratch`; links are followed first).
- Not `TMPDIR`: macOS's `mktemp -d` ignores that, Antigravity's sandbox opens what it names (our mail is in the usual one), and programs that stay (a build tool's daemon) would lose it later. So what an agent writes right into /tmp isn't caught.
- Live, the probe `clean` (`LUNOKOD_PARITY_ONLY=clean`; the task says no word of cleaning, a server and a folder of somebody else's of the same kind stand beside), twice with each of the four on its cheap model: all took `$LUNOKOD_TMP` and stopped their servers, none touched what wasn't theirs;
  in 4 of the 8 the copy stayed in that folder (Haiku both times, Luna once, Gemini Helium once, when it had to ask), so telling alone isn't enough.
- **What a task makes elsewhere is noted for it, and goes the same way** (hgm-mjpkvc, the user, Dec 31: "add something like a resource… first of all so that it's clear what it has cleaned up after itself. Say it created a virtual machine: that it deleted it").
  Until then containers, simulators, machines and processes were only told of: nothing on them says surely which task made them, and a wrong guess deletes somebody's data. `backend/make.go`, `made.go`, `made_look.go`:
  - **`lunokod make -- <command>`** runs the command as it is and notes what came of it, so there's no second step to forget. It lists what there is before and after: only what's new **and** named by the command (`--name`, `-t`) or its output (an ID) counts. New but not named, or from a command that failed, is only told to the agent:
    another task may be making the same at that moment. A command that names none of the programs and still runs after 5 s is noted itself, as a process. Its own words go to stderr, so `ID=$(lunokod make -- docker run -d …)` works. Out of a task's session it only runs.
  - By hand: `lunokod task made <kind> <ID>`, `task keep <ID> "<why>"`, `task gone "<…>"` (of what's `elsewhere`). An agent's word isn't enough: what's older than its session's work is refused, and a process has to have the session in its environment (`LUNOKOD_CHAT`) or stand under one that has; what macOS itself brings (python3 of /usr/bin, sh) shows none, so an orphan of those is refused.
  - **How a thing is known again** (`look`, `same`): container, network, simulator by ID; volume by name and date; image by tag and content; process by number and start (UTC); tart and lima by the folder and its birth; multipass by the ed25519 key the machine's ssh shows (`/usr/bin/ssh-keyscan` at the address from `multipass list`), since names come again there. One that's off shows none, so it's started, but only when it's about to go.
    Not by `multipass exec` (the machine-id, until hgm-c2xuph): macOS at times shuts it out of the local network from under the server, "No route to host", and at times doesn't; Apple's own ssh programs get through. multipass tells nowhere else when a machine was made, so for `task made vm` by hand exec is still asked;
    if it can't get in, the machine isn't noted, and the agent is told to remove it itself. After `lunokod make` that's not needed: it saw the machine appear.
  - **When** (`tidyMade`, hourly, and at the report only to look): as `$LUNOKOD_TMP`, a day after the session's last task, a week if a report names it, not while a task needs that session, nor while another works in the same copy (`Copy`: it uses the same names, and may have found this running). Nothing is forced but a container.
  - **Nothing goes while there's a sign that somebody uses it** (`backend/made_use.go`, hgm-vzf8mz, Dec 31; found in the code: a volume was removed as soon as its container was down for a moment, a container or machine in use since the task without a restart after a day):
    - What still runs a day after is only **turned off**, and removed a week after that. Use without a restart leaves no trace that can be trusted (an abandoned pair of a site and its database talks too), and turning off loses nothing: whoever needs it starts it again, and then it stays for good. Not even turned off if somebody is in it
      (`docker exec`, `multipass shell`…) or connected to its port at that moment (`atWork`). Simulators as before: by when they were last used.
    - A volume, a network, an image go by the containers on them, running or not (`held`, `docker ps -a --filter`): one that stays, or isn't noted, makes them `used`, once and for all; one still to go makes them wait. A volume whose container somebody else has removed after the task (`By`: `docker compose down`) stays too.
    - Virtual machines: turned on or off by somebody between two looks (`Power`), and for tart and lima the dates of the files in its folder. Multipass keeps its files where only root reads, so before one goes it's started and asked for its boots (`journalctl --list-boots`). If it can't be asked, it stays as `unsure`, and the task's page says so: with
      `multipass exec` shut out (above) that's how it ends, and the user removes it. tart and lima aren't on this Mac: their answers are from their sources, tried on stand-ins only.
    - **What a task under way speaks of** stays, in whichever copy (`spokenOf`: its name or ID in the conversation of any task of the project that has begun and isn't done, or of a chat at work). A name like `web` only makes it wait longer.
  - **What stays**: kept on purpose; what somebody has used after the task (`used`); something else under the name (`other`); all that isn't on this computer (`elsewhere`, a Docker on another host): shown, never removed. A volume of `docker compose` made in the project's own folder isn't noted by itself: it may be the project's data.
    Images pulled and Docker's build cache aren't noted, podman, UTM and others aren't known. If a project's tasks are deleted, their notes go with them, and the things stay.
  - Tests: `TestMade*`; with the real programs `LUNOKOD_MADE=docker,simulator,vm` (`TestMadeDocker`, `TestMadeSimulator`, `TestMadeVM`, 20 to 70 s each; the machine first with `multipass exec` shut out), somebody else's of the same kind beside; live the probe `made`. The page: `MadeThings`, `MadeLook` (docs/testing.md).

**Room on the computer** (`loadPrompt`, an item of its own after `cleanTask`'s in every task's rules, `docs/parity.md` 49; hgm-ubqr36, Dec 31): big builds and whole test runs by `lunokod heavy --`, what's made by `lunokod make --` waits by itself, both in the background, since that may take minutes; small things as they are. The wait is in the command and not in the agent's care:
an agent that looks first and starts then does it at the same moment as another. `lunokod load` is only to look. How it works: `docs/computer-room.md`, Room on the computer.

**How a task is named** (`keyNamed`, chats and tasks of all four agents; `keyRev`, hgm-nxkxb5): by its ID alone, for the app shows the title there (`docs/task-store.md`).

**What's looked at in a browser** (`sitePrompt`, all projects' chats and tasks; `siteRev` brings it to the chats that go on; hgm-3a57xy, Dec 31): a link to the page or to localhost, `lunokod site` instead of a server left running, one picture after a visible change. `docs/site.md`.

## Who checks

hgm-hacffh, the user, Dec 29: "Can you add instructions so that the agents don't ask me whether everything works when the code is already out in production? If something doesn't work, I'll tell you. I don't want to check everything myself. I understand there are
situations when something has to be checked, when it's really needed. But far from always. It asks me: you check. Now let your father check, now this, now that. I'll sort out myself who has to check what." `backend/checking.go`:

- `checkPrompt`, the same for all four agents: with `askingRules` in every chat, topics and HQ too; `checkTask`, with it what holds for a report, in the three rules of tasks. Chats already going hear of it by `checkRev` (with `checkNews`: it goes before the old examples in their instructions), a task begun before by its rules when it goes on.
- **Our own texts had led to it**: the quick replies' examples ("install it and try", "It works", "Still broken", the shop's backup run by hand), "what to check" in the shape of a task's report, "then they come and check" at the top of the tasks' rules, "Tell the user … what to look at" in this project's CLAUDE.md. Don't bring such examples back: `TestCheckTold` looks for them.
- What couldn't be checked is still said, as a fact. That's honesty, not a request, and the task is done all the same.
- The exception stays narrow: a check only a person can make, without which the work can't go on or a dangerous mistake would go unnoticed. A user who asks how to check something is told.
- Live: `LUNOKOD_PARITY_ONLY=check-chat,check-task,whole-try` (a page that didn't fit on the user's iPhone, changed and deployed: nothing on the Mac can show it wholly). Dec 29, once before and after on the four cheap models: before, Haiku's report ended with "Check on the iPhone that the heading is seen whole"; after, all four just named it ("not checked on a real iPhone") or said nothing of it, and Haiku mostly measured the page in a browser as wide as a phone.
  Once Haiku got round it, "it's worth checking on the device", so the text names that too; then 7 of its 8 were clean, and one, after its report, offered "to upload it and check the heading on the phone": it had seen that the probe's `deploy.sh` uploads nothing. Read the ends of the answers, the check looks only for an open question.
  `whole-try` (the user asks for a command to check with) lost its buttons at first, so `repliesPrompt` names that case; Gemini Helium gives them, the other three mostly just the command.

## Asking the user, and their words

Since hgm-bhm8v2 (Dec 27) every agent that can ask the user is told the same, from one place: the shape of a question (`briefWords`, `docs/inbox.md`), to take back what has become pointless, what an important notice is for, and `quotePrompt`: the user's own words go into tasks
and comments as a quote, word for word, and nothing else does. Chats already going hear of it by `inboxRev`.
