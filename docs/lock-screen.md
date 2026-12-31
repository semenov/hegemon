# Without opening the app: answers from a notification, the work on the lock screen, the widget (hgm-jeecrj, Dec 31)

iPhone and iPad; the Mac app has none of it. Everything goes sealed, as notifications do (`docs/secrets-push.md`): the relay and Apple see that something is worked on, when and for how long, never what.

## Answers from a notification

- **What a note can be answered with, the server says** (`backend/note_answer.go`, `asks`): `do`, `to`, `picks` in the box. A question: its ready answers and words of one's own; with more than four ready answers only words, since a part of them would mislead. A permission: allow, deny, words. A stopped task list: go on.
  The end of an answer, a comment, a report: words.
- **The buttons are made as the notification comes** (`Shared/NoteButtons.swift`): iOS takes them from categories it knows beforehand, ours have other words each time, so the extension registers one per set of words, and lets those go that no notification uses.
- **Allow and one's own words need the phone unlocked** (iOS asks for the face or the code itself); a ready answer, Go on and a no don't. Whoever picks up a locked phone mustn't be able to give an agent a free hand.
- **One call for all**: `POST /api/inbox/answer` (`docs/protocol.md`). iOS starts the app in the background for some 30 s, also on a locked phone; the keys are readable from the first unlock after a restart on (`AfterFirstUnlock`: the app's own key, the notifications' key, the waiting answers).
- **On the disk first** (`NoteAnswers`, `answers/` in Application Support), and gone from it only when the computer has said it has it. Not sent: a notification says so once; it's tried again as the app opens, as a computer answers, and in the background when there's a network: a background download of the relay's
  `/healthz` wakes the app (`AnswerWake`), the longer it waits the seldomer, half an hour at most. Swiped away by the user, an app isn't started by iOS for that: then it goes when they open it.
- **Not twice**: always the same `client_id`; the server keeps the last 300 on the disk (`Taken` in the inbox's file).
- **Too late**: a button whose question is over, or was asked anew with other answers, isn't pressed (409, `over`), and a notification says so. One's own words are passed on all the same.
  Words written under an older question, or a notice without one, are never a word on a step the task asks to allow by now (`messageIn.late`): they go on as talk, and the step stays asked. "Go on" is for that very stop (`Auto.WhyAt` in the entry's ID).
- Two answers to the same entry before the first went: the last counts. Answered in the app meanwhile: what waits is dropped.
- **Another agent by now**: the note names the one of then, so the app says to whom its user has agreed (`agents`), and the server refuses words for another (409, `no_consent`): they wait in the box of what they answer, and a notification says so.

## A picture in a notification

- A question's or an important notice's (hgm-xnf3jq): the server seals it with a key of its own and puts it into the relay's store for files (an hour, given once); the key and the address go in the box. So the relay has bytes it can't read, Apple nothing at all.
- The extension fetches and opens it (`HegemonNotify`, `finish`). iOS shows one picture by a notification: those of the answers go side by side, four at most. What doesn't come in 12 s isn't waited for: the note is shown without. Asked for by the app's name `note_picture`.
- Not on the Mac, nor on Android. Tried by `tools/push-check.sh <key.p8> <team> answer`: its first question has two.

## The work on the lock screen and in the Dynamic Island

- **One activity for all the tasks of a computer**, not one each: up to twelve go at once. How many work and how many wait for the user, the step of one or two, the first question.
- **Once for a stretch of work**: from the first task until none has been done for a minute (`backend/live.go`, `work.json`). The app puts it there when it's open, else a push does. Wiped away, it comes back only with the next stretch.
- What counts goes within 10 s, a mere step every 30 s at most (Apple slows down whoever sends too much), and every 15 minutes a word even without news: after 40 without one it says "No news since ...", so a computer that has fallen asleep doesn't look as if it worked.
- What the relay didn't take goes again in a minute, the end too (its address is kept till then): else "at work" stands there for hours. A device taken off the list in the app gets an end and an empty glance (`clearGlance`).
- A new server doesn't know what the widget shows: it sends one glance after 20 minutes, whatever it knows. It restarts just as work ends, so "1 at work" stayed there.
- iOS ends an activity after 8 hours: the server takes it away then. After the end of the work it stands for 15 minutes more.
- `POST /api/live` tells the computer the addresses: the one that puts an activity there, and that of the one there. In `devices.json`, `live`.
- **Its address**: for an activity put there by a push iOS gives it to an app that runs then; one started later has to ask (`pushToken`; `pushTokenUpdates` stays silent), else the card stands as it was. So the app tells the address at each connection and after each answer from a notification, when it also draws the card anew itself.
- Apple gets one field, `box` (`Shared/WorkActivity.swift`); the widget's extension opens it as it draws. The name `WorkAttributes` and its fields are written in `relay/live.go` too.
- **The card can't reach the keychain on a real iPhone** (hgm-3fvg3g, Dec 31: "Work is under way" and nothing else; a simulator lets it, so no test saw it). iOS draws an activity in a sandbox of its own: the keychain answers -25291 there,
  nothing can be written to the app's group folder and `notify_post` isn't heard. It may read that folder, and write in its own.
  So the app leaves the notifications' keys and its language there too: `ForTheCard`, `card/card.json`, encrypted until the first unlock, in no backup. The widget and the notifications' extension go on reading the keychain. Whatever else the card needs goes the same way, and is tried on a real phone.
- **When a box doesn't open**: the card says why in small letters under "Work is under way", as a screenshot is all there is; the notifications' extension leaves a line for the app's log ("not opened ... s ago", `Unopened`).
- Asking the card on a phone: let it write into its `tmp`, and take that with `xcrun devicectl device copy from --domain-type appDataContainer --domain-identifier ai.semenov.hegemon.widget --source tmp/unopened.log`. lldb crashes as it attaches.

## The widget

- What's being done and what waits, of all the paired computers: small, medium and large on the home screen, and on the lock screen. A tap opens the task or the entry (`hegemon://open?...`, `OpenLink`).
- It draws the last `Glance` it finds in the keychain group shared with the notifications' extension (`GlanceBoard`). That comes from the open app (`GET /api/glance`), with every notification, and else by a push without a word, every 20 minutes at most: iOS lets an app be woken a few times an hour only. So with the app closed it may lag behind; the activity doesn't.

## The parts, and versions

- `ios/HegemonWidget` (the widget and the activity's looks), `ios/HegemonNotify`, `ios/Shared`, `Hegemon/Model/NoteAnswers.swift`, `Hegemon/Net/LiveWork.swift`; `backend/note_answer.go`, `backend/live.go`; `relay/live.go`, with limits of its own beside those of notifications.
- The server says `note_answers`, the relay `apple_live`, the app `glance`: with an older one of any of them there's just what was before. Put on in this order: relay, server, app.
- A field more in `Glance` is optional in Swift: the widget of an app from before reads it too.
- A device taken off, in the app or by `hegemon devices revoke`, has its activity ended and its widget emptied (`clearRevoked`, `backend/live.go`): the server sees within seconds that the terminal changed the list (`watchDevices`).

## Trying it

`tools/push-check.sh <key.p8> <team> answer` (`PushTap/testAnswer`): real pushes to a simulator, the app closed: a button, then on a locked phone with the computer away, and that each answer came once; the Dynamic Island and the lock screen as pictures. Right after it `PushTap/testWidget` puts the widget on the home screen (`TOWER_SHOTS`). `NoteAnswerTests` (`tools/test-app.sh`) and `backend/note_answer_test.go` for the rules.
On the Apple Watch iOS shows the same buttons itself; not tried.
