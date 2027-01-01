# The first launch (hgm-h4yjjq, made short by hgm-vjbxzc, Dec 25)

**Only what one can't begin without** (the user, Dec 25: "started it and off we go"): a server, and an agent if none is ready there. Nothing else is asked.

- **On the Mac** (`Views/FirstLaunchView.swift`, `Model/FirstLaunch.swift`): one button, "Install on this Mac", with what it does said above it: the app runs the installation (`InstallHere`), shows each step and ties itself. It isn't pressed by itself:
  "many are wary of doing that locally" (the user, before). Under it, quietly, "The agents are on another computer": nothing is started; the command to copy, nine boxes for the digits.
- **iPhone and iPad** begin at the command (copy, or send it to oneself) and the code: `PairView`, the same as "Add a computer" and "Connect again". The digits are behind a button there; the camera is the main way.
  The camera not allowed: said in the camera's place, with "Open the settings" (hgm-dp6wnw; it was an empty black square).
- **The camera has the whole screen** (`ScanScreen` in `PairView.swift` and `PairPage.kt`; hgm-22p2v8, Jan 1), wherever a code is scanned: within the page it came up below the edge. A cross (Android: "back" too) and "Type the digits" on it.
  The iPhone's own hints ("Slow down") are off. What the screen was left for is done once it's gone (`left`): a page that closes at the same moment, or the keyboard, would get lost. UI test: `Connecting/testCamera`.
- **A server that's here already ties the app by itself, without a question** (the user's own Mac). After "Forget" the page says it's here and connects.
- **The agent** (`AgentsPage`): one is ready there, and the app begins at once, the page is only a moment's "Looking". None: which subscription the person has (`docs/agent-setup.md`), and after the sign-in it begins by itself; "Later" is there too.
  A Mac without git has it said here with a button (`GitCard`: `xcode-select --install`, then its window is brought forward, it begins behind ours); the card goes by itself once git is there, two minutes in the virtual Mac. While it's there the page waits for a press.
- **The local network** (hgm-5ux259, Dec 31): a code whose computer listens directly leads to one more page, why the access is needed, with Continue; then the system asks and the app ties itself, without the relay if need be. Not on the Mac with its own server. `docs/devices.md`, Directly.
- The steps after tying go on though there's a computer: `FirstLaunch.going` keeps them on the screen, set *before* the pairing. `RootView`'s `.id` stays the same meanwhile, or the page would be made anew in the middle of it.
  A debug build's `-pairLink` skips the agents' page (`-demoLaunch agents` keeps it).

Taken out on Dec 25, each a step that could be put off, so not needed to begin: the voice's box and the computer's email (both are in the settings; the command in a terminal doesn't ask for the email either, `lunokod login`),
"What are you working on?" with folders to connect (`docs/places.md`), the list of ready agents with "Done". The two cards "Where will the agents work?" became a button and a line. The drafts of all that: `tools/first-launch-drafts`.

**The words** (hgm-338b65, Dec 29): the computer does the work, the phone directs it. "Server" isn't said at the first launch (the user: somebody new shouldn't have to know it), it's "a small program that works in the background";
that the computer has to be on and awake is said there, on the phone and on the Mac. In the settings' "This Mac" it's still the server.

## Consent (hgm-qpqpk9, Dec 31)

**On purpose against "no step one can begin without"**: Apple's rule 5.1.2(i) wants it said that personal data goes to somebody else's AI, whose, and a yes before that. So before the first words go from a device to an agent a card
comes up (`ConsentCard`; words and storage: `Model/Consent.swift`): what its company gets, that Lunokod's server can't read it; Agree, or Not now. Not at the launch: with the first message, when it's known which agent it is.

- **Once for each agent on each device**, kept in the app group's defaults (on the Mac in the app's own), so that "Share" knows it too. Taken back in the settings, "Data for agents" (`ConsentSheet`). An agent already at work goes on then: only what this device sends is held.
- **Everything that carries words asks** (`Consent.shared.ask`, `.stops`): the box (`Composer.agent` has no default, so a new box can't forget it; the text stays in it until the yes), ready answers, tasks (start, answer, another model), questions, sending again, another agent for a chat (it gets the
  whole conversation), a site's "ask the chat", a project's description. Allow, Deny and Stop don't: there's nothing of the user's in them. **A new way to send words needs it as well.**
- **Where no card can be**: from a notification words aren't sent, they go into the box of that question, and a notification says so (`NoteAnswers.take`; whose they'd be is `agent` in the note; from an older server without it any one consent is enough). In "Share" the card is a page of the extension's; what waits there from before a
  consent was taken back stays with that reason, and "Send again" asks.
- **What the server sends by itself** (`describe.go`, the gate's judges, names of chats) is named in the card: another agent signed in there may get a small part. Projects are described only once there's a chat or a task (`anyTalk`). The server doesn't know the consents. A new use of that kind: change `ConsentWords.others`.
- The card has a link to the privacy policy (`ConsentWords.policy`, the same as in the settings): the relay's page, there once the relay is deployed.
- The example (`isExample`) never asks: nothing leaves the device there.
- On Android: `docs/android-consent.md`. A text changed here is changed there too (`tools/words.py`).
- The simulator and the unit tests never ask (`Consent.make`); `-demoConsent YES` is a new device, `-demoConsent` forgets at each start. UI test: `ConsentAsk`.

## What came of it in the settings

- **Settings on the Mac, "This Mac"** (`ThisMacRows`, whichever computer is on the screen; `docs/control.md`): the server, the log; to install or remove. Removing keeps the chats (`uninstall --keep-chats`), takes the old voice input away too if the app had put it, and the app forgets this Mac.
  A server built from the sources has no Update and no Remove there.
- **Voice** (`Net/VoiceHere.swift`), until Dec 28; since then the app has its own model and only removes what it had put (`docs/dictation.md`, The Mac app). Was: steno's own command (`~/Dev/steno/docs/install.md`), in the background whatever's on the screen. Closing the app stops it; the next time it goes on from the same byte. Used by other apps too, only Lunokod's
  key is taken back (`steno app revoke`). Afterwards the app asks for the list again, and the microphone comes or goes (`docs/dictation.md`); other devices hear it with the list's next change. Only from the app on that very Mac.

## Trying it on a Mac

On a clean one, with real clicks, a letter and macOS's questions: `tools/vm.sh test app other` (`docs/vm.md`). On this Mac, for one screen:

A copy of `ios/` with its own bundle id, ad hoc signed (`docs/mac-ipad.md`), opened with `open -g -n <app> --env HOME=<h> --env CFFIXED_USER_HOME=<h> --env LUNOKOD_SERVICE=<label> --env STENO_STATE=<dir> --env STENO_PORT=<port> --args
-installFrom http://127.0.0.1:<relay> -relay ws://127.0.0.1:<relay> -demoLaunch here|other -shot <png>`; `<h>` short, or the socket's path is too long. `-demoLaunch` presses the button; `-voiceFrom` is another install.sh, for the voice's row in the settings. The trial release: `docs/release.md`.

- **In such a trial macOS takes both services away seconds after the app quits.** It unloads the launchd jobs an app started that it doesn't know as background items ("quitsupport", loginwindow, `/usr/bin/log show`), and it doesn't know those from a scratch `HOME`.
  From the real `~/Library/LaunchAgents` they stay: tried with a dummy job there started by the app. `log` alone is a zsh builtin and shows nothing.
- `tools/release.sh` signs with the Developer ID certificate (in the keychain since Dec 25). Here it waited at `codesign` for the keychain's question on the Mac's screen; the project's chat says that permission is permanent since. If it waits again: build the four files by hand with the same `-ldflags`, gzip them, `go run . list`.

Checked before the steps were taken out: Connecting (`testFirst`, `testDigits`) on the iPhone and the iPad, `SeveralComputers/testMenu`; on the Mac the whole way with a trial release and the real steno from GitHub: installing, a letter, the agents, the network gone, removing the voice, removing the
server and putting it back. Checked since in the virtual Mac (`docs/vm.md`): real clicks, the installation from lunokod.semenov.ai, a Mac without git, the server's staying after the app quits (a real `~/Library/LaunchAgents` there). Not checked: an Intel Mac.

## The whole way, walked on clean computers (hgm-2mtvch, Dec 31)

From the installation to the first finished task and a restart of the computer: Ubuntu 24.04 (multipass) and macOS 27 (`docs/vm.md`), with 0.1.1 from the site and with this code; from the phone and from the Mac; no agent, one agent (a stand-in), no git, no `~/Dev`; both languages.
The command takes 6-7 s, on both; after a restart all is back by itself; a real notification came to the simulator through the real relay.

Mended, each a place where one stopped or lost something without a word:

- **`lunokod pair`, `claude auth login`: "command not found".** `~/.local/bin` isn't in a new Mac's PATH at all, on Linux only after the next login. So texts give `~/.local/bin/lunokod ...`, the server's own words what works in that terminal (`calledHere`), and an agent's command comes with its path from the computer (`program` in `agents`).
  Turned down: adding a line to the shell's settings; it would help only in the next window, and it's the person's file.
- **New projects were without git** where git knew no name for commits: `docs/task-copies.md`, In copies.
- **A sign-in made in a terminal** was seen only with that sheet open, else within 6 hours. Now in 15 s.
- **The question about notifications** stood over "Which subscription do you have?". It comes with the first message (`Push.enable(may:)`, `somethingSaid`).
- **git on a Mac** was a command to copy out by hand, broken in the middle; a button now.
- **On the Mac the field lost the cursor** when a draft became a chat (`Composer.begun`).

Seen and left: the note about bubblewrap at the installation on Linux sends one to the docs. Not tried: a real sign-in to its end and a real agent's first answer there; the camera; Gatekeeper with an app that's downloaded.

**Walked again the same evening** (hgm-w2pnyj), from https://lunokod.app and the README, with 0.1.1 and then this code put over it as a release does. The command to the code: 8 s. Mended:

- **In macOS's Terminal only the code was seen**: "open Lunokod on the phone" and the word about git stood above it, off the screen. What to do is under the code now (`cmdPair`); after the phone is connected it says that the window can be closed, and git once more.
- **git, begun from the terminal**: macOS's own window is opened by the installation (`offerGit`), not over ssh and not with `--json`; nobody has to copy `xcode-select --install`. Under the code stands what that window is.
- **No app**: the terminal and the README name web.lunokod.app, where the same digits work, with 0.1.1 too. A first project begins there too (hgm-z9ddzw).
- **"Open Lunokod there and press Sign in"** came first, to people who had installed by the command and have no app on that Mac. The terminal is first now, on Android too.
- **The digits on the phone**: spaces were put into the field between keys, and one typed right then was lost (`PairView.type`). Now what's typed is never rewritten.
- **"Delete the chats? [y/N]"** at the removal read as "remove at all?". It says now what each key does.

From the Mac app, the same evening: Install on this Mac (under 6 s), git, Claude Code by its own installer (its sign-in opens in Safari by itself), a stand-in in its place, the consent card, a first project, its report: nothing to mend.
Trying the git window again in the same VM: `pkill -f "Install Command Line"` first, or it shows its old "The software was installed".
