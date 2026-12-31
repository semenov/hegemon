# What was done: the feed, the history of tasks, how long they take

## The feed

- The feed, "Activity" / "Лента" (`Views/Feed.swift`, `backend/feed.go`; hgm-3uv5rf, Dec 25). The user: "we lack a feed of updates... what tasks were created, what happened. For all projects at once", and
  "everything else has to be super simple", so no settings, filters or search; where and how it looks was left to us. The last line of the tasks' block is the latest thing that happened, live, and opens it.
  - The other screens say how things are (all tasks: now; the history: each done task once, with search and counts); this one is the order of events, so rows on the ground, not cards. A done task and one
    that needs the user have a filled mark and their words; added, begun, answered are quiet. A question is pink only while it still waits.
  - Nothing is kept for it: it's read out of the tasks' `events`, so the past was there at once. `feedOf` says what's news: added, started, asked, failed, answered, done, reopened, cancelled, restored, and new projects (the chat's `created`).
    Not the steps, merges, agents' talk between projects, a question passed to another agent (`askedAgent`), a word to a task at work. A start within 2 minutes of being added or answered is one row with it.
    A real day had 476 such events (Dec 24), hence the folding. Deleted tasks and projects in the Trash aren't in it.
  - `GET /api/tasks/feed?after=`: 50 at a time. The latest goes with the list as `feed`, without its words; a server from before sends none, and the line isn't there.
  - A tap: the task's page over the feed (one the app doesn't have is asked for by its key), a new project's chat.
  - "New since last time is above": a line under what came since the feed was last open on this device (`feedSeen.<computer>`). Something new comes in at the top only while the top is on the screen.
  - `TestFeed*`; `Feed` in the simulator.

## Done tasks

- The history of done tasks (`Views/DoneHistory.swift`, the chart in `DoneChart.swift`; `backend/task_history.go`, `task_days.go`; Dec 24). The user
  asked for a chart of how many were done "today, yesterday and so on", then how to show the tasks themselves when there are "hundreds, thousands". Of what
  was offered they took "only the history with a search": chart on top, tasks by day with counts below, older ones fetched on the way down, a
  bar leads to its day, a search by title, text, report and key, a filter by project. Not taken now: a mark for reports not looked at yet,
  and tasks' importance. Opened by the main screen's line of done ones and by the card over Done today (above).
  - A bar doesn't scroll the list: the list begins at the end of that bar's day, week or month (`before`) and goes on down from there, so a
    day a year back opens at once. "To today" brings it back. Our choice, as the bars' looks: days, weeks or months, each with its
    number, so no axis; days before the first task are empty places that fill the width.
  - The projects are chips with the picked bar's numbers (or the search's), in place of the chart's card "By project" and tiles, which would have
    pushed the tasks off the screen. The chart follows the project; a search hides it.
  - Both calls go over the whole store: `GET /api/tasks/days?tz=&q=` (`{day, n, projects}`) and `GET /api/tasks/history?q=&project=&before=&after=`
    (40 at a time, `next` is the next one's `after`; `project` is the shown name). Search: every word, anywhere, ё as е; `found` is the piece of
    the text around it when the title and key don't have it, shown on the card. The lowercased texts are kept (`searchTexts`): 10,000 tasks
    with long reports take 0.4 s the first time, then 7 ms.
  - The 5:00 rule is on the server a second time (`dayOf`, `dayHour`): change it together with `TaskRow.dayStart`; the bar, the day's title and Today's
    Done must say the same. Projects in the Trash don't count, as in Today; those whose chat was deleted do, but their tasks can't be
    opened (an alert). Today's count itself stops at `allToday` (150), the bar doesn't.
  - Asked again when the finished ones in the app's list change, but only at the top of the list: further down the rows would move under the finger.
  - A horizontal strip on this screen needs `.scrollBounceBehavior(.always)`: iOS 26 takes a drag it doesn't use for Back.
  - `chat.rows`: the clipped card a task's page shows until the whole task comes by its key (`find`).
  - A project's own list still shows its last 30 finished ones, with no way from there to the history.
  - `TestTaskDays`, `TestHistory*`; `DoneHistory` in the simulator, tried with 8,700 tasks over 420 days.

## Statistics

- How long tasks take (hgm-559yuf, Dec 25; the user asked for statistics, drafts in `tools/task-stats-drafts`, on made-up tasks). From a task's `created`, `runs` and `events`: work is the runs, the queue is
  before the first and after an answer, waiting for the user from `asked` or `failed` to `answered`. Noted since Dec 25 (`backend/task_pauses.go`): `pauses` of a run, when it stood still (its turn to
  merge, a limit, the next try after an error), which are in the work's time for tasks from before; `queued`, since when it could start by itself, if that was later than `created` (its Auto was off, or it continued another).
  Every change of a task's state goes through `setAuto`, so that's where the pauses are noted. `TestPauses`.
- The statistics of tasks (`Views/DoneStats.swift`, `backend/task_stats.go`, `GET /api/tasks/stats?tz=&days=&week=`; Dec 25). The user asked for all six: times and how they change by week, where the time goes, the agents'
  hours and records, how many went without them, by project and model, and a forecast on a running card. Of three places (four numbers under the chart; a tab; one bar under the chart) they picked the tab:
  `DoneHistory` is now "Tasks | Statistics | Usage" (the last from API 14, also in Agents, docs/token-usage.md, Token usage), the old screen is `DoneTasks`. It stays in place under the statistics, so its search and scroll are kept.
  - Medians. Nothing is said of what's usual with fewer than 10 tasks (`enough`): "—", no percent, no week's bar, no forecast. The weeks are of all the time, shown from two that have enough. No money, and no conclusions in words.
  - A task that starts by hand or continues another has no queue before `queued`; one from before that was noted (no `queued`) isn't in the queue, the total or "Where the time goes", only its work is. The time between done and
    reopened is nobody's. Tasks done in one session (`with`) are out of the usual work, and are one agent in the hours. The hours are of tasks not done yet too, without the pauses, split at 5:00.
  - Broke off with no answer after it (tried again by hand): all of the wait is the user's. Runs from before there were runs (no `how`) don't count.
  - The Claude model: `ran`, noted as the task is done. Older ones have it read from the last 8 KB of the conversation's file (`oldModel`), once each: the conversation itself is never loaded for this.
  - The forecast is `usual` (20th to 80th percentile of the work of the project's last 200, rounded) and `began`, a moment so chosen that the time since is the work so far: the card shows that in place of its age, as the two are
    compared. `began` comes for every running task, `usual` only for one alone in its session with enough done: until Dec 25 those without a forecast showed their age as if it were work ("1h", six minutes
    after the start). A running card shows no time at all rather than its age (just starting, an older server), and counts on by the minute. Kept per project in `taskStore.usual` until a task of it is done. On an iPhone it's a line of its own above the badge, there's no room beside it.
  - 10,000 tasks take 25 ms. `TestTaskTimes`, `TestTaskStats`, `TestUsual`, `TestStatsFast`; `DoneStats` in the simulator; on the Mac `-demoScreen stats`. In a chart by week the unit is in its title: "48 мин 50 мин" ran together.
