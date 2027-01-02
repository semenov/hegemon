# Hegemon became Lunokod inside (Jan 1, 2027, hgm-xpmynw)

People have seen "Lunokod" since Dec 31; on Jan 1 the user asked to rename the inside too, with a new app id. This is what moved, how, and
what has the old name on purpose. `tools/old-name.py` finds the old name everywhere and fails where it isn't on its list of exceptions.

## The names

| | before | now |
|---|---|---|
| The command, its file | `hegemon`, `~/.local/bin/hegemon` | `lunokod`; `hegemon` is a link to it and stays |
| State, the rest, the config | `~/Library/Application Support/hegemon`, `~/.hegemon`, `~/.config/hegemon` | the same with `lunokod`; links at the old paths |
| The log | `~/Library/Logs/hegemon.log` | `lunokod.log`, a link at the old path |
| The service | `ai.semenov.hegemon`, `hegemon.service` | `app.lunokod.server`, `lunokod.service` |
| The apps' id | `ai.semenov.hegemon` | `app.lunokod` (`.notify`, `.widget`, `.share`), `group.app.lunokod` |
| The server's signing id | `ai.semenov.hegemon.server` | `app.lunokod.server` |
| The Mac app | `/Applications/Hegemon.app`, `Application Support/ai.semenov.hegemon` | `Lunokod.app`, `app.lunokod` |
| The window for Linux | its command `lunokod` | `lunokod-window`, as `lunokod` is the server's |
| Links | `hegemon://` | `lunokod://`; `hegemon://` is still read |
| Variables | `HEGEMON_*`, `TOWER_*` | `LUNOKOD_*`; the old ones are taken too, and sessions get `HEGEMON_*` beside them |
| GitHub | `semenov/hegemon` | `semenov/lunokod`; GitHub leads on from the old address: never make a new repository under it |

## How a server goes over (`backend/oldname.go`)

- **The service.** A new program started under the old label puts itself in place under the new name, with a link at the old one, writes the
  new service and starts it (`takeName`). The new one ends the old (`dropOldService`). If nobody comes in a minute, the old one goes on.
- **The folders** move after the server has its lock: each in one step, a swap with a link made beforehand, so there's no moment and no
  crash with neither (`moveWhole`). The state goes last. Then the process begins anew, for the paths it holds.
- **What names them from outside** is gone over at each start (`settleFolders`): Claude's folders in `~/.claude/projects`, git's worktrees.
- Until a folder has moved everybody uses the old one (`placeNow`, `OldName.swift`, the tools' `ours=`): never make the new one beforehand.
- The links at the old paths stay: chats, transcripts, git and the user's scripts name files by them.
- A scratch server moves nothing. To try the whole: another `HOME`, `LUNOKOD_SERVICE` and `LUNOKOD_OLD_SERVICE`.

- Tried in a clean Mac: `tools/vm.sh test renamed cut` (an update from a release; by `make install`, with the server killed all the while).

## The projects' folders

`~/Dev/hegemon` is `~/Dev/lunokod` and `~/Dev/hegemon-site` is `~/Dev/lunokod-site`, renamed as any project is, with the chat, the tasks, the
copies and Claude's conversations. From inside a project: `lunokod projects rename <project> <new name>` waits until nobody works there.
Nothing is left at a project's old path, no link either: what names it from outside is put right by hand. For the site that was homebase's entry
(`homebase -a lunokod-site forget`, then `homebase` in its `site/`). On the server it's still `hegemon-site`: its volume with the films goes by that.

## With the next release

The manual and the site's pages that say `lunokod` are ready in `~/Dev/lunokod-site`, and not out: 0.1.2, which people install, calls itself
`hegemon`. When a newer one is out: a task there, "put the command lunokod on the site" (its `NOTES.md`; the front page with the user's yes).
base still runs the old program by its own role, `roles/hegemon` in `~/Dev/infra`: before its next version there look
how the two get on, as the role writes the service and the folders itself (not tried).

## The apps

- **iPhone.** Another id is another app: tied anew, asked anew about notifications. The old one goes on beside it. The relay finds out which
  of the two an address belongs to by Apple's answer (`wrongTopic` in `relay/push.go`).
- **Mac.** At its first start it takes over the old one's folder and settings (`OldName.swift`) and stays the same device.
  macOS asks again for the microphone, notifications and folders, as for any new program.
- **Android.** Was nobody's yet under the old id. Firebase has an app of its own for the new one (`google-services.json`).

## What has the old name, and why

- **Names both sides sign or derive keys with**: `hegemon-push-v1`, `-code-`, `-direct-`, `-web-`, `-model-`, `-computer-`, `tower-relay-v1`,
  `tower-blob-v1`. Another word there cuts off every paired device and every file on the relay.
- **`hegemon.semenov.ai`**: the relay's address in older apps and links. Never remove it. The letters come from `login@hegemon.semenov.ai`.
- **`hgm-`** in the numbers of tasks made until Jan 2, 2027: they stand in chats, commits and the history, and are never changed. New ones are `t-…` (`docs/tasks-plan.md`).
  The links' scheme within the app (`hgm:`, `hgm-project:`) is seen by nobody.
- **A release's list begins with `hegemon`**, and each file lies there under both names: versions up to 0.1.2 know no other.
- Firebase's project `hegemon-82852` (Google renames none), the volume `ship-tower-data`, the keychain's profile `hegemon` for notarization,
  the Android key's alias, OpenCode's key for our instructions (chats that are going have it).
- History: `docs/history.md`, `docs/releases/`, commits, old logs, saved texts (`Language.before` shows them with the new name).
