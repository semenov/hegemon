# Secrets and push notifications

- Secrets (`backend/secrets.go`, `Views/SecretSheet.swift`; the user asked, Dec 22): the plus,
  Secret, Paste (attached at once; typed, with Add), and the message says what it is ("the token from
  Telegram"): no name to type, the user didn't want one. On the Mac app: right click on the plus. The value goes beside
  the text (`secrets` in the message, end to end encrypted as the rest) into
  `secrets/<id>.json` in the state folder (0600; not the Mac's keychain: its dialogs would wait on
  the Mac), the chat keeps only the ID (`Item.secrets`), Claude gets `secretsNote` with the ID, names it
  and uses it by `hegemon secret run NAME -- command`: an environment variable, `•••` in the output
  (`redactor`: also in pieces, base64, URL-escaped). `secret write NAME .env` only where git ignores
  the file; `list`, `rm`, `name --replace`. A secret belongs to the chat's folder and moves with a
  rename (`moveFolder`); deleting a project leaves its secrets. `secretsPrompt` (new chats, old ones after a
  compact) tells Claude of them. It stops leaks by accident, not a Claude set on reading the file.
  Talked over and not built: a card when Claude needs one, a list in the project's panel, asking before each use, a
  warning when a message looks like it has a key in it. `TestSecrets`, `TestRedactor`;
  `TOWER_SEND_SECRET=<value>` in `TestSend`; `SecretAttach` drives it (`TEST_RUNNER_TOWER_SECRET`).

- Push notifications (`backend/push.go`, `Net/Push.swift`): the Mac sends them to APNs itself
  (no relay) with the team's APNs key, `~/.config/hegemon/AuthKey_<key id>.p8` (picked up within a minute, no restart; the team key `Y7LQW83QTG` from `~/Downloads`; an APNs key, not an App Store Connect API key: the team has none, so signing a new App ID needs Xcode signed in to the Apple ID), and `apns_team` in the
  config; `hegemon push-test` checks it. The phone gives its token on every connect
  (`POST /api/push`, kept per device in `devices.json`; "sandbox" for Debug builds). Sent when an
  answer ends (not after Stop), when Claude waits for you, and when it stopped unexpectedly; the
  text is a plain preview, the project and the start of the answer (the user chose that over an
  encrypted one). The open chat's own pushes don't show while the app is in front; a tap opens
  the chat. The delegate uses the completion-handler methods: the async ones crashed on a tap.
  Not on the Mac app; the entitlement is only for `iphoneos`, so the simulator gets no token
  (`xcrun simctl push` still works, `PushTap` drives it).
