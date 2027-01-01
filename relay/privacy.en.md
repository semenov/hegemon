# Lunokod: Privacy Policy

*Updated on January 1, 2027. To write to us: "Report a problem" in the app, or, openly to all, [on GitHub](https://github.com/semenov/lunokod/issues).*

Lunokod is an app for iPhone, iPad,<!--android Android,android--> Mac and Linux that talks to coding agents, such as Claude Code or Codex, running **on your own computer**. In short:

- Your chats, tasks and files stay on your computer and your devices. We can't read them.
- Between your devices and your computer they travel encrypted from end to end, directly or through our server.
- What you write to an agent goes from your computer to the company that makes that agent, under your account there.
- There are no ads, no analytics and no tracking, and we sell nothing about you.

## What is on your devices

- The keys that connect this device to your computer, in the system's keychain; on a Mac and on Linux, in files that only your user can read.<!--android On Android they're encrypted with a key that the system keeps.android-->
- Messages and answers from notifications that aren't sent yet, among them what you've shared to Lunokod from other apps, what you've typed and not sent, and small marks such as which folders are open. So that sharing works, also the names of your computers, projects and topics. Chats themselves are loaded from your computer.
- If you use dictation, the speech model (some 480 MB or less, downloaded once from our server).

Deleting the app deletes all of it except the keys, which iOS may keep in the keychain. To make them useless, remove the device first: Settings, Forget this Mac, or Settings, Devices on another device.

## What is on your computer

The Lunokod program there keeps the chats, the tasks, the files you've attached, the secrets you've given it and the list of connected devices. All of it is in your user's own folders. It's removed with `~/.local/bin/lunokod uninstall`, which asks about the chats.

## What our server sees

Our server (the relay, lunokod.semenov.ai) connects your devices with your computer when they aren't in the same network, and passes notifications on. It has no keys to what goes through it. It does see, because it has to:

- **network (IP) addresses** of your computer and devices;
- the computer's **ID**, a random-looking number made from its key, and the public keys of the devices that connect to it;
- **when** they connect, and **how much** passes.

Of this:

- **In memory only**: network addresses and marks of the devices' keys, to hold off abuse. They're forgotten within about two days after the computer was last connected, and whenever the server restarts. Addresses aren't written to the log or to disk.
- **In the server's log**: the first eight characters of the computer's ID, when it connected and disconnected, the time and size of files, notifications and problem reports it passed, that a sign-in was asked for. No addresses, emails, names, or contents. The log has a fixed size (30 MB), and the oldest lines are overwritten.
- **Files** you attach or open lie on the server encrypted, with a key the server doesn't have, until they're fetched, an hour at most.

In the same network your devices can talk to the computer directly, and then the chats don't touch our server at all.

## In a browser

Lunokod also opens in a browser on any device, at [web.lunokod.app](https://web.lunokod.app). The browser is connected to your computer like any other device: the chats go through our server encrypted, and we can't read them. The browser keeps its key in a form the page can't give out, what you've typed and not sent, and small marks such as the language. Safari can't store a key in that form, so there it is stored encrypted, and whoever replaced the page could take the key itself. "Disconnect this browser" deletes the key.

**The page itself comes from our server**, each time you open it. Whoever managed to break into the server and replace the page could see the chats of those who open it then, and write to agents in their name. If they had allowed it the microphone, it could also listen while it was open. The apps don't have this risk.

## Your email, if you give it

An email is optional, everything works without it. If you enter one (Settings, Email, or `~/.local/bin/lunokod login`), our server keeps: the email, the names and kinds of your computers and their devices ("Anna's iPhone", iPhone), when each was added and last seen. It serves to sign your computers in, and for nothing else: no newsletters.

"Sign out" takes that computer and its devices off this record; the email is deleted together with its last computer. "Delete the email from the server", in the same place, deletes the whole record at once: the email, all its computers and their devices. You can also write to us, and we'll delete it.

## When you report a problem

"Report a problem" sends us what you wrote, your email if you gave one for an answer, the versions, the kind of device and the technical logs of the app and your computer's program, cleaned of names and contents. All of it is shown to you word for word before you send it. Nothing is sent without your tap. Unlike your chats, our server can read this: it keeps it until the letter with it has gone to us, a month at most. We keep the letter as long as we need it to find and fix the problem.

## Backups

**Backups** of the server are made every night, encrypted, and kept up to six months. What you've deleted, and files that happened to be on their way at that moment (still encrypted with your key), goes from them as they expire.

## Who else gets something

- **The agents' companies.** Your messages, attachments and the project files an agent reads are sent by the agent on your computer to its maker or to the service whose model you chose: Anthropic (Claude), OpenAI (Codex), Google (Antigravity), OpenCode and the model's provider. If Claude is there, it also gets the readme and the list of files of your projects, to write their short descriptions. This happens under your own account and those companies' terms and privacy policies. We aren't between you and them. Before the first message to each agent the app says who gets the data and asks for your consent. You can take it back in Settings, “Data for agents”. For small things (checking a risky step, naming a chat) Lunokod may also ask another agent you're signed in to on the computer: it gets only what that takes.
- **Apple**, to deliver notifications: the device's address for notifications, and a text encrypted with a key that only your device and your computer have. Apple sees that there's a new message, not what it says. The work on the lock screen and in the widget goes the same way: Apple and our server see that something is being worked on, and when, not what.
- **Google**, to deliver notifications to a phone with Android, once you've allowed them there: the same, the app's address for notifications and the encrypted text. Google sees that there's a new message and when, not what it says. We've left Google Analytics out.
- **Resend** (resend.com), which sends our letters: your email and the sign-in letter, with your computer's name and a link good for 15 minutes; and the problems you report, on their way to us.
- **GitHub**, where our programs are kept: the program on your computer looks there for a new version every few hours, and the apps for<!--android Android,android--> Mac and Linux are downloaded from there. GitHub sees the network address, as with any download.
- **GitHub or other sites**, otherwise only if you open a link or tap to show a picture that lies there: that site sees your address, as in a browser.

## What the app asks permission for

- **Microphone**: to dictate. Speech is turned into text on the device itself, or on your own computer if you choose that in the settings, and always when you dictate in a browser; it then goes there encrypted. Recordings are kept nowhere and never come to us. Answers are read aloud by the system's own voices, on the device.
- **Camera**: to scan the connection code and take pictures you attach. **Photos**: to attach pictures and to save them.
- **Local network**: to reach your computer directly.
- **Notifications**: to tell you that an agent is done or waits for you.
<!--android- **Installing apps** (Android): to put a new version in place of this one, as it doesn't come from a store.android-->

Each can be refused, the rest goes on working.

## The example

"Look at an example" on the first screen shows made-up projects. It works inside the app: what you type there is sent to nobody and disappears when you close it.

## Your rights

You may ask what we hold about you, have it corrected or deleted, or object to its use; the law of your country may give you more, including a complaint to your data protection authority. Without an email we have no way of telling which computer is yours, so tell us its ID. We keep data only for what's described here: to provide the service you asked for and to protect it from abuse.

Lunokod isn't meant for children under 13, and we don't knowingly keep their data.

If this policy changes, the new text appears here with its date, and important changes are told in the app.
