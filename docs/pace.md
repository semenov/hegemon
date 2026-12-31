# How much of a subscription tasks may use: pace and ceiling

hgm-bmtxtk, Dec 31. `backend/pace.go`, `PaceCard.swift`, `TestPace*`. The user: "adapt to the subscription: a mode to do everything at once, or to hold tasks back so that it's spent evenly over the week… maybe they want not 100% to be spent,
but less, because something else uses it too". Of the two settings proposed: "Yes, do both". And: "this has to hold for all tasks this agent does, not for one project, right?" Yes.

Two settings for each agent (`pace` in the settings, `{claude: {even, cap}}`), off by default, on the agent's page under its limits. This is no setting for taste: only the person knows what else they need the subscription for.

- **When to start: at once / evenly.** Evenly: a new task doesn't start while more is used than the time passed allows, and a tenth more. Behind that line nothing waits.
- **Ceiling for tasks**, 10 to 90% in the app (the server takes 5 to 100): there tasks stop as they do before a limit's end (`docs/task-queue.md`, Paused before the limit), those being done too. "Evenly" spreads this share.

## Decided on the way

- **All projects together, by the provider's percent**: chats, other computers and other programs count. Chats are never held: only `taskLimit`, `lowOf` and `canRun` know of it, `limitOf` doesn't.
- **Weeks and months, never the 5 hours**: those come back the same day, and their stop at 95% stays, as does 98% of the week. Where there's a week and a month (OpenCode Go), each has its line and its ceiling, and the stricter one holds:
  Go's month is two of its weeks, so even weeks alone would use it up by the middle. A month alone goes by itself. An agent with neither has no such settings in the app. A model's own week (Opus) holds only what goes on it.
- **Antigravity's Gemini and its others are counted apart**, by one setting: it's one subscription for the person.
- **What's begun is finished** (`Todo.begun`): one that waited for an answer, its merge or a long command goes on in spite of the pace. The ceiling stops these too, that's what it's for.
- **Not at every percent**: evenly stops at 10 points ahead (of the window's time) and lets go at 6, some 7 hours of a week later; at the ceiling two points down are something given back, one is rounding. Kept in `pace.json`, since the server restarts often.
- **Ahead, but by less than 10**: new tasks begin one at a time, every 10 minutes, or all projects' lists would start at once as soon as there's room. The project whose last one began the longest ago goes first (`paceTurn`); one that can't start now (full, busy) doesn't count as waiting.
- **It lets go by itself**: all is worked out from the numbers as they are now, so an early reset, something given back, a better plan or a changed setting is seen with the next reading, every 10 minutes while a task waits.
- **Old numbers hold nobody for good**: the pace ends at the reset at the latest, the ceiling half an hour after it (`spareTrust`). If the agent can't be asked 18 times in a row (3 hours), neither holds till it answers. By tries, not by the clock: a computer that slept for a day has old numbers, and new ones in a minute.
- **"Start now"**, an answer or a message of the user goes past both (`usersWord`, `Job.Own`), to the real end of the limit. An agent's `hegemon task start` doesn't.
  A run by the clock waits like any other task. `hegemon task take` isn't held: done along in a session that goes anyway, it costs less.
- **One notification**, at the ceiling, as for the 98%. None for the pace: that comes and goes several times a week, and the task says it.

## What's seen

- A task not begun: "waits till about 14:00" by its badge, on its page why (percent used, percent at an even pace) and "Start now"; the line under Auto-start says the same. "About": chats go on using it, and then it's later.
- **The forecast doesn't argue with the pace** (`paced` in `forecast.go`): with "evenly" never "runs out before the reset" but `held` or `paced`; with a ceiling `stops` (when tasks reach it) and `capped`. An app that doesn't know them shows when it resets.
- The ceiling is a mark on the bar, everywhere the bar is. Android shows none of it yet, its tasks only don't start.
- Fields: `docs/protocol.md` (Settings, Task, Queue, Limits). To look at: `TaskPaced`, `docs/testing.md`.
