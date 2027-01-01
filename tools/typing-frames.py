#!/usr/bin/env python3
"""What moves while a dictation is typed out, from a recording of the screen (tools/android-typing.py): python with numpy, and ffmpeg.
  tools/typing-frames.py <video.mp4> [seconds to skip]
Prints how many times letters that were there went dim again while the box stood still, and each gliding, frame by frame: of the box's top, and once it's full, of the text in it."""
import subprocess, sys
import numpy as np
v = sys.argv[1]; skip = sys.argv[2] if len(sys.argv) > 2 else '3'
W, H = 540, 1200 # half of the screen
raw = subprocess.Popen(['ffmpeg', '-v', 'quiet', '-ss', skip, '-i', v, '-vf', f'scale={W}:{H}', '-fps_mode', 'passthrough', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-'], stdout=subprocess.PIPE)
times = [float(x) for x in subprocess.run(['ffprobe', '-v', 'error', '-select_streams', 'v:0', '-show_entries', 'packet=pts_time', '-of', 'csv=p=0', v], capture_output=True, text=True).stdout.replace(',', '').split()]
times = sorted(t for t in times if t >= float(skip)); before = None; tops = []; dims = []; slides = []; n = 0
while len(b := raw.stdout.read(W * H * 3)) == W * H * 3:
    f = np.frombuffer(b, np.uint8).reshape(H, W, 3).astype(np.int16); g = f.mean(2)
    # The box: its surface is a bit lighter than the ground, at a column where nothing is written; from the bottom up to its top edge
    col = g[:, 28]; y = H - 60
    while y > 0 and col[y] < 24: y -= 1
    while y > 0 and col[y] >= 24: y -= 1
    text = g[y + 12: H - 135, 34: W - 24]
    if before is not None and before[0] == y and before[1].shape == text.shape:
        # Once the box is full its text moves: by how much is seen from its rows of light
        a, b = before[1].sum(1), text.sum(1); by = min(range(-8, 13), key=lambda d: np.abs(a[12 + d: len(a) - 20 + d] - b[12: len(b) - 20]).mean() + abs(d) * 0.01); slides.append(by)
        was, now = (before[1], text) if not by else (before[1][max(0, by): len(a) + min(0, by)], text[max(0, -by): len(a) - max(0, by)])
        dims.append((int(((was > 110) & (now < was - 50)).sum()) if not by else 0, n))
    else: slides.append(0)
    tops.append(y); before = (y, text); n += 1
tops = np.array(tops); step = np.diff(tops); at = lambda i: f'{times[min(i, len(times) - 1)]:.2f}'
moved = np.append(0, step) != 0; moved |= np.array(slides) != 0 # a glide by a pixel looks like letters gone dim
gone = [(d, i) for d, i in dims if d > 12 and not moved[max(0, i - 30): i + 30].any()]; still = sum(not moved[max(0, i - 30): i + 30].any() for i in range(n))
print(f'{n} frames, {still} of them with the box still; letters went dim or away in {len(gone)} of those' + (', at ' + ' '.join(at(i) for _, i in gone[:40]) if gone else ''))
def told(what, a):
    moves = np.flatnonzero(a)
    for m in np.split(moves, np.flatnonzero(np.diff(moves) > 12) + 1) if len(moves) else []: print(f'   {what} {at(m[0])}:', ' '.join(str(int(a[i]) * 2) for i in range(m[0], m[-1] + 1)))
told('the box grows,', -step); told('the text goes up,', np.array(slides[1:]))
