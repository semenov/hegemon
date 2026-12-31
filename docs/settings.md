# The settings, and the agents' panel

## Settings

- Settings (`backend/settings.go`, `Views/SettingsSheet.swift`; made few by hgm-vjbxzc, Dec 25): the gear over the list. **Only what differs between people and can't be found out**; the rest has one way of working, in the code, changed for
  everybody at once (the user's words: CLAUDE.md, "One way of working"). One set for all devices, `settings.json` in the state folder, sent with the list, changed one at a time by `PATCH /api/settings`.
  - **What's there**: the app's language and version; dictation's model, a choice for taste that the user asked for (Dec 31, `docs/dictation.md`, Models to choose from); the agent and model of new chats; one switch for notifications;
    the computer (its state, its sleep, agents, devices, email, Forget); another computer; on a Mac "This Mac" (`docs/control.md`).
  - **What's fixed**, each with the value the user had: a project's chat compacts from 200 thousand tokens (`compactAt`; "yes, compact from 200 thousand"); work asked for in it becomes tasks; work for another project is offered to that one's chat;
    quick replies are there; the agents answer in the language one writes in (`answersIn`); notifications show their text (a locked iPhone hides it by its own setting, Show Previews); that an agent waits, a task needs one or the work stopped is always told.
    To try another size for compacting on a scratch server: `TOWER_COMPACT_AT`.
  - **Old values mean nothing**: what's in an old settings.json, or comes from an older app, is passed over, and the next change leaves it out of the file (`TestGoneSettings`). A chat whose agent was told otherwise (`meta.Told`) hears once,
    with its next message, that the rules hold again (`choicesNote`, `cxNotes`).
  - The notifications' switch, "When it's done" (`push_done`, on): an answer is ready, a task is done. A new key, so that the six switches of before don't decide it.
  - **"Don't sleep while plugged in"** / «Не засыпать на зарядке» (`stay_awake`, off; hgm-jrfb8a, Dec 31; `backend/stay_awake.go`), in the computer's own section: the Mac as a server. The user asked for it and for a switch: their sleep is off already
    (Amphetamine, `SleepDisabled 1`), which we never touch. `caffeinate -s -w <server>`: only on mains power, by the system itself, so a charger pulled out counts at once; it ends with the server, also a crashed one, and is started again if somebody ends it.
    Apart from `keepAwake`, which holds for the time of work, on battery too. A closed lid puts a laptop to sleep all the same (only `sudo pmset disablesleep` helps, an administrator's: not ours to do); that's said under the switch.
    The list's `sleep` has whether there's a lid and whether sleep is off by something else (asked of `pmset` once a minute); a Mac without a battery reads "Don't fall asleep". Not on Linux: null, no switch. Android's settings don't have it yet. `TestStayAwake`.
  - **It speaks of agents, not of Claude** (the user asked, Dec 24, hgm-5t425q: "we have different agents and models now"): "the agent", "агент", wherever any of the four is meant, in the
    whole app; the chat's own by name (`chat.meta.agent`) where it's known. "Claude" only where it is Claude: its plan and limits, "Starting Claude".
  - The language: the user writes in Russian and got English, from `"language": "English"` in `~/.claude/settings.json`, which stays as it is for the terminal. Ours is Claude Code's own `language`, passed in `--settings`, which wins over that file; its value goes
    into "Always respond in <it>.", so "the language the user writes in" works. The others have the same sentence in their instructions. Code comments and commits stay in the project's language. Not for the projects' descriptions.
  - **The agent and model of new chats** (`backend/start_model.go`; hgm-ez4vnk, Dec 24), of any agent; it was Claude's only while the others had no `hegemon` in their chats, which they've had
    since hgm-u5tgxu. However the project is made: New, `hegemon handoff --new`, HQ. The server says what it comes to (`start: {model, why}` in the list), the draft's pill shows it, and
    `Default` picked by hand goes as `default`. Nobody chose: Claude Code's default, and without Claude on the Mac the agent that's there (friends may have only Codex).
    **The chosen one is gone or signed out**: the chat starts on another that's ready, and New, the settings and a notice in the chat say why; just before that the chosen one is asked again,
    the user may have signed in. By itself it never goes to OpenRouter (money), nor to Antigravity (Google keeps the conversations) unless that's the only one here. A model that's
    gone: the same agent's first. Nobody ready and the chosen one not installed: refused before a folder is made. Google's warning is in the menu, under the row and on New.
  `TestSettingsKept`, `TestGoneSettings`, `TestPushDone`, `TestChoicesTold`; `SettingsScreen` drives it on a scratch server (`TEST_RUNNER_TOWER_LOOK=1` only
  looks); `-demoSettings YES` opens it at launch (the Mac).

## The agents' panel and screen

- **The agents' panel and screen** (`Views/Agents.swift`, `backend/agents.go`; the user asked, Dec 24, in place of a ring with a bare percent left of the
  gear, Claude's 5 hours, which they took for Codex's; friends are to use Hegemon too, so nothing may assume which agents there are):
  - **Two cards with the same head** since Dec 31 (hgm-f4pfn2). The user on the ways to the usage and the tasks, a word of 13 points each: "they're too small", "important elements of the interface", a person wants "to see how things are". `HomeHead` in `Views/Agents.swift` is over both,
    44 points high: an icon on a tile (mint, violet), the title, how things are, an arrow in a circle; a part that's pressed lights up (`CardPress`).
    On "Usage" it says in two or three words whether the limits last (`limitsInShort`, by all the windows: "Won't last: Codex", "Barely lasts: Claude", "Limits will last"; the rings have only the 5 hours). On "Tasks" only "All":
    the numbers are right under it. The whole usage card is one button (`list.agents`); the word beside the Mac's name is gone.
    The list of chats is some 20 points lower than before: the row with the Mac's name had taken 44 points for one line (`defaultMinListRowHeight`), so a new row of the list has to have its own height.
  - The panel (`AgentsPanel`, `AgentRing`) is above the tasks, on a card since Dec 31, before that without a background: a ring for each agent that's installed and signed in, the percent
    used of its session in it (5 hours; the user, Dec 24: by the tightest window it was mostly the week, and nobody could tell which). A longer window takes the session's
    place, marked "wk", when 80% of it or more is used, or where the plan has no 5 hours ("mo" on Codex's free one); our addition. Antigravity has two rings,
    Gemini's outside, Claude's inside, and the larger number. Pink from 80%; yellow from 50% only for the 5
    hours, as everywhere. OpenCode without Go shows its OpenRouter balance, an agent with an API key "API". Fewer than four agents: `UsageCell`, the next point.
    None: an invitation on the same card. It isn't there until the Mac has said what it has (`agentsKnown`).
  - **With one, two or three agents the card is as full as with four** (hgm-ws45xy, Dec 31). The user: it should look good "even with one model", something put in "if there's free room". `UsageCell` in `Views/Agents.swift`, about as high as with four:
    - one: a ring for each of its windows (5 hours, week, Go's month; a model's own week only when it won't last), with the reset and how long till then, or when it runs out in the forecast's color. Its name is in the head ("Claude: limits will last"), whose words the cells don't repeat.
      Antigravity: a ring for Gemini and one for Claude / GPT, each with its week. OpenRouter: the balance, how long it lasts, spent today, in the week and the month. A single window (Codex's free plan): the forecast in full words. An API key, or nothing known yet: that in words.
    - two: half the card each, the reset and the window that isn't in the ring ("Week 43%"); Antigravity's two groups by name, which says what its two rings are.
    - three: spread evenly, the ring over the name and the reset. Four: as before.
    - One that's signed out beside ready ones still isn't on the card. With the system's large text (from xxLarge: `Font.custom` grows with it) the cells go one under another, the head's words under the head, and the rings and tiles grow too (`grown`).
    - Every set without a server: `-demoUsageCard 1...4` (`UsageCardDemo`), `-demoWidth 375` for a narrow iPhone; `AgentsPanel/testCards` goes through them.
  - The user picked it (Dec 24) from four drafts, `tools/home-top-drafts` (`home.png`, `cases.png`, `ipad.png`, `mac.png`): 1 this, 2 one card, 3 two tiles, 4 big task
    numbers without a background over a card of rings. (Then nobody saw it could be tapped: a card again, now with rings, not columns, and a head of its own.) Before, it was a card of columns with bars under Today, and the two looked the same (`tools/agents-panel-drafts`).
    The folder is only on this Mac (`.git/info/exclude`): the pictures show the user's chats and the repository is public. `home.py` and `stage.py` there, copied into a scratch server's folder, stage their home screen (one task needs a `claude` that sleeps, `docs/testing.md`) and the sets of agents.
  - The screen they open is one with the usage since Dec 31 (hgm-avj5ds), "Agents and usage": `docs/token-usage.md`, The screen. Each agent has a line there; one that's signed out, without a plan or closed has what to do
    (a button, or the command where the server can't), one that isn't installed is behind "Add an agent". Opening it, and coming back to the app with it open, has the Mac ask them all (`POST /api/agents`, up to about 5 s).
  - How the Mac finds out: `docs/engines.md`, "What's installed and signed in". An older server sends no `agents`: those whose limits are known count as there.
  - `AgentsPanel` (UI test) drives it (`TOWER_NONE=1` with no agent there, `TOWER_PAGE=OpenCode` for an agent's page), its `testOtherWays` the ways from a chat whose agent is signed out (`TOWER_CHAT`; `tools/stage-usage.py` has one of each) and from the history; to stage any set:
    `TOWER_AGENTS=staged` for the scratch server, and `agents.json`
    (`{"codex":{"id":"codex","state":"signed_out"},…}`, states in `agents.go`) and the limits' files in its state folder, written while it's stopped. On the Mac `-demoUsage YES` opens the screen, `-demoScreen usage` shows nothing else.
