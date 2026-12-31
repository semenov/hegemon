# Consent on Android

hgm-a7jz53, Dec 31. What it is and why, as on the iPhone: `docs/first-launch.md`, Consent; Google Play wants it too.
`model/Consent.kt` (who agreed, kept in `consent.json`; the words; whose the words will be: `hears`, `doer`, `starts`), `views/ConsentViews.kt` (the card, the settings' page "Data for agents").

- **A new way to send the person's words asks first**: `store.agreed(engine) { … }`, or `if (consent.ask(engine))` in a coroutine.
  Before that nothing has begun: the field isn't emptied, no buttons go, no draft is dropped, no entry leaves the inbox.
  What's inside may be asked for twice while the card is there, so it looks anew whether it still has to be done.
- **What asks now**: a chat's box and ready answers, sending again, another agent for a chat (it gets the whole conversation), a new chat, tasks (start, answer, a word about one), the inbox (answer, comment, the agent's own questions), "Share", a project's description.
  Allow, Deny, Stop, cancelling, the order and the switches don't: nothing of the person's is in them.
- **"Share"**: the place keeps its agent's tag (`SharePlace.agent`), as the list may not be there when the system wakes the app. What waits there after the consent was taken back isn't sent: it stays with the reason, and "Send again" asks.
- **No answers from a notification yet.** They can't show the card: without the consent the words are to go into that question's box, as on the iPhone (`agent` in the note says whose they'd be).
- **The card stands in the activity**, over any page or panel: in `MainActivity` and `ShareActivity`. A new activity that sends words needs it as well.
  Turned, it's still there: whom it asks about is in `World`. "Share" closed with the card up is a no.
- **On the emulator a debug build never asks**, else it would be in the way of every check; `--ez asksConsent true` has it ask. In tests: `World(asksConsent = false)`.
- **Tests**: `nothingWithoutConsent` in `WritingTest`, `TasksTest`, `AttachTest`, and `aNewChatAsksForItsAgent`; on the emulator `tools/android-consent.py <dir>`, a minute.
