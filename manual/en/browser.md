# Lunokod in a browser

Open your chats and tasks on any computer or phone without installing anything, at [web.lunokod.app](https://web.lunokod.app).

## Connect a browser

1. Open [web.lunokod.app](https://web.lunokod.app).
2. On the computer where your projects are, run `~/.local/bin/lunokod pair` in the terminal. No Lunokod there yet? Run this instead: it [installs Lunokod](install.md) and shows the digits too.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Type the nine digits it shows. They work once, for ten minutes.

The computer has to be on, as for the app on your phone.

Safari forgets a page that isn't opened for a week. Add it to the Home Screen first (on a Mac, to the Dock) and connect there.

## Start a project

Write what you want to build, research or try. With no projects yet, the box for it is there at once; later press **New project**. The project gets its folder and its name from your first message.

If no agent can work on the computer yet, the page leads to **Agents and usage**, with the commands to install one and sign it in. Run them on the computer: the page notices by itself when it's done.

## What you can do there

Chats, questions, tasks, files and what a task changed in them, attachments, usage and the main settings. On a phone the page looks as the app does: swipe a row of the list, or hold it, to pin it or put it away. You can search the list and any chat, select words to reply to them, discuss an answer separately, in a topic of its own, and take back a message that is still in the queue. Select lines of a file, or of what a task changed, to write about them; a finished task's changes can be undone, and brought back, on its page. `⌘/` (`Ctrl+/` on Windows and Linux) shows the keyboard shortcuts. On a phone, tap a chat's name to see how much of its context is used, and to search or compact the conversation. Type `/` to pick a command.

The list of all tasks has a search, a button for a new task and, at the end, the history of what's done, with statistics. Hold a task, or right-click it, to start, cancel or delete it.

Hold a project, or right-click it, to rename it, start its conversation fresh or see where its folder is. A chat's panel, which opens by its name, has the same. In a project's tasks, drag one that hasn't started by the grip at its right to change the order. Schedules can be paused, changed, started at once and deleted there too.

## Dictate in the browser

Press the microphone at the message box. Your computer turns the speech into text: the sound goes there encrypted and isn't kept. The first time, the page asks whether that's all right, and the browser asks for the microphone.

Safari on an iPhone asks for the microphone again after ten minutes without dictation and each time the page is loaded. To have it remember, press the button to the left of the address, then “Website Settings…”, “Microphone”, “Allow”. A page on the Home Screen has no such setting: Safari goes on asking there.

If the computer has no speech model yet, the page offers to download one there. Choose another in **Settings**, **Dictation**. To remove a model, use the app.

If the connection breaks, go on speaking: the page holds the sound and sends it once the computer is back. Without a connection a dictation can't begin.

## Notifications in the browser

In a browser on a computer, turn on **Settings**, **Notifications**, **In this browser**. The browser then asks whether to allow them. You hear about questions, answers and finished tasks while the page is open, even in a background tab. A click opens the right place. If you're looking at that chat already, nothing is shown.

If none appear, allow the browser's notifications in the computer's own settings. Browsers on phones have none: use the app there.

The number in the tab's title is how many things wait for you.

## What stays in the app

- deleting chats and projects, and bringing them back;
- adding, renaming and removing other devices;
- removing speech models from the computer;
- secrets, and files that may hold keys or passwords;
- the email, and installing agents;
- reporting a problem to us alone: in the browser it opens GitHub, where everybody sees it.

## Disconnect it

In the browser: **Settings**, then **Disconnect this browser**. Do it when the computer isn't yours. You can also do it from the app: **Settings**, **Devices**.

A browser you haven't used for 90 days is disconnected by itself.

## Is it as safe as the app?

Almost. The chats are encrypted between the browser and your computer, and our relay can't read them. But the page itself comes from our server each time you open it. Whoever broke into the server and replaced the page could see the chats of those who open it then, and listen while it's open if they had allowed it the microphone. The apps don't have this risk, so for what matters most use the app.
