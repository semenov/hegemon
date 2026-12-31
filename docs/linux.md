# The server on Linux (hgm-vspeck, Dec 24)

What the user asked for: "let's do the Linux server", one that is really used, as on the Mac. All of it is in `backend/platform_linux.go`; what each function is for: `platform.go`.
Installing with one command from the internet is in `docs/release.md`. Not in it, by the user's word, to come apart: several computers in one app, dictation there (it's there since Dec 31, `docs/dictation.md`, On the computer), signing the agents in from the phone.

## Putting it on a machine

Needed there: x86_64 or arm64, systemd (Ubuntu 20.04+, Debian 10+ for Claude Code), ssh, git. No Go, no sources. 4 GB of memory, by Claude Code's own page.

1. On the Mac, in the project: `make linux HOST=me@server`. It builds `dist/hegemon-linux-amd64` and `-arm64` (static, about 10 MB) and puts the right one there as `~/.local/bin/hegemon`. Without `HOST` it only builds.
   As the ordinary user the work is to be done by, not root.
2. There: `~/.local/bin/hegemon install`. It asks for the email, waits for the button behind the letter's link, prints the QR code and the digits.
3. Install at least one agent and sign it in (below).
4. In the app: Connect, the code. Projects are in `~/Dev` (`projects_dir` in `~/.config/hegemon/config.json`, read at the start).
5. If wanted: `sudo apt install bubblewrap` (below).

An update is step 1 again: the server goes over to the new file by itself, in ten minutes at most (`docs/restart.md`), as on the Mac.
By hand: `systemctl --user status hegemon`, the log `~/.local/state/hegemon.log`, the state `~/.local/state/hegemon`. `hegemon uninstall` removes the service, and the program if it's a released one (`docs/release.md`); the lingering stays, other things of the user's may live by it.
  With `--delete-chats` the trash folder below stays: what's in it are projects.

## The service

A unit of the user's own systemd, `~/.config/systemd/user/hegemon.service`; no root. Why each line:

- **Lingering** (`loginctl enable-linger`, `install` does it): the user's systemd starts with the computer and outlives the last logout. Where it isn't allowed without a password, `install` prints the `sudo` command and goes on.
- **`KillMode=process`**: systemd ends only the server, as launchd does. With the default everything in the unit's group dies with it, whatever session it's in: the reviver, a copy of a project being made, a dev server
  an agent left running. The server ends its agents itself (`shutdown.go`). At a reboot everything ends all the same.
- **`OOMPolicy=continue`**: by default, when the kernel kills one process for want of memory (an agent's build), systemd stops the whole service.
- **`Restart=always`, `RestartSec=1`, `StartLimitIntervalSec=0`**: started again after any end, however often. **`TasksMax=infinity`**: agents' builds make many processes. **`Type=exec`**: `install` hears it if the file can't be run.
- PATH is the installing shell's, as on the Mac: an agent's program is found in its usual places all the same (`programAt`), node and the like installed later somewhere unusual only after `hegemon install` again.
- `ownService` goes by the process's cgroup and the unit's MainPID: what a chat runs is in the same cgroup, but isn't the main process. A unit of the whole system (`/etc/systemd/system`) isn't recognised: it works, but doesn't restart by itself onto a new version.
- `systemctl --user` needs `XDG_RUNTIME_DIR`, which `su` doesn't give (`su me` even leaves the caller's): `userctl` sets it, `runtimeDir` takes only a folder of this user's.
- **After `su - me` or `sudo -u me -i`** the user has no systemd of their own, unless they linger or are logged in elsewhere too. `serviceReady` finds that out before anything is put on the disk, and the text says what to do: sign in over ssh, or `sudo loginctl enable-linger me`, and run the command again.
  `uninstall` works there too: no systemd of the user's means no service running, so the unit and its link are simply deleted. 0.1.0 has neither: it leaves the program and the unit, and its `uninstall` fails there; the newer command, or `uninstall` over ssh, clears that up.
- No systemd (Alpine, a container, WSL with it off): `install` says to start `hegemon serve` some other way, then `hegemon login` and `hegemon pair`.

## Deleting a project

With a desktop (a Trash is there already, or a session in `/usr/share/xsessions`, `wayland-sessions`) it goes to freedesktop's Trash, `~/.local/share/Trash`, with the note to restore it by. Without one, to `~/.local/state/hegemon/trash/<name>-<time>`: nobody
would find it in a Trash with no window to it. **Nothing empties that folder**; the app says so before deleting (`trash` in the folder's info). From another disk it's copied whole first, then removed (`mv`).

## Pictures

HEIC, TIFF, BMP and what's over 2.5 MB become JPEG in our program itself, nothing to install: `github.com/gen2brain/h265` (HEIC; pure Go, MIT) and `golang.org/x/image`. They're linked into the Linux build only.
- HEIC needs `AutoRotate`, or photos lie on their side: `testdata/sideways.heic` is from macOS. JPEG and TIFF are turned by EXIF. The colours' profile (Display P3) goes along.
- It runs as a process of its own (`/proc/self/exe convert-picture`, caught in `init`): a broken file can bring down only that. One at a time; 120 million pixels at most. A 12-megapixel photo: 0.2 s, 200 MB; 36 megapixels: 0.6 s, 450 MB.
- Not read: TIFF with JPEG inside, RAW, AVIF. The library says HEVC is covered by patents: a thing to think of before giving the build out widely.

## Bubblewrap: tasks that change nothing

With bubblewrap such a task runs beside the others, the project's folder and the copies mounted read-only for it, the rest of the system as it is, but for the computer's keys: the state folder is an empty one there with all but those mounted back (`docs/devices.md`, What agents can't get). Without it they take turns, as before; `install` and the log say why. It's tried once at the server's start: after installing it, wait for the next restart (or
`systemctl --user restart hegemon`, which cuts off what's at work and goes on with it).

- `sudo apt install bubblewrap` is enough on Debian and others. **Ubuntu since 24.04** forbids programs their own namespaces ("setting up uid map: Permission denied"). To allow it to bubblewrap alone:

  ```sh
  sudo tee /etc/apparmor.d/bwrap >/dev/null <<'X'
  abi <abi/4.0>,
  include <tunables/global>

  profile bwrap /usr/bin/bwrap flags=(unconfined) {
    userns,
  }
  X
  sudo apparmor_parser -r /etc/apparmor.d/bwrap
  ```

  It gives any program of the machine's users what they had on Ubuntu 22.04. The server doesn't do that by itself, and it isn't asked for at installation: the owner's choice.
- Landlock, which needs nothing installed, doesn't do: it can only allow folders with all that's in them, so the project can't be closed while new files right in the home folder (Claude Code makes `~/.claude.json.tmp…`) stay possible.
- `sudo` doesn't work inside: such a task can't get round it that way.

## Not falling asleep

While tasks are being done, `systemd-inhibit --what=idle:sleep`. The system allows that only to a user at the screen, which is a laptop's case; else `idle` alone; a server needs neither. A closed lid still puts it to sleep, as on the Mac.
Our choice: while it holds, "Suspend" in the menu may ask for a password or refuse. It's let go when the server ends, however it ends (its input closes).

## Signing the agents in, without a browser there

Over ssh, by the same user. All show an address to open on any device; the agents' screen in the app gives these commands when the computer is Linux. **How each begins was seen on Ubuntu 24.04 on Dec 24, nobody was signed in**: the end is by their help and pages.

| | Command | Then | Where the login is kept |
|---|---|---|---|
| Claude Code 2.1.358 | `claude auth login` | open the link, sign in, paste the code from the page into the terminal | `~/.claude/.credentials.json` |
| Codex 0.180.0 | `codex login --device-auth` | open auth.openai.com/codex/device and type the code shown, 15 minutes. By OpenAI's page, sign-in by a code has to be allowed first in ChatGPT's security settings (in a workspace by its admin) | `~/.codex/auth.json` (or the keyring, `cli_auth_credentials_store`) |
| OpenCode 2.6.7 | `opencode auth login opencode`, there "OpenCode account" for the Go subscription, or "API key" | open the link with its code | OpenCode's own database, `~/.local/share/opencode/opencode.db` |
| Antigravity 1.6.4 | `agy login --no-browser` | open the link, sign in with Google, paste the code | see below |

- Claude, a second way: `claude setup-token` gives a token for a year, printed and kept nowhere, to be put into `CLAUDE_CODE_OAUTH_TOKEN`. Not offered: the server's environment would have to have it, and whether limits show with it isn't known.
- With keys paid by use: `printenv OPENAI_API_KEY | codex login --with-api-key`; `~/.openrouter_token` for OpenCode, as on the Mac.
- **Antigravity's keyring**: it keeps the login in the system's keyring, and in a file where there's none, over ssh, or without D-Bus. That's from the texts in its program, not its documentation. If it asks to sign in again and again, it's this: signed in over ssh (a file), then run by the service (D-Bus is there).
- PATH: Claude Code, Codex and `agy` go to `~/.local/bin`, OpenCode to `~/.opencode/bin`; the server looks there itself.

## On a server that others use too (hgm-mr2buf, Dec 24)

Hegemon has run on such a server of the user's since Dec 24, with their yes (which one, and how a new version gets there: `docs/mine.md`). The simulator connects through the real relay.
Checked there on Haiku (Dec 25): a chat with a commit, a task with the service restarted in its middle (it went on and finished), a new build put there during an answer (it waited for the end, then went over in a second).
What was learned of our server on the way:

- An ordinary user without any rights reaches more than one thinks: Postgres by its address in Docker's network, all that listens on 127.0.0.1. So a firewall for that user alone (nftables, `meta skuid`), without which their systemd doesn't start.
- The program may be root's, `/usr/local/bin/hegemon`: `hegemon install` and going over to a new version work the same, and an agent can't replace it. `make linux HOST=...` isn't used then.
- The server works with `NoNewPrivileges`, `ProtectProc=invisible`, a `/tmp` of its own and limits, put on `user@<uid>.service` and `user-<uid>.slice`. An agent that takes too much memory is killed alone, the server stays.
- Signing Claude in from the phone, without a terminal: `claude auth login --claudeai` under `script`, its input a fifo (`exec 3<>in`), as a unit of the user's (`systemd-run --user`), so that it waits as long as needed. The link goes to the user, the code comes back
  as a secret (`hegemon secret run CLAUDE_CODE -- ...` into the fifo, then `\r` separately). The code worked some minutes after it was given out.
- `su` and `sudo -u` land outside those limits. Inside: `systemd-run --user --machine=<user>@.host --pty bash` as root, no ssh key needed.

## How much memory there is

For what's heavy (`docs/projects-list.md`, Room on the computer; `memoryAt` in `platform_linux.go`): `MemAvailable`, or less where this process may only have so much, in a container or by its service's limit. Every cgroup above it is looked at, version 2 (`memory.max`, `memory.current`) and 1 (`memory.limit_in_bytes`), files kept in memory counted as free. "The system complains": over 10% of the last ten seconds everything stood waiting for memory (`/proc/pressure/memory`, `full`). `TestMemoryAt`.

## Trying it

- `tools/test-linux.sh`: the tests in a container, no systemd, no bubblewrap.
- **A virtual machine** for the rest. Lima needs no installing: its release from GitHub unpacked into a scratch folder, `LIMA_HOME` in another, `limactl start --vm-type=vz --mount-none --containerd=none <template ubuntu-24.04>`; then a new user with an ssh key, as a person would have.
  Ports the machine listens on at 127.0.0.1 are the Mac's too, so a relay **inside** it (`relay/`, built for Linux, `MAIL_FILE`) is reached by both the server and the simulator at one address. The Mac's own ports aren't reached from there so simply.
- **Write the relay's address into `config.json` before the first `hegemon install`**, and put `127.0.0.1 hegemon.semenov.ai` into the machine's `/etc/hosts`: without the config it goes to the real relay and asks it for a real letter (it happened once on Dec 24; the letter didn't go).
- A machine where the user has never logged in (`useradd`, then `su - me -c`) shows what happens without a systemd of theirs; back to that: `loginctl disable-linger me; loginctl terminate-user me`, wait until `/run/user/<uid>` is gone.
- `tools/claude-mock.py` as `~/.local/bin/claude`: a stand-in that does the steps in the message, no login.
- **multipass** (it's on this Mac) does too: `--cloud-init` with the users and their ssh keys, for `multipass exec` from an agent's session says "No route to host" (macOS lets only Apple's own programs into the local network there; ssh goes).
- Checked so on Ubuntu 24.04 (arm64), Dec 24: installing over ssh, the email, the code; a first project and its answer; a new version put there during an answer; a reboot in the middle of a task; what's killed and started again; a task under bubblewrap; the app from the simulator.
