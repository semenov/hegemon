# Topics: chats outside the projects (hgm-e2vpkh, Dec 26)

The user: "while I work I often have some questions or small things to do… without git, without anything… Perhaps it's just a couple of questions", and the agent has to think well there. A topic is a light chat: to ask, to talk
something over, to get something small done. «Темы», one is «тема»; in the code `topic`.

**Not a second kind of project.** Sketches were that, and the user had them removed on Dec 24 ("I don't like that sketches and projects behave differently", `docs/projects-list.md`). So a topic has no tasks, no git, no notes, no manager, no copies, no
folder one has to know of, no pin and no archive. What needs any of these becomes a project. Before adding something here, ask whether it isn't that.
Not in the first version on purpose: folders or groups of topics, pinned lists, a look of its own, settings.

## In the app (`Views/Topics.swift`)

- **The switch "Projects | Topics"** stands in place of the title "Hegemon" (`HomeSwitch`), on the Mac and the iPad over the list beside the chat. The app opens on the projects; which half is on isn't kept (`AppStore.showsTopics`). A dot on the other half: pink, something
  there waits for an answer; mint, something new to read. Topics aren't mixed into the projects' list.
- **Not there** with a server that has no topics, nor before the first project (`hasTopics`): the first launch has one thing to begin with, "Your first project". With one project the app still begins in its chat (`docs/few-projects.md`), and the switch is on the list behind it.
  It's kept on the device, so that the title doesn't change for a moment at each launch.
- The same list (`ChatListView`): rows, search, the button, which says "New topic". It opens an empty topic at once, `Route.topic(nil)`: no name, no folder to choose. Swipe left or hold a row: delete, rename. A row says where a topic was begun, `↳ shop`.
- **"Discuss separately"** («Обсудить отдельно»): the button beside Copy under an answer, and in the menu of selected text, of the user's own messages too (`UserBubble` is a text view for that; SwiftUI's selectable text has no place in its menu). What was selected goes along as "they marked
  this part". It opens a draft over the chat (`Aside`), so on the phone Back leads to that chat, after the first message as well. In projects' chats, HQ and tasks' sessions; not in a topic.
- Back from a topic opened by a notification or a link leads to the topics: the main screen goes over by the chat that's first on the way (`AppStore.turn`). A topic that becomes a project while it's open turns it too (`RootView.openTopic`): Back leads to the projects then.
- An old topic opened from search isn't in the list the server sends, so "is this chat still there" is asked of `AppStore.row`, never of `store.chats`.

## On the server (`backend/topics.go`, `topics_say.go`)

- A `Chat` with `meta.Project` "topic/<8 hex>", which no project can be called, in a map of its own: not in `allChats()`, so what goes over the projects (tasks, the manager, HQ, moving, the feed) doesn't see it. What is about every conversation goes over `everyChat()`. `c.ofProject()`: a project's or HQ, not a topic, not a task's.
- Saved in the state's `topics/`, as chats are. An older server doesn't read that folder, so after going back to one the topics are gone from sight and safe.
- **The folder** is `~/.hegemon/topics/<8 hex>` (a scratch server's: in its state). Not in the projects' folder, not shown. Deleting: to the Trash, an empty one just goes.
- **The title** at once from the first message; a long or many-line one gets a better one from Haiku on the user's own Claude (`nameTopic`). Not through the relay as projects' names: nothing of a topic is seen in the clear. Without Claude the first words stay.
- **The agent is stopped after 15 idle minutes** (`topicIdle`), and the next message goes on with the same conversation. While it works or has something in the background, it isn't.
- **Old ones leave the list by themselves**: 14 days without a word (`topicShown`), as a project leaves Recent; not an unread one. The list says how many there are, and search (`GET /api/topics?q=`) finds them by the title and by what was said. They leave the memory too, but for their row and words.
- `about` in `POST /api/topics`: the message, up to six before it and two after go to the agent in a note (`aboutMessage`). The chat it's from gets nothing.
- What a topic refuses (`topicRefuses`): tasks, pin, archive and the like, with 409.

## What the agent is told, and may do

`topicPrompt` instead of the projects' rules: think it through, answer well, do small things here at once, change nothing in the projects, whose code it may read. That part only for who has projects (`docs/instructions.md`).

- **To a project**, only at the user's word ("pass it on to shop"): `hegemon handoff shop`, what came of it, not the talk. It comes to that chat as the user's message, "From the topic …"; the topic has a link. Nothing comes back: a talk that waits for work would be a manager.
- **It becomes a project** at the user's word, or if they agree when the agent offers (once, when it has plainly outgrown a talk): `hegemon topic project <name>`. The folder can't move under an agent at work, so it moves as the turn ends (`becomeProject`), gets git, and the same conversation goes on as
  the project's chat, with the projects' rules from the next message (`grownWord`). A server stopped in between does it at its start.

## Trying it

`tools/person.sh <dir> <port> <sim> topics`: many projects, three topics in the list and two old. UI tests `Topics` (`testLook`, `testMenu`; `testReal` with a real agent, its comment says how). `TestTopic…`; live probe `topic` on the four agents (`docs/parity.md`).
