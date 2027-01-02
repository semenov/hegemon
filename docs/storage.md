# How chats, tasks and keys are kept on disk (hgm-fnzuu7, Dec 25)

The user agreed to this from an audit, with one condition above all: not a single chat of theirs may be lost. State folder: `~/Library/Application
Support/lunokod` (Linux: `~/.local/state/lunokod`).

## A chat: the whole and its tail (`backend/saving.go`)

Since the pages (below) "the whole" is the chat's end; its old part is in pages.

- `chats/<id>.json` (tasks' conversations: `rooms/`, topics: `topics/`): the whole chat, as every version has read it. `<id>.tail`: a line for each save since, with what changed (items put,
  items deleted, the meta) and a checksum. A line is taken whole or not at all, so a crash or a lost power costs at most the last save. A message not answered by then says so (`unanswered`; `docs/restart.md`).
- Who changes a chat says nothing: `handOver` compares it with a copy of its items as last saved. **A new field of `Item` goes into `savedItem.same`**; `TestSavedItemSame` fails without it.
- Under the chat's lock: only the comparison and the changes' JSON. The disk has a lock of its own (`chatFile.io`), and `c.mu` is never taken in it. `writeLocked` waits for the disk, `scheduleSave` doesn't hold the chat meanwhile.
- The tail goes into the `.json` when it's longer than half of it (1 MB at least), at an orderly stop, before the daily copy, and at a start after a crash. The first save after a start is whole too.
  At a stop, a chat with nothing new isn't written: its file keeps its date, and the daily copy its link.
- The two are tied by a number: `gen` in the `.json`, the same in the tail's first line; `was` is the number before. A tail of `was` is in the `.json` already. A tail of any other number is stray (an older server wrote meanwhile):
  the messages the chat lacks are taken from it, in their places by time, and the tail is kept in `damaged/`.
- **A script that reads a real `.json` may lack the last minutes.** `lunokod chats` reads both and writes nothing.

Measured on this project's chat (11,425 items, 20 MB; `LUNOKOD_BIG=<a copy of the .json> go test -v -run TestSavingMeasure .`):

| One save | Before | Now |
|---|---|---|
| The chat's lock held | 35 ms (43 at most) | 0.8 ms (1.0) |
| Written to the disk | 21 MB | what changed: 4.5 KB for a command with 4 KB of output |
| Without the lock | | 4 ms, nearly all of it the disk's own sync |
| Whole (rarely) | 35 ms with the lock | 4 ms with the lock, 65 ms without |

## One server at a time (`backend/only_server.go`, hgm-2ac9nt, Dec 27)

Two servers on one state folder would write the same chats over each other, each from its own memory. So before it writes anything `serve` takes a flock on `serve.lock` there and keeps it to its end; the system lets go of it, after `kill -9` too. The file says who has it.

- **Taken**: one started by hand waits 10 s (the server before may still be saving), says who is at work and exits with 1, with nothing touched. **The service's own** waits 10 min before it exits: launchd and systemd would start it again at once, over and over,
  and a new version that only waits isn't taken back as a bad one (`watchNew`). When the other one ends, it takes over within a second.
- What the server starts doesn't have the lock (Go opens files close-on-exec), so a Claude or a long command that outlives it holds up nobody.
- **A server from before the lock** has only its socket: if somebody answers there, the folder is taken too.
- `lunokod backup restore`, `lunokod chats whole`, `lunokod uninstall --delete-chats`, and `lunokod backup now` when no server answers, take the same lock while they work (`lockState`), so a server that starts meanwhile waits for them. A new command that changes the files in the server's place does so too.
  Turned away, `restore` and `whole` start the service they stopped again.
- A disk that knows no locks (some network ones): a line in the log, and it works without.
- `lunokod trial` works on a copy and needs none; `readChats` alone writes nothing.

`TestOnlyServer`. Tried with a trial service (`docs/release.md`, Trying it): a second one by hand, the service beside one by hand, `kill -9` of that, `chats whole`, `restart`.

## Going back to an older server

It knows only the `.json`. After an orderly stop (an update, `restart-serve.sh`, launchctl) everything is there, so nothing needs doing. After a crash of ours the last changes are in the tail: start ours once more and stop it, or go back
anyway, and they're put in when ours runs again. While `lunokod.old` lies beside the program (a released version's first two minutes, `docs/release.md`) every save is whole, since the old one may be put back without asking.

Before the first tail was ever written all was copied to `backups/<day>-before-tails` (kept 30 days). Without that copy (a full disk) the server goes on writing whole, and tries again at the next start. The file `tails` in the state folder says it's done.

## When the disk doesn't take it

Every failed save is in the log (`NOT SAVED`). It's tried again after 5 s, later every minute; from the second time on the chat says so in a red line, the phones get one notification an hour at most, and the chat says when it's saved again.
While a chat isn't saved the server puts off its restart onto a new version, for 5 minutes past the usual ten at most (`losing`, `docs/restart.md`): after that what the disk didn't take is lost. A chat that can't be written to the deleted ones isn't deleted.

**Tasks, links and the inbox the same** (`backend/late.go`, hgm-we57au, Dec 31; before, only the log had it, and after a restart a new task was gone, a finished one was done again). They're written with `keepFile`: what the disk didn't take, a deletion too,
is kept by its path as it is now and tried again after 5 s, later every minute, and with each new change of that file. From the second time on the project's chat says it in a red line (the inbox's in HQ), with the same notification, and when it's over; `losing`, `atWork` and
the last moment of `shutdown` (`lastTry`) know of it. Memory has the newest meanwhile (`taskStore.byID`), so the app shows it right.
- **A new task that isn't on the disk isn't added** (`notKept`): the app gets an error and keeps the text, an agent hears it from `lunokod task add`. Changes to a task that's there are taken, and wait for the disk.
- Locks: `late` for moments only, `lateFile` for one write; inside `taskStore`, `linkStore`, `inbox.mu` and `c.mu`. The retry holds none of those while it writes, and tells the chats with nothing held.
- **Only the tasks that changed are written** (hgm-dcqqzp, Dec 31). `saveTasks` compares each with the store's copy (`storeTask`, `reflect.DeepEqual`), so a change made anywhere, however deep, needs no mark; before, all were made into JSON at every step: 15 ms with 350 tasks, now 1.1,
  and 5 for the disk. A task keeps its `order` while that's still after the one before, so finishing the first doesn't write all the others.
- `taskStore` isn't held while the disk writes: a write is made ready under it (`newWrite`) and done after it (`taskWrite.do`). Each file has a turn (`fileTurn`): one overtaken by a later write of the same task waits for that and writes nothing. `c.mu` is held till the end, as whoever calls `saveTasks` relies on it,
  and `lunokod task step` and `done` answer only then. What the store holds is only to read; to change it, `storeTask` with a copy (`own`).
- A new file of ours that mustn't be lost: `keepFile`, under a lock of its own, rather than `writeAside` with a line in the log.
- `TestLateTasks`, `TestLateLinksInbox`.

## Damaged files (`backend/keeping.go`)

- Everything that matters is written aside, synced (`F_FULLFSYNC` on a Mac), then renamed: `writeAside`. Use it for a new file too, never `os.WriteFile`.
- A file that makes no sense is kept in `damaged/`, and the newest good one from the daily copies takes its place (`mend`): keys, devices, a task, a chat (which then says from which day it is). Only the server does that (`ownsState`).
- **The keys**: new ones only where there's no `identity.json`. Damaged and with no copy, or unreadable: the server doesn't start, says why in the log and in a macOS notification, and leaves the file. Before, it quietly made new ones, and every device was untied.
- `devices.json` that can't be read is never written over.
- `project_ids.json` and `members.json` (`docs/hosts.md`): damaged or gone, back from the daily copy. Unreadable, the first gives no IDs, the second lets no device in.

## The daily copy (`backend/backup.go`)

`backups/<day>/` in the state folder, made by the server some minutes after midnight or after its start: keys, devices, account, settings, tasks with their conversations and links, chats, deleted ones too. The last 7 days, 1 GB in all; the newest
always stays; none is made when the disk has under 1 GB left. Each file is gzipped by itself; one that didn't change is a hard link to the day before's. On Dec 25: 47 MB for the first, 3 s. Folders 0700, files 0600.

- **Not in it**: secrets (deleted ones must be gone), pictures and files sent (some 450 MB), dictations, `hearing/` (the speech model for dictation on the computer, 290 MB: it's loaded again from the relay). A disk that dies takes the copies with it: another disk or a cloud is the user's to decide, and they don't want the chats on our server.
- Agents' sandboxes don't see the copies: the keys are in them (`keyFiles`, `docs/devices.md`, What agents can't get). A new place for copies goes there too.
- A device that's removed is taken out of the copies too, or restoring would let it in again.

**To restore**, in Terminal, not in a chat (it stops the server and starts it again):

```sh
lunokod backup                                  # the copies there are
lunokod backup now                              # one more, at once
lunokod backup restore 2026-12-24 all           # or: keys, devices, tasks, chats, or a chat's ID (its beginning will do)
```

What was there goes to `before-restore-<time>/`, nothing is deleted. Chats and tasks begun after the copy stay, ones deleted since come back. A damaged copy changes nothing. By hand: stop the server, `gunzip -c backups/<day>/chats/<id>.json.gz` over the file, and take its `.tail` away.

## Trying it

- In all the tests every save is checked: whether a change went unseen (`keptIsChat`), and whether the disk gives the same chat (`diskIsKept`), and whether the file has one chat that saves in it (`oneOwner`).
- **One chat in memory per file** is what keeps two from writing it at once: `chatFile.io` is the chat's own, and `writeWhole` takes the same `.tmp` for both. The server makes a `Chat` only with a new ID, at the start, or in
  `loadRoom`/`loadTopic` under `chatsMu`, when none is there; one that has left the memory (`released`) saves nothing until it's back in its place (`comeBack`). Gone through on Dec 27 (hgm-hd93nd); in all the tests `oneOwner` found none but tests' own.
- `TestTailCutAnywhere` (cut at each byte), `TestKilledWhileWriting` (SIGKILL 25 times in the middle of writing), `TestSaveHalfWritten` (the disk takes half a line), `TestTailAndOlderServer`, `TestIdentityNeverAnew`, `TestBackup`.
- On a copy of the real data (Dec 25, 195 files, 50,313 items): the first start, `kill -9`, 0.1.0 and the build before, a crash and then the older one, restoring all: nothing lost or changed. **A server on such a copy needs `env -i`, a `HOME` and `projects_dir` of its own,
  a relay that isn't there and stand-ins for all the agents first in PATH**: else it goes on with the real tasks in the real projects.

## Shared lists, and the log (hgm-3rzpf8, Dec 25)

- A copy of a task (`now := *t`, `t := c.todos[i]`) shares its lists with the chat's and is read after `c.mu` is gone. So what's in a list is never changed in place: a run through `Todo.lastRun()`, which makes the
  lists anew, an old event after `slices.Clone(t.Events)`, `Permits`, `Made`, `For`, `Undos` as a new list, what's behind a pointer (`Talking`, `Place`) as a new one. Adding to the end is fine, and so is filling in the event just added,
  before the lock is let go; a list cut shorter gets `slices.Clip`. Before (hgm-qc5e6q, Dec 31) a task finished or cancelled at once raced with its own beginning. `TestCopiesStay`.
- The store is read under its own lock, and `storedTasks` gives copies read under none. So the store keeps lists of its own (`Todo.own`), and gives a new chat its own
  too. `TestStoreSharesNothing`, with `-race`.
- `lunokod.log` past 10 MB is put aside as `lunokod.log.1`, over the one before (`backend/logsize.go`, looked at every minute): 20 MB at most, some 50 days. launchd and systemd open the file themselves, so our stdout and stderr are turned
  to the new one. Only when they do go to that file: a scratch server's output isn't touched. Looking for something older than today, `grep` in both.

## Deleted chats, and back (`backend/deleted.go`, hgm-d2r8zr, Dec 31)

Deleting moves the chat to `chats/deleted/` (its pages too), its folder to the Trash, its tasks and schedules to `trash/<project>@<time>` in the store. Nothing there is ever erased by us. Since Dec 31 the chat's file says where all of it went (`meta.deleted`),
and **Settings › Deleted chats** (the row is there only when there's something) lists them, the latest first, and brings one back: `GET /api/deleted`, `POST /api/deleted/:id/restore`.

- **The folder** comes out of the Trash by the path `/usr/bin/trash -v` told: macOS lets us rename a thing there whose path we know, though not list `~/.Trash`, nor delete in it (a test moves it out first). Put back by hand, it's known by its number on the disk, under another name too.
  No longer there (or deleted before Dec 31, when nothing was noted): a new, empty one with git, and the chat says so. The Trash refusing it: nothing is changed, and the error says to put it back by hand.
- **A new project of that name is never touched**: what comes back is `<name>-2`, with its own tasks; its agent is told of the move, its session goes along.
- **The very same folder has a new chat** (put back by hand, or connected again): one chat per project, so the old one becomes a topic, and its tasks go to the new chat's list, the open ones waiting for Start.
- Nothing begins by itself: with open tasks the queue comes back paused, a schedule's missed times aren't made up for, what the deletion cut off isn't gone on with, old reports don't wake the agent. Only what it had promised for a time or after a task still comes (`ledger.go`).
- The project's copies come back only to the same folder; else they're made anew, their branches are in the project's git.
- The deleted `*Chat` still saves its agent's last words in `chats/deleted/`: `letGone` ends that before another one is made of the file, or two would write it.
- Not in the list: chats where nothing was ever said. A project without a chat isn't there either: its folder is in the Trash.
- **Its agents and commands end first** (`standStill`): the chat's, its tasks' and their `lunokod task run`, and the deletion waits until they're gone. Else one that still wrote made a copy's folder anew behind the Trash, and the copy with the unfinished work didn't come back.
- On Linux a folder's number is made of the inode and its birth time (`fileNumber`): ext4 gives a deleted folder's inode to the next one, and a restored chat was tied to somebody else's.
- **What went is written down before and after it goes** (`deleting`): when the chat's file can't be moved then (a full disk) or the server ends in the middle, it stays on the list, and deleting it again goes on from there. So `meta.deleted` may be there in a chat that isn't deleted.
- **Under another name** the project forgets the copies it had (`dropLostCopies`): another project's may be at those paths by now, and `git worktree repair` would turn them over to it.
- A connected project whose folder can't be reached: nothing in its copies can be committed, so they come back from the Trash with it. An unfinished task's temporary folder stays a week from the deletion.

`TestRestore*`.

## Pages: the old part of a chat (`backend/pages.go`, hgm-cphcum, Dec 25)

The user saw that three weeks had made all of this, asked for measurements and a plan first, and said yes to the plan: only the end of each chat in memory, the rest packed on the disk, a full copy before the move. Nothing of the history is ever deleted.

- `c.items` is **only the end** of the chat: from the last cut on (`snapshotFrom`), 300 items at least, 3 MB at most (then 100 items at least). What's older is in `chats/<id>/0001.page`, `0002.page`... (tasks' conversations: `rooms/<id>/`, deleted chats: `chats/deleted/<id>/`),
  about 1 MB of items each before packing. A page is gzip: a line with what's in it (`pageHead`), then a line for each item; `gunzip -c < 0001.page` shows it.
- **Code that needs more than the end** goes through `c.backward()` (the latest first; reads pages only as far as it gets), `c.itemsFrom`, `c.whole()`, `c.find(id)`. `c.items` and `c.item` are right for what goes on now. An item from a page is a copy: changing it changes nothing.
  A `put` of an item that's in a page is dropped, with a line in the log.
- **Made** by `restLoop`, each minute, in chats where nothing goes on, of items older than 10 min that can't change any more (`goesOn`). Written under another name, read back, compared; then, under the lock, compared with the chat again, given its name, and its items leave the `.json`
  by an ordinary save (`Del` in the tail). Ended in between, the server finds the items in both: the page's count (`takePages`). `meta.pages` is how many there are, so that a missing last one is noticed.
- A page never changes, so the daily copy only links it. Pages come last in the copy, and none is made while a copy is.
- A damaged or missing page comes back from the daily copies (`mend`); with none, a red line stands in its place in the conversation.
- A task's card in a page has the task as it was; `cardNow` puts the present one in when the app asks. A card already on the phone, from "Show earlier", doesn't follow the task until it's loaded again.
- **Rooms** nobody looks at, with nothing going on for 10 min and no job of the queue, leave the memory (`restRoom`), and `getChat` reads them again. `roomSeq` keeps the number of the last event, or an app coming back would take new events for ones it has.
  Who held on to the old `*Chat` and changes it: `comeBack`. Still, don't keep a room's pointer for long without a `getChat`.
- The events kept for a device that comes back no longer hold the tasks' lists (they come as they are then), and the store has a checksum instead of each task's JSON.

**Going back to an older server.** `lunokod chats whole`, in Terminal: it stops the server, puts everything back into the `.json` files, keeps the pages aside (`pages-<time>/`), starts it, and no more pages are made until `lunokod chats pages`. Without it an older server shows
only the end of the long chats and touches no page; when ours runs again all is there. The state from before the first page is in `backups/<day>-before-pages`, for 30 days.

**A script that reads a chat** gets only its end from the `.json`: `tools/stage-real-chat.py` shows how to add the pages.

## How much it takes

`TestMeasure` (`backend/measure_test.go`) on a copy of the real state (65 chats, 139 rooms, 51,000 items, 149 MB), and on ten times that (`tools/grow-state.py`: each chat ten times as long, ten times the rooms and done tasks). Before and after the pages:

| | Before | After | x10 before | x10 after |
|---|---|---|---|---|
| Live memory after the start | 106 MB | 36 MB | 1059 MB | 157 MB |
| Live in all, every room opened once and left | 190 MB | 43 MB | 1.9 GB | 178 MB |
| Reading the chats at the start | 0.5 s | 0.17 s | 4.5 s | 1.0 s |
| "Show earlier" in the longest chat | 0.1 s, 5 MB | 1 ms, under 1 MB | 1.1 s, 5 MB | 6 ms, 1 MB |
| `lunokod trial` | 1.2 s, 294 MB | 0.9 s, 107 MB | 8 s, 2.8 GB | 4 s, 356 MB |
| 500 changes of a project's tasks, kept as events | 51 MB | 1 MB | | |
| `chats/` on the disk | 92 MB | 56 MB | | 310 MB |

The process takes up to twice what's live (Go). A whole server on the copy, with no agents at work: a footprint of 68 MB after the start (the real one, the old way, had 433 MB after 2 h of work). The first daily copy is about as large as before (47 MB; x10: 460), but of the old parts nothing is copied again.
What still grows with the history: done tasks (49 MB of the 178 at x10) and tasks' conversations, mostly too short for pages, whole in their `.json` (54 MB on the disk now, 40 MB of it from one day; packed in the daily copy).

Tried on that copy: each item compared before and after; 20 times `kill -9` in the middle of the move; the server ended by `kill -9`, then the version before on the same files, then ours; `lunokod chats whole`; everything restored from `before-pages`. All 51,397 items there, once, in order.

SQLite was turned down (measured: 191 MB with a text index against 135 MB as files): the memory needs the same work with it, the daily copy would take all of the file each day, an older server can't read it, and it's a dependency. Its search is no reason yet: the texts are 6% of the data.

## Usage

`usage/000000001.json` and following, in the daily copy. Pages of 128 observations. The last is replaced by writeAside under the journal lock. At start restore the first timestamp, hashed replay keys and Codex thread watermarks from those same pages. A missing or broken page sets gap. The journal holds only identifiers, project names, fixed categories, times and counters. Never put the source event, account ID, task title, message or command into it.

Standalone `lunokod describe` writes a separate immutable cli-<hash>.json receipt beside the pages. A new project's temporary name is resolved by ID after naming. Account readings (Codex credit and spend controls when supplied) are numeric snapshots kept separately from token charges.

## A wrong clock (`backend/clock.go`, hgm-b4g82g)

- What's cleared away for its age (daily copies, copies of the project, links, what was sent) isn't for 24 hours after the clock has leapt by over 48 h since the last look (`clock.json` in the state folder): a clock years ahead
  would have cleared it all at once. A Mac switched off for three days looks the same, which costs a day's delay only. A daily copy dated in the future counts as the oldest.
- A wait noted by a clock that was ahead (a limit's end: `Job.Until` with `Job.From`, `GoesOn` of a chat) is dropped once the clock is right (`clockRight`): the work is tried at once, and a limit that still holds is noted anew.
- A code for tying a device is good for ten minutes, whatever the clock did meanwhile.
