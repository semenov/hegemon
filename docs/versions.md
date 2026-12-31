# The app's and the server's versions (hgm-bhsbu9, Dec 25)

How it is. Where it falls short once there are several apps, and the rules proposed: `docs/protocol-review.md`, Versions.

Friends' apps and servers are updated at different times. Each side says its version, and what one lacks is said as "Update the computer" or
"Update the app", with how. Before: "it shows up once it restarts", true only for the user's own Mac.

## The numbers

- **The app's version**: `MARKETING_VERSION` in `ios/project.yml`, the one place. The app, its extension (App Store Connect wants them equal), the settings and the
  hello take it from there. xcodegen writes 1.0 into `Info.plist` unless `project.yml` names `CFBundleShortVersionString` itself. For each upload to TestFlight raise `CURRENT_PROJECT_VERSION`.
- **The server's version**: stamped in by `tools/release.sh`; built from the sources it has none ("From the sources" in the settings). The two needn't be equal.
- **What decides is two whole numbers, not the versions**:

| | Said by | Compared with |
|---|---|---|
| what the server can do | `apiVersion` (`relay.go`), in the welcome and `GET /api/version` | `AppVersion.server` (`Versions.swift`): less → "Update the computer" |
| what the app can show | `AppVersion.api`, in the hello as `api` (with `app`, its version) | `appWanted` (`relay.go`), in `GET /api/version` as `app_api`: less → "Update the app" |

**When something new needs both sides**: raise `apiVersion` and `AppVersion.server` if the app is worse without it; raise `AppVersion.api` and `appWanted` if an old app misses something.
Not for every new field: a nudge that's always there isn't read. Raise `AppVersion.server` in an app for others only after a server with that number is *released*, or `hegemon update` has nothing to give them.

- `oldestApp` (`relay.go`, 0): apps below it aren't let in at all, and are told `errOldApp`; the app knows that by its first words ("This app is too old") and shows its own text (`Trouble.oldApp`). Those from before say nothing, which is 0.

## Where it's seen

Settings: the app's version under App; the computer's under the computer, and there the note with the command (`UpdateComputerNote`). A mint dot on the gear when either is to be updated.
In place of what an old server doesn't have: the settings, an agent's card, devices, email, history. Any call it doesn't know ("no such call") becomes `StoreError.oldComputer`, in one place (`AppStore.call`).
The list of devices names those whose app is old. The command depends on the server (`Update.computerHow`): released, `~/.local/bin/hegemon update`; from the sources, `git pull && make install`; `ready` (a new version is there and
the server goes over to it within ten minutes): nothing to do; `newer`, `newer_why`: it couldn't install itself, and why.

## A request sent twice

When the connection breaks before the answer, the app sends the request again over a new one, with the same `key`. Servers up to 0.1.0 said API 2, "I remember keys", and never looked at them: the thing was done twice.
Since API 3 `backend/repeat.go` does it once and gives the first one's answer to both, for 10 minutes, in memory.

- A server started anew remembers nothing: the welcome has `run`, new with each start, and the app repeats only to the same one. No `run` (0.1.0): not repeated, the error is shown.
- Always repeated, to any server (`RelayConnection.harmless`): what only asks, `/read`, the address for pushes, and what carries a `client_id`, which the server looks for among the saved chats and tasks.
- Apps from before repeat by `api >= 2`, so with a new server they're safe too, but for a restart in that very second.

## Trying it

`Versions` (UI test) beside `tools/versions.sh <dir> <port> <sim>`: `<dir>` has `relayd` and any version's `hegemon`; it loses the answer to one change on the way and breaks the connection. The released 0.1.0:
`curl -fsSL https://hegemon.semenov.ai/dl/0.1.0/hegemon-darwin-arm64.gz | gunzip`, with `TOWER_OLD=1`. An app from before: `git archive <commit>` into a folder, build there. In `serve.log` the change is once, then "came again: the same answer".
A release build has to compile: `xcodebuild -configuration Release` now and then; `Log.probe` does nothing in it.

API 5 (Dec 25; 4 is folders, `docs/places.md`): the computer installs agents and signs in to them (`docs/agent-setup.md`). The app hides those buttons with an older one and doesn't ask to update, so `AppVersion.server` is still 3.

API 6 (Dec 25): a talk on a task's page (`saytodo`, `docs/projects-list.md`). With an older one the box answers at once, as it did; nobody is asked to update.

API 7 (Dec 25): tasks are cancelled and returned to work (`canceltodo`, `restoretodo`, `docs/projects-list.md`). With an older one the app has no Cancel; an older app shows a cancelled task as done, and what's written to it is refused with why. Nobody is asked to update.

API 9 (Dec 27): `GET /api/speech`, the token with which a device loads the speech model, the Mac app too since Dec 28 (`docs/dictation.md`, On the device). With an older one the loading says to update the computer; a model that is there already needs no server.

API 8 (Dec 26): topics (`docs/topics.md`). They come in the list as `topics` and `older_topics`, beside `chats`, so an older app doesn't see them, as projects or otherwise; a notification from one still opens it there. With an older server the app has no switch and no "Discuss separately". Nobody is asked to update.

API 10 (Dec 27): projects around repositories (`GET /api/projects/:name/repos`, `repos` when a project is made; `docs/workshop.md`). With an older one the app shows nothing of it. Nobody is asked to update.

API 11 (Dec 29): a project's files (`GET /api/projects/:name/files`, `changes`, `file`, `find`, `raw`; `docs/files.md`). With an older one the app has no "Files". Nobody is asked to update.

API 12 (Dec 29): new projects are named on the computer (`backend/naming.go`). With an older one the app's email screen says that the start of a first message still goes to Hegemon's server. Nobody is asked to update.

API 13 (Dec 29): what a task changed (`GET /api/chats/:id/taskchanges`, `taskfile`; `docs/files.md`). With an older one there's no card. Nobody is asked to update.

API 14 (Dec 30). Token usage in Agents and the history of tasks. Hidden on older servers. The forecast of the limits came later the same day without a number of its own: with a server before it `state` is absent, and the app shows only when each limit resets.

API 15 (Dec 31): sites (`GET`, `POST /api/site`, `tun` messages; `docs/site.md`). With an older server a link to localhost says that the computer has to be updated; a link to a page opens as a file, as before.

API 16 (Dec 31): what a finished task changed can be undone, and brought back (`GET /api/chats/:id/undo`, `POST /api/chats/:id/undotodo`; `docs/projects-list.md`, Undoing). With an older one the app has no such button; an older app shows such a task as done. Nobody is asked to update.
