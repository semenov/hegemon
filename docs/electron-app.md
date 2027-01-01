# Lunokod on Electron, for comparing (hgm-jfn4u5, Jan 2)

The user doesn't use Linux or Windows with a screen, so a window there is hard for them to try. They asked for the browser's page in Electron on the Mac, to use it beside the window on Compose (`docs/linux-app.md`)
and **keep one of the two**; Linux and Windows are made of that one right after. Until they choose: nothing published, nothing thrown out of either. ![Both](electron-compose.png)

| | Lunokod Electron | Lunokod Compose |
|---|---|---|
| Made of | `web/`, the page for other devices | `android/shared`, `android/desktop` |
| Built by | `node electron/build.mjs` | `tools/compose-mac.py` |
| Id, its things | `app.lunokod.electron`, `~/Library/Application Support/app.lunokod.electron` | `app.lunokod.compose`, `~/.lunokod/linux-look` |
| Size | 253 MB | 179 MB |
| Window on the screen, tied, five starts | 0.37 to 0.52 s | 1.3 to 1.5 s |
| Memory, all processes, a chat open | 180 MB in 4 processes; 420 more for seconds while it draws much | 670 MB (385 with the list alone) |
| Way to the computer | always the relay | 127.0.0.1 or the relay |

Measured Jan 2 on the user's Mac with a scratch server, at a load of 16 to 20. Lacking on a Mac: Compose has no dictation, notifications or menu there (all three are there on Linux); Electron has no direct way, no `lunokod://`.

## What it's made of

- `electron/src/main.js`: the window, one instance, its place (`window.json`), the number on the icon from the page's title, permissions, links outward. Closing hides it on a Mac, Cmd+Q quits.
- `electron/src/page.js`: **the page lies in the app** and is served at `app://lunokod` with the headers and the policy of `web/host/nginx.conf`, read from there at the build. Never loaded from the net. That address holds the key: changed, it unties everybody.
- The page isn't copied: `build.mjs` builds it from `web/` by `tools/web-host.sh`. What it does otherwise in the app goes by `web/src/shell.ts` (`shell`): the words, the device's name, notifications on from the start, the menu's words.
- The relay lets in one page by its `Origin`, and apps, which have none. The main process takes the `Origin` off and answers CORS itself, so neither the relay nor the server was changed.
- `electron/src/menu.js`: the menu in the page's language. Its items press what the page has (`press`), so there is one set of shortcuts, the page's.

## Safety

- The page has no Node: `sandbox`, `contextIsolation`, no `nodeIntegration`, `webSecurity`. The preload gives it two calls, `lunokodShell.menu` and `.front`, both checked for who calls.
- The net: the relay and nothing else, for all that runs in the app. Permissions: microphone, notifications, clipboard, wake lock, storage; the rest is refused. Only `https`, `http` and `mailto` go outward, to the system's browser.
- Fuses: no `ELECTRON_RUN_AS_NODE`, no `NODE_OPTIONS`, no `--inspect`, only from the asar, its sum checked. A build that isn't a trial doesn't start with `--remote-debugging-port` and the like.
- **The device's key** can't be exported by the page (`CryptoKey` in IndexedDB); on the disk it's readable by the user's own programs, as the Mac app's `keys` are. The folder is 0700 and closed to the agents' sandboxes (`windowKeys`, `backend/keys_closed.go`).
- Electron carries a whole Chromium: with each of its security releases (every two weeks or so) the app has to be rebuilt and given out. That's the price of this way.

## Building and trying

```sh
cd web && npm ci; cd ../electron && npm ci; cd ..
node electron/build.mjs                                # electron/build/Lunokod Electron.app, 21 s
node electron/build.mjs --trial ws://127.0.0.1:18671 <folder>   # a scratch relay; its things in LUNOKOD_ELECTRON
tools/compose-mac.py                                   # android/desktop/build/mac/Lunokod Compose.app
```

- A trial may be looked into: `--remote-debugging-port=<port>` the page, `--inspect=127.0.0.1:<port>` the main process (CDP; `BrowserWindow.getAllWindows()` and the menu are there).
- Both are signed "Apple Development", for this Mac only. Installed: `ditto` into `/Applications`. Neither registers `lunokod://`.
- "Lunokod Compose" has `LUNOKOD_WINDOW` and `LUNOKOD_STATE=/nowhere` in its `Info.plist`: so the user's tie of Jan 2 stays, and it doesn't tie itself to the server here. Started while another window has that folder, it brings that one to the front and quits.
- A picture of Compose without the system's permission: a small Java program with the app's jars that calls `MainKt.main` and then `SkiaLayer.screenshot()`.
- Tried in a trial: tying by digits, a message, a PDF there and back, dictation (a recorded voice in place of the microphone, the real model on the computer), links, the menu, closing and back, the number, a note's press (`Notification` replaced).
- Not tried: a live microphone, the system's own notification, keys pressed by hand, dragging a file by hand.

## What Linux and Windows will need

| | Electron | Compose |
|---|---|---|
| Linux, building | the same script with `platform: "linux"`, from the Mac; the package and its installer as the window has now | done: `tools/linux-release.py` |
| Linux, signing | our own key, as now | done |
| Linux, updating | `ThisInstaller.kt`'s way written anew in the main process | done |
| Windows, building | the same script, `win32`; the icon wants an `.ico` | a JRE and Skiko for Windows, `system/` for Windows (tray, notifications, sound), jpackage **on a Windows** |
| Windows, signing | a certificate that costs money each year, or SmartScreen warns | the same |
| Windows, updating | Squirrel or an installer of our own | an installer of our own |
| Giving out for a Mac | not needed: there's the Mac app. Otherwise Developer ID and notarizing | the same |

Both need the server on Windows, or only work with another computer's. On Linux Electron's sandbox wants user namespaces: Ubuntu 24.04 closes them to programs outside of packages without an AppArmor profile, so installing may need root once.

## After the choice

Delete the other one's app, its builder and its line in `windowKeys`. Compose chosen: also `electron/`, `web/src/shell.ts` and where it's used. Electron chosen: `tools/compose-mac.py`; then what `docs/linux-app.md` has to be given over.
