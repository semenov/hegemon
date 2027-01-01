# Building Lunokod from its sources, settings, where things are kept, how it works

What the README had until Dec 31, 2026 (hgm-as7zgs), when it became a page for somebody who has just come. For people, so no notes of ours here.

## The parts

```
iPhone (Lunokod) ──wss──▶ lunokod.semenov.ai ◀──wss── computer (lunokod serve) ──stdin/stdout──▶ claude, codex, opencode, agy
                └─https─▶ (encrypted files) ◀─https─┘
```

| Folder | What |
|---|---|
| `backend/` | the server on your computer, the command `lunokod` (Go) |
| `relay/` | the server between the computer and the devices (Go) |
| `ios/` | the app for iPhone, iPad and Mac (Swift) |
| `android/` | the app for Android and the window for Linux (Kotlin): `docs/android.md`, `docs/linux-app.md` |
| `web/` | the page in a browser (TypeScript): `docs/web-app.md` |
| `voice/` | the program that recognizes dictation on the computer: `docs/dictation.md` |
| `protocol/` | examples of what's sent, for the tests of every app; the protocol itself: `docs/protocol.md` |

The project was called Tower, then Hegemon: some names that programs sign or ask for still are (`docs/renaming.md`).

## The server

Go 1.27, on the computer itself, a Mac or Linux:

```sh
make install         # builds ~/.local/bin/lunokod, and hegemon and tower as links to it (a running service goes over to it by itself, in ten minutes at most)
lunokod install      # runs `lunokod serve` now and at login (LaunchAgent or systemd), shows a code for the phone
lunokod login        # signs this computer in by email: open the link in the letter on any device (`logout` signs it out); not obligatory
lunokod pair         # QR code, nine digits and a lunokod:// link for the app; the Mac app on this Mac connects by itself
lunokod web          # opens the page in a browser on this computer
lunokod devices      # what's connected; `devices rename`, `devices revoke`
lunokod uninstall    # removes the service; asks about the chats, the projects stay
```

If the terminal doesn't find `lunokod`, it's `~/.local/bin/lunokod`. A server built so doesn't update itself: build it again.
From a Mac to a Linux machine: `make linux HOST=me@server`, then `~/.local/bin/lunokod install` there; what else it needs is in `docs/linux.md`.

## The app for iPhone, iPad and Mac

```sh
cd ios
cp Local.xcconfig.example Local.xcconfig   # your Team ID
xcodegen generate
xcodebuild -scheme Lunokod -configuration Debug -destination 'id=<udid>' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device <udid> build/device/Build/Products/Debug-iphoneos/Lunokod.app
# pair without the camera (Debug builds):
xcrun devicectl device process launch --device <udid> app.lunokod -- -pairLink "$(lunokod pair --no-wait | grep -o 'lunokod://[^ ]*')"
```

iOS 18 or later. The ids `app.lunokod…` in `ios/project.yml` belong to our Apple team: with another team, put ids of your own there. Notifications from our relay don't reach such a build, they're signed for our id.

Debug builds also take `-openChat <id>` to open a chat at launch, and a few `-demo...` flags that drive the app by themselves for recording (`docs/testing.md`).
Gestures are driven by the UI tests in `ios/LunokodUITests`.

## The relay

`relay/` is deployed with [homebase](https://github.com/semenov/homebase): `cd relay && homebase deploy` (settings in `relay/homebase.toml`; `../tools/go.sh test ./...` first).

- It forwards frames it can't read: the computer signs in with the Ed25519 key its ID is the hash of, and the device and the computer agree on keys the relay never sees.
- It keeps, for the record, an email with its computers and the names of their devices, if one was given, and sends the sign-in letters (`docs/devices.md`).
- Files a device sends go around the 4 MB frames: encrypted on the device with a key only the computer gets, uploaded with a token the computer signed, fetched and deleted by the computer (or gone after an hour).
- `/pair` turns `lunokod pair`'s link into a button that opens the app.
- New projects are named on the computer, by the chat's own agent. Servers up to 0.1.1 have the relay do it, and send it the start of the first message (`docs/projects-list.md`).

## Settings

`~/.config/lunokod/config.json`:

| Key | What |
|---|---|
| `projects_dir` | the folder of projects, `~/Dev` by default; `lunokod folder <folder>` changes it |
| `permission_mode` | Claude Code's, `auto` by default |
| `model` | for new chats |
| `relay` | `wss://lunokod.semenov.ai` by default |
| `updates` | `"off"`: a released server doesn't look for newer versions |

## Where things are kept

In the state folder, `~/Library/Application Support/lunokod` on a Mac, `~/.local/state/lunokod` on Linux:

- `chats/`; deleted ones move to `chats/deleted/`, nothing is removed. A daily copy is in `backups/`: `lunokod backup` lists them and restores (`docs/storage.md`).
- `images/`, pictures as sent; `files/<chat>/<message>/`, files from the phone: the agent gets their paths and may read that folder.
- `limits.json`, the last known usage limits.
- `secrets/`, one file each, readable only by you: secrets sent from the app (the plus, Secret). Each is a project's or for all projects. The agent gets a name, not the value. `lunokod secret` lists them and runs commands with them.

The log: `~/Library/Logs/lunokod.log`, on Linux `~/.local/state/lunokod.log`. Claude's own transcripts stay where Claude keeps them, so `claude --resume <chat id>` works too.

## Dictation

Recognized on the device itself, iPhone, iPad or Mac, by GigaAM v4 (MIT; Russian with English) in Core ML, which the app downloads once (483 MB). A device that doesn't manage leaves it to the computer, if you choose so:
the sound goes there end-to-end encrypted and isn't kept. There it can also be recognized by GigaAM Multilingual v2 (MIT) or Nemotron 3.5 ASR (OpenMDW 1.1), chosen in the settings, for some forty languages together.
For that the server downloads a model of its own when asked to (290 to 850 MB; the program that runs it: `voice/`).

An older way, which no app asks for now: GigaAM v4 in steno, a separate service on the Mac. `steno app add lunokod` gives the key, kept in `~/.config/lunokod/steno.key`. Without it or when it fails, Whisper does it.
`"dictation": "whisper"` in the config uses only Whisper. Sound quieter than `dictation_gate` (default -50 dB) isn't given to GigaAM. With `"keep_dictations": true` every recording is kept with its text in `dictations/<day>/`;
`lunokod dictations [days]` sums up the minutes. All of it: `docs/dictation.md`.

## Chats and tasks

- Each chat keeps to its project: asked for work that belongs to another one, the agent offers to move it to that project's chat (`lunokod handoff`), once you agree (`docs/other-projects.md`).
- A chat that has grown long compacts itself between answers (from 200k tokens); all of it stays on the screen (`docs/engines.md`).
- Work asked for in a project's chat becomes tasks (`lunokod task`): each is done in a conversation of its own and, in a project with git in its own folder, in a copy of it (a git worktree), merged when it is ready, while the chat stays free to talk in.
- Say in the chat "I want this in parallel", and several go at once instead of one after another, by the project's own rules on what they share (`lunokod parallel`; `docs/task-queue.md`).

## How it works

- `backend/claude.go`: one `claude -p --input-format stream-json --output-format stream-json --include-partial-messages --replay-user-messages --permission-mode auto --permission-prompt-tool stdio` per chat.
  - Its output becomes items (user, text, thinking, tool, ask, notice, turn); every change is an event with a sequence number.
  - Permission prompts and AskUserQuestion arrive as `can_use_tool` control requests and are answered from the phone.
  - Idle processes stop after a day; the next message resumes the chat with `--resume` (its Claude session is `meta.session`; `POST /api/chats/<id>/reset` starts a new one, keeping the history on screen).
  - Context size and limits come from the stream (`usage`, `contextWindow`, `rate_limit_event`).
- The other agents: `docs/codex.md`, `docs/opencode.md`, `docs/antigravity.md`; what works with which: `docs/parity.md`.
- `backend/subscribe.go`: the phone subscribes (`SUB /chats`, `SUB /chats/<id> {after}`); events are pushed every 40 ms with text deltas merged; of the list and the tasks only what changed (`backend/changes.go`, `docs/traffic.md`).
  A reconnect catches up from its sequence number, or gets a snapshot.
- `ios/Lunokod/Model/Store.swift`: applies pushes, reveals streamed text smoothly, reconnects and resubscribes on its own.

## Checks

`tools/test.sh` runs the server's tests, `tools/test-app.sh` the app's logic; the rest is in `docs/testing.md`. Against a running `lunokod serve`, from `backend/`:

```sh
LUNOKOD_E2E_LINK="$(lunokod pair --no-wait | grep -o 'lunokod://[^ ]*')" LUNOKOD_E2E_PROJECT=<name> LUNOKOD_E2E_DIR=<dir> ../tools/go.sh test -run TestChatE2E -v
```
