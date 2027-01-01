# The example without a computer

Dec 31, for Apple's reviewer (guideline 2.1(a)) and for anyone who has no computer at hand: the whole app on made-up projects, opened from the first screen.

## How it works

- It's **a computer that lives in the app**: a `PairedMac` of kind `.example`. `RelayConnection` sees the kind and hands every request to `ExampleComputer` (`ios/Lunokod/Example/`), which answers as `docs/protocol.md` says and sends the same events. The screens don't know of it, so they show what they show with a real one, and nothing is drawn twice.
- `ExampleData.swift` is the content in both languages: three projects (a bakery's site, an app for trails, a home budget), chats, two topics, tasks in every state, questions, a permission, work by the clock, files, changes, usage. No real names, emails or paths. `ExampleComputer.swift` is the behavior.
- What's sent there is played: an answer that says it's the example and that nobody has read the message, and a task that goes to its report in some 12 seconds. We never pretend an agent has answered: that would mislead the person and the reviewer.
- What needs a real computer answers 409 "This needs a computer of yours: it isn't in the example.": a project's site, connecting devices, email, the speech model.

## Apart from everything real

- It's never in `Macs.all`, has no keys, opens no connection and writes nothing to disk; `Example.clean()` removes what the screens have remembered under its id. After a relaunch the app begins on its first screen.
- "Example · made-up projects · Close" stands above every screen and page (`exampleBar`: the list with its pages, and what `TaskOver` lays over them); a sheet that comes up from below has none of its own. Closing leads back to connecting. "Report a problem" isn't in its settings but on the first screen: that one really sends.
- Connecting a real computer, by a link too, closes it first. No question about notifications in it.
- It's not on the Mac: whoever has the app there has a computer. And not beside a connected one: the button is on the first screen only.

## When something changes

- A new request or field in the protocol: the example needs it if a screen asks for it. A request it doesn't know gets the same 409.
- A new kind of thing in the app gets its piece of the example: the reviewer is to see every feature there (`docs/app-store/review.md` promises that).
- Tests: `ExampleTests` (everything is read by the app's own types, in both languages; the network must not be touched), `ExampleLook` (a walk in the simulator with pictures: `TEST_RUNNER_LUNOKOD_SHOTS=<folder>`, `TEST_RUNNER_LUNOKOD_RU=1` for Russian). The card's screenshots come from it.
- Android hasn't got it yet.

## The texts for the App Store

`docs/app-store/`: the card, the request to Apple with the notes for the reviewer and the video. Drafts: nothing has been sent.
The policy itself is `relay/privacy.en.md` and `privacy.ru.md`, the page `/privacy` (`relay/privacy.go`; the settings and the first screen lead there, `Privacy` in `Views/OutLinks.swift`).
It's told from the code: whoever changes what the relay keeps or logs, where something is sent, or what's asked for, changes it too.
