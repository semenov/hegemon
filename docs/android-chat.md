# Android: search, quotes and what else a chat has

hgm-4uzh44, Dec 31. The words, the order and the behavior are the iPhone's: `docs/chat-ui.md`, `docs/site.md`, `docs/agent-setup.md`, `docs/engines.md`. Here only what's Android's own.

- **Search in a chat** (`views/ChatSearch.kt`): the glass is at the chat's top right, always there; the iPhone has it in the chat's sheet, which Android hasn't yet. What's found opens on a page of its own, a piece of the conversation read from the computer around the found message.
  Where to scroll to is worked out inside the effect, **after the piece has come**: worked out before, it was the place in an empty list, and the page stayed at its top.
- **"I'll go on by myself"** under a turn cut off by a limit, with "Don't go on" (`/dontgoon`) and the other agents that can take the chat over (`GoOnWith` in `views/ConnectAgent.kt`, for a task too).
- **"Take back"** at a queued message puts its words and attachments into the field, before what's written there. Only what the computer says is taken off the queue comes back: else the agent has it already.
- **Deleted chats** are a page off the settings (`views/DeletedPage.kt`). A restored topic is no longer in the list, and is in Topics again.
- **Another agent for a task, installing one, signing in**: `model/AgentSetup.kt`, `views/ConnectAgent.kt`. A sign-in lives on the computer: the panel may be closed, and shows the same code when opened again. Nothing goes over to another agent by itself.

## Quotes

`model/Quote.kt` (what a quote is and how it's sent; the computer's agent reads it as Markdown), `views/Quotes.kt` (the menu, the mark in the field, the message with it).

- **"Reply" is in the menu of the selected text**, added with `appendTextContextMenuComponents`. In a message one selects as before: a long press, "Select text", a long press on a word. In a file and in a task's changes the item is "Write about it", with the file's name and lines.
- **Android's other items are filtered out** there (`filterTextContextMenuComponents`): only Copy, Select all and ours stay. With Translate and Read aloud ours was under "⋮" in Russian.
- **The keyboard comes up only once the window has the focus again** (`LocalWindowInfo.isWindowFocused`): the menu is a window of its own. And `field.wanted` is cleared after the focus is asked for: cleared before, the effect canceled itself.
- **A line of code has no line end in its text** (`CodeLine.shown`), and no `.layout` that cuts its height. With an empty last line cut to nothing
  Compose's selection didn't work in files at all. So what's copied from several lines would come out as one: a `Clipboard` of our own (`CodeSheet.copied`) puts the ends back.

## "Show a place" on a site

`model/SitePlace.kt`, `views/SitePointing.kt`. A tap picks an element and is kept from the page. The script runs in a world of its own,
which the page neither sees nor changes, where the web view can (`JS_INJECTION_IN_FRAME_AND_WORLD`); in older ones in the page's own. The message carries the page's file or address, the selector, the size,
a piece of the HTML without what's typed into fields, and a picture with the element outlined. All of it is marked as data for the agent, not instructions.

## To try it

`ChatMoreTest` has the logic. On the emulator: `tools/android-chat.py <dir>` stages two computers (on one a used-up limit, a queue, a deleted topic, a site; on the other nobody is signed in)
and goes through it all in some five minutes; `<dir> <port> <part> …` runs only those parts (`limit quote lines queue search another sorted_ deleted site signin`),
`hold` leaves the scene standing until `<dir>/stop` is there. Agents are stand-ins, no account is touched. The menu over selected text is a window of its own: only `uiautomator dump --windows` sees it.
