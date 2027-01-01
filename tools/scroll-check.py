#!/usr/bin/env python3
"""Does a real chat scroll without stops: opens it in the simulator, scrolls it for 6 s with a counter going in it, says how long the frames took,
fails if one took over 250 ms. About 35 s. First a stand (docs/testing.md, How fast the chat scrolls): tools/stage-real-chat.py, the server with
<dir>/bin first in PATH, the app of this copy installed and paired with it.
tools/scroll-check.py <sim> <dir> <chat id> [arguments for the app, -relay ws://...]"""
import os, pathlib, re, subprocess, sys, time
sim, S, chat, *more = sys.argv[1:]
app, tools = "app.lunokod", pathlib.Path(__file__).resolve().parent
env = dict(os.environ, LUNOKOD_STATE=S + "/state", LUNOKOD_CONFIG=S + "/config.json")
run = lambda *a, **k: subprocess.run(a, capture_output=True, text=True, **k)
link = re.search(r"lunokod://\S+", run(S + "/lunokod", "pair", "--no-wait", env=env).stdout)[0]
sent = run(str(tools / "go.sh"), "test", "-run", "TestSend$", "-count=1", cwd=tools.parent / "backend", env=dict(os.environ, LUNOKOD_E2E_LINK=link, LUNOKOD_SEND_CHAT=chat,
           LUNOKOD_SEND_TEXT='<<<[{"bg": "A build"}, {"say": "It goes on in the background."}]>>>'))
if sent.returncode: sys.exit("the counter can't be started:\n" + sent.stdout[-800:])
time.sleep(2)
run("xcrun", "simctl", "terminate", sim, app)
log = pathlib.Path(run("xcrun", "simctl", "get_app_container", sim, app, "data").stdout.strip()) / "Documents/probe.log"
was = len(log.read_text().split("\n")) if log.exists() else 1
r = run("xcrun", "simctl", "launch", sim, app, "-quietPush", "YES", "-directAsked", "YES", "-openChat", chat, "-demoScroll", "YES", "-demoScrollFor", "6", *more)
if r.returncode: sys.exit(r.stderr)
for _ in range(30):
    time.sleep(1)
    new = log.read_text().split("\n")[was - 1:] if log.exists() else []
    if done := [l for l in new if "probe: " in l and "median" in l]: break
else: sys.exit("no scroll in 30 s: is the app paired, is the chat there?\n" + "\n".join(new[-8:]))
print("\n".join(l for l in new if "slow frame" in l or "probe: " in l))
top = float(re.search(r"max (\d+)", done[0])[1])
if " 0 pt" in "".join(new): sys.exit("the chat was empty")
sys.exit(f"a frame of {top:.0f} ms" if top > 250 else 0)
