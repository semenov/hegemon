#!/usr/bin/env python3
"""A task with a long conversation of its own, for SessionEarlier (docs/testing.md): 200 items, a compact, 200 more, pictures in every
fifth answer; its project's chat has the first 241 of them, for CompactFold. The phone gets it from the compact on, so the first "Show earlier" shows what it has and the next one loads the rest.
stage-session.py <scratch dir> [--going], the scratch server stopped. --going (testReading): the task starts by itself and says something
every second for five minutes, if tools/claude-mock.py is the `claude` in the server's PATH."""
import json, os, sys, time
from PIL import Image, ImageDraw
S, going = sys.argv[1], "--going" in sys.argv
CHAT, ROOM = "dddddddd-1111-4222-8333-444444444444", "eeeeeeee-1111-4222-8333-444444444444"
P = f"{S}/projects/longtalk"
for d in P, f"{S}/state/chats", f"{S}/state/rooms", f"{S}/state/tasks":
    os.makedirs(d, exist_ok=True)
now = time.time()
iso = lambda ago: time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(now - ago * 60))
items = []
def add(kind, **k): items.append(dict(id=f"s{len(items)}", kind=kind, ts=iso(900 - 2 * len(items)), **k))
def part(name):
    for n in range(100):
        add("user" if n % 10 == 0 else "text", text=f"{name}, message {n}. " + "It says a little more, to fill lines of different length. " * (n % 4), state="sent" if n % 10 == 0 else "done")
        pic = ""
        if n % 5 == 0:
            f = f"{name}-{n}.png".replace(" ", "-")
            im = Image.new("RGB", (900, 500 + n % 3 * 200), (40 + n, 90, 160 - n))
            ImageDraw.Draw(im).text((40, 40), f"{name} {n}", fill="white")
            im.save(f"{P}/{f}")
            pic = f"\n\n![{name} {n}]({f})"
        add("text", text=f"{name}, answer {n}." + " Words of the answer." * (n % 7) + pic, state="done")
part("First part")
add("compact", text="Conversation compacted: 310k → 21k tokens", summary="What was said and decided.")
part("Second part")
meta = lambda id, **k: dict(id=id, project="longtalk", title="longtalk", created=iso(1000), updated=iso(1), started=True, prompt_rev=5, **k)
json.dump(dict(meta=meta(ROOM, of=CHAT), items=items), open(f"{S}/state/rooms/{ROOM}.json", "w"))
json.dump(dict(meta=meta(CHAT, auto={} if going else dict(paused=True)), items=items[:241]),
          open(f"{S}/state/chats/{CHAT}.json", "w"))
ms = int(now * 1000)
json.dump(dict(id="T-long", key="hgm-longaa", title="A long conversation", text="Talk for long.", auto=going, go=going, readonly=True, created=ms - 60000000, updated=ms, project="longtalk", status="new" if going else "needs_you", order=0,
               room=ROOM, question="" if going else "Go on?", events=[dict(at=ms - 60000000, kind="added", text="chat")]), open(f"{S}/state/tasks/hgm-longaa.json", "w"))
json.dump({"projects_dir": S + "/projects", "mac_name": "Scratch"}, open(S + "/config.json", "w"))
json.dump([s for n in range(300) for s in ({"say": f"Step {n} is done."}, {"sleep": 1})], open(P + "/claude-mock.json", "w"))
print(CHAT)
