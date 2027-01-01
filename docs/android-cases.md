# Android: the hard cases

What one doesn't see from a fresh iPhone, and what came of trying it (Dec 31, hgm-twn4ts). How to build and start the emulator: `docs/android.md`.

## What we do about each

| Case | What we do | How it's checked |
|---|---|---|
| **Weak and old phones**: slow processor, 3 to 4 GB of memory | blocks and fewer steps, above; nothing heavy on the main thread (decrypting, unpacking, JSON, Markdown); a chat in memory only while it's open | the slowed emulator, `tools/android-probe` as the measure; the user's phone; frame times in a log, as `docs/testing.md` has them |
| **Android ends the app in the background**, often after minutes, and starts it again on the same page as if nothing had been | where one was, the draft and the unsent are on disk at once, not on leaving; the start shows the last known list, then connects | `adb shell am kill`, with "Don't keep activities" on; also in the middle of a sending |
| **The phone turned, folded, the font or theme changed**: Android builds the screen anew | what's on the screen lives outside it (`ViewModel`); the answer goes on growing | UI test that turns the emulator in mid-answer; a foldable's emulator |
| **All sizes**: from 320 dp wide to a tablet; Android 16 ignores a fixed orientation on large screens | one column under 600 dp, two from there, tasks as the third from 1,000; phones both ways up | `adb shell wm size`/`wm density`: 320×640, 412×915, 673×841, 1280×800 |
| **Large system font**, up to 200% | all text in `sp`, no fixed heights, rows break into two lines; the header alone grows to 130% at most | `adb shell settings put system font_scale 2.0`, pictures of each screen, both languages |
| **No Google services** (Huawei since 2019, some Chinese phones, systems without Google) | all works but notifications; the settings and the first question about them say so plainly. The QR scanner is ours, not Google's. A connection held open by a service in the background: only when somebody has such a phone | Android 8's image without Google (`default`), which is here already |
| **Makers that end apps in the background**: [Huawei, Xiaomi, OnePlus, Samsung first](https://dontkillmyapp.com/) | Google's messages of high priority wake the app nonetheless, unless it was stopped by force. The app sees that notes came late (their time against the clock) and only then shows what to switch on this maker's phone. Not beforehand | only on real phones; the user's, whatever it is |
| **Stopped by force** in the settings | [nothing comes until it's opened](https://firebase.blog/posts/2024/07/understand-fcm-delivery-rates/), nobody can change that | `adb shell am force-stop`, then open: all that was missed is there |
| **The network changes** (Wi-Fi to mobile) all the time | `ConnectivityManager` says so: a new connection at once instead of waiting for the old to die; requests with `key` and `client_id` are sent again (`docs/protocol.md`) | `adb shell svc wifi disable` in mid-answer and mid-sending; the emulator's `-netdelay`, `-netspeed` |
| **In the background the process lives on** and would go on receiving | the socket is closed a minute after leaving the screen; an answer that's being dictated or a file being sent finishes first | the server's log: the device is gone |
| **Keyboards**: Gboard, Samsung, SwiftKey, Yandex | no work on the text while it's composed (Android's keyboards hold the last word open, and changing it doubles letters); Return is a new line, the button sends; a picture pasted from the keyboard is an attachment | Gboard on the emulator; the user's own keyboard on their phone |
| **QR by the camera**: cheap cameras, no autofocus | CameraX with ZXing (no Google services); beside it always the digits and the link | the emulator's camera shown a picture (`-camera-back virtualscene`); the user's phone |
| **The clock is wrong** | nothing in the encryption depends on it; times come from the server | the emulator's clock put off by a day |
| **The key is lost** when an app is moved to a new phone by Google's backup | the backup is off for keys (`dataExtractionRules`): a new phone is tied anew. The private key lies encrypted by one from the Keystore (an X25519 key can't be made in it below 13) | `adb shell bmgr backupnow`, restore |
| **16 KB memory pages** (new phones) | only matters for ONNX Runtime, the one thing not in Kotlin; [Play demands it](https://developer.android.com/guide/practices/page-sizes) | Android 16's image here has such pages; the probe ran on it. `zipalign -c -P 16` in the build |

## What came of it

Tried on the emulator with Android 16 and 10, and on the user's Tecno with Android 12. "Mended" says what was wrong.

| Case | What came of it |
|---|---|
| Large letters, 200% on 320 dp, both languages | mended: words stood broken by letters or cut to stumps on the main screen, usage, done tasks, files, changes, the inbox, the chat's buttons and the model's name. What doesn't fit beside now goes below (`Ends`, `PathLine` in `Parts.kt`) |
| Sizes: 320 dp, 412 dp, on its side, a fold (673 dp), a tablet (1280 dp) | all open and hold together, in one column with margins. Two and three columns: step 10 |
| Ended in the background, the screen thrown away, font or theme changed | the page and the draft are there again. Mended: at the start an empty page with "Connecting" was seen before the last list (`Store.looked`, at most 500 ms) |
| Ended under the camera | the photo and the draft are there |
| Stopped by force | opened, it has what was missed |
| Large files | 150 MB came whole with the Wi-Fi off and on in the middle, 203 MB of memory; above 200 MB it's refused with the reason |
| The clock a day behind, three days ahead | connects, sends |
| The network: Wi-Fi off and on, airplane mode, turned meanwhile | connected anew at once, the answer is whole |
| The slowed emulator | writing, the queue, Stop, questions and permissions work |
| Inside a site | alert, question, prompt, a file chosen, a new window (opens in place, "back" returns) |
| TalkBack | every button has a name (`unnamed()` in `tools/android-sizes.py`). Mended: the message field had none. With it on, its frame goes through the main screen and a chat in the right order, and a double tap opens. Its voice wasn't heard: the image has none |
| An answer from the inbox | goes to "Closed" with its outcome at once. The earlier miss was the check's: the button lay under the composer |
| Updating | a signed build over a signed one keeps the tie; another key's file and another version are refused; the texts in both languages |
| Links `https://lunokod.semenov.ai/pair#…` | open the app once Android trusts the relay's `assetlinks.json`. The relay gives that only with a release of the app (404 till then): the page's button does until it's out |
| Android 10 | tasks, the inbox, writing, notifications, files, changes, sites, usage, charts, sizes in both languages work. It has no question about notifications (from 13 on) and no language for each app: the app keeps that itself |
| The real phone | smoothness, keyboard, camera, the chat, files, sites, usage: below |

**The scripts**: `tools/android-sizes.py` (every page at each size, on one sheet), `tools/android-hard.py` (what no other script has), `tools/android-smooth.py` (the real phone's frames). The rest as their files say.

- A list's item partly under the edge "says nothing", a chart's bar is narrower than a finger: both are fine, the script only lists them.
- A tap that misses is more often the script's: below the fold, under the composer (`FOOT`), or a node Android 12 puts at 0,0. Look at `shots/failed.png` before the app.
- `input swipe` doesn't reach TalkBack, `adb emu event mouse` does; `uiautomator dump` switches TalkBack off.
- An emulator with Android 10 starts locked, and `am start -W` waits there for good: `stage()` takes the lock off.
- A file put on the emulator by `adb` isn't in the picker until the media are scanned (`scanned()`).

## On a real phone

The user's Tecno POVA 4 Pro (Android 12, HiOS, 8 GB), Dec 31 (hgm-uxjnrk); how to connect: `docs/mine.md`. It has a PIN: once its screen is off, nothing more can be tapped, so what needs the screen goes first.

- **Two apps.** The signed one is the user's, tied to the real computer: only installed over, never cleared. Everything tried goes into a build of its own beside it: `tools/android.sh gradle :app:assembleDebug -Ptrial` is `app.lunokod.trial`, with data of its own.
  Since Jan 1 the user wants only `app.lunokod` to stay there (the one with the old id is gone): uninstall the trial one right after trying.
- **`tools/android-phone.py <dir>`** with `ANDROID_PHONE=<serial>` and `ANDROID_ADB_SERVER_PORT=5039`, some two and a half minutes: a chat, the model's loading with the app away and ended, a dictation from a file, memory.
  With `ANDROID_PHONE` set the scripts touch only the trial build and none of the system's settings (`tools/android_check.py`).
- **A note to one device**: `lunokod push-test --to "<its name>" [text]`; `LUNOKOD_PUSH_CHAT=<chat>` for where a tap leads. Without `--to` it goes to all of them, the user's iPhone too.
- **A release build's log**: `adb shell setprop log.tag.lunokod DEBUG`, then the app started anew; gone with the phone's restart, or by an empty value.
- `run-as <app> kill` can't see the app's process there, and `am kill` leaves one alone that has a job at work: `am crash`.
- **Notes** came in under a second: with the app away, ended by the system, and swiped out of the recent ones (HiOS doesn't end it by that). A tap on one opened its chat from an app that wasn't running.
- **Asleep**: the screen off for 80 minutes, not charging, adb gone too, the last 17 of them in Doze's deep idle: notes with a sound took 0.7 to 0.9 s, HiOS held none back. Quiet ones wait for Android's next window, up to nine minutes: as meant (normal priority). Not tried: a night.
- HiOS has its own switch for apps that start by themselves, Phone Master, Auto-start Management; the advice under "came late" names it.
- **Over the lock**: the PIN isn't asked for: a debug build started with `--ez overLock true` shows itself over it, as an alarm clock does. HiOS wants its own permission for that once, for the trial build only.
  On Jan 1 it didn't show itself any more, a black screen: what needs no screen runs from the shell then (`app_process` with the APK in `CLASSPATH`).
- **Asleep, it lets the Wi-Fi go for seconds**, and an install breaks off ("closed", "timed out"): `input keyevent WAKEUP` first, three seconds, then the rest. "No route to host" though `ping` works: end our adb server (5039) and connect anew.
- **Lying still with the screen off it dozes** (`dumpsys deviceidle get deep`: IDLE), and Android holds back `SpeechJob`: the model's loading goes on when the phone is moved or the app opened.
- **Locked, don't `am start` the signed app**: HiOS puts a question on the lock screen, whether Lunokod may show itself over it. It's the user's to answer: `input keyevent BACK` closes it.
  What can be seen without the PIN after an update: `dumpsys package` (`firstInstallTime` stays), and a note to this device alone, whose words in `dumpsys notification --noredact` say that its key and tie are whole.
- **Smoothness** (`tools/android-smooth.py`, 90 Hz, a debug build, so the worst case), late frames and ms at 50/90/99%: the main screen 3.5%, 13/18/32; a long chat 2.5%, 14/18/34; an answer that grows 3.4%, 19/24/40; scrolling while it grows 2.1%, 14/19/29.
- **From nothing to the first picture**: 2.6 to 2.7 s in a debug build, the worst case.
- **The keyboard** (the user's own), a short draft and one of several rows, the scanner's question and camera: right.
- **Eight minutes dictated without a stop**: all 99 sentences are there, a step takes 160 to 170 ms from the first to the last, 610 to 680 MB of memory, the battery at 32 to 33 °C (it wasn't charging).
- Not tried: the network changed there (without Wi-Fi adb is gone too), a TalkBack user, a real QR code before its camera.
