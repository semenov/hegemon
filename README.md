# Tower

An experimental iPhone chat for Claude Code sessions on your Mac (a companion to hangar).
Each chat is `claude -p` in stream-json mode, run in a project folder in auto mode; everything
it does streams to the phone through hangar's relay, end-to-end encrypted.

```
iPhone (Tower) ──wss──▶ hangar.semenov.ai ◀──wss── Mac (tower serve) ──stdin/stdout──▶ claude -p …
```

## Setup

```sh
cd backend && go build -o tower . && cp tower ~/.local/bin/
tower install        # runs `tower serve` now and at login (LaunchAgent); log: ~/Library/Logs/tower.log
tower pair           # QR code / tower:// link for the app
```

Config: `~/.config/tower/config.json` (`projects_dir`, default `~/Dev`; `permission_mode`, default
`auto`; `model`). Chats are kept in `~/Library/Application Support/tower/chats`; Claude's own
transcripts stay where Claude keeps them, so `claude --resume <chat id>` works too.

## App

```sh
cd ios
cp Local.xcconfig.example Local.xcconfig   # your Team ID
xcodegen generate
xcodebuild -scheme Tower -configuration Debug -destination 'id=<udid>' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device <udid> build/device/Build/Products/Debug-iphoneos/Tower.app
# pair without the camera (Debug builds):
xcrun devicectl device process launch --device <udid> ai.semenov.tower -- -pairLink "$(tower pair --no-wait | grep -o 'tower://[^ ]*')"
```

Debug builds also take `-openChat <id>` to open a chat at launch, and `-demoKeyboard YES` to open and
close the keyboard by themselves (for recording the motion), and `-demoCopy YES` to print what copying
the last answer puts on the clipboard.

## How it works

- `backend/claude.go`: one `claude -p --input-format stream-json --output-format stream-json
  --include-partial-messages --replay-user-messages --permission-mode auto --permission-prompt-tool stdio`
  per chat. Its output becomes items (user, text, thinking, tool, ask, notice, turn); every change
  is an event with a sequence number. Permission prompts and AskUserQuestion arrive as
  `can_use_tool` control requests and are answered from the phone. Idle processes stop after
  20 minutes; the next message resumes the chat with `--resume`.
- `backend/subscribe.go`: the phone subscribes (`SUB /chats`, `SUB /chats/<id> {after}`); events
  are pushed every 40 ms with text deltas merged. A reconnect catches up from its sequence number,
  or gets a snapshot.
- `ios/Tower/Model/Store.swift`: applies pushes, reveals streamed text smoothly, reconnects and
  resubscribes on its own.
- Test against a running `tower serve`:
  `TOWER_E2E_LINK="$(tower pair --no-wait | grep -o 'tower://[^ ]*')" TOWER_E2E_PROJECT=<name> TOWER_E2E_DIR=<dir> go test -run TestChatE2E -v`

Fonts: Exo 2 and JetBrains Mono, both under the SIL Open Font License (ios/Tower/Fonts/OFL-*.txt).
