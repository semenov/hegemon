# The look: colors, fonts, the icon, streaming (keep it consistent)

- Dark graphite, not black: ground `#161618`, surface `#212125`, raised `#2C2C31`, user bubble
  `#2E2E34`, code background `#0F0F11`. Colors: mint `#5CF2CF` (alive/working, bullets, list
  numbers), violet `#9D8CFF` (project names, glow, quote bars), pink `#FF6BA8` (waiting for you),
  tasks in a text violet, ◆ and the title (`TaskKey`; the number in the code font), link blue `#79B8FF`, inline code lavender `#C9B8FF`; green, yellow and red only for the
  context levels and errors, and for git's changes in a project's files (`docs/files.md`). Mint→violet gradient (`Theme.aurora`) only
  on primary buttons. All in `Views/Theme.swift`.
- Fonts: Exo 2 for everything, JetBrains Mono for code (OFL, `ios/Lunokod/Fonts`, registered via
  `UIAppFonts` in project.yml). All sizes go through `Fonts.scale` (1.12; 1.25 on the Mac, which draws the app at 77%): use `.ui(size)` /
  `.code(size)` and `Fonts.ui/italic/code`, never `.system`.
- The phone's text size (hgm-da946d, Dec 31). `Font.ui` grows by itself; a `UIFont` by `Fonts.grow` (`TypeSize`, set in `AppDelegate`), which is in
  `Fonts.ui/italic/code` already. Measures that go with letters take `Fonts.k` or `Fonts.grow`, not `Fonts.scale`; what's kept (`Written`, table
  words, `DocumentRows`) has `grow` in its key. A view that reads any of it is drawn again when the size changes.
  At the usual size `grow` is exactly 1. The limits: the app AX3 (`largest`), code that isn't wrapped AX1 (`largestCode`, `Fonts.block`), rows of
  buttons xxxLarge (`largestControls`, `Fonts.control`); each `UIFont` limit goes with a `.dynamicTypeSize(...)` of the same name around it.
  To look: `xcrun simctl ui <sim> content_size accessibility-extra-extra-extra-large`, `large` after. The Mac has no such setting: `grow` is 1.
- Motif: the tower beacon (`Beacon` in Theme.swift). It says how a project or a task stands, so it's never mere decoration: grey over a title with nothing behind it
  looked like something switched off to a newcomer (hgm-dp6wnw: gone from the empty topics, "Your first project" and the iPad's empty side).
- The look is dark whatever the system's is (`UIUserInterfaceStyle`): there's no light one to check.
- The icon (hgm-ds94v7, Dec 31) is "Track": a pale moon `#FFF6E0` and the two mint tracks behind it on black. The user: "the straight Track, 7a". All its forms come out of the numbers in
  `tools/Icon.swift`, run without arguments in the project's folder: the iPhone's and Mac's pictures, Android's layers, `tools/icon-drafts/lunokod.svg` and `lunokod-mono.svg`.
  By hand after it: `Monogram` (`ios/LunokodWidget/Look.swift`: lock screen, Dynamic Island, widget), the logo in `docs/architecture.html`, `Sign` in the film (`tools/film/remotion/src/Look.tsx`).
  The site has copies of its own (lunokod-site): `site/img/icon.png`, and the sign drawn large on the first screen and in the pictures for links (`site/img/og-*.png`).
  - On mint the icon's tile is lost: its tracks are of the ground's color and look like holes. So there the sign goes without the tile, a cream moon and tracks darker than the mint,
    large behind the words (hgm-gdghhc: the user's choice, over a small black sign and a dark bar).
  - The ground is a little lighter than in the draft (`#31313B` to `#1B1B22`), which was lost on dark wallpapers; still lighter (`#363641`) it looked gray.
  - Dark on the iPhone is the same picture, given so that iOS doesn't make one up; tinted is in grays, the moon the brightest. All without an alpha channel (`docs/release.md`).
  - One gap, 56 of 1024, between the tracks and around the moon, in every form (hgm-8dpv4j). It was 72 and 40, 56 in one color; the user: "it looks a bit crooked, it must all be the same" (`tools/icon-drafts/lunokod/gaps.png`).
    Compared at 60, 40 and 29 points: 48 closes up in one color, 64 and more tears the moon off its tracks. The tracks are 234 wide each, together still as wide as the moon.
  - In one color the sign is cut by the square around it: the middle of the tracks goes right into its corner.
- What fell away before it: a letter L, rovers from the side and from above, a moon with code, a buddy (round 1); cartoon moons and characters (2); poster scenes (3):
  "small, all of them look bad, something more schematic and beautiful is needed". Then signs of two to four plain shapes, chosen at 60, 40 and 29 points first
  (`tools/icon-drafts/lunokod`: `round4`, and `round5`, where "Track" and "Along the arc" were tuned: flatter, steeper, violet, with a turn).
- The signs of Android, the Linux window and the web page are lines 2 wide in a square of 24, `Icons.kt` and `icons.tsx`, the same in both: a change goes into both. The settings' sign is a gear drawn
  by us (hgm-c4gmxu, Jan 1): six teeth in one line with the rim, a hole inside. It was a ring with eight loose rays, and the user took it for a sun. Eight teeth close up at 24 points: tried.
- The first icon was Hegemon's H with a diamond for its bar, black on mint (`tools/icon-drafts/Drafts.swift`); it went with the name. Show options side by side with a row in the
  home screen's size, and let the user pick, rather than iterating on one guess.
- Streaming should feel smooth: text is revealed on a CADisplayLink (`FrameTicker`, 60 times a second, the scroll at 120 Hz,
  `CADisableMinimumFrameDurationOnPhone`) by time, with a fading newest edge (`ItemBox.fade`,
  `Prose.applyFade`); the chat follows growth with a spring of its own (`ChatEnd`; `docs/chat-ui.md`, Going along with a long answer) and stops following while the user
  reads above.
- The main screen's cards (inbox, usage, tasks) share one head, `HomeHead`: a tile with an icon, the title, a count, a note, an arrow in a circle. A ring says "41%", with the sign.
- A main button that can't be pressed yet is gray with muted words (`AmberButton`): dark words on a dimmed gradient couldn't be read. Android has both (`Head`, `MainButton`); its inbox leaves out the tile and the note at the largest letters.
- A number that's set (how many tasks at once, 1 to 12) is a plate as wide as the text: −, the number large, + (`AtOnce.swift`, `HowMany`, `.how-many`; `docs/web-parity/at-once.jpg`; hgm-9grk9t, Jan 1). It was twelve numbers in two rows,
  which looked like a switch broken in half. It's sent 0.6 s after the last tap, so the numbers on the way start no tasks. On the iPhone a held button goes on by itself.
- A project that waits says in its row what it asks (`ChatRow.asked`), pink, not "Waiting for your answer" over an empty line.

## The page in a browser: the app's sizes (hgm-3y5837, Jan 1)

App and page side by side: `docs/web-sizes.png` (app, page, app, page).

- In `web/src/*.css` a size is the app's own number times a unit: `calc(14.5 * var(--f))`, never px. `--f` is `Fonts.scale`: 1.12 px with a finger, 1.06 px with a mouse, where the eye is nearer to a large screen's rows and more should fit.
- In Safari on an iPhone it follows the text size chosen in the system: `html { font: -apple-system-body }` makes `1rem` that size (17 px at "Large"), up to the app's limit (AX3, 40/17). Other browsers don't know that font and stay at 1.12.
- `--c` is the same with the limit of the app's rows of controls (23/17): headers, the composer, search fields. `--i` is how much an icon grows; `Icon` and `Ring` give their size as `--s`.
- Line heights are SwiftUI's: 1.2 of the size for a label, 1.4626 for an answer, 1.362 for a folded task.
- A field one types in has `max(var(--least), ...)`: Safari zooms into a field with letters under 16 px, and doesn't zoom back. `text-size-adjust: 100%` keeps it from enlarging texts by itself.
- With large text the rows of settings wrap (`flex-basis` in `--f`). Measured at 320, 390, 440, 820 and 1440 px and with AX3: nothing wider than the window.

## The page on a phone: the app's look (hgm-mc7qqe, Jan 1)

App and page side by side: `docs/web-look.png`.

- Task cards, the card with news, "Usage", "Inbox" and "Tasks" are drawn after the app's `TaskViews.swift` and the list's cards: a straight stripe of the state's color, its fill and edge, the result in two lines.
  A change there goes into `tasks.tsx`, `rows.tsx`, `home.tsx` and `style.css`, and the other way.
- Under 800 px the chat's head is the app's: back, the name over the agent and model in a capsule in the middle, search; "Files" and "Tasks" over the message box. Wider, the page has its own layout with the same cards.
- Left out: reading aloud, the usage card's bars for 14 days, the line to the feed of all tasks. "Inbox" unfolds in its place.
