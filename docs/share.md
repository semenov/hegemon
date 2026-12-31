# "Share" in other apps (hgm-qxnhev, Dec 31)

Lunokod in the iPhone's share sheet: text, a link, pictures, files; a few words to it if there are any, a project or a topic, Send. iPhone and iPad; the Mac app has no extension.

## How it goes

- **The extension sends by itself** (`ios/HegemonShare`), with the app closed: it has the app's own connection (`Net/Relay.swift` and what it needs, listed in `project.yml`) and reads the phone's key, being in the app's keychain group
  `<team>.ai.semenov.hegemon`. To the computer it's the same device on one more connection. Only through the relay: it isn't told where the computer is at home (that would be the system's question about the local network, in another app).
- **What it knows** the app leaves in the shared folder (App Group `group.ai.semenov.hegemon`, `AppGroup.folder`): `share-book.json`, the computers, their projects and topics, the language (`ShareBook`, written by `ShareInbox.learn` when the
  projects have come and when the app leaves the screen). So a project made since on the Mac isn't there until the app has been opened. No keys in it.
- **Consent** (`docs/first-launch.md`): each place says whose agent is there (`SharePlace.agent`), and before the first words to it the extension shows the same card.
- **On the disk first**, `shared/<client_id>/` in that folder (`ShareQueue`): message.json, the pictures, the files. It goes away when the computer has said it has it.
- **Not sent**: the extension says "Will be sent later" and why, and the app sends it (`ShareInbox`): as it opens, as the computer answers, every half a minute while it's open. In the background iOS starts the app for it (`ShareWake`): when there's a network again (a background
  download of the relay's `/healthz`, left by the extension) and now and then (`BGAppRefreshTask`, for a computer that was asleep). When is up to iOS, and never if the user has swiped the app away; then it goes when they open it.
- **By itself, unlike a message written in a chat** (`docs/chat-ui.md`, Not sent, for ten minutes at most): the user has gone on in another app, and the words are about what was shared, not about where a chat stood.
- **Not twice**: always the same `client_id`; and whoever sends writes `until` into message.json, so the other keeps off meanwhile. A process that was killed is over by then.
- **Refused** (the topic was deleted, the device removed): in the extension the words stay on the screen with the reason. In the app it waits over the list (`SharedWaiting`) with the reason: send again, to a new topic, remove. A project whose chat was deleted gets a new chat.
- Dictation from outside the app goes the same way (`ShareInbox.send`, `docs/dictation.md`).
- Until it's sent, a line over the list says what waits and where to.

## What becomes of what's shared

- Pictures: up to 4 as pictures, made small by ImageIO as in the composer, the rest as files. Files up to 200 MB. The extension has some 120 MB of memory, so files are copied, never read whole, and above 20 MB in all the app sends them.
- The user's words come first; a text shared with them is quoted (`> `), so that the agent doesn't take a stranger's text for theirs. A link with its page's title stays as it is. Without words the text goes as it is. Over 20,000 characters it's a file.
- The place chosen last stays chosen; the first time it's a new topic.

## Changing it

- A file of the app the extension uses mustn't touch `UIApplication.shared` or the store: `#if !SHARE_EXTENSION`, or another file. A new file it needs goes into its list in `project.yml`.
- `ShareTests` (`tools/test-app.sh ShareTests`); UI test `ShareSheet` (`testLink` from Safari, with the computer off and back; `testPicture` from Photos): `tools/break-connection.sh` beside it, its comment says how. The simulator has no background tasks: there only the way through opening the app is tried.
- App ids: `ai.semenov.hegemon.share` and the group; Xcode makes both itself (`-allowProvisioningUpdates`).
