#!/usr/bin/env python3
"""A stand-in for Claude Code, to try Hegemon where nobody is signed in (a Linux machine from scratch, docs/linux.md): put it
first in PATH as `claude`, executable. It needs nothing but Python, calls nobody, and says it's signed in.

It does what the last message says, a JSON list of steps between <<< and >>>:
  {"say": "text"}  {"cmd": "ls"}  {"sleep": 2}  {"bg": "what it does"} (a command that stays in the background, its seconds counting in the chat)
or, without one, what the file claude-mock.json in the folder it's started in has. Anything else it repeats back.
A `cmd` is really run, by a shell, in that folder; its output is the step's.
"""
import json, os, re, subprocess, sys, time, uuid

args = sys.argv[1:]
if args[:1] == ["--version"]:
    print("2.1.358 (Claude Code)"); sys.exit()
if args[:2] == ["auth", "status"]:
    print(json.dumps({"loggedIn": True, "authMethod": "stand-in", "subscriptionType": "max"})); sys.exit()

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

def cmd(line):
    tid, inp = "toolu_" + uuid.uuid4().hex[:12], {"command": line, "description": "Run a step of the stand-in"}
    mid = message({"type": "tool_use", "id": tid, "name": "Bash", "input": {}}, [{"type": "input_json_delta", "partial_json": json.dumps(inp)}])
    out(type="assistant", parent_tool_use_id=None, message={"id": mid, "role": "assistant", "content": [{"type": "tool_use", "id": tid, "name": "Bash", "input": inp}]})
    r = subprocess.run(["bash", "-c", line], stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    out(type="user", parent_tool_use_id=None, message={"role": "user", "content": [
        {"type": "tool_result", "tool_use_id": tid, "content": r.stdout[-4000:], "is_error": r.returncode != 0}]})

def steps(text):
    found = re.findall(r"<<<(.*?)>>>", text, re.S)
    if found:
        return json.loads(found[-1])
    try:
        return json.load(open("claude-mock.json"))
    except OSError:
        return [{"say": "Heard: " + text[-200:]}]

for line in sys.stdin:
    m = json.loads(line)
    if m.get("type") == "control_request":
        r = {"models": []} if m["request"].get("subtype") == "initialize" else {}
        print(json.dumps({"type": "control_response", "response": {"subtype": "success", "request_id": m["request_id"], "response": r}}), flush=True)
        continue
    if m.get("type") != "user":
        continue
    out(type="system", subtype="init", model="claude-haiku-5-5", cwd=os.getcwd(), tools=["Bash"], permissionMode="auto")
    if "--replay-user-messages" in args:
        out(**{**m, "isReplay": True})
    content = m["message"]["content"]
    text = content if isinstance(content, str) else "\n".join(p.get("text", "") for p in content)
    start, last = time.time(), ""
    for s in steps(text):
        if "sleep" in s:
            time.sleep(s["sleep"])
        elif "bg" in s:
            out(type="system", subtype="background_tasks_changed", tasks=[{"task_id": "bg1", "task_type": "local_bash", "description": s["bg"], "start_time": int(time.time() * 1000)}])
        elif "cmd" in s:
            cmd(s["cmd"])
        else:
            last = s["say"]
            say(last)
    out(type="result", subtype="success", is_error=False, result=last, duration_ms=int(1000 * (time.time() - start)), num_turns=1,
        total_cost_usd=0, usage={"input_tokens": 10, "output_tokens": 5})
