# Install and connect

One command on the computer, one code on the phone. It takes a couple of minutes.

## Set it up

1. On the computer, open a terminal and run the command. It needs no administrator rights.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   It ends with a QR code and nine digits.

   macOS may say that a program can now run in the background. That's Lunokod: it has to run for your phone to reach it.

2. On the phone, open Lunokod and tap **Scan the code**. Point the camera at the code. No camera at hand? Tap **Type the digits**. No app at all? [Use a browser](browser.md): the same digits work there.

3. See that there's an agent. If none is ready yet, the app asks **Which subscription do you have?** and helps to install one.

![The first screen: scan the code or type the digits](img/first.webp)

The code works once and for ten minutes. For a new one, run this on the computer:

```sh
~/.local/bin/hegemon pair
```

> **Why "hegemon"?** It's the name of the program on the computer. The app is Lunokod, the command is `hegemon`, and they belong together.

## If the Mac has no git

The installation says so, and macOS shows its own window that offers the developer tools: git is among them. Press **Install** there and give it a few minutes before your first project. No window? Run `xcode-select --install`. git is what lets several tasks [work side by side](parallel.md) and lets you undo a task.

## On a Mac, from the app

If you have the Mac app, you can skip the terminal: press **Install on this Mac**. The app installs the program and connects to it by itself.

If the Mac has no git, the app offers to install it. Take the offer.

## Sign an agent in

Agents work under your own account, so each has to be signed in once.

| Agent | Where you sign in |
| --- | --- |
| Codex, OpenCode | From the phone, or on the computer |
| Claude Code, Antigravity | On the computer itself: in its terminal, or in the Mac app |

For Claude Code the command is `~/.local/bin/claude auth login`. The app on the phone shows it too, and notices by itself when you're in.

If you use an agent in the terminal already, it's signed in, and there's nothing to do.

## Connect another device

Open **Settings**, then **Devices**, then **Add a device**. It shows a new code to scan. Each connected device sees all the chats.

A second computer is added in the settings too, with **Add a computer**. Tap the computer's name on the main screen to go from one to another.

## Keep the computer awake

Agents work only while the computer is on. Lunokod keeps it from falling asleep while tasks are going. To reach it at any time, turn on **Don't sleep while plugged in** in the settings. A laptop with a closed lid sleeps all the same.

## Updates and removal

The program on the computer updates itself. If agents are at work at that moment, they go on where they stopped.

To remove it, run `~/.local/bin/hegemon uninstall`. It asks whether to delete the chats. Your projects stay where they are.
