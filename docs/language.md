# The interface's languages

English and Russian in the code, side by side; German, French, Spanish, Brazilian Portuguese, Japanese and Korean in shared files by the English text
(hgm-vss2c3, Dec 31). Chinese, Arabic and Hebrew are put off: Claude and ChatGPT aren't offered in China, the other two need a mirrored interface.
It's apart from the agents' language (`docs/settings.md`, Settings), which it doesn't touch.

## A new text

1. In the code, as before: `tr("Tasks", "Задачи")` in the apps, English in the server and its Russian in `backend/russian.json`.
2. `tools/words.py --missing` lists what has no translation yet, for each language, with the Russian and the place. `tools/test.sh` fails until it's empty.
3. Translate into all six at once, by the tone and the words below, and put them in: `tools/words.py --put` takes JSON on its input,
   `{"Tasks": {"de": "Aufgaben", "fr": "Tâches", "es": "Tareas", "pt-BR": "Tarefas", "ja": "タスク", "ko": "작업"}}`. It checks and sorts, no editing by hand.
4. An English text changed or gone: put the new one, then `tools/words.py --tidy` takes out what nobody uses.

- The files: `backend/words/app-<lang>.json` (both apps), `server-<lang>.json` (the server's texts: the server's pushes and the apps' `ServerText`).
  Keys: `{1}`, `{2}` for what varies in the apps, `*` in the server's as in `russian.json`; in the values always `{1}`, `{2}`, in any order.
- **Plural** by the number in a place: `{1} {1|Aufgabe|Aufgaben}`. French and Portuguese take the first for 0 and 1, German and Spanish for 1 only, Japanese and Korean have no need of it.
- **The app's name** is `{app}` in the values and in the keys; it stands in one place for each: `appName` in `Phrase.swift`, `languages.go`, `APP_NAME` in `Wordbook.kt`.
- The same English with two meanings: `Closed ‹Закрытые›` as the key takes the Russian along.
- **No sentence glued of pieces**: other languages have another order. `tr("Moved to \(x), \(y)", …)` whole, not `tr("Moved to ") + x`. words.py refuses `+`.
  A piece that is left with a space at its end ("Read ") is translated with a colon ("Gelesen: ") where the order would be another.
- No translation: English is shown. A language is offered once `app-<lang>.json` is there.
- `words/pieces.json`: what the server puts together in the code with its Russian beside it, not in `russian.json`: `texts`, and `names`, a command's
  (key `▸ Edit *`), which the apps put together anew. `TestPieces` fails when one is missing.
- Dates and numbers by the language: `Language.shared.dates("dMMM")`, `decimal()`. "Mac" becomes "computer" for a Linux machine by a table of forms
  (`Computer.words`): in a `trc` text write only forms that are in it.
- The language is the system's, or the one picked for the app in iOS/Android's settings. Our menu has System and all eight, each by its own name
  (`Tongue.ready`; the user, Dec 31: with only English and Русский there the others couldn't be found).
- The relay's pages, letters and notices: English and Russian in the code, the others in `relay/words/<lang>.json` by the English text (`relay/languages.go`, `TestLanguages`),
  the policy in `relay/privacy.<lang>.md`, line by line as the English. The page is picked by `?lang=`, else by the browser. What iOS itself shows (permission questions, the shortcut):
  `ios/*/<lang>.lproj`; Android's list of languages: `res/xml/languages.xml`. The card: `docs/app-store/card-languages.md`.
- A sentence put together of parts ends with `fullStop`, not `"."`: Japanese has another. A first letter isn't made small in German.
- To look at it: `tools/drive.sh` with `launch -startAtList|YES|-AppleLanguages|(de)`, the example (`pair.example`) needs no server. Walked so in German and Japanese, Dec 31.
- Not read by native speakers yet. Weakest, by the translators' own word: the forecast of limits, the names of commands, Android makers' battery settings (from memory), the card's subtitles and keywords.
- Kotlin's strings come filled in already, so `Wordbook.kt` finds the key by its shape: two texts that fit one string are refused by words.py.

## Tone and words

As good apps speak, not word by word: short, plain, no exclamation marks. If the English is a joke of words, say the sense.

| | Address | Buttons | Marks |
|---|---|---|---|
| de | du, small | infinitive: „Löschen“ | „…“, compounds without English hyphens where possible |
| fr | vous | infinitive: « Supprimer » | « … » and : ; ? ! with a no-break space before |
| es | tú, neutral for Spain and America | infinitive: «Eliminar» | «…», ¿…? |
| pt-BR | você | infinitive: “Excluir” | “…” |
| ja | です・ます, no pronoun | noun or dictionary form: 削除, 開く | 「…」, 、。, a space between Latin and Japanese isn't put |
| ko | 해요체 | noun: 삭제, 열기 | ‘…’, after a name 을(를), after the app's: {app} 앱을 |

| English | de | fr | es | pt-BR | ja | ko |
|---|---|---|---|---|---|---|
| task | Aufgabe | tâche | tarea | tarefa | タスク | 작업 |
| project | Projekt | projet | proyecto | projeto | プロジェクト | 프로젝트 |
| project chat | Projektchat | chat du projet | chat del proyecto | chat do projeto | プロジェクトチャット | 프로젝트 채팅 |
| general chat | Allgemeiner Chat | chat général | chat general | chat geral | 全体チャット | 전체 채팅 |
| topic | Thema | sujet | tema | tópico | トピック | 주제 |
| conversation | Gespräch | conversation | conversación | conversa | 会話 | 대화 |
| Inbox | Eingang | Boîte de réception | Bandeja de entrada | Caixa de entrada | 受信箱 | 받은 편지함 |
| Needs you | Braucht dich | À vous de jouer | Te necesita | Precisa de você | 要対応 | 확인 필요 |
| In progress | In Arbeit | En cours | En curso | Em andamento | 進行中 | 진행 중 |
| Waiting | Wartet | En attente | En espera | Em espera | 待機中 | 대기 중 |
| Not started | Nicht begonnen | Non commencées | Sin empezar | Não iniciadas | 未着手 | 시작 전 |
| Done | Fertig | Terminé | Hecho | Concluído | 完了 | 완료 |
| queue | Warteschlange | file d'attente | cola | fila | キュー | 대기열 |
| agent | Agent | agent | agente | agente | エージェント | 에이전트 |
| sign in / out | anmelden / abmelden | se connecter / se déconnecter | iniciar / cerrar sesión | entrar / sair | サインイン / サインアウト | 로그인 / 로그아웃 |
| limits, usage | Limits, Nutzung | limites, utilisation | límites, uso | limites, uso | 上限, 使用量 | 한도, 사용량 |
| Auto-start | Autostart | Démarrage auto | Inicio automático | Início automático | 自動開始 | 자동 시작 |
| copy of the project | Kopie | copie | copia | cópia | コピー | 사본 |
| branch, commit, merge | Branch, Commit, mergen | branche, commit, fusionner | rama, commit, fusionar | branch, commit, fazer merge | ブランチ、コミット、マージ | 브랜치, 커밋, 병합 |
| changes | Änderungen | modifications | cambios | alterações | 変更 | 변경 사항 |
| permission, Allow, Deny | Erlaubnis, Erlauben, Ablehnen | autorisation, Autoriser, Refuser | permiso, Permitir, Denegar | permissão, Permitir, Negar | 許可, 許可, 拒否 | 권한, 허용, 거부 |
| pair (a device) | koppeln | associer | vincular | parear | ペアリング | 연결 |
| computer | Computer | ordinateur | ordenador | computador | コンピュータ | 컴퓨터 |
| secret | Secret | secret | secreto | segredo | シークレット | 시크릿 |
| dictation | Diktat | dictée | dictado | ditado | 音声入力 | 받아쓰기 |
| draft | Entwurf | brouillon | borrador | rascunho | 下書き | 초안 |
| archive | Archiv | archives | archivo | arquivo | アーカイブ | 보관함 |

Relay, Mac, iPhone, Claude, Codex, git, GitHub, HQ and a command's name stay as they are.

Chosen on purpose (hgm-5dsxj8, Dec 31), after the translators of `manual/` had stumbled over them:

- "Take back" (one's message from the queue) has a word of its own: Zurücknehmen, Retirar. Zurückholen, Recuperar are only for what comes back.
- "Goes alone" in pt-BR is "Roda sem outras": "sozinha" there means "by itself", as in "continua sozinha".
- "At once" is two keys: how many together (Gleichzeitig, 同時に, 동시에) and without waiting (Sans attendre, Sem esperar).
- "Closed" of the Inbox agrees with questions (Fermée, Cerrada); pt-BR stays masculine for "pedidos". Korean 처리됨, "dealt with": not all of them were answered.
- **"Done" stays neutral** (Terminé, Hecho, Concluído): the same text is on buttons and stands over the list, as in other apps with tasks. "Stopped" is only a state: Arrêtée, Parada, 停止中.

## English and Russian

The user asked, Dec 24: a Russian interface, by default as the system.

- **A new text in the app is `tr("Tasks", "Задачи")`**, both side by side (`Model/Language.swift`); no string catalog, so a missing
  translation doesn't compile. A bare `Text("...")` stays English. With a number: `many(n, "задача", "задачи", "задач")`. Never in a
  `static let` (it would freeze): `static var`. `tr` gives a String, so Markdown in it needs `LocalizedStringKey(tr(...))`. Dates go
  through `Language.shared.dates("dMMM")` or `.locale`, not a formatter of their own. In a big `body` a `tr` with interpolation can
  be too much for the compiler ("unable to type-check"): move it to a property (`Composer.switchTitle`).
- A text of the app that names the Mac is `trc(...)`: tied to a Linux machine it says "computer" (`Computer`, by `system` in the list). Write "Mac"/"Мак" in it, in any case but the instrumental.
- The app for Android has the same `tr`, `trc`, `many` and `ServerText` in Kotlin (`docs/android.md`); `tools/words.py` fails where the same English has another Russian there.
- The switch is live: `Language` is observed, the views redraw. The choice is the app's own `AppleLanguages`, the same place iOS
  Settings › Lunokod › Language writes, so there's one truth, per device; "System" removes it. What iOS draws itself (Copy, Paste,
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
| Try again / Попробовать снова; Check again / Проверить снова | five ways: "Retry", «Повторить», «Ещё раз»… | one action, one name (hgm-8v6uwu, Dec 31, as the three below) |
| Stop / Остановить; Copy / Копировать in a menu, «Скопировать» on a button | Прервать, Стоп | «Скопировать номер» took two lines in the task's menu |
| subscription / подписка; account / аккаунт | plan, тариф; учётная запись | one thing had two names on neighboring screens |
| New project / Новый проект, always in full | New / Новый beside a long list | «Новый» what? |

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
