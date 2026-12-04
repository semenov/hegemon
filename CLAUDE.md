# Tower

Experimental iPhone chat for Claude Code sessions on the Mac, a sibling of `~/Dev/hangar` (the
same E2E crypto; its own relay `wss://tower.semenov.ai` in `relay/`, which began as hangar's). If
it turns out well it may be merged into hangar. README.md has setup and the architecture; this file is what a new session needs to keep
working the way we have been.

## How we work

- The user tests on their iPhone. After every change that touches the app: build, check it in the
  simulator when it is visual, then install on the phone and launch it (commands below), and
  commit. Tell the user it is installed and what to look at.
- Verify motion and layout from the simulator, not by guessing: screenshots, and for animations
  record video (`xcrun simctl io <sim> recordVideo`), extract frames with ffmpeg and measure
  positions frame by frame with PIL (numpy is not installed). This found several real bugs.
- Gestures (drags, swipes, pulls) can't be made with simctl: write an XCUITest in
  `ios/TowerUITests` that drives them (`press(forDuration:thenDragTo:withVelocity:...)`), record
  video while it runs, and look at the frames. Values for the test go in as `TEST_RUNNER_<NAME>`:
  `TEST_RUNNER_TOWER_CHAT=<id> xcodebuild test -scheme Tower -destination ... -derivedDataPath build/sim -only-testing:TowerUITests/ViewerGestures`
- Commit after each finished change, message in the existing style, with the attribution
  trailers the session gives.
- `tower install` (LaunchAgent) was refused by the auto-mode classifier; don't retry it. The real
  `tower serve` runs via nohup from `backend/` using `~/.config/tower` and `~/Dev`. Never kill it
  on your own (sessions from the phone are its children, this one too); when the user asks for a
  restart, run `tools/restart-serve.sh` detached, it waits for the answer to finish. Only kill test servers started
  with a scratch `TOWER_STATE` (check `ps eww <pid> | grep scratch`).

## Build and deploy

```sh
cd ios && xcodegen generate            # after adding files or changing project.yml
# simulator (iPhone, iOS 18+): BF984ED2-4F94-481B-8814-49C17566C708
xcodebuild -scheme Tower -configuration Debug -destination 'platform=iOS Simulator,id=<sim>' -derivedDataPath build/sim build
# the user's iPhone: 00008140-0011744E3EDB001C
xcodebuild -scheme Tower -configuration Debug -destination 'id=00008140-0011744E3EDB001C' -derivedDataPath build/device -allowProvisioningUpdates build
xcrun devicectl device install app --device 00008140-0011744E3EDB001C build/device/Build/Products/Debug-iphoneos/Tower.app
xcrun devicectl device process launch --device 00008140-0011744E3EDB001C --terminate-existing ai.semenov.tower
cd backend && go build -o tower . && go vet ./...
cd relay && go test -race ./... && homebase deploy      # the relay, to tower.semenov.ai on thor
```

The relay is deployed with homebase (`relay/homebase.toml`, files in the `/data` volume).
`homebase status --prod` / `homebase logs --prod` from `relay/`; `curl https://tower.semenov.ai/healthz`
shows connected Macs, phones and stored files.

Test setup without touching the real one: a separate server with its own state, paired to the
simulator, and messages sent from the Go test client.

```sh
S=<scratch dir>; cd backend
TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json nohup ./tower serve > $S/serve.log 2>&1 &
LINK=$(TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json ./tower pair --no-wait | grep -o 'tower://[^ ]*')
xcrun simctl launch <sim> ai.semenov.tower -pairLink "$LINK"          # pair the simulator
TOWER_E2E_LINK="$LINK" TOWER_SEND_CHAT=<id> TOWER_SEND_TEXT="..." go test -run TestSend -count=1   # or TOWER_SEND_PROJECT=<name> for a new chat;
# TOWER_SEND_IMAGE=<jpeg> attaches a picture and checks it comes back full size;
# TOWER_SEND_FILE=<path> (with TOWER_STATE) sends a file through the relay and checks the Mac saved it
```

Debug launch args (Debug builds only): `-pairLink <link>`, `-openChat <id>|draft:<project>`,
`-demoKeyboard YES` (opens then closes the keyboard, for recording), `-demoPicker YES` (keyboard,
then the photo picker, then closes it), `-demoAttach YES` (two generated pictures in the composer; `-demoFile YES` adds a text file,
`-demoSend YES` sends them with `-demoText <text>`), `-demoViewer YES` (opens a
message's picture full screen), `-demoCopy YES` (prints the
clipboard plain text and HTML for the last answer). `TOWER_DEBUG=1` on the server logs requests
and pushes.

## Design (keep it consistent)

- One chat per project for now: the project name is the chat's name (no generated titles), and
  picking a project that has a chat opens it. Several chats per project would need git worktrees.
- Deleting a chat removes nothing from the Mac (the user asked): it leaves the list, its history
  moves to `chats/deleted/`, its pictures and files and Claude's transcript stay.
- The chat's session panel (`SessionSheet`, opened by `SessionPill` top right: two gauges with
  values and captions, the context in k and the 5-hour limit in percent (the user asked for
  both there; "—" while unknown). The context is colored by
  `ContextLevel` from the size in tokens, not the share of the window: green under 100k, blue
  to 250k, yellow to 500k, red above, because every step re-reads the whole context, so its
  cost to the limits grows with the size; the user wanted it more serious than a system menu): context used of the window
  (from Claude's last message usage and the result's `contextWindow`; at startup read from
  Claude's transcript, windows remembered per model), the 5-hour and weekly limits (kept in
  `limits.json` across restarts), Compact
  (sends `/compact`) and Start fresh (`POST /api/chats/:id/reset`: a new Claude session in
  `meta.session`, the history stays on screen). A `/clear` typed in the chat is followed too.
- The composer's plus opens `AttachSheet` (the user wanted it more serious than a system menu, with
  the latest photos right there): a strip of the last 40 library photos (tap to pick, numbered in
  order, up to 4 per message), Files, Photos (the system picker) and Camera; press and hold a photo to see it whole only while the finger is down (`PeekArea`/`PeekOverlay`, UIKit over the window; the user didn't want a context menu). The panel goes
  first, then the picker it asked for opens (`afterAttach`, one sheet at a time).
- Dark graphite, not black: ground `#161618`, surface `#212125`, raised `#2C2C31`, user bubble
  `#2E2E34`, code background `#0F0F11`. Colors: mint `#5CF2CF` (alive/working, bullets, list
  numbers), violet `#9D8CFF` (project names, glow, quote bars), pink `#FF6BA8` (waiting for you),
  link blue `#79B8FF`, inline code lavender `#C9B8FF`. Mint→violet gradient (`Theme.aurora`) only
  on primary buttons. All in `Views/Theme.swift`.
- Fonts: Exo 2 for everything, JetBrains Mono for code (OFL, `ios/Tower/Fonts`, registered via
  `UIAppFonts` in project.yml). All sizes go through `Fonts.scale` (1.12): use `.ui(size)` /
  `.code(size)` and `Fonts.ui/italic/code`, never `.system`.
- Motif: the tower beacon (`Beacon` in Theme.swift). The icon is rendered by
  `swift tools/Icon.swift ios/Tower/Assets.xcassets/AppIcon.appiconset/icon.png`: dark tower
  against a violet-to-pink twilight, mint beacon with beams. The user wanted it bright.
- Streaming should feel smooth: text is revealed on a CADisplayLink (`FrameTicker`, 120 Hz,
  `CADisableMinimumFrameDurationOnPhone`) by time, with a fading newest edge (`ItemBox.fade`,
  `Prose.applyFade`); the chat follows growth with a spring and stops following while the user
  reads above.

## Things that bit us (don't undo them)

- Composer and keyboard: the chat and draft screens `ignoresSafeArea(.keyboard)`; `Composer`
  lifts itself by `keyboard` from `keyboardWillChangeFrame`, animated with `.keyboardOpen`
  (fitted to the real keyboard) and `.keyboardClose` (the same curve reversed, which the user
  asked for). The state change must be in `DispatchQueue.main.async`: inside the keyboard's
  animation block UIKit takes it over. `expanded` (two-row composer) changes in the same
  transaction, or it re-animates the position on another curve.
- A view removed with a transition fades where it was instead of moving with its parent: keep
  such views in the layout and fold them (the model pill in the composer).
- Answer prose is one UITextView (`RichText`) per run of prose blocks so selection spans
  paragraphs and lists; code, tables and quotes are separate views. Quotes are parsed
  recursively (`MD.Block.quote([Block])`). Bullets are a drawn `●`, so `PlainCopyTextView.copy`
  writes plain text ("• ", "1. ") and HTML (`Clipboard.render`) to the pasteboard.
- Models.swift uses explicit CodingKeys: a snake_case decoding strategy would rewrite the keys of
  tool-input dictionaries.
- The relay frame limit is 4 MB; Relay.swift decrypts each frame once (the nonce counter is
  strict).
- Times: a tool card shows how long it ran (`duration_ms`, counted on the Mac from the moment
  its input is complete; live after 3 s). Every message has its time under it (your bubble;
  the answer's footer: time · duration · cost), and a quiet day label ("Today", "Yesterday",
  a weekday, a date) sits above the first message of each day (`TimeStamp` in ChatView.swift). Inside an answer,
  a step that ends a minute or more after the last time shown gets its end time under it. Times
  are always under what they belong to (the user asked for one place).
- Thinking: while it streams the status line says "Thinking"; the thinking row only appears with
  text, without its own header, and becomes "Thought for N s" after.

## Ideas not done yet

Voice input button, push notifications, importing hangar/terminal sessions.
