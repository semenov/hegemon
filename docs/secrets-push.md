# Secrets and push notifications

- Secrets (`backend/secrets.go`, `Views/SecretSheet.swift`; the user asked, Dec 22): the plus,
  Secret, Paste (attached at once; typed, with Add), and the message says what it is ("the token from
  Telegram"): no name to type, the user didn't want one. On the Mac app: right click on the plus. The value goes beside
  the text (`secrets` in the message, end to end encrypted as the rest) into
  `secrets/<id>.json` in the state folder (0600; not the Mac's keychain: its dialogs would wait on
  the Mac), the chat keeps only the ID (`Item.secrets`), Claude gets `secretsNote` with the ID, names it
  and uses it by `lunokod secret run NAME -- command`: an environment variable, `•••` in the output
  (`redactor`: also in pieces, base64, URL-escaped). `secret write NAME .env` only where git ignores
  the file; `list`, `rm`, `name --replace`. A secret belongs to the chat's folder and moves with a
  rename (`moveFolder`); deleting a project leaves its secrets. `secretsPrompt` (new chats, old ones after a
  compact) tells Claude of them. It stops leaks by accident, not a Claude set on reading the file.
  Talked over and not built: asking before each use, a
  warning when a message looks like it has a key in it. `TestSecrets`, `TestRedactor`;
  With an answer to a task too (`docs/task-screens.md`, answer.go). `LUNOKOD_SEND_SECRET=<value>` in `TestSend`; `SecretAttach` drives it (`TEST_RUNNER_LUNOKOD_SECRET`).

- **For all projects, and the screen "Secrets"** (hgm-cbcez4, Jan 1; `backend/secrets_api.go`, `Model/Secrets.swift`, `Views/SecretsSheet.swift`). The user: some secrets are "global, for all chats", and sometimes one has to be fetched from the Mac
  to the iPhone. Of the ways talked over they chose "the screen and cards" (the cards: below).
  - **One for all projects lies in the folder `/`** (`sharedFolder`): `secretsFor` already saw the folders above, so nothing else is new, projects outside `~/Dev` have it, and an older server finds it too. With the same name the project's own wins.
    What's given in the chat over all projects is for all of them; those kept there before, in `~/Dev`, are taken for such when read.
  - **The screen**: a project's or a topic's panel (its own, then those for all), and the settings (for all, then by project, also of folders that are no project any more). Add, show, copy, rename, move, delete. iPhone, iPad and Mac; Android and the window for Linux: `docs/android-secrets.md`.
  - **A value goes to a device** only by `GET /api/secrets/:id`, one at a time, in the encrypted connection, never in the list. The log has the ID alone. Not in `webCalls`, so no browser gets any of it, nor the names (`TestSharedSecrets`).
  - **On the device**: Face ID or the code (`SecretLock`), once for an open screen, anew after the app was away; a device kept without a code isn't asked. The value is only in the view, and gone from it once the app isn't in front, so it isn't in iOS's picture of it either.
  - **Copied for a minute**, and not to the user's other devices (`localOnly`). The Mac's clipboard has no such date: emptied by us, if nothing else was copied meanwhile and the app still runs.
  - Both sheets empty their secure field before they close: closed with something typed in it, iOS lays "Save Password?" over the app (seen in the simulator; `.oneTimeCode` didn't help).
  - A name is typed in any words and language, `SecretName` makes `TELEGRAM_BOT_TOKEN` of it. One attached to a message is still named by the agent; the switch "For all projects" there goes as `shared_secrets`.
  - **The agents**: names only, as before; `secret list` marks those for all. `rm` and a new name for one that has it want `--shared`, so that no agent takes it from the other projects by the way. Chats already going aren't told (`promptRev` not raised): `list` says it.
  - UI test `SecretsScreen` (`LUNOKOD_CHAT`, a scratch server).

- **Cards in the chat** (hgm-ewnfey, Jan 1; `backend/secret_cards.go`, `Views/SecretCards.swift`; the protocol: Cards with a secret). The user agreed to both ways:
  - **Given** (`lunokod secret give NAME`, or `--file path`, up to 1 MB: a signing key, a .p8): a `notice` with `input.secret`, dots, then Face ID, show, copy for a minute, share. From a task it stands in the project's chat and is a notice in the inbox.
    The card holds the ID or the path; the value is read when the device asks (`GET /api/chats/:id/secret`), not for a browser. A shared file lies on the phone in `tmp/given`, guarded, till the share panel closes; leftovers go at the next start.
  - **Asked for** (`lunokod secret ask NAME`, why on standard input, 30 characters at least; `--shared` proposes all projects): in a chat an open question without ready answers, in a task `blocked`, so the inbox and the push are as for others.
    The key goes by `POST /api/secrets/given`, is kept under the asked name, and the agent gets the same note as with an attached one and goes on. One that exists is refused without `--replace`.
  - Attached by the plus, or added on the screen "Secrets" under that name: that closes the card too (`keysCame`, `secretArrived`).
  - **Made up** (`lunokod secret new NAME [--length=n]`), or taken from a command's output (`… | lunokod secret put NAME`): kept, only the name is printed.
  - The value is in no item, log, push or inbox entry (`TestSecretAskedInChat`, `TestSecretGiven`). An app without cards (the browser, an old one) shows the item's text: what's needed, and the plus.
  - Chats already going are told by `promptRev`. In the feed no field opens the keyboard: a tap on it opens the sheet.
  - The system's `PasteButton` works in the sheet and gets no touches inside the feed or a scrolled page (seen in the simulator, XCUITest), so the card's field only opens the sheet.
  - UI test `SecretCards` (`LUNOKOD_CHAT`), on a scratch server with `tools/claude-mock.py`, `CLAUDE_MOCK_RULES`: at "cards please" it runs `secret new`, `give`, `give --file`, two `ask`; at the keys' names it says "goes on".

- Android's go the same way, through Google: `docs/android.md`, Notifications. What follows is the iPhone's, and the relay's for both.
- Push notifications go **through the relay** (the user asked, Dec 24: friends' computers can't be given the team's Apple
  key). The computer encrypts a note and signs the request (`backend/push.go`), the relay hands it to Apple with the key
  (`relay/push.go`, `POST /v1/push`), the phone decrypts it before it's shown (`ios/LunokodNotify`, a notification
  service extension; `ios/Shared/PushBox.swift`). It looks as before: the project and the start of the answer. When it can't be
  decrypted, "New message" / "Новое сообщение", which the relay picks by the app's language the computer names (a `loc-key` goes by the phone's), e.g. after the phone restarted and before it's first unlocked,
  or from an app older than Dec 24.
  - **What the user chose**: at first plain text over an encrypted one, when the Mac wrote straight to Apple. With our server in
    between Claude proposed encrypting it, and they didn't object.
  - **The key** of a note: HKDF of the static X25519 keys that pairing left on both sides (`hegemon-push-v1`), so nothing was
    added to the pairing and phones paired before have it. No forward secrecy, unlike the chat's channel. The app leaves it for the
    extension in a keychain group of the two, `<team>.app.lunokod.push` (`PushKeys`), on each connect; the phone's own key stays the app's. For the lock screen's card also in a file (`docs/lock-screen.md`).
  - **What the relay sees**: which computer, which phone's address, when, how long, in which language, with sound or not. Not the chat: it's in the box, and the collapse ID
    is an HMAC of it. The log has the start of the computer's ID, never an address. It keeps nothing on disk.
  - **Who may send, and to whom**: the request is signed with the computer's key (its ID is the key's hash, as when it signs in) over the
    body's hash, good for 2 minutes. The right to send to a phone is knowing its address (the device token, 32 random bytes): the phone gives it only to
    computers it's paired with, inside the encrypted channel. And the relay takes no text from the computer, only a box, so
    a stranger who did get an address could show "New message" and no words. Considered and left out: the
    relay keeping which computer may write to which phone. That comes with the list of devices (hgm-m6v72z), if at all; now a computer
    the phone forgot while it was offline can go on sending "New message" until it's told (as before).
  - **Limits** (`relay/push.go`, in memory): 120 at once and then one in 5 s for a computer, 60 and one in 10 s for a phone, 300 and 10 a second
    for all. Anyone can make a computer's key, so since Dec 29 only a computer the relay knows may send, those of one network without an email have 240 together, and the newcomers
    120 and one a second, out of everybody's (`docs/devices.md`, Strangers). One that isn't connected gets 503, not 403: servers try again only from 500 on.
  - **Kinds**: `kind` ("apple" or "google") goes with the address from the app (`POST /api/push`, on every connect), in
    `devices.json` (`push_kind`) and in the request. `env`: "sandbox" for Debug builds, "production" for Release, which TestFlight is; each has its own Apple server.
    TestFlight also needs `aps-environment` production, which Xcode puts in itself on export.
  - The computer tries again after 2, 10 and 30 s if the relay or Apple doesn't answer; an address Apple calls dead (410) is dropped.
  - Buttons in a note, the work on the lock screen, the widget: `docs/lock-screen.md`.
  - `lunokod push-test [--to <device>] [text]` sends one to every phone, or to that one, and says what came of it (no need for the server to run the same version).
    `tools/push-check.sh <key.p8> <team>`: the whole way with real pushes to a simulator with the app closed, one readable and one not
    (`PushTap/testReal`). Simulators on Apple silicon do get real pushes and run the extension.
  - The key on the relay: `docs/mine.md`. Without it the relay says "push: off" at its start and answers 503.
  - Sent when an answer ends (not after Stop), when Claude waits for you, and when it stopped unexpectedly. The open chat's own pushes don't show while the app is in
    front; a tap opens the chat, or, if it's about something that waits for the user, that very entry of the inbox (`entry` in the encrypted note). The title names who writes: "shop: Claude asks", not "shop: answer" (hgm-bhm8v2). A note names its computer too (`mac` in `userInfo`), and a tap goes over to it. The delegate uses the
    completion-handler methods: the async ones crashed on a tap. Not on the Mac app, which has no extension either.
  - **A tap always leads there** (hgm-zhsffg, Dec 31; the user: a tap on a banner in the open app didn't go over to that chat). The chat did change, under what was open over it: a document or a file from the computer, opened by UIKit, stayed, and so did a
    picture when the notification was about the very chat under it. Now `Push.clearPages` takes away everything over the window's own screen, whoever opened it, and waits until it's gone and no screen is just opening or closing before the path changes (tapped 30 ms after Back, the list stayed; `-demoMidway` in the test); so do project links and
    topics begun from a message. A task's or an inbox entry's page opens over what's there, as before, once nothing is coming or going (UIKit drops a presentation in the middle of another without a word); if it's open already, what's over it goes.
    The last tap counts (`RootView.go`). UI test `PushTap/testOver`, with `tools/push-tap.sh`.
