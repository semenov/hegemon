# Secrets on Android and in the window for Linux

hgm-7dmx6e, Jan 1: the screen "Secrets" and the cards, as the iPhone has them (`docs/secrets-push.md`, where the why and the server's side are). Shared: `model/Secrets.kt`, `views/SecretsPage.kt`, `views/SecretCards.kt`; what each system does
its own way is `system/OwnSecrets.kt`, the same names in both. No new library.

- **Where**: a project's or a topic's panel, the settings. The cards: in the chat, on a question's page in the inbox, on a task's page. A server without `secrets` or `secret_cards` in `can`: no screen, and the card's plain words.
- **A value is in `Hidden`**, which prints as dots, so it can't get into the log by way of a data class. It's in the page's state only, never in `rememberSaveable`, the draft or the outbox.
- **A key for an agent** (`KeyGift`) goes under one `client_id` and is tried again by itself while the app lives. It isn't on the disk: if the app was ended first, the card is there again, empty.

![The cards, a key asked for in the inbox, the screen](android-secrets.png)

## On Android

- **The lock** (`rememberLock`): `BiometricPrompt` of Android itself, a finger, a face or the phone's code; no androidx library for it. Once for an open screen, anew after the app was away. A phone kept without a code isn't asked, as on the iPhone.
  Android 10 takes the code another way (`setDeviceCredentialAllowed`); all of `tools/android-secrets.py` passed there on Jan 1.
- The prompt puts the app on pause for a moment: what was asked for is done once it's in front again (`isBefore`, 2 s at most), and only leaving it (`ON_STOP`) locks.
- **Closed to pictures** (`Unseen`): `FLAG_SECURE` only while a value is on the screen, so that the rest can still be photographed. It's taken off 600 ms after the value is gone and only in front: else the recent apps would catch the last frame.
- **Copied for a minute** (`copySecret`): marked `EXTRA_IS_SENSITIVE`, so Android 13 and later show dots in their note of it. Emptied after 60 s if it's still ours, by a coroutine, and by a job (`ClearsClipboard`) should the app be closed by then.
  From the background Android may not let us read the clipboard: our own mark on the clip and the time decide.
- **Shared** (`pass`): text as text, a file by `GivenFiles`, a provider that keeps it in memory for ten minutes and lets only the app picked read it. Nothing is written down, unlike the iPhone's `tmp/given`.

## In the window for Linux

- **No password of its own**: whoever sits at an unlocked desktop can open its keyring and the browser's passwords as well, and there's no one way to ask that all desktops have (polkit asks for an administrator). The desktop's own lock is the lock.
  The value is still shown only on a click, and hidden when the window isn't in front.
- **Copied for a minute** too, with KDE's mark for password managers (`x-kde-passwordManagerHint`), which other clipboard histories know as well. A history that doesn't know it keeps the value: nothing can be done about that from here.
- **No "Share"** on a desktop: a file is saved where the person says, readable by them only (0600), a value is copied.
- Java can't close a window to screenshots on X11 or Wayland.

## Trying it

`SecretsTest.kt` (names, groups, cards, sending again, nothing on the disk). On the emulator, two minutes:

```sh
tools/android.sh run && tools/android-secrets.py <dir with relayd, lunokod and client.test> [port]
```

It gives the emulator the code 1234 and takes it away at the end, asks for cards with a stand-in for Claude, and looks for the value on the app's disk and in the log. `screencap` of a closed screen is black: that's the check, not a fault.
One part alone, `cards` or `screen`, comes after the port.

The window, Jan 1, in a container (`debian:trixie-slim`, arm64) with the packages of `docs/linux-app.md`, Trying it, the relay, the server and the stand-in beside it, pressed with `xdotool`: a key given, a file saved (0600), a value shown, copied
(`xclip -o -t TARGETS` has the mark) and gone after a minute, hidden when the window is minimized. No clipboard history of a real desktop was there.
