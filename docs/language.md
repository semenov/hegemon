# The interface's language: English and Russian

The user asked, Dec 24: a Russian interface, switched in the settings, by default as the system. It's apart from the agents'
language (`docs/projects-list.md`, Settings), which it doesn't touch.

- **A new text in the app is `tr("Tasks", "Задачи")`**, both side by side (`Model/Language.swift`); no string catalog, so a missing
  translation doesn't compile. A bare `Text("...")` stays English. With a number: `many(n, "задача", "задачи", "задач")`. Never in a
  `static let` (it would freeze): `static var`. `tr` gives a String, so Markdown in it needs `LocalizedStringKey(tr(...))`. Dates go
  through `Language.shared.dates("dMMM")` or `.locale`, not a formatter of their own. In a big `body` a `tr` with interpolation can
  be too much for the compiler ("unable to type-check"): move it to a property (`Composer.switchTitle`).
- A text of the app that names the Mac is `trc(...)`: tied to a Linux machine it says "computer" (`Computer`, by `system` in the list). Write "Mac"/"Мак" in it, in any case but the instrumental.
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
