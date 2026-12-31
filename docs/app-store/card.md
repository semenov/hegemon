# The App Store card: what it asks for

Prepared on Dec 31, 2026, nothing is entered or sent. In [brackets]: only the user can say. Limits are App Store Connect's, in characters. The texts in the other six languages: `card-languages.md`.

## Texts

| Field | English | Русский |
|---|---|---|
| Name (30) | Lunokod | Lunokod |
| Subtitle (30) | Your coding agents, on hand | Ваши агенты всегда под рукой |
| Promotional text (170) | Tell the agents on your computer what to do, answer their questions and read the results, wherever you are. | Поручайте дела агентам на своём компьютере, отвечайте на их вопросы и смотрите результат, где бы вы ни были. |
| Keywords (100) | ai,agent,coding,developer,code,programming,terminal,task,remote,git,mac,linux,assistant | ии,агент,код,программирование,разработка,терминал,задачи,git,помощник,мак,linux,разработчик |

If "Lunokod" is taken: "Lunokod: Coding Agents". Others' names (Claude, Codex) only in the description, as what it works with; never in the name, the subtitle, the keywords or the icon.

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
> Works with Claude Code, Codex, OpenCode and Antigravity, with your own subscriptions.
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
> Работает с Claude Code, Codex, OpenCode и Antigravity, по вашим собственным подпискам.
>
> Чаты зашифрованы от начала до конца. Они хранятся на вашем компьютере, наш сервер прочитать их не может. Без рекламы, без слежки, без обязательной регистрации.
>
> Нужен Мак (macOS 13 или новее) или компьютер с Linux, включённый и не спящий, с нашей бесплатной программой и хотя бы одним из этих агентов. Без компьютера можно посмотреть встроенный пример.
>
> Lunokod — независимое приложение, не связанное с создателями этих агентов.

## The rest of the card

| Field | Value |
|---|---|
| Bundle ID, SKU | `ai.semenov.hegemon`, `hegemon-ios` |
| Categories | Developer Tools; second: Productivity |
| Price | Free, no purchases in the app |
| Privacy policy's address | https://hegemon.semenov.ai/privacy (`relay/privacy.go`; it opens once the relay is deployed) |
| Support address | [a page or an email that's answered]; obligatory |
| Marketing address | https://hegemon.semenov.ai, optional |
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

PNG or JPEG without transparency, 1 to 10 for each size and language: iPhone 6.9" (1320 × 2868), iPad 13" (2064 × 2752). Smaller ones Apple makes itself. **Take them from the example**: made-up projects, nobody's data (`ExampleLook` with `TOWER_SHOTS`, `docs/example.md`). In this order:

1. the chat with a question and its buttons, 2. the list of projects, 3. a task's page with its report, 4. the changed code, 5. the inbox, 6. a permission request.

The bar "Example" is on them; for the card that's honest and may stay.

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
