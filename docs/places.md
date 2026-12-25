# Projects from any folder (hgm-xq3u3c, Dec 25)

The user: "a person may have it somewhere else, not in a flat structure, those 2 projects they work on"; "not right from GitHub"; "let's have all 3 ways". So: what's in the projects' folder (`~/Dev`) is a project by itself, as ever; any other
folder can be **connected**, and stays where it is. Connecting by a link from GitHub: turned down.

## How it's kept (`backend/places.go`)

- `places.json` in the state folder: a project's name → its folder's real path, the name of its copies, the folder's number on the disk (inode). Everything else (chats, tasks, `folders.json`, descriptions) goes by the project's name, as before. In the daily copy.
- **A folder's path is `dirOf(name)`, never `conf().ProjectsDir` + name**; all the projects are `allProjects()`. `allProjects` may be called with a chat's lock held, `listProjects` and `connect` may not.
- **An older server** doesn't know the file: the project's chat is in its list, and a message there says "the project folder … is gone". Nothing is lost; ours has it all again. Only if `~/Dev` has a folder of the same name would the older one work in that.
- The name is the folder's, spaces and Cyrillic included (`goodName`); for folders we make, still `nameRe`. Taken: with the folder above before it (`client-api`), then `-2`. A folder made in `~/Dev` later under a connected one's name gets another
  itself (`nameDoubles`), the chat stays with the first.
- Rename: only the name in Hegemon, the folder stays. **Remove: forgotten** (`forgetPlace`): the chat goes to the deleted ones, the folder isn't touched; our copies go to the Trash, what's unfinished in them committed to its branch first, and git forgets
  them. A project of `~/Dev` still goes to the Trash. The app hears `connected` in `GET /projects/:name/folder`.
- Copies for tasks: `<name>-<6 hex of the path>-1`, so two folders named `api` don't share them and there's no space in the path.
- Moved or deleted by the user: the project stays in the list with `folder: "gone"`. `hegemon add` in the new place knows it by the inode and the folder's name; if it was renamed too, `hegemon add <where> --as <project>` (`POST /projects/:name/place`).
  Claude's transcripts, secrets, copies follow, and the agent is told once.
- Not accepted: `~`, `/`, the projects' folder and what's above it, Hegemon's own folders, Documents or a disk as a whole. A folder inside a project, or around one: accepted, `hegemon add` warns that two chats may work on the same files.

## Folders macOS guards

The first look into one hangs until somebody answers at the computer. So `look(dir, wait)`: in a guarded one the looking is done apart, one at a time, and nobody waits longer than `wait`; the list takes what was seen last (`folder: "asking"`, `"closed"`).
`POST /places` and `GET /folders?open=1` answer `{"asking": true}`: ask again every second or two. Without `open=1` a guarded folder is never opened. Whoever adds a call that reads a project's folder: through `look` first.

## The three ways

1. **Found** (`GET /places`, `places_found.go`), from the agents' records, nothing searched for: Claude `~/.claude.json`, Codex `config.toml` and its newest 300 sessions, OpenCode's database through the system's `sqlite3` (without it, nothing).
   Folded to the git repository's folder; without temporary, hidden and gone ones, and what's a project already. **Antigravity: nothing.** Its terms allow only its own interfaces, and they don't tell.
2. **Folders from the phone** (`GET /folders?path=`): names of folders only; hidden ones, `~/Library` and links into guarded folders left out.
3. **`hegemon add [<folder>] [--name <name>]`** (`places_add.go`). In Terminal macOS's question comes for hegemon, the command says so and waits 3 minutes. A task's session may not.

## The app (`Views/ConnectFolder.swift`)

The user saw the drafts (`tools/places-drafts`, `draft.sh`) and took what was advised: the first variant of `first.png` and `button.png`, all of `folders.png`, new projects always in `~/Dev`.

- **First launch** (`FoldersPage`, `docs/first-launch.md`): after the agents, those of the last 30 days ticked. Only if something was found and the computer has no chats, so a second device of the same person isn't asked. The guarded ones go last; "Later" at any moment.
- **"Connect an existing folder"** on the new project's screen: New still opens that screen at once (a menu there was turned down before). Not shown by a server below API 4. Then the project's chat, or its draft.
- **Folders** (`ConnectFolder`): a tap opens, the one button connects the open one; found ones above. "Elsewhere on the disk" is `/`, for servers with projects in `/srv`. Under the button: it's inside a project, or holds some (`inside`, `holds`).
- **The Mac whose own server it is** (`ThisMac.id`): the system's window instead (`fileImporter`), its path goes to the same call. The window lets the *app* in, not the server: macOS may still ask for hegemon.
- `FolderWork`: one thing at a time; a guarded folder first shows "Go to the computer", then waits, asking every 1.5 s until cancelled.
- **Just connected ones stand among the recent** for 14 days (`connected` in `GET /projects`); without a chat they'd be in the folded "All projects", and the first launch would end in an empty list (seen in the test). Not those connected by `hegemon folder`.
- "Remove", "Remove from the list" for connected ones, "Delete", "Move to Trash" for the rest. Rename takes any words. Gone: said in the row and in the panels, with "Show where it is" (`FolderTrouble`).

**Which folder is for new projects**: not asked at the first launch, `~/Dev`. Another one: `hegemon folder`, the old folder's projects are connected first (`docs/control.md`).

## Tried

In the virtual Mac (`docs/vm.md`), with real clicks: the whole first launch with folders of Claude's, one on the Desktop: macOS's question comes in hegemon's name, the app waits and goes on after Allow; the system's window from the home folder; one from Downloads, Don't Allow.
To see it: `tools/vm.sh test --keep app`, then in the machine a `~/.claude.json` with `projects`, the state folder removed, and Install once more. The window's button stays "Open": Catalyst takes no other word.
UI test `ConnectFolder` with `tools/stage-places.sh` (`docs/testing.md`); `places_test.go`; a scratch server with a `HOME` of made-up folders; live probe `place` (`docs/parity.md`).
