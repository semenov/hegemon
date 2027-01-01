# Lunokod's window for Linux (hgm-rtxu3t, Dec 31)

The user, Dec 31, asked whether the window for Linux is to be made of the Android app and not as a web version: "Yes, on the basis of Android". A web version was talked over and turned down.
So it's **one interface in Kotlin for Android and the computer**, drawn by Compose: Google's on Android, JetBrains' Compose Multiplatform on a computer. ![The window](linux-app.png)

**Since Jan 2 it's being compared** with the browser's page in Electron, and one of them stays: `docs/electron-app.md`. As an app on the Mac: `tools/compose-mac.py`.

What there is: the list, chats (reading, writing, answers, questions), tasks, the inbox, usage, files, settings, several computers: every screen of the Android app.

## Where the code lies

| Folder | What |
|---|---|
| `android/shared/kotlin/` | the app itself: `model/`, `net/`, `views/`. No `import android.*`, no `BuildConfig` of Android's own, nothing that only one of the two has |
| `android/app/src/main/kotlin/system/` | what Android has of its own; also `LunokodApp.kt`, `ShareActivity.kt`, `views/` Share and Site |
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
tools/linux-app.sh arm64                  # or x64; prints the folder, android/desktop/build/window/linux-arm64 (115 MB)
tools/linux-app.sh put me@machine         # builds and installs it there, as a package would be, over the one that's there
tools/android.sh gradle :desktop:window   # for this Mac: only to look at something quickly
```

- The folder wants Java 21 (`sudo apt install openjdk-21-jre`); the package has its own. Both want a screen, `libEGL` and `libGL` (every desktop has them; a bare server doesn't).
- On Linux itself, with a JDK 21: `android/gradlew -p android :desktop:window`.
- `LUNOKOD_LOG=1` prints the log. For trials: `LUNOKOD_WINDOW=<folder>` keeps its state elsewhere, `LUNOKOD_STATE` is a scratch server's folder, `LUNOKOD_RELAY=ws://…` (not in a released one) is where typed digits are asked about.
- **On this Mac start it only with `LUNOKOD_WINDOW` and a scratch `LUNOKOD_STATE`**: else it ties itself to the real server.
- `screencapture` of the window on the Mac failed for an agent (Jan 1): a view is drawn into a file by `ImageComposeScene` in a throwaway test.
- **A date's pattern goes through `datePattern`**: Java gives "ccc" for a weekday, `SimpleDateFormat` throws at it, and a chat two days old ended the window on its main screen (hgm-c4gmxu). `DatePatternTest` has all the languages.
- `-Preleased`: the build for people, without the doors for trials.

## The package (hgm-dvabbq, Dec 31)

```sh
curl -fsSL https://lunokod.semenov.ai/install | sh                  # the server, and on Linux with a desktop the window with it
curl -fsSL https://lunokod.semenov.ai/install | sh -s -- --window   # the window alone, for other computers
~/.local/bin/lunokod-window --uninstall                             # lunokod uninstall takes the window along too
tools/linux-release.py --trial <folder> [--version 0.1.1] [arm64]   # packages for a trial, with a throwaway key
```

**Out since 0.1.2** (`appsOut` in `relay/about.go`). Without "linux" there, `/dl/latest/linux.txt` is 404, and the one command installs the server only and says nothing.

- **One `tar.gz` for each processor**, 98 MB (149 unpacked), into the home folder without root, as the server. Not a `.deb` or AppImage: a `.deb` wants root for each update and serves one family of systems; an AppImage puts nothing in the menu and wants FUSE.
- **A Java of its own** (`java/`, `jlink` from Eclipse Temurin's parts for that Linux, on the Mac): a desktop has none. Pinned with its sums in `tools/linux-release.py`; before a release take the latest of 21. A class that isn't there at run time: a module to add to `MODULES`.
- The library that draws comes for six systems in one jar, 43 MB: only this one's goes in, into `native/`.
- `package/install` does all with files, at the first time and at an update: `~/.local/share/lunokod/<version>`, the link `current` changed in one step, `~/.local/bin/lunokod-window` (`lunokod` is the server's), the entry in the menu, the icon, `lunokod://` links (`xdg-mime`).
  Before that it starts the new one with `--check`: one that can't run here changes nothing.
- A desktop is there if there's a session to log in to (`/usr/share/xsessions`, `wayland-sessions`), or we're in one. Root and `--json` get no window. If the window can't be installed, the server is all the same.
- The window comes before the server, as that ends with the code for a phone and waits. The first start ties it to the server by itself (below).
- The icon is `tools/Icon.swift`'s, with round corners: Linux masks nothing.
- `lunokod uninstall --delete-chats` deletes what the window keeps too, its ties to other computers among them.

## Updating itself

Android's way (`model/AppUpdate.kt`, `docs/android-release.md`): "0.1.1 is out" in the settings, a button. The rest is `ThisInstaller.kt`:

1. `linux.txt`, a line for each processor, and **`linux.txt.sig`: signed with the key of the server's releases** (Ed25519, its public half is taken by the build from `backend/release.go`). Not signed, or not later: nothing is loaded. Then the sum of the file.
2. The new package's `install` puts it beside this one: the open window's files are never touched.
3. The window closes; **`package/renew`, the old version's, starts the new one**. If that ends with an error within 20 s, the old one is put back and started, and says so in the settings. "Try again" does try again.
4. The versions before are deleted once the new one has worked for a minute.

The first installation has HTTPS and the sum only, as the server's.

## A release

Only with the user's yes, each time. In this order:

1. Java: the latest Temurin 21 into `tools/linux-release.py` (`JAVA`, `SUMS`). `version` in `desktop/build.gradle.kts`, by hand. The privacy policy and the start page (`relay/pages.go`) speak of iPhone, iPad and Mac: add the window.
2. `tools/linux-release.py`: builds into `dist/linux-<version>`, signed. With `--publish`, from main, pushed: `linux-v0.1.0` at GitHub, never as "latest".
3. `"linux": "0.1.0"` into `appsOut` (`relay/about.go`), commit, deploy the relay (its new `/dl` and `install.sh` have to be there too). **That makes it public.**
4. On a clean Linux with a desktop: the one command. The site says what it does: `lunokod task need lunokod-site`.

## The same computer

The window is a device like any other: a key of its own, tied by the usual pairing, seen in Settings, Devices, taken off there. Nothing in the encryption or the tying is weaker for it.

- **It ties itself** at the first start if there's a server here (`direct.json` and the command `lunokod`): `ThisComputer.link()` runs `lunokod pair --no-wait`, as the user would in a terminal, and takes the link from what it prints. `local.sock` still gives a link to nobody on Linux (`docs/devices.md`, What agents can't get).
  In an agent's session that command refuses, so a window started by an agent doesn't tie itself to the real server.
- After "Forget this computer" it doesn't, until "Connect to this computer" is pressed.
- **It talks to it by 127.0.0.1** and the port in `direct.json` (`Here` in `net/Direct.kt`), the first tying too, with the same handshake: works with no network and no relay. The relay is the other way, as everywhere.
- Another computer: digits, a link pasted, or `lunokod-window 'lunokod://pair?…'`. The window asks before it goes over to one from a link.

## What it keeps

`$XDG_STATE_HOME` or `~/.local/state`, in `app.lunokod`, 0700: `computers.json`, the lists, what isn't sent, `keys/<computer>` (0600). No system keyring: it's open to every program of the same user, and a machine may have none.
The server closes `keys` to the agents' sandboxes (`appKeys`, `backend/keys_closed.go`; on Linux by an empty folder over it).

One window at a time (`window.lock`): a second start brings the first to the front through `window.sock` and hands it the link. Java takes a second or two to go, so the one that's closing shuts that door first, and the new one waits for the lock.

Java tells neither of another network nor of the computer's sleep: `Main.kt` looks every 3 s.

## Notifications (hgm-fjah54, Dec 31)

![A question as a notification](linux-notes.png)

No Google, no Apple: the window has its own connection to each tied computer (`system/Listening.kt`) and there `SUB /notes` (`docs/protocol.md`, Over the connection). **What's told is decided by the server, by the same
code as a phone's push** (`backend/notes_open.go`); what came during a break is sent afterwards, ten at most, without questions that are over.

- `system/Notes.kt` shows them by the desktop's own service, `org.freedesktop.Notifications` on the session bus (`system/Bus.kt`; dbus-java, all in Java). None while that very chat or task is before the person's eyes: the window has the focus and that page.
- A later one about the same chat or task takes the last one's place. It goes away once the page is seen, or the question answered elsewhere (the phone, say).
- A press opens the chat, also on another computer. **Buttons** where the desktop has them: the ready answers, Allow and Don't allow, Go on; a field for one's own words only in KDE (`inline-reply`). GNOME has room for three: with more answers than that there are none, a part of them would mislead.
  Answers with words only once the person has agreed to that agent (`docs/android-consent.md`); a permission is none.
- An answer lies in `answers.json` till the computer has it, sent again under the same ID, as on the iPhone (`docs/lock-screen.md`).
- **A press is believed only from the one that shows notifications**: another program of the session could otherwise allow an agent something.
- XFCE takes one away after ten seconds, a question too; the dot at the icon stays. GNOME and KDE keep them in their list.

## Without the window

- **Closed by its cross it goes on**, where there's an icon in the panel or a service for notifications; said once, in a notification. With neither it quits, and so it does on a Mac. Quit: the icon's menu, Settings, "This computer", or Ctrl+Q.
- Back: the icon, a notification, or starting it again (the menu): that's what GNOME has, which has no place for icons.
- `system/PanelIcon.kt`: StatusNotifierItem, with its menu, as KDE, XFCE, Cinnamon and Ubuntu's GNOME have it. A dot while something waits for the person. Java's `SystemTray` knows only the way before it. A panel that begins later, or anew, gets it too.
- **With the system** (`system/AtLogin.kt`): `~/.config/autostart/lunokod.desktop`, `lunokod --hidden`, written once, when the first computer is tied. Switched off in Settings, in the icon's menu or in the desktop's own
  list, it stays off. It starts `…/lunokod/current/lunokod`, so an update changes nothing in it; `install --remove` takes it away. Not for a window with `LUNOKOD_WINDOW`.
- The package's own Java needs `jdk.security.auth` for the session bus: without it there's neither.

## Dictation (hgm-b4bump, Dec 31)

![Dictation](linux-dictation.png)

Android's (`docs/android-dictation.md`), the same code: never a cloud, the model's own text, no hints. What differs is who recognizes:

- **Tied to the server on this very computer** (`Speech.same`, `portHere`): that server does, one model for all devices, any of its models. Nothing leaves the computer, so nobody is asked for a yes, and this isn't one for another computer.
- **Tied to another computer**: the window's own GigaAM v4 (`Giga`, `OwnSpeech`; 251 MB, into the state folder), also with no connection. Or the other computer, after a yes. It wants x86_64 or arm64 and 3 GB of memory (`system/ThisPhone.kt`).
- **The microphone** (`system/Microphone.kt`): `parec` first, so PipeWire and PulseAudio give the one chosen in the desktop's settings; without it Java's sound over ALSA. One that breaks, or is silent for 1.5 s (no pieces at all), is opened anew.
- **Keys**: Ctrl+D begins and stops. Meanwhile Enter sends, Escape stops and the words stay; the cross throws them away.
- Minimized or closed to the icon, the window stops listening and what was said goes into the field, as on the Mac. Another program in front changes nothing.
- Quitting in the middle isn't "too little memory": `OwnSpeech.leaves()` takes the mark `trying` back.
- **The library**: ONNX Runtime 1.23.2 for Java, not newer, as on Android. Its jar has every system's: the build puts the classes into `lib/` and this one's two files into `speech/` (19 MB); `package/lunokod` says where they are. They want glibc 2.27.
- Only on Linux: `HEARS` is false in a window on a Mac or Windows.

## Attachments (hgm-yn3jdv, Dec 31)

![A PDF dropped onto the window](linux-attach.png)

Into a chat's message, a task's comment, a new task: wherever Android has the "plus". `system/AttachPanel.kt`, `system/Taking.kt`; limits, sizes and sending are the shared code's (`docs/android-attach.md`).

- **The plus**: Files, Paste (if the clipboard has files or a picture), Secret. Files are chosen in the desktop's own window, by `xdg-desktop-portal` on the session bus; without a portal it's Java's, which looks like nothing here.
- **Dropped anywhere on the window**, they go to the field of the page on top (`Drops`: the last that came). Nothing is taken under a panel or a question.
- **Ctrl+V** (Shift+Insert): files copied in the file manager, a picture out of a browser or a screenshot; without a click on the field too. A text that brings a picture of itself along (a table's cells) stays a text.
- A folder can't be attached, and that's said. A picture is made small as on Android (1568 points, JPEG), turned as its EXIF says; a transparent one gets a white ground.
- With Ctrl held a Russian layout "types" its letter all the same: `Hears.first` drops what's typed with Ctrl, or a paste leaves an "м".

## Secrets (hgm-7dmx6e, Jan 1)

The screen "Secrets" and the cards are Android's; no password is asked for, a file is saved instead of shared: `docs/android-secrets.md`, In the window for Linux.

## PDF

The pages are shown by the shared `views/PdfPages.kt`; `PdfDoc` in each `system/` draws one: Android's own renderer there, PDFBox here (all in Java; with it jbig2-imageio, for scans). 7 MB more in the package.

## Sites and pages of a project

![A project's page from another computer](linux-site.png)

**In this computer's own browser**: Java has none worth having, and a browser's tools are there at once. A site that has to be started first, or can't be shown, says so in the window (`views/SiteNote.kt`), as on Android.

- A site of this very computer opens at its port, with nothing between.
- Of another one: `SitePipe.stand()` listens here, on 127.0.0.1 and ::1, **at the site's own port** (its links, cookies and sign-ins know that one); if it's taken or under 1024, at another. All goes through the tied, sealed connection, WebSocket too.
  A page that is a file gets a port of its own. The computer still decides what's shown (`docs/site.md`): the project's secrets are 403.
- Other ports the page names (`localhost:NNNN`) are opened too, if they are sites of this project that run.
- A port here is open to all who are signed in on this machine and to any page in the browser.
  So: **only this user's programs** (`Callers`, by `/proc/net/tcp`), others are cut off without a word; and the address asked for has to be `localhost` or `127.0.0.1`, else 403 (a foreign page with a name that leads here).
- The connection goes after a minute without use, so the computer may stop the site; the port stays till the window quits, and the next request connects again. A site that isn't running any more: 502 and words what to do.
- `xdg-open` opens the browser. Without it (a bare machine) nothing opens, and only the log says so.

## A large screen (hgm-89paas, Dec 31)

As the Mac app has it (`docs/mac-ipad.md`), in the shared code: Android has the same `DESK` as `false` and stays as it was. `views/Beside.kt`:

- From 760 dp of width the list stands at the left (310 to 390) and the page beside it; narrower, it's the phone's layout. Making the window narrow and wide again keeps the chat, the typed text and the focus.
- With 940 dp left of the list, the project's tasks are a third column (closed again under 910, so that it doesn't flicker), if it has any.
- **A chat picked in the list takes the place of all that's open; anything else lies over the chat** with a cross (`Pages.aside`, `Leaving`), and Escape, the cross or the mouse's back button returns to the chat. Within such a page the arrow leads back.
- Panels from below are cards in the middle, menus open at the mouse: `Rising`, `Menu` in `system/Hands.kt` of both. A question that must be answered calls `Covers()`: the shortcuts are silent under it.
- Everything pressed goes through `Modifier.tapped(hold, …)` or `Modifier.hold`: a long press on Android, the right button here. A new menu needs nothing more.

### The keys

Enter sends, Shift+Enter (Alt+Enter) is a new line; Ctrl+N, Ctrl+1…9, Ctrl+0 (the general chat), Ctrl+K (the list), Ctrl+F (the chat), Ctrl+D (dictation), Page Up and Down, Escape, `Ctrl+,`, Ctrl+Q, Ctrl+V.
Shown in Settings, Keyboard shortcuts (`ShortcutsRow`).

- `OnKeys` where the thing is; `Hears` in the computer's `Hands.kt` gives a key to the last one that asked. With a Russian layout Java names the letter, not the key: `cyrillic` puts it back, a new shortcut's letter goes there too.
- After Ctrl and a comma Java also says "a comma was typed": `Hears.first` swallows it, or it lands in the field that has just opened.
- Called to the front, the window gives the keys to what's in it (`typedInto`, `Main.kt`): `window.requestFocus()` gives them to its frame, and nothing hears them.
- What's typed while no field has the focus goes into the message (`TypedInto`), as in the Mac app.
- The mouse's back button is X11's 8th and Java's 6th, and Compose passes on five only: it's heard from AWT (`Framed`). 4 and 5 are the wheel pushed sideways.

### Text, the menu of the right button, the wheel

- The whole chat is selectable, across messages (`Selecting`); times and days are left out of what's copied (`DisableSelection`). The right button on a selection: Copy, Reply; beside one: Copy the message.
- Compose's own menu of a text is white and in its own words: turned off (`isNewContextMenuEnabled`), ours is `TextMenu`.
- The message field stays open while one selects: folding, it would move the chat under the mouse.
- Scrollbars are ours (`Scrolls`), drawn on what scrolls; the wheel is Compose's.

### The screen's scale

Java on X11 knows whole scales only, so at 125 or 150 % all would be small. `Scale` in `Frame.kt` takes the desktop's `Xft.dpi` (the settings program, else `xrdb -query`) and adds what Java leaves out to `LocalDensity`; a change is taken up at once.

- `GDK_SCALE=2` with 192 dpi isn't doubled twice.
- The window's place and size are kept (`window` in `window.properties`). Java guesses the desktop's frame before the window is there, and each start made it 8 points smaller: `Framed` asks for the size again after half a second.

## Trying it

Tried Dec 31 on Ubuntu 24.04, arm64, in a virtual machine (multipass) without a real screen (Xvfb, openbox), with `tools/claude-mock.py` as `claude` and a relay in the machine:

- tied by itself to the server there; a message and the answer with its steps; quick answers; files, a picture, usage, tasks, the inbox, settings, devices;
- another server tied by a link and by the digits, through the relay with the direct way closed;
- the server restarted: back in a second; the relay stopped as well: goes on by 127.0.0.1.

280 MB of memory. How to set it up: `docs/linux.md`, Trying it, and

```sh
sudo apt install openjdk-21-jre xvfb openbox xdotool xclip imagemagick libegl1 libgl1
Xvfb :7 -screen 0 1280x1000x24 & DISPLAY=:7 openbox & DISPLAY=:7 LUNOKOD_LOG=1 ~/.local/share/lunokod/lunokod &
DISPLAY=:7 import -window root shot.png; DISPLAY=:7 xdotool mousemove 480 600 click 1     # look, press; Cyrillic is pasted by xclip
```

- **The server's settings are `~/.config/lunokod/config.json`**, not in the state folder: written elsewhere, the relay's address was passed over and only `/etc/hosts` kept it from the real one.
- x86_64, without such a computer (hgm-dvabbq): Ubuntu's userland by `debootstrap --arch=amd64` in the arm64 machine, qemu-user, Xvfb and
  openbox. `install.sh --window` put the package there, the window opened and drew its first screen; nothing was tied. Ubuntu's own
  qemu-user 8.2 crashes in it: take Debian's, 10.0.13.
- The large screen, the same day and in the same way: all of the above with `xdotool`, windows from 340 to 1580 points wide, `Xft.dpi` 120, 144, 168, 192 (`echo 'Xft.dpi: 144' | xrdb -merge`, start again), and `GDK_SCALE=2`.
  In Russian: `JAVA_TOOL_OPTIONS=-Duser.language=ru`; a shortcut on the Russian layout by the key's number, `xdotool key ctrl+59`.
- Not tried: a real x86_64 computer, a real graphics card (drawing was in software), a real scaled screen, the scale changed while the window is open, the keys and the scale on Wayland.

**The package**, Dec 31, the same Ubuntu, with GNOME 46 on Wayland without a screen (the window goes through Xwayland there, Java has no Wayland of its own):
the one command, the menu with the icon, the dock knows the window as ours, `lunokod://` opened by the system in the window that's there; a foreign signature refused, a version that dies at its start taken back, 0.1.1 in place and still tied; an odd home folder; removing. ![The menu](linux-menu.png)

- GNOME: `gnome-shell --headless --wayland --virtual-monitor 1280x960 --unsafe-mode`; then `gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Eval '<js>'`: `Shell.AppSystem.get_default().lookup_app("lunokod.desktop").activate()`
  starts it as the menu does, `Clutter…create_virtual_device` presses (`const Clutter = imports.gi.Clutter` first), `org.gnome.Shell.Screenshot` takes a picture. Its variables (`LUNOKOD_RELAY`, `LUNOKOD_UPDATES=1`, `LANG`) go to the window.
- Releases for a trial: `tools/linux-release.py --trial`, twice with `--version`, in a folder as `download/linux-v0.1.0/`, served by `python3 -m http.server`; the relay with `RELEASES_URL` and `LINUX_OUT=0.1.1`;
  `LUNOKOD_FROM=http://127.0.0.1:… sh relay/install.sh`. The server's own files, with the same trial key: `docs/release.md`, Trying it.

**Notifications and the icon**, Dec 31, the same Ubuntu, the window from the folder and from the package: XFCE (panel, `xfce4-notifyd`) and GNOME 46 without a panel for icons, each in an Xvfb with a bus of its own
(`dbus-daemon --session --fork --print-address`, its address into `DBUS_SESSION_BUS_ADDRESS`; `gnome-shell --x11`).
Tried: a question answered by a button, a permission too, a press that opens the chat, nothing while the chat is open, the menu, `--hidden`, the server restarted. Not tried: KDE and its field for an answer, Cinnamon, a login for real.

- GNOME shows notifications by a program of its own that wants `gjs`; and with `xfce4-notifyd` installed beside it that one may take its place.
- `~/Dev/<project>/claude-mock-now.json` makes the mock begin a turn by itself; it needs its process alive, so write to the chat once first. `pkill -f` of a word in the same `ssh` line kills the line itself: write `[h]egemon`.

**Dictation**, Dec 31, the same Ubuntu with PipeWire, a voice of macOS (`say -v Milena`) played into a pretend microphone:

```sh
pactl load-module module-null-sink sink_name=voice; pactl set-default-source voice.monitor
paplay --device=voice one.wav          # an Audio/Source/Virtual can't be played into: paplay hangs
```

- Tried: both ways with their downloads, the server stopped, `parec` killed in the middle (it goes on; a word at the cut loses its end), no `parec`, no sound service at all (it says so), minimized, quit in the middle, the package with its own Java.
- `LUNOKOD_STATE=/nowhere` makes the server there "another computer" for the window. The models come from the relay in the machine.
- Measured there: a step of 640 ms takes 26 to 43 ms, the window has 760 MB with its own model just loaded, the microphone opens in 60 ms, by ALSA in 280.
- Not tried: a real microphone and a live voice, x86_64, KDE and GNOME, "On the other computer" chosen in the window.

**Attachments, PDF, sites**, Dec 31, the same Ubuntu in Xvfb, the server on the Mac (`tools/site.sh <folder> 18700 none`, its relay led there by `ssh -R`), so the site was another computer's:
files chosen, dropped (`pcmanfm`, `xdotool mousedown` and small moves) and pasted, in a chat and in a task; a PDF of 30 pages; a Vite site in Epiphany with its live reload and a file of 9 MB, a page that is a file, the site stopped, another user of the machine refused.

- Install `xdg-utils` and `xdg-desktop-portal-gtk`; start the window with a session bus and `XDG_CURRENT_DESKTOP=GNOME`.
  While the portal was starting for the first time the window stayed black (Skiko asks it for the theme and waits): once, right after it was installed; started again, it was there at once.
- Not tried: the choosing windows of GNOME and KDE, a drop on Wayland, a site of the same computer, a port that's taken.

## Windows

Not closed off: `OS.Windows` has its folders in `ThisComputer.kt`, Skia has a library for it (`-Pfor=windows-x64`). There's no server for Windows, so there the window would only be for other computers. Never built.
