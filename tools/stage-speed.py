#!/usr/bin/env python3
"""A stand as large as the user's real state, all of it made up, to measure the app and the server on (docs/speed.md):
stage-speed.py <scratch dir with hegemon>, then stage-speed.py <dir> work <tasks at work>, its server stopped. One long chat (11,000 items: code, tables, pictures, steps,
task cards), 70 others, 600 tasks' conversations, 760 tasks, 500 links; the tasks at work write, run commands and note steps for some 20 minutes
(STAGE_QUIET=1: only sleep)."""
import json, os, random, shutil, struct, subprocess, sys, time, zlib
S = os.path.abspath(sys.argv[1]); work = sys.argv[2:3] == ["work"]; going = int(sys.argv[3]) if work else 0
random.seed(7); now = int(time.time() * 1000); H = 3600_000
CHAT = "aaaaaaaa-1111-4222-8333-444444444444"
if not work:
    for d in "state", "projects", "bin": shutil.rmtree(f"{S}/{d}", ignore_errors=True)
for d in "state/chats", "state/tasks", "state/rooms", "state/links", "projects/speed", "bin": os.makedirs(f"{S}/{d}", exist_ok=True)
here = os.path.dirname(os.path.abspath(__file__))
shutil.copy(here + "/claude-mock.py", S + "/bin/claude"); os.chmod(S + "/bin/claude", 0o755); shutil.copy(S + "/hegemon", S + "/bin/hegemon")
iso = lambda t: time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(t / 1000))
save = lambda p, d: json.dump(d, open(f"{S}/state/{p}", "w"), ensure_ascii=False)
W = "сервер приложение чат задача список картинка строка таблица скорость память замер ответ проверка сборка связь экран работа новый быстро открыть прокрутка the of and build cache frame".split()
def words(n): return " ".join(random.choice(W) for _ in range(n)).capitalize() + "."
def code(n): return "```swift\n" + "\n".join(f"    let value{i} = compute({i}, name: \"{random.choice(W)}\") // {words(4)}" for i in range(n)) + "\n```"
def table(n): return "| Что | Было | Стало |\n|---|---|---|\n" + "\n".join(f"| {words(3)} | {random.randint(1, 900)} мс | `{random.randint(1, 90)}` мс |" for _ in range(n))

def png(path, w, h, n):
    rows = b"".join((b"\0" + b"".join(bytes(((x * 31 + y // 40 * 57 + n * 40 + k * 60) % 256) for k in range(3)) * 40 for x in range(w // 40))) * 40 for y in range(0, h, 40))
    chunk = lambda t, d: struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    open(path, "wb").write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(rows, 1)) + chunk(b"IEND", b""))
P = f"{S}/projects/speed"
for n in range(0 if work else 12): png(f"{P}/p{n}.png", *[(1200, 2600), (2560, 1440), (2400, 1800)][n % 3], n)

def todo(i, done=True, **k):
    t = now - (1000 - i) * H // 6
    events = [dict(at=t, kind="added", text="", who="chat")] + [dict(at=t + j * 60000, kind="step", text=words(12)) for j in range(14)]
    return dict(id=f"T-{i:04}", key="hgm-" + "".join("abcdefghjkmnpqrstuvwxyz23456789"[i // 31 ** p % 31] for p in range(6)), title=words(4), text=words(150), created=t, auto=True, by="chat",
                project="speed" if i % 2 else f"other{i % 70}", status="done", order=i, updated=t + H, events=events + [dict(at=t + H, kind="done", text=words(220))], done=t + H, result=words(220), sent=True,
                runs=[dict(started=t, ended=t + H, session=f"{i:08}-0000-4000-8000-000000000000", how="done")]) | k
tasks = [] if work else [todo(i) for i in range(760)]
for i in range(going):
    t = todo(1000 + i, project="speed", status="new", go=True, readonly=False, order=i, sent=False, title=f"Задача {i + 1} под нагрузкой")
    for k in "done", "result", "runs": t.pop(k)
    t["events"] = t["events"][:1]; tasks.append(t)
for t in tasks: save(f"tasks/{t['key']}.json", t)
git = lambda *a: subprocess.run(["git", "-C", P, "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, stdout=subprocess.DEVNULL)
if work:
    steps = [{"sleep": 1200}] if os.environ.get("STAGE_QUIET") else []  # at work, and nothing to see of it but the light
    for i in range(0 if steps else 120): steps += [{"think": words(12)}, {"cmd": "head -12 text.md; ls"}, {"say": words(40)}, {"cmd": f'hegemon task step "Шаг {i + 1}/120: замер"'}, {"sleep": 2}]
    mock = lambda l: json.dump(l, open(P + "/claude-mock.json", "w"), ensure_ascii=False)
    mock(steps); git("add", "-A"); git("commit", "-q", "-m", "steps"); mock([])  # the chat itself is free; a task's copy has the steps
    print(CHAT); sys.exit()

def items(n, start, rich=True):
    out, cards = [], [t for t in tasks if t["project"] == "speed" and t["status"] == "done"]
    for i in range(n):
        at = iso(start + i * 60000); k = i % 12; it = dict(id=f"i{i}", ts=at)
        if k == 0: it |= dict(kind="user", text=words(random.choice([6, 20, 60])), state="sent")
        elif k in (1, 5): it |= dict(kind="thinking", text=words(25), state="done", duration_ms=4000)
        elif k in (2, 3, 6, 7): it |= dict(kind="tool", tool="Bash", tool_id=f"t{i}", state="done", duration_ms=1500, input=dict(command="grep -rn value . | head -50", description=words(5)), result="\n".join(words(9) for _ in range(random.choice([3, 40]))))
        elif k in (4, 8, 10):
            m = i // 12 % 5; body = words(50)
            if rich: body += "\n\n" + [code(18), table(7), f"![Снимок](p{i % 12}.png)", "\n".join("- " + words(12) for _ in range(6)), "## " + words(3) + "\n\n" + words(60)][(m + k // 2) % 5]
            it |= dict(kind="text", text=body + "\n\n" + words(30), state="done", duration_ms=9000)
        elif k == 9 and rich and cards:
            c = dict(cards[i // 12 % len(cards)]); [c.pop(x, None) for x in ("events", "runs")]; it |= dict(kind="task", todo=c)
        else: it |= dict(kind="turn", duration_ms=60000, cost_usd=0.2)
        out.append(it)
    return out
def chat(where, id, project, its, **meta):
    save(f"{where}/{id}.json", dict(meta=dict(id=id, project=project, title=project, created=its[0]["ts"], updated=its[-1]["ts"], started=True, prompt_rev=99, context_tokens=90000) | meta, items=its))
chat("chats", CHAT, "speed", items(11000, now - 11000 * 60000), auto={"on": True, "at_once": 10, "two": True})
for i in range(70):
    os.makedirs(f"{S}/projects/other{i}"); chat("chats", f"bbbbbbbb-1111-4222-8333-{i:012}", f"other{i}", items(400, now - (i + 8) * H * 3))
for i in range(600): chat("rooms", f"{i:08}-0000-4000-8000-000000000000", "speed", items(250, now - (i + 8) * H, False), task=f"T-{i:04}")
for i in range(500):
    save(f"links/L-{i:04}.json", dict(id=f"L-{i:04}", kind="run", created=now - i * H, closed=now - i * H + 60000, **{"from": dict(name="speed", task=f"T-{i:04}", key="hgm-x", title=words(4))}, run=dict(name="r1", title=words(4), how="done")))

open(P + "/text.md", "w").write("\n\n".join(words(40) for _ in range(300)))
git("init", "-q", "-b", "main"); git("add", "-A"); git("commit", "-q", "-m", "first")
json.dump({"projects_dir": S + "/projects", "mac_name": "Speed"} | json.loads(os.environ.get("STAGE_CONFIG", "{}")), open(S + "/config.json", "w"))
print(CHAT)
