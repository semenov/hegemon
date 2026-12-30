"""A stand-in for OpenAI, to try Codex chats without a login or the plan's limits: the real `codex app-server`
runs, only its model is this. How to use it: docs/engines.md, "Codex, trying it".

usage: codex-mock.py [port] [requests.jsonl]

It does what the last user message says, a JSON list of steps between <<< and >>>:
  {"say": "text"}  {"think": "text"}  {"sleep": 2}
  {"cmd": "ls", "ask": "why it needs approval", "yield": 1000}   ask: outside the sandbox; yield: ms it waits
  {"patch": "*** Begin Patch\\n..."}  {"plan": [["step", "in_progress"], ...]}  {"custom": "exec", "input": "<js>"}
Anything else it repeats back; a note of the app's alone, while steps are left, doesn't stop them. As the automatic reviewer it allows all but what has DENY in it, and that too once the user has approved it, unless it has NEVER.
"""
import json,sys,time,re
PORT=int(sys.argv[1]) if len(sys.argv)>1 else 8799
LOG=sys.argv[2] if len(sys.argv)>2 else None
def expand(st):
    if "cmd" in st:
        a={"cmd":st["cmd"]}
        if "ask" in st: a.update(sandbox_permissions="require_escalated",justification=st["ask"])
        if "yield" in st: a["yield_time_ms"]=st["yield"]
        return {"custom":"exec","input":"text(await tools.exec_command(%s))"%json.dumps(a)}
    if "patch" in st: return {"custom":"exec","input":"text(await tools.apply_patch(%s))"%json.dumps(st["patch"])}
    if "plan" in st: return {"custom":"exec","input":"text(await tools.update_plan(%s))"%json.dumps({"plan":[{"step":a,"status":b} for a,b in st["plan"]]})}
    return st
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
class H(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def log_message(s,*a): pass
    def do_GET(s):
        b=b'{"models":[],"data":[]}'; s.send_response(200); s.send_header("Content-Length",str(len(b))); s.end_headers(); s.wfile.write(b)
    def do_POST(s):
        raw=s.rfile.read(int(s.headers.get("Content-Length",0)))
        b=json.loads(raw)
        if LOG: open(LOG,"a").write(json.dumps(b)+"\n")
        inp=b.get("input",[]); done=0; steps=[{"say":"No script."}]
        for x in inp:
            if x.get("type")=="message" and x.get("role")=="user":
                t="".join(c.get("text","") for c in x["content"])
                m=re.search(r".*<<<(.*?)>>>",t,re.S)  # the last: a handed-over conversation may have its own
                if m: steps=[expand(x) for x in json.loads(m[1])]; done=0
                elif t.startswith("<hegemon-note>") and done<sum("call" in x or "custom" in x for x in steps): pass  # the app's word in the middle of the work (a step left to the user): it goes on
                elif "<environment_context>" not in t and "instructions" not in t[:60].lower(): steps=[{"say":"Heard: "+t[-300:]}]; done=0
            elif x.get("type") in("function_call_output","custom_tool_call_output"): done+=1
        s.send_response(200); s.send_header("Content-Type","text/event-stream"); s.send_header("Connection","close"); s.end_headers()
        def ev(t,**k):
            s.wfile.write(("event: %s\ndata: %s\n\n"%(t,json.dumps({"type":t,**k}))).encode()); s.wfile.flush()
        rid="resp_%d"%time.time_ns(); ev("response.created",response={"id":rid})
        # steps before each call go with it
        i=0;c=0;todo=[]
        for st in steps:
            if c==done: todo.append(st)
            if "call" in st or "custom" in st:
                c+=1
                if c>done: break
        if "CONTEXT CHECKPOINT" in json.dumps(inp[-1:]): todo=[{"say":"SUMMARY of the talk"}]
        if (b.get("text") or {}).get("format"): # the automatic reviewer's question
            ask=json.dumps(inp[-1:]).split("APPROVAL REQUEST START")[-1]
            no="DENY" in ask and ("NEVER" in ask or not any("manually approved" in p.get("text","") and all(w in p["text"] for w in re.findall(r"[\w.]+\.txt",ask)) for x in inp if x.get("role")=="user" for p in x["content"]))
            todo=[{"say":json.dumps({"outcome":"deny","risk_level":"high","user_authorization":"low","rationale":"The stand-in refuses."} if no else {"outcome":"allow"})}]
        for n,st in enumerate(todo):
            iid="it_%d_%d"%(time.time_ns(),n)
            if "sleep" in st: time.sleep(st["sleep"]); continue
            if "say" in st:
                it={"type":"message","id":iid,"role":"assistant","status":"in_progress","content":[]}
                ev("response.output_item.added",output_index=n,item=it)
                for w in re.findall(r"\S+\s*",st["say"]): ev("response.output_text.delta",item_id=iid,output_index=n,content_index=0,delta=w); time.sleep(.02)
                ev("response.output_item.done",output_index=n,item={**it,"status":"completed","content":[{"type":"output_text","text":st["say"],"annotations":[]}],**({"phase":st["phase"]} if "phase" in st else {})})
            elif "think" in st:
                ev("response.output_item.added",output_index=n,item={"type":"reasoning","id":iid,"summary":[]})
                ev("response.reasoning_summary_part.added",item_id=iid,output_index=n,summary_index=0,part={"type":"summary_text","text":""})
                for w in re.findall(r"\S+\s*",st["think"]): ev("response.reasoning_summary_text.delta",item_id=iid,output_index=n,summary_index=0,delta=w)
                ev("response.output_item.done",output_index=n,item={"type":"reasoning","id":iid,"summary":[{"type":"summary_text","text":st["think"]}],"encrypted_content":"x"})
            elif "call" in st:
                ev("response.output_item.done",output_index=n,item={"type":"function_call","id":iid,"call_id":"call_"+iid,"name":st["call"],"arguments":json.dumps(st["args"]),**({"namespace":st["ns"]} if "ns" in st else {})})
            elif "custom" in st:
                ev("response.output_item.done",output_index=n,item={"type":"custom_tool_call","id":iid,"call_id":"call_"+iid,"name":st["custom"],"input":st["input"]})
        ev("response.completed",response={"id":rid,"usage":{"input_tokens":12000,"input_tokens_details":{"cached_tokens":8000},"output_tokens":300,"output_tokens_details":{"reasoning_tokens":50},"total_tokens":12300}})
        s.close_connection=True
ThreadingHTTPServer(("127.0.0.1",PORT),H).serve_forever()
