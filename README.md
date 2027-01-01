# Lunokod

Tell it what you want from your phone. Lunokod turns the message into tasks, runs them with the coding agents you already pay for
(Claude Code, Codex, OpenCode, Antigravity) on your own Mac or Linux box, and merges what's done.

**[lunokod.app](https://lunokod.app)** · **[Watch the video, 2:42](https://lunokod.app/#film)** · [Privacy](https://lunokod.semenov.ai/privacy)

<a href="https://lunokod.app/#film"><img src="docs/readme.webp" width="640" alt="The main screen with usage, questions and tasks; a project's chat asking a question with ready answers; a step that waits for permission"></a>

<sub>The example built into the app: the projects are made up.</sub>

- **Say it in the chat.** Questions are answered at once; work becomes tasks and starts by itself, while you go on talking.
- **Each task has a session of its own** and, where the project has git, a git worktree of its own. Several can go at once; finished ones are merged into main one by one.
- **A task that needs you asks**, with ready answers to tap. The others don't wait for it.
- **The code and the chats stay on your computer.** The phone talks to it end-to-end encrypted.

## Install

> **The iPhone and iPad apps are in a closed beta, by invitation** (January 1, 2027). They aren't in the App Store or on TestFlight yet.
> Without an invitation there are the apps for the Mac and Linux, and [the browser](#without-an-invitation).

On the computer where your agents work:

```sh
curl -fsSL https://lunokod.semenov.ai/install | sh
```

It installs the server, without root, and shows a code to scan with the app, and digits to type if you have no camera at hand. From then on it updates itself.
Then the app, or the browser, helps to install an agent and sign in, if none is there yet.

You need:

- a Mac with macOS 13 or later, or Linux with systemd (x86_64 or arm64), that's on and awake while the agents work;
- at least one of the four agents, with your own account there;
- git, for tasks that work side by side.

To remove it: `~/.local/bin/hegemon uninstall`. It asks whether to delete the chats too; your projects stay. (The command, like this repository, still has the project's earlier name, Hegemon.)

### Without an invitation

**In a browser**, on any computer or phone: open [web.lunokod.app](https://web.lunokod.app) and type the nine digits the installation shows (`~/.local/bin/hegemon pair` gives new ones).
[What is only in the apps](https://lunokod.app/docs/browser/).

**The apps**, less finished than the iPhone's:

- **Mac**, macOS 15 or later: [download](https://lunokod.semenov.ai/dl/latest/lunokod-mac.zip), unpack, drag to Applications.
- **Linux** with a desktop: the command above installs the window along with the server.

**The iPhone app** can be built with Xcode, your own Apple team and app ids: [docs/from-source.md](docs/from-source.md). Such a build gets no notifications.
The Android app hasn't been released; it can be built too: [docs/android.md](docs/android.md).

## What our server sees

Your devices reach your computer through our server (or directly, when they're in the same network). It passes on encrypted messages and has no key to them. It does see:

- the network addresses of your computer and devices, when they connect and how much data passes;
- your computer's ID, a random-looking number made from its key, and the public keys of the devices that connect to it;
- your email and the names of your computers and devices, only if you give an email; everything works without one;
- what you send with "Report a problem": your words, your email if you add one, the versions, the kind of device and the technical logs, cleaned of names and contents. You see all of it before it goes.

There are no ads, analytics or tracking. The agents work as they always do: what they read goes to Anthropic, OpenAI, Google or whoever runs the model you chose. In full: [the privacy policy](https://lunokod.semenov.ai/privacy).

## What isn't there yet

- **A public app**, for any phone. See above.
- **Many users.** So far it's used every day by the one person who makes it. Expect rough edges.
- **Linux with every agent.** On a live Linux server only Claude Code has been tried; Codex, OpenCode and Antigravity haven't.
- **The same from every agent.** Some things only Claude Code can do; [docs/parity.md](docs/parity.md) says what works with which, and what was only tried with a stand-in.
- **Work while the computer sleeps.** Close the laptop's lid, and the tasks wait until you open it.

Found a problem? [Open an issue](https://github.com/semenov/hegemon/issues).

## More

- [Building from the sources, settings, where things are kept, how it works inside](docs/from-source.md)
- [The server on Linux](docs/linux.md) · [Dictation](docs/dictation.md) · [The protocol](docs/protocol.md) · [Releases and updates](docs/release.md)
- [All the notes](docs/contents.md): written for the agents that build Lunokod, through Lunokod itself

## License

[Apache License 2.0](LICENSE): use the code, change it and pass it on, in paid products too. The name Lunokod and its sign aren't covered by it: give your own version another name and icon.
What isn't ours, fonts and libraries among it, stays under its own licenses: [THIRD-PARTY.md](THIRD-PARTY.md).

Lunokod is an independent project, not affiliated with the makers of these agents.
