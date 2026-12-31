# The protocol: what's wrong with it, and versions (hgm-3mjprm, Dec 29)

Looked at while `docs/protocol.md` was written, with one question: what would hinder a second app, which is Android (the user, Dec 29; Windows and Linux perhaps never). Nothing of it is changed yet; each step waits for the user's word, but for the bugs that became tasks.
**Tried**: shown by a test written for it. **Read**: seen in the code of both sides. **Assumed**: neither.
Size: small, a place or two; middle, several files on one side or both; large, a task of its own with a trial of old apps.

**Put off** (the user, Dec 29, asked whether to do the versions, the codes for errors and the broken rows now: "for now probably do nothing, just write it down in the list of improvements"). So this file is that list; nothing in it is begun without their word. Of it these three were advised first, also without Android: 2, 4 and 6 below. The sixth is done (Dec 31, hgm-de9zhq), the user having heard that unknown messages vanish: "Yes, probably it's bad that it skips messages it doesn't understand".

## The order proposed

**Before Android**, since each app more makes them dearer:

1. The bugs: all three done (hgm-pduhd2, hgm-fntjvx).
2. Versions: who is who, and what each can do (Versions, below). Middle.
3. Notifications through Google. Middle.
4. Codes for errors. Middle.
5. What's ours alone out of the messages, and what the app has to work out into them. Middle, the most useful of all for a second app.
6. An unknown or broken row must not take the whole list with it: done in our app (hgm-de9zhq).
7. Examples of messages, which both apps' tests read. Small.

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

**5. In the background Android isn't frozen. Read, the rest assumed.** Our app only stops asking and lets iOS end the socket (`AppStore.pause`). Written over as it is, on Android the computer would go on sending the list and open chats for as long as the process lives. No change of the protocol: the app closes the socket. It's in `docs/protocol.md`.

**6. An error is only a sentence. Read.** The app knows three by their English words: "no such call: ", "not paired", "This app is too old" (`Store.call`, `Relay.swift`). Reword one, and it breaks quietly. "No such chat" and "no such call" are both 404. Add `code` beside `error`
(`unknown_call`, `not_paired`, `app_too_old`, `not_found`, `busy`, `too_big`…) for those an app does something about; the sentence stays for the person. Middle, breaks nothing.

**7. What's kept on disk is what's sent. Read.** `ChatMeta`, `Todo`, `Item`, `OpenQuestion`, `Job` are the same Go types in the file, in the server's memory and on the wire. `metaForApp` takes a few fields out by hand; of a chat's fields some 25, of a task's 20 mean nothing to an app and go to it all the same
(`prompt_rev`, `told`, `was`, `turn_costs`, `tries`, `answer_id`…). They cost traffic at each change of `meta`; whoever writes an app can't tell what to rely on; and nobody dares to rename one. Names differ too: `AnswerWith` is `enclosed`, `Lines` `things`, `MergeAt` `finished`, `MergeAfter` `behind`.
Give the wire types of their own, filled in one place. Middle; old apps don't read those fields, so nothing breaks, if the ones they need stay (their required ones: `Models.swift`).

**8. The app works out what the server knows. Read.** Each rule exists twice, in Go and in Swift, and Kotlin would be the third:

| Rule | Where | On the wire instead |
|---|---|---|
| whose message it is: by the ID's beginning and English words in `from` | `AgentTalk.swift`, `NewsCard.swift`; `between.go` | `role`: `user`, `letter`, `news`, `nudge`, `question` |
| how a task stands, and what counts as waiting | `Todo.status`, `Todo.stage` | `stage` |
| quick replies and the question before them | `QuickReplies.split`; `splitReplies` | `question`, `replies` in the item, once it's done |
| which agent a model is, by `cx:`, `ag:`… | `Engine`; `codexModel…` | `engine` in a task, as a chat has it |
| what a turn answered, and which steps fold | `exchanges`, `newsTurns` | `about` on each item of it |

Add the fields, leave the old way for apps from before. Middle, a rule at a time. The first two are worth most.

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

**13. What Android's own libraries have. Assumed.** ChaCha20-Poly1305 and raw DEFLATE are there; X25519 in newer versions only; points of P-256 for the digits aren't in the ordinary interface. A library (Bouncy Castle or Tink) covers it, so nothing in the encryption need change. Test vectors matter more: there's one for the digits (`TestCodeVector`),
none for the handshake, a message, a notification's box. Make them, as files both sides' tests read, with a few recorded messages of each kind (invented contents). Small.

## Piled up

- **Dead in the app**: `etag`, `if_none_match` and 304 in `Relay.swift`: no server has it. So `projects` (15 KB) and `models` come whole at each connection. Either give the server that half (small, and it saves on each connect), or take it out. `Todo.starting`.
- **Paths no app calls**: `GET places`, `POST places`, `GET folders`, `POST projects/:id/place` (the app connects no folders since Dec 25), `GET chats`, `POST chats/:id/todos` (our UI tests only), `answerwith` beside `answertodo`, dictation through the computer.
  `GET chats/:id/session` for tasks from before they had rooms. Whether an old app still calls one the log can say: count them there for a few weeks, then take them out.
- **For apps from before Dec 24**: the list and tasks sent whole, `auto.two`, `auto.now`, `paused`, the open error after the sealed one. They can go when nobody has such an app: `devices.json` knows each one's version.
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

The user, Dec 29: "we should probably put versions into the protocol at once: if the server's and the client's differ, how such situations are sorted out". A proposal, to be decided on; nothing of it is made.

## How it is, and where it ends

Two numbers (`docs/versions.md`): the server's `api`, 13 now, and the app's, 1. Each side has the least it's content with. It serves one app whose server is updated by the same person. With a second one:

- **The app's number is one for all.** Android's 1 would be the iPhone's 1. When the iPhone learns something and `appWanted` becomes 2, every Android is told to update, to a version there isn't. The hello doesn't say which app it is (`kind` comes later, in `POST /api/device`).
- **One number is a ladder.** An app that can do 13 is taken to do 8 as well. Android will begin with chats and tasks and come to the files later: no number says that.
- **The relay says no number at all.** What it can (sending through Google, the size of a frame) nobody can ask.
- **An old app isn't told what it doesn't show**: "Update the app" is on the settings page only, and since Dec 31 where an unknown item is (10).
- **How long the old is kept is nowhere said**, so nothing is ever taken out.

## The rules proposed

**1. What fits and what doesn't.** Fits, no word needed: a new field that may be absent; a new path, `t`, `op`; a new value where the document says that values may come; a limit made wider.
Doesn't fit: taking out or renaming a field, another type, unit or meaning; a field that has to be there in a request; a new value that an app must understand to be right. **That is never done to what exists**: the new thing goes beside the old one, and the old one goes when rule 7 lets it.

**2. Each says who it is and what it can.** In the hello `client:"ios"|"mac"|"android"`, and once the connection is sealed, both ways, a list of names: `can: ["topics","files","google_push",…]`. A name is for a thing that one side has to know of the other before it acts. Named things need no order and no agreement between the platforms.
The numbers stay: they are for "too old", names for "has it". The names of 1 to 13 are given once, from the table in `docs/protocol.md`; an older server's names follow from its number, in one function.
Sealed, so that nobody on the way can change them. Middle.

**3. The least is by app.** `appWanted` and `oldestApp` become a table by `client`; so does the version last released, for "0.3.1 is out". Android starts at 1 with a ladder of its own. Small.

**4. The relay says it too**: `GET /v1/about` → `{api, can, frame}`, asked by the computer as it connects, told to the devices in `GET /api/version`. No answer: the relay of today. Small.

**5. Who is older, and what the person sees.** Never a dead end while something works:

| Older | What works | What's seen |
|---|---|---|
| the server, a little | all it can; the rest is hidden or, where one looks for it, named | on that page "Update the computer", with how; a dot on the settings |
| the server, below the app's least | chats, tasks, answers | a line over the list: "The computer has an old Hegemon", with the button or the command |
| the app, a little | all it can; what it can't draw is a line (6) | "Update the app" where that line is, and a dot on the settings; the link to *its own* store |
| the app, below the server's least | nothing: it isn't let in | the page that says so, with the link. Only for a hole in the encryption or a loss of data, never for convenience |
| the relay | all but what needs it | nothing to the person: it's ours to update, before the others. The server's log says what's missing |
| two devices, one newer | each by itself | nothing |

**6. What's unknown.**
- A field: passed over. It's not sent back as if understood either: a request says only what's to change.
- An event (`op`) or a message (`t`): passed over, its number counted.
- **An item of an unknown kind**: its `text`, if there is one, and a quiet line, "This message isn't supported by this version of the app", with "Update the app". So a new kind has to have a `text` that makes sense by itself. Done, and a rule in `docs/protocol.md`.
- A value: the document names the ordinary one it falls to (a task's `stage`: to do; an entry's `need`: decide). What asks for a yes or a no is always shown, however unknown: better a plain question than a computer that waits in silence.
- A broken row: left out alone, and counted in the log (9). Done.

**7. How long.** The server updates itself within a day, an app when its owner and the store please. So:
- the *server* keeps what an app needs for **six months** after that app's successor was released;
- an *app* works with servers of the last **three months**; with older ones the chats still open (row 2 of the table);
- the *relay* keeps everything while anybody uses it: it's one, and we can see who comes;
- before something is taken out, the log says whether anyone still asked for it in the last month. The time is the least, the log decides.
- Released in this order: relay, server, app. An app never needs a server that isn't out (`docs/versions.md` says so already).

**8. How it stays true.** `TestProtocolDoc` stops a new path or field that isn't written down. To add: recorded messages of released versions, which today's app and server have to read (13): that shows a break before a friend does.

What of this has to be there *before* the first Android app is out: 2, 3 and 6 on the server and in both apps. What an app doesn't say from its first version on, it can't be taught later.
