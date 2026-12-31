# Installing an agent and signing in from the app (hgm-65uzfd, Dec 25)

The user: "we have to handle a user who has no agents at all, or who isn't signed in". Agreed: agents matter only on the computer with the server; the app has buttons to install and to sign in, from the phone too; without a ready agent the
app isn't locked, but the chat says so in place of the message field. The user approved the drafts (`tools/agent-setup-drafts`) on Dec 25: at the first launch
"Which subscription do you have?", not the agents' names; in the settings the list by agents with buttons; in the chat a card in place of the field; Claude and Antigravity signed in only on the computer itself.

## The app (`Views/AgentSetup.swift`)

- Shown with a server of API 5 (`setsUpAgents`); with an older one the commands for the terminal, as before. `AppVersion.server` stays 3: nobody is told to update the computer for this.
- `ConnectAgent` is the one sheet for all: it installs if the agent isn't there, goes on to the sign-in by itself (the press on the button was the consent), and ends with "connected". Swiped away it goes on on the computer; Cancel stops it.
  It asks `GET /api/agents/setup` every 1.5 s while open; that answers with the agents too. From a phone, for Claude and Antigravity: the command for the computer's terminal first, as most have no app there, then "If the Lunokod app is there"; every 16 s it has the agents asked, so it notices a sign-in made there.
- The sheet hangs on the screen (`connects`), never on the card with the button: the card goes once the agent is ready and would take the sheet along.
- `PickSubscription`: the first launch while no agent is ready, then the list by agents ("Agents and usage"); the same from the chat's card when there's none.
- `NoAgentCard`: in place of the field when the chat's agent is absent, signed out, without a subscription or closed, and the computer has said so (`cannotWork`); never while an answer goes. Under it the other agents that can take over (`ContinueOn`), and "All agents", the screen "Agents and usage".
  In a chat not begun it's seen only when no agent is ready or a missing one is picked: else the chat starts on a ready one.
- After the sign-in, here or in a terminal, the open chat calls `POST /api/chats/<id>/goon`: the server sends the last message again, or "Go on." if the answer had begun (`goOnAfterSignIn`; the chat says "After signing in"). Twice does no harm.
- The lost login is said shortly, "Claude is signed out", in the chat and on the task, whose page has "Sign in". `Engine(signedOut:)` knows it by the server's words (`claudeSignedOut` and the like): change them together.

## The server (`backend/agent_setup.go`)

- `POST /api/agents/<id>/install`, `POST /api/agents/<id>/signin` (`{"here": true}` when the app is on that very Mac: its browser may be opened), `DELETE /api/agents/<id>/setup` (stop, or take the message away),
  `GET /api/agents/setup`: `setups` (`state`: working, open = the person's turn, done, failed; `url`, `code`, `until`, `browser`, `error`, `detail`) and `signin`, for each agent `app` (from any device) or `here`. Ids: claude, codex, opencode, antigravity.
- The app asks for it while the screen is open: the link and the code aren't in the list's push, the log or a file, and are forgotten once it's over. Only what's over is told for 10 minutes.
- What was at work and is no longer told of (cancelled on another device, the server started anew) says so with "Try again", instead of looking for the link for ever (`AgentSetup.calledOff`). A copied code leaves the clipboard when it expires.
- **Installing** is the agent's own script, downloaded whole first (`curl | bash` calls a broken download a success), without a terminal, so nothing is asked. All four tried for real into an empty `HOME`: 5-18 s each. Codex's, OpenCode's and
  Antigravity's scripts add their folder to `~/.zprofile` or `~/.zshrc` themselves.
- **Signing in**: the agent's own program does it, no token is read. Codex: `codex login --device-auth`, a link and a code to type there. OpenCode: its server's `/api/integration/opencode/connect/oauth`, the same; for a second after its start it
  answers 500 (asked again). On this Mac: `codex login`, `claude auth login`, `agy login` open the browser and hear from it themselves.
- After a sign-in, through the app or in a terminal, the tasks that stopped for want of it go on (`goOnSignedIn`, when a check finds the agent ready that was signed out).
- Claude Code's "Login expired · Please run /login" came as an answer of its own too: taken out of the chat, the error says it.
- Claude's lost login in a task: before, tried again four times, five minutes apart, each task after the other, then failed with Claude's own words. Now said at once, as with the others, and its other tasks wait (`canRun`).
- The server's own restart waits for a setup, as for other work.

## When a sign-in ends (hgm-phyt2x, Dec 31)

`backend/agent_login.go`. Only Claude tells the day: `loginExpiresAt` in `claude auth status` (since 2.1.318), so no key is read and nothing of the login is kept but that time (`signin_ends` of the agent). It's when the login can't be renewed any more;
Claude Code itself says it may end up to 3 days earlier. Codex (`account/read`, `codex login status`), OpenCode and Antigravity say nothing of a day, and we don't guess one. `credential_expires_at` of an answer was wrong on Dec 5.

- **Ahead**: 3 days before the earliest day, so 6 before the one named, one notification (between 9 and 22 o'clock, unless it's less than 12 hours to the earliest) and a line in the inbox (`signin`, "To do by hand") that stays until there's a new sign-in. What was told is in `agent_logins.json`. The line's button signs in anew
  though the agent works (`ConnectAgent(anew:)`): on the Mac itself; a phone shows the command. The agents' screen says the day too. A line of the inbox needs a chat: the general one, else always the same.
- **Ended**: the tasks stop with "signed out", as before, but it isn't counted as their failure (two of Claude's in a row stopped the whole list, and a sign-in didn't start it again), the chats aren't told, and there's one line and one notification for all, with how many wait.
- **After it**: while something waits, the agent is asked every 3 minutes (Antigravity every half hour), so a sign-in in a terminal is seen; then the tasks go on, and so do the chats whose last answer broke off for it within a day, also with no app open. After a start of the server too.
- Claude's words since 2.1.318, "Failed to authenticate: this login reached its time limit…", weren't known (`claudeLoginRe`): each task would have been tried four times and failed.
- In its last days an ended login may still give the limits: then only another `loginExpiresAt` counts as a new one (`claudeOutAt`).
- `TestLoginWarned`, `TestTasksWaitForSignIn`, `TestClaudeLoginEnds`. Not seen for real: a login that ends, how long a new one lasts.

## Why Claude and Antigravity don't sign in from a phone

Their page gives a code that has to be put into the program, so it would go through Lunokod. code.claude.com/docs/en/legal-and-compliance (read Dec 25): developers may not "offer Claude.ai login into their own applications" nor "collect, store, or
intermediate Claude.ai credentials or session tokens"; a person signing in to the unmodified program with their own subscription is fine. It doesn't name such a code, so it's a guess on the safe side. Antigravity's terms (clause 6) forbid its
credentials in other programs, and don't name the code either. Starting the program so that it opens its own browser carries nothing. Whether to carry the code after all is the user's to say; then it's a line written to the program's input
(both take it without a terminal; a wrong code ends the program, and a new link is needed).
OpenAI's app-server page says that signing in through the app-server isn't meant for commercial or hosted services: hence the command, not `account/login/start`.

## Trying it

`go test -run 'TestSetup|TestClaudeSignedOut' .` has stand-ins. `TestSetupLive` (its command is above it) runs the real installers in an empty `HOME`, and begins Codex's and OpenCode's sign-in. Before anything that may sign in: `sandbox-exec` with
`/usr/bin/open` and `lsopen` denied, or a browser opens in the user's face. **Not tried: any sign-in to its end**, that takes the user; the browser opened by the server that launchd runs; Linux (it builds).
The app: `tools/stage-agents.sh` and the UI test `ConnectAgents` (`docs/testing.md`).

## No calls to pay on an iPhone and an iPad (hgm-r7chjd, Dec 31)

Apple's rules 3.1.1 and 3.1.3: outside the US store an app mustn't call to pay past the App Store. So there it's only said what's missing ("No OpenCode Go subscription", "You've hit your usage limit"), that nothing is lost,
and what can be done: check again, another model or agent. **No prices, no addresses where one pays, no "buy" or "top up"**, in the example and in notifications neither. Signing in, and showing what's left or was spent, is fine. The Mac's app isn't from the store and
has all of it: `Paying.shown` (`Views/OutLinks.swift`).

- The server's texts are the same for all, so the address goes apart, `pay` (`backend/pay.go`), and only the Mac shows it (`PayLink`), under the answer or the task that broke off. `TestNoCallToPay` reads `russian.json` for such words.
- The agents call to pay too: Codex's "Upgrade to Pro (https://chatgpt.com/explore/pro)… to purchase more credits", Claude's "/usage-credits to buy more". `payless` takes such sentences out on the way to the apps and into notifications; on disk the words stay.
- OpenRouter's texts in chats from before Dec 31 keep their old words in English; in Russian they're shown without the call.
