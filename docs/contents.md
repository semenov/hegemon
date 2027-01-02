# What's in each note, in full

`CLAUDE.md` has a line per file; here is what each holds, for when that line doesn't tell which to open. A new file gets a line in both.

- `docs/from-source.md`: for people: the folders, building the server and the app from the sources, the relay, the settings' file, where things are kept, dictation's ways, how a chat works inside. `README.md` is the page for somebody who has just come: what it is, installing, the state of the apps, what our server sees, what isn't there yet; a release, an app given out or a change in the policy changes it too. Its picture, `docs/readme.webp`, is of the built-in example (`ExampleLook`).
- `docs/testing.md`: a scratch server and the simulator, the check on GitHub, `TestSend`, `-demo...` arguments, each UI test and its variables, the phone's probe log, frame times.
- `docs/vm.md`: the virtual Mac, a clean macOS for trying the installation, updates, the Mac app's first launch and connecting devices: `tools/vm.sh test`, held by `lunokod use mac-vm`.
- `docs/renaming.md`: Hegemon became Lunokod inside: what moved and how, what has the old name on purpose, `tools/old-name.py`.
- `docs/manual.md`: the docs for people, `manual/`, eight languages, on the site as lunokod.app/docs: how they are written, checked and put there, how the pictures and schemes are made.
- `docs/film.md`: the film about the app that makes one want it, made anew by `tools/film.py`: where the words, the stresses and what's pressed are changed, the draft voice, how it is shot on a made-up computer.
- `docs/mac-ipad.md`: the Mac app and the iPad (sidebar, the tasks as a third column, header, Return key, screenshots, UI tests there).
- `docs/duo.md`: the iPhone Duo: its sizes, the list beside the chat when it's unfolded, what has to survive a fold, folding the simulator.
- `docs/chat-ui.md`: the chat's bar and session panel, composer and keyboard, quick replies, attachments, pictures, answers, code, tables, times, scrolling, search in a chat.
- `docs/inbox.md`: the inbox: questions, permissions and notices from all projects, what a question has to say, comments under questions and tasks, who wrote what (authors), a yes that's carried out.
- `docs/projects-list.md`: projects, one chat per project, names and folders, old sketches, New, the list and its search, archive, delete, unread; where the rest of it went.
- `docs/project-chat.md`: the chat as the project's manager: work becomes tasks, news of tasks, silence, the order, putting right what hangs, what it still has to do.
- `docs/other-projects.md`: chats that keep to their project, work for one another, HQ (the chat over all the projects, once Planning), messages from scripts (`lunokod send`).
- `docs/settings.md`: the settings and what's fixed with which value, the agents' panel and screen.
- `docs/task-queue.md`: the queue, several at once, several small ones in one session, long commands, tasks by the clock, the pause before a limit.
- `docs/task-copies.md`: tasks in copies of the project (which projects, how many at once, the rules), merging, also over uncommitted changes, old copies.
- `docs/computer-room.md`: things there's one of (`lunokod use`) and the line for them, what a task made outside, room on the computer for heavy commands (`lunokod heavy`).
- `docs/task-store.md`: a task's states, conversation, title and text, cancelling one, undoing what a finished one changed, how tasks are stored; moving a task to another chat or a fresh session.
- `docs/task-screens.md`: the tasks on the main screen, a project's task list, a task's page and card.
- `docs/task-history.md`: the feed, the history of done tasks, how long they take, the statistics.
- `docs/files.md`: a project's files to look at: the tree, git's branch and colors, what's left out of git, a file's page and its highlighting, what the server may read and how it asks git; what a task changed.
- `docs/share.md`: Lunokod in other apps' "Share": the extension that sends by itself, the shared folder, what goes later and how, never twice.
- `docs/site.md`: a project's site or HTML page opened on the phone from a chat or a report: which ports may be, `lunokod site`, starting and ending it, the way of the bytes, what it can't do.
- `docs/topics.md`: topics, the chats outside the projects: the switch on the main screen, "Discuss separately", passing on to a project, becoming one, old ones, what their agent is told.
- `docs/places.md`: projects from other folders, only by `lunokod add` in a terminal (the app connects none): how it's kept, folders macOS guards. A project's path is `dirOf(name)`, not `~/Dev` + name.
- `docs/hosts.md`: several computers and people: the words (host, runner, slot, labels, member), a project's permanent ID and where it lies, members and refused access, who did a task and where, what's put off.
- `docs/tasks-plan.md`: where tasks are going (agreed Dec 23), in four steps, and which are done.
- `docs/workshop.md`: projects around clean repositories (work, public ones) in `repos/`, "Around repositories" in the app: `lunokod.json`, `lunokod repos`, how one is made, tasks over several of them, whose work stays on branches there, and goes from there for review (a pull or merge request)
  by one yes.
- `docs/friends-plan.md`: Lunokod for the user's friends (Dec 24): what's decided, the sign-in by email and code, what in the code is still tied to one person or the Mac, Linux, the steps, what the user has to decide.
- `docs/linux-app.md`: Lunokod's window for Linux, made of the Android app (`android/shared`, `android/desktop`): where what lies, building and starting, the package, how it updates itself, what a release takes, tying on the same computer, what it keeps, notifications, the icon in the panel, starting with the system, dictation, attachments, PDF, sites of another computer, the large screen, keys, the right button, the scale, trying it.
- `docs/linux.md`: the server on Linux: putting it on a machine, the systemd service, the Trash, pictures, bubblewrap, signing the agents in without a browser, trying it in a virtual machine.
- `docs/electron-app.md`: the browser's page as an app on Electron, for the Mac, beside the window on Compose: the comparison, what it's made of, safety, building and trying, what Linux and Windows will need, what to delete after the choice.
- `docs/web-app.md`: Lunokod in a browser on the same computer: what the page is made of, building it (`tools/web.sh`), settings, usage, dictation in it, trying it, taking it out; the page for other devices (one https page and the relay): its encryption, keys, risk, trying it, putting it out; going directly, a proposal.
- `docs/web-calls.md`: who may come in to the page and what it may ask the computer for (`webCalls`, `webFields`), each call with its reason; why deleting a chat is closed there
- `docs/web-inbox.md`: the inbox, the page of a question and its card in a chat, in the browser: addresses, going back, what was answered here before the computer says so
- `docs/web-parity.md`: the page in a browser beside the app on the iPhone: shooting both side by side (`tools/pairs.py`), what was put right, tasks for the rest, what stays different and why.
- `docs/web-dictation.md`: dictation in a browser, on the computer and from other devices: what recognizes, consent, what a browser may ask for, slow ways, trying it
- `docs/web-speech.md`: a trial of recognizing speech in the browser itself (GigaAM v4 in WebAssembly): speed, memory, headers, storage; the advice is not to build it.
- `docs/release.md`: the one command that installs the server on others' computers, its JSON for the app, updates by itself, taking a bad version back, removing, making a release (only with the user's yes), the license and others' parts, the iPhone app's archive for TestFlight (`tools/archive.py`), Apple's signature.
- `docs/protocol.md`: the protocol between an app, the relay and the computer, told so that another app (Android) can be written from it: connection, keys, requests, events, types, markup. `TestProtocolDoc` stops a path or a field that isn't in it: change it with the code.
  What goes to the apps has types of its own, `backend/wire.go`; recorded examples for all apps' tests: `protocol/`.
- `docs/protocol-review.md`: what's wrong with the protocol and what to change before a second app, what of it is done, what not to touch.
- `docs/versions.md`: versions of several apps, the server and the relay: the rules in force (what may change, names for what each can, how long the old is kept), "Update the computer" and "Update the app", which numbers to raise when, a request sent twice.
- `docs/first-launch.md`: the first launch (this Mac or another computer, an agent if none is ready), "This Mac" in the settings, trying it on a Mac without touching the real server.
- `docs/example.md`: the example without a computer, from the first screen (for Apple's reviewer too): a made-up computer inside the app, how it's kept apart from the real; `docs/app-store/`: the card, the texts for the review.
  What the relay keeps or sends changes, so does the policy.
- `docs/control.md`: the server run from the Mac app: its state, restart, the log to give to somebody (a new `log.Printf` goes into `log_formats.txt`); "Report a problem" in the app and where it goes; why `Log.add` takes no plain String.
- `docs/agent-setup.md`: installing an agent and signing in from the app, the card in a chat whose agent can't work, going on after the sign-in, the warning that a sign-in ends soon, why Claude and Antigravity don't sign in from a phone.
- `docs/few-projects.md`: the app for somebody with one project and an agent or two: it begins in the chat, what shows only with the second project, how to look at it.
- `docs/devices.md`: the computer's email, tying a phone by QR code or digits, the list of devices, what the relay keeps, its limits; the direct way in one network, past the relay, and the system's permission for it.
- `docs/engines.md`: what's the same for all agents: models, effort, compaction, queued messages, background tasks, going on after a limit, what's installed and signed in, a program that dies, switching to another agent (with the tasks, after a limit), who does a task, subagents.
- `docs/opencode.md`: OpenCode chats and tasks, the Go subscription, tasks, trying it without the subscription.
- `docs/starting.md`: the server's locks and their order, an agent that hangs (what's written to it, the stop, the log), an agent that's starting (messages, Stop, the queue, the common server of Codex and OpenCode).
- `docs/codex.md`: Codex chats and tasks, its sandbox and reviewer, `lunokod outside`, trying it without a login.
- `docs/antigravity.md`: Antigravity (Google: what its terms allow, what it must not be shown), instructions, the sandbox, how it went.
- `docs/token-usage.md`: tokens and limits counted, the forecast, the screen "Agents and usage", what a task's session carries along.
- `docs/pace.md`: how much of a subscription tasks may use: at once or evenly over the week, a ceiling; turns between projects, what's shown.
- `docs/step-checks.md`: the gate (our check of steps, its judges and tokens), what the agents' own reviewers are told.
- `docs/parity.md`: what works with which of the four agents, how it was checked, and what can't be; a new feature gets a line there.
- `docs/dictation.md`: GigaAM on the device itself, iPhone, iPad and Mac (how it's loaded, kept, what happens in the background), on the person's computer for a device that doesn't manage (`voice/`, `hearing*.go`, what's measured), the models to choose from and how one is added,
  the old way through the computer (steno, Whisper), which recordings are kept, the voice gate, how the text is typed in, answers read aloud, voice ideas.
- `docs/secrets-push.md`: secrets from the phone and to it, cards with them in the chat; push notifications.
- `docs/lock-screen.md`: answers right from a notification, the work on the lock screen and in the Dynamic Island, the widget: what goes where sealed, how often, how an answer isn't lost or sent twice.
- `docs/mac-permissions.md`: macOS's questions about Photos, Documents...: the command's signature, what agents are told, the hook that stops searches of `~`.
- `docs/storage.md`: how chats, tasks and keys are saved, the chats' tails, their old parts in pages, what's in memory and how much, deleted chats and bringing them back, damaged files, the daily copy and how to restore from it, going back to an older server, the log's size.
- `docs/restart.md`: how the server restarts by itself onto a new version, what it waits for, how to try that.
- `docs/letters.md`: the address our letters come from and moving it to lunokod.app, the way to ask for an invitation with its texts, what has to go out for the first friend.
- `docs/mine.md`: the user's own, not in git: the ids of their phone and iPad, the install commands filled in, the servers, where each key lies. Read it before installing, deploying or touching a key. How it's kept: `docs/instructions.md`.
- `docs/credentials.md`: signing, app ids, which keys there are.
- `docs/instructions.md`: what the agents are told: what may go to everybody, what only to those who have it (another project, another agent), what never (the user's own setup).
- `docs/language.md`: the interface's eight languages: how every new text is written and translated, in the app and on the server, the tone and the glossary of each; the words the app uses and the ones it no longer does (HQ is "General chat" there, the manager the "Project chat").
- `docs/speed.md`: the start, a long chat, memory, the processor and the disk: how to measure the app and the server, what was found, what was left and why.
- `docs/traffic.md`: what goes through the relay and how much, the list and the tasks sent as changes, how to measure, a device on a bad network.
- `docs/bad-network.md`: what the app and the server do on a bad network, why, and the stand that spoils it
- `docs/android.md`: the app for Android, begun (`android/`): how to build and check it (`tools/android.sh`), what there is, the connection, the main screen and the settings (with the pages and their navigation), reading a chat (and the demo with recorded messages), tasks and the inbox, why Kotlin and Compose,
  the least version, what the probes showed (encryption, a growing answer, the speech model), cases a fresh iPhone hides, Google's notifications, building and the slowed emulator, giving it to friends under Google's rules of 2027, the steps, what the user has to do. The probe: `tools/android-probe`.
- `docs/android-secrets.md`: the screen "Secrets" and the cards on Android and in the window for Linux: the lock, the clipboard, pictures of the screen, trying it.
- `docs/android-attach.md`: what goes with a message on Android: pictures, files, secrets, the model in the composer, "Share" from other apps; what is kept on disk of it and what never, how to try it.
- `docs/android-chat.md`: what a chat on Android has got after the rest: search in it, quotes, taking a message back, going on after a limit, deleted chats, another agent and signing in, a place on a site; `tools/android-chat.py`.
- `docs/android-files.md`: a project's files, what a task changed and undoing it, sites on Android: the proxy of its web view, files for other apps; `tools/android-more.py`, which tries all of it.
- `docs/android-usage.md`: usage, limits, the tasks' pace, the history's charts and statistics on Android.
- `docs/android-cases.md`: the hard cases on Android (weak phones, ended in the background, sizes, large letters, network, clock, TalkBack), what came of each on Android 10, 16 and the real phone; how the phone is used, `tools/android-sizes.py`, `android-hard.py`, `android-smooth.py`.
- `docs/android-consent.md`: the card before the first words to an agent on Android: what asks, "Share", trying it.
- `docs/android-release.md`: the app for Android as a file: the signed build, what a release takes and in which order, how the app updates itself, the page `/android`, links that open the app, trying it.
- `docs/android-dictation.md`: dictation in the app for Android: through the computer and on the phone itself (which phones manage, the loading, why ONNX Runtime stays at 1.23.2), what Android does with the microphone, how to try both.
- `docs/similar-apps.md`: other apps in the same niche (Dec 31): what they have, what their users complain of, what was taken from them and what wasn't, with why.
- `docs/history.md`: the renames, Tower to Hegemon to Lunokod: what changed, what kept the old name on purpose.
- `docs/architecture.html`: slides for the user, in Russian: how it all works from above (what lies where, how chats and tasks are tied, the markup, the paths of a message and of a task). Told from the code of Dec 29; when one of those changes, so does its slide.
  One file with nothing from outside, the fonts at its end hold only the letters it uses. After a change: `uv run --with playwright python tools/check-slides.py docs/architecture.html <folder>`: what's cut off or overlaps in six sizes, and screenshots to look at.
- `docs/how-we-work.md`: how we work with the reasons: one way of working, checking in the simulator, delivering, the server from launchd and
  its restarts, work in a copy, building and installing by hand, deploying the relay, what's easy to break, ideas not done yet.
- `docs/look.md`: colors, fonts and their sizes, the beacon, the icon, its numbers and how the user picked it, smooth streaming, the web page's sizes and its look on a phone.
