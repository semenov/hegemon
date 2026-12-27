# The Mac app and the iPad

The Mac app connects by itself to the server on the same Mac, and to another computer by digits or a pasted link (no QR scanner there; `docs/devices.md`); it keeps its key in a file
(`~/Library/Application Support/ai.semenov.hegemon/keys`, 0600): a development build has no keychain
entitlement (-34018). There's no screen-recording or accessibility permission here, so to look
at it launch it with `-shot <png>` (Debug): it writes its window every 2 s (glass backgrounds
don't come out). Mac-only bits are under `#if targetEnvironment(macCatalyst)`: borderless buttons
(the Mac draws a bezel otherwise), the window's size limits, Stop on right-click in the list, and
`WideSplit` (the user asked; was MacSplit): the chat list as a sidebar beside the open chat; the list's `path`
binding there replaces the chat instead of pushing. The iPad uses it too when its width is
regular (full screen, a wide half), the phone's stack when compact; the chat keeps its phone bar
there, and the chat is a column of 820 pt as on the Mac (`readable()`; the pairing screen
`readable(560)`). The iPad turns every way, the phone stays upright
(`UISupportedInterfaceOrientations_iPad`); `WideChat` opens a chat in landscape
(`TEST_RUNNER_TOWER_HOLD=1` holds it 20 s for `simctl io screenshot`: XCUITest's own screenshot
of landscape comes out sideways and cut). The simulator "iPad Pro 12.9 (3rd gen)" (iOS 26.5) is
the user's iPad. The app needs iOS 18 (ScrollPosition,
zoom transitions); an iOS 17 port was started for a 2017 iPad and dropped when it turned out
to be the 2018 one.
On the Mac the chat has its own header (`macHeader`) instead of the navigation bar, which turned
custom items into system buttons (a pill showed only "208k"). Since Dec 10 it looks as the phone's
bar (the user asked): the list button in a glass circle where Back is, `titleButton` (the name's
capsule) in the middle, `menu` (the ring or the balance coin) on the right; `SessionPill` is gone. Sheets get a
close button and Escape there (`macCloseButton`), since they don't swipe away. With the header
instead of the bar, the split view's "show the list" button is gone too: the header draws it
(`macSidebar` in the environment, Ctrl-Cmd-S). XCUITest clicks on
the Mac don't reach that header's pill (the user's real clicks do): for clicks there, launch the
app, let the user click, and read the log.
Return sends on the Mac, Shift- or Option-Return makes a new line. The text view takes Return
before onKeyPress, keyboardShortcut, UIKeyCommand and even UIApplication.sendEvent, so the
composer catches the "\n" once it's typed and reads Shift/Option from the keyboard
(`MacKeys`, GameController). XCUITest's synthetic Shift doesn't show there, so `ReturnSends`
checks only plain Return. Iterate on a test with `xcodebuild build-for-testing` once, then
`test-without-building` (no rebuild of the app and runner; `-derivedDataPath` with it too). UI tests run on the Mac too (`-destination 'platform=macOS,variant=Mac
Catalyst'`), but they share the app's settings: back them up (`defaults export ai.semenov.hegemon`)
before pairing it with a scratch server, and import them after.

The probe log is `~/Library/Logs/hegemon-app.log` there: in ~/Documents macOS asks before the app may open it, and a
newly installed app hung at launch with no window (Dec 23). Don't read `~/Documents/probe.log` from a shell either: it hangs the same way.
`-shot <path>.png` works while the app is behind others too. A sheet isn't among the scene's windows, so it isn't in the picture; the
log says when it opens (`window: key _UIBridgedPresentationWindow`). The settings panel was checked only so: it opens and doesn't crash, its look there wasn't seen.

**Animations aren't checked apart on the Mac** (the user, Dec 25): "I don't think we need to test animations on the Mac. If it works on the iPhone, it'll work fine on the Mac too." So motion is measured in the iPhone's simulator only;
on the Mac what's checked is that things are there, in place and can be pressed.

**Real clicks, typing, sheets and macOS's own windows** can be had in the virtual Mac without touching this one: `tools/vm.sh`, `docs/vm.md`.

**What's beside the list never touches it** (`besideList()` in Chrome.swift; hgm-3wt9ga, the user, Dec 27: "Ful screen on desktop", the chat cut by the screen's right edge). A scroll view at the left edge of the split
view's right part goes on under the list, with a safe area as wide as the list (420). SwiftUI lost count of it when the window's size changed while the chat was scrolled up from its end: the offset became -420 across, and the chat stood
420 pt to the right while the field and the capsule stayed. At the chat's end it didn't happen (`scrollTo(edge:)` sets it right). A point of padding keeps the scroll view beside the list, on the iPad too. A new page pushed there: `besideList(isBesideList)`.
`-demoGeometry YES` logs the scroll views' frames, offsets and insets. To see it: the virtual Mac with a server of `stage-questions.py` in it (`-localSocket`), `screen key ctrl+cmd+f`, the scroll bar dragged up. On the iPad `WideChat/testTurns`.
In full screen, with the pointer at the top, macOS slides the menu and the window's title strip over the app's top; it's gone when the pointer leaves. That's the system's way, the app isn't told, and it's left so.

**Quitting with a panel open** (hgm-d9ge86, Dec 25): AppKit refuses it while a sheet is open, any of them: Cmd-Q did nothing, and
a restart of the Mac stopped at "Hegemon interrupted restart". `MacWindow.sheetsLetQuit` clears `preventsApplicationTerminationWhenModal` on each
sheet's window as it opens. Tried in the virtual Mac: the settings, a panel and a question over them, the folder window, a restart. So `onDisappear` doesn't come then:
what a panel saves only there is lost by quitting (the model picked in `ModelSheet`). For a restart from ssh: `osascript -e 'tell application "loginwindow" to «event aevtrrst»'`,
then `screen click "Restart @ Cancel"`; macOS asks first and waits a minute.

## Mac audit, Dec 23 (only point 1 fixed)

The user asked for an analysis of how convenient the Mac app is, before any change to the interface. The list below
was shown to them with the question whether to fix the six broken things first; **not answered yet: ask
before changing the interface**.

Broken (seen in a test copy, unless said otherwise):
1. (Fixed Dec 24: the session panel and the limits with hgm-vs5vka, "About the project" from the list and from a draft with
   hgm-x4gx69; checked in a test copy, which without the fix went down in both places.) They crashed the Mac app: "No Observable
   object of type AppStore found". A sheet there doesn't get the store from the environment: **the content of every new
   `.sheet` or `.fullScreenCover` that reads `@Environment(AppStore.self)`, itself or in a view inside, needs `.environment(store)`**.
   All of them were looked through on Dec 24: the others pass it or don't read it (attach, secret, background, rules, pictures).
2. No model picker by the box (the session panel's Model row has it): the composer opens (`Composer.expanded`) only with the on-screen keyboard, which never comes on the Mac, and since Dec 24 after dictation.
3. The field stops at 3 lines, for the same reason.
4. A pasted file does nothing; with an icon on the clipboard too (Finder probably adds one, not checked) the icon
   is attached as a picture.
5. No drop of files (from the code: nothing handles it).
6. Pairing froze the window ~35 s, once: `ProcessInfo.hostName` in `AppStore.pair` does a reverse DNS lookup on the main thread.

Awkward, with what was suggested: right click on a row has Pin, Archive, About (add Rename, Delete, Show in Finder);
none on tasks, pictures, message bubbles; Secret hides in the plus's right click (a small menu on a plain
click); no ⌘N, ⌘F, ⌘1-9; "/co" + Return sends "/co" (arrows, Tab, Return to pick); Return with text selected makes
a new line instead of sending (`onChange` expects one character more); opening a chat doesn't focus the field, a
click in the chat takes the focus away; no notifications; pictures are saved to Photos; a folder picked as a file is ignored silently.

Not checked: real clicks, trackpad swipes and scrolling, dragging tasks, Escape, the file picker's window, dictation. (Dictation didn't work at all; fixed Dec 27, `docs/dictation.md`, The microphone on the Mac.)

How to test there: UI tests need Automation Mode, which asks for the password at the Mac (`automationmodetool`);
without it they time out and leave a password prompt on the screen. What worked: a copy of `ios/` with its own bundle id, key folder
(Keychain.swift) and log path (Log.swift: `~/Documents/probe.log` waits on a permission prompt in a new app), run beside the real app,
with a small driver inside it that takes commands from a file. It's in `/tmp/hgaudit` while that lasts (`ios/Hegemon/Driver.swift`,
`Touch.swift`, `t.sh build`, `go.sh <chat>`, `d.sh`; its scratch server is stopped). Synthetic mouse events and touches
don't press SwiftUI buttons there (touches do focus the field), so hooks open the panels; sheets are windows of their own, to be captured apart.

A smaller way for one screen (Dec 24, the field's colors): copy `ios/` (and `backend/russian.json` beside it) to a scratch folder, change the bundle
id, `PRODUCT_NAME`, the URL scheme, the key folder and the log's name, and add a debug function that types with `insertText` into the text view and draws the window's
layer to a PNG. Pairing with a scratch server takes about 40 s (point 6 above): wait for `currentMac` in its defaults.
Such a copy ties itself to the real server even when started with `-pairLink` to a scratch one, and stays on it: set `currentMac` in its defaults to the scratch server's id and `forgotThisMac` to true, look at `hegemon devices`,
and afterwards take its entry away by id (`hegemon devices revoke <id>`: its name differs from the user's Mac only in capitals).
For a sheet's look (it isn't in `-shot`): on `UIWindow.didBecomeVisibleNotification` draw the notification's window to a PNG 3 s later. Such a copy
builds without the user's signing (`CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM=`, the HegemonNotify dependency taken
out of project.yml) and opens behind the other windows with `open -g -n`.
