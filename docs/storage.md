# How chats, tasks and keys are kept on disk (hgm-fnzuu7, Dec 25)

The user agreed to this from an audit, with one condition above all: not a single chat of theirs may be lost. State folder: `~/Library/Application
Support/hegemon` (Linux: `~/.local/state/hegemon`).

## A chat: the whole and its tail (`backend/saving.go`)

- `chats/<id>.json` (tasks' conversations: `rooms/`): the whole chat, as every version has read it. `<id>.tail`: a line for each save since, with what changed (items put,
  items deleted, the meta) and a checksum. A line is taken whole or not at all, so a crash or a lost power costs at most the last save.
- Who changes a chat says nothing: `handOver` compares it with a copy of its items as last saved. **A new field of `Item` goes into `savedItem.same`**; `TestSavedItemSame` fails without it.
- Under the chat's lock: only the comparison and the changes' JSON. The disk has a lock of its own (`chatFile.io`), and `c.mu` is never taken in it. `writeLocked` waits for the disk, `scheduleSave` doesn't hold the chat meanwhile.
- The tail goes into the `.json` when it's longer than half of it (1 MB at least), at an orderly stop, before the daily copy, and at a start after a crash. The first save after a start is whole too.
  At a stop, a chat with nothing new isn't written: its file keeps its date, and the daily copy its link.
- The two are tied by a number: `gen` in the `.json`, the same in the tail's first line; `was` is the number before. A tail of `was` is in the `.json` already. A tail of any other number is stray (an older server wrote meanwhile):
  the messages the chat lacks are taken from it, in their places by time, and the tail is kept in `damaged/`.
- **A script that reads a real `.json` may lack the last minutes.** `hegemon chats` reads both and writes nothing.

Measured on this project's chat (11,425 items, 20 MB; `TOWER_BIG=<a copy of the .json> go test -v -run TestSavingMeasure .`):

| One save | Before | Now |
|---|---|---|
| The chat's lock held | 35 ms (43 at most) | 0.8 ms (1.0) |
| Written to the disk | 21 MB | what changed: 4.5 KB for a command with 4 KB of output |
| Without the lock | | 4 ms, nearly all of it the disk's own sync |
| Whole (rarely) | 35 ms with the lock | 4 ms with the lock, 65 ms without |

## Going back to an older server

It knows only the `.json`. After an orderly stop (an update, `restart-serve.sh`, launchctl) everything is there, so nothing needs doing. After a crash of ours the last changes are in the tail: start ours once more and stop it, or go back
anyway, and they're put in when ours runs again. While `hegemon.old` lies beside the program (a released version's first two minutes, `docs/release.md`) every save is whole, since the old one may be put back without asking.

Before the first tail was ever written all was copied to `backups/<day>-before-tails` (kept 30 days). Without that copy (a full disk) the server goes on writing whole, and tries again at the next start. The file `tails` in the state folder says it's done.

## When the disk doesn't take it

Every failed save is in the log (`NOT SAVED`). It's tried again after 5 s, later every minute; from the second time on the chat says so in a red line, the phones get one notification an hour at most, and the chat says when it's saved again.
The server doesn't restart onto a new version while a chat isn't saved. A chat that can't be written to the deleted ones isn't deleted.

## Damaged files (`backend/keeping.go`)

- Everything that matters is written aside, synced (`F_FULLFSYNC` on a Mac), then renamed: `writeAside`. Use it for a new file too, never `os.WriteFile`.
- A file that makes no sense is kept in `damaged/`, and the newest good one from the daily copies takes its place (`mend`): keys, devices, a task, a chat (which then says from which day it is). Only the server does that (`ownsState`).
- **The keys**: new ones only where there's no `identity.json`. Damaged and with no copy, or unreadable: the server doesn't start, says why in the log and in a macOS notification, and leaves the file. Before, it quietly made new ones, and every device was untied.
- `devices.json` that can't be read is never written over.

## The daily copy (`backend/backup.go`)

`backups/<day>/` in the state folder, made by the server some minutes after midnight or after its start: keys, devices, account, settings, tasks with their conversations and links, chats, deleted ones too. The last 7 days, 1 GB in all; the newest
always stays; none is made when the disk has under 1 GB left. Each file is gzipped by itself; one that didn't change is a hard link to the day before's. On Dec 25: 47 MB for the first, 3 s. Folders 0700, files 0600.

- **Not in it**: secrets (deleted ones must be gone), pictures and files sent (some 450 MB), dictations. A disk that dies takes the copies with it: another disk or a cloud is the user's to decide, and they don't want the chats on our server.
- Agents' sandboxes don't see the copies: the keys are in them (`keyFiles`, `docs/devices.md`, What agents can't get). A new place for copies goes there too.
- A device that's removed is taken out of the copies too, or restoring would let it in again.

**To restore**, in Terminal, not in a chat (it stops the server and starts it again):

```sh
hegemon backup                                  # the copies there are
hegemon backup now                              # one more, at once
hegemon backup restore 2026-12-24 all           # or: keys, devices, tasks, chats, or a chat's ID (its beginning will do)
```

What was there goes to `before-restore-<time>/`, nothing is deleted. Chats and tasks begun after the copy stay, ones deleted since come back. A damaged copy changes nothing. By hand: stop the server, `gunzip -c backups/<day>/chats/<id>.json.gz` over the file, and take its `.tail` away.

## Trying it

- In all the tests every save is checked: whether a change went unseen (`keptIsChat`), and whether the disk gives the same chat (`diskIsKept`).
- `TestTailCutAnywhere` (cut at each byte), `TestKilledWhileWriting` (SIGKILL 25 times in the middle of writing), `TestSaveHalfWritten` (the disk takes half a line), `TestTailAndOlderServer`, `TestIdentityNeverAnew`, `TestBackup`.
- On a copy of the real data (Dec 25, 195 files, 50,313 items): the first start, `kill -9`, 0.1.0 and the build before, a crash and then the older one, restoring all: nothing lost or changed. **A server on such a copy needs `env -i`, a `HOME` and `projects_dir` of its own,
  a relay that isn't there and stand-ins for all the agents first in PATH**: else it goes on with the real tasks in the real projects.

## Shared lists, and the log (hgm-3rzpf8, Dec 25)

- The chat changes its tasks' runs and events in place, under `c.mu`; the store is read under its own lock, and `storedTasks` gives copies read under none. So the store keeps lists of its own (`Todo.own`), and gives a new chat its own
  too. `TestStoreSharesNothing`, with `-race`.
- `hegemon.log` past 10 MB is put aside as `hegemon.log.1`, over the one before (`backend/logsize.go`, looked at every minute): 20 MB at most, some 50 days. launchd and systemd open the file themselves, so our stdout and stderr are turned
  to the new one. Only when they do go to that file: a scratch server's output isn't touched. Looking for something older than today, `grep` in both.

## How much it takes, and the plan (hgm-cphcum, Dec 25; the plan waits for the user's yes)

`TestMeasure` (`backend/measure_test.go`) on a copy of the real state (65 chats, 138 rooms, 51,000 items, 135 MB), and on ten times that (`tools/grow-state.py`: each chat ten times as long, ten times the rooms and done tasks):

| | Now | x10 |
|---|---|---|
| Live memory with every room opened once (they're never let go) | 190 MB | 1.9 GB |
| The test's process at its peak | 427 MB | 3.8 GB |
| Reading the chats at the start | 0.5 s | 4.5 s |
| Opening the longest chat | 7 ms | 8 ms |
| "Show earlier" in it (5 MB sent, the chat's lock held) | 0.1 s | 1.1 s |
| Daily copy, first / nothing changed | 1-3 s / 0.1-0.3 s, 49 MB | 10 s / 0.9 s, 487 MB (of 1 GB for all days) |
| `hegemon trial` (a minute at most) | 1.2 s, 294 MB | 8 s, 2.8 GB |

The real server then: 433 MB footprint after 2 h (557 MB RSS): Go lets the heap grow to twice what's live. Of the 190 MB: commands' output 86, their input 31, the items themselves 33, the copies as last saved 21,
tasks 7, texts 7, previews 4. Besides: the events kept for devices that come back (`c.ring`), 51 MB for 500 changes of a project's tasks. The audit was right on all of these.

Compared (a trial in Python): only the end of each chat in memory (from the last cut, 300 items at least) is 21 MB of JSON; the other 112 MB, gzipped by 1 MB, is 34 MB on disk, 2 ms to read one. SQLite with a text index: 191 MB, search in 0.2 ms.

The plan:
- `chats/<id>.json` and `.tail` stay as they are, for the chat's end. What's older goes into pages, `<id>/<n>.gz`: about 1 MB of items each, written once, read back and compared before the items leave the `.json`, never changed after. The daily copy only links them.
- In memory: the end of each chat, capped by size (some chats have no cut at all). "Show earlier" reads a page. What needs the whole conversation (`keepConversation`, `sessionItems`, `c.item` of an old ID, pictures and files of an old item) reads the pages.
  An old task card (`showTasks` changes them in place) gets the task's state when it's read.
- A room nobody looks at and nothing runs in leaves the memory. `taskStore.written` becomes a hash; a `todos` event in the ring no longer holds the whole lists.
- Before it: a full copy, kept 30 days as `-before-tails` was. Back: a command that writes the whole `.json` again; an older server without it shows only the end, and loses nothing.
- SQLite turned down for this: the memory needs the same work with it, the file is larger, the daily copy would take all of it each day, an older server can't read it, and it's a dependency. Its search is no reason: the texts are 6% of the data and are looked through quickly as they are.
