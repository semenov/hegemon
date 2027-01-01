# Examples of the protocol

What the server sends, recorded, with invented contents. The tests of every app read these files, so that the server and the apps can't part unnoticed. What it all means: `docs/protocol.md`.

- `crypto.json`: made-up keys and what follows from them: the handshake, the proof of a new device, sealed messages (one from the device, one from the computer as it is, one packed), a notification, the digits.
- `chat.json`: a chat whole, with an item of every kind, one of a kind nobody knows, and a task in every stage. `events.json`: what follows it.
- `list.json`: the list. `list_change.json`: what follows it.
- `replies.json`: the end of an answer taken apart into what's shown and the ready answers, also while it's being written. By hand, not by the server's test.
- `links.json`: where a link or a picture leads, however its path is written: spaces, brackets, %20, <...>. By hand too.
- `answers.json`: answers to requests, a good one and an error.

In each, `message` is what comes, and `shows` what an app has to make of it: `rows` the chat's feed in its order and what each row is, `cards` what's folded into which, `asks` an answer's question and its ready answers, `tasks` how each stands.

Who reads them: the server (`backend/examples_test.go`, which also writes them), our app (`ios/LunokodTests/ProtocolTests.swift`). An app for Android takes this folder into its tests as it is.

The server's test fails when what it sends isn't what stands here. If that's on purpose, from `backend/`:

```sh
WRITE_EXAMPLES=1 ../tools/go.sh test -count=1 -run TestExample .
```

Look at the diff: it's what every app gets from then on. Then the apps' tests.
