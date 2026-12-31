# Lunokod in a browser

Open your chats and tasks on any computer or phone without installing anything, at [web.lunokod.app](https://web.lunokod.app).

## Connect a browser

1. Open [web.lunokod.app](https://web.lunokod.app).
2. On the computer where your projects are, run `~/.local/bin/hegemon pair` in the terminal. No Lunokod there yet? Run this instead: it installs Lunokod and shows the digits too.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Type the nine digits it shows. They work once, for ten minutes.

The computer has to be on, as for the app on your phone.

Safari forgets a page that isn't opened for a week. Add it to the Home Screen first (on a Mac, to the Dock) and connect there.

## Start a project

Write what you want to build, research or try. With no projects yet, the box for it is there at once; later press **New project** over the list. The project gets its folder and its name from your first message.

If no agent can work on the computer yet, the page leads to **Agents and usage**, with the commands to install one and sign it in. Run them on the computer: the page notices by itself when it's done.

## What you can do there

Chats, questions, tasks, files and what a task changed in them, attachments, usage and the main settings. You can search the list and any chat, select words to reply to them, and change or drop a message that is still in the queue. Select lines of a file, or of what a task changed, to write about them; a finished task's changes can be undone, and brought back, on its page. `⌘/` (`Ctrl+/` on Windows and Linux) shows the keyboard shortcuts.

## Notifications in the browser

In a browser on a computer, turn on **Settings**, **Notifications**, **In this browser**. The browser then asks whether to allow them. You hear about questions, answers and finished tasks while the page is open, even in a background tab. A click opens the right place. If you're looking at that chat already, nothing is shown.

If none appear, allow the browser's notifications in the computer's own settings. Browsers on phones have none: use the app there.

The number in the tab's title is how many things wait for you.

## What stays in the app

- adding, renaming and removing other devices;
- dictation;
- secrets, and files that may hold keys or passwords;
- the email, and installing agents.

## Disconnect it

In the browser: **Settings**, then **Disconnect this browser**. Do it when the computer isn't yours. You can also do it from the app: **Settings**, **Devices**.

A browser you haven't used for 90 days is disconnected by itself.

## Is it as safe as the app?

Almost. The chats are encrypted between the browser and your computer, and our relay can't read them. But the page itself comes from our server each time you open it. Whoever broke into the server and replaced the page could see the chats of those who open it then. The apps don't have this risk, so for what matters most use the app.
