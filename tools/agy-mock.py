#!/usr/bin/env python3
"""A stand-in for Google's `agy` (backend/antigravity.go): `agy acp`, `agy models` and `agy usage --json`, with no
model behind it. Put it first in PATH under the name agy. The shapes are those of agy 1.6.4.

What it does in a turn is in the message, a list of steps in <<<[...]>>>:
  {"say": "text"}        an answer, in pieces
  {"cmd": "ls"}          a command, really run in the project's folder; with "ask": 1 it asks first, "ask": "full" as when
                         its review couldn't run
  {"edit": "a.txt", "to": "text"}
  {"question": "Which?", "options": ["red", "green"]}
  {"sleep": 2}           waits; Stop and a further message come through meanwhile
  {"busy": 6}            Google's servers are full for so long: said in its log only
  {"error": "text", "code": -32603}   the turn ends with it
Without steps it answers "You said: ...". AGY_MOCK_LOG=<file> keeps all that comes in, AGY_MOCK_USED=0.4 is the limit's use, AGY_MOCK_PAID=1 (or a file
`paid` beside it, which may come later) a paid plan: Claude too, two groups of limits."""
import json, os, re, subprocess, sys, threading, time, uuid

PAID = "AGY_MOCK_PAID" in os.environ or os.path.exists(os.path.join(os.path.dirname(os.path.abspath(sys.argv[0])), "paid"))
if sys.argv[1:2] == ["models"]:
    print("Fetching available models...", file=sys.stderr)
    def levels(id, name, *of):
        for l in of:
            print(f"{id}-{l.lower()}\t{name} ({l})")
    levels("gemini-helium", "Gemini Helium", "High", "XHigh", "Medium", "Low")
    levels("gemini-4-hydrogen", "Gemini Hydrogen", "Low")
    if PAID:
        levels("gemini-4-carbon", "Gemini Carbon", "Medium", "High", "Low")
        print("gemini-pro-orchestrator\tOrchestrator (Carbon)")
        levels("claude-sonnet-5-5", "Claude Sonnet 5.5", "Low", "Medium", "High")
    sys.exit()
if sys.argv[1:2] == ["usage"]:
    left = 1 - float(os.environ.get("AGY_MOCK_USED", "0.4"))
    bucket = {"id": "gemini-weekly", "name": "Weekly Limit Remaining", "window": "weekly", "remaining_fraction": left,
              "reset_time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 5 * 86400))}
    groups = [{"name": "Gemini Models", "buckets": [bucket]}]
    if PAID:
        soon = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 3 * 3600))
        bucket["remaining_fraction"] = 0.9
        groups[0]["buckets"].append({**bucket, "id": "gemini-5h", "window": "5h", "remaining_fraction": left, "reset_time": soon})
        groups.append({"name": "Claude and GPT models", "buckets": [{**bucket, "id": "3p-weekly", "remaining_fraction": 0.8},
                                                                    {**bucket, "id": "3p-5h", "window": "5h", "remaining_fraction": 0.35, "reset_time": soon}]})
    print(json.dumps({"status": "SUCCESS", "command": {"name": "usage", "data": {"groups": groups}}}))
    sys.exit()

lock = threading.Lock()
state = {"session": "", "cwd": ".", "turn": None, "cancel": False, "n": 0}
answers, waits = {}, {}


def out(m):
    with lock:
        sys.stdout.write(json.dumps({"jsonrpc": "2.0", **m}) + "\n")
        sys.stdout.flush()


def update(**u):
    out({"method": "session/update", "params": {"sessionId": state["session"], "update": u}})


def ask(method, params):
    state["n"] += 1
    rid = str(state["n"])
    waits[rid] = threading.Event()
    out({"id": rid, "method": method, "params": {"sessionId": state["session"], **params}})
    waits[rid].wait()
    return answers[rid]


def step(s, n):
    if "say" in s:
        for piece in re.findall(r"(?s).{1,7}", s["say"]):
            update(sessionUpdate="agent_message_chunk", content={"type": "text", "text": piece}, messageId=f"step-{n}")
    elif "cmd" in s:
        call = {"toolCallId": f"call_{uuid.uuid4().hex[:8]}", "name": "run_command", "kind": "execute", "title": s["cmd"],
                "rawInput": {"CommandLine": s["cmd"], "toolSummary": "Do " + s["cmd"].split()[0]}}
        update(sessionUpdate="tool_call", status="in_progress", **call)
        if s.get("ask") == "full":
            with open(sys.argv[sys.argv.index("--log-file") + 1], "a") as f:
                f.write("W1224 16:10:01.418554     470 classifier.go:414] autorun: safety gate run failed, asking the user: generating and executing: transport error (Unavailable, HTTP 503)\n")
        if s.get("ask"):
            r = ask("session/request_permission", {"toolCall": {"sessionUpdate": "tool_call", "status": "pending", **call}, "options": [
                {"optionId": "allow", "name": "Allow", "kind": "allow_once"}, {"optionId": "deny", "name": "Deny", "kind": "reject_once"}]})
            if r["outcome"].get("optionId") != "allow":
                update(sessionUpdate="tool_call_update", status="failed", rawOutput="permission check failed: user denied permission", **call)
                return "end"
        p = subprocess.run(s["cmd"], shell=True, cwd=state["cwd"], capture_output=True, text=True)
        text = p.stdout + p.stderr
        said = f"Command exited with code {p.returncode}.\n\n" + ("Command output:\n" + text.replace("\n", "\r\n") if text else "No output from the command.")
        update(sessionUpdate="tool_call_update", status="completed", rawOutput={"output": said, "exit_code": p.returncode}, **call)
    elif "edit" in s:
        path = os.path.join(state["cwd"], s["edit"])
        old = open(path).read() if os.path.exists(path) else None
        open(path, "w").write(s["to"])
        call = {"toolCallId": f"call_{uuid.uuid4().hex[:8]}", "name": "edit_file", "kind": "edit", "title": path, "locations": [{"path": path}], "rawInput": {"Path": path}}
        update(sessionUpdate="tool_call", status="in_progress", **call)
        update(sessionUpdate="tool_call_update", status="completed", rawOutput={}, content=[{"type": "diff", "path": path, "oldText": old, "newText": s["to"]}], **call)
    elif "question" in s:
        one = [{"const": str(i + 1), "title": o} for i, o in enumerate(s["options"])]
        r = ask("elicitation/create", {"mode": "form", "message": "The agent has a question.", "requestedSchema": {"type": "object", "properties": {
            "q1": {"type": "string", "title": s["question"], "oneOf": one}, "q1_other": {"type": "string", "title": "Other"}}}})
        update(sessionUpdate="agent_message_chunk", content={"type": "text", "text": "Got " + json.dumps(r)}, messageId=f"step-{n}")
    elif "busy" in s:
        with open(sys.argv[sys.argv.index("--log-file") + 1], "a") as f:
            f.write("I1224 16:02:02.516117     428 machine_generate.go:599] Run: attempt 1 failed (transport error (Unavailable, HTTP 503): No capacity available for model x on the server), retrying in 57.590897123s\n")
        time.sleep(s["busy"])
    elif "sleep" in s:
        end = time.time() + s["sleep"]
        while time.time() < end and not state["cancel"]:
            time.sleep(0.02)
    return None


def turn(text):
    m = re.search(r"(?s)<<<(\[.*?\])>>>", text)
    steps = json.loads(m.group(1)) if m else [{"say": "You said: " + text.strip().split("\n")[-1]}]
    reason, error = "end_turn", None
    if text.strip() == "/compact":
        steps = []
    for s in steps:
        if "error" in s:
            error = {"code": s.get("code", -32603), "message": s["error"]}
            break
        state["n"] += 1
        if step(s, state["n"]) == "end":
            break
        if state["cancel"]:
            reason = "cancelled"
            break
    update(sessionUpdate="usage_update", used=1234, size=1048576, _meta={"antigravity": {"turnUsage": {"outputTokens": 7}}})
    rid, state["turn"] = state["turn"], None
    out({"id": rid, "error": error} if error else {"id": rid, "result": {"stopReason": reason, "usage": {}}})


for line in sys.stdin:
    if os.environ.get("AGY_MOCK_LOG"):
        with open(os.environ["AGY_MOCK_LOG"], "a") as f:
            f.write(line)
    m = json.loads(line)
    method, p = m.get("method"), m.get("params") or {}
    if method is None:
        answers[m["id"]] = m.get("result") or {}
        waits[m["id"]].set()
    elif method == "session/cancel":
        state["cancel"] = True
    elif method == "session/prompt":
        text = "\n".join(b.get("text", "") for b in p["prompt"])
        if state["turn"] is not None:  # it joins the turn: the earlier prompt is answered at once
            before, state["turn"] = state["turn"], m["id"]
            out({"id": before, "result": {"stopReason": "end_turn"}})
        else:
            state["turn"], state["cancel"] = m["id"], False
            threading.Thread(target=turn, args=(text,), daemon=True).start()
    elif method == "session/resume" and "lost" in p["sessionId"]:
        out({"id": m["id"], "error": {"code": -32002, "message": "Session not found: " + p["sessionId"]}})
    else:
        r = {}
        if method == "initialize":
            r = {"protocolVersion": 1, "agentInfo": {"name": "stand-in"}}
        if method in ("session/new", "session/resume"):
            state["session"], state["cwd"] = p.get("sessionId") or str(uuid.uuid4()), p["cwd"]
            r = {"sessionId": state["session"]}
        out({"id": m["id"], "result": r})
