# The inbox: what waits for the user, from all projects

hgm-bhm8v2, the user, Dec 27: "these questions are simply impossible. Let's make an inbox in the app… full context… everything from all projects… not just buttons, but a chat there too, where I can ask anything… like a thread.
And on the project's chat screen show these questions as cards, simply inside the chat… below, a button 'questions'… so that it isn't as with Antigravity, that I allow and it's not allowed".

`backend/inbox.go`, `brief.go`, `question_context.go`, `threads.go`, `comments.go`, `author.go`, `permits_agents.go`; in the app `Model/Inbox.swift`, `Views/InboxView`, `EntryPage`, `Comments`, `Authors`, `QuestionCard`.

## What's in it

- A chat's open questions (`q/`), requests for a permission or the agents' own question cards (`a/`), tasks that need the user (`t/`), a task list that stopped by itself (`s/`), important notices (`n/`), an agent to sign in to (`l/`, `docs/agent-setup.md`). An entry's ID is that and where it lives, so a notification can lead to it.
- **What's open isn't kept**: `inboxNow` reads it each time from where it lives. So an answer given anywhere closes it everywhere, and nothing can stay that's no longer asked there. Kept are the history (`inbox.json`, 500 at most), with how each ended, and the notices, which live nowhere else.
- **A key that's needed** is a question like the others, `q/` or `t/`, with `brief.secret`: a field for the key instead of ready answers. A secret or a file given from a task is a notice (`docs/secrets-push.md`, Cards in the chat).
- An ordinary "task done" doesn't go there. A notice is `lunokod task notify`, a few a day from a chat at most, and the agents are told what for: something is broken, a deadline, money.
- In the app: on the main screen a block above the projects while something waits, and the tray on the left of the bar with the count (on the Mac tray and count are drawn as one picture: its bar takes one image from a button and drops the text beside it, whatever the button's style; `InboxButton`). No switch, no setting. A notification's tap opens that very entry.
- It goes with the list ("inbox" in `list` and in `list+`): the open ones whole, the history by pages (`GET /api/inbox?before=`), one entry with its comments by `GET /api/inbox/entry`.

## A question says what it's about

The user, the same day: from each question it has to be clear what happened, what's needed of them (decide, allow, do by hand, know), and what follows.

- Being told so wasn't enough for the agents (hgm-jygq9j), so the parts are named (`briefWords`: happened, need, then, advice, question, the ready answers) and **the server checks them** (`Brief.missing`): one without goes back to the agent with what's missing, three times at most, then it's taken as it is. A question is never lost over its form.
- A part may take several lines, with a list in it (`TestBriefList`; `docs/instructions.md`, Steps as a list). An item isn't a part's name, whatever it begins with ("- Дальше: …", or a line further to the right than the first part). In the report as one text (`Brief.markdown`) a part that begins with a list stands below its name: beside it the first item was no item.
- A task's question is its `blocked` report in that shape. A chat's stands at the end of a message, for somebody who follows the talk; the parts come beside it, `lunokod task context [q3]`. If the chat forgot, it's asked once, by a message nobody sees (`askContexts`), and until then the entry shows the message itself.
- Given without a number, a context goes by its own `question:`: to an open question in the same words, else it waits for the one the message ends with, and the agent is told the numbers of the open ones. It went to whichever was open, over that one's own (hgm-7ze6ry).
- For a permission the server adds the very command and whose review stopped it. What follows from Allow and Deny is the same each time: the app says it where the agent hasn't.

## Its pictures

The user, Dec 31 (hgm-xnf3jq): "for some reason there are no pictures in these questions... questions about the icon came to me just now". `backend/question_pictures.go`; `QuestionPicture.swift`, `QuestionPictures.swift`; `QuestionPictures.kt`.

- **Three ways in**: a part `pictures:` of the brief (a line for each, `![what](path)`); beside a ready answer (`- → The moon ![](moon.png)`); or simply in the message that asks, from which the server takes them itself.
  Pictures whose words match the answers one to one belong to them (`tied`); the rest to the whole question. An answer never contains the Markdown of a picture, in any app (`protocol/replies.json`).
- A question about how something looks (`aboutLooks`) without one goes back to the agent once, as a part that's missing does.
- **Copied at once**, into the chat's `images/` (`b-` and what's in it), with a small one of 800 px at most: the file may be gone or drawn over by the time the user answers. Only files a chat may show, as with `![...](...)` in a message.
- **The question doesn't wait for them**: it comes with their numbers and sizes, so that their place is kept, and the app fetches the small ones, then the whole one only for a single shared picture and for looking at large.
- In the app: at each answer its picture over the button, a tap opens it large, and there's the button too. Three with long names stand under one another, never two and one below. A long sheet (narrower than 2:5) shows its top as wide as the page and "Show all".
  In the chat's own card a shared one isn't shown again if the message has it (`in_text`).
- Tests: `TestQuestionPictures`, `TestPicturesOfTheMessage`, `TestBriefPictures`; UI `Inbox/testPictures`, `testPicturesInChat`; live `TestParity`, probe `pictures`.

## Old ones go by themselves

- What the server knows for sure it takes away: answered elsewhere, the task done, cancelled or going on, the chat deleted, the request withdrawn. In the history with a short reason (`Entry.how`). How a task's question ended is read from the events after it by their order (`Todo.since`), not by their time: an answer in the question's own millisecond stood as "The task goes on" (flaky `TestAuthors`, hgm-bsazax).
- The rest only the agent that asked can tell: it's told to look a day after, then after three days, then a week (`recheck`), and takes it back with `lunokod task unask`, the reason a must. **What it can't tell stays.**
- Over news of something else a cheap model takes back live questions ("the page is ready, so the color isn't needed"). So the first try in a turn the user didn't begin is turned back with the question and its answers (`OpenQuestion.Doubted`); only a second one counts.

## Closed, in the app

- **A row under Closed has an id of its own** (`closedRow`). With the same id in both `ForEach` of one `LazyVStack` SwiftUI moved the row as it was drawn: under Closed, but pink, "To decide", with the question's time (hgm-j3byf6). UI test: `Inbox/testClosed`.
- Closed is loaded anew by the history's time from the computer (`history`, on Android `closedAt`), not by what's open: an answer leaves the open ones here before the computer has it.

## Comments

"Let's do it like comments… so that it's what one is used to": the question or the task on top, a feed with who and when, the field "Write a comment" below. The same view under both (`CommentsFeed`).

- **A task's feed is its whole history in one**: what was asked, passed on, answered, reported, and the text before a change ("was", "now"). Not a second feed beside the history: `TaskHistory` went. Built from the task's events (`taskComments`), nothing is kept twice.
- Under a chat's question the chat's own agent answers, who knows the matter. An agent has only one conversation, so the comments lie in it, marked `Item.Thread`, and the apps don't get them with the chat (`forApps`): the feed doesn't move for them.
- Whatever sends an item to the apps checks `inThread()` itself: `put`, `appendTo`, `unveil`. The last two didn't, and the first word of a hidden answer stood in the chat till it was opened anew (hgm-56m986).
- **Asking back isn't answering**: the question stays open. A comment that decides ("да, ставь") counts as the button: under a question the agent says so (`lunokod task go q3`, only in a turn with a word of the user's); under a permission the server alone reads it (`permitWord`), and only a plain yes.
- While Claude, OpenCode or Antigravity wait for Allow they hear nothing. So a comment takes the request back from them (`takeBack`) and the card stays (`askHeld`): a later Allow lets that step through once, to the letter (`takePermit`).

## Who wrote it

"It has to be seen everywhere who wrote what… now it gets mixed up."

- `Author` (`author.go`): user, manager (the project's chat), agent (with whose), HQ, topic, another task, a program, Lunokod itself. **The server tells it by where the words came in**, never by what a text says of itself, so nobody signs as the user. The app has the names and icons in one place (`Authors.swift`); notifications have the same names.
- What was saved before isn't guessed: `learnAuthors` reads once who passed on what from the chat's own conversation (its commands are there), and where it doesn't reach back the author is "unknown".
- A comment in a talk that turns out to be the decision changes its kind (`evSaid` to `evAnswered`, `answeredBy`) and has to take the author along: it didn't at first, and the user's own words were "Author not known" (hgm-be5fqp). `signTalks` signs the saved ones at a start, in the inbox's history too, only where the order of events proves it was a talk.
- The user's words that a chat passes on are the chat's comment, with theirs as a quote inside (`> `, a violet bar). `quotePrompt` tells every agent that files or passes on tasks: inside the quote only what the user said, no retelling.

## A yes is carried out

A step of a task that the agent's own review turns down is asked of the user with all four agents. How it's done with each: the head of `permits_agents.go`; Antigravity's: `permits.go`. Protection isn't weakened by it: only the user's own answer in the app counts, for that very command, once;
another agent's word, or the chat's "the user agrees", allows nothing.

## In the project's chat

- **A question is a card in the feed**, where it was asked, with its answers and "Discuss" (`QuestionCard`); it stood in a card over the field before (`QuestionPanel`, gone). Answered, it stays with the answer.
- Below, beside the tasks' button, "Questions N" while something is open in this project; it opens the project's part of the inbox. It has a place of its own, so nothing jumps when it comes.
- From an entry, "Show in the chat" scrolls to the message and lights it up; older pages are fetched till it's there (`goTo`, `aim`).
- Buttons that have just come don't take a tap for 0.6 s.

## Checking

`TestBrief`, `TestQuestionTalk`, `TestAuthors`, `TestSignTalks`, `TestTalk`, `TestHeldAsk`, `TestClaudePermit`, `TestCodexPermit`; the look: `tools/stage-inbox.py $S [ru]`, UI `Inbox` (`docs/testing.md`).
A container with an `accessibilityIdentifier` gives it to all in it unless `.accessibilityElement(children: .contain)` stands before it.
