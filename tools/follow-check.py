#!/usr/bin/env python3
"""How smoothly the chat follows an answer being written (docs/testing.md): starts the simulator's app with -demoAnswer, waits for its
file of frames and says what's in it. tools/follow-check.py <sim> [text|list|code|table|mixed ...] [--before n] [--length n] [--pauses] [--after ms] [--keep <start of the files' names>] [--bundle id]
or, on files kept from before: tools/follow-check.py --file <follow.csv>

frame: the times between frames; main: the main thread's work a frame (a phone at 120 Hz has 8.3 ms). Then the motion while it scrolls:
speed: its median; jerk: how much the speed changes from one frame to the next, the mean by the mean speed (0 is even, 1 and more is
stop and go); still: frames with no motion; leap: the largest step in a frame, in pt; back: steps up again; lag: how far under the
screen's end the chat's end was, the most."""
import csv, os, subprocess, sys, time

def read(path):
    return [{k: float(v) for k, v in r.items()} for r in csv.DictReader(open(path))]

def say(name, rows, keep=None):
    if keep: open(keep, 'w').write(open(name).read())
    pct = lambda a, p: sorted(a)[min(len(a) - 1, int(len(a) * p))]
    gaps = [b['ms'] - a['ms'] for a, b in zip(rows, rows[1:])]
    work = [r['main_ms'] for r in rows[1:]]
    n = len(work)
    # The part where it scrolls while text comes.
    chars = max(r['characters'] for r in rows)
    first = next((i for i, r in enumerate(rows) if r['offset'] > rows[0]['offset'] + 60), 0)
    last = next(i for i, r in enumerate(rows) if r['characters'] >= chars)
    part = rows[first + 30:last]
    out = f"frame median {pct(gaps, .5):.1f} p95 {pct(gaps, .95):.1f} max {max(gaps):.0f}, over 25 ms: {sum(g > 25 for g in gaps)} of {n} | main median {pct(work, .5):.1f} p95 {pct(work, .95):.1f}, last third {pct(work[last * 2 // 3:last], .5):.1f}"
    if len(part) > 60:
        y = [r['shown_offset'] if r['shown_offset'] >= -200 else r['offset'] for r in part]
        v = [(b - a) / max(q['ms'] - p['ms'], 1) * 16.7 for a, b, p, q in zip(y, y[1:], part, part[1:])]
        d = [abs(b - a) for a, b in zip(v, v[1:])]
        mean = sum(v) / len(v)
        steps = [b - a for a, b in zip(y, y[1:])]
        lag = [r['height'] - r['view'] - s for r, s in zip(part, y)]
        out += f" | speed {mean:.2f} pt/16.7ms, jerk {sum(d) / len(d) / max(mean, .01):.2f}, still {100 * sum(abs(s) < .05 for s in steps) / len(steps):.0f}%, leap {max(steps):.1f}, back {sum(s < -.3 for s in steps)}, lag {min(lag):.0f}..{max(lag):.0f}"
    print(out, flush=True)

a = sys.argv[1:]
def opt(name, other):
    if name not in a: return other
    i = a.index(name); v = a[i + 1]; del a[i:i + 2]; return v
one = opt('--file', None)
if one:
    say(one, read(one)); sys.exit()
before, length, bundle, keep = opt('--before', '3'), opt('--length', '6000'), opt('--bundle', 'ai.semenov.hegemon'), opt('--keep', None)
after = opt('--after', '2000')
pauses = '--pauses' in a
if pauses: a.remove('--pauses')
sim, kinds = a[0], a[1:] or ['text', 'list', 'code', 'table', 'mixed']
sh = lambda *c: subprocess.run(['xcrun', 'simctl', *c], capture_output=True, text=True).stdout.strip()
f = sh('get_app_container', sim, bundle, 'data') + '/Documents/follow.csv'
for i, k in enumerate(kinds):
    if os.path.exists(f): os.remove(f)
    sh('launch', '--terminate-running-process', sim, bundle, '-demoAnswer', k, '-demoAnswerBefore', before, '-demoAnswerLength', length, '-demoAnswerPauses', 'YES' if pauses else 'NO', '-demoAnswerAfter', after)
    end = time.time() + 40 + int(length) / 60
    while not os.path.exists(f) and time.time() < end: time.sleep(.5)
    time.sleep(.3)
    print(f"{i + 1}/{len(kinds)} {k}: ", end='')
    if os.path.exists(f): say(f, read(f), keep and f"{keep}-{k}.csv")
    else: print('no file')
