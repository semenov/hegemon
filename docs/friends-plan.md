# Hegemon for friends: the plan (talked over with the user, Dec 24)

The aim, in the user's words: "think what has to be added to the app so that not only I can use it". Now "everything is
plainly tied to me, to my iPhone, to my Mac". Nothing here is built unless struck out. When a step is done, strike it out here
and describe it in its topic's file.

Who said what matters here: **Decided** is the user's. **Proposed** is Claude's, and the user hasn't confirmed each point. **Found** is
from reading the code on Dec 24; the line numbers are of that day (commit 073aa58).

## Decided by the user

- Begin with the Mac and the iPhone, but build so that the phone may be an Android and the server a Linux machine, a remote one too. A Linux
  version is something "we'll need in the future in any case".
- Begin with the code. TestFlight is too early.
- Notifications and their keys on our server: now (hgm-bxu8rx).
- ~~Everything tied to the Mac in the server gathered in one place, so that Linux is easy later (hgm-tgejxr).~~ Done.
- Devices: the computer signs in by email, the phone is tied to it by a code (hgm-m6v72z; the scenario is below). "Let's make a simple version for
  now and improve it later, if we launch for a wide audience."
- Chats and tasks are not kept on our server ("keeping chats on our server would be quite wrong"): they stay on the person's computer.
  The end-to-end encryption stays.

## The scenario (agreed)

Two roles. A **computer** (a Mac or Linux) is the base: projects, chats, tasks and agents are there. A **screen** is what it's steered from (iPhone, iPad, Mac,
later Android). A Mac can be both at once.

- **Only the computer signs in by email.** At installation the person types an email and taps the link in the letter, on any device of theirs; the computer
  is in. The user: "the server is the base, so to speak". On Linux the same, in the terminal.
- **The phone isn't asked for an email.** It's tied to a computer by a QR code or a short number the computer shows.
- **Begun with the Mac**: installed, typed the email, it works; no phone is needed at all. Wants the phone too: points it at the code.
- **Begun with the phone**: the app says to install Hegemon on a Mac or Linux and point the phone at the code.
- **Only Linux**: a command installs Hegemon, asks for the email, then prints a code for the phone or for the app on a Mac. A Mac that is only the
  screen runs no agents itself.
- **Lost the phone**: the new one is tied by a code, the old one removed in the list of devices.
- **Once a computer is connected**: the app shows which agents are there and helps to install one and sign in (at least one is needed), then the
  folder of projects, then the first project and chat.
- To begin with the Mac in one installation, the server has to be inside the Mac app. Now they're two parts, and the server is installed from a terminal.

Turned down: signing in by email on every device; "Let the new phone in?" on the other devices (the user finds it superfluous). What was chosen has a
merit of its own: someone who gets into the email still can't reach the computer, that takes a code from it.

### What our server (the relay) keeps

The user: "on the server we'll keep, for a user, the tied servers and the tied clients". So: an email, its computers, and each computer's devices.

Proposed: who may come in is still decided by the computer alone, by its own list of keys (`devices.json`). The relay's list is for the record and
for notifications: name, kind, last seen, the address for notifications. Then whoever breaks into the relay can't add a device of theirs. A device
removed on the computer or on the phone goes from both lists.

## What was talked over (proposed by Claude)

1. The iPhone app: TestFlight, later.
2. The Mac's program: a signed installer that updates itself, instead of building from source. For the first friend one command is enough; then one
   Hegemon app for the Mac with the server inside.
3. Notifications: the user's Apple key can't be given to others, so our server sends them, with the text encrypted. The kind of phone goes with the
   address from the start, so that Google's can be added.
4. The first launch: a guide through installing on the computer, connecting, checking the agents (the Agents screen is there already) and choosing the
   folder of projects (now `~/Dev`).
5. Dictation goes through the user's steno, and the Whisper that stands in for it is installed apart too. Download a model with a button, and hide the microphone while there's none.
6. Versions: the friends' apps and servers will be updated at different times. The server says what it can do and the app hides the rest; a clear "update the
   computer" when it's too old. Now there's only `apiVersion`.
7. Guarding the relay: any Mac can connect now (the relay doesn't see what's said). It needs the sign-in, invitations or limits on load.
8. "Report a problem": a log without the conversations.
9. A description of the contract between phone and server (connection, encryption, requests, events): it's only in the code. Android will be written from it, as an app
   of its own: ours is Swift, about 16,600 lines.
10. Don't write "Mac" into new texts: show the computer's name.
11. One app will want several servers (a Mac and a remote Linux).
12. Linux: see below.

## Found in the code

### Before there's a connection, and when it's lost

- `Views/PairView.swift:22-29`: the first screen says to run `hegemon pair` and doesn't say what that is, where to get it, or that something has to be installed. No
  link. The Mac app (line 22) sends the person to the terminal too, on the very Mac.
- `Views/ListViews.swift:46-50`: a `hegemon://` link opened while a computer is connected ties the app to the new one at once: no question, and a failure is
  swallowed (`try?`).
- **The list and the settings don't say why there's no connection.** `Store.connection` carries the text ("The Mac is offline: it's asleep…", "This phone isn't paired any more",
  `Net/Relay.swift:47-52`), but `ConnectionBadge` (`Views/ListViews.swift:947`) and `SettingsSheet.swift:190` say only "Offline". A phone that
  was removed on the computer stays so for good, with no way on but Settings, Forget this Mac. (On the task list: hgm-pzmmwz.)
- Several computers: the app already keeps a list and which one is current (`Macs.all`, `select`, `Net/Macs.swift`), but there's no screen for it, `AppStore.mac` is
  one, and after `Forget` it doesn't go to the next. A notification names the chat, not the computer (`push.go:153`): put the computer's ID in when
  notifications move to the relay, or a tap won't know where to go.
- No demo: `PairedMac.demo` (`Net/Macs.swift:14`) is a leftover nothing uses. Without a computer there's nothing to look at, which Apple's review of an outside
  TestFlight build will also run into.

### Devices

- `hegemon pair`, `hegemon devices`, `hegemon devices revoke` are only commands (`backend/main.go`); the app has no list and no "Add a device".
- `Model/Store.swift:471`: iOS gives every app the name "iPhone", not the person's own, so two phones are told apart only by ID and date, and `revokeDevice`
  (`identity.go:151`) by name takes the first. The list needs the model, when it was last seen, and a name one can change.
- `Model/Store.swift:469`: on the Mac `hostName` froze the window for ~35 s at pairing once (`docs/mac-ipad.md`, Mac audit, 6). It'll meet everyone who starts on a Mac.
- One pairing at a time: a new code cancels the one before (`pairing.json`).

### Installing and updating the computer's part

- It takes a clone of the repository, Go 1.27, `make install`, then `hegemon install` and `hegemon pair` (README, Setup). No ready build, nothing says there's a
  newer version; the server restarts onto a new file by itself (`update.go`), but somebody has to put the file there.
- `tools/sign.sh` signs with an Apple Development certificate from Xcode. Without one macOS takes every build for a new program and asks about Documents, Photos
  and so on again (`docs/mac-permissions.md`). For others it has to be signed by us with a Developer ID and notarized.
- `hegemon install` keeps the PATH of the shell it was run in (`main.go:196`): node, cargo or an agent installed later somewhere unusual isn't found until it's run again.
- A new Mac has no git until Apple's command line tools are installed, and calling it opens a window that offers them. The server calls git in many places. Not tried on a clean Mac.
- `/usr/bin/trash` is there only since macOS 15 (its man page): on an older one a project can't be deleted (`archive.go:71`, `copies.go:741`). Say which macOS is needed, or move to the Trash another way.
- It builds for Intel Macs too (checked: the build only).
- The Mac sleeps: `caffeinate` holds it only while tasks are there (`auto.go:954`). A friend's laptop with a closed lid is simply "Offline", so this has to be said.

### The folder of projects

- `~/Dev` by default (`config.go:97`); another only by hand in `~/.config/hegemon/config.json`, and the server reads it once, at its start. If there's no such folder, the
  list is just empty (`api.go:178`), and it's made with the first project (`names.go:68`).
- `~/Dev` is also in the words to the agents whatever the setting is (`folders.go:19, 22`), and on the project's screen until the real path comes (`Views/ProjectSheet.swift:167`).
- Many keep projects in `~/Documents` or on the Desktop. macOS guards those: the server's very first look there puts a question on the screen, and it hangs until
  that's answered. The choice of the folder has to be made at the computer, or warn of it.
- A project is one level under that folder. Somebody with `~/code/work/api` sees `work`.

### What quietly needs an account of the user's

- **OpenRouter's key** (`~/.openrouter_token`, `opencode.go:71`; put there by hand, the app's text says so, `Views/Agents.swift:440`):
  - the names of new projects (`names.go:113`): without it a friend's first project is called `purple-unicorn`. The agent that's there could name it;
  - the gate of OpenCode chats on OpenRouter's models (`gate.go:40`). On the Go subscription it isn't needed.
  - With a key, the start of the first message goes to DeepSeek through OpenRouter for the name. The app doesn't say so.
- **Claude**: the projects' descriptions are made only by it (`describe.go:218`). With Claude signed in, an hour after the first start the server describes *all* the projects, one
  request each, on the friend's limits, unasked and unsaid. Without Claude each try fails, and is made again every day.
- **steno**, a service of the user's (`dictation_steno.go:30`), then Whisper: `brew install whisper-cpp` and a model put in place by hand. Without them the microphone is there all the same,
  records, and then shows "whisper-server isn't installed" (`dictation.go:131`). Whisper is forced to Russian (`dictation.go:135`), GigaAM is for Russian: a friend who speaks another language can't dictate.
- Every dictation is kept for good, with its sound (`dictation_log.go`; the user asked for that for themselves). For others: off, or said and with a term.
- **The Apple key and team** for notifications (`push.go:72-104`): without them they're off, which only the log says. The app's settings offer all the switches anyway.
- Claude chats start in Claude Code's `auto` permission mode (`config.go:97`). Whether every plan and account has it: not checked.

### Agents

- The Agents screen says what's missing and gives the commands (`Views/Agents.swift:359-440`), but they have to be typed at the computer, and Copy copies them on the phone. For a remote
  Linux that's no help: sign-in from the app is needed there.
- Nothing prompts to it on the empty list except the "Connect an agent" panel; "No chats yet" (`ListViews.swift:523`) invites to start a chat even when no agent is ready.

### Versions

- The handshake gives the server's `api` number, 2 (`relay.go:38, 334`); the app uses it for one thing, whether a request may be repeated (`Net/Relay.swift:241`). The app doesn't tell its own version
  at all (`hello`, `Net/Relay.swift:401`), so the server can't say "update the app".
- What a server lacks the app guesses by missing fields (`s.language != nil`, `store.startsOn == nil`), and the texts say "it shows up once it restarts" (`SettingsSheet.swift:25`, `Agents.swift:375`,
  `Store.swift:304`). That's true only for the user, whose new version is already installed; a friend would wait forever.
- The app's version is never raised (`project.yml:17-18`: 0.1, build 1) and isn't shown anywhere.

### The relay

- `serveMac` lets in anybody who makes a key; there are no limits by address, on new connections or on traffic, only 32 phones per Mac (`relay/main.go:45`) and 4 MB a frame. It has 128 MB of memory (`homebase.toml`).
- 2 GB of files for everyone together (`relay/blobs.go:30`): one person can fill it, and then nobody can send files. The room is checked before an upload, not held, so uploads at once can go over it. Needs a share each.
- `/healthz` tells anyone how many computers and phones are connected.
- It sees no conversations, but does see computers' IDs, addresses, times and sizes. With emails these become a person's: say so in a few lines about privacy, and keep emails out of the log.
- Its address is fixed in three places: `config.go:45`, `Net/Macs.swift:23`, and in every phone already paired. It's the user's own domain; a move means keeping the old one alive, as was done with tower's and hangar's.
- Its pages are English only and speak of Claude Code on your Mac (`relay/pages.go`).

### Reporting a problem

- The app keeps its last 300 lines of the connection (`Net/Log.swift`, `Log.text`, "for copying into a bug report"), but the Diagnostics screen they were for isn't there. The file on the phone is only in Debug builds.
- The server's log has names of projects, their descriptions, the start of commands and of errors (`describe.go:123`, `opencode.go:962`): it can't be sent as it is. It's never cut (7.6 MB from Dec 4 to 24).

### Names and leftovers

- `ai.semenov.hegemon` is in the app's ID, the LaunchAgent, the keychain, the topic of notifications (`push.go:30`). A friend can't build the app under it with an Apple account of their own; under
  another ID there'd be no notifications. So friends need our builds.
- Migrations only the user needs, harmless to others: Tower's folders, `~/Sketches`, claude-manager's descriptions, old relays, `hangar://`. The Planning chat is told that old notes on hangar are out of date (`planning.go:24`): nothing to a friend.
- "Mac" stands in some 35 texts of the app, 17 of the server's (`backend/russian.json`), iOS's permission questions and the words to the agents. A change of the last doesn't reach chats already going without `promptRev`.
- `docs/` and commit messages are public with the repository, and there's no license.
- The interface is English and Russian; everything else gets English.

### For TestFlight, when it comes

A build number that grows, a privacy manifest (`PrivacyInfo.xcprivacy`; none now), the answer on encryption (`ITSAppUsesNonExemptEncryption`), the production Apple server for notifications (`Push.env` already goes by the build), a privacy
policy, and for outside testers something to look at without a computer.

## Linux: what's left

Since Dec 24 all that ties the server to macOS is in one file, `backend/platform_darwin.go`; `platform_linux.go` has the same names, `platform.go` says what each is
for (hgm-tgejxr). The user asked for this only, so Linux is a base, not a version: it builds, its tests pass in a container but for two unsteady ones (`tools/test-linux.sh`, `docs/testing.md`), the server starts there,
answers `hegemon projects` and `chats`, and stops as it should. **Not tried on Linux: the relay and the app with it, any real agent.** What a new
version needs is to fill in `platform_linux.go`:

- **`installService` and the rest of the service**: a systemd user unit (`~/.config/systemd/user`, `Restart=always`, `loginctl enable-linger` so that it lives without a login),
  `ownService` from `INVOCATION_ID` and the unit's MainPID. Now `hegemon install` says it can't, the server is started by hand and doesn't go over to a new version by itself.
  Mind that systemd ends the unit's whole cgroup with it, the reviver (`startReviver`) and what the agents left running included, whatever session they're in: see `KillMode`.
- **`moveToTrash`**: the freedesktop Trash (`~/.local/share/Trash`), or a folder of ours on a server with no desktop. Now deleting a project with its folder says it can't, and nothing is deleted.
- **`toJPEG`**: HEIC, TIFF and pictures over 2.5 MB. Now they aren't shown, with the reason; ordinary PNG, JPEG, GIF and WebP are.
- **`trySandbox`, `sandboxed`**: bubblewrap or Landlock. Now there's none, and tasks that change nothing take turns with the others.
- **`stayAwake`**: does nothing; for a laptop, `systemd-inhibit`.
- Done, being a line or two: the computer's name (the host's), the state and the log in `~/.local/state` (`XDG_STATE_HOME`), copying without clones, processes' environments from `/proc`,
  no words about guarded folders and no hook against searches of `~`, "computer" for "Mac" in all the server's texts (`computer`), in Russian too.
- Dictation: nothing in it is macOS's by itself, steno and Whisper are asked over HTTP; but steno and GigaAM there run on the Mac's graphics chip. Without them it says what's missing.
- `tools/sign.sh` signs on a Mac only. The gate's prompt names `launchctl` and `brew`, not `systemctl` and `apt` (`gate.go`), the names of commands neither (`command_title.go`).
- The app says "Mac" in some 35 texts of its own.

On a remote server the agents also have to be signed in without a screen. Seen in their `--help` on Dec 24, **not tried**: `codex login --device-auth` and `--with-api-key`; `claude setup-token` (a long-lived
token, for a subscription). `agy login --no-browser` prints an address
and takes the code pasted back. `opencode auth login`'s help doesn't say how it does without a browser.

## Steps

**Step 1, before the first friend** (one who can be helped in person):

1. ~~The Mac's parts of the server in one place (hgm-tgejxr).~~ Done Dec 24, see Linux above.
2. Notifications through the relay, with the kind of phone and the computer's ID (hgm-bxu8rx).
3. The sign-in by email, the code for a phone, the list of devices in the app (hgm-m6v72z); with it the relay's limits: a share of files each, a cap on connections and attempts.
4. Why there's no connection, and what to do about it (hgm-pzmmwz).
5. Versions: both sides say theirs and what they can do; "Update the computer" or "Update the app" instead of "once it restarts". Early, since it only helps the versions that come after it.
6. Installing with one command: a signed, notarized build, the LaunchAgent, then the email. And a way to update: at the least the server says a newer one is out.
7. The first launch: the texts of the first screen, the agents, the folder of projects chosen (the guarded ones too), the first project.
8. Without the user's accounts: names of projects by the agent that's there, descriptions not all at once and not without asking, no microphone where there's no recognition.
9. A trial on a clean account or another Mac, from nothing to the first answer. Everything marked "not checked" here is seen then.

**Step 2, after the first friend**, by what they stumble on: one Mac app with the server inside, which updates itself; dictation's model by a button, languages other than Russian; "Report a problem"; the contract written down;
"Mac" out of the old texts; several computers in one app; TestFlight.

**Step 3**: Linux (systemd, signing the agents in from the phone), then Android from the contract, with Google's notifications.

The order inside step 1 is a proposal.

## For the user to decide

1. **Whom our server lets in**: anybody, a list of emails, or by invitation. Open; Claude proposed a list to begin with (in hgm-m6v72z: any email for now, with limits on letters and attempts, since the app isn't handed out).
2. **How the first friend's iPhone gets the app** if TestFlight is too early: their phone registered in the user's Apple team and our build installed on it; or TestFlight for this alone; or the friend begins with the Mac app only, no phone.
   Proposed: the last, then TestFlight.
3. **Descriptions of projects** at a friend's: leave them out, make them for the projects opened, or ask at the first launch. Proposed: only for those opened.
4. **Recordings of dictation** at a friend's: not kept, or kept for a few days. Proposed: not kept.
5. **The repository**: it's public without a license, notes and the user's words included. Leave it so, add a license, or close it.
6. **Who pays, if it grows**: the relay's traffic and letters (Resend's free plan is 100 letters a day). Nothing to buy now.

Not a decision but unknown: whether the agents can sign in on Linux without a screen, by a link opened on another device (above).
