# The App Store card: what it asks for

Prepared on Dec 31, 2026, nothing is entered or sent. In [brackets]: only the user can say. Limits are App Store Connect's, in characters. The texts in the other six languages: `card-languages.md`.

## Texts

| Field | English | Русский |
|---|---|---|
| Name (30) | Lunokod | Lunokod |
| Subtitle (30) | Your coding agents, on hand | Ваши агенты всегда под рукой |
| Promotional text (170) | Tell the agents on your computer what to do, answer their questions and read the results, wherever you are. | Поручайте дела агентам на своём компьютере, отвечайте на их вопросы и смотрите результат, где бы вы ни были. |
| Keywords (100) | ai,agent,coding,developer,code,programming,terminal,task,remote,git,mac,linux,assistant | ии,агент,код,программирование,разработка,терминал,задачи,git,помощник,мак,linux,разработчик |

If "Lunokod" is taken: "Lunokod: Coding Agents". **No agent's or maker's name (Claude, Codex, OpenCode, Antigravity, Anthropic, OpenAI, Google) anywhere on the card**: below, Others' names.

Lengths counted on Dec 31: all eight languages fit. Apple's pages disagree on the keywords: 100 characters on one, 100 bytes on another. If the field counts bytes, Russian, Japanese and Korean have to be cut from the end, and Portuguese by a word.

**Description, English**

> Coding agents work on your computer. Lunokod lets you direct them from your iPhone or iPad.
>
> Say what's to be done, by text or by voice. The agent makes a task of it, works in a copy of your project, runs the tests and reports. Several tasks go side by side while you do something else.
>
> • Chats with your agents, project by project
> • Tasks with steps, reports, and the changed code to look through
> • Questions and permission requests in one inbox, answered with a tap
> • Notifications when something is done or waits for you, answered right there
> • The work on the lock screen, in the Dynamic Island and in a widget
> • Work by the clock: every morning, or once
> • Your project's files, and the sites you're building, opened in the app
> • Links, text, pictures and files shared to a project from any app
> • Dictation recognized on the device, answers read aloud
>
> Works with popular coding agents, with your own subscriptions to them. The full list is at lunokod.app.
>
> Your chats are end-to-end encrypted. They live on your computer, and our server can't read them. No ads, no tracking, no account needed.
>
> You need a Mac (macOS 13 or later) or a Linux computer that's on and awake, with our free program and at least one of these agents. Without a computer you can look at the built-in example.
>
> Lunokod is an independent app, not affiliated with the makers of these agents.

**Описание, русский**

> Агенты пишут код на вашем компьютере. Lunokod позволяет управлять ими с iPhone и iPad.
>
> Скажите, что сделать, текстом или голосом. Агент сделает из этого задачу, поработает в копии проекта, запустит тесты и напишет отчёт. Несколько задач идут одновременно, пока вы заняты другим.
>
> • Чаты с агентами по каждому проекту
> • Задачи с шагами, отчётами и изменённым кодом
> • Вопросы и просьбы о разрешении в одном списке, ответ одним нажатием
> • Уведомления, когда готово или когда ждут вас, с ответом прямо из них
> • Ход работы на экране блокировки, в Dynamic Island и в виджете
> • Дела по расписанию: каждое утро или один раз
> • Файлы проекта и сайты, которые вы делаете, прямо в приложении
> • Ссылки, текст, картинки и файлы из любых приложений через «Поделиться»
> • Диктовка с распознаванием на самом устройстве, ответы вслух
>
> Работает с популярными агентами для программирования, по вашим собственным подпискам. Полный список на lunokod.app.
>
> Чаты зашифрованы от начала до конца. Они хранятся на вашем компьютере, наш сервер прочитать их не может. Без рекламы, без слежки, без обязательной регистрации.
>
> Нужен Мак (macOS 13 или новее) или компьютер с Linux, включённый и не спящий, с нашей бесплатной программой и хотя бы одним из этих агентов. Без компьютера можно посмотреть встроенный пример.
>
> Lunokod — независимое приложение, не связанное с создателями этих агентов.

## Others' names

For the first submission the description names no agent and sends to lunokod.app for the list (it's there in all eight languages). Don't put the names back "to be clearer":

- On Dec 23, 2026 Apple flagged T3 Code, an app like ours, for "Claude" in its description, with 7 days until removal. The text was mended within an hour, the second look took more than five days and brought two new objections; approved on Dec 30, the last day.
- Sources: https://emergent.fm/news/1003, https://www.vibeleaderboard.ai/intel/026b8ff4-4393-4057-b5a1-0eedd21aa71a,
  https://news.ycombinator.com/item?id=51111913. All of it is by its developer's word; Apple's own wording and the guideline's number aren't given. The likely ones are 5.2.1 and 2.3.7 (trademarks in the metadata).
- The two new objections touch us too: sound in the background (we have `audio` in `UIBackgroundModes`, for answers read aloud), and naming the AI companies the app sends data to (we ask for consent before the first message, `consent.png`).
- It's a risk, not a firm ban: Happy, Happier and Vicoa have Claude even in their names.

The notes for the reviewer (`review.md`) keep the names: only Apple reads them, and without them it isn't clear what the app is for.

**Later**, if the first version is approved with no word about names, they may be tried in the description of an update, never in the name, the subtitle, the promotional text, the keywords or the icon.
Only when a delay of a week does no harm. This line instead of "Works with popular coding agents…", in the other languages as it was before hgm-j8z5b8 (`git log -S"Works with Claude Code" -- docs/app-store`):

> Works with Claude Code, Codex, OpenCode and Antigravity, with your own subscriptions.

## The rest of the card

| Field | Value |
|---|---|
| Bundle ID, SKU | `ai.semenov.hegemon`, `hegemon-ios` |
| Categories | Developer Tools; second: Productivity |
| Price | Free, no purchases in the app |
| Privacy policy's address | https://lunokod.semenov.ai/privacy (`relay/privacy.go`; it opens once the relay is deployed) |
| Support address | [a page or an email that's answered]; obligatory |
| Marketing address | https://lunokod.app, optional |
| Copyright | 2026 [name] |
| Languages | English (main), Russian, German, French, Spanish, Portuguese (Brazil), Japanese, Korean |
| Age | No to everything; "Unrestricted web access": no, only links and the user's own local pages. AI answers come from agents the user installed: say so if the form asks about generated content or an assistant |
| Encryption | Only the system's own (CryptoKit): exempt, no documents. `ITSAppUsesNonExemptEncryption` = NO in the build (hgm-mc88zf) |
| Content rights | It has no third parties' content. Fonts Exo 2 and JetBrains Mono under the OFL; the speech model GigaAM: MIT, its license goes with the files (`docs/dictation.md`) |
| Trader status in the EU | [the user decides; a trader's address and phone are shown on the card] |
| Sign-in for the review | "Sign-in required": no |
| Notes, request, video | `review.md` |
| Contact for the reviewer | [name, phone, email] |

## Screenshots

PNG or JPEG without transparency, 1 to 10 for each size and language: iPhone 6.9" (1320 × 2868), iPad 13" (2064 × 2752). Smaller ones Apple makes itself.
**Take them from the example**: made-up projects, nobody's data (`ExampleLook` with `TOWER_SHOTS`, `docs/example.md`). **No agent's or model's name on them** either (Others' names, above).
In the app they stand in many places, so not every screen can be taken whole. Looked through in the simulator on Dec 31, in English (the changed code only by the app's code: no name there):

| Screen | Names on it |
|---|---|
| Activity; a project's files | none |
| The list, scrolled past "Usage" | "GPT-6.2 Sol" beside trail-app: stop above that row |
| A task's page | "Result · Claude" above the report, and the comments below it; the report between them has none |
| Any chat | under the title, in the composer, "by Claude" on the tasks' cards |
| The inbox, a permission | "Claude in the task", "Codex in the task" |
| Done tasks, topics, usage | on the cards, in the rows, everywhere |

So these six, in this order. "Whole" is the screen as it is; "part" is an enlarged piece of it on our background under a short caption, with nothing in it painted over or changed:

1. The question with its buttons and the text above it, from the bakery's chat: part.
2. The list scrolled to begin with "Inbox", then "Tasks" and the projects: whole.
3. A finished task's report with its picture (The order form loses what was typed), scrolled past "Result": whole, ending above "Comments".
4. The changed code of the same task: whole.
5. The permission, from "What happened" to "What follows": part.
6. Activity: whole.

Not the inbox, usage, settings or the choice of a model. The names stay in the app and in the example: it's what the person has there, and the example must be true.
Before sending, look at every picture, in each language and on the iPad (its wide screen shows the list beside the chat, so there it's parts for the most part), for a name.

The bar "Example" is on the whole ones; for the card that's honest and may stay.

## App Privacy (the questionnaire)

By what the code does (`relay/privacy.en.md`). Tracking: **no**. "Collected" means sent off the device and kept longer than the request takes.

| Kind of data | Collected? | Linked to the person | For |
|---|---|---|---|
| Email address (Contact Info) | Yes, only if entered | Yes | App functionality |
| Device ID (Identifiers): the ID and name the computer gives a device, with an email only | Yes | Yes | App functionality |
| Other user content: the first message's beginning, from computers with 0.1.1 or older | Not kept, but goes on to a third party. Declare it until those versions are gone, or shut `/v1/computer/name` first | No | App functionality |
| Customer support (User Content) and other diagnostic data: a problem the person reports, with the cleaned logs | Yes, only on their own tap, all of it shown before | Yes, if they give an email | App functionality |
| Chats, files, photos, voice | No: encrypted from end to end, or never leaves the device | | |
| Usage, crash data, location, contacts, purchases | No | | |

Apple counts what goes to the agents' companies from the user's own computer, under the user's own account, as theirs; if a reviewer sees it otherwise, declare "Other user content", not linked, app functionality. [An assumption: the rules don't speak of such a case.]

## What only the user can do

1. Accept Apple's agreements, make the app's record in App Store Connect, see whether the name is free.
2. Decide the support address, the name in the copyright, the trader status.
3. Read the privacy policy (`relay/privacy.*.md`, in eight languages; a German or Japanese lawyer may want more in it: who answers for the data, the legal grounds), put the day at its top, deploy the relay.
4. Film the video (`review.md`), or say that a task may film the simulator and the Mac's screen.
5. Send the request about the example, before the first review.
