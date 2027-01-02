# Projects from any folder (hgm-xq3u3c, Dec 25)

**There's one working folder, `~/Dev`, and what's in it are the projects** (the user, Dec 25, the same day: "we have one working folder, and all the rest is super simple"). Any other folder can be connected only in a terminal, `lunokod add`: it stays where it lies.
The app had three ways to do it for some hours (a step of the first launch, "Connect an existing folder" in New and on an empty list, another folder for new projects in "This Mac"); all were taken out by hgm-vjbxzc, on purpose: don't bring them back.
The server's part is left whole, with `GET /places`, `GET /folders`, `POST /places` that no app calls now, and connected projects work in the app as any.
Connecting by a link from GitHub: turned down.

## How it's kept (`backend/places.go`)

- `places.json` in the state folder: a project's name → its folder's real path, the name of its copies, the folder's number on the disk (inode). Everything else (chats, tasks, `folders.json`, descriptions) goes by the project's name, as before. In the daily copy.
- **A folder's path is `dirOf(name)`, never `conf().ProjectsDir` + name**; all the projects are `allProjects()`. `allProjects` may be called with a chat's lock held, `listProjects` and `connect` may not.
- **An older server** doesn't know the file: the project's chat is in its list, and a message there says "the project folder … is gone". Nothing is lost; ours has it all again. Only if `~/Dev` has a folder of the same name would the older one work in that.
- The name is the folder's, spaces and Cyrillic included (`goodName`); for folders we make, still `nameRe`. Taken: with the folder above before it (`client-api`), then `-2`. A folder made in `~/Dev` later under a connected one's name gets another
  itself (`nameDoubles`), the chat stays with the first.
- Rename: only the name in Lunokod, the folder stays. **Remove: forgotten** (`forgetPlace`): the chat goes to the deleted ones, the folder isn't touched; our copies go to the Trash, what's unfinished in them committed to its branch first, and git forgets
  them. A project of `~/Dev` still goes to the Trash. The app hears `connected` in `GET /projects/:name/folder`.
- Copies for tasks: `<name>-<6 hex of the path>-1`, so two folders named `api` don't share them and there's no space in the path.
- Moved or deleted by the user: the project stays in the list with `folder: "gone"`. `lunokod add` in the new place knows it by the inode and the folder's name; if it was renamed too, `lunokod add <where> --as <project>` (`POST /projects/:name/place`).
  Claude's transcripts, secrets, copies follow, and the agent is told once.
- Not accepted: `~`, `/`, the projects' folder and what's above it, Lunokod's own folders, Documents or a disk as a whole. A folder inside a project, or around one: accepted, `lunokod add` warns that two chats may work on the same files.

## Folders macOS guards

The first look into one hangs until somebody answers at the computer. So `look(dir, wait)`: in a guarded one the looking is done apart, one at a time, and nobody waits longer than `wait`; the list takes what was seen last (`folder: "asking"`, `"closed"`).
`POST /places` and `GET /folders?open=1` answer `{"asking": true}`: ask again every second or two. Without `open=1` a guarded folder is never opened. Whoever adds a call that reads a project's folder: through `look` first.

## The ways in the server

1. **Found** (called by nothing now) (`GET /places`, `places_found.go`), from the agents' records, nothing searched for: Claude `~/.claude.json`, Codex `config.toml` and its newest 300 sessions, OpenCode's database through the system's `sqlite3` (without it, nothing).
   Folded to the git repository's folder; without temporary, hidden and gone ones, and what's a project already. **Antigravity: nothing.** Its terms allow only its own interfaces, and they don't tell.
2. **Folders gone through from afar** (called by nothing now) (`GET /folders?path=`): names of folders only; hidden ones, `~/Library` and links into guarded folders left out.
3. **`lunokod add [<folder>] [--name <name>]`** (`places_add.go`). In Terminal macOS's question comes for lunokod, the command says so and waits 3 minutes. A task's session may not.

## The app

- **Just connected ones stand among the recent** for 14 days (`connected` in `GET /projects`); without a chat they'd be in the folded "All projects". Not those connected by `lunokod folder`.
- "Remove", "Remove from the list" for connected ones, "Delete", "Move to Trash" for the rest. Rename takes any words.
- Gone: said in the row and in the panels, with the command that says where it is now, `lunokod add <the new place> --as "<project>"` (`Views/FolderTrouble.swift`). Closed by macOS: with where to allow it.

**The folder for new projects** is `~/Dev`; the server's code can have another: `lunokod folder` in a terminal, the old folder's projects are connected first (`docs/control.md`).

## Tried

In the virtual Mac, before the app's part was taken out: macOS's question comes in lunokod's name for a folder on the Desktop, and the server goes on after Allow; Don't Allow for one in Downloads.
UI test `ConnectedProject` with `tools/stage-places.sh` (`docs/testing.md`); `places_test.go`; a scratch server with a `HOME` of made-up folders; live probe `place` (`docs/parity.md`).

A project's permanent ID (`project_ids.json`, beside `places.json`) goes along with a rename and a move: `docs/hosts.md`.
