# Lunokod

https://lunokod.app

(Formerly Tower: the command, the bundle id and the relay still use that name.)

An experimental iPhone chat for Claude Code sessions on your Mac (a companion to hangar).
Each chat is `claude -p` in stream-json mode, run in a project folder in auto mode; everything
it does streams to the phone through Tower's relay, end-to-end encrypted.

```
iPhone (Lunokod) ──wss──▶ lunokod.semenov.ai ◀──wss── Mac (hegemon serve) ──stdin/stdout──▶ claude -p …
                └─https─▶ (encrypted files) ◀─https─┘
```

## Relay

`relay/` is the server between them, deployed with [homebase](https://github.com/semenov/homebase):
`cd relay && homebase deploy` (settings in `relay/homebase.toml`; `../tools/go.sh test ./...` first). It
forwards frames it can't read: the Mac signs in with the Ed25519 key its ID is the hash of, and
the phone and Mac agree on keys the relay never sees. New projects are named on the computer, by the chat's own agent;
versions up to 0.1.1 still have the relay do it, and send it the start of the first message (`relay/names.go`). It also keeps, for the record, an email with its computers
and the names of their devices, and sends the sign-in letters (`docs/devices.md`). Files the phone sends go around the 4 MB
frames: encrypted on the phone with a key only the Mac gets, uploaded with a token the Mac signed,
fetched and deleted by the Mac (or gone after an hour). `/pair` turns `hegemon pair`'s link into a
button that opens the app.

## Setup

On the computer, a Mac (macOS 13 or later) or Linux with systemd:

```sh
curl -fsSL https://lunokod.semenov.ai/install | sh
```

It shows a code for the phone; updates come by themselves (`docs/release.md`). From the sources (Go 1.27):

```sh
make install         # builds ~/.local/bin/hegemon, and tower as a link to it (a running service goes over to it by itself once idle)
hegemon install      # runs `hegemon serve` now and at login (LaunchAgent), shows a code for the phone; log: ~/Library/Logs/hegemon.log
hegemon login        # signs this computer in by email: open the link in the letter on any device (`logout` signs it out)
hegemon pair         # QR code, nine digits and a hegemon:// link for the app; the Mac app on this Mac connects by itself
hegemon uninstall    # removes the service; asks about the chats, the projects stay
hegemon devices      # what's connected; `devices rename`, `devices revoke`
```

From the sources on a Linux machine (x86_64 or arm64, with systemd): `make linux HOST=me@server` on the Mac, then `~/.local/bin/hegemon install` there; what else it needs is in `docs/linux.md`.

Config: `~/.config/hegemon/config.json` (`projects_dir`, default `~/Dev`; `permission_mode`, default
`auto`; `model`; `relay`, default `wss://lunokod.semenov.ai`). Chats are kept in
`~/Library/Application Support/hegemon/chats` (deleted ones move to `chats/deleted/`, nothing is
removed; a daily copy is in `backups/`, `hegemon backup` lists them and restores: `docs/storage.md`), the last known usage limits in `limits.json`, pictures as sent in `images/`, files from the phone in
`files/<chat>/<message>/` (Claude gets their paths and may read that folder); Claude's own
transcripts stay where Claude keeps them, so `claude --resume <chat id>` works too.

Dictation is recognized on the device itself, iPhone, iPad or Mac, by GigaAM v4 (MIT; Russian with English) in
Core ML, which the app downloads once (483 MB). A device that doesn't manage leaves it to the computer, if you choose so:
the sound goes there end-to-end encrypted and isn't kept (`docs/dictation.md`). There it can also be recognized by
GigaAM Multilingual v2 (MIT) or Nemotron 3.5 ASR (OpenMDW 1.1), chosen in the settings, for some forty languages together.

For that the server downloads a model of its own when asked to (290 to 850 MB; the program that runs it: `voice/`). An older
way, which no app asks for now: GigaAM v4 in steno, a separate
service on the Mac: `steno app add hegemon` gives the key, kept in `~/.config/hegemon/steno.key`. Without it or
when it fails, Whisper does it. `"dictation": "whisper"` in the config uses only Whisper. Sound quieter than
`dictation_gate` (default -50 dB) isn't given to GigaAM. With `"keep_dictations": true`
every recording is kept with its text in `dictations/<day>/`; `hegemon dictations [days]` sums up the minutes.

Secrets sent from the app (the plus, Secret) are kept in `secrets/`, one file each, readable only by
you; Claude gets a name, not the value. `hegemon secret` lists them and runs commands with them.

Each chat keeps to its project: asked for work that belongs to another one, Claude offers to move it to
that project's chat (`hegemon handoff`), once you agree. A chat that has grown long compacts itself between answers
(from 200k tokens); all of it stays on the screen.

Work asked for in a project's chat becomes tasks (`hegemon task`): each is done in a conversation of its own
and, in a project with git in its own folder, in a copy of it (a git worktree), merged when it is ready, while the chat stays free to talk in. Say in the
chat "I want this in parallel", and two or three go at once instead of one after another, by the project's own rules on what they share
(`hegemon parallel`). The list shows what's done today, in progress, next, and what needs you.

## App

```sh
cd ios
cp Local.xcconfig.example Local.xcconfig   # your Team ID
xcodegen generate
xcodebuild -scheme Hegemon -configuration Debug -destination 'id=<udid>' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device <udid> build/device/Build/Products/Debug-iphoneos/Hegemon.app
# pair without the camera (Debug builds):
xcrun devicectl device process launch --device <udid> ai.semenov.hegemon -- -pairLink "$(hegemon pair --no-wait | grep -o 'hegemon://[^ ]*')"
```

Debug builds also take `-openChat <id>` to open a chat at launch, and a few `-demo...` flags that
drive the app by themselves for recording (see docs/testing.md). Gestures are driven by the UI tests in
`ios/HegemonUITests`.

## How it works

- `backend/claude.go`: one `claude -p --input-format stream-json --output-format stream-json
  --include-partial-messages --replay-user-messages --permission-mode auto --permission-prompt-tool stdio`
  per chat. Its output becomes items (user, text, thinking, tool, ask, notice, turn); every change
  is an event with a sequence number. Permission prompts and AskUserQuestion arrive as
  `can_use_tool` control requests and are answered from the phone. Idle processes stop after
  a day; the next message resumes the chat with `--resume` (its Claude session is
  `meta.session`; `POST /api/chats/<id>/reset` starts a new one, keeping the history on screen).
  Context size and limits come from the stream (`usage`, `contextWindow`, `rate_limit_event`).
- `backend/subscribe.go`: the phone subscribes (`SUB /chats`, `SUB /chats/<id> {after}`); events
  are pushed every 40 ms with text deltas merged; of the list and the tasks only what changed
  (`backend/changes.go`, `docs/traffic.md`). A reconnect catches up from its sequence number,
  or gets a snapshot.
- `ios/Hegemon/Model/Store.swift`: applies pushes, reveals streamed text smoothly, reconnects and
  resubscribes on its own.
- Test against a running `hegemon serve`:
  `TOWER_E2E_LINK="$(hegemon pair --no-wait | grep -o 'hegemon://[^ ]*')" TOWER_E2E_PROJECT=<name> TOWER_E2E_DIR=<dir> ../tools/go.sh test -run TestChatE2E -v`

Fonts: Exo 2 and JetBrains Mono, both under the SIL Open Font License (ios/Hegemon/Fonts/OFL-*.txt).
