# The look: colors, fonts, the icon, streaming (keep it consistent)

- Dark graphite, not black: ground `#161618`, surface `#212125`, raised `#2C2C31`, user bubble
  `#2E2E34`, code background `#0F0F11`. Colors: mint `#5CF2CF` (alive/working, bullets, list
  numbers), violet `#9D8CFF` (project names, glow, quote bars), pink `#FF6BA8` (waiting for you),
  task numbers violet with ◆ (`TaskKey`), link blue `#79B8FF`, inline code lavender `#C9B8FF`; green, yellow and red only for the
  context levels and errors, and for git's changes in a project's files (`docs/files.md`). Mint→violet gradient (`Theme.aurora`) only
  on primary buttons. All in `Views/Theme.swift`.
- Fonts: Exo 2 for everything, JetBrains Mono for code (OFL, `ios/Hegemon/Fonts`, registered via
  `UIAppFonts` in project.yml). All sizes go through `Fonts.scale` (1.12; 1.25 on the Mac, which draws the app at 77%): use `.ui(size)` /
  `.code(size)` and `Fonts.ui/italic/code`, never `.system`.
- The phone's text size (hgm-da946d, Dec 31). `Font.ui` grows by itself; a `UIFont` by `Fonts.grow` (`TypeSize`, set in `AppDelegate`), which is in
  `Fonts.ui/italic/code` already. Measures that go with letters take `Fonts.k` or `Fonts.grow`, not `Fonts.scale`; what's kept (`Written`, table
  words, `DocumentRows`) has `grow` in its key. A view that reads any of it is drawn again when the size changes.
  At the usual size `grow` is exactly 1. The limits: the app AX3 (`largest`), code that isn't wrapped AX1 (`largestCode`, `Fonts.block`), rows of
  buttons xxxLarge (`largestControls`, `Fonts.control`); each `UIFont` limit goes with a `.dynamicTypeSize(...)` of the same name around it.
  To look: `xcrun simctl ui <sim> content_size accessibility-extra-extra-extra-large`, `large` after. The Mac has no such setting: `grow` is 1.
- Motif: the tower beacon (`Beacon` in Theme.swift). The icon is rendered by
  `swift tools/Icon.swift ios/Hegemon/Assets.xcassets/AppIcon.appiconset/icon.png`: a bold flat
  monogram, black on mint, an H whose bar is a diamond touching the posts, a mint facet in its
  heart. The user picked it from five directions (`tools/icon-drafts`: `swift Drafts.swift` writes
  them and a sheet to /tmp/icons), after rejecting as cheap or "way off": glossy glass columns, a
  1970s sci-fi poster (noise on the home screen), a white bubble with a crown. Show options side
  by side with a home-screen-size row, and let the user pick, rather than iterating on one guess.
- Streaming should feel smooth: text is revealed on a CADisplayLink (`FrameTicker`, 60 times a second, the scroll at 120 Hz,
  `CADisableMinimumFrameDurationOnPhone`) by time, with a fading newest edge (`ItemBox.fade`,
  `Prose.applyFade`); the chat follows growth with a spring of its own (`ChatEnd`; `docs/chat-ui.md`, Going along with a long answer) and stops following while the user
  reads above.
- The main screen's cards (inbox, usage, tasks) share one head, `HomeHead`: a tile with an icon, the title, a count, a note, an arrow in a circle. A ring says "41%", with the sign.
- A main button that can't be pressed yet is gray with muted words (`AmberButton`): dark words on a dimmed gradient couldn't be read. Android has both (`Head`, `MainButton`); its inbox leaves out the tile and the note at the largest letters.
- A project that waits says in its row what it asks (`ChatRow.asked`), pink, not "Waiting for your answer" over an empty line.
