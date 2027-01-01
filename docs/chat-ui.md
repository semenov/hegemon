# The chat's screen: bar, panel, composer, replies, answers, scrolling

## Where the code is

`ChatView.swift` was 2790 lines until Dec 24; it was split so that tasks going side by side seldom meet in one file.
Put new things in the file of their topic, not back into ChatView or Composer. In `ios/Lunokod/Views`:

- `ChatView`: the conversation's layout and its scrolling, the screen's sheets and alerts. `ChatScroll`: `staysAbove`, `ScrollGeo`, `KeepsPlace`, `ChatEnd` (goes along with an answer), `DownArrow`, `NoScrollToTop`. `Written`: an answer written on at its end. `Model/ChatHold`: how the place is kept while the agent works by itself.
- `ChatBar`: the name's capsule, the ring's button, the session panel's actions (an extension of `ChatView`).
- `ChatRows`: `ItemRow` and the rows: your bubble, thinking, notices, the answer's footer, the working line, times. `SessionBreaks`:
  a new session, a compact, the earlier history. `AskCard`: questions and permissions. Tool cards: `ToolViews`; answers' text: `Markdown`.
- `Model/Confirmed`: an answer to a request, Stop, a background task's Stop, another model (hgm-ftvwsn, Dec 31). **What the computer hasn't confirmed isn't shown as done**: till then a permission allowed without a connection stood
  as "Allowed" while the agent waited on, and the error was thrown away. The card says "Sending the answer…" until the request's item comes changed (`ChatModel.answering`); not sent: the reason on the card and its buttons again. A second answer
  isn't applied twice, the server passes over a request that's no longer open (`answer`, `answerHeld`). Stop turns into a spinner, the picked model's name is faint until it's taken; what fails is said in an alert over whatever is on the screen.
  A new call from the chat doesn't get a `try?` where the user has pressed something. Checked by `ConfirmedTests`, and on the screen by `AnswerCut` with `tools/answer-cut.sh`.
- `AgentTalk`: what agents write to each other: one folded card, never as words to the user (`docs/other-projects.md`, Work for one another). A new kind of message by an agent goes there, not into the user's bubble. News of the tasks: `NewsCard` (`docs/project-chat.md`, News that are seen).
- `Composer`: the box, the field, the keyboard, sending. Its extensions: `ComposerAttachments` (the plus, pictures, files, secrets),
  `ComposerModels` (the model's button; its panel is `ModelSheet`), `ComposerDictation` (the mic). `Drafts`: unsent text. `Keyboard`: `hideKeyboard`, the
  keyboard's curves, `MacKeys`. State stays in `Composer` itself, not private when an extension uses it.
- `SessionSheet`: the session panel, its cost, `ContextLevel`. `UsageSheet`: the limits' ring, `Meter`; the limits' bars are `LimitBar` in `UsageView`. `Agents`: the agents' panel over the list and their half of the one screen with the usage (`UsageView`).
- `Chrome`: glass, `readable`, the Mac's header and close button. `Buttons`: button styles.

## Features

- The chat's bar on the phone (the user asked, after Telegram): the name in a glass capsule with
  a second line, the agent, its model and the context's size, colored by its level (`AgentLine`, below); top right a
  round button, `LimitRing`, the 5-hour limit's ring with the percent inside. The name opens the
  session panel without the limits, the ring only the limits (`SessionSheet.Part`). The Mac's header is the same since Dec 10. The context is colored by `ContextLevel` from its size in tokens, not
  its share of the window: green under 100k, blue to 250k, yellow to 500k, red above, because
  every step re-reads the whole context (from the cache, at 5% of the input price on Opus 5.5,
  which has no long-context price tier), so a step's cost to the limits grows with the size.
  The thresholds are our judgement, not Anthropic's. The 5-hour limit: the color of its forecast (`docs/token-usage.md`, The same limits elsewhere), without one mint, yellow from 50%,
  pink from 80%. The ring is over the list too, with "used" beside it (`docs/settings.md`). A window whose
  `resetsAt` has passed shows no number anywhere ("—", "Has reset, not measured since"):
  always read limits through `AppStore.windows(_:at:)`, and the number through `known`.
- **No connection** is said in an open chat too (hgm-dp6wnw): the capsule's second line is then `Trouble.title`, in the attention color, and a chat that isn't here yet has the list's note
  (`ChatComes`) for a spinner that never ended. Only once `AppStore.patience` is over, so a short break changes nothing. Android had both.
- Which agent and model work in the chat, and whose limit the ring is (hgm-vs5vka; the user asked, Dec 24: with several agents it was
  only in "Message Claude" and behind a tap). Always in the capsule's second line, "Codex · GPT-6.3 Astra · 131k", and only these, during an
  answer too (hgm-c5v2m8; the user, the same day): "Working…" in the tokens' place made the capsule jump in width, and the chat's end says it; the
  background timer went with it (`BackgroundLines`, the session panel and the list have it). VoiceOver still hears both. The model is
  lavender (`Theme.codeText`) and medium weight, the agent grey, the tokens mint under 100k, then blue, yellow, red (hgm-xf27na; the user picked it from four drafts,
  `tools/capsule-color-drafts`): all grey read badly, and a mint model ran into the green tokens. So the model never gets a color the tokens can have. Mint
  in place of `ContextLevel`'s green is only here, the user's wish ("a nicer green"); the session panel's meter keeps the green. Until the size is known (a new chat, another agent just taken) the line ends with the model (hgm-cufjsm; the user: "new context" made the capsule much wider, and a dash was turned down, "it won't be clear what it is"); VoiceOver still says "new context". What doesn't fit gives way (`ViewThatFits`): the end of the
  model's name (the level isn't here since Dec 25, it's on the box's button and in the session panel); never the agent. The ring had the agent's name on a plate too, for a few hours: said twice it was odd (the user). The ring is always of
  the agent named in the line, Antigravity's Claude too (Google's limit).
  The place was our choice, of four drafts (`tools/chat-agent-drafts`): the agent beside the ring took the
  name's room, a strip under the bar and a line over the box took the chat's.
  In the list the model is named ("Gemini Neon", not "Antigravity": the user, Dec 25), and only where its agent isn't the one new projects start on (`ChatRow.modelTag`): in every row it was noise,
  and the user didn't take it for all. Without the level, for room (our choice). The project's name comes first: the model is cut, and gone where under 44 pt is left; counters and the time stay whole.
  A model the list doesn't know leaves the agent's name (`Models.known`). VoiceOver says both, the hidden one too. `ListModels`, `tools/stage-list.py`.
  The model changes from the capsule too: the session panel's first row, Model, opens the composer's panel (`ModelSheet`);
  on the Mac it was the only way until Dec 31, now the box has the name too. `ChatAgent` (UI test) goes through it. A new simulator doesn't connect until its question about notifications is answered: run any UI test on it once.
- The pill opens the session panel, `SessionSheet` (the user wanted it more serious than a
  system menu): the model, meters for the context (ticks at the level boundaries, a note per
  level), the 5-hour and the weekly limit with when they reset, Compact (sends `/compact`) and
  Start fresh (confirmed; `POST /api/chats/:id/reset`: a new Claude session in `meta.session`,
  a `fresh` item, and the history above it folds as above a compact: "Earlier conversation · N",
  the snapshot starts there too; the user asked). A `/clear` typed in the chat is followed too.
  Older "New session" notices became `fresh` items at startup (`backfillFresh`). What the session has cost
  (`tallySession`, the user asked, Dec 10): the answers' own costs since the last `fresh` item,
  through compacts (a compact goes on in the same session, and its summary was paid for), not
  reset by a model switch or a restart; `meta.session_cost|turns|since`, recounted when a turn or
  a fresh item is put and at startup. The panel's "This session" (≈ and "at API prices" for
  Claude, whose subscription pays; real money for OpenCode where it went through OpenRouter, until Dec 31); each `fresh` item keeps what the
  session above it cost (`cost_usd`, `turns`), shown under "New session". `TestTallySession`. Where the numbers
  come from: the context from Claude's last message usage, the window from the result's
  `contextWindow` (remembered per model; at startup the context is read from Claude's
  transcript, `backend/context.go`), the limits from `rate_limit_event` (kept in `limits.json`
  across restarts).
- Unsent text (`Views/Drafts.swift`; the user asked, Dec 11): what's typed in a composer
  is kept per chat (`new:<project>` for a new chat) in UserDefaults on every change, put back
  when the chat opens, cleared on send. Pictures, files and secrets stay too since Dec 25 (`Enclosed`), but only in memory, till
  the app is closed: a secret isn't written on the phone. `Drafts.take` empties a box from outside, `Drafts.send` puts it all back if sending failed. `DraftKeeps` checks it
  (`TEST_RUNNER_LUNOKOD_PROJECT=<the chat's name>`).
- **Not sent** (hgm-v4d2nd, Dec 31: a message that couldn't go went off with the screen, the draft long cleared). What you've written is never lost without your word:
  - A message to an open chat is in `Outbox` (`Model/Outbox.swift`) from the tap on Send until the computer has it: by its event, the whole chat, or the answer to the request. In memory and on the disk, `outbox/<client_id>/` in Application Support
    (`message.json`, the pictures, the files; not in the backup), so it outlives the screen, the `ChatModel` and the app. The chat shows it, its line in the list says "Your message wasn't sent".
  - Under one that failed: **Send again**, always the same `client_id`, and it goes to the chat's end; Remove, which asks. What failed only for want of a connection says "No connection. It will go by itself", and does for 10 minutes (`docs/bad-network.md`); later the words may be out of date.
  - One that was on its way when the app was closed goes on by itself if it's all there and not older than that, else it comes back as not sent: the chat takes it away if it did get there. If the chat has been compacted since, Send again does (the computer says it has it, and the chat is asked for whole).
  - **A secret's value isn't written on the phone.** After a new start such a message says so and has "Back to the field" in place of Send again; so has one whose file wasn't written in time.
  - The computer has it, but its agent didn't get it (`u-…`, `failed`): Send again too, only the words go, the rest is there (`backend/send_again.go`). No Remove: it's in the chat's history.
  - The first message of a project, a topic or the general chat goes back into its box with what was attached, as with a task's and a comment's (`Drafts.send`). The text of one under way is kept beside (`composerGoing`) and is in the box again if the app is closed meanwhile; pictures and files then aren't.
    Its `client_id` stays while the same is sent (`Drafts.clientID`): else a lost answer made a second chat. Left by Back while it's sent: the screen you're on stays (`DraftChatView.start`; it crashed).
    Closed on the way, the app has only the words, not what was attached: the same words with nothing attached go under the same ID for a day. Answers too (`SameAgain`).
  - Around each of these iOS is asked for time in the background (`Behind.finish`), some 30 s: Send and lock at once. `LostTests`, UI test `NotSent`.
- **Take back** (hgm-x3bx4b, Dec 31): beside "Queued, … will read it next", for a message its agent hasn't read. It leaves the chat and is in the box again, before what's typed there, with pictures, files and secrets (`Model/TakeBack.swift`).
  - The computer says which (`takeable`): one of the user's own to an agent already at work. Not the one an answer begins with, an answer to a question (that has closed it), a command, or a word in a task's talk. By agent: `docs/engines.md`, Queued messages.
  - Read meanwhile: "… has read it already", and nothing changes. The connection breaks: asked again till there's a yes or no, else the words might be nowhere.
  - While one dictates it stands before what's being said (`Splice.precede`): what's heard is put into the text as it was when the dictation began.
  - What was attached is taken from memory (`Outbox.recent`, the last five), else fetched from the computer *before* the message is taken back. A secret is only in memory: sent from another device or before a new start, the button isn't there.
  - In the caption's own line: a row of its own would move the chat as it comes and goes. Not on Android yet.
- **Replying to a place** (hgm-erupkf, Dec 31, `Views/Quotes.swift`): "Reply" ("Ответить") in the menu of selected text, before "Discuss separately", in answers, your own messages, code blocks and tables. What was selected stands over the text in the
  box, with a cross, several one under another, and the keyboard opens. It goes as an ordinary message: lines with `> `, your words below; the bubble shows the quotes with a bar (a tap opens a long one), the list's preview skips them (`afterQuotes`).
  - **The draft is that very text**, so a quote is kept, put back after a failure and sent again by what was there before;
    `Quote.split` takes the quotes off its beginning, and only if `Quote.join` gives the same text back. A draft changed from outside goes through `Drafts.quote` / `Quote.together`, not by joining strings.
  - Where a reply goes is `\.replyBox` in the environment, the key of the box on that screen; nil where there's none (an agent that isn't signed in, a cancelled task), and then there's no "Reply". A task's conversation has no box: the quote goes into the one on the task's page, which opens.
  - A quote alone isn't sent: it needs words or something attached.
  - `QuoteTests`; in the simulator the UI test `Replies` (its variables are at its top).
- **One box everywhere a message is written** (the user, Dec 25: "why does a task have a different input from the chat's?"): the chat, a new
  project, a task's page, a task's session all use `Composer` whole. There was an `attachable` switch that hid the plus for tasks; don't bring one back.
  Not it, on purpose: a question card's "Something else…" (`AskCard`; the agents' question tools take only a text back, the chat's own box is right below), and the
  fields for a name, a search, digits, an email. A new task and a change to one have no field at all: both are said in the chat (`docs/project-chat.md`).
- Task numbers in the composer's field are violet (`Views/FieldKeys.swift`; the user asked, Dec 24): only the color, no
  diamond, and only those of tasks that exist (`AppStore.knowsTask`; others are asked of the Mac, `lookUpTasks`), so a mistyped
  one shows. The color is TextKit 2's rendering attribute, set in `renderingAttributesValidator` of the field's own text view:
  never in the text, so copying, undo, autocorrection and what's typed next don't know of it. `invalidateRenderingAttributes`
  wipes the colors and the validator isn't asked again for a paragraph already laid out: `paint` puts them itself, and redraws the
  views inside (a `setNeedsDisplay` on the text view does nothing). The modifier goes after the field's accessibility
  identifier, or the identifier lands on its view too. Touching `UITextView.layoutManager` would turn TextKit 2 off, and the colors.
  While dictating, the text around the new words has them too (`DictationText.dim`). `FieldKeys` in the UI tests checks it by pixels.
- Quick replies (`backend/replies.go`, `Views/QuickReplies.swift`; the user asked, Dec 18:
  Claude's closing questions took typing): Claude gets `--append-system-prompt repliesPrompt`,
  so a message ending with a question that takes a short answer ends with a list whose items start
  with an arrow, `- → Yes, restart it` (the user picked it, Dec 22, over a plain list, which can't be
  told from an ordinary one, and a line in italics: the same chat is read in Claude's own clients,
  where the ```` ```replies ```` block used until then was an ugly code box; old chats still have
  it and it's still read; `splitReplies` and `QuickReplies.split` are the same parser). The apps hide the list (`MarkdownView`, also while it streams, and
  in the copied answer). The answer's last paragraph, the question, is set apart
  (`QuestionBlock`: medium, 17 pt, a little above the text (19 semibold was too big and bold), the gradient bar beside it) until the next message, then it's ordinary text again (`isLastWord`; the user asked, Dec 22: old questions got in the way), and while that answer is the
  chat's last word and Claude is idle the lines are buttons under it (`ChatModel.repliesLive`; the
  last word means no message of yours, answer or new session after it: task cards, notices and
  background tasks' ends may come below and the buttons stay in their place, the user asked, Dec 24, when a
  finished task's card had taken them away; a permission request after it hides them until it's answered):
  gradient-filled with dark text, one per row on the right, like your messages (two in a row and one under looked uneven) (the user picked a draft with outlined pills, then asked for
  bright ones, found them too bright, saw three calmer tones and kept these; a card and bubble-style drafts lost; `-demoQuestion YES [-questionStyle 1|2|3]`).
  A tap sends the line. A request to do something and report back
  gets the same (the user asked), but only for what they alone can do ("sign in to the site": "Done, signed in"): the examples "install it and try", "It works", "Still broken" went on Dec 29, since they taught the agents to hand out checks (`docs/instructions.md`, Who checks). The prompt asks for the question or
  request last, right before the replies (once a remark came after it and got set apart); a "?"
  check was tried and dropped, since requests have none. When the last block isn't a paragraph
  the buttons go under the answer alone.
  **A question stays until it's answered** (`backend/open_question.go`, `Views/QuestionCard.swift`; hgm-cdvnxa, the user, Dec 26: news came into the chat while they were about to press, and the buttons hid, came back with other words, went for good). Since then
  the buttons aren't the last message's: the server keeps the open questions (`ChatMeta.questions`, five at most). `isLastWord` / `repliesLive` hold only for a server without `holds`.
  - **Where it's asked it stands, a card in the feed**, and all of them in the inbox (hgm-bhm8v2, Dec 27, the user's choice; `docs/inbox.md`). From Dec 26 to 27 it was a card pinned over the field that said its words again when they were scrolled away: "looks crooked", twice, and it had cost three tasks. Don't bring it back.
    The "Questions N" button below says that one is open when the card is out of sight. A tap within 0.6 s of the buttons coming doesn't count: it was meant for what was there before.
  - The replies (`CardReply`, `ReplyGrid`; hgm-vx2fx7): dark, all alike, the gradient only a thin edge. One row if each fits in a line; two or three that don't, side by side in two lines; four, two by two; longer ones one under another. Never two and one under.
    With an old server they're still the bright ones the user picked on Dec 18.
  - **No `ViewThatFits` in the card, nor in anything that stands in the chat's bottom inset** (hgm-cwsswm, the user, Dec 26: "with the card open the chat's scroll begins to lag wildly"): with it each change of a text in the chat cost 0.75 s of the main thread inside SwiftUI's graph. `ReplyGrid` decides by itself. How it was found: `docs/testing.md`.
    The Files button had one again (Dec 29, 04:17), and that morning the iPhone (27.2.1) froze for good four times, as an answer came and as a chat was opened (hgm-gc4zcs): the main thread went round inside one frame's layout, the chat's hosting view asking for its
    layout again from within it (`beginNextUpdate → graphDidChange → setNeedsLayout`), none of our rows or texts drawn or measured. Taken out: the button is an icon alone while questions wait. The phone's own log has it before and after, in the same chat: with it frames of 731–764 ms once a second (the very sign of the first time, 736) and one of 60 s at 100 % of the main thread; in the first ten minutes without it 23 ms at the most and no hang.
    The freeze itself was never made to happen elsewhere: chats opened again and again, long answers with questions, all passed with the old button in the simulator, iOS 26.5 and 27.3. So the last step, from 0.7 s a second to never ending, is a conclusion. If it freezes again: `grep -A60 'hang:' probe.log`.
  - News of tasks, other projects, tasks' questions, programs: none touches it. The same question again (its text, or the same replies, `sameReplies`) isn't a second one. A different one is a card of its own.
  - It goes: by its button (`answers`: only that one goes; if it isn't the last thing said, the agent is told which question it was, and the bubble has it above, `Item.re`); by any typed words (`shown`: the one they had before them. Whether that was an answer only the
    agent can tell, so it's told to ask again if not); by the cross (`POST …/question`; the agent hears of it with the next message); answered in its task (settled.go); by a new session; or the agent takes it back, `lunokod task unask [q3] "<why>"`, when the news made it pointless.
    The reason is a must and stands in the chat, "The chat took its question back: …": without it GPT-6 Luna took back a question in every second run only because the news were about something else; with it, none in four.
  - The note with the news used to say "ask it again at the end": that was the asking over and over. With a question held it says the opposite (`questionsWord`, put in by `withQuestions` as the message is sent). The old sentence stays for questions without ready answers, which nobody but the agent knows of.
  - Chats from before: the last unanswered question comes back once at the start, if news alone came after it (`backfillQuestions`, three days back). An older app sends its button as plain text: known by the text. Tasks' own sessions have none of this, their questions have a place of their own.
  - `TestQuestion…`, probe `held`; look: `tools/stage-questions.py`, `QuestionStays`.
  **The question says by itself what it's about** (`wholePrompt`, a part of `repliesPrompt`; hgm-jygq9j, the user, Dec 27: questions are to be asked "in full, not just do it, yes, no, so that the question holds the gist of the question"): in the card it stands without
  its message, and may be answered when the chat is long at something else. So the last paragraph names the thing and what is proposed; an option goes by what it does, not its number. One place for every chat, HQ, topics and the agents' own question tools; a task's question has it in `blockedWords`.
  - It goes before the rule on the list: at the end of the paragraph, after the list's format, Haiku and DeepSeek mostly passed it over. Longer wordings with more examples did no better (four runs each of two).
  - Before, on the cheap models: "Дописать?", "Берём первый способ?", "Ничего не менял." with buttons under it. After: "Добавить в README.md раздел «Тесты» с командой `python3 test_app.py`?". Not a hundred percent: "Какой вариант берём?" still comes
    now and then, and GPT-6 Luna, told by the user "ask if we take it", goes on asking "Берём его?", with its buttons saying what. The dear models weren't tried.
  - Chats already going hear of it once by `promptRev` 31 (`wholeNote`); tried with a chat on Haiku and one on Codex begun under the older server. `TestWholeTold`; live `LUNOKOD_PARITY_ONLY=whole-fix,whole-ways,whole-pick,whole-offer,whole-try,whole-card,whole-task`: read the questions in `result.txt`, the check looks only for a word that has to be there.
  **Answered in the task meanwhile** (`backend/settled.go`, `Item.settled`; hgm-jw4c25, the user, Dec 25, came from a task they had just answered and saw the chat ask the same): the buttons stay in their place, gray, not tappable, with
  "Answered in the task" under them. Which question it was is told in `docs/project-chat.md`, "The same question in two places". Look: `SettledLook`.
  `splitReplies` keeps it out of the list's preview and pushes. OpenCode's chats have them since
  Dec 24, through the session's instructions (`docs/opencode.md`). Claude Code records the
  system prompt with a conversation's first request and resumes with that record until a compact,
  so a changed `--append-system-prompt` doesn't reach old chats: `promptRev` and `repliesNote`
  send the change once before their next message. `TestSplitReplies`, `TestSplitArrows`; `QuickReply` taps one
  (`TEST_RUNNER_LUNOKOD_CHAT=<a chat whose last answer has them>`; it can be a chat file written by hand,
  with a `task` item after the `turn`, and a `claude` that only sleeps first in the scratch server's PATH).

- Names of commands (the user asked, Dec 24: rows of "Run a command" looked poor). A Bash card's title is
  Claude's `description`, an optional field: Opus 5.6 left it out in 92% of the commands in tasks' sessions
  on Dec 23-24. `stepsPrompt` (`backend/command_title.go`, `promptRev` 8) asks for it always, in the user's
  language: on two tasks with real Claude 0 of 9 commands had one with the old prompt, 7 of 7 with the new,
  4 of 4 in an old session after the note. For the rest, old ones too, the server names the command from what
  it runs (`commandTitle`: "Edit chat.go with a script, run tests"; the one or two steps that matter most, no
  model), in the item's `title`, made anew at each start and never for a command with a description. Of 5319
  real commands about 40 stay unnamed: the card then shows the command itself, in the code font. The status
  line and the list say the same (`toolActivity`). A permission question never uses a made-up name: a
  guess mustn't stand for what is being allowed. The second line is the command without its leading `cd` and
  comments (`ToolInfo.core`), all of it by a tap. `TestCommandTitle`, `FuzzCommandTitle`, `StepNames`.
  To count the share again: Bash items in `chats/*.json` and `rooms/*.json` with an empty `input.description`.

- Pictures pasted into the composer (`Views/PasteImages.swift`; the user asked, Dec 18): the
  TextField's UITextView pastes text only and offers no Paste for a picture alone, so its
  `paste:` and `canPerformAction` are swapped once at launch for every editable UITextView; with
  pictures on the clipboard Paste posts them and the focused `Composer` attaches them (up to 4),
  otherwise the original runs. Cmd-V on the Mac too. `PasteImage` checks a picture and plain text
  (no server needed).
- What's typed stays as typed (`Views/PlainTyping.swift`, Dec 31): the system's dashes for "--" and curly quotes broke commands.
  SwiftUI has no modifier for them, so every editable UITextView and UITextField turns both off in its `becomeFirstResponder`,
  swapped once at launch as Paste is; a new field needs nothing. Autocorrection is left on. `PlainTyping` in the UI tests taps
  the keyboard's keys (no server): `typeText`, and `insertText` in code, are never replaced, so they prove nothing. On the Mac
  a small Catalyst program sent key events (`CGEventCreateKeyboardEvent` to the NSWindow's `sendEvent:`): "--b" came out "—b" before.
- The composer at rest (one row) has 44 pt buttons, 36 with the keyboard up, and while it's empty
  no Send: the mic is alone at the right edge, easier to hit (`showSend`; the user asked, Dec 22),
  in the gradient (`micBright`) until there's something to send.
  Focus, text, dictation, or Claude working (Stop) bring it in, and the mic moves left.
  **With only a picture or a file, no text, the mic stays at the edge**, bright, and Send comes in on its left, outlined (`micLast`; hgm-s2daud, Dec 25): Send took
  the mic's place, and the user sent pictures without the words they were about to dictate, more than once. The rule behind it: Send never comes to where the mic just was.
  So if the mic was not alone when the picture came (Claude working, the keyboard up), it stays on the left as it was, and Claude starting or ending a turn doesn't swap them (`micAlone`).
  Dictating and with text the order is the usual one; that puts Send under the finger that tapped the mic, so neither button takes a tap for the first 0.7 s (`justBegan`). After Stop with
  nothing heard the mic stays where Stop was; after the cross it goes back to the edge. `PictureThenWords` checks all of it.
- **The model is picked without the keyboard** (the user, Dec 31, hgm-7uhv3f: they hardly type, and it took a tap into the field first): at rest its name stands before the mic, `+  Message        Opus 5.6 ⌄   (mic)`; a tap opens `ModelSheet`,
  the box stays closed. Against tightness the agent's name went out of the placeholder (it was "Message Claude"). Not on a line above the box: the user was against it. No level here, it's in the panel; no plate.
  What fits is measured (`modelAtRest`): first the words give way ("Queue a message" → "Queue"), then the name (`Models.short`: "DeepSeek Flash" → "Flash"), the button never goes. The field keeps 72 pt; the mic is 12 pt away from the button's area.
  One button for both places, over the box: the rows hold only empty places for it, where they are is counted (`modelPlace`; why not asked: The box under the chat, below), and it goes between them with the box; its name has the same width in both (`ModelFace`), so nothing is cut on the way.
  Without `geometryGroup` its name flew out of its plate, down and sideways, while the keyboard moved (seen frame by frame).
  A task's page and comments have no model of their own in the box, so no button. `ModelAtRest` checks it.
- A new project opens on the phone with the keyboard closed, so that mic can be hit at once (the user
  asked, Dec 22); a tap on the field opens it. A project's first chat, the iPad and the Mac still
  start in the field (`DraftChatView.autofocus`; not asked about). `NewProject` checks it.
- The composer's plus opens `AttachSheet` (the user wanted it more serious than a system menu, with
  the latest photos right there): a strip of the last 40 library photos (tap to pick, numbered in
  order, up to 4 per message), Files, Photos (the system picker) and Camera; press and hold a photo to see it whole only while the finger is down (`PeekArea`/`PeekOverlay`, UIKit over the window; the user didn't want a context menu). The panel goes
  first, then the picker it asked for opens (`afterAttach`, one sheet at a time).
- Going over to another agent is asked in `SwitchSheet`, a panel from the bottom (Dec 25, hgm-m3hxqm): from whom to whom, a line each for what the new one gets, the tasks, whose limit or money it takes, then Cancel and Switch.
  Since Dec 31 it comes only when there's a reason (`docs/engines.md`, What's asked before a switch) and says only that. The models' button has "…" when a question follows ("Switch to Codex…"; within the same agent or for a task it's "Next"), without one it switches at once.
  Closing the panel with a question unanswered takes nothing.
  Before it was a `confirmationDialog`: since iOS 26 that's a popover with an arrow to the view it hangs on and no Cancel, and from a menu's item
  the arrow points at nothing, the menu has gone ("it looks like a broken app", the user). Now there's no `confirmationDialog` anywhere (the next point).
  What it shows is taken when it opens (`SwitchAsk`), so it doesn't change under the finger. No cross on the Mac (`closes: false`): Cancel has Escape, Switch has Return.
  On the Mac a sheet ignores `.height` detents and is of one size, so a short panel has an empty third below: `.presentationSizing(.fitted)` with a width fits it (here only; the other panels there are as they were).
- **A question before something that's hard to undo is `asks`** (`Views/Asks.swift`; hgm-jqv2mv, Dec 27): a window in the middle of the screen, what will happen, Cancel and the action in red, as cancelling a task (`TaskCancel`, with its field for
  the reason). **Never `confirmationDialog`**, not from a button that stays on the screen either, as was held before: hung on a settings row its arrow pointed at the line between two rows and it covered the ones beside ("crooked, one can't tell
  what the arrow points at", the user). Removing dictation, a device, voice input, the server; forgetting the computer, signing out, a new session, deleting a chat, project or topic, restarting the server while agents work.
  Its text is plain: an alert shows no code font, so a command goes in quotes. `AsksLook` goes over them on the iPhone and the iPad, `tools/vm.sh test app server` over the Mac's own.
- **The model and its effort** are picked in `ModelSheet`, a panel from the bottom (the user, Dec 25, hgm-umwx5z: "not a menu, a thing that comes up from below"), the same from the composer's button ("Opus 5.6 · High"), New, the session panel, the
  settings and "Who does it"; no menu of models is left. What's picked takes effect **once, when the panel closes**, however it does (Done, a swipe, a tap above): each change would leave a notice in the chat and go to its tasks. Another agent is only
  by "Switch to …" and the question, which comes as the second page of the same panel (`SwitchQuestion`; two sheets in a row looked odd), Cancel there leads back. The list's height is set when it opens and stays, so the agents don't
  move under the finger; the levels take their room from the list, which then scrolls the picked row back into view. Over five levels the font is smaller (`Segments`). Only the levels the model has are shown; none, no row. Level names stay English, as in the agents.
  The card "Who does it" (Dec 25, hgm-e5mkqf; with the level in it the note was squeezed into four short lines, "crooked", the user): the title and the model on one line, the note under them over the whole width, a line or two.
  A name too long for that line stands whole under the title (`ViewThatFits`), as the model does in the settings; never cut, never beside a note. `TaskEngine/testLooks`, `tools/stage-doer.py`.
- **A picture from the internet in an answer waits for a tap** (hgm-jbhfj2, Dec 25): a card with its site's name, cut at the start, as the end says whose it is. The phone used to fetch it by itself, and an address can carry out what an agent
  has read, past all sandboxes. `Net/WebPicture.swift`: 20 MB and 100 megapixels at most, no cookies, unpacked to 4096 px; a tapped one comes by itself until the app is closed. The computer's own pictures show at once.
- **A picture in an answer or a step's card is unpacked no bigger than its place** (`Model/ShownPicture.swift`; hgm-6w4qdk, Dec 31): one of a phone's screen whole is 12 MB, and they were all kept while the chat was open. The whole one is unpacked
  when it's opened, and let go of when its page closes. Its bytes (24 MB a chat) and the small ones (32 MB) stay at hand, the latest used. They are unpacked one at a time: all at once took 246 MB for a moment.
  At a memory warning both go, and in the chat what isn't on the screen: its place stays, by the size it had (what's read mustn't move), and it's asked for again when it's scrolled to. So the layout goes by `size`, never by `small`.
  Save takes the whole one or says that it hasn't come. 24 big pictures read through, the simulator: 423 MB before, 69 after, 96 at the most (`tools/pictures-memory.sh`; the number after its warning has lldb's own memory in it, look at what the server is asked for again).
- **The user's own pictures in the chat are sharp** (`SentPicture`, `ChatModel.sentPicture`; hgm-w2fdm4, Jan 1): `thumb` (240 px, a phone's screenshot 110 wide in it) is there at once, then in its place, 88 pt, the one of 800 px by
  `image?…&small=1`. Of a message still on its way, the attached one itself. Kept in Caches (`KeptPictures`, 60 MB for each computer), so it comes once; without a connection never seen ones stay soft.
- The picture viewer (`ImageViewer`) closes with a swipe down or up. Down is the system's zoom
  transition's own gesture; it has none for up, so `ZoomView.lift` is ours (the user asked,
  Dec 20): the picture follows the finger, and past 120 pt or with a flick `dismiss()` takes it
  to its thumbnail. Not while zoomed in: there a drag pans. `ViewerGestures` drives both.

- Files linked in answers (`[name](path)`): a text opens in `PaperText` (MacFiles.swift), the rest in Quick Look, which for `.go` and most code has only a name and a size (hgm-g6r5b5, Dec 31).
  Code is in the files' own `CodeView`; Markdown looks as answers do, with soft line breaks (`MD.parse(softBreaks:)`; answers keep theirs, Claude puts them there on purpose), `</>` shows it as it's written.
  - A line in the link (`:12`, `:12-20`, `#L12`; `LinkTarget.lines`): it's a quarter down the screen and lit; Markdown and a page (`.html`) open as source then.
  - Left to Quick Look: what it draws (`PaperText.drawn`: html, svg, csv...), over 4 MB, not UTF-8.
  - Not `FilePage` itself: the link may lead out of the project, or into a task's copy; the server sends such a file whole, and only what's linked. So no git marks and no "Write about it" here.
  From a task's report or question too (Dec 24, hgm-mu5h7p): `GET /api/tasks/:id/file?src=` (`sendTaskFile`, sendfile.go) looks in the
  task store, so also for tasks long done; only what the report, the question or the text (if an agent wrote it) links. A relative path is from the
  project's folder. The task may have worked in a copy another has by now: `reportFile` takes a path in a copy as the same file
  in the project, unless the copy is still on the task's branch. `QuestionBlock` draws a question with a link as `RichText`: a SwiftUI
  `Text` can't open a Mac file.
  Pictures there, `![alt](path)`, are shown as in answers (Dec 24, hgm-nsdz8n; before it every one was "Not available here"):
  `GET /api/tasks/:id/picture?src=` (`sendTaskPicture`, pictures.go). `writeTask` keeps a copy as the text is saved, in `images/task-<id>`,
  as the copy of the project or `/tmp` it was made in goes away; the copy goes by the text too, so the next question can show a
  new picture at the same path. Any view with a task's Markdown needs `.taskFiles(chat, id, in: text)` (MacFiles.swift): links and
  pictures both.
- **How a path is written in a link or a picture** (hgm-pstjwn, Dec 31): `[a](path)` with spaces, brackets, %20, `<...>`, a backslash before a space. Agents write a bare space, though it's no Markdown,
  and the state folder has one ("Application Support"): such pictures were "This picture isn't in the task". One rule in three places, `backend/link_target.go`, `LinkTarget.swift`, `LinkTarget.kt`:
  first as CommonMark has it, else up to the bracket that closes the link, if that looks like a path. `protocol/links.json` holds the cases, all three tests read it: a change goes there first.
  The system's Markdown on the iPhone gets such a target as %20 (`LinkTarget.mended`), so any text goes through `LinkTarget.inline`, never `AttributedString(markdown:)` itself.
  While an answer types itself out, a link shows as one from its first letter (`ItemBox.wholeLink`): its brackets and path flashed.
  In the list's preview a link is its name (`summary`, chat.go).

## A turn the user didn't begin moves nothing

hgm-wchedc, the user, Dec 27: "I'm reading the messages, and some quiet message comes and is dealt with. The chat scrolls and thinking appears. Nothing at all should
scroll then", and: "Stop appears, the input changes during these quiet messages".

- **Whose turn it is** the server says: `ChatState.own` (`backend/own_turn.go`), true in a turn begun by the tasks' news, a program, another agent, HQ, a background command that ended or a
  restart. From the user's message on, queued too, it's theirs, also the turn after it. A sign-in and a switch of the agent count as the user's. One place for all four agents (`emitState`), looked at once at the
  turn's beginning. In the app `ChatState.works` (busy, and not its own) is what the "thinking" line, Stop, the field's words, the replies and the haptics go by; plain `busy` is for the rest (the list, "Start fresh").
- What it shows of such a turn: a mint dot on the capsule, which takes no room, and in the panel under the chat's name what it does, with Stop (`OwnTurn`, `session.stop`). Not in the field: that was the complaint.
- **What comes goes below what's on the screen**, at the very end of the chat too: the words, a task's card, a notice, a background command's line, a question's card. The "Questions" button comes into a place kept for it.
  Then the arrow down stands there, with a dot if it's a message or a card; it goes at the chat's end, or if what came has gone. Your own message, and the answer to it, are followed as before.
- How (`ChatHold.swift`): before a change from the computer that nobody waits for (`awaited`), `hold` is set in the same update as the change. With it the scroll's anchor is the top, nothing follows, the first rows laid out stay
  (`firstShown`), and 450 ms later `settle()` sees whether something is below. A chat that doesn't fill the screen stands at the bottom and
  would rise with each row, so the room above it becomes padding (`pad.lead`), until you send something or leave the chat.
- **No empty room under the last row, ever** (hgm-s4m3n2; the user, Dec 28: "sometimes it goes off like that, at the bottom a gap appeared right before my eyes"). What went away used to leave its room: the column's height was kept from
  below (`pad.floor`), all of it, with what's far above the screen. Every step of a task (`todos+`) set it anew, once a minute or more. Then a task's card somewhere above lost a line (its background command ended, a shorter title), the column got lower, the kept height
  didn't, and the whole chat went up by that much; several cards of one task, that much each. A hidden message wasn't the cause, it only came at the same time. Now nothing is kept from below. While the place is held at the chat's end, a
  row above the screen's end that gets lower or higher moves the scroll by as much (`ScrollGeo.grew(atEnd:)`), so what you read stands still, frame by frame. What really goes from the end (a background command's line) closes up at once.
  Not holding for the tasks at all, and leaving it to the scroll's `.bottom` anchor, didn't do: a little above the end (`follow` holds up to 100 pt) the chat moved.
- After more than a minute in the background nobody was reading: the chat goes to its end, as when it's opened (`Away`).
- The user's own switch to another agent counts as a message of theirs: the chat goes to its end, where the lines about it come (`justSwitched`, Dec 31). They're the only word of what went over since the panel before a switch is shown once.
- What SwiftUI does here, found on film: `defaultScrollAnchor(nil, for: .sizeChanges)` is the general anchor again, not none. A scroll geometry's `containerSize` is already without the insets. `.animation(_, value:)` for the arrow
  on the whole scroll view moved the rows too: it's on the arrow alone. The column needs `.geometryGroup()` under the padding, or its rows glide there one by one. A quiet turn's end took 8 pt though it draws nothing: `rows(of:)` leaves it out.

Checked by `tools/quiet-check.py` (`docs/testing.md`).

## Things that bit us (don't undo them)

- Composer and keyboard: the chat and draft screens `ignoresSafeArea(.keyboard)`; `Composer`
  lifts itself by `keyboard` from `keyboardWillChangeFrame`, animated with `.keyboardOpen`
  (fitted to the real keyboard) and `.keyboardClose` (the same curve reversed, which the user
  asked for). The state change must be in `DispatchQueue.main.async`: inside the keyboard's
  animation block UIKit takes it over. `typing` (two-row composer) changes in the same
  transaction, or it re-animates the position on another curve.
- No `.animation(value:)` around the composer on something that changes with the keyboard: it takes
  the whole box off the keyboard's curve. `showSend` had one (Dec 22), and the empty composer fell
  at once on closing; `focusShown` now goes off in the keyboard's transaction. The "Tasks" line above
  the composer shows it: the gap between them must stay the same in every frame.
- After dictation the box stays open, as high as its text (up to ten lines), with or without the keyboard, until
  the message is sent or the text is gone (`Composer.spoken`; the user asked, Dec 24: after Stop it shrank to one row,
  three lines of the text). `expanded` is `typing || spoken`: `typing` is the keyboard's. Typed text with the keyboard
  down still rests in one row, and so does a dictated one after the chat is opened again. `DictationStop` checks it.
- The chat's scroll follows the composer's height by itself, but not for a conversation that fitted the screen: its
  end went under the growing box and stayed there. `staysAbove` moves it, without an animation (the box is what moves).
  `visibleRect` of a scroll's geometry reaches under the box: subtract `contentInsets.bottom`.
- A field disabled with the focus gets it back by itself once enabled. Dictation disables the
  composer's: with a tap on it before the mic, the keyboard came up again 0.1 s after Send (the user,
  Dec 23; `focused = false` in `clear()` did nothing, it was false already). So `dictate()` gives the
  focus up itself, and `refocus` brings it back after Stop, the cross or an error, not after a send. The Mac
  is left as it was: its field stays ready after Send. `DictationSend` checks all the ways to send
  (it sends messages: a scratch server, with a `claude` that only sleeps first in PATH).
- A view removed with a transition fades where it was instead of moving with its parent: keep
  such views in the layout (the model's button in the composer: one view over the box, moved between two places).
- Answer prose is one UITextView (`RichText`) per run of prose blocks so selection spans
  paragraphs and lists; code, tables and quotes are separate views. Quotes are parsed
  recursively (`MD.Block.quote([Block])`). Bullets are a drawn `●`, so `PlainCopyTextView.copy`
  writes plain text ("• ", "1. ") and HTML (`Clipboard.render`) to the pasteboard.
  A selection can't span the separate views, so the answer's footer has a copy button (the user
  asked): the whole answer's prose items, your message to the footer, as Markdown
  (`answerMarkdown(endingAt:)`), code keeping its fences, so it pastes whole into another chat.
  A tap on `inline code` copies the whole span (the user couldn't select it: a long press picks
  one word, a path breaks at every slash): `.inlineCode` marks it in Prose, `PlainCopyTextView`
  flashes it mint with "Copied", as Telegram does with monospace. `CodeSelect` drives it
  A task's key alone in `code` is a link instead (`docs/task-store.md`, The task store).
  A known project's name as `#name` (or alone in `code`, 2+ chars, for older messages) is a project link (`Views/ProjectLinks.swift`, hgm-97ds7x): violet Exo 2 Medium with `#`, opens that project's chat or draft (pushes on the phone so Back returns, replaces the right pane in split view, closes open task pages/panels first).
  (`-demoTables YES -demoSelect YES`; `xcrun simctl pbpaste <sim>` shows what was copied).
- Models.swift uses explicit CodingKeys: a snake_case decoding strategy would rewrite the keys of
  tool-input dictionaries.
- The relay frame limit is 4 MB; Relay.swift decrypts each frame once (the nonce counter is
  strict).
- Times: a tool card shows how long it ran (`duration_ms`, counted on the Mac from the moment
  its input is complete; live after 3 s). Every message has its time under it (your bubble;
  the answer's footer: time · duration · cost; the cost is that answer's own, from the result's
  `model_usage_since_last_result`: `total_cost_usd` is the session's running total, restored on
  `--resume`; `fixTurnCosts` and `fixResumedCosts` redid the saved chats once), and a quiet day label ("Today", "Yesterday",
  a weekday, a date) sits above the first message of each day (`TimeStamp` in ChatRows.swift). Inside an answer,
  a step that ends a minute or more after the last time shown gets its end time under it. Times
  are always under what they belong to (the user asked for one place).
- Code colors (`Syntax.swift`): our own small tokenizer per language family, no grammars; unknown
  languages stay plain. Code is drawn by `CodeText` (a UITextView with an NSAttributedString),
  not a SwiftUI Text: building an AttributedString was ~10x slower (13 ms for 8 KB), and code that
  streams in is colored again every frame.
- Tables (`Views/Tables.swift`; the user picked A+B from three drafts, Dec 11: they were cut off
  with "…" in a sideways scroll, inline code bigger than the text): up to four columns a table
  fits the answer's width (`ColumnsLayout`: narrow columns take what they need, the rest share
  and wrap, never below their longest word); wider, or when its words don't fit, a card per row
  (the first cell its title, the others under it with their column's name). `-demoTables YES`
  (Debug) shows samples. Each cell is a text view like the prose's (`RichText(hugs:)`; the user
  asked, Dec 20: a SwiftUI Text can't be selected), so a selection stays in its cell, and a tap
  on `code` copies it. Parsed cells and their longest words are cached: a streaming table is
  drawn again at every step (`-demoStream YES` prints the step times, ~6 ms for 25 rows in the
  simulator). `TableSelect` drives it; a UI test that reads the clipboard itself hangs on iOS's
  paste question, so the shell reads it (`simctl pbpaste`).
- Thinking (`ThinkingRow`; changed Dec 24): its row shows Claude's own words, three lines and the rest by a
  tap, since they often say where the work is and used to hide behind "Thought for 0.0s". Without words there's
  a row, "Thought for 24s", only from 10 s; shorter ones aren't in `ChatModel.visible` at all, so tool cards
  keep their tight spacing. While it streams without words only the status line says "Thinking".

- Adding the earlier part above ("Earlier conversation", "Show earlier"): the scroll doesn't
  keep its bottom by itself (`defaultScrollAnchor(.bottom)` is only for the start), and
  scrolling to the old top item jerked (the user saw it). Now: no insert animation (`quiet`),
  and when the content height changes the offset moves by as much (`keep`, `ScrollGeo`).
  `scrollTo(y:)` counts from under the bar, the geometry's offset from the screen's top: add
  `contentInsets.top`. `CompactFold` checks nothing moves (by how many pixels, up to 2/3 of the part it compares).
  A picture in an answer comes from the Mac after that (64 pt, then up to 360): what was on screen went down 320 pt
  0.2 s after "Show earlier" (Dec 25). So while you read above, a row wholly above the screen that changes its height
  moves the offset by as much (`onHeightChange`), whenever it comes; one that's partly on screen grows down as before.
  Several pictures often come in one frame: each row then tells its new place, moved by the ones above it, and the one nearest the screen
  seemed to be on it and wasn't counted (320 pt again). So a row is judged by where it ended before (`ScrollGeo.grew`).
  A task's conversation (`TaskSession`) does all this too, and holds its first item while you read above (`holdTop`), as the chat; there "Show earlier" first shows what
  the phone has, and only then loads from the computer: one change at a time. `SessionEarlier`. A new list like these: the same parts of ChatScroll.swift.
- Every row is held to the column's width (`ColumnRow`; the user, Dec 25: "one frame in 3 seconds", only in this project's chat, and not always).
  Cards round their parts up to whole pixels and came out 0.33 pt wider than the column; the stack took that width and offered it
  to all rows, a task's card with a certain time on it ("22m") went over that too, and SwiftUI, which keeps few sizes per view, measured all the
  chat's texts again on each change: frames of 0.2–1 s while an answer streams or a task writes its steps. Now 0 texts and 67 ms at the most.
  Without its task cards this chat never got the third width; one that's cut by a compact or Start fresh is short anyway, and since the automatic compact
  doesn't cut (Dec 24) this chat always has all 120. `RichText` also keeps the sizes it measured, by width. A new stack of rows: put them in `ColumnRow`.
- The chat lays out its last 60 items (`ChatView.opening`; 120 until hgm-5r58pg), so each new one took the oldest away. While you read above, all moved up by its height: `top` holds the first one
  until you're back at the end (`ChatView.holdTop`), and then what's on screen is kept in place (`keep`). `ScrollStays`.

## Search in a chat

hgm-kbkvgr, Dec 31 (proposed by the project's chat; where and how was left to us). "Search" in the panel under the chat's name (`ChatSearch.swift`, a page of `TaskOver`, so beside the list on the Mac), topics and the general chat too; not a task's talk.

- **The computer searches** (`backend/chat_search.go`, `chat_search` in its `can`): all of the chat with its pages, by every word, ё as е, the latest first, 40 at a time. Only what's said by the user and to them, and other agents' letters: no steps, no thinking, no talk folded into a card, no news of the tasks
  (those have a search of their own). On this project's chat (31 pages) 0.2 s when there's little to find: a page is unpacked, but only its messages are parsed (`mayHave`), and without the chat's lock.
- **What's found opens on a page of its own** (`ChatPlace`), a piece of the conversation around it, with "Show earlier" and "Show later". Not in the chat: that lays out all its rows from some place to its end, so a message of last month would mean loading and laying out thousands; and its place and scroll stay as they were.
  (The inbox's way to a question, `goTo`, does go there in the chat: those are recent.)
- The piece is a `ChatModel` with `isPiece`: no events come to it, nothing in it is answered, sent again or discussed; a new thing in `ItemRow` that acts has to look at it.
- The words are marked in the found message only (`searchWords` in the environment, `UITextView.mark`: colors, no new layout). It comes to the message's beginning, or to the words when they're further down in a long one.
- `TestSearchInChat`; `ChatSearching` (UI, `tools/stage-search.py`); `TestSearchMeasure` on a copy of real chats.

## The box under the chat

**Nothing there may ask for its own layout**: no `ViewThatFits`, no `GeometryReader`, no anchors in preferences, in the composer, the buttons over it, a question's card. With such a view each change of a text anywhere in the chat, each
second of a counter too, goes through the layout of all the chat's rows inside SwiftUI: 240 to 780 ms of the main thread, with none of our rows drawn or measured. Count the places, or write a `Layout`. It has come three times:
- hgm-cwsswm (Dec 26) and hgm-gc4zcs (Dec 29): `ViewThatFits`, above.
- hgm-sewyq8 (Dec 31, the user: "the scroll in this chat has begun to lag again"): the model's name in the resting box (5327935, on the phone at 4:15; the first slow frame came at 4:16) took its place from `anchorPreference` in an `overlayPreferenceValue` with a
  `GeometryReader`. An anchor alone or a reader alone was harmless (52 and 49 ms); a view placed by an anchor inside a reader wasn't. On a copy of the chat: 760 to 836 ms once a second before, 48 to 84 at the most after, the same as without the button.
- The button lies in a strip of a constant height at the box's lower edge, a `geometryGroup`. Without the strip the name was unseen for 0.4 s while the keyboard went down (it was at its new place at once), in one as high as the box it jumped to the top first.
- The phone's own log: 284 to 297 ms once a second before, 41 ms at the most after.
- It shows only while the chat is free, its end is out of sight and something counts seconds in it: with an answer going the box is another one, and it was smooth. So a stand where the chat works all the time finds nothing.
- `tools/inset-check.py` (in `tools/test-app.sh`) stops these words there; a new file that stands under the chat goes into its list. `tools/scroll-check.py` measures on the screen (`docs/testing.md`).

## Going along with a long answer

hgm-ktk8y3, the user, Dec 28: "when an answer is very long, doesn't fit one screen and begins to scroll by new lines, it's as if it lags, it isn't smooth, it's jerky". Two causes, both measured (`tools/follow-check.py`, `docs/testing.md`):

- **Each frame did the whole answer anew**: parsed, built, set into the text view, measured, laid out, drawn; 14 to 17 ms a frame in the middle of a 4500-character answer, 20 to 30 at its end, 35 in a chat of 120 rows, where a phone has 8.
  And each portion from the computer (25 a second) redrew the whole chat, since the chat looks at every row's `item`. Now:
  - `Written` (in each `MarkdownView`) parses only what's after the last empty line outside a code block, and joins the parts of prose that no longer change; `UITextView.show` replaces only the text's end. `CodeText.write` does the same by lines, and colors
    the block as a whole once it's closed (HTML and CSS always whole). `-demoAnswer check` compares each letter's step with the whole made at once: run it after a change in `MD.parse`, `Prose` or `Syntax`.
  - `UITextView.sizeThatFits` changes the container's size, and that throws away the layout of the whole text. Prose is measured by `laidOut`, its container follows no view (`widthTracksTextView`, `heightTracksTextView` off).
  - `ItemBox.append` adds words without telling who looks at `item`. A view that shows the text of an item that may still be written reads `box.text` or `visibleText`, not `box.item.text`.
  - `RichText` compares with what it was given, not with the view's `attributedText`: UIKit puts in other fonts for characters ours lack, and such a text was set again each time.
  - Letters appear 60 times a second, not 120: the frames between are the scroll's.
- **SwiftUI's animated scroll got stuck**: after the keyboard had come or gone, or when the answer began as the chat opened, `withAnimation { position.scrollTo(edge: .bottom) }` stayed "animating" and moved nothing, and the anchor for changes of size put each
  new line in place with a jump of 28 pt. As the keyboard went down the chat overshot by 180 pt. Now `ChatEnd` moves the scroll view itself, a critically damped spring (0.7 s, as before) on the display's clock. While it leads (`led`: the agent works, words
  still come out, or it still moves) the anchor for changes of size is the top, else SwiftUI jumps to the end first; and the field's height moves the chat by as much (`lift`). A finger on the chat stops it.
