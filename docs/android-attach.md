# What goes with a message in the app for Android

Step 4, its second part (hgm-v8ecsu, Dec 31): pictures, files, secrets, the model, "Share". The words and the look are the iPhone's (`AttachSheet.swift`, `SecretSheet.swift`, `ModelSheet.swift`, `HegemonShare/SharePage.swift`), the way it's done is
Android's.

- **Pictures come by the system's picker**, which needs no permission; a strip of the latest photos as on the iPhone would need the leave to see them all, so there's none. Files by the system's file page. The camera's own app takes the picture;
  because the manifest names the camera (the QR code), Android wants the permission for that too. A picture from the keyboard, the clipboard or dragged in comes by `contentReceiver` on the field.
- **`Taking`** copies everything into the app at once (`no_backup/enclosed/<id>`), since the leave to read another app's file may end any moment, and Android may end us. Pictures are made small there (1568 px, JPEG, transparent on white). Only
  `content:` addresses that aren't our own provider's: "Share" may be started by any app with any address, and would send off our own files. Whatever another app's provider throws is caught.
- **A picture shown small is made for its place** (`Room`, `Unpacked.get`), in the screen's pixels, by halves (`Room.halvings`): in one step, or drawn smaller than it is, pixels are left out and small letters fall apart into dots.
  The same in the Linux window (`Image.shrunk`) and for the small pictures of questions on the server (`halved`). A new place for pictures says its own `Room`, never a side taken at random.
- **The composer's small picture is made of the picture itself**, not of `thumb`: that one is 240 px on its longer side, as the iPhone's, so a screenshot's is 108 wide. `thumb` goes with the message for the chat's history,
  where it's only what is there at once: the sharp one takes its place (`Pictures.sent`, 800 px by `image?…&small=1`; hgm-w2fdm4, Jan 1), kept on the device (`Disk.keepPicture`, 60 MB for each computer). The agent gets the picture itself, which this doesn't touch.
- **`Enclosure`** is one such file; the draft and the outbox name it, and it's deleted when the computer has the message. What nobody names is swept at the start, after an hour.
- **A secret's value is never on the disk**, not in the draft either. A message with one that wasn't sent, after the app was ended, has "Back to the field" in place of "Send again". The switch "For all projects", the screen and the cards: `docs/android-secrets.md`.
- **Files are sealed piece by piece** (`Crypto.seal` with streams, Bouncy Castle): Android's own ChaCha20 holds the whole file in memory until its end. They go to the address the computer names, by http only to one at home. While a file is on its way
  the connection isn't taken for dead for being quiet.
- **In a comment**, under a task or a question, the same goes the same way (`Saying`, as `Beginning`): it stays in the field until the computer has it, then `Field.done` clears it with its files. Under the comment is a line of what came with it, as on the iPhone (`Attached.words`).
- **The model** (`ModelPanel`) is by its name in the composer, also at rest, without the keyboard. What's picked goes once, when the panel closes; another agent only by the button. Where there's little room the field's words give way first, then the
  model's name is cut to its one telling word (`Models.short`). `Composer` is one `Layout` with the same children in both states: a field put elsewhere in the tree loses its keyboard. The buttons are counted there: plus, the microphone, and Send or
  Stop only when there's something for them; while one dictates, the dictation's box is in its place, with what's attached above it. The same panel is in the settings, New chats. The task's own model ("as the chat") isn't there yet: `ModelPanel` can
  be used for it.
- **"Share"** is `ShareActivity`, in the app's own process, over the other app and not among the recent ones. What's shared goes by itself until the computer has it, with the same `client_id`, unlike what's written in a chat (`docs/share.md` says
  why): at each connection, when the app opens, and by a `JobScheduler` job when there's a network (`ShareJob`; no WorkManager, that's a library for the same). Until then it's on a card over the list. What the computer refuses says why and waits for
  the person.
- `HegemonApp.front` counts our pages on the screen: with two activities, `onStop` of one may come after `onStart` of the other, and the connection would go.
- **Android closes us under another app** and builds the page anew with the same intent: what was sent from it is noted in the saved state (`USED`), and then the page closes; what wasn't sent is offered again, without the words added to it.
- **To try it**: `AttachTest.kt`; on the emulator `tools/android-attach.py <dir> [port] [writing|sharing|again]`.

**Not there**: chats offered right in the system's sheet (Direct Share); several pictures in a row from the camera.
