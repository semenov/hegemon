# Installing an agent and signing in from the app (hgm-65uzfd, Dec 25)

The user: "we have to handle a user who has no agents at all, or who isn't signed in". Agreed: agents matter only on the computer with the server; the app has buttons to install and to sign in, from the phone too; without a ready agent the
app isn't locked, but the chat says so in place of the message field. **The server's part is done; the app's waits for the user's choice of the drafts** (`tools/agent-setup-drafts`, `draft.sh`).

## The server (`backend/agent_setup.go`)

- `POST /api/agents/<id>/install`, `POST /api/agents/<id>/signin` (`{"here": true}` when the app is on that very Mac: its browser may be opened), `DELETE /api/agents/<id>/setup` (stop, or take the message away),
  `GET /api/agents/setup`: `setups` (`state`: working, open = the person's turn, done, failed; `url`, `code`, `until`, `browser`, `error`, `detail`) and `signin`, for each agent `app` (from any device) or `here`. Ids: claude, codex, opencode, antigravity.
- The app asks for it while the screen is open: the link and the code aren't in the list's push, the log or a file, and are forgotten once it's over. Only what's over is told for 10 minutes.
- **Installing** is the agent's own script, downloaded whole first (`curl | bash` calls a broken download a success), without a terminal, so nothing is asked. All four tried for real into an empty `HOME`: 5-18 s each. Codex's, OpenCode's and
  Antigravity's scripts add their folder to `~/.zprofile` or `~/.zshrc` themselves.
- **Signing in**: the agent's own program does it, no token is read. Codex: `codex login --device-auth`, a link and a code to type there. OpenCode: its server's `/api/integration/opencode/connect/oauth`, the same; for a second after its start it
  answers 500 (asked again). On this Mac: `codex login`, `claude auth login`, `agy login` open the browser and hear from it themselves.
- After a sign-in through the app the tasks that stopped for want of it go on (`goOnSignedIn`). After one in a terminal they don't: the person starts them.
- Claude's lost login in a task: before, tried again four times, five minutes apart, each task after the other, then failed with Claude's own words. Now said at once, as with the others, and its other tasks wait (`canRun`).
- The server's own restart waits for a setup, as for other work.

## Why Claude and Antigravity don't sign in from a phone

Their page gives a code that has to be put into the program, so it would go through Hegemon. code.claude.com/docs/en/legal-and-compliance (read Dec 25): developers may not "offer Claude.ai login into their own applications" nor "collect, store, or
intermediate Claude.ai credentials or session tokens"; a person signing in to the unmodified program with their own subscription is fine. It doesn't name such a code, so it's a guess on the safe side. Antigravity's terms (clause 6) forbid its
credentials in other programs, and don't name the code either. Starting the program so that it opens its own browser carries nothing. Whether to carry the code after all is the user's to say; then it's a line written to the program's input
(both take it without a terminal; a wrong code ends the program, and a new link is needed).
OpenAI's app-server page says that signing in through the app-server isn't meant for commercial or hosted services: hence the command, not `account/login/start`.

## What happens without an agent (from the code, Dec 25; not looked at in the app)

- None installed: a first message is refused with "… isn't installed …, look at Agents in the settings". Installed but signed out: the chat starts, and the error is under the message, with a command for the terminal.
- One ready, the chosen one not: the chat starts on the ready one and says so (`start_model.go`), never on Antigravity unless it's alone.

## Trying it

`go test -run 'TestSetup|TestClaudeSignedOut' .` has stand-ins. `TestSetupLive` (its command is above it) runs the real installers in an empty `HOME`, and begins Codex's and OpenCode's sign-in. Before anything that may sign in: `sandbox-exec` with
`/usr/bin/open` and `lsopen` denied, or a browser opens in the user's face. **Not tried: any sign-in to its end**, that takes the user; the browser opened by the server that launchd runs; Linux (it builds).
