#!/usr/bin/env python3
"""Items of kinds there aren't, and a server that sends broken rows (UnknownItems, docs/testing.md): what an app meets that is older than its server.
stage-unknown.py <scratch dir>, its server stopped: adds the chat e0e0e0e0-1111-4222-8333-444444444444 of the project "maps", the projects "whole" and
"broken", three tasks, and writes <dir>/overlay.json, with which `../tools/go.sh build -overlay <dir>/overlay.json -o <dir>/hegemon .` (from backend/)
makes a server whose list has the row of "broken" without a title, the task "Broken" without a text and Codex without a state."""
import json, os, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
back = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "backend")
iso = lambda t: time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(t / 1000))
for d in "state/chats", "state/tasks", "projects": os.makedirs(f"{S}/{d}", exist_ok=True)

def item(id, kind, age, text=None, **k):
    return dict(id=id, kind=kind, ts=iso(now - age * m), **({"text": text} if text else {}), **k)

def chat(id, project, items):
    os.makedirs(f"{S}/projects/{project}", exist_ok=True)
    json.dump(dict(meta=dict(id=id, project=project, title=project, created=iso(now - 9e6), updated=iso(now - 9 * m), started=True, prompt_rev=99, auto={}), items=items),
              open(f"{S}/state/chats/{id}.json", "w"))

chat("e0e0e0e0-1111-4222-8333-444444444444", "maps", [
    item("u1", "user", 30, "Draw it on a map", state="sent"), item("k1", "map", 29), item("q1", "turn", 29, state="quiet"), item("k2", "map", 29),
    item("a1", "text", 28, "Here is the way from the station to the river.", state="done"), item("k3", "poll", 28, "Which day suits you: **Friday** or Saturday?"),
    item("e1", "turn", 28, duration_ms=3000)])
for n, p in enumerate(("whole", "broken")):
    chat(f"e0e0e0e{n + 1}-1111-4222-8333-444444444444", p, [item("u1", "user", 20, "Hello", state="sent"), item("a1", "text", 19, "Hello!", state="done"), item("e1", "turn", 19)])
for n, t in enumerate(("First", "Broken", "Third")):
    json.dump(dict(id=f"T-unk{n}", key=f"hgm-unkn{n}a", title=t, text="In a few words.", auto=False, created=now - 9 * m, project="whole", status="new", order=n, updated=now,
                   events=[dict(at=now - 9 * m, kind="added", text="")]), open(f"{S}/state/tasks/hgm-unkn{n}a.json", "w"))

src = open(back + "/changes.go").read()
for a, b in (("row{id(x), string(mustJSON(x))}", "row{id(x), broken(mustJSON(x))}"), ("l.rest[k] = string(mustJSON(v))", "l.rest[k] = broken(mustJSON(v))")):
    assert src.count(a) == 1, a
    src = src.replace(a, b)
src += '''
func broken(b []byte) string {
	var m map[string]any
	var l []map[string]any
	if json.Unmarshal(b, &m) == nil && m != nil {
		if m["project"] == "broken" && m["status"] != nil {
			delete(m, "title")
			return string(mustJSON(m))
		}
		if m["title"] == "Broken" {
			delete(m, "text")
			return string(mustJSON(m))
		}
	} else if json.Unmarshal(b, &l) == nil {
		for _, a := range l {
			if a["id"] == "codex" && a["state"] != nil {
				delete(a, "state")
				return string(mustJSON(l))
			}
		}
	}
	return string(b)
}
'''
open(S + "/changes.go", "w").write(src)
json.dump({"Replace": {back + "/changes.go": S + "/changes.go"}}, open(S + "/overlay.json", "w"))
