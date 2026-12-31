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
capsule) in the middle, `menu` (the ring) on the right; `SessionPill` is gone. What opens over the chat: Pages and panels, below. With the header
instead of the bar, the split view's "show the list" button is gone too: the header draws it
(`macSidebar` in the environment, Ctrl-Cmd-S). XCUITest clicks on
the Mac don't reach that header's pill (the user's real clicks do): for clicks there, launch the
app, let the user click, and read the log.
Return and the rest of the keyboard: The keyboard, below. Iterate on a test with `xcodebuild build-for-testing` once, then
`test-without-building` (no rebuild of the app and runner; `-derivedDataPath` with it too). UI tests run on the Mac too (`-destination 'platform=macOS,variant=Mac
Catalyst'`), but they share the app's settings: back them up (`defaults export ai.semenov.hegemon`)
before pairing it with a scratch server, and import them after.

The probe log is `~/Library/Logs/hegemon-app.log` there: in ~/Documents macOS asks before the app may open it, and a
newly installed app hung at launch with no window (Dec 23). Don't read `~/Documents/probe.log` from a shell either: it hangs the same way.
`-shot <path>.png` works while the app is behind others too. A panel is in the app's own window since Dec 28; how it looks with real clicks: the virtual Mac.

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
sheet's window as it opens. Our panels aren't sheets of AppKit any more (quitting with the settings open works); the system's own windows still are. Tried in the virtual Mac: the settings, a panel and a question over them, the folder window, a restart. So `onDisappear` doesn't come then:
what a panel saves only there is lost by quitting (the model picked in `ModelSheet`). For a restart from ssh: `osascript -e 'tell application "loginwindow" to «event aevtrrst»'`,
then `screen click "Restart @ Cancel"`; macOS asks first and waits a minute.

## The keyboard

(hgm-mc2vu9, Dec 31; `MacKeyboard.swift`, the Mac only: on the iPhone the keyboard doesn't open by itself.)

- **The menu**: ⌘N a new project (a new topic among the topics), and "Chats": ⌘1 to ⌘9 the chats as they stand in the list, unfolded parts too, ⌘0 the chat over all the projects. Commands of the menu, not hidden buttons: they work with the list put away, and are found in the menu by name.
  The list tells them what it shows (`ListKeys`), so it has to have been on the screen once: a window that starts too narrow for it shows it all the same while nothing is open (`WideSplit`). Under a panel they do nothing.
  ⌘, opens the settings; "Help" opens lunokod.app/docs. The system's group of documents ("Duplicate", "Move", "Rename"…) is taken out in `AppDelegate.buildMenu`: `CommandGroup` doesn't reach it.
- **The chat's box has the focus**: from the opening of the chat, and again once a page, a panel or a dictation over it is done. A click in the chat gives it back (`BoxFocus.clicked`): the system hands the focus to the text clicked. Only a selected text keeps it, for ⌘C; letters typed then go to the box.
  A task's page and other boxes take the focus by a click only.
  Escape in the box with nothing open puts the focus away: the system's way, a click or ⌘ with the chat's number brings it back.
- **Return sends**, with text selected too; Shift- and Option-Return make a new line. The text view takes Return before onKeyPress, keyboardShortcut, a plain UIKeyCommand and even UIApplication.sendEvent, but not before a UIKeyCommand with `wantsPriorityOverSystemBehavior` at the screen's
  controller (`BoxKeys`, as `EscapeKey`). Before Dec 31 the "\n" was caught once typed, and with a selection it wasn't.
  SwiftUI ends the typing as the key is let go, whoever took the press (`VerticalTextView.pressesEnded`), so `onSubmit` gives the focus back.
- **After "/"**: the arrows go round the commands, Tab and Return put the lit one into the box; one typed in full is sent by Return (`SlashPick`, tested). Only while they're shown: else the arrows are the field's.

## Looking through all the screens

`tools/stage-wide.sh` (its head says how): a server with tasks, questions, usage and answers of a stand-in for Claude, and the UI test `WideWalk`, which opens the main screens one after another
and leaves pictures: the list, settings, usage, inbox, tasks, feed, a new project, a chat, a task, the panels, sending, a dictation out of a file. In landscape, upright and in a window of 700 and of 400 points (`half`, `slim`).
By parts, `walk <dir> landscape List Find Chat Chats Send`: apart they're a minute or two each. `Pair` first, by itself, ties the app to that server. `serve <dir> more` is a second server beside it (another port): links to lines of files, changes,
a place in a file found by search, a site; its parts are `Links Changes Place Sites`. `WALK_LANG=de` walks in another language. `serve` wants a new folder each time.
It judges nothing but that each opens: look at the pictures, four on a sheet with ffmpeg's `hstack`.
The Mac, by real clicks, on the same server: `tools/vm.sh up`, this copy's app put into `/Applications` there, the relay's port led there (`ssh -R`, as `tunnel` in `tools/vm/world.sh`), `open /Applications/Hegemon.app --args -relay ws://127.0.0.1:<port> -directAsked YES -pairLink <link>`.
Escape where nothing is open leaves the full screen: the system's way. In `screen key` it's `esc`: `escape` types an "e".

## An iPad's window beside others

iPadOS puts the window's three buttons into the bar's left corner and moves the bar's own to the right, by about 70 points: the inbox and the gear lay on "Projects / Topics" (hgm-zyus8b, Dec 31). `WindowPart` says that the app has only a part of the screen;
then the switch is tighter (`HomeSwitch.tight`) and the list's column wider, 450 at best. `WindowWatch` measures from `HegemonApp`: in `RootView` the compiler gave up on the type.
The window's width in `half` and `slim` is dragged by the test and comes out as it likes: its log says how wide.

## A linked text in its panel

`PaperText` (a link to a file, at a line or not) is shown by UIKit, not by `.panel` (hgm-zyus8b, Dec 31). So on the Mac: it says its height itself, a numbered text has none of its own and the panel was one line; and `PaperHost` takes Escape, which else stayed with the chat's box under it.
On the iPad line 3000 was sixty lines off: scrolled by the offset alone, the text view went on drawing the lines of its first guess, while its own layout said the right ones. `relocateViewport` first, then the offset (`CodeView.Holder.go`).

## Files dropped and pasted

(hgm-aujn3y, Dec 31; points 3 to 5 of the audit below.) A file or a picture let go anywhere over a chat goes to its box, which has a mint edge meanwhile (`DropFiles.swift`; the iPad too). They're read as the system's copies, deleted once attached; a folder is refused in
words, a link or a piece of text alone isn't taken as a file. ⌘V with files copied in the Finder attaches them: files before pictures, since a file has its icon on the clipboard too. The box opens as with the keyboard on the screen once there's more than a line in it
(`long` in `Composer`), until it's sent; an unsent one found on coming back opens it too: at rest in a narrow window it was three words wide.

## Pages and panels

The user, Dec 28 (hgm-qpb65s): "on the desktop everything looks really crooked: these little windows open, and they look kind of shabby. And there's a Back button in the window, which is just out of place there: to close a window you have
to press Back". Every task, question and list of tasks was a system sheet there, 580 wide whatever was in it. One arrangement now, for every new screen too:

- **Something one reads or works in is a page**: a task, a project's tasks, a question, a project's questions. It opens beside the list, over the chat, as wide as the chat and with its column (`readable()`); the list stays and can be pressed,
  and a chat chosen there closes the page. On the iPad the same when the list is beside; on the phone and a narrow iPad the full screen, as before. Opened by `.taskOver($over)` or `TaskOver.show`, which go to `SidePages` where it's on.
- **Something small, chosen and closed, is a panel**: the settings, the model, a session's, devices, a secret. `.panel` in place of `.sheet`, with `.panelLook` on its content (the detents and the ground, for the phone). On the phone and the iPad it's
  the system's sheet, unchanged. On the Mac a card in the middle of the app's window: 640 wide or what's asked (580 for a short choice, 860 for a text to read), as high as its content, and scrolling only when the window is lower than that.
  Its cross, Escape and a click beside it close it; `closes: false` for one with its own Done or Cancel. **No `.sheet` in the app**: it brings the little window back.
- **A cross closes, an arrow goes back.** A page opened from the list or a notification has a cross; one opened from another page or from the chat, and a screen pushed inside a page, has an arrow, since there's somewhere to go back to.
  Escape does the same one step at a time: the panel, the pushed screen, the page. No page or panel says "Back" in words.

What it took, easy to break:

- The pages are laid over the whole split view, at the frame of its right part (`WideSplit`), not in that part. In there a page's stack became one with the chat's: no bar over a chat, and Escape closed a page from under the one pushed in it.
- A pushed screen doesn't get the environment set outside its NavigationStack: a new `navigationDestination` in a page gets `.pushed(aside)` (`private var aside = Beside()`), beside `besideList(...)`. Without it Escape closes the page, not the screen.
- A screen that can be a page closes itself by `@Leaving private var dismiss`, not `@Environment(\.dismiss)`: that one does nothing beside the list.
- Escape for pages is one hidden button in `SidePagesView`. The model's panel had a hidden one of its own: once it had closed, Escape was dead on the page under it. A panel without a button for it is closed by the system.
- The swipe back on the iPad begins at the page's own left edge (`edgeBack`, `.local`), not the window's: the list is there.
- A page opened from a panel (a task's link in the news) closes the panel first: it would come under it.
- A panel's content still needs `.environment(store)` given by hand.

To see it: the virtual Mac with a server of `stage-inbox.py $S ru` in it (`docs/vm.md`), a task's page, the settings and the model over it, Escape after each. On the iPad `Inbox`, `TaskBack` (`testAll`, `testProject`).

## The tasks as a third column

The user, Dec 31 (hgm-2swdpc): "on a big screen, on an iPad Pro or a Mac… a lot of free space is left, and I think we can show the tasks as a third column… from what width to unfold the tasks into a third column automatically". So: the list of chats, the chat, its
project's tasks (`TasksColumn.swift`, put there by `WideSplit`). No setting.

- **From what width** (`TasksColumn.width`): counted from what the list of chats leaves, not from the device, so a hidden list, half a screen and a dragged window need nothing of their own. The column comes at 940 points: 340 for it, 600 for the chat, about
  what the chat has beside the list on an iPad Pro held upright. The chat gets its 820 first, then the column grows, to 420. Once there it leaves only below 910, so it doesn't blink at a window dragged about the threshold. On the Mac all but the 820 is
  12% more (1049, 1019), as its letters are.
  In real sizes: iPad Pro 13" in landscape with the list has it (956 left, chat 616); upright only with the list hidden; an 11" one in landscape only with the list hidden; a Mac's window from about 1130 of the Mac's own points (the app's are 0.77 of one) with the list as wide as it comes.
- **Only with tasks**, finished ones too: else it'd come and go as the last one ends. None, a topic, a draft, a screen that isn't a chat: no column. In the chat over all the projects it has everybody's (`AllTasksView`), as its button has.
- **Put away and back**: the button of the tasks over the field, where there's room, puts the column away and brings it back instead of opening the page; so does the one in the column's bar (only away). Remembered on the device for all projects (`tasksColumnAway`).
- **A task tapped there opens over the chat**, in place of the one open before, with a cross; its card gets a violet edge. The column stays. The project's name on a task's page is no button then: its tasks are beside it.
- A window made wider while the tasks were open as a page: the page goes, a task opened in it stays (`SidePages.listGoes`).

Easy to break:

- The column stands beside the whole split view (`HStack`), not in its right part: there its bar would become one with the chat's. The split view is the same one with and without it, so the chat keeps its place. `free` is measured from the list's end to the window's
  edge: measured on the right part itself it would change with the column, and blink.
- The chat's model is the one on the screen (`SidePages.chat(_:)`, told by `ChatScreen`). As an iPad's window goes from narrow to wide, iPadOS makes a chat's screen, and one more that comes and goes at once: the chat is closed only with the last of them, or it stopped getting anything and the column
  didn't come back. Whether it's the chat over all the projects is asked of the list's row (`overAll`), not of the model: opened before the list came (a cold start) it has no project yet and looks
  like that one, and everybody's tasks stayed beside a project.
- Until the chat has loaded the column stays as it was (`HasTasks`), or it would jump at each change of chat.
- Tested by `WideChat/testColumn` and `testColumnWindow` (iPad; `TOWER_COLUMN=1`, `TOWER_SHOTS`, `TOWER_RU=1`): `python3 tools/stage-column.py <empty dir>`, the server with `<dir>/bin` first in PATH and `TOWER_AGENTS=staged`. XCUITest's own pictures of landscape are cut just where the column is: `simctl io screenshot` beside it.

## Mac audit, Dec 23 (what was broken is fixed, what is awkward isn't)

The user asked for an analysis of how convenient the Mac app is, before any change to the interface. The list below
was shown to them with the question whether to fix the six broken things first; since Dec 25 a task decides such things itself.

Broken (seen in a test copy, unless said otherwise):
1. (Fixed Dec 24: the session panel and the limits with hgm-vs5vka, "About the project" from the list and from a draft with
   hgm-x4gx69; checked in a test copy, which without the fix went down in both places.) They crashed the Mac app: "No Observable
   object of type AppStore found". A sheet there doesn't get the store from the environment: **the content of every new
   `.panel` or `.fullScreenCover` that reads `@Environment(AppStore.self)`, itself or in a view inside, needs `.environment(store)`**.
   All of them were looked through on Dec 24: the others pass it or don't read it (attach, secret, background, rules, pictures).
2. Done Dec 31 (hgm-7uhv3f; not looked at on the Mac): the model's name stands in the resting box (`docs/chat-ui.md`), which the Mac's always is: the composer opens (`Composer.expanded`) only with the on-screen keyboard and after dictation.
3. Done Dec 31 (Files dropped and pasted): the field stopped at 3 lines, for the same reason.
4. Done Dec 31: a pasted file did nothing.
5. Done Dec 31: no drop of files.
6. Done: pairing froze the window ~35 s, `ProcessInfo.hostName` did a reverse DNS lookup on the main thread (`Store.swift` says what it asks now).

Awkward, with what was suggested (the keys and the focus are done: The keyboard, above): right click on a row has Pin, Archive, About (add Rename, Delete, Show in Finder);
none on tasks, pictures, message bubbles; Secret hides in the plus's right click (a small menu on a plain
click); no notifications; pictures are saved to Photos; a folder picked as a file is ignored silently.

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
