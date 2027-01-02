# Tokens and limits: what's counted, the forecast, the screen

## Token usage (hgm-5zkgq2, Dec 30)

`usage.go` and `usage_agents.go`. Collection starts at the first start of this server. Before then a chat's context, its old costs and its current limits can't tell how many tokens were spent. Interrupted calls can be missing.
Only Lunokod's own observations, including HQ, topics and work outside tasks. The date is when the counter arrived. It is shown in "Agents and usage" (below, API 14). Task keys joined with + are a shared session or batched events, counted once.
Task events are classified from Telling before newsTurn hides SILENT. A user steering the same call can't be separated. A service subtotal includes the project chat's automatic calls, inter-chat messages, checks, compaction, names, descriptions and OpenCode's gate.
Embedded instructions and the agent's own housekeeping have no separate counter.

Observed Dec 30 on scratch projects with TestParity/answer, except Codex (the installed app-server's generated v2 types and actual token_count counters of this session, the sandbox stopped the live Luna probe).

- Claude Code Haiku 5.5. The result's model_usage_since_last_result includes other models and subagents. An empty map adds nothing, even if usage has tokens (testdata/background.jsonl). Input plus cache reads and writes, output includes thinking.
  Also the two cache lifetimes, search requests and the API price estimate. Session totals would count the past again. Older versions without that map get only the result usage.
- Codex. thread/tokenUsage/updated has last and total. Last includes cached tokens in input and reasoning in output. The thread total is a high-water mark across restarts. A child thread has its own counters, the model may be unknown. No per-call dollars.
  A read of rateLimitsByLimitId can give extra buckets. Keep each separately, ignoring the duplicate default.
- OpenCode Go DeepSeek V4.1 Flash. Each session.step.ended once by session and assistant message, including child sessions. Model from the start of the step. The four parts are separate. One step had 253 input, 16384 cache read, 193 output and 205 reasoning.
  Go's cost of 0 says nothing about money. The dollars and the pool "OpenRouter" are from before Dec 31, when models were paid for there too. The Go gate returns text alone, recorded without token counts.
- Antigravity Gemini Helium. The usage_update's used is context. _meta.antigravity.turnUsage grows within a turn, then the last prompt's result repeats it as usage. Persist positive increments. One result gave 23142 input, 17887 read, 947 output (including 510 thought), 41976 total.
  Gemini models and the others share limits within their own groups. No dollar charge.
- Provider windows are independent account readings, including activity elsewhere. Never add percentages together or allocate them by token share. A dash means no data. An incomplete token sum is a lower bound.
- Claude's one-shot calls (`claude -p`: names, titles, descriptions, the gate) have `modelUsage` for the whole of their session, which is that one call: taken by model with the price (`haikuResult`). Till hgm-m2qncr they stood as a model "haiku" with no price.
- Codex's automatic review of permissions runs in threads of its own (`thread_source: guardian_review`, model `codex-auto-review`), of which the app-server says nothing.
  Two seconds after a turn `codexReviews` reads their counts from Codex's rollout files, for the purpose `gate` and the turn's task. Till hgm-m2qncr they were missing.

**Checked against the agents' own files** (hgm-m2qncr, Dec 30, the journal's first 19 hours): Codex's rollouts (`token_count`), Antigravity's `brain/<session>/.system_generated/logs/transcript_full.jsonl` (`input_tokens` + `cache_read_tokens` + `output_tokens`)
and the one Claude transcript that was still there gave the journal's sums to the token, each thread and chat. Only the Codex reviews were missing: 403 K beside 6.4 M. No doubles. Not checked: OpenCode, four calls; Claude's tasks, whose transcripts are gone.
A Claude killed in the middle of a turn still leaves nothing: its counts come with the result.

## The forecast (hgm-m2qncr, Dec 30)

The user: say when a limit runs out at this pace, if that's before it resets; by subscription, not by model. `backend/forecast.go`, `TestForecast*`, on the server so that every app says the same.

- From the provider's percent alone: it has the use outside Lunokod in it, tokens don't. The average since the window began (its reset less its length): on Dec 30 at 19:12 Claude's week was at 62%, so it ends 8 hours before the reset.
- A point either way (what the percent is rounded to) must not change the answer, else it's `tight`, not `short` or `lasts`.
- The last day's pace is looked at too, for windows of a week and longer, two days in: it can warn though the average says enough (`lately`), or soften (`slower`). A whole day, since nights are quiet.
- No forecast: under a tenth of the window passed (half an hour of the 5 hours, 17 hours of the week), or measured over an hour ago for the 5 hours, 12 for the week, a day for the month.
- One window is known by its reset, give or take two minutes (Codex's wavers by 1 to 3 s). `sawQuota` drops the readings of the window before; a fall of ten points with the same reset is the provider giving some back, and the pace is counted from there.
  Codex's and Antigravity's 5 hours slide while nothing is spent.
- **Claude's Ultra has no 5 hours** (hgm-gx3krt, Jan 1; Max 20x till then, support.claude.com/en/articles/17728952): `get_usage` says `"five_hour": null`, the events have only the week. An account not verified yet has them for a while, so they may come and go.
  The ended window stayed as `over`, and the chat's ring was empty beside a known week. Now `limits` drops a window that has reset once its subscription was measured since without it, for all apps; told again, it's back by itself.
  The ring in a chat's head has the week then, with "wk" under the percent, as over the list. Tasks go by the latest answer alone (`claudeWindows`): the week's 98%, the pace and the ceiling hold without the 5 hours.
  The plan's name: only Claude Code's `initialize` says "Claude Ultra", `auth status` and `get_usage` still "max" (`askClaudePlan`). Fable's own week is only in the list `limits` (`weekly_scoped`, `scope_key`); read as `seven_day_fable`, it holds only tasks on Fable.
- With a pace or a ceiling set for tasks the words are others: `docs/pace.md`.
- In memory only the readings of the windows that are on, equal ones folded; the journal keeps all.

## The screen

`UsageView.swift`, its agents in `Agents.swift` (`AgentsOverview`). The user on the one before (filters, six tabs, rows that jumped to another tab, the limits at the bottom): "overcomplicated". On Dec 31, with the agents' screen and this one side by side, both with
the same subscriptions' limits: "I don't see at all why these are two different screens" (hgm-avj5ds). Now it's the only one, "Agents and usage", and every way leads here:
the "Usage" card with the rings over the list, the settings (one row), the Usage tab of DoneHistory, "All agents" on the card of a chat whose agent can't work
(its main button still signs in at once). Two questions in this order:

1. Do the agents work and will their limits last: a sentence over all, then a line for each **agent**, not for each subscription (Antigravity's two groups are in its one).
   It has the plan, a mint dot for "connected", the bar and the words of the one window that decides (`UsageForecast.Pool.main`: the most trouble, else the longest being spent), and the other windows in one small line,
   "5 hours 7%, resets 03:50". Signed out or closed comes first, with its button; then by the limits' trouble; without a plan last, that may be on purpose. Pink: used up or ends too early; yellow: may.
   Under the lines "Add an agent" (`AddAgentSheet`) and "Check again". No agent there at all: `AgentsList`, all four with Install, and no usage if there was none.
2. What it goes on: projects, tasks or models, the largest five, "Show all". What belongs to none (`@none`) is always the last line, under a rule and gray, however large, never among the five.
   For tasks it's "Chats, not tasks" / «Чаты, не задачи»: 95% of it was the user's talk in chats (Dec 31), the rest compaction, checks, topics. "Outside tasks" the user read as "external tasks".

All the rest is a tap deeper, in `UsageDetail`: an agent with its state, all its windows with their bars and resets (a switch where it has two subscriptions: Gemini and Claude / GPT; Go and what was paid through OpenRouter until Dec 31) and the models that spent the most, a project, a task, a model;
"More details" has the subscriptions, the purposes, the chats, the cache, prices and since when it's counted. Rows there lead nowhere further, on purpose. A subscription's models are Lunokod's tokens, never shown as shares of the limit.
All token counts are short, the first line too ("≥ 1.6B"): nobody reads ten digits (the user, Dec 31).
Opened, the screen has the agents asked for their limits anew (`refreshAgents`).

**The same limits elsewhere** (hgm-8dn3nn, Dec 31). The user saw a yellow week here and a mint one with only its reset in the chat's panel: "add the same colors and captions".
One place in the app now: `AppStore.windows(<pool>)` gives the windows, `UsageForecast` the color and words, `LimitBar` draws them for the chat's panel and an agent's page (`LimitBars`); the agents' lines take their color and words from the same.
The forecast comes with the list (`forecast`, `journal.views`), so a panel has it at once; `recordLimits` tells the apps when it changed. Where the words don't name the reset it has a line of its own under them, and the 5 hours say how long till then.
The rings (a chat's button, the panel over the list) take the bar's color when there is a forecast; without one they warn as before, yellow from 50% of the 5 hours, pink from 80%. A server before it, or no reading yet: `untold`, only what's used and when it resets.

## For the agents: `lunokod limits`

t-r34v66, Jan 2, 2027. The user: the chats that lead projects are to see "how much is left of the limits, the five hours, the week and so on". `backend/limits_say.go`, `TestLimits*`; live the probe `limits`.

- The same readings and forecast as on the screen (`journal.views`, rounded as the app does), in words. Beside them what an agent can't see on a screen: how old the reading is, at what percent tasks stop (95, 98 or the user's ceiling, `tasksStop`, as `lowOf` has it) and whether they stand now.
- It asks the agents first, as the screen does when opened, unless they were asked in the last 2 minutes; after 25 s it goes by the last reading.
- A limit the account doesn't have is said to be missing, never 0%. An agent that isn't installed is left out, unless asked for by name; signed out, paid by use or with no data says so.
- `limitsPrompt`, one item in the instructions of every project's chat and the general one; chats already going hear of it by `limitsRev`. Topics and tasks aren't told, but the command works there, and in a terminal.
- Little left is no reason for the agent to hold work back: tasks wait for the reset by themselves. The text says so.

## What a task's session carries along

(`backend/room_context.go`; hgm-4x59s7, Dec 31.) Each request reads the whole conversation again, so what lies in it is paid for hundreds of times.
The figures are counted from a week's records.

- **Claude Code compacts a task's conversation from 250 thousand tokens** (`taskCompactAt`), in the middle of the work, by itself; before, at some 369. A week: from 250 saves 7.4% of all of Claude's tokens with 189 compacts, from 200 it's 8.0% with 380.
  It's the setting `autoCompactWindow` in `--settings`, 283,000: Claude Code 2.1.354 compacts 33 thousand before the window's end (measured with 100,000: at 67; `/context` shows the same as "Autocompact buffer"). It holds with `--resume` too.
  The flag `--autocompact` does the same, but a Claude that doesn't know a flag stops; a key it doesn't know it passes over (tried with 2.1.339 and made-up keys).
- **After such a compact the task and its rules come again, whole**: no message of ours comes in the middle of a turn, so Claude Code's hook `SessionStart` (matcher `compact`) calls `lunokod guard --rules 1` … `5`, and the server gives `taskReminder` in parts.
  In parts because of a hook's words Claude Code takes 10,000 characters at most, and shows only the first 2 KB of more. They come in any order, so each says which it is. OpenCode and Antigravity have `ocRemind`, `agRemind`; Codex keeps the user's messages through a compact.
- **No skills and connectors of the claude.ai account in tasks** (`syncClaudeAiSkills`, `disableClaudeAiConnectors`): in 938 sessions of a week not one was used. An empty request on Haiku: 24.6 thousand tokens with them,
  20.8 without. Playwright, the plugins and Claude Code's own skills stay. Chats and topics keep all: there the user may ask for their mail or a document.
- **The rules of tasks once** (`withRules`, all four agents): `rulesFor`, 3 to 4 thousand tokens, went again with every "Go on with the task", with the user's answer and on coming back. Now the session's meta has their
  hash and the message they came with (`RulesTold`, `RulesIn`), and a line stands for the very same rules.
  Whole again: after any compact, in a new session, after a switch of the agent (`forgets`), in another copy (its folder is in them), changed by the user, or if the agent did nothing after the message with them (cut off at once, it may not have it).
  Antigravity doesn't say when it compacts by itself: a conversation that has shrunk by a third counts as compacted (`setContext`). The place of work, the turn to merge and a changed text of the task go every time.
- `TestRulesOnce`, `TestNudgeWithoutRules`, `TestReminder*`, `TestRoomSettings`; live `TestCompactLive` with `rules-claude,rules-codex,rules-open,rules-google,rules-compact`. `LUNOKOD_TASK_COMPACT_AT` for a scratch server; under 67 thousand Claude Code doesn't go.
