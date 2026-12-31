# How fast, and what it takes

hgm-5r58pg, Dec 31: the start, a long chat, scrolling, memory, the processor and the disk, measured before and after. Traffic: `docs/traffic.md`; scrolling and answers by the frame: `docs/chat-ui.md`, `docs/testing.md`.

## To measure

- `python3 tools/process-cost.py <pid> [seconds]`: a process from outside, the real ones too (only looks). `nettop` doesn't see 127.0.0.1.
- The stand, as large as the largest real one: a chat of 11,000 items with code, tables and pictures, 70 chats, 760 tasks. `<dir>` in `$HEGEMON_TMP` wants `relayd` (`relay/`) and the server,
  built with `../tools/go.sh build -tags pprof` (`backend/pprof.go`: profiles, never in what's installed).
- `python3 -u tools/speed-server.py <dir> <port> <server's name> <tasks> [seconds] [profile]`: the server with an app that looks at it. The first run settles for 4 minutes, then 70 s each. Then
  `tools/go.sh tool pprof -top -cum <dir>/<name>-<tasks>.cpu`. `STAGE_QUIET=1`: the tasks are at work and say nothing.
- `... hold` in place of the seconds leaves it standing. The app: `xcodebuild ... -derivedDataPath build/speed ARCHS=arm64 SWIFT_OPTIMIZATION_LEVEL=-O`, installed, paired by
  `simctl launch <sim> ai.semenov.hegemon -quietPush YES -directAsked YES -pairLink "$(cat <dir>/link.txt)"` (a link is for one use), then `python3 -u tools/speed-app.py <sim> <dir> [start] [chat] [scroll] [idle] [memory]`.
- Other tasks load this Mac up to 200 processes at a time, and one pair of runs then says anything: a run gave the list 9% where the next three gave 13 to 15. Take before and after in turns, twice, and look at the processor's time beside the clock's.
- In the simulator only the comparison means something; a phone's battery and its 120 Hz are to be seen on a phone alone.

## Found and changed

- **The watch over commands' output** (`backend/runaway.go`): every 2 s, for each chat at work, it went through all of Claude Code's folders in `/tmp/claude-<uid>`, 690 of them. That was two thirds of what the server did. `sessionOutputs` keeps where a session's folder is.
- **Previews** (`clip`): each made runes of the whole text to take its first 200, for 760 tasks at each change of the list.
- **An agent's mail folder** (`backend/codex_tasks.go`) was listed 10 times a second; now only its time is asked.
- **Dates** (`Coding.quick`): the system's ISO 8601 formatter was nine tenths of reading a chat, on the main thread. Our own reads exactly the server's form, the rest is left to the formatter (`DateTests`).
- **A chat opens with 60 rows laid out**, not 120 (`ChatView.opening`): the rows are the rest of the opening, and each change after it goes through all of them. "Show earlier" adds 120 as before.
- **The beacon** (`Pulse` in Theme.swift) is Core Animation's: by SwiftUI's `TimelineView(.animation)` the app drew each frame for as long as anything was at work.

| | before | after |
|---|---|---|
| server, ten tasks at work: processor | 20.6% | 3.9% |
| server at rest, an app looking: processor, memory | 0.44%, 204 MB | 0.21%, 193 MB |
| the long chat, from its data to the screen | 1.5 to 1.9 s | 0.8 to 1.0 s |
| memory with it open | 240 to 260 MB | 140 to 155 MB |
| an answer being written: frames over 25 ms; main thread a frame | 9 to 10%; 9 ms | 2%; 6 ms |
| 600 rows laid out, scrolling: main thread | 35 to 59% | 19% |
| the list on the screen, tasks at work in silence: processor | 3.8 to 4.4% | 0.1% |
| the same, tasks writing four steps a second | 14 to 16% | 13 to 15% |
| start to the list | 1.5 s | the same |
| "Show earlier", 120 rows more | 1.2 to 2.0 s | the same |
| the server's word: list, chat, earlier, search | 67, 142, 62, 26 ms | 37, 103, 44, 21 ms |

The real server before, only looked at, some five tasks: 10 to 15% of a processor, 205 to 224 MB, 0.7 to 2.9 MB written a minute.

## Left as it is, and why

- The start: the server's list is there 50 ms after the connection, the rest is loading the app and SwiftUI's first layout.
- "Show earlier" over all of a chat grows by the page, 1.2 to 2 s in the simulator: the stack isn't lazy on purpose (`docs/testing.md`).
- The list with tasks that write steps: each step changes the "Activity" row, and SwiftUI fades one text into the other. On the stand it's four steps a second, really one in minutes.
- `GET /api/version` every 15 s while the app is on the screen: finds a connection that died. In the background the app closes it all and iOS suspends it.
- The disk: about 44 small additions a minute for each task at work, 10 KB each: that's what a crash would lose. At rest nothing is written.
