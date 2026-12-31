# What each state means

The color of a card tells whether anything is needed from you. Only pink is.

![The states of a task and how it goes from one to another](img/states.svg)

| State | What it means | What you do |
| --- | --- | --- |
| {pink|Needs you} | The agent asked something, or the work failed | Answer, or tap **Continue** |
| {mint|In progress} | An agent is working on it now | Nothing |
| {violet|Waiting} | It was begun and waits for something | Nothing, it goes on by itself |
| {blue|Not started} | It's in line | Nothing, or start it yourself |
| {mint|Done} | Finished, with a report | Read it when you like |

## {pink|Needs you}

Usually it's a question or a permission. The page says what happened, what's needed and what the agent would choose. Often one tap is enough: see [Inbox](inbox.md).

Sometimes the work didn't come off. Then the page has **What went wrong** and the button **Continue**, which takes it up from the same place. Short troubles, such as a lost connection, are retried by themselves before you hear of them.

## {mint|In progress}

You may see one of these beside it:

- **Paused till** and a time: the agent's [limit](limits.md#when-the-limit-is-nearly-used-up) is nearly used up. The task goes on by itself after the reset. In a hurry? **Go on now**.
- **Goes on later**: the limit is used up to the end. The task goes on by itself after the reset.
- A line with the current step, so that you know it's alive.

## {violet|Waiting}

The task has begun and will go on without you. The card says what it waits for:

| On the card | Why |
| --- | --- |
| **Long process running** | A build, a test run or a measurement goes on by itself |
| **Waits to merge** | The work is finished, another task is putting its changes in right now |
| **Waits for others** | It asked another task or another project for something |
| **Waits for room on the computer** | Memory or disk is short, it starts when there's enough |
| **Stopped** | You or the project's chat stopped it, and it can go on |

## {blue|Not started}

It's in the queue. The quiet text beside the badge says what it waits for: its turn, a task it continues, or your **Start**. More in [The queue](queue.md).

## {mint|Done} and cancelled

A finished task stays in **History** for good. A cancelled one does too, and **Return to work** puts it back in line.
