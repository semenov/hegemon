# The app's and the server's versions (hgm-bhsbu9, Dec 25)

How it is, and since Dec 31 (hgm-8yyjwe) the rules for several apps: proposed in `docs/protocol-review.md`, and taken when the user said to get ready for Android.

Friends' apps and servers are updated at different times. Each side says its version, and what one lacks is said as "Update the computer" or
"Update the app", with how. Before: "it shows up once it restarts", true only for the user's own Mac.

## The rules

**1. What exists is never changed.** Fits without a word: a new field that may be absent; a new path, `t`, `op`; a new value where the document says that values may come; a limit made wider.
Doesn't fit: taking out or renaming a field, another type, unit or meaning; a field that has to be there in a request; a new value that an app must understand to be right. Then the new thing goes beside the old one, and the old one goes when rule 5 lets it.

**2. A number for "too old", names for "has it".** The hello says which app it is, `client`: `ios` (the iPad too), `mac`, `android`, `linux`. What each can is a list of names, `can`, told inside the encrypted connection: the server's in `GET /api/version`, the app's in `POST /api/device`, the relay's in `GET /v1/about`.
A name is for a thing that one side has to know of the other before it acts. So a phone app without a files page says so, whatever its number.

**3. Each app has numbers of its own**: the least and the wished (`appRules`), the version last released (`appsOut` in the relay). Android begins at 1.

**4. Never a dead end while something works:**

| Older | What works | What's seen |
|---|---|---|
| the server, a little | all it can; the rest is hidden or, where one looks for it, named | there "Update the computer", with how; a dot on the settings |
| the server, below the app's least | chats, tasks, answers | a line over the list: "The computer has an old Lunokod", a tap shows how |
| the app, a little | all it can; an item it doesn't know is a quiet line | "Update the app" there and in the settings, with a dot. Only a newer version is out: "0.3.1 is out" in the settings, no dot |
| the app, below the server's least | nothing: it isn't let in | the note that says so, with how. Only for a hole in the encryption or a loss of data, never for convenience |
| the relay | all but what needs it | nothing: it's ours to update, before the others. The server's log says what it can |
| two devices, one newer | each by itself | nothing |

**5. How long the old is kept.** The times are the ones proposed on Dec 29; **the user hasn't talked them over**, only said to do this list.
- The *server* keeps what an app needs for **six months** after that app's successor was released.
- An *app* works with servers of the last **three months**; with older ones the chats still open (rule 4, the second row).
- The *relay* keeps everything while anybody uses it: it's one, and we can see who comes.
- Before something is taken out, the log says whether anyone still asked for it in the last month. The time is the least, the log decides. The server logs each call (`api: GET …`), but `docs/storage.md` cuts its log: count that one path for a month first.
- Released in this order: relay, server, app. An app never needs a server that isn't out.

**6. What's unknown breaks nothing**: how each kind of thing is taken, `docs/protocol.md`, Versions. A new kind of item has a `text` that makes sense by itself.

`TestProtocolDoc` stops a new path, field, code or name that isn't written down; `TestNamesInApp` holds the app's table of names to the server's. Still to come: recorded messages of released versions that both sides' tests read (`docs/protocol-review.md`, 13).

## The numbers and the names

- **The app's version**: `MARKETING_VERSION` in `ios/project.yml`, the one place. The app, its extension (App Store Connect wants them equal), the settings and the
  hello take it from there. xcodegen writes 1.0 into `Info.plist` unless `project.yml` names `CFBundleShortVersionString` itself. For each upload to TestFlight raise `CURRENT_PROJECT_VERSION`.
- **The server's version**: stamped in by `tools/release.sh`; built from the sources it has none ("From the sources" in the settings). The two needn't be equal.
- **What decides isn't these versions but**:

| | Said by | Compared with |
|---|---|---|
| what the server can do | `serverCan` (`backend/versions.go`), as `can` in `GET /api/version` | `ServerInfo.can("files")` in the app. A server from before Dec 31 says no names: they follow from its number, `ServerInfo.since` |
| how old the server is | `apiVersion` (`backend/versions.go`), in the welcome and `GET /api/version` | `AppVersion.server` (`Versions.swift`): less → "Update the computer" in the settings; `AppVersion.oldestServer`: less → the line over the list |
| what the app can show | `AppVersion.can`, in `POST /api/device`; kept in `devices.json` until another version of the app comes | `pairedDevice.can`. Nothing asks it yet: the first will be what the server sends by itself |
| how old the app is | `AppVersion.api`, in the hello as `api` (with `client` and `app`, its version) | `appRules[client].wanted`, in `GET /api/version` as `app_api`: less → "Update the app"; `.oldest`: less → not let in |
| what the relay can | `relay/about.go` | `relayAbout`; passed on as `relay`. A shorter `frame` than ours is kept to, a longer one isn't used: devices have to take it too |

**When something new is made**:
- it needs the server to have it: a name in `serverCan` and in `docs/protocol.md`, and the app asks `server.can("…")`. `apiVersion` stays;
- the app is worse without it: raise `apiVersion` and `AppVersion.server` too. Not for every new thing: a nudge that's always there isn't read. In an app for others only after a server with that number is *released*, or `lunokod update` has nothing to give them;
- an old app misses something: raise `AppVersion.api` and `wanted` of *that* app in `appRules`, once its new version can be got;
- an app is released (people can get it): its version into `appsOut` (`relay/about.go`), and the relay deployed. Empty now, no app is released. Android's: `docs/android-release.md`.

- Nobody is below `oldest`, it's 0 for all. Such an app is told `app_too_old` with `errOldApp`; apps from before Dec 31 know that by its first words ("This app is too old") and show their own text (`Trouble.oldApp`), so the sentence stays. Those from before Dec 25 say no number, which is 0.
- An app without `client` is from before Dec 31: the iPhone's or the Mac's, by the device's kind (`clientOf`). One with a name the server doesn't know is let in and told nothing.
- **Errors** have a `code` beside the sentence since Dec 31 (`backend/refusals.go`; the list: `docs/protocol.md`, Errors). A new one only where an app does something about it: `coded(why…, errBody("…"))`; all others get the general one of their status by themselves.
  The three sentences that older apps go by don't change. That an agent is signed out: `signin` in the answer's end and in the task, not the words.

## Where it's seen

Over the list: the line of rule 4 (`OldComputerNote`), only with a server before API 3. Settings: the app's version under App; the computer's under the computer, and there the note with the command (`UpdateComputerNote`). A mint dot on the gear when either is to be updated.
In place of what an old server doesn't have: the settings, an agent's card, devices, email, history. Any call it doesn't know (`unknown_call`) becomes `StoreError.oldComputer`, in one place (`AppStore.call`).
The list of devices names those whose app is old. The command depends on the server (`Update.computerHow`): released, `~/.local/bin/lunokod update`; from the sources, `git pull && make install`; `ready` (a new version is there and
the server goes over to it within ten minutes): nothing to do; `newer`, `newer_why`: it couldn't install itself, and why.

## A request sent twice

When the connection breaks before the answer, the app sends the request again over a new one, with the same `key`. Servers up to 0.1.0 said API 2, "I remember keys", and never looked at them: the thing was done twice.
Since API 3 `backend/repeat.go` does it once and gives the first one's answer to both, for 10 minutes, in memory.

- A server started anew remembers nothing: the welcome has `run`, new with each start, and the app repeats only to the same one. No `run` (0.1.0): not repeated, the error is shown.
- Always repeated, to any server (`RelayConnection.harmless`): what only asks, `/read`, the address for pushes, and what carries a `client_id`, which the server looks for among the saved chats and tasks. Found, but `failed` (its agent never got it): sent for real since Dec 31, `backend/send_again.go`; till then the app heard "ok" and nobody saw the message.
- Apps from before repeat by `api >= 2`, so with a new server they're safe too, but for a restart in that very second.

## Trying it

`Versions` (UI test) beside `tools/versions.sh <dir> <port> <sim>`: `<dir>` has `relayd` and any version's `lunokod`; it loses the answer to one change on the way and breaks the connection. The released 0.1.0:
`curl -fsSL https://lunokod.semenov.ai/dl/0.1.0/lunokod-darwin-arm64.gz | gunzip`, with `LUNOKOD_OLD=1`. An app from before: `git archive <commit>` into a folder, build there. In `serve.log` the change is once, then "came again: the same answer".
A release build has to compile: `xcodebuild -configuration Release` now and then; `Log.probe` does nothing in it.

**What was tried, Dec 31** (hgm-8yyjwe), in the simulator and with a Go client: today's app with the released server 0.1.0 (the line over the list, the settings), with today's, and with today's server behind the relay from before; the apps of Dec 24 and of that night
with today's server and relay; the server from before behind today's relay. For an app that's too old, a wished one and a released one: a server with other `appRules`, a relay with an `appsOut`, `LUNOKOD_LOOK=1`.

**The numbers until 16**; since then new things have names only.

API 5 (Dec 25; 4 is folders, `docs/places.md`): the computer installs agents and signs in to them (`docs/agent-setup.md`). The app hides those buttons with an older one and doesn't ask to update, so `AppVersion.server` is still 3.

API 6 (Dec 25): a talk on a task's page (`saytodo`, `docs/task-screens.md`). With an older one the box answers at once, as it did; nobody is asked to update.

API 7 (Dec 25): tasks are cancelled and returned to work (`canceltodo`, `restoretodo`, `docs/task-store.md`). With an older one the app has no Cancel; an older app shows a cancelled task as done, and what's written to it is refused with why. Nobody is asked to update.

API 9 (Dec 27): `GET /api/speech`, the token with which a device loads the speech model, the Mac app too since Dec 28 (`docs/dictation.md`, On the device). With an older one the loading says to update the computer; a model that is there already needs no server.

API 8 (Dec 26): topics (`docs/topics.md`). They come in the list as `topics` and `older_topics`, beside `chats`, so an older app doesn't see them, as projects or otherwise; a notification from one still opens it there. With an older server the app has no switch and no "Discuss separately". Nobody is asked to update.

API 10 (Dec 27): projects around repositories (`GET /api/projects/:name/repos`, `repos` when a project is made; `docs/workshop.md`). With an older one the app shows nothing of it. Nobody is asked to update.

API 11 (Dec 29): a project's files (`GET /api/projects/:name/files`, `changes`, `file`, `find`, `raw`; `docs/files.md`). With an older one the app has no "Files". Nobody is asked to update.

API 12 (Dec 29): new projects are named on the computer (`backend/naming.go`). With an older one the app's email screen says that the start of a first message still goes to Lunokod's server. Nobody is asked to update.

API 13 (Dec 29): what a task changed (`GET /api/chats/:id/taskchanges`, `taskfile`; `docs/files.md`). With an older one there's no card. Nobody is asked to update.

API 14 (Dec 30). Token usage in Agents and the history of tasks. Hidden on older servers. The forecast of the limits came later the same day without a number of its own: with a server before it `state` is absent, and the app shows only when each limit resets.

API 15 (Dec 31): sites (`GET`, `POST /api/site`, `tun` messages; `docs/site.md`). With an older server a link to localhost says that the computer has to be updated; a link to a page opens as a file, as before.

`worked_out` (Dec 31, hgm-3z9ay6; no number, as all from then on): the server says itself whose words an item is, which card it's in, how a task stands, what an answer asks (`docs/protocol.md`). Our app relies on it without asking and doesn't say "Update the computer": the only server is the user's, updated before the app. With an older one everything is a bubble of the user's own and nothing is waiting; one for Android asks.

API 16 (Dec 31): what a finished task changed can be undone, and brought back (`GET /api/chats/:id/undo`, `POST /api/chats/:id/undotodo`; `docs/task-store.md`, Undoing). With an older one the app has no such button; an older app shows such a task as done. Nobody is asked to update.
