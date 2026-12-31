# Privacy and security

Your chats, tasks and files stay on your computer and your devices. What passes our server is encrypted, with [one exception](#what-reaches-us) in version 0.1.1.

## Who sees what

| | Chats, tasks, files | What it does see |
| --- | --- | --- |
| Your computer and devices | Yes | Everything, they're yours |
| Our relay | No, it's encrypted | Network addresses, the computer's ID, when and how much was sent, and what's [listed below](#what-reaches-us) |
| The agent's company | What you write to that agent, and the files it reads | The same as when you use the agent in a terminal |
| Apple | No, it's encrypted | That a notification came |

At home, in the same network, the app can talk to the computer directly. Then the chats don't pass our relay at all.

[In a browser](browser.md#is-it-as-safe-as-the-app) there's one more risk: the page itself comes from our server.

## What reaches us

- Version 0.1.1 only: the start of a new project's first message, up to 600 characters. A language model turns it into the project's name, and we don't keep it. The next version won't send it.
- Your email, if you give one. With it we keep the names and kinds of your computers and devices, when each was added and last seen. You can delete it all in the settings.
- A problem you report. You see the whole letter, word for word, before you send it. We can read that one.

## How devices are connected

- A code works once, for ten minutes. A few wrong tries, and it's void.
- The keys are made on the device and on the computer. They never reach us.
- Lost a phone? On another device open **Settings**, **Devices**, and remove it. It loses access at once.

There's no account to make. An email is optional.

## The agents' companies

An agent sends your messages and the files it reads to its company, under your own account there. Before the first message to each agent the app asks for your consent. **Data for agents** in the settings shows what you've agreed to.

## What agents may do on your computer

They work as you: they can read and change what you can. So:

- Risky steps are [checked](agents.md#who-checks-the-agents) before they run, and some come to you.
- Tasks work [in copies](parallel.md#how-they-dont-collide) where the project allows several at once, and what a task did can be undone.
- Secrets are [given by name](attachments-and-secrets.md#give-an-agent-a-secret), not pasted into chats.

No check is perfect. Keep backups of what matters, as you would anyway.

The full text is in the [privacy policy](https://lunokod.semenov.ai/privacy).
