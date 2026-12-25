# One project, one agent (hgm-v8b3wf, Dec 25)

The user: many will have one agent, two at most, and one or two projects; "the main screen is practically useless" to somebody with one, who doesn't switch.
Theirs (four agents, many projects) has to stay as it is unless they pick otherwise.

## What the app did already

- The limits: a ring for each agent that's ready; one or two have when it resets beside them. The model panel has no tabs with one agent, and none of an absent one (`offered`): seen with Claude alone and with Claude and Codex.

## What was wrong (looked at with `tools/person.sh`)

- **A project nobody has talked in yet is hidden**: with the only folder there, the list shows zeros, Planning and a folded "All projects · 1".
- No projects: "No chats yet" stands above the limits, and under it a block of zeros and Planning; what to do first isn't plain.
- One project: Planning, for choosing among projects, is above the only one; search has nothing to find; the project's name is on every task; one more tap to the only chat on each launch.
- The iPad and the Mac with one project: "Pick a chat, or start a new one" beside a list of one (seen on the iPad's simulator; the Mac has the same `WideSplit`, not looked at).

## The variants

`tools/few-drafts` (`draft.sh`): `start.png` what opens at launch, `home.png` the main screen, `limits.png` the limit of one agent. The user's answer: not yet (asked Dec 25).
Proposed: launch 1 (the chat at once, Back to the list), main screen 2 (no Planning nor search till the second project, the order as with many, so nothing moves when it comes), the limit as it is.
Along with it, whichever is picked: a project without a chat is never folded away when it's the only one; with no projects the screen begins with making the first; no project's name on tasks with one project;
the iPad and the Mac open the only chat by themselves. Nothing of the app's look is changed before the answer.

## Looking at it

`tools/person.sh <dir with relayd and hegemon> <port> <simulator> <case>` stages and starts a relay and a server (`tools/stage-person.py`: empty, fresh, one, three, two, many) and ties the app;
then `FewProjects` with `TOWER_CASE`, `TOWER_SHOTS`, `TOWER_RU=1`. With `-` for the simulator the next case comes to the app tied already.
