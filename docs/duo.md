# The iPhone Duo, the one that folds

(hgm-3yg9bf, Jan 1, 2027. Looked at in the simulator only, iOS 27.3; not on a real one.)

## What it is for an app

- Folded: 466 × 678 points, width compact. Unfolded: 951 × 669 lying, 669 × 951 upright, width **regular in both**, and still an iPhone (`userInterfaceIdiom` is `.phone`): "regular" doesn't mean an iPad.
- Folded it stays upright, as `UISupportedInterfaceOrientations` says; unfolded the system doesn't ask and turns it every way.
- The system puts the time, the camera and the bar's buttons (Back, the gear) into a strip at the right edge, folded and lying unfolded. So the chat is some 100 points narrower than the screen: safe areas do that, nothing of ours.
- Folding changes the window's size and size class in the middle of work, with no warning.

## How it is here

`PhoneStack.swift`, the same for every iPhone:

- Folded, and unfolded upright: one screen at a time. Unfolded and lying (from 800 points): the list, 384 wide, beside the chat; tasks, a task and questions open beside it as on the iPad (`SidePages`). No third column and no button that hides the list: turned upright, the chat has the whole width.
- Half open like a book, the list and the chat meet at the fold (`reservedRegions(kind: .division)`, iOS 27.1). Half open like a laptop nothing is arranged anew.
- **It's one navigation stack, folded or not.** Until then the app went over between the phone's stack and `WideSplit`, and each time the chat's screen was made anew: the keyboard, what was attached, the place in the chat, an open panel were gone.
  The list beside is laid over a margin left of the stack; the stack's own list stays under what covers it, and the one beside is only hidden when folded. Each may have a panel open, and that lives as long as its list does.
- A page opened beside the list stays when it's folded, over the whole screen (`SidePages.folded`); one opened over the whole screen stays so when it's unfolded (`covers` in `TaskOver.swift`).
- `RootView.wide` asks `SidePages.on`, not the size class: upright it's regular and there's no list beside.

## Easy to break

- While unfolding with the keyboard up, iOS says a keyboard's frame of no height at y -24. Taken for a place it lifted the box to the screen's top, over the chat (`Composer`, `end.height < 1`).
- An `if` around the stack, or another kind of view for the wide case, makes the chat anew: change numbers (the margin, the opacity), not the tree.
- What opens over an unfolded screen is wider than its column (820): a ground of another color shows its edges (the box's, on a task's page).

## Looking at it

- `tools/sim.sh duo`: a copy's own simulator, as `ipad`. The user's own Xcode has it from iOS 27.1 on.
- Folding is only for XCUITest: `XCUIDevice.shared.hinge?.angle`, in radians, 0 closed, π open; `simctl` can't. By hand through `tools/drive.sh`: `fold 0`, `fold 110`, `fold 180`, and `turn left`, `turn up`.
  `XCUIScreen.main` takes the screen that's on, the right way up; with `simctl io screenshot` it's `--display=1` (folded) and `--display=3`.
- `Duo/testFold`: words typed before, between and after, where the box and the list are, a panel through a fold. On the server of `tools/stage-wide.sh serve`, tied first. `DuoTests`: the widths.
