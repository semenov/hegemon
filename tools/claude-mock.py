#!/usr/bin/env python3
"""A stand-in for Claude Code, to try Lunokod where nobody is signed in (a Linux machine from scratch, docs/linux.md): put it
first in PATH as `claude`, executable. It needs nothing but Python, calls nobody, and says it's signed in.

It does what the last message says, a JSON list of steps between <<< and >>>:
  {"say": "text"}  {"think": "text"}  {"cmd": "ls"}  {"sleep": 2}  {"bg": "what it does"} (a command that stays in the background, its seconds counting in the chat; "" ends it)
  {"ask": "ExitPlanMode", "input": {...}} (waits for the user's word on a tool, AskUserQuestion too, and says it back)
or, without one, what the file claude-mock.json in the folder it's started in has. Anything else it repeats back.
With claude-mock-now.json put into that folder it begins a turn by itself, as Claude does when a command in its background has ended; the file goes.
A `cmd` is really run, by a shell, in that folder; its output is the step's; "what" beside it is what it's called in the chat.
  {"write": "index.html", "text": "..."} (or "from": a file) really writes a file.
CLAUDE_MOCK_RULES=<file.json> has a whole play (tools/film): [{"when": "<regex>", "steps": [...]}], the first that's found in the message, hidden notes and all, is played;
{"when": ..., "answer": "..."} is for a short question asked with -p, as for a project's name. Every message is written to <file.json>.heard.
"""
import json, os, queue, re, subprocess, sys, threading, time, uuid

args = sys.argv[1:]
if args[:1] == ["--version"]:
    print("2.1.358 (Claude Code)"); sys.exit()
if args[:2] == ["auth", "status"]:
    print(json.dumps({"loggedIn": True, "authMethod": "stand-in", "subscriptionType": "max"})); sys.exit()

RULES = os.environ.get("CLAUDE_MOCK_RULES")

# After "/" in the field
COMMANDS = [{"name": n, "description": d, "argumentHint": ""} for n, d in (("compact", "Sum up the conversation so far"), ("code-review", "Review the current changes"), ("context", "Show what fills the context"), ("init", "Write the project's CLAUDE.md"))]

def rule(text, key):
    with open(RULES + ".heard", "a") as f:
        f.write(text + "\n=====\n")
    return next((r[key] for r in json.load(open(RULES)) if key in r and re.search(r["when"], text, re.S)), None)

if RULES and "-p" in args and "stream-json" not in args:
    print(json.dumps({"type": "result", "subtype": "success", "is_error": False, "result": rule(sys.stdin.read(), "answer") or "", "usage": {}})); sys.exit()

def opt(name):
    return args[args.index(name) + 1] if name in args else None

session = opt("--resume") or opt("--session-id") or str(uuid.uuid4())

def out(**m):
    print(json.dumps({"session_id": session, "uuid": str(uuid.uuid4()), **m}), flush=True)

def event(**e):
    out(type="stream_event", parent_tool_use_id=None, event=e)

def message(block, delta):
    mid = "msg_" + uuid.uuid4().hex[:12]
    event(type="message_start", message={"id": mid, "role": "assistant", "content": []})
    event(type="content_block_start", index=0, content_block=block)
    for d in delta:
        event(type="content_block_delta", index=0, delta=d)
        time.sleep(0.02)
    event(type="content_block_stop", index=0)
    return mid

def say(text):
    mid = message({"type": "text", "text": ""}, [{"type": "text_delta", "text": t} for t in re.findall(r"\S*\s*", text) if t])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "text", "text": text}]})
    event(type="message_stop")

def think(text):
    mid = message({"type": "thinking", "thinking": ""}, [{"type": "thinking_delta", "thinking": t} for t in re.findall(r"\S*\s*", text) if t])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "thinking", "thinking": text}]})

def write(path, text):
    tid, inp = "toolu_" + uuid.uuid4().hex[:12], {"file_path": os.path.abspath(path), "content": text}
    mid = message({"type": "tool_use", "id": tid, "name": "Write", "input": {}}, [{"type": "input_json_delta", "partial_json": json.dumps(inp)}])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "tool_use", "id": tid, "name": "Write", "input": inp}]})
    with open(path, "w") as f:
        f.write(text)
    out(type="user", parent_tool_use_id=None, message={"role": "user", "content": [{"type": "tool_result", "tool_use_id": tid, "content": "File written", "is_error": False}]})

def cmd(line, what="Run a step of the stand-in"):
    tid, inp = "toolu_" + uuid.uuid4().hex[:12], {"command": line, "description": what}
    mid = message({"type": "tool_use", "id": tid, "name": "Bash", "input": {}}, [{"type": "input_json_delta", "partial_json": json.dumps(inp)}])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "tool_use", "id": tid, "name": "Bash", "input": inp}]})
    p = running["cmd"] = subprocess.Popen(["bash", "-c", line], stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, start_new_session=True)
    r = subprocess.CompletedProcess(line, 0, p.communicate()[0]); r.returncode = p.returncode
    running["cmd"] = None
    out(type="user", parent_tool_use_id=None, message={"role": "user", "content": [
        {"type": "tool_result", "tool_use_id": tid, "content": r.stdout[-4000:], "is_error": r.returncode != 0}]})

def ask(tool, inp):
    rid, tid = uuid.uuid4().hex[:12], "toolu_" + uuid.uuid4().hex[:12]
    mid = message({"type": "tool_use", "id": tid, "name": tool, "input": {}}, [{"type": "input_json_delta", "partial_json": json.dumps(inp)}])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "tool_use", "id": tid, "name": tool, "input": inp}]})
    print(json.dumps({"type": "control_request", "request_id": rid, "request": {"subtype": "can_use_tool", "tool_name": tool, "tool_use_id": tid, "input": inp}}), flush=True)
    while not stopped.is_set():
        try:
            r = answers.get(timeout=0.2)
        except queue.Empty:
            continue
        if r["request_id"] == rid:
            r = r["response"]
            text = "; ".join(r.get("updatedInput", {}).get("answers", {}).values()) or r["behavior"]
            out(type="user", parent_tool_use_id=None, message={"role": "user", "content": [{"type": "tool_result", "tool_use_id": tid, "content": text, "is_error": r["behavior"] != "allow"}]})
            return say("You said: " + text)

def steps(text):
    found = re.findall(r"<<<(.*?)>>>", text, re.S)
    if found:
        return json.loads(found[-1])
    if RULES and (play := rule(text, "steps")) is not None:
        return play
    try:
        return json.load(open("claude-mock.json"))
    except OSError:
        return [{"say": "Heard: " + text[-200:]}]

turns = threading.Lock()
running, stopped, answers = {"cmd": None}, threading.Event(), queue.Queue()

def stop():
    stopped.set()
    if p := running["cmd"]:
        try:
            os.killpg(p.pid, 15)
        except OSError:
            pass

def turn(steps):
    start, last = time.time(), ""
    stopped.clear()
    for s in steps:
        if stopped.is_set():
            break
        if "sleep" in s:
            stopped.wait(s["sleep"])
        elif "bg" in s:
            out(type="system", subtype="background_tasks_changed", tasks=[{"task_id": "bg1", "task_type": "local_bash", "description": s["bg"], "start_time": int(time.time() * 1000)}] if s["bg"] else [])
        elif "ask" in s:
            ask(s["ask"], s.get("input", {}))
        elif "cmd" in s:
            cmd(s["cmd"], s.get("what", "Run a step of the stand-in"))
        elif "write" in s:
            write(s["write"], s["text"] if "text" in s else open(s["from"]).read())
        elif "think" in s:
            think(s["think"])
        else:
            last = s["say"]
            say(last)
    if stopped.is_set():
        return out(type="result", subtype="error_during_execution", is_error=True, duration_ms=int(1000 * (time.time() - start)), num_turns=1, total_cost_usd=0, usage={})
    out(type="result", subtype="success", is_error=False, result=last, duration_ms=int(1000 * (time.time() - start)), num_turns=1,
        total_cost_usd=0, usage={"input_tokens": 10, "output_tokens": 5})

def by_itself():
    while True:
        time.sleep(0.2)
        try:
            now = json.load(open("claude-mock-now.json"))
        except (OSError, ValueError):
            continue
        os.remove("claude-mock-now.json")
        with turns:
            turn(now)

threading.Thread(target=by_itself, daemon=True).start()

def told(m):
    with turns: # it takes a message up, and says so, only when it's done with what it was doing
        out(type="system", subtype="init", model=os.environ.get("CLAUDE_MOCK_MODEL", "claude-haiku-5-5"), cwd=os.getcwd(), tools=["Bash"], permissionMode="auto")
        if "--replay-user-messages" in args:
            out(**{**m, "isReplay": True})
        content = m["message"]["content"]
        if os.environ.get("CLAUDE_MOCK_HEARD"): # each message it's given, a line (tools/bad-net.py)
            with open(os.environ["CLAUDE_MOCK_HEARD"], "a") as f: f.write(json.dumps(content if isinstance(content, str) else [p.get("text") or p["type"] for p in content], ensure_ascii=False) + "\n")
        turn(steps(content if isinstance(content, str) else "\n".join(p.get("text", "") for p in content)))

messages = queue.Queue()

def one_by_one():
    while (m := messages.get()) is not None:
        told(m)

worker = threading.Thread(target=one_by_one)
worker.start()
for line in sys.stdin:
    m = json.loads(line)
    if m.get("type") == "control_request":
        if m["request"].get("subtype") == "interrupt":
            stop()
        r = {"models": [], "commands": COMMANDS} if m["request"].get("subtype") == "initialize" else {}
        if m["request"].get("subtype") == "cancel_async_message": # one not taken up yet can be had back
            with messages.mutex:
                mine = [q for q in messages.queue if q and q.get("uuid") == m["request"]["message_uuid"]]
                for q in mine: messages.queue.remove(q)
            r = {"cancelled": bool(mine)}
        print(json.dumps({"type": "control_response", "response": {"subtype": "success", "request_id": m["request_id"], "response": r}}), flush=True)
    elif m.get("type") == "control_response":
        answers.put(m["response"])
    elif m.get("type") == "user":
        messages.put(m)
messages.put(None)
worker.join()
