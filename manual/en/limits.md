# Usage and limits

A subscription gives an agent a certain amount of work per five hours and per week. Lunokod shows how much is used, says whether it will last, and stops tasks in time.

![The screen with limits and usage](img/usage.webp)

## Read the rings

On the main screen each agent has a ring with the percent used of its five hours. When the week is nearly used up, the ring shows the week instead, marked "wk".

Tap **Usage** for the whole picture. The percent comes from the agent's company, so it counts everything on that subscription, outside Lunokod too.

Or ask in a project's chat how much is left. It sees the same numbers for all your agents.

## Will it last?

The forecast looks at how fast the limit has gone since the last reset:

- **Limits will last**: go on as you do.
- **Barely lasts**: just about enough.
- **Won't last**: at this pace it runs out before the reset. The screen says when.

## When the limit is nearly used up

![Tasks pause at 95 percent, the rest is for chats, after the reset they go on](img/limit.svg)

Tasks pause a little before the end, at 95% of the five hours or 98% of the week. What's left is for you, so that you can still talk in the chats.

You don't have to do anything. After the reset the paused tasks go on from the same step, and new ones start.

Can't wait?

- **Go on now** on the task's page uses what's left.
- **Who does it** gives the task to another agent.

An answer in a chat that was cut off by the limit goes on by itself too, soon after the reset.

## Make it last the week

If tasks eat what you need for other things, open the agent's page from **Agents and usage**. Under **The limit for tasks** there are two settings:

| Setting | What it does |
| --- | --- |
| **When to start them**: **At once** | Tasks go without waiting until the limit is nearly used up |
| **When to start them**: **Evenly** | The week is spread out. When it goes too fast, new tasks wait, and those begun are finished |
| **Ceiling for tasks** | At that percent of the week tasks stop. The rest is for chats and everything else |

They hold for the tasks of all projects together. Chats never wait. A task you start by hand with **Start now** goes past both.

## What it goes on

Below the limits you see where the tokens went: by project, task or model, for any period. These are only the tokens that went through Lunokod, so they don't add up to the company's percent.

## Use less

- Keep chats light. In a long chat each step costs more: **Compact** or **Start fresh** in the chat's menu.
- Give small jobs to a smaller model, or lower the **Effort**.
- Run fewer [tasks at once](parallel.md).
