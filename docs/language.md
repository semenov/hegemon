# The interface's language: English and Russian

The user asked, Dec 24: a Russian interface, switched in the settings, by default as the system. It's apart from the agents'
language (`docs/projects-list.md`, Settings), which it doesn't touch.

- **A new text in the app is `tr("Tasks", "Задачи")`**, both side by side (`Model/Language.swift`); no string catalog, so a missing
  translation doesn't compile. A bare `Text("...")` stays English. With a number: `many(n, "задача", "задачи", "задач")`. Never in a
  `static let` (it would freeze): `static var`. `tr` gives a String, so Markdown in it needs `LocalizedStringKey(tr(...))`. Dates go
  through `Language.shared.dates("dMMM")` or `.locale`, not a formatter of their own. In a big `body` a `tr` with interpolation can
  be too much for the compiler ("unable to type-check"): move it to a property (`Composer.switchTitle`).
- A text of the app that names the Mac is `trc(...)`: tied to a Linux machine it says "computer" (`Computer`, by `system` in the list). Write "Mac"/"Мак" in it, in any case but the instrumental.
- The app for Android has the same `tr`, `trc`, `many` and `ServerText` in Kotlin (`docs/android.md`); `tools/words.py` fails where the same English has another Russian there.
- The switch is live: `Language` is observed, the views redraw. The choice is the app's own `AppleLanguages`, the same place iOS
  Settings › Hegemon › Language writes, so there's one truth, per device; "System" removes it. What iOS draws itself (Copy, Paste,
  permission questions from `ru.lproj/InfoPlist.strings`) follows from the next launch.
- **The server speaks and saves English.** `backend/russian.json` has its texts in Russian, "*" for what varies, one table for both sides:
  the app carries a copy (`ServerText.show`, used where such a text is shown: errors, notices, "Moved from", why the tasks stopped), so
  old chats come out right too; the server uses it for pushes (`russian.go`). A new errBody, notice or status goes into it:
  `TestRussianComplete` reads the source and fails otherwise. Don't run Claude's or the user's words through it: "From *" would
  match a sentence. The app's own messages in a chat ("Go on.", with a `from`) go through `ServerText.message`, whole texts only.
- Commands' made-up names and the status line are put together from pieces, so the server sends both: `title`/`title_ru`,
  `activity`/`activity_ru` (`command_title_ru.go`; nouns, so they fit "Claude просит разрешения: …"). Never compare them or use them as ids.
- Pushes: each device tells its language with its token (`lang` in `POST /api/push`, `push_lang` in `devices.json`), again on a switch. The text for a push that can't be decrypted is in the relay (`pushText`).
- Stays English: the projects' descriptions (Claude writes them so, `describePrompt`, shared with claude-manager), the slash commands'
  descriptions (Claude Code's own), errors of other programs, the `hegemon` command in the terminal.
- UI tests find things by English names: the scheme runs them with `language: en`. `InRussian`: `testSwitch` picks Russian in the
  settings; `testLook…` shoot the screens in Russian (scratch server with `stage-tasks.py` and `stage-chat.py`).

## The words

hgm-2mp4pw, Dec 29. Three reviewers (Astra, Neon, DeepSeek) looked at the app as somebody new would; the user, of what they proposed: "Yes, do it all". What things are called in the app, and why:

| In the app | Before | Why |
|---|---|---|
| General chat / Общий чат, "About all projects" / «Про все проекты» | HQ / Штаб, "Runs all projects" | it's a chat, and the one all projects share. In a sentence it's declined: «из общего чата», "from the general chat" |
| Project chat / Чат проекта; of another project "shop project chat" / «Чат проекта shop» | Project manager, "Manager of shop" / Менеджер проекта | it's the chat the user knows, not one more participant |
| Claude in the task / Claude в задаче | does the task / исполнитель | says where it was written; with the manager gone, no ranks are left |
| Not started / Не начаты, a card's "Не начата" | Open / Открыты | «Открыта» read as "open now" and as the button |
| Limits / Лимиты; 5-hour limit / Лимит на 5 часов | Session limits, Current session | "session" was both the limit and the conversation |
| conversation / разговор: "Start a new conversation?" | session / сессия | what an agent remembers |
| (task's) chat / чат задачи; "Done together, in one chat" | Session, "In the same session" | the page's card is called so already |
| Undo changes / Убрать изменения, Bring changes back / Вернуть изменения | | a finished task's; "Cancel" / «Отменить» is only for one that isn't finished |
| Auto-start / Автозапуск | Auto / Авто | says what is automatic |
| Other projects / Остальные проекты (the folded ones) | All projects | they weren't all, and beside a chat about all projects it confused |

- Where speech is recognized: "On this iPhone" / «На этом айфоне», "On the computer" / «На компьютере» (Dec 31).
- **"Not started" has to be true**: `Todo.stage` puts there only what nobody has begun. Begun and stopped, answered, to be merged, waiting for others: "Waiting" / «В ожидании», which stays a section of its own (the user asked for it, Dec 27).
- **Stay as they are**: branch, commit, merge (they are what they are called everywhere), Needs you, In progress, Inbox, Changes no files, Goes alone, Who does it, Task's chat, Topics.
- **"Session" stays only** in errors of the agents' programs, where it's their word. In the code, on the disk, in the API and in the `hegemon` command nothing is renamed: `planning`, `hq`, `manager`, `session`, `new`. Say HQ and manager in these notes and in the code.
- What was saved with the old words ("From HQ", "Taken into the session of …") is still known: `ofPlanning` on the server, the old keys in `russian.json`.
- **The agents** are told the app's words (`backend/words.go`, `wordsPrompt`; `wordsRev` for chats that go on), since they write to the user and the texts of tasks: there stood «Предложения менеджера проекта». Their own instructions go on speaking of the manager and of sessions.

**A tap deeper**, since most never touch them, and they stood over the first task one saw. Nothing was taken away:

- How many tasks go at once: a quiet row in the project's list with the number, the choice and the project's rules in its panel (`AtOnce`, `AtOncePanel`). Why fewer go than the number says stays in the list: it's how things stand, not a setting.
- "Changes no files" and "Goes alone": switches with a line of explanation in a panel, "How to do it" / «Как выполнять» in the task's ••• menu (`TaskWays`; in the menu itself they made it higher than the screen). Once on, a line under the task's title says so, so that the state is seen without the menu.
- **"Who does it" stays on the page**: two of the three wanted it deeper, but the user uses it, its words are plain, and it's the one thing here worth choosing.
