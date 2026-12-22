# The Mac app and the iPad

The Mac app pairs by pasting the link (no QR scanner there); it keeps its key in a file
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
of landscape comes out sideways and cut). The user's iPad is a 2018 iPad Pro 12.9" (3rd gen, A12X) on iPadOS 26, its last; the
simulator "iPad Pro 12.9 (3rd gen)" (iOS 26.5) is it. The app needs iOS 18 (ScrollPosition,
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
`test-without-building` (no rebuild of the app and runner). UI tests run on the Mac too (`-destination 'platform=macOS,variant=Mac
Catalyst'`), but they share the app's settings: back them up (`defaults export ai.semenov.hegemon`)
before pairing it with a scratch server, and import them after.
