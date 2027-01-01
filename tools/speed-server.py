#!/usr/bin/env python3
"""What the server takes with an app that looks at its list and a long chat (docs/speed.md): a relay and a server on the stand of
tools/stage-speed.py, measured once the start is over. About 70 s. <dir> has relayd and the server to measure. The first run makes the stand and lets the server
do there what it does once with new chats (their pages, the daily copy), 4 minutes; that's kept in <dir>/settled, and each run begins from a copy of it.
tools/speed-server.py <dir> <port> <server's file name> <tasks at work> [seconds, 40] [profile]
With "hold" in place of the seconds: nothing is measured, it stands for tools/speed-app.py until <dir>/stop is there; a link for the app is in <dir>/link.txt,
for one use; remove the file, and there's another."""
import collections, importlib.util, os, pathlib, re, shutil, signal, subprocess, sys, threading, time, urllib.request
S, port, binary, going = os.path.abspath(sys.argv[1]), int(sys.argv[2]), sys.argv[3], sys.argv[4]
hold = "hold" in sys.argv; secs = int(sys.argv[5]) if len(sys.argv) > 5 and not hold else 40
tools = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("cost", tools / "process-cost.py"); cost = importlib.util.module_from_spec(spec); spec.loader.exec_module(cost)
shutil.copy(f"{S}/{binary}", f"{S}/lunokod")
# nothing of ours in what the agents get: only the stand's folder first in PATH, and a home of its own
os.makedirs(S + "/home", exist_ok=True); os.makedirs(S + "/data", exist_ok=True)
env = dict(HOME=S + "/home", PATH=f"{S}/bin:/usr/bin:/bin:/usr/sbin:/sbin", LUNOKOD_STATE=S + "/state", LUNOKOD_CONFIG=S + "/config.json", LUNOKOD_AGENTS="staged", LUNOKOD_PPROF=f"127.0.0.1:{port + 1}",
           TMPDIR=S + "/home", LUNOKOD_MACHINE=S + "/machine.json", GIT_CONFIG_NOSYSTEM="1", LANG="en_US.UTF-8")
pair = lambda: re.search(r"lunokod://\S+", subprocess.run([S + "/lunokod", "pair", "--no-wait"], env=env | {"LUNOKOD_PPROF": ""}, capture_output=True, text=True).stdout)
stage = lambda *a: subprocess.run([sys.executable, tools / "stage-speed.py", S, *a], capture_output=True, text=True, check=True, env=dict(os.environ, STAGE_CONFIG=f'{{"relay":"ws://127.0.0.1:{port}"}}')).stdout.strip()
serve = lambda: subprocess.Popen([S + "/lunokod", "serve"], env=env, stdout=open(S + "/serve.log", "w"), stderr=subprocess.STDOUT)
open(S + "/machine.json", "w").write('{"Memory": 34359738368, "Free": 30000000000, "Disk": 900000000000, "DiskFree": 800000000000, "Cores": 10}')
if not os.path.isdir(S + "/settled"):
    stage(); p = serve(); time.sleep(240); p.terminate(); p.wait(20); os.makedirs(S + "/settled.new")
    for d in "state", "projects": subprocess.run(["cp", "-Rc", f"{S}/{d}", f"{S}/settled.new/"], check=True)
    os.rename(S + "/settled.new", S + "/settled")
for d in "state", "projects": shutil.rmtree(f"{S}/{d}", ignore_errors=True); subprocess.run(["cp", "-Rc", f"{S}/settled/{d}", S + "/"], check=True)
chat = stage("work", going); shutil.copy(S + "/lunokod", S + "/bin/lunokod")
relay = subprocess.Popen([S + "/relayd"], env=dict(PORT=str(port), DATA_DIR=S + "/data", MAIL_FILE=S + "/letter.txt", PUBLIC_URL=f"http://127.0.0.1:{port}"), stdout=open(S + "/relay.log", "w"), stderr=subprocess.STDOUT)
time.sleep(0.5)
t0 = time.time()
server = serve()
app = None
try:
    for _ in range(100):
        time.sleep(0.2)
        if "direct: listening" in open(S + "/serve.log").read() and (link := pair()): break
    else: sys.exit("no link: " + open(S + "/serve.log").read()[-800:])
    print(f"started in {time.time() - t0:.1f} s", flush=True)
    time.sleep(1.5)
    if hold:
        open(S + "/link.txt", "w").write(link[0])
        while not os.path.exists(S + "/stop"):
            time.sleep(0.5)
            if not os.path.exists(S + "/link.txt"): open(S + "/link.new", "w").write(pair()[0]); os.rename(S + "/link.new", S + "/link.txt")
        os.remove(S + "/stop"); sys.exit()
    app = subprocess.Popen([str(tools / "go.sh"), "test", "-run", "TestWatch$", "-count=1", "-v"], cwd=tools.parent / "backend", stdout=open(S + "/watch.log", "w"), stderr=subprocess.STDOUT,
                           env=dict(os.environ, LUNOKOD_E2E_LINK=link[0], LUNOKOD_WATCH_CHAT=chat, LUNOKOD_WATCH_FOR=str(secs + 25)))
    time.sleep(22)  # the app has all, the tasks are at work
    if "profile" in sys.argv:
        def fetch(what, to): open(f"{S}/{to}", "wb").write(urllib.request.urlopen(f"http://127.0.0.1:{port + 1}/debug/pprof/{what}").read())
        threading.Thread(target=fetch, args=(f"profile?seconds={secs - 5}", f"{binary}-{going}.cpu")).start()
    writes, over = collections.Counter(), threading.Event()
    def files():  # how often a file of the server's was written, looked at 4 times a second
        was, first = {}, True
        while not over.is_set():
            for d, _, names in os.walk(S + "/state"):
                if "/copies" in d: continue
                for n in names:
                    try: m = os.stat(f"{d}/{n}").st_mtime_ns
                    except OSError: continue
                    if was.get(f"{d}/{n}", m if first else 0) != m: writes[os.path.basename(d) + "/*" + os.path.splitext(n)[1] if re.search("[0-9a-f]{8}-", n) else n] += 1
                    was[f"{d}/{n}"] = m
            first = False; over.wait(0.25)
    looking = threading.Thread(target=files); looking.start()
    print(", ".join(f"{k} {v:.2f}" for k, v in cost.measure(server.pid, secs).items()), flush=True)
    over.set(); looking.join(); print("files written in a minute:", ", ".join(f"{k} {v * 60 / secs:.0f}" for k, v in writes.most_common(8)) or "none", flush=True)
    if "profile" in sys.argv: fetch("allocs", f"{binary}-{going}.allocs")
    time.sleep(5)
    print("; ".join(l for l in open(S + "/watch.log").read().split("\n") if re.match(r"(list|chat|earlier|search|messages) ", l)))
finally:
    for p in filter(None, (app, server, relay)): p.terminate()
    server.wait(20)
