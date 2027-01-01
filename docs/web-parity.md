# The page beside the app

hgm-tre54r, Jan 1 (the user: "go through all of it and make the web consistent with the iOS app, there are many small flaws"). The sample is the app on the iPhone;
the page differs only where a browser leaves no choice, and on a wide screen, where the sample is the Mac app (`docs/mac-ipad.md`).

## Pairs, and what keeps them alike

- `tools/pairs.py <dir> up`, then `shoot [words]`: the app in the simulator and the page in Safari of the same simulator, on the same made-up data, side by side in `<dir>/pairs/`.
  About 20 s a pair. After a change of `web/`: `page`, then `again [words]`, which shoots the page only. At the end `down`. The names of the pairs are in the script.
- By hand: `do app|web "<line>" …`, the words of `ios/LunokodUITests/Drive.swift` (`tap`, `hold`, `down`, `type`). One driver at a time.
- `link` gives a one-time link for a browser of Playwright: wide (1280) and tablet (820) are looked at there.
- `web/test/look.test.ts` runs with `tools/web.sh`: the colors of `style.css` are those of `Theme.swift`; an English text that the app has too has the app's Russian; times and sizes are written as the app writes them.
- Common parts, for a new screen: `Panel` (on a phone a sheet from below, pulled down by its edge; `alert` stays in the middle), `Choices` (`quiet`: gray, for what one looks at; accent for a setting),
  `.plate` with its rows, `Switch`, `.glass` (round buttons and capsules of heads, pills over the field), icons of `icons.tsx` (own drawings: Apple's may not be copied; `bold` is the app's weight of small arrows).
- A call the page isn't allowed yet (`webCalls`, `docs/web-calls.md`) is open to a browser anywhere once added: think of both pages.

## Put right at once

- **Colors, sizes, signs**: the segment's gray and accent, the switch, dividers and rounding of plates, round glass buttons and capsules, the button to the end at the right, the day's label, small arrows; list, chart, stack, pin, tray, warning signs.
- **Heads of pages** on a phone: the glass button back, the title in the middle. **Windows**: sheets from below, pulled down to close; no button looks picked when one opens by touch.
- **Text of answers**: tables, code with its head (the word for code, "Copied"), code in a line, quotes, links, underlined.
- **Steps of the agent**: a card with a sign, the title and its first line, the beacon while it goes, "in the background", the plan open.
- **Questions**: ready answers laid as the app does (a row, two by two, a column), pictures over the answers as large as there, the permission's buttons; its command without "$".
- **Messages**: a file and a secret in two lines, a message that didn't go, "moved", compaction ("What Claude remembers", the retelling).
- **Words, numbers**: "Close search", "Change", hours as 05:15, sizes by thousands ("48 kB", "61 bytes") everywhere from one function; a task's number in a text in the code font with its small diamond; names of languages; usage: weights, the gray of the axes, "Show all".
- **Settings** (hgm-dz57wk; `web-parity/settings.jpg`; `views/settings.tsx`, `settings.css`): on a phone they, the devices and the dictation are sheets over the list (`SettingsSheets`), closed by the cross, the edge or "back"; rows, values and notes as the app's, `Chosen` is a setting's first line.
  "Connection": the computer's own page says "On this Mac", the other one "Through Lunokod's server". No "Version" in "App": the page has no number of its own, it's the computer's, which stands below.
  "Report a problem" leads to GitHub, and says that everybody sees it there: the app's own way takes the computer's log and the relay, both closed to a page (`webCalls`, the CSP, CORS).

- **The feed** (hgm-utwvma, Jan 1, `feed.jpg`): a table is as wide as its words, or a card for each row (more than four columns on a phone, or words that don't fit: `Table` in `prose.tsx`); squares of done and not done; a short `---`;
  the quote over one's own message with its code; "Take back"; "Send again" also for one the agent didn't get; an unknown row reloads the page; ready answers without a kept question filled, at the right (`.quick`).
- **Discuss separately** (`views/aside.tsx`, `#/aside/<chat>/<item>`): under an answer, and beside "Reply" for what's selected, which is the app's long press: in its feed there's no other menu on messages, pictures or files.
  Looked at in Playwright's Chromium and WebKit at 402 wide (the app's halves of `feed.jpg` are the review's), with `claude-mock.py`: a topic begun, a message taken back, one sent again.
- **From screen to screen** on a phone (hgm-f7v74q): the next from the right, the last aside and darker, back the same way; the last one stays as it was, its scroll too; the arrow leads to where one came from. `docs/web-app.md`, On a phone.
- **Files and changes** (hgm-6nf53n; `web-parity/files.jpg`), on a phone: `.leaf-page`, a page on the ground of the app's sheets (`--surface`): the search a capsule, under it the branch and "No changes" or a capsule with how many, which opens a page of its own, "Changed";
  rows, signs and sizes of `FilesPage.swift`; a file's head with the name in the middle and one capsule of glass (`.head-acts`), under it the folder and the size (`About`); a task's changes the same way, with up and down in the capsule.
  On a wide window the list keeps its two tabs and the file its buttons in the head.
- **Menus** (`views/menu.tsx`): `MenuPress`, "⋯" of a head; `Held` with `data-hold` on the rows inside, a long press by a finger, in place of Safari's own menu for a link. A mouse keeps the browser's menu, but on the rows of the main screen.
- **The inbox, the page of a question, its cards in a chat** (hgm-t8k6mb; `web-parity/inbox.jpg`; `views/inbox.tsx`, `inbox.css`): `docs/web-inbox.md`. Otherwise than in the app: a key isn't given or shown there, signing in leads to "Agents and usage" with the command to copy.
- **A chat's head, its panel, the field** (hgm-28b9dx, `chat-done.jpg`; `docs/web-app.md`, On a phone): the size beside the model, the ring of the limit, the feed under a blurred head, the chat's panel, the questions' button, the buttons over the feed, the model in the field, "/".
- **A task's page** (hgm-fzest2; `views/task.tsx`, `views/talk.tsx`, `task.css`; the picture `task.jpg`): the lighter background, the menu "⋯" of the head, who asked, "· Claude" beside titles,
  the task's own chat (`#/chat/<id>/task/<id>/talk`), "Continue", "Who does it", auto-start, the floating "To the question" and "Change", comments with their signs, a changed text by words.
- **What few tasks have on their page** (hgm-4e456y; `views/review.tsx`, `views/ways.tsx`, `model/review.ts`, `made.ts`, `queue.ts`; `task-more.jpg`): the card and the sheet of the review, things made outside the project, the card of a limit with "Go on from here with",
  "How to do it" in the menu, "Goes alone" in the head, and under auto-start why fewer go at once or what a restart waits for. Data for them: `tools/pairs.py <dir> up more`, in a folder of its own (the limit there hides why fewer go: for `few` stop the server and take `state/limits.json` away).

## Lists of tasks (hgm-mgwsmw, Jan 1)

`docs/web-parity/tasks-done.jpg`: all tasks, history, statistics, a new task. What each holds: `docs/task-screens.md`, `docs/task-history.md`.

- `views/tasks.tsx` (lists, cards, how many at once), `hold.tsx` (a card's menu: a long press, the right button; rows of the list have `menu.tsx`), `done.tsx`, `stats.tsx`, `happened.tsx` (the feed), `newtask.tsx`; `tasks.css`; the models `history.ts`, `happened.ts`, `queue.ts`.
- Addresses: `#/tasks`, `#/tasks/new`, `#/history`, `/stats`, `/usage`, `#/feed`. A task opened from one of them goes back to it (`App.over`).
- Calls added: `GET tasks/history`, `days`, `stats`, `feed`, a chat's `parallel`, `DELETE` of a task. `open` (marks as seen) is let through only for the history.
- Names of classes are common to all the styles: `.bars` and `.note` were dictation's and the files', and the chart was 27 points wide in Safari. Look for a name before taking it.
- Otherwise than in the app: the feed opens by a row at the end of all tasks.
- **Another order** (hgm-wm43d5; `order.tsx`, `web/test/order.test.ts`): a grip at the right of a task not begun, if its part has two or more; by a mouse, a finger, or ↑ ↓ on the grip. The pulled one stays within its part; at the edge the page scrolls, till the part's end.
  The app has a long press and a pull; here the long press is the menu's.
- **By the clock** (`schedules.tsx`; `schedule.jpg`): the sheet of one with its switch, "Change" (title, text, days, times), "Start now", its runs, "Delete schedule" with a question.

## The main screen on a phone

hgm-ga2awp, Jan 1, `docs/web-parity/home.jpg`. `home.tsx` has two: `Phone` and, from 800 wide, `Beside`; the rows are `lines.tsx`, the cards over them `cards.tsx`, the styles `home.css`.

- **Head**: the inbox with its number, "Projects | Topics" with dots, the settings; the computer under it.
- **Below**: the round search, which is the field itself (`#find.low`: the page goes over the keyboard for it, as for a message), and "New project" or "New topic". The last line of a search is a new project of that name.
- **Rows**: dividers, two lines of text, a model that isn't the usual one, numbers of tasks with the diamond, the task that goes, the pulse, "↪ project" at a topic.
- **Swipe** (`Slide`): right pins, left puts away, a long one does it at once; not from the very left edge, that's Safari's "back". **A long press** or the right button (`Held`): pin, put away, read, tasks, files.
- **Cards**: the picture of a question, 14 days of done tasks, the last thing that happened. **No connection**: in words, with "Try again". The first project, and none at all.
- **Calls opened for it**: a new topic, pin and archive of a chat and a project.
  Since hgm-wm43d5 also renaming, "Start fresh" and "About the project" (`project.tsx`), in the row's menu and in the chat's panel, which has "Pin" and "Archive" too; the right button of a mouse opens the row's menu. "About" there only shows, it deletes nothing.
  Deleting stays closed (`docs/web-calls.md`). "Describe again" isn't there: it spends tokens.

## Tasks filed

Each has its pictures in `docs/web-parity/` (the app on the left of each pair).

- Looking at pictures: pinch, pull, turning: picture.

The numbers: `lunokod task list`, they begin with "Веб:".

## Pictures by touch

hgm-gqaddd, Jan 1. `views/looking.tsx`, `looking.css`, the reckoning in `model/zoom.ts` (`web/test/zoom.test.ts`). Where one points with a mouse the viewer is the old one (`Look` in `enclosed.tsx`): arrows, Esc, a click; only the button with the ready answer is new there.

- As `ImageViewer.swift`: grows out of its small one and back, two fingers up to 5 times, two taps 3 times at that place, a pull down or a push up closes (the same distances), dots, "Download" and the cross at the right, the ready answer below.
  One tap hides the buttons: asked for here, the app has none.
- The small one is found by `data-look`, the request of the large one, in the group (`.strip`, `.thumbs`, `.replies`) of the one pressed (`Look.from`). Meanwhile it's hidden. One that isn't on the screen: the picture fades.
- Motion is set on the elements, not by React: `put` and `line`. `touchstart` is refused on the whole stage, or Safari's way back from the edge takes a turn of pictures. The way back (`hashchange`) closes the viewer.
- Each `<img>` is a layer of its own (`will-change`), moved by its parent: Safari keeps it sharp when enlarged. An SVG isn't one: it would be blurred.
- "Download" gives the picture to the system's "Share" ("Save Image" is there) if the browser can, else downloads it. More than 15 pictures: a count instead of dots.
- A picture opened as a file has the file's page first, and a tap on it opens this, as in the app.
- After: `docs/web-parity/picture.jpg`. `tools/pairs.py`: the pair `picture`; by hand `double`, `drag`, `pinch` (`Drive.swift`).

## Left as it is, and why

- Reading an answer aloud isn't in the page: the project's chat took it out of the task (Jan 1).
- Safari's own: its bar below, the bar over the keyboard, the menu of the plus (photos, camera, files: the system's own), its menu over selected text, no haptics, no Dynamic Island and widget.
- Links in one's own messages can be clicked, in the app they can't: nothing is lost by it.
- The search field and the computer's name at the top, "New project" in the list's head, chat and task side by side: only on a wide screen, as the window of the Mac app.
- "Keyboard shortcuts" in the settings: the page's own, it's for a computer.
- Signs are drawn anew, so they're alike and not the same.
- First launch: the app scans a code, the page is let in by `lunokod web` or digits; its texts are its own.

- A long press has its menu on every row with a file, in the app only in the tree: without one Safari opens its own, for a link. What was copied is said in words: a browser has no haptics.
- "Share" of a file: only what the page has whole already, a text or a picture; no PDFs, no "Open it as a file", no "Show it" for a file with keys.

## Closed in a browser for safety

Not to be opened without the user: secrets, tying and removing devices, the account's email, signing agents in and installing them, data for agents, a file as it is (`raw`), deleting a chat. Why: `docs/web-calls.md`.

## Not looked at

An update being put on, real dictation by voice: read in the code only. Safari on a real iPad; a real iPhone.
