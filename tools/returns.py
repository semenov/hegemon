#!/usr/bin/env python3
"""How soon the app is connected again, from its own log: tools/returns.py <probe.log>  (docs/bad-network.md, Measured; docs/testing.md has how to copy it
off the phone). Two tables: the app's returns to the screen, by how long it was away, and losses while it was open. Seconds."""
import re, sys

rows, day, last, date = [], 0, 0, ""
for line in open(sys.argv[1], errors="replace"):
    if m := re.match(r"day: (.*)", line): date = m[1]
    if m := re.match(r"(\d\d):(\d\d):(\d\d\.\d+)  (.*)", line):
        t = int(m[1]) * 3600 + int(m[2]) * 60 + float(m[3])
        if t < last - 3600: day += 1  # the older lines have no date
        last = t
        rows.append((day * 86400 + t, (date + " " + line[:12]).strip(), m[4]))

def table(name, xs):
    if xs:
        a = sorted(x[0] for x in xs)
        at = lambda q: a[min(len(a) - 1, int(len(a) * q))]
        print(f"{name:28}{len(a):5}{at(.5):8.2f}{at(.9):8.2f}{a[-1]:8.2f}")

back, losses, left, shown, lost, front = [], [], None, None, None, False
for t, at, s in rows:
    on = s.startswith("connected to")
    if s.startswith("app: foreground"):
        shown, left, lost, front = (t, t - left if left else None), None, None, True
    elif s.startswith("app: background"): left, shown, lost, front = t, None, None, False
    elif s.startswith("connection closed"):
        if shown and t - shown[0] > 2: shown = None  # it was there all along till now
        if front and not shown: lost = lost or (t, at)
    elif on:
        if shown: back.append((t - shown[0], at, shown[1])); shown = None
        if lost: losses.append((t - lost[0], lost[1])); lost = None
print(f"{'':28}{'times':>5}{'half':>8}{'9 of 10':>8}{'worst':>8}")
table("back on the screen", back)
for a, b, name in ((0, 60, "under a minute"), (60, 600, "1 to 10 minutes"), (600, 3600, "10 to 60 minutes"), (3600, 1e9, "over an hour")):
    table("  away " + name, [x for x in back if x[2] is not None and a <= x[2] < b])
table("  a new start, or unknown", [x for x in back if x[2] is None])
table("lost while open", losses)
print("the slowest:", "; ".join(f"{x[0]:.1f} at {x[1]}" for x in sorted(back + losses, reverse=True, key=lambda x: x[0])[:8]))
for why in ("started", "back after", "connection again"):  # since Jan 1 the app says itself when the list and the chats are asked for anew
    table("itself: " + why, [(float(m[1]),) for _, _, s in rows if s.startswith(why) and (m := re.search(r"on in ([\d.]+) s", s))])
