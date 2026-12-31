# For Apple's review: two texts and a video

Drafts, sent by nobody yet. In [brackets]: to be filled in. The facts are from the code of Dec 31, 2026; what the example shows: `docs/example.md`.

## 1. The request for approval of the built-in example (guideline 2.1(a))

> Hello,
>
> We would like to ask for your prior approval, under guideline 2.1(a), to provide a built-in demo mode in place of a demo account for our app Hegemon ([Apple ID of the app]).
>
> Hegemon is a client for coding agents (such as Claude Code and Codex) that run on the user's own Mac or Linux computer. There is no account with us to share: the app is paired with a computer that has our free companion program and an agent signed in with the user's own subscription. A demo account would therefore mean giving access to somebody's personal computer.
>
> Instead, the first screen has "Look at an example, without a computer". It opens the complete interface with three sample projects: chats, tasks in every state, questions and permission requests to answer, code and changes, files, notifications inbox, history and usage. It is interactive: messages get a clearly marked sample reply and turn into a task that runs to its report. It works offline, is labelled "Example" at all times, and is available to every user, not only to App Review.
>
> A few functions need a real computer and are shown in the attached video: pairing by QR code, push notifications, downloading the speech model for dictation, opening a project's local website, sharing to Hegemon from other apps, and adding devices.
>
> Would this be acceptable? We are glad to provide anything else you need, including a live session with a paired computer.
>
> Thank you,
> [name, phone, email]

## 2. Notes for the reviewer (the "Notes" field, 4,000 characters at most)

> NO SIGN-IN IS NEEDED. On the first screen tap "Look at an example, without a computer" (the last button; scroll down on a small screen). "Close" at the top leaves it.
>
> WHAT TO TRY IN THE EXAMPLE
> 1. Open "bakery". Read the chat, tap a task to see its steps, report and changed code. Answer the question at the end with a button.
> 2. Send any message. A sample reply appears, the request becomes a task, and the task finishes in about 12 seconds.
> 3. Open "trail-app": the agent asks permission to run a command. Allow or deny it.
> 4. On the main screen open the inbox, all tasks, and the agents' usage.
> The example runs inside the app and sends nothing anywhere.
>
> WHAT THE APP IS
> Hegemon lets a person direct coding agents that run on their own computer: write to them, answer their questions, follow the work, read the results. The agents and all code run on the user's computer. The app itself downloads and executes no code (guideline 2.5.2); the only large download is a speech recognition model, which is data for Core ML, and its size is stated before the download.
>
> IT IS NOT A REMOTE DESKTOP (guideline 4.2.7)
> The app does not mirror the computer's screen, stream its interface, or pass on mouse and keyboard. It has its own native interface and exchanges messages, tasks and files with our companion program. It offers no store, catalogue or purchase of software.
>
> CONNECTING A REAL COMPUTER (optional, needs a Mac with macOS 13+ or Linux, and a subscription to one of the agents)
> 1. In Terminal: curl -fsSL https://hegemon.semenov.ai/install | sh
> 2. The command shows a QR code. In the app tap "Scan the code", or "Type the digits" and enter the nine digits under it.
> 3. If no agent is installed there, the app helps to install one and sign in.
> 4. Create a project and write what to do.
> To remove it: ~/.local/bin/hegemon uninstall
>
> PERMISSIONS
> Microphone: dictation, recognized on the device. Camera: scanning the QR code, taking pictures to attach. Photos: attaching and saving pictures. Local network: a direct connection to the user's computer. Notifications: an agent is done or waits for an answer.
>
> PRIVACY
> Chats are end-to-end encrypted between the user's devices and computer; our server cannot read them. An email is optional. Privacy policy: [address].
>
> VIDEO of the app with a real computer: [address]
> CONTACT: [name, phone, email]

Before sending: the notes say what the released build does. Check them against it, above all the example's button and the consent before the first message (hgm-qpqpk9), once that's in.

## 3. The video, about 90 seconds

One take of a real iPhone (Control Center, Screen Recording) beside the computer's screen; no names, emails, keys or real projects in it. English interface.

1. (0:00) Terminal on the Mac: the install command, then the QR code.
2. (0:15) The app: "Scan the code", the connection, the list of projects.
3. (0:25) A new project: "Make a page with a countdown to New Year". The answer appears, a task begins.
4. (0:45) The phone locked: the notification "done". A tap opens the report.
5. (0:55) The page opened from the report, inside the app: it's served by the user's computer.
6. (1:05) A permission request: Allow. Beside it the Mac, where the command runs.
7. (1:15) Dictation: the model's size before the download, a sentence spoken.
8. (1:22) Safari, Share, Hegemon: a link goes to a project.
9. (1:27) Settings, Devices: a device is removed.
