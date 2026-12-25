#!/usr/bin/env python3
"""A stand-in for an agent that isn't signed in yet (tools/stage-agents.sh): put it in PATH as `claude`, `codex` or `agy`. It's
signed in while the file AGENTS_MOCK/<name>.in is there. A sign-in ends by itself when that file appears, and fails when <name>.no
does. Signed in, `claude` is claude-mock.py beside it; `codex` says who it is and answers nothing.
"""
import json, os, sys, time
name, args, at = os.path.basename(sys.argv[0]), sys.argv[1:], os.environ["AGENTS_MOCK"]
mark = os.path.join(at, name)
signed = lambda: os.path.exists(mark + ".in")

def sign_in():
    while not signed():
        if os.path.exists(mark + ".no"):
            os.remove(mark + ".no"); print("Error: the request was denied", file=sys.stderr); sys.exit(1)
        time.sleep(0.2)
    print("Successfully logged in"); sys.exit()

def claude():
    if args[:2] == ["auth", "status"]:
        print(json.dumps({"loggedIn": signed(), "subscriptionType": "max" if signed() else ""})); sys.exit(0 if signed() else 1)
    if args[:2] == ["auth", "login"]:
        sign_in()
    if signed() or "--version" in args:
        mock = os.path.join(os.path.dirname(os.path.realpath(__file__)), "claude-mock.py")
        os.execv(sys.executable, [sys.executable, mock] + args)
    def out(**m): print(json.dumps({"session_id": "s", **m}), flush=True)
    for line in sys.stdin:
        m = json.loads(line)
        if m.get("type") == "control_request":
            print(json.dumps({"type": "control_response", "response": {"subtype": "success", "request_id": m["request_id"], "response": {"models": []}}}), flush=True)
        elif m.get("type") == "user":
            if "--replay-user-messages" in args: out(**{**m, "isReplay": True})
            words = "Login expired · Please run /login"
            out(type="assistant", parent_tool_use_id=None, error="authentication_failed", message={"id": "m%d" % time.time_ns(), "role": "assistant", "model": "<synthetic>", "content": [{"type": "text", "text": words}]})
            out(type="result", subtype="success", is_error=True, result=words, duration_ms=300, num_turns=1, total_cost_usd=0)

def codex():
    if args[:1] == ["login"]:
        print("Follow these steps to sign in with ChatGPT using device code authorization:\n\n1. Open this link in your browser and sign in to your account\n   https://auth.openai.com/codex/device\n\n2. Enter this one-time code (expires in 15 minutes)\n   7Q2K-M9XTD\n", flush=True)
        sign_in()
    for line in sys.stdin:
        m = json.loads(line)
        if "id" not in m or "method" not in m: continue
        r = {}
        if m["method"] == "account/read":
            r = {"account": {"type": "chatgpt", "planType": "plus"} if signed() else None, "requiresOpenaiAuth": True}
        elif m["method"] == "model/list":
            r = {"data": [{"id": "gpt-6-luna", "model": "gpt-6-luna", "displayName": "GPT-6 Luna", "description": "Fast", "defaultReasoningEffort": "medium", "supportedReasoningEfforts": [{"reasoningEffort": "medium"}]}]}
        print(json.dumps({"id": m["id"], "result": r}), flush=True)

def agy():
    if signed(): print("Gemini Helium (Medium)"); sys.exit()
    print("Error: not signed in", file=sys.stderr); sys.exit(1)

{"claude": claude, "codex": codex, "agy": agy}[name]()
