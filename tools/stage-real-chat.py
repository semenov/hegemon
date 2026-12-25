#!/usr/bin/env python3
"""A copy of a real chat with its project's tasks in a scratch state, to measure the app on what the user has (docs/testing.md, "How fast
the chat scrolls"). Nothing of it goes on by itself: its tasks are done or held, no agent's session is behind it, and the only `claude`
in the scratch PATH is the stand-in. Reads the real state folder, changes nothing there.
stage-real-chat.py <scratch dir with hegemon> <chat id> [--no-cards] [--to <RFC 3339 time>]"""
import glob, gzip, json, os, shutil, subprocess, sys
S, chat = sys.argv[1:3]
cards = "--no-cards" not in sys.argv
to = sys.argv[sys.argv.index("--to") + 1] if "--to" in sys.argv else None
real = os.path.expanduser("~/Library/Application Support/hegemon")
for d in "state", "projects", "bin", "shots":
    shutil.rmtree(f"{S}/{d}", ignore_errors=True)
for d in "state/chats", "state/tasks", "projects", "bin", "shots":
    os.makedirs(f"{S}/{d}")
here = os.path.dirname(os.path.abspath(__file__))
shutil.copy(here + "/claude-mock.py", S + "/bin/claude"); os.chmod(S + "/bin/claude", 0o755)
shutil.copy(S + "/hegemon", S + "/bin/hegemon")

d = json.load(open(f"{real}/chats/{chat}.json"))
old = []  # its old part is in pages (docs/storage.md)
for p in sorted(glob.glob(f"{real}/chats/{chat}/*.page")):
    old += [json.loads(l) for l in gzip.open(p, "rt", newline="\n").read().rstrip("\n").split("\n")[1:]]
have = {i["id"] for i in old}
d["items"] = old + [i for i in d["items"] if i["id"] not in have]
d["meta"].pop("pages", None)
m = d["meta"]
for k in "session", "resumed_costs", "turn_costs", "next_compact", "tasks_told", "model", "model_id":
    m.pop(k, None)
m["context_tokens"] = 20000
m["auto"] = {}
if to: d["items"] = [i for i in d["items"] if i.get("ts", "") <= to]
if not cards: d["items"] = [i for i in d["items"] if i["kind"] != "task"]
json.dump(d, open(f"{S}/state/chats/{chat}.json", "w"), ensure_ascii=False)
project = m["project"]
os.makedirs(f"{S}/projects/{project}")
subprocess.run(["git", "init", "-q"], cwd=f"{S}/projects/{project}", check=True)
subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"], cwd=f"{S}/projects/{project}", check=True)

n = 0
for f in os.listdir(real + "/tasks"):
    if not f.endswith(".json"): continue
    t = json.load(open(f"{real}/tasks/{f}"))
    if t.get("project") != project: continue
    for k in "room", "session", "running", "go", "starting", "until", "merge", "runs", "waits", "with", "background":
        t.pop(k, None)
    t["auto"] = False
    if t.get("status") == "running": t["status"] = "new"
    json.dump(t, open(f"{S}/state/tasks/{f}", "w"), ensure_ascii=False); n += 1

# One that's being done: its session writes a step now and then, as a real one does.
json.dump({"id": "T-lag", "key": "hgm-aaaaaa", "project": project, "title": "A task that goes on", "text": "Steps, for a load.", "created": 1798157669960, "auto": True,
           "go": True, "readonly": False, "by": "chat", "status": "new", "order": 0, "events": []}, open(f"{S}/state/tasks/hgm-aaaaaa.json", "w"))
json.dump([{"cmd": "sleep 5; for i in $(seq 1 4000); do hegemon task step \"Step $i of the load\"; sleep 1; done"}], open(f"{S}/projects/{project}/claude-mock.json", "w"))
json.dump({"projects_dir": S + "/projects", "mac_name": "Scratch"}, open(S + "/config.json", "w"))
print(len(d["items"]), "items,", n, "tasks")
