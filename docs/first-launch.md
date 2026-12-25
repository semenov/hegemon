# The first launch (hgm-h4yjjq, Dec 25)

The user: people may not want our server on their Mac, "many are wary of doing that locally", so the app asks where the agents work; voice input isn't needed by all, it's chosen at the installation or later in the settings.
They picked the first of three drafts (`tools/first-launch-drafts`: two cards, then a page of steps).

- **On the Mac** (`Views/FirstLaunchView.swift`, `Model/FirstLaunch.swift`): two cards. *On this Mac*: the app runs the installation (`InstallHere`), shows each step, ties itself, asks for the email (can be put off: `docs/devices.md`),
  then the agents. The voice's box is off at first. *On another computer*: nothing is started; the command to copy, nine boxes for the digits, then that computer's agents.
- **iPhone and iPad** begin at the command (copy, or send it to oneself) and the code: `PairView`, the same as "Add a computer" and "Connect again". The digits are behind a button there; the camera is the main way.
- **A server that's here already ties the app by itself, without a question**, as before (the user's own Mac). After "Forget" the first card says it's here and connects.
- The steps after tying go on though there's a computer: `FirstLaunch.going` keeps them on the screen, set *before* the pairing. `RootView`'s `.id` stays the same meanwhile, or the page would be made anew in the middle of it.
  Closed halfway, the app opens at the list: the email and the agents are in the settings. A debug build's `-pairLink` skips the agents' page (`-demoLaunch agents` keeps it). While no agent is ready that page asks which subscription the person has (`docs/agent-setup.md`).
- **The last step, folders** (`FoldersPage`, asked for by `FirstLaunch.look` while the agents are on the screen): what the agents on that computer worked in, ticked, to be made projects. Skipped when nothing's found, the computer has chats, or its server is old: `docs/places.md`.
- **Settings on the Mac, "This Mac"** (`ThisMacRows`, whichever computer is on the screen; `docs/control.md`): the server, the folder for new projects, the log, the voice; to install or remove. Removing keeps the chats (`uninstall --keep-chats`), takes the voice away too, and the app forgets this Mac.
  A server built from the sources has no Update and no Remove there, a steno set up by hand (or older than its `status`: the user's) no Remove.
- **Voice** (`Net/VoiceHere.swift`): steno's own command (`~/Dev/steno/docs/install.md`), in the background whatever's on the screen. Closing the app stops it; the next time it goes on from the same byte. Used by other apps too, only Hegemon's
  key is taken back (`steno app revoke`). Afterwards the app asks for the list again, and the microphone comes or goes (`docs/dictation.md`); other devices hear it with the list's next change. Only from the app on that very Mac.

## Trying it on a Mac

On a clean one, with real clicks, a letter and macOS's questions: `tools/vm.sh test app other` (`docs/vm.md`). On this Mac, for one screen:

A copy of `ios/` with its own bundle id, ad hoc signed (`docs/mac-ipad.md`), opened with `open -g -n <app> --env HOME=<h> --env CFFIXED_USER_HOME=<h> --env TOWER_SERVICE=<label> --env STENO_STATE=<dir> --env STENO_PORT=<port> --args
-installFrom http://127.0.0.1:<relay> -relay ws://127.0.0.1:<relay> -demoLaunch here|voice|other -shot <png>`; `<h>` short, or the socket's path is too long. `-demoLaunch` presses the button; `-voiceFrom` is another install.sh. The trial release: `docs/release.md`.

- **In such a trial macOS takes both services away seconds after the app quits.** It unloads the launchd jobs an app started that it doesn't know as background items ("quitsupport", loginwindow, `/usr/bin/log show`), and it doesn't know those from a scratch `HOME`.
  From the real `~/Library/LaunchAgents` they stay: tried with a dummy job there started by the app. `log` alone is a zsh builtin and shows nothing.
- `tools/release.sh` signs with the Developer ID certificate (in the keychain since Dec 25). Here it waited at `codesign` for the keychain's question on the Mac's screen; the project's chat says that permission is permanent since. If it waits again: build the four files by hand with the same `-ldflags`, gzip them, `go run . list`.

Checked: Connecting (`testFirst`, `testDigits`) on the iPhone and the iPad, `SeveralComputers/testMenu`; on the Mac the whole way with a trial release and the real steno from GitHub: installing, a letter, the agents, the network gone, removing the voice, removing the
server and putting it back. Checked since in the virtual Mac (`docs/vm.md`): real clicks, the installation from hegemon.semenov.ai, a Mac without git, the server's staying after the app quits (a real `~/Library/LaunchAgents` there). Not checked: an Intel Mac.
