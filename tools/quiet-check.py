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
P = {1: "mimic", 2: "meds", 3: "steno", 4: "lab"}
# The title of a task whose card is above the screen, on two lines and on one; nothing else comes. {"edit": title} among the steps is done from here.
LONG = "Проверка связи за ночь на обоих серверах, с записью звонков и замером задержки"
card = [{"edit": LONG + "."}, {"edit": "Проверка связи"}, {"edit": LONG}, {"edit": "Проверка"}]
# name: chat, how far up, the turn, whether the test goes to the end after
CASES = {
    "end-silent": (1, 0, silent), "near-silent": (1, 60, silent), "far-silent": (1, 900, silent),
    "end-acts": (1, 0, acts), "end-says": (1, 0, says, "end"), "near-says": (1, 60, says), "far-says": (1, 900, says),
    "end-bg": (1, 0, [{"bg": "Ночная проверка"}, {"say": "SILENT"}]), "end-bg-over": (1, 0, [{"bg": ""}, {"say": "SILENT"}]),
    "question-silent": (2, 0, silent), "question-says": (2, 0, says),
    "short-silent": (3, 0, silent), "short-says": (3, 0, says, "end"), "asks": (3, 0, asks),
    "end-card": (4, 0, card), "near-card": (4, 60, card), "end-card-silent": (4, 0, [{"edit": LONG}, *silent, {"edit": "Проверка"}]),
}
names = only or list(CASES)
shots = R + "/quiet"; os.makedirs(shots, exist_ok=True)
for f in glob.glob(shots + "/*"): os.remove(f)
def edit(title):
    env = {**os.environ, "LUNOKOD_SOCKET": R + "/state/local.sock", "LUNOKOD_CHAT": "dddddddd-4444-4222-8333-666666666666"} # never the real server's
    r = subprocess.run([R + "/bin/lunokod", "task", "edit", "hgm-cccccc", "--title", title], input="Проверить.", env=env, capture_output=True, text=True)
    if r.returncode: print("edit:", r.stdout, r.stderr)
if any("card" in n for n in names): # its card comes, then the long answer under it
    subprocess.run([R + "/bin/lunokod", "send", "lab", "--from", "Check", "Начали в " + time.strftime("%T")], env={k: v for k, v in {**os.environ, "LUNOKOD_SOCKET": R + "/state/local.sock"}.items() if k != "LUNOKOD_CHAT"}, check=True, stdout=subprocess.DEVNULL)
    time.sleep(4.5); edit(LONG); time.sleep(9) # the message is taken up in some 3 s, and the answer begins 5 s later
tests = glob.glob(root + "/ios/build/sim/Build/Products/*.xctestrun")[0]
# A film for each case, from one change of the clock on the screen to the next: a long film loses seconds while the screen is still
# (5 of 60), and a case was looked at after it was over, when nothing moves.
clock = lambda t: subprocess.run(["xcrun", "simctl", "status_bar", sim, "override", "--time", t], check=True)
clock("9:41")
def film(n):
    f = subprocess.Popen(["xcrun", "simctl", "io", sim, "recordVideo", "--codec=h264", "--force", f"{shots}/{n}.mov"], stderr=subprocess.PIPE, text=True)
    for line in f.stderr:
        if "started" in line: return f
run = open(shots + "/test.log", "w")
env = {**os.environ, "TEST_RUNNER_LUNOKOD_SHOTS": shots, "TEST_RUNNER_LUNOKOD_CASES": ",".join(":".join(map(str, [n, CASES[n][0], CASES[n][1], 20, *CASES[n][3:]])) for n in names)}
test = subprocess.Popen(["xcodebuild", "test-without-building", "-xctestrun", tests, "-destination", "platform=iOS Simulator,id=" + sim,
    "-derivedDataPath", root + "/ios/build/sim", "-only-testing:LunokodUITests/QuietTurns"], env=env, stdout=run, stderr=run)
for i, n in enumerate(names):
    while not os.path.exists(f"{shots}/{n}.ready"):
        if test.poll() is not None: sys.exit("the test ended: " + shots + "/test.log")
        time.sleep(0.05)
    f, now = film(n), f"{R}/projects/{P[CASES[n][0]]}/claude-mock-now.json"
    time.sleep(0.5); clock("10:28"); time.sleep(0.5)
    steps, until = CASES[n][2], time.time() + 5.5
    turn = [x for x in steps if "edit" not in x]
    for x in steps:
        if "edit" in x:
            edit(x["edit"]); time.sleep(0.9)
        elif turn:
            json.dump(turn, open(now + "_", "w"), ensure_ascii=False); os.rename(now + "_", now)
            if len(turn) < len(steps): time.sleep(2.8)
            turn = None
    time.sleep(max(0.5, until - time.time()))
    clock("9:41"); time.sleep(0.8); f.send_signal(2); f.communicate()
    open(f"{shots}/{n}.over", "w")
    print(f"{i + 1}/{len(names)} {n}", flush=True)
test.wait()
probe = lambda what: subprocess.run(["ffprobe", "-v", "error", "-select_streams", "v", "-show_entries", what, "-of", "csv=p=0", f"{shots}/{names[0]}.mov"], capture_output=True, text=True).stdout.strip()
px = [int(v) for v in probe("stream=width,height").split(",")[:2]]
W, H = (px[0] // 3, px[1] // 3) if px[0] < 1400 else (px[0] // 2, px[1] // 2) # points: the iPhone's screen, or an iPad's upright
def look(n):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", f"{shots}/{n}.mov", "-vf", f"fps=20,scale={W}:{H},format=gray", "-f", "rawvideo", "-"], capture_output=True).stdout
    f = [Image.frombytes("L", (W, H), raw[i:i + W * H]) for i in range(0, len(raw) - W * H + 1, W * H)]
    time_of = lambda x: x.crop((W * 40 // 402, 18, W * 120 // 402, 48))
    marks = [i for i in range(1, len(f)) if ImageChops.difference(time_of(f[i - 1]), time_of(f[i])).point(lambda v: 255 if v > 60 else 0).getbbox()]
    if not marks or len(f) - marks[0] < 100: return False, f"{n:16} NOT SEEN: the clock's change isn't in the film"
    f = f[marks[0]:marks[-1] if marks[-1] > marks[0] + 100 else None] # the last change is now and then after the film's end
    worst, seen, when = None, 0, []
    for i, x in enumerate(f):
        d = ImageChops.difference(f[0], x).point(lambda v: 255 if v > (60 if W > 700 else 24) else 0)
        d.paste(0, (0, 0, W, 112)); d.paste(0, (W - 62, H - 314, W, H - 64)) # the bar; the arrow, which may show
        if W > 700: # an iPad: the list beside the chat; the scroll bar; the chat's end stands higher over the field
            d.paste(0, (0, 0, W * 42 // 100, H)); d.paste(0, (W - 8, 0, W, H)); d.paste(0, (W - 75, H - 420, W, H - 80))
        if "card" not in n and (len(CASES[n][2]) > 2 or CASES[n][2][-1] != {"say": "SILENT"}): d.paste(0, (0, H - (202 if W > 700 else 139), W - 62, H - (85 if W > 700 else 98))) # beside Tasks, under the chat's end: what came
        if (box := d.getbbox()) and (box[2] - box[0] > 2 or box[3] - box[1] > 2): # not a pixel of a gradient's edge
            seen += 1; when.append(i / 20 - 0.5)
            if not worst or box[3] - box[1] > worst[1][3] - worst[1][1]: worst = (i, box)
    f[0].save(f"{shots}/{n}-before.png"); (f[worst[0]] if worst else f[-1]).save(f"{shots}/{n}-after.png")
    if not worst: return True, f"{n:16} still, {len(f)} frames"
    i, (x, y, x2, y2) = worst
    return False, f"{n:16} CHANGED in {seen} of {len(f)} frames, from {when[0]:.2f} to {when[-1]:.2f} s, most at {i / 20 - 0.5:.2f}: x {x}-{x2}, y {y}-{y2}"

found = list(ThreadPoolExecutor(4).map(look, names))
print("\n".join(s for _, s in found)); print("pictures:", shots)
sys.exit(not all(ok for ok, _ in found))
