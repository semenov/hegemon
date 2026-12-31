# Lunokod's window for Linux (hgm-rtxu3t, Dec 31)

The user, Dec 31, asked whether the window for Linux is to be made of the Android app and not as a web version: "Yes, on the basis of Android". A web version was talked over and turned down.
So it's **one interface in Kotlin for Android and the computer**, drawn by Compose: Google's on Android, JetBrains' Compose Multiplatform on a computer. ![The window](linux-app.png)

What there is: the list, chats (reading, writing, answers, questions), tasks, the inbox, usage, files, settings, several computers: every screen of the Android app. What isn't yet: below.

## Where the code lies

| Folder | What |
|---|---|
| `android/shared/kotlin/` | the app itself: `model/`, `net/`, `views/`. No `import android.*`, no `BuildConfig` of Android's own, nothing that only one of the two has |
| `android/app/src/main/kotlin/system/` | what Android has of its own; also `HegemonApp.kt`, `ShareActivity.kt`, `views/` Share and Site |
| `android/desktop/src/main/kotlin/` | what a computer has of its own: `Main.kt` (the window, one only) and `system/` |

- **Both platforms have the same names** with the same signatures: `Shell`, `Back`, `Scanner`, `AttachPanel`, `PairHere`, `portHere`… `:app` and `:desktop` each compile `shared/kotlin` with their own `system/`, so what's missing on one side doesn't compile. As `platform_darwin.go` and `platform_linux.go` in the server.
  Not Kotlin Multiplatform with `expect`/`actual`: both sides are the JVM, and OkHttp, Bouncy Castle and `java.*` are the same there. A new thing of the platform's: into `system/` of both, on the computer at least as "not yet" (`NotYet.kt`).
- What differs by a word: `HEARS` (dictation), `SCANS` (a camera for the code), `CLIENT`, `CAN` in `Shell.kt` of each.
- **After a change in `shared/` build both**: `tools/android.sh gradle :app:compileDebugKotlin :desktop:compileKotlin`. The tests of the shared code are `:app`'s.
- Fonts, the icon and the translations are taken by the build from `ios/` and `backend/`, as for Android.
- JetBrains' and Google's libraries come with files of the same name (`runtime-desktop-1.13.0.jar` twice, one of them empty): the group goes before the name, or the window starts with `NoClassDefFoundError`.
- `android/settings.gradle.kts` leaves `:app` out where there's no Android SDK, so the window is built on a plain Linux too.

## Building and starting

```sh
tools/linux-app.sh arm64                  # or x64; prints the folder, android/desktop/build/window/linux-arm64 (85 MB)
tools/linux-app.sh put me@machine         # builds and puts it there: ~/.local/share/lunokod/lunokod
tools/android.sh gradle :desktop:window   # for this Mac: only to look at something quickly
```

- It wants Java 21 (`sudo apt install openjdk-21-jre`), a screen, `libEGL` and `libGL` (every desktop has them; a bare server doesn't). No package, no menu entry, no updating yet.
- On Linux itself, with a JDK 21: `android/gradlew -p android :desktop:window`.
- `HEGEMON_LOG=1` prints the log. For trials: `HEGEMON_WINDOW=<folder>` keeps its state elsewhere, `TOWER_STATE` is a scratch server's folder, `HEGEMON_RELAY=ws://…` (not in a released one) is where typed digits are asked about.
- **On this Mac start it only with `HEGEMON_WINDOW` and a scratch `TOWER_STATE`**: else it ties itself to the real server.
- `-Preleased`: the build for people, without the doors for trials.

## The same computer

The window is a device like any other: a key of its own, tied by the usual pairing, seen in Settings, Devices, taken off there. Nothing in the encryption or the tying is weaker for it.

- **It ties itself** at the first start if there's a server here (`direct.json` and the command `hegemon`): `ThisComputer.link()` runs `hegemon pair --no-wait`, as the user would in a terminal, and takes the link from what it prints. `local.sock` still gives a link to nobody on Linux (`docs/devices.md`, What agents can't get).
  In an agent's session that command refuses, so a window started by an agent doesn't tie itself to the real server.
- After "Forget this computer" it doesn't, until "Connect to this computer" is pressed.
- **It talks to it by 127.0.0.1** and the port in `direct.json` (`Here` in `net/Direct.kt`), the first tying too, with the same handshake: works with no network and no relay. The relay is the other way, as everywhere.
- Another computer: digits, a link pasted, or `lunokod 'hegemon://pair?…'`. The window asks before it goes over to one from a link.

## What it keeps

`$XDG_STATE_HOME` or `~/.local/state`, in `ai.semenov.hegemon`, 0700: `computers.json`, the lists, what isn't sent, `keys/<computer>` (0600). No system keyring: it's open to every program of the same user, and a machine may have none.
The server closes `keys` to the agents' sandboxes (`appKeys`, `backend/keys_closed.go`; on Linux by an empty folder over it).

One window at a time (`window.lock`): a second start brings the first to the front through `window.sock` and hands it the link. Java takes a second or two to go, so the one that's closing shuts that door first, and the new one waits for the lock.

Java tells neither of another network nor of the computer's sleep: `Main.kt` looks every 3 s.

## What isn't there yet

| What | Now | Where it goes |
|---|---|---|
| Notifications, an icon in the panel | none | `Told` in `Main.kt`, `system/` |
| Attachments, files dropped, pictures pasted | "plus" has Secret only | `AttachPanel`, `Taking` in `NotYet.kt`, `views/Composer.kt` |
| Dictation | no microphone (`HEARS = false`) | `Ears`, `Mic` in `model/`, `system/` |
| Sites and pages | `localhost` of this computer opens in the browser, others say "not yet" | `SitePage` in `NotYet.kt`; Android's proxy is `views/SitePage.kt` |
| PDF | opens in another program | `PdfPages` |
| A large screen, keys, the mouse | the phone's layout in the middle, Escape is back, Enter in a message is a new line | `Root.kt`, `HomePage.kt`, `ChatPage.kt`, `Composer.kt` |
| A package, updating itself | a folder and a command | `desktop/build.gradle.kts`, `ThisInstaller` |

## Trying it

Tried Dec 31 on Ubuntu 24.04, arm64, in a virtual machine (multipass) without a real screen (Xvfb, openbox), with `tools/claude-mock.py` as `claude` and a relay in the machine:

- tied by itself to the server there; a message and the answer with its steps; quick answers; files, a picture, usage, tasks, the inbox, settings, devices;
- another server tied by a link and by the digits, through the relay with the direct way closed;
- the server restarted: back in a second; the relay stopped as well: goes on by 127.0.0.1.

280 MB of memory. How to set it up: `docs/linux.md`, Trying it, and

```sh
sudo apt install openjdk-21-jre xvfb openbox xdotool xclip imagemagick libegl1 libgl1
Xvfb :7 -screen 0 1280x1000x24 & DISPLAY=:7 openbox & DISPLAY=:7 HEGEMON_LOG=1 ~/.local/share/lunokod/lunokod &
DISPLAY=:7 import -window root shot.png; DISPLAY=:7 xdotool mousemove 480 600 click 1     # look, press; Cyrillic is pasted by xclip
```

- **The server's settings are `~/.config/hegemon/config.json`**, not in the state folder: written elsewhere, the relay's address was passed over and only `/etc/hosts` kept it from the real one.
- Not tried: x86_64, Wayland, a real graphics card (drawing was in software), a scaled screen.

## Windows

Not closed off: `OS.Windows` has its folders in `ThisComputer.kt`, Skia has a library for it (`-Pfor=windows-x64`). There's no server for Windows, so there the window would only be for other computers. Never built.
