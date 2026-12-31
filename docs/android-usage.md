# Android: usage, limits, the tasks' pace, the history's charts (hgm-mbdpae, Dec 31)

The words, the order and the colors are the iPhone's: `docs/token-usage.md`, `docs/pace.md`, `docs/task-history.md`. Here only what's Android's own.

- **Usage**: `model/Usage.kt` (amounts, the forecast in words, `AgentsNow`: who stands first and the line over them), `model/Agents.kt` (the limits' windows and colors), `views/UsagePage.kt`. A page of one project, task, model or subscription is `Route.UsageOf`.
- **An agent that can't work yet** has its commands on its page, to copy into a terminal on the computer. Installing and signing in from the app, as the iPhone does (`docs/agent-setup.md`), isn't there.
- **The pace**: `TaskPace` (what's set, `POST` of the settings by `Store.setPace`), `PaceWait` (why a task waits), the card on the task's page is `Limited` in `views/TaskPage.kt`, with "Start now".
- **The history**: `views/DonePage.kt`, `model/TaskDays.kt`. The bars are plain boxes in a lazy row, no library for charts. A day begins at five, as on the computer.
- A picked bar asks for the list from the end of its day on (`DoneAsk`), and the old rows stay until the new ones come (`Pager`, `keeps`): else the page blinked at each tap.
- **The last two weeks** on the main screen: asked for once a day, today's number comes from the list (`Store.daysNow`).
- What a page asks for by its address (`Answers`) is kept while the app runs: it opens with the last numbers, then takes the new ones.
- **Dates in tests**: Android writes them, and there's no Android in the plain tests. `Language.write` is replaced there (`UsageTest`).
- With large letters two texts at the ends of a line go under each other (`FlowRow`): as a row the left one was broken by letters.

Trying it: `tools/android-more.py`, `docs/android-files.md`.
