# Several computers, several people: what's laid down, what comes later

The user, Jan 2, 2027: "some things have to be laid down beforehand, so as not to change them painfully once the app is released". Two Macs that take a project's
tasks in parallel, or a Mac and a Linux, and later work in a team. Built so far: a project's ID, members, who did a task and where (hgm-mgvxwq). Nothing is seen of it on the screen.

## The words

"The main computer" the user turned down; these are the terms, in the code, the protocol and the docs:

- **host**: the computer where a project lives: its list of tasks, its chat, the merging into main. A project has a host; it isn't a property of a computer. One computer may be the host of one project and a runner for another.
- **runner**: a computer that takes tasks from a host's list, does them in a copy of its own and gives the changes back. A project's host is a runner too, unless turned off.
- **slot**: room for one task on a runner (now: how many tasks at once, and the copies).
- **labels**: what a runner can: `macos`, `linux`, `xcode`.
- **member**: a person with access to a host. They come in with their own devices; their tasks go on their runners, by their subscription; a project's list of tasks is everybody's.

The relay sees none of it: no names, members, IDs or tasks. What a runner and a host say to each other goes encrypted from end to end, as with a phone.

## A project's ID

`backend/project_ids.go`. `p-` and 16 random characters, for good. It has nothing to do with the name or the place of the folder.

- **Everything here still goes by the name** (`folderKey`, `storedTask.Project`, the protocol's `project`). The ID is given beside it, `project_id`. Nothing was moved over to it: there's no gain on one computer, and much to break.
- **It lies on the host only**, in `project_ids.json` of the state folder: name → ID. In the project's folder nothing is written.
  - Turned down: a file in the repository. It would be a commit in somebody else's project, and a clone or a fork would bring the ID along: two projects with one ID.
  - Turned down: a line in `.git/config`. A copied folder has it too, and a project without git has no such place.
  - Turned down: counting it from the repository (the first commit, the remote's address). Forks have the same, the address changes, and without git there's nothing to count from.
- **Another computer learns it from the host**: a runner is told "this is p-…, its repository is here", and keeps for itself which folder that is. So the same project is known there by what the host said, not by a guess from the folder.
- **A clone or a copy of the folder** in `~/Dev` is another project, with its own ID. So are two clones on two computers that nobody has tied. A task's copy (a worktree) is no project.
- **Without git** it's the same: the ID needs none.
- **It goes where the tasks go** (`moveTasks`): along with a rename and a move, aside with a deleted project, back with it. A new folder by a deleted project's name is another project.
  Where a restored chat finds its project's name taken by a new one and becomes a topic, its tasks go over to that one, which keeps its own ID.
- **Given** at the server's start to all there are, in one write: a server that ends in the middle has given all or none. Later, when a project is first asked about. What isn't on the disk isn't told to anybody.
- **Damaged or gone**: back from the daily copy. If it can't be read at all, no IDs are told and nothing is written over it.
- "Put the chats back from a copy" leaves the IDs as they are; the whole copy has them.
- A server from before this doesn't know the file: a project renamed by it gets a new ID afterwards.

## Members

`backend/members.go`, `members.json`:
`{"members": [{"id": "m-…", "owner": true, "added": <unix ms>, "access": {"scope": "host"}}]}`.

- One owner, always. Their ID is made at the server's first start with this, and stays.
- **Access**: `{"scope": "host"}`, the whole host, or `{"scope": "projects", "projects": ["p-…"]}`. The second nobody gives out yet.
- **Devices**: a member who isn't the owner has `devices`, the IDs from the list of devices. Any device and browser that nobody has is the owner's, so the owner's aren't written down, and pairing is as it was.
  Whoever adds another's device writes it here first and into `devices.json` after: cut off in between, it isn't taken for the owner's.
- **Anything but the plain full access is refused** (`mayAll`, `full`): another scope, a field this version doesn't know, no access at all, a device in two people's lists, a file that can't be read.
  Everything such a device asks gets 403 `forbidden`, except taking itself off the list; it gets no notifications, Live Activities or sites, and what it had open ends (`dropGone`).
- A damaged file comes back from the daily copy. Without one it stays, and **no device is let in**: it may have said that somebody is limited. By hand: remove the file, and the next start makes a new owner.
- Older servers know nothing of the file and let in every device of `devices.json`. **So before the first limited access is given out**, going back to a version from before hgm-mgvxwq has to be barred, or the limited devices must be kept out of `devices.json`.
- The agents can't read or change the file where they have a sandbox (`keyFiles`).

## Who and where

- **A run** (`TaskRun`): `host`, the ID of the computer it went on (the one the relay knows it by), and `member`, whose runner and subscription it was. Now always this computer and the owner.
- **A task** (`Todo.Member`): who set it. Filed by the project's chat, it's the one whose words the turn began with; if two people's, nobody. What an agent found by itself has none. A schedule's task has the schedule's.
- **A message and an answer** (`Item.Member`, `Author.Member`): who wrote it.
- The server says who it is, by the device that asks (`signedBy`); what an app writes about that itself counts for nothing.
- **Nothing is made up**: what's from before has no such fields, and that means "not known", not "the owner".

## Put off

Each is its own task, and nothing of it is built:

1. Runners: pairing two computers, giving a task out, bringing the changes back, what to do when one goes away in the middle; labels; slots per runner.
2. Invitations, the list of members, limited access: every call, list, notification and search has to look at the project (`mayAll` is where all of them pass now).
3. One list of tasks from several hosts.
4. One person on several hosts: each host has its own ID for them (`m-…`). To tie these, the person needs a key of their own; not decided.
5. Any of it on the screen. With one person and one computer there must be nothing to see (`docs/how-we-work.md`: circumstances only for those who have them).
6. Moving a project to another host: its ID has to go along with its tasks and chat, and the old host must stop having it.
