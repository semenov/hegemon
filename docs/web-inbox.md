# The inbox on the page in a browser

hgm-t8k6mb, Jan 1. As the app's (`docs/inbox.md`): `views/inbox.tsx` (`InboxPage`, `EntryPage`), `inbox.css`, rules and words in `model/inbox.ts`, tests in `web/test/inbox.test.ts`.

- Addresses: `#/inbox`, `#/inbox/<chat>` (one project's, titled "Questions"), `#/entry/<number of the entry>`. `entryRoute(e)` says which page a line has: a task's is the task's own. A notification leads there too.
- Two calls were added to `webCalls`: `GET inbox entry` (the whole of it, with the comments) and `POST chats :id comment`. Without them the page stays as the list has it, with no comments and no field (`refused`).
- Where it was opened from is the screen before it in `Way` (`cameFrom`), so an answer, Esc and the arrow go back there, on a wide screen too (`leave`), and a task opened from the inbox returns to it. Opened by a link, with nothing before it: home, on a phone the inbox.
- `App.closedHere`: what was answered here is gone from the lists at once, and back with a notice if the computer didn't take it. `App.past`: the closed ones and the place scrolled to, so that coming back shows the page as it was.
- A question that goes by itself while its chat is on the screen keeps its card, "Not waiting for an answer any more" (`Chat.gone`, as `ChatHold.swift`); not when a message came or work began: then it was answered from elsewhere.
- While an answer to a comment is awaited the entry is asked for every 2.5 s, as in the app: nothing tells of its words.
