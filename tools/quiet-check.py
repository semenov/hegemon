#!/usr/bin/env python3
"""Nothing moves in a chat that's being read while its agent works by itself (hgm-wchedc, docs/chat-ui.md).
python3 tools/quiet-check.py <scratch dir> <simulator> [case ...]: the server of stage-quiet.py runs there and the simulator is paired,
the tests are built (ios/build/sim). Films each case, compares every frame with the one before the turn, tells what changed and where."""
import json, os, subprocess, sys, time, glob
from concurrent.futures import ThreadPoolExecutor
from PIL import Image, ImageChops
R, sim, only = sys.argv[1], sys.argv[2], sys.argv[3:]
root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
T = {"think": "Посмотрю, что пришло. Кажется, пользователю об этом говорить незачем."}
WORDS = "Ночная проверка кончилась: звонок больше не запаздывает.\n\nНа всех ста записях задержка та же, что и без скачивания, поэтому задачу закрываю."
silent, acts = [T, {"sleep": 1.5}, {"say": "SILENT"}], [T, {"cmd": "sleep 1; echo ok"}, {"say": "SILENT"}]
says, asks = [T, {"cmd": "sleep 1; echo ok"}, {"say": WORDS}], [T, {"say": WORDS + "\n\nПоставить её на все серверы?\n\n- → Да, поставь\n- → Пока нет"}]
P = {1: "mimic", 2: "meds", 3: "steno"}
# name: chat, how far up, the turn, whether the test goes to the end after
CASES = {
    "end-silent": (1, 0, silent), "near-silent": (1, 60, silent), "far-silent": (1, 900, silent),
    "end-acts": (1, 0, acts), "end-says": (1, 0, says, "end"), "near-says": (1, 60, says), "far-says": (1, 900, says),
    "end-bg": (1, 0, [{"bg": "Ночная проверка"}, {"say": "SILENT"}]), "end-bg-over": (1, 0, [{"bg": ""}, {"say": "SILENT"}]),
    "question-silent": (2, 0, silent), "question-says": (2, 0, says),
    "short-silent": (3, 0, silent), "short-says": (3, 0, says, "end"), "asks": (3, 0, asks),
}
names = only or list(CASES)
shots = R + "/quiet"; os.makedirs(shots, exist_ok=True)
for f in glob.glob(shots + "/*"): os.remove(f)
film = subprocess.Popen(["xcrun", "simctl", "io", sim, "recordVideo", "--codec=h264", "--force", shots + "/film.mov"], stderr=subprocess.PIPE, text=True)
for line in film.stderr:
    if "started" in line: break
t0 = time.time()
run = open(shots + "/test.log", "w")
env = {**os.environ, "TEST_RUNNER_TOWER_SHOTS": shots, "TEST_RUNNER_TOWER_CASES": ",".join(":".join(map(str, [n, CASES[n][0], CASES[n][1], 20, *CASES[n][3:]])) for n in names)}
test = subprocess.Popen(["xcodebuild", "test-without-building", "-xctestrun", glob.glob(root + "/ios/build/sim/Build/Products/*.xctestrun")[0], "-destination", "platform=iOS Simulator,id=" + sim,
    "-derivedDataPath", root + "/ios/build/sim", "-only-testing:HegemonUITests/QuietTurns"], env=env, stdout=run, stderr=run)
at = {}
for i, n in enumerate(names):
    while not os.path.exists(f"{shots}/{n}.ready"):
        if test.poll() is not None: film.send_signal(2); sys.exit("the test ended: " + shots + "/test.log")
        time.sleep(0.05)
    time.sleep(1)
    a, now = time.time() - t0, f"{R}/projects/{P[CASES[n][0]]}/claude-mock-now.json"
    json.dump(CASES[n][2], open(now + "_", "w"), ensure_ascii=False); os.rename(now + "_", now)
    time.sleep(5.5)
    at[n] = (a, time.time() - t0)
    open(f"{shots}/{n}.over", "w")
    print(f"{i + 1}/{len(names)} {n}", flush=True)
test.wait(); end = time.time() - t0; film.send_signal(2); film.wait()
# the film began some seconds before it said so
probe = lambda what: subprocess.run(["ffprobe", "-v", "error", "-select_streams", "v", "-show_entries", what, "-of", "csv=p=0", shots + "/film.mov"], capture_output=True, text=True).stdout.strip()
px = [int(v) for v in probe("stream=width,height").split(",")[:2]]
W, H = (px[0] // 3, px[1] // 3) if px[0] < 1400 else (px[0] // 2, px[1] // 2) # points: the iPhone's screen, or an iPad's upright
long = float(probe("format=duration"))
lag = long - end

def look(n):
    a, b = at[n]
    # by the filter, not -ss before -i: a still screen has no frames in the film, and the first one found would be the first that changed
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", shots + "/film.mov", "-vf", f"fps=20,trim=start={a + lag - 0.8}:duration={b - a},scale={W}:{H},format=gray", "-f", "rawvideo", "-"], capture_output=True).stdout
    f = [Image.frombytes("L", (W, H), raw[i:i + W * H]) for i in range(0, len(raw) - W * H + 1, W * H)]
    worst, seen, when = None, 0, []
    for i, x in enumerate(f):
        d = ImageChops.difference(f[0], x).point(lambda v: 255 if v > (60 if W > 700 else 24) else 0)
        d.paste(0, (0, 0, W, 112)); d.paste(0, (W - 62, H - 314, W, H - 64)) # the bar; the arrow, which may show
        if W > 700: # an iPad: the list beside the chat; the scroll bar; the chat's end stands higher over the field
            d.paste(0, (0, 0, W * 42 // 100, H)); d.paste(0, (W - 8, 0, W, H)); d.paste(0, (W - 75, H - 420, W, H - 80))
        if len(CASES[n][2]) > 2 or CASES[n][2][-1] != {"say": "SILENT"}: d.paste(0, (0, H - (202 if W > 700 else 139), W - 62, H - (85 if W > 700 else 98))) # beside Tasks, under the chat's end: what came
        if (box := d.getbbox()) and (box[2] - box[0] > 2 or box[3] - box[1] > 2): # not a pixel of a gradient's edge
            seen += 1; when.append(i / 20 - 0.8)
            if not worst or box[3] - box[1] > worst[1][3] - worst[1][1]: worst = (i, box)
    f[0].save(f"{shots}/{n}-before.png"); (f[worst[0]] if worst else f[-1]).save(f"{shots}/{n}-after.png")
    if not worst: return True, f"{n:16} still, {len(f)} frames"
    i, (x, y, x2, y2) = worst
    return False, f"{n:16} CHANGED in {seen} of {len(f)} frames, from {when[0]:.2f} to {when[-1]:.2f} s, most at {i / 20 - 0.8:.2f}: x {x}-{x2}, y {y}-{y2}"

found = list(ThreadPoolExecutor(4).map(look, names))
print("\n".join(s for _, s in found)); print("pictures:", shots)
sys.exit(not all(ok for ok, _ in found))
