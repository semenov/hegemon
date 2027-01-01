# What goes through the relay

The user asked on Dec 24 (hgm-3qj24s) how to spend less: the relay's container had 2.1 GB in and out in 19.5 hours. Measured then:
the real server sent 6.3 MB in a minute of ordinary work (`nettop -P -x -L 1 -p <pid> -J bytes_in,bytes_out`, twice, no root needed), about 370 MB an hour to three apps.

One app's hour of real work (Dec 24, 19:46–20:46, two tasks going; the list, the project's chat and a task's conversation open), played again by `TestTraffic`, packed as on the wire:

| | before | now | an app from before Dec 24, with the new server |
|---|---|---|---|
| the list | 152.3 MB, 1799 × 85 KB | 0.20 MB, 146 × 1.4 KB | 12.4 MB |
| the project's tasks in its open chat | 6.3 MB, 41 × 155 KB | 0.32 MB | 6.3 MB |
| the chats' events | 1.25 MB | 1.25 MB | 1.25 MB |
| the chat whole, when opened | 0.24 MB | 0.24 MB | 0.24 MB |
| all | 160 MB | 2.0 MB | 20 MB |

So it was the list: any change anywhere (each tool of each task) sent all of it, mostly the week's finished tasks (67 KB of the 85 packed).

## How it goes now (`backend/changes.go`, `subscribe.go`; `ListChange`, `RowsChange` in the app)

- The app says `{"changes": true}` in SUB, for the list and for a chat. A server from before ignores it and sends all of it, as it did; an app from before doesn't say it and gets the list and the tasks whole.
- First comes the whole `list` (with `rev`), then `list+`: the rows gone, the new and changed ones with their place, how many there are then, and of the rest (limits, settings, agents...) what changed. No word means "as it was", `"go": null` that Go ended. Nothing changed: nothing is sent, to old apps neither.
- `from` is the `rev` a change follows. The app: older than what it has, it's from a subscription since replaced, dropped; anything else that doesn't fit (or a count that's off), it subscribes again and gets the whole. After a lost connection it always gets the whole list.
- The app puts changes on top of what the Mac last sent (`macList`, `macTodos`), not of what it shows: that has the user's own changes, made at once.
- The list goes at once, then at most every 0.5 s (`listEvery`) while it keeps changing. Answers' text goes every 40 ms as before.
- The server makes the list once for all the apps a change wakes (`listForAll`): 12 ms with 350 tasks, before that for each app (Dec 31). `devices.json` is read from the disk at every request on purpose: 0.03 ms, and a device removed from a terminal is out at once.
- A chat's `todos` event (the project's whole tasks) goes as `todos+` to such an app. Several on their way are one: a catch-up after a lost connection sent each of them.
- After a lost connection the app asks for a chat's events after the last number it has (`after`). They're counted anew in each run of the server, from the time it started (`firstSeq`, `chat.go`; from 0 until Dec 29, hgm-pduhd2: an app
  that had slept through a restart silently lacked the first events of the new run, or all of them). So a number from before a restart never fits, and the chat comes whole. `seq_test.go`
- One SUB at a time on a connection (`subbing`), the old subscription stopped first: its messages can't come after the new one's.

**The projects** (15 KB) aren't in the list: it has only `projects`, a mark of their folders, 56 bytes when it changes, and the app asks for them anew when it's another one (`docs/projects-list.md`, Folders past Lunokod).

A new field in the list: into `listNow`, and in the app into both `ListPush` and `ListChange.Rest`, with `handlePush` for each.

## Watching it

- The log says once an hour what went by kind: `grep "traffic, last hour" ~/Library/Logs/hegemon.log`. Files and pictures sent through the relay's store aren't in it. Scratch servers go through the real relay too.
- `TestTraffic` (its comment says how) plays an hour of a copy of the state folder again, in a pretend time, in 10 s. Copy only `chats rooms tasks todos` and the `*.json` of limits, models, agents and settings, into a `mktemp -d`; delete it after. Never start a server on such a copy: it would go on with the user's tasks.
- `-demoCheckList YES` (Debug): 1.5 s after each change the app asks for the whole and writes in `probe.log` whether it had the same ("list check", "tasks check"). One APART right at a server's restart is no error: the new server's list is compared with the old one's.

Each computer that isn't on the screen (`docs/devices.md`, Several computers) costs a connection and one `GET version` as the app opens, and one every 5 s while the menu with the computers is open.

Left as it is: what `GET /api/projects` (15 KB) and `models` weigh on each connect, the check every 15 s (`GET version`, some 60 KB an hour), and sending to an app in the background (little now, and iOS closes it soon). ~~A direct connection of the phone and the Mac: put off.~~ In one network it's there since Dec 31 (`docs/devices.md`, Directly), by a plain WebSocket and not WebRTC; nothing of it goes through the relay or into the hourly line of the log.

## One device on a bad network (hgm-3rzpf8, Dec 25)

A phone in a train held up the iPad and the Mac app for up to 30 s a frame: the relay wrote to it inside the loop that reads the Mac.

- **The relay** (`relay/phone.go`): a queue and a writing goroutine for each phone. Frames can't be left out (the encryption counts them), so one with 16 MB waiting is disconnected, comes back by itself and asks for what's new, as after
  any break; what all of them hold is counted with the rest of the relay's memory (`docs/devices.md`, The relay's memory), and over that limit the one with much waiting for long goes. What the Mac says before it closes a channel ("not paired") still arrives.
- **The server** (`backend/relay.go`): the loop that reads the relay never writes by itself (`later`) and doesn't take `pc.mu`, which is held during a write. Keep it so.
- What the Mac sends still goes through one connection: on a slow network *of the Mac's* the devices share it.
- Tests: `TestSlowPhone` (fails on the relay before), `TestLastWords`, `TestAllBehind`; `TestSlowUplink`.

## The size of a frame

The relay takes 4 MB a message; a longer one ends the computer's whole connection, all devices with it. So (hgm-fntjvx, Dec 29; `backend/frame.go`):

- What's a part of a chat (the snapshot, `earlier`, a task's `session`) goes through `fitFrame`: cut from its beginning until it's 3.5 MB at most **as it goes to this device**, packed if the device takes that, and 6 MB before packing (but that one not below 20 items). Small pictures in base64 hardly pack, so the size before packing says nothing. It's packed for the measure only when it's over 3.5 MB plain.
- `macMux.send` doesn't send what's over 4 MB and writes "... is too big, not sent" into the log; it looks before sealing, since sealing counts the messages and the next one wouldn't open. A request is answered 413 instead. Events a device missed that are too big together are replaced by the chat whole (`subscriber.afresh`).

A site's bytes (`docs/site.md`) go in pieces of 32 KB over a connection of their own, 256 KB of a stream on the way at most: neither the frame's size nor the chats feel a big file. Base64's extra quarter goes in packing: where Go's `BestSpeed` finds nothing (pictures, archives), `packMessage` packs by letters alone (`HuffmanOnly`).
This holds for all messages, pictures in chats too.

## Pictures of questions (hgm-xnf3jq, Dec 31)

The small ones, 20 to 120 KB each, once for a device: the app keeps them by number while it runs. The whole one only when it's opened large, or stands alone. With a notification one goes besides, 600 KB at most, for each iPhone and iPad.

## Pictures of messages (hgm-w2fdm4, Jan 1)

The chat has only `thumb` in it, some 5 KB. The one of 800 px that's shown over it, 40 to 120 KB, is asked for when it comes on the screen: once for an iPhone or an Android phone, which keep it, and once for each opening of the page in a browser.
The computer makes it at each request and keeps none (`chatImage`): the folder with pictures is large as it is.
