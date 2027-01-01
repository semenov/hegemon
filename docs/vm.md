# The virtual Mac: installing and connecting tried for real (hgm-rtuu43, Dec 25)

The user: "make some virtual machine on the Mac and run the tests in it, at least installing, connecting clients and so on, so that it's realistic."
A clean macOS 27 on this Mac, made from an image in a minute, thrown away after the checks. No window opens here: its screen is seen, and clicked with a real mouse and keyboard, over VNC on 127.0.0.1.

```sh
tools/vm.sh setup                  # once; done on this Mac since Dec 25
tools/vm.sh test                   # all the parts; or: test terminal | app | server | other | site | renamed | cut. In the background, 13 minutes for all, 2 to 5 a part
tools/vm.sh up                     # in the background: a machine to try things by hand, until `tools/vm.sh down`
tools/vm.sh screen click "Install" ; tools/vm.sh screen shot /tmp/a.png ; tools/vm.sh ssh 'lunokod devices'
```

- **One for everybody**: `test` and `up` hold it by themselves (`lunokod use mac-vm`), a second one waits. Other commands go to the one that's on.
- **What's installed there is this folder's code**, uncommitted changes too: releases 9.0.1, 9.0.2 and 9.0.3 (which dies at every start) with a trial key, through a trial relay on this Mac (`tools/vm/world.sh`). The relay's ports are at the same 127.0.0.1 in the
  machine (by ssh), so a link made there works in this Mac's simulator, which is the phone. Only the part `site` goes to lunokod.semenov.ai: with new keys of its own, no email, and it removes itself.
- For the film (`docs/film.md`) the screen can also be recorded (`tools/vm.sh screen record <file>`) and a text's place asked (`where`); `LUNOKOD_VM_UNSIGNED=1` makes its programs unsigned, without the developer's key.
- The parts and what they check: the top of `tools/vm/checks.sh`. A failed check leaves a picture of the screen and the server's log in `~/.lunokod/vm/shots`, beside those of the main steps: look at them, a text found by its letters says nothing of how it looks.
- **Nothing of the user's goes in**: no keys, no agents' logins, no Apple ID. The agent is `tools/vm/claude.pl`, `claude-mock.py` in Perl: a clean Mac has no Python and no git.
- **When to run it**: after a change to `relay/install.sh`, `setup.go`, `release.go`, `update.go`, the first launch, "This Mac", pairing or devices; and before a release.

## What it takes

- Tart 2.43.0 (openai/tart, was Cirrus Labs'; license FSL: free for anything but a competing product), taken from its GitHub release by its sum, signed and notarized. Not from Homebrew: its `softnet` isn't needed. UTM can't be driven so.
- The image `ghcr.io/cirruslabs/macos-golden-gate-vanilla`: Apple's macOS with a user `admin` (password `admin`) logged in, ssh, no Xcode tools. Its Gatekeeper is off, `new` turns it on. Apple's license allows two such machines at once on a Mac.
- **All of it is in `~/.lunokod/vm`**, 33 GB (the download is 31; 22 minutes on Dec 31, when it was fetched again). `tools/vm.sh remove` deletes it. A machine is a copy-on-write clone: it takes only what it changes, some GB, until it's thrown away.
- 4 processors, 6 GB of memory while it's on (`LUNOKOD_VM_MEMORY`, in MB).
- The server's restart cuts it off with everything in the background; the next run clears what's left. `setup` goes on from where it stopped.

## The screen (`tools/vm/screen.swift`)

- Texts are found by Apple's recognition, on this Mac. `click Remove`: a text that's just that goes before one with it inside; `click "Remove#2"` is the second from the top; `click Restart @ Cancel` the one in line with the lowest "Cancel", so a dialog's button and not the same word behind it. The right button: `right <x>,<y>`; a double click: `double <x>,<y>`. An alert's only button: `key space`, Return doesn't press it there. Beware of the same words in another window: wait for something only the right one says.
- Icons have no text: by place, in pixels of 2880x1800. Our app's window opens at the same place each time: the settings' gear is 927,170.
- A wheel can't be turned over VNC: drag the scroll bar.
- While nothing moves there, Apple's VNC answers a connection once and then keeps quiet: `look` takes a new one. The first recognition after the tool is built anew takes half a minute.

## What it found on its first day

- The QR code of `lunokod pair` was cut at the top in macOS's Terminal as it opens: 120x30 there, 80x24 by default, and the code is 29 lines with text under it. Now it's the last thing printed, and a lower window is asked to be taller (`roomFor`).
- Panels in the Mac app: what was scrolled up showed beside the close button and was cut by it (now `MacPanel`'s cross).
- An agent installed while the server runs isn't there for it until somebody presses "Check again" (`POST /api/agents`): a new chat meanwhile gets a 409.

## What can't be checked there

- The microphone and voice input (it wants 8 GB of memory, and there's no sound), the camera on a QR code (the code is read off the screen, and its link opened in the simulator), notifications by Apple, an Apple ID and iCloud, an Intel Mac, an older macOS (images for 13 to 26 are there: `LUNOKOD_VM_IMAGE`).
- How the app downloaded by others starts: `app` and `other` use a development build, without the quarantine mark. The file of the release is tried by hand (`up`), as for 0.1.2 on Jan 1 (hgm-du97rn):
  - A relay of this folder with `RELEASES_URL` at a folder laid out as GitHub's (`download/mac-v0.1.2/…`, `latest/download`), its two ports in the machine by `ssh -R`; Safari opens `/dl/latest/lunokod-mac.zip`, allows it and unpacks it by itself.
  - `spctl --global-enable` leaves "App Store" only, not a new Mac's "App Store & Known Developers", and refuses it. No command changes that any more: System Settings, Privacy & Security, Allow applications from.
  - Then macOS asks once: "downloaded from the Internet… Apple checked it for malicious software and none was detected", Open.
  - The released app takes only `wss://`: with a server on the trial relay it says "no answer on the local socket". So take `~/.config/lunokod/config.json` away and start the server anew before "Install on this Mac".
- Real agents and their logins.
- Speed and animations: see the user's word in `docs/mac-ipad.md`.
