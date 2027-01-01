# Similar apps (looked up on Dec 24 and 31, 2026, and on Jan 1, 2027)

The user asked whether there's anything like Lunokod, and to keep the list to look at later. Their first impression: the same niche, but all of them
are different, no real counterpart. From the projects' own descriptions, lists of changes and their users' requests; none was installed or tried.
The second look is the task hgm-ac6vac (`hegemon task show hgm-ac6vac` has it whole): the lists of changes were read in part, by words about the phone. Stars are of Dec 31.

| App | What's like ours | What's different |
|---|---|---|
| [Orca](https://github.com/stablyai/orca) (MIT, 226,000 stars, 1.4.328) | One agent splits a big task between others and brings the results back; iPhone and Android apps with the chat (made anew), files and git; messages put off go by themselves once the limit is renewed; a remote server, SSH; dictation on the desktop | A desktop workspace first: many agents, terminals; remarks on lines of a change; pointing at a place on a page |
| [T3 Code](https://github.com/pingdotgg/t3code) (MIT, 119,000 stars) | Claude Code, Codex and others from a computer or a phone | Remarks on lines of a change; pointing at a place on a page |
| [Paseo](https://github.com/getpaseo/paseo) (29,000 stars) | Several agents from the desktop and the phone; a relay one can run oneself | A workspace for running agents side by side |
| [Happy](https://github.com/slopus/happy) (MIT, 25,000 stars) | Claude, Codex, Grok, Gemini through Antigravity, OpenCode; native iPhone and Android apps, encrypted end to end through a relay; delegating to subagents | About the sessions themselves, its description has no queue of tasks; sessions shared by several people; a voice call through ElevenLabs, 20 minutes in 30 days free |
| [Happier](https://github.com/happier-dev/happier) (MIT, 3,000 stars) | Grew out of Happy: more agents, web, desktop and phone, encrypted end to end; a message in the queue can be changed until it's read | As Happy |
| [Orchestrator.inc](https://github.com/OrchestratorInc/agent-orchestrator) (Apache-2.0, 16,000 stars) | A project's main agent plans the work and starts a worker for each piece in its own worktree; the agent or model can be switched mid-session; iPhone and Android apps tied by a QR code, notifications, reminders; a Linux server of one's own (experimental) | A desktop workspace first; built around pull requests (it watches them), CI and reviews; agents in their cloud too |
| [CloudCLI](https://github.com/siteboon/claudecodeui) (once Claude Code UI; AGPL-3.0, 15,000 stars) | Claude Code, Codex, OpenCode, Cursor on the phone and in a browser; a reply to a selected place | A web page over the computer's sessions |
| [OpenChamber](https://github.com/openchamber/openchamber) (MIT, 14,000 stars) | One agent or dozens on one's own machines, gone on with from any device | A workspace for agents; [its page](https://openchamber.dev/blog/claude-code-from-phone/) compares ways to use Claude Code from a phone |
| [Zoes](https://github.com/usezoes/zoes) (was `mingo023/anywhere`; source-available, 553 stars) | A board that starts agents, so many at once; handing work from a chat to another agent; other computers over SSH; tasks by a schedule; the phone tells when an agent needs an answer; Android now too | A board; on Dec 24 the iPhone app was a TestFlight beta, through Tailscale; no commercial distribution |
| [Claude Code Remote Control](https://code.claude.com/docs/en/mobile) | A session on one's own computer steered from the Claude app | Claude only; the computer has to be on and the program running |
| Codex in the ChatGPT app | Codex steered from the phone; answers read aloud since December; pointing at a place on a page | Codex only |

Between them Paseo, T3 Code and OpenChamber have remarks on lines of a change, a voice mode, schedules and widgets; which has which wasn't written down one by one.
Seen in passing, not looked into: MultiCC, [codex-orchestrator](https://github.com/christianreiss/codex-orchestrator), [a list of orchestrators](https://github.com/andyrewlee/awesome-agent-orchestrators).

## What changed by Jan 1, 2027 (hgm-xvtfwu)

From the makers' docs, changelogs and stores; none was installed. The table above is of Dec 31. The analysis for the user, with reviews, is
`docs/private/` in the project's own folder: it isn't in git (this repository is public), and a copy of the project doesn't have it.

- **[Claude Projects](https://code.claude.com/docs/en/claude-projects)** (public beta): one chat starts a thread per piece of work, "Waiting on you", from the phone too, on one's own computer through Remote Control. Worktrees only if asked for; no merge by itself without a pull request.
- **Cursor is now Grok Build** (Nov 30): the same app, mostly for agents in a cloud; its own computer too, and its docs differ on how.
- **[Google Antigravity](https://antigravity.google/docs/mobile/overview/)** for iPhone and Android (Dec 21), free plan too, one's own computer over WebRTC; not in the EEA, UK, Switzerland. On Android a question is answered from the notification. Jules is closed.
- **[OpenCode](https://opencode.ai/mobile)** has an official app (Nov 28): straight to one's own server, voice calls.
- **Conductor** was bought by Meta; its iPhone app steers the Mac, and "Conductors" are chats that run other agents. **Omnara** has left the stores. **Zoes** is in the App Store.
- **T3 Code**: v0.1.11 sent hashed Claude and OpenAI account ids, [mended on Nov 24](https://github.com/pingdotgg/t3code/pull/42299); statistics are still on by default.
- **Nearer to us than they were**: [Lody](https://github.com/LodyAI/Lody) (merges by itself, through a pull request), [Ovis](https://github.com/ovis-sh/ovis) (a chat, an encrypted relay, goes on after a limit), Paradev (was Superset).

So these are no longer ours alone: the chat that hands out work, going on after a limit, the lock screen (Codex, T3 Code, Grok Build, GitHub, Moshi), dictation on the device (Orca, T3 Code, Moshi, Herdr),
an encrypted relay (Paseo, Happy, Happier, Ovis). Not found described anywhere else: work that gets into main by itself without a pull request. Answering on an iPhone from the notification: only Moshi, allow or deny.

## What their users complain of

- Most often the connection, lost messages and tying the phone. So with us these come before any new feature.
- Remote Control: lost connections (many of these from spring, some perhaps mended since), permission requests that aren't seen on the phone (36 votes), hanging without a word.
- Happy (rated 4.9): an old long chat takes minutes to open, updates break the navigation. Codex in ChatGPT: tying the phone, chats that vanished.
- Asked for: a live talk by voice (53 votes at Orca, 36 at Claude Code), a reply that quotes a selected place (19 at Orca).

## Taken into tasks (Dec 31), all done

- hgm-wcv4bj: a chat goes on by itself after the limit is renewed, as tasks do (Orca).
- hgm-erupkf: a reply to a selected place, and to lines of code in what a task changed (Orca, CloudCLI, T3 Code).
- hgm-x3bx4b: taking a message back from the queue (Happier).
- hgm-ab7a45: pointing at a place on an open site (Orca, T3 Code, ChatGPT).

## Not taken, and why

- **A talk by voice, hands-free**: the user turned it down on Dec 31 ("Нет, хватит чтения вслух": no, reading aloud is enough), though it's what others' users ask for most. Answers read aloud stay (`docs/dictation.md`).
- **A terminal, editing files, commits and merges by hand**: with us a task does that.
- **Themes, agents of one's own making, extensions**: settings for taste.
- **Boards, labels, statuses**: tasks file themselves and go by themselves.
- **Agents in a cloud, sessions for a team**: paid, or not for one person.
- **Going over to another agent by itself at a limit**: decided before, it's offered with a button and never done silently.
- **A lock with Face ID**: iOS has it for any app.
- **Mermaid diagrams in answers**: others have them; not one was found in the saved chats.

## Where Lunokod stands

Where Lunokod seems to stand apart (Claude's opinion, not checked feature by feature): made for the phone and for talking first; tasks file themselves from the chat and
finished work is merged by itself, without a board or pull requests; a task asks in plain words and is answered with one button; Russian dictation on one's own Mac, for free.
So on a site don't write "the only" or "the first": a chat that hands out work to agents is there in Orca and Orchestrator.
