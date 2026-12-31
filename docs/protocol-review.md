# The protocol: what's wrong with it, and versions (hgm-3mjprm, Dec 29)

Looked at while `docs/protocol.md` was written, with one question: what would hinder a second app, which is Android (the user, Dec 29; Windows and Linux perhaps never). Done of it so far: 1, 2, 3, 6, 7, 8, 9, 10, 13 below, and the versions. 4, Google's notifications, came the same day with the app for Android (hgm-5g9cdg).
**Tried**: shown by a test written for it. **Read**: seen in the code of both sides. **Assumed**: neither.
Size: small, a place or two; middle, several files on one side or both; large, a task of its own with a trial of old apps.

**Taken up on Dec 31**, the user: "I think we have to make a version for Android now after all. We have to look at what we lack and prepare all of it, so that it isn't makeshift". Before, it was put off (the user, Dec 29, asked whether to do the versions, the codes for errors and the broken rows now: "for now probably do nothing, just write it down in the list of improvements"). Of it three were advised first, also without Android: 2, 4 and 6 below. The sixth is done (Dec 31, hgm-de9zhq), the user having heard that unknown messages vanish: "Yes, probably it's bad that it skips messages it doesn't understand".

## The order proposed

**Before Android**, since each app more makes them dearer:

1. The bugs: all three done (hgm-pduhd2, hgm-fntjvx).
2. Versions: who is who, and what each can do: done Dec 31 (hgm-8yyjwe; `docs/versions.md`).
3. Notifications through Google. Middle.
4. Codes for errors: done Dec 31 (hgm-8yyjwe).
5. What's ours alone out of the messages, and what the app has to work out into them (7 and 8 below). Done Dec 31 (hgm-3z9ay6).
6. An unknown or broken row must not take the whole list with it: done in our app (hgm-de9zhq).
7. Examples of messages, which both apps' tests read: done with it (`protocol/`).

**Later**, when something else is done there: one kind of time, one shape of limits, marks for `projects` and `models`, the dead paths. **Not to touch**: the last section.

## Bugs

**1. After the server's restart an open chat could miss messages. Tried; mended the same day, hgm-pduhd2.** A chat's events were numbered from 1 again in each run (`c.seq`, `chat.go`), and an app that comes back asks for what's after its number of the last run (`Store.subscribeAll`).
`subscribeChat` took the number for its own: with the app at 5 and 8 new events it sent 6 to 8, without a word of 1 to 5; at 8, nothing at all. It took an app that slept through a restart without being ended, and a chat that went on meanwhile.
Now each run's numbers begin at the time of the start (`firstSeq`), so an old one never fits: on the server alone, for all apps.

**2. A chat with many pictures didn't fit a frame. Tried; mended Dec 29, hgm-fntjvx.** The relay takes 4 MB; the server cut a chat to 6 MB *before* packing and never below 20 items (`snapshot`, `earlierItems`, `taskConversation`), hoping that packing does the rest. Small pictures in base64 hardly pack:
a hundred messages with four pictures of 15 KB gave 5.5 MB packed. The relay then ends the computer's whole connection, all devices with it, and again each time the chat is opened. An app that doesn't agree to `deflate` gets there with text alone (4.3 MB).
Now what goes out is measured, for each device as it takes it (`fitFrame`, `backend/frame.go`; `docs/traffic.md`, The size of a frame).

**3. The inbox's history began again. Tried; mended with it.** `inboxPage(before)` with an entry that's no longer kept gave the first page. Only the oldest are dropped, so nothing is before it: an empty page now, `more: false`.

## For a second app

**4. Notifications are Apple's. Read.** `relay/push.go` refuses any kind but "apple"; the server keeps `kind` and passes it on, so it's ready. For Google: a project at Firebase (free, but an account the user has to make) and its key at the relay; `kind:"google"` with an address of another shape; no `env`.
Send a *data* message with high priority, the box in it as it is: the app itself opens it and shows it, which replaces our extension on iOS. A box is 3.5 KB at most and Google's limit is 4 KB: it fits (**assumed**, from memory of Google's documents, not tried).
Replacing a note goes by a tag the app gives it: `collapse` has to be in the data. A message shown by Google itself instead would need the text in the open. Phones on which the app was stopped by force, and some makers' power savers, hold such messages back: nothing to do about it here, but for the app to say so.
Middle: relay, a line in the server, no old app notices.
Looked up in Google's documents and 13 tried on Android 8 and 16, Dec 31: `docs/android.md`, Notifications and What the probes showed.

**5. In the background Android isn't frozen. Read, the rest assumed.** Our app only stops asking and lets iOS end the socket (`AppStore.pause`). Written over as it is, on Android the computer would go on sending the list and open chats for as long as the process lives. No change of the protocol: the app closes the socket. It's in `docs/protocol.md`.

**6. An error is only a sentence. Read; mended Dec 31, hgm-8yyjwe.** The app knew three by their English words: "no such call: ", "not paired", "This app is too old" (`Store.call`, `Relay.swift`). Reword one, and it breaks quietly. "No such chat" and "no such call" are both 404. Add `code` beside `error`
(`unknown_call`, `not_paired`, `app_too_old`, `not_found`, `busy`, `too_big`…) for those an app does something about; the sentence stays for the person. Middle, breaks nothing.
Now every error has one (`backend/refusals.go`, `relay/about.go`; the list: `docs/protocol.md`, Errors), and the app goes by the words only with a server from before.
A fourth was found on the way: that an agent is signed out was told by the beginning of the error too (`Engine(signedOut:)`); now `signin` in the answer's end and in the task names the agent.

**7. What's kept on disk is what's sent. Read; mended Dec 31, hgm-3z9ay6.** `ChatMeta`, `Todo`, `Item`, `OpenQuestion`, `Job` are the same Go types in the file, in the server's memory and on the wire. `metaForApp` takes a few fields out by hand; of a chat's fields some 25, of a task's 20 mean nothing to an app and go to it all the same
(`prompt_rev`, `told`, `was`, `turn_costs`, `tries`, `answer_id`…). They cost traffic at each change of `meta`; whoever writes an app can't tell what to rely on; and nobody dares to rename one. Names differ too: `AnswerWith` is `enclosed`, `Lines` `things`, `MergeAt` `finished`, `MergeAfter` `behind`.
Give the wire types of their own, filled in one place. Middle; old apps don't read those fields, so nothing breaks, if the ones they need stay (their required ones: `Models.swift`).
Now what goes out is made of the types in `backend/wire.go`, filled there alone, as the last thing before it's sent. A field added to a stored type reaches no app until it's there too; `TestWireTypes` fails until it's either there or in the list of the server's own.
Small types in which all is for the app stay the same on both sides (`sharedTypes`). The names stayed: other ones on the wire would gain nothing. `auto.two`, `auto.now`, `paused` and `fails` don't go out any more (the user, Dec 31: nobody but them uses it, so nothing has to be held for others' old versions).

**8. The app works out what the server knows. Read; mended Dec 31, hgm-3z9ay6.** Each rule existed twice, in Go and in Swift, and Kotlin would have been the third:

| Rule | Where | On the wire instead |
|---|---|---|
| whose message it is: by the ID's beginning and English words in `from` | `AgentTalk.swift`, `NewsCard.swift`; `between.go` | `role`: `user`, `letter`, `news`, `nudge`, `question` |
| how a task stands, and what counts as waiting | `Todo.status`, `Todo.stage` | `stage` |
| quick replies and the question before them | `QuickReplies.split`; `splitReplies` | `question`, `replies` in the item, once it's done |
| which agent a model is, by `cx:`, `ag:`… | `Engine`; `codexModel…` | `engine` in a task, as a chat has it |
| what a turn answered, and which steps fold | `exchanges`, `newsTurns` | `about` on each item of it |

All of them come ready now (`roleOf`, `stage`, `asksWith`, `engineName`, `folds` in `backend/wire.go`), and our app has its own rules no more. The last row became `fold`, the item in whose card it is, since `about` was taken by the turn; when it changes later (a message sent meanwhile turns out to have been answered after), the item is sent again (`refold`, `TestFoldsLive`).
What's left of them in the app: the ready answers of an answer that's still being written are looked for in its text, so that their list doesn't flash by.

**9. One broken row, and the list is empty. Read; mended Dec 31, hgm-de9zhq.** Our app read a message as a whole or not at all (`handlePush`: "can't decode", in the log only): an item, an agent or a task without a field it holds for required (`agents[].state`, `todo.text`, `hold.for`) stopped the list or the chat for good, with nothing on the screen.
`Hold.for` is still sent empty for that reason alone, and has to be while such apps are about.
Now rows are read one by one (`ios/Hegemon/Model/RowByRow.swift`): the projects, chats, topics, tasks, agents, models, inbox, feed, history, devices. One that doesn't fit is left out and stands in the log with the field, never what's in it; a part of the list that isn't rows (the limits, the settings) is as one that didn't come.
In the lists that come as changes it keeps its place (`SentRows`): the changes count it, and without it none would fit, so the whole would be asked for each time. In a chat it's an item that says so (10). A new app should be made so from the start.
Inside a row nothing is spared: a task with one broken step is left out whole. A project's files and what a task changed are still read as a whole.

**10. An unknown kind vanishes. Read; mended Dec 31, hgm-de9zhq.** An item of a kind the app didn't know wasn't drawn, and nobody learned that something was there. Now there's a quiet line, "This message isn't supported by this version of the app" (the user's words), and "Update the app", which a tap turns into how (`UnknownRow`); its `text`, if it has one, above that. One line for those in a row, also with a quiet turn between them.
What's known and drawn as nothing on purpose gets none: a turn with `state:"quiet"`, thinking without words under 10 s. The kinds the app knows stand in `Item.isUnknown`; `TestAppKnowsKinds` fails when the server makes one that isn't there. The chats kept on the user's Mac had no others (60,000 items).

**11. The translation is a file inside the app. Read.** `russian.json` is built into the app and matched by the English text; what the server says newer than the app stays English. Good enough for Android too: it takes the same file. Better, once codes are there: the device says its `lang` in the hello, and the server
sends the texts in it. Not at once: `_ru` fields and the file would both have to stay for old apps.

**12. The speech model is Apple's. Read.** What `GET /api/speech` leads to is converted for CoreML. The path has `{version}/{file}`, so another format is other files beside it, but somebody has to convert GigaAM for Android and look how fast it is. Dictation may come after the first version of the app: phones have their own.

**13. What Android's own libraries have. Assumed; tried and the examples made Dec 31, hgm-erc4x9 and hgm-3z9ay6.** ChaCha20-Poly1305 and raw DEFLATE are there; X25519 in newer versions only; points of P-256 for the digits aren't in the ordinary interface. A library (Bouncy Castle or Tink) covers it, so nothing in the encryption need change. Test vectors matter more: there's one for the digits (`TestCodeVector`),
none for the handshake, a message, a notification's box. Make them, as files both sides' tests read, with a few recorded messages of each kind (invented contents). Small.
Made: `protocol/`, written and held by `backend/examples_test.go`, read by `ios/HegemonTests/ProtocolTests.swift`.

## Piled up

- **Dead in the app**: `etag`, `if_none_match` and 304 in `Relay.swift`: no server has it. So `projects` (15 KB) and `models` come whole at each connection. Either give the server that half (small, and it saves on each connect), or take it out.
- **Paths no app calls**: `GET places`, `POST places`, `GET folders`, `POST projects/:id/place` (the app connects no folders since Dec 25), `GET chats`, `POST chats/:id/todos` (our UI tests only), `answerwith` beside `answertodo`, the old dictation through the computer (`dictation`; the new one is `hearing`).
  `GET chats/:id/session` for tasks from before they had rooms. Whether an old app still calls one the log can say: count them there for a few weeks, then take them out.
- **For apps from before Dec 24**: the list and tasks sent whole, the open error after the sealed one. They can go when nobody has such an app: `devices.json` knows each one's version.
- **Three kinds of time** (RFC 3339, unix ms, unix s), sometimes in one object: an item's `ts` and `until`. **Three shapes of limits.** **Two ways of writing names**: `resolvedModel` beside `context_window`. **Paging** by `before`, `after`, `next`, `more`, `earlier`, differently in each. Each is a trap for whoever writes an app, none is a fault.
  New things: unix ms, `snake_case`, `{rows, next}`. The old ones aren't worth breaking.
- **An ID in the path, the body or the query**: `POST chats/:id/starttodo {id}`, `DELETE …/todos?todo=`. Ugly, clear once written down. Leave it.
- **The first messages aren't sealed**: `api`, `run`, `compress` in the welcome can be changed by whoever runs the relay, up to making an app say "Update the computer". They can't read or write anything by it. Say them once more inside (`GET /api/version` has `api` already), and believe those.

## Done well, and not to touch

- **The encryption.** Keys of each connection's own, the counter that makes repeats and gaps harmless, six digits that can't be guessed on the relay, tokens for each file. The old words in it ("hangar", "tower", "phone→mac") are part of the keys: renaming them would cut off every device.
- **Changes instead of the whole**, with `from`, `rev` and `n`: 160 MB an hour became 2, and an app that lost its place finds out by itself.
- **A request sent twice is done once**: `key`, `run`, `client_id`. Android needs it even more, its network changes under it.
- **The relay knows nothing** and keeps nearly nothing; one slow phone holds nobody up.
- **Unknown fields pass on both sides**, so nearly all of the above can be added without breaking an app.
- **JSON.** Packed it's small, one can read it in a log, and every platform has it. Another format would cost more than all of this list and gain little.

# Versions

Proposed here on Dec 29, in force since Dec 31 (hgm-8yyjwe): the rules, with how it's done, are in `docs/versions.md`. The times in them (six months, three months) are the proposed ones, the user hasn't talked them over.
What was wrong: one number for all apps, so that something new on the iPhone would have sent every Android to a store with nothing in it; a number is a ladder, and an app that begins with chats and tasks can't say that it has no files; the relay said nothing of itself; and nowhere stood how long the old is kept.
