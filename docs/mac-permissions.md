# macOS's questions: "hegemon would like to access…"

The user (Dec 24): the Mac kept asking whether hegemon may open Photos, Documents and so on, again after
each time they allowed it, and the search that caused it hung meanwhile.

- **Why hegemon.** What Claude runs is a child of `hegemon serve`, so macOS holds hegemon responsible
  (tccd's log: responsible `~/.local/bin/hegemon`, accessing `claude`, which is also `find` and `grep` in Claude's shell).
- **Why again.** Go signs ad hoc, there a program is its hash, and every `make install` made a new one:
  "Failed to match existing code requirement for subject …/hegemon" in the log. Now `tools/sign.sh`
  (from `make install`) signs with the keychain's "Apple Development" certificate as
  `ai.semenov.hegemon.server` (the app is `ai.semenov.hegemon`). The requirement names the team, not the
  certificate, so it outlives the yearly renewal (this one ends Mar 10, 2027). Two different builds
  meet the same requirement (checked). It signs from a task's session with no keychain password.
  Without a certificate, or if the keychain is locked, it warns and leaves the ad hoc signature:
  the questions come back until the next signed install.
- **What asked**, Dec 23-24: two `find ~ -maxdepth 5` (home-voice 23:14, roboops 03:10), each Desktop,
  Documents and the media library (Music) at once. A plain `ls ~/Desktop` asks and hangs too. Listing `~` itself doesn't.
- **What agents are told**: `foldersPrompt` (`backend/platform_darwin.go`; `foldersWords` puts in the folder the projects are in), in the system prompt of every Claude (chats, tasks,
  Planning); sessions already going get it once with the next message (`promptRev` 7). A guarded folder is
  fine when the user asked for something in it.
- **What stops them**: words weren't trusted to be enough. Claude Code calls `hegemon guard` before Bash, Grep and
  Glob (a PreToolUse hook in `--settings`, beside the user's own hooks): a command that walks all of `~`
  or something above it (`find`, `fd`, `rg`, `grep -r`, `du`, `tree`, `ls -R`) is refused with the reason, and Claude picks
  folders by name. It goes by the shell's words (`shellCommands`), so quoted text, here-documents and `ssh host 'find /'`
  pass; what it can't read passes too (a script's or Python's own walk, for one). `TestHomeSearch` has the cases.
  OpenCode chats are told the same in their instructions (docs/engines.md), and have this check in `ocPermission`, before the gate.
- Not done: a sandbox closing those folders to all sessions. Nested sandboxes don't work, so
  `xcodebuild`, `swift build` and browsers could fail, and a file from Downloads couldn't be read when asked for.
- To see the questions (reading the log asks nothing):
  `/usr/bin/log show --last 6h --info --style compact --predicate 'process == "tccd" AND eventMessage CONTAINS "hegemon"' | grep -E "PROMPTING|Failed to match"`.
  Never touch the TCC database or allow things for the user, and don't suggest Full Disk Access as the only way: every agent would get everything.
- Codex chats have the same hook, given to `codex app-server` on its command line (`docs/engines.md`, Codex).
- Antigravity has the same check since hgm-srqprw (Dec 24), through its own hooks: `docs/engines.md`, "The hook against searches of `~`". Its sandbox closes `~`, `/Volumes`, `~/Dev`
  and Documents for reading by itself (`ls ~`: "Operation not permitted"; the opposite stood here before: `find ~ -prune` had got through, which only looks at the folder's own entry).
  What did get through was a command outside the sandbox: once its review allows it, it never comes to us.
