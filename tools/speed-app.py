#!/usr/bin/env python3
"""The app on the stand of tools/speed-server.py (docs/speed.md), in the simulator: how soon the list, the long chat and its older part are there,
how it scrolls, what it takes while nothing happens, its memory after many chats. A minute or two for all; name the parts wanted for fewer.
First tools/speed-server.py <dir> <port> <server> <tasks> hold, in the background; the app built with optimization (docs/speed.md) and installed.
tools/speed-app.py <sim> <dir> [start] [chat] [scroll] [idle] [memory]"""
import importlib.util, os, pathlib, re, subprocess, sys, time
sim, S, *parts = sys.argv[1:]; parts = parts or ["start", "chat", "scroll", "idle", "memory"]
app, tools = "ai.semenov.hegemon", pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("cost", tools / "process-cost.py"); cost = importlib.util.module_from_spec(spec); spec.loader.exec_module(cost)
CHAT = "aaaaaaaa-1111-4222-8333-444444444444"; OTHERS = [f"bbbbbbbb-1111-4222-8333-{i:012}" for i in range(12)]
run = lambda *a: subprocess.run(a, capture_output=True, text=True)
log = pathlib.Path(run("xcrun", "simctl", "get_app_container", sim, app, "data").stdout.strip()) / "Documents/probe.log"
def launch(*args):
    """Starts it anew; its pid, and what the probe log has said since."""
    run("xcrun", "simctl", "terminate", sim, app); time.sleep(1)
    was = log.stat().st_size if log.exists() else 0
    r = run("xcrun", "simctl", "launch", sim, app, "-quietPush", "YES", "-directAsked", "YES", "-demoMarks", "YES", *args)
    if r.returncode: sys.exit(r.stderr)
    def said():
        t = log.read_bytes() if log.exists() else b""
        return t[was if len(t) >= was else 0:].decode(errors="replace")
    return int(r.stdout.split()[-1]), said
def wait(said, pattern, secs=30):
    for _ in range(secs * 5):
        if m := re.findall(pattern, said()): return m
        time.sleep(0.2)
    sys.exit(f"no {pattern} in {secs} s:\n" + said()[-1500:])
work = lambda pid: (lambda u: (u["user"] + u["system"]) * cost.ms)(cost.usage(pid))  # ms of the processor so far: says more than the clock when the computer is busy
middle = lambda l: sorted(l)[len(l) // 2]
def idle(what, pid, secs=20):
    c = cost.measure(pid, secs); print(f"{what}: cpu {c['cpu %']:.1f}%, footprint {c['footprint MB']:.0f} MB, network in {c['net in KB/min']:.0f} KB/min, out {c['net out KB/min']:.0f}", flush=True)
if "start" in parts:
    t, w = [], []
    for _ in range(5): pid, said = launch(); t.append(float(wait(said, r"mark: list, (\d+) ms")[0])); w.append(work(pid))
    print(f"start to the list: {middle(t):.0f} ms, of {sorted(t)}; of the processor {middle(w):.0f} ms", flush=True)
if "chat" in parts:
    t, all, w = [], [], []
    for _ in range(3): pid, said = launch("-openChat", CHAT); t.append(float(wait(said, r"mark: chat, (\d+) ms")[0])); all.append(float(wait(said, r"mark: chat since the start, (\d+) ms")[0])); w.append(work(pid))
    print(f"the long chat, from its coming to the screen: {middle(t):.0f} ms, of {sorted(t)}; from the start {middle(all):.0f} ms, of the processor {middle(w):.0f}", flush=True)
    _, said = launch("-openChat", CHAT, "-demoEarlier", "6")
    for _ in range(100):
        time.sleep(0.3); e = re.findall(r"mark: earlier, (\d+) ms", said())
        if len(e) == 6: break
    print("Show earlier, one after another:", ", ".join(e), "ms", flush=True)
if "scroll" in parts:
    for what, more in (("at the end", []), ("600 rows laid out", ["-demoEarlier", "4", "-demoScrollAfter", "14"])):
        pid, said = launch("-openChat", CHAT, "-demoScroll", "YES", "-demoScrollFor", "8", "-demoScrollSpan", "30000", *more)
        print(f"scroll, {what}:", wait(said, r"probe: (\d+ in .*)", 45)[0], flush=True)
if "idle" in parts:
    pid, said = launch(); wait(said, "mark: list,"); time.sleep(5); idle("the list on the screen", pid)
    pid, said = launch("-openChat", CHAT); wait(said, "mark: chat,"); time.sleep(5); idle("the chat on the screen", pid)
if "memory" in parts:
    pid, said = launch("-demoReopen", "24", "-demoReopenChats", ",".join([CHAT, *OTHERS])); wait(said, "mark: list,"); time.sleep(3)
    print(f"memory with the list: {cost.usage(pid)['footprint'] / 1048576:.0f} MB", end="", flush=True)
    for _ in range(3): time.sleep(20); print(f", {cost.usage(pid)['footprint'] / 1048576:.0f}", end="", flush=True)
    print(" MB as chats are opened and closed; chats that came:", len(re.findall("mark: chat,", said())))
