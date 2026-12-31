"""A stand-in for the models of OpenCode Go, to try OpenCode without using the subscription up: the real `opencode` runs, only what it asks
the subscription's models for is answered here. How to use it: docs/opencode.md, "Trying it without the subscription".

usage: opencode-mock.py [port] [requests.jsonl]

The model does what the last user message says, a JSON list of steps between <<< and >>>:
  {"say": "text"}  {"sleep": 2}  {"cmd": "ls"}
Anything else it repeats back. Our gate's question it answers with "allow", the one for a project's name with "stand-in".
"""
import json,re,sys,time
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
PORT=int(sys.argv[1]) if len(sys.argv)>1 else 8798
LOG=sys.argv[2] if len(sys.argv)>2 else None
def ours(ms): # the gate wants JSON, a name is a word
    t="".join(text(m.get("content")) for m in ms)
    if "You review one step an AI coding agent" in t: return json.dumps({"allow":True,"reason":"The stand-in allows."})
    if "<message>" in t and "<<<" not in t: return "stand-in"
def text(c): return c if isinstance(c,str) else "".join(p.get("text","") for p in c or [])
class H(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def log_message(s,*a): pass
    def send(s,code,o):
        b=json.dumps(o).encode(); s.send_response(code); s.send_header("Content-Type","application/json"); s.send_header("Content-Length",str(len(b))); s.end_headers(); s.wfile.write(b)
    def do_GET(s): s.send(200,{"data":[]}) # which models there are OpenCode knows itself
    def do_POST(s):
        b=json.loads(s.rfile.read(int(s.headers.get("Content-Length",0))))
        if LOG: open(LOG,"a").write(json.dumps(b)+"\n")
        ms=b.get("messages",[]); usage={"prompt_tokens":1200,"completion_tokens":30,"total_tokens":1230}
        if not b.get("stream"):
            say=ours(ms) or "stand-in"
            return s.send(200,{"id":"x","model":b.get("model"),"choices":[{"index":0,"message":{"role":"assistant","content":say},"finish_reason":"stop"}],"usage":usage})
        steps,done=[{"say":"No script."}],0
        for m in ms:
            if m.get("role")=="user":
                t=text(m["content"]); f=re.search(r".*<<<(.*?)>>>",t,re.S)
                steps,done=(json.loads(f[1]) if f else [{"say":"Heard: "+t[-300:]}]),0
            elif m.get("role")=="tool": done+=1
        if ours(ms): steps,done=[{"say":ours(ms)}],0
        s.send_response(200); s.send_header("Content-Type","text/event-stream"); s.send_header("Connection","close"); s.end_headers()
        def ev(delta,fin=None,**k):
            s.wfile.write(("data: "+json.dumps({"id":"x","object":"chat.completion.chunk","model":b.get("model"),"choices":[{"index":0,"delta":delta,"finish_reason":fin}],**k})+"\n\n").encode()); s.wfile.flush()
        c,fin=0,"stop"
        for st in steps:
            now=c==done
            if "sleep" in st and now: time.sleep(st["sleep"])
            if "say" in st and now:
                for w in re.findall(r"\S+\s*",st["say"]): ev({"role":"assistant","content":w}); time.sleep(.02)
            if "cmd" in st:
                if now:
                    ev({"role":"assistant","tool_calls":[{"index":0,"id":"call_%d"%time.time_ns(),"type":"function","function":{"name":"shell","arguments":json.dumps({"command":st["cmd"]})}}]}); fin="tool_calls"
                c+=1
                if c>done: break
        ev({},fin); ev({},None,usage=usage); s.wfile.write(b"data: [DONE]\n\n"); s.close_connection=True
ThreadingHTTPServer(("127.0.0.1",PORT),H).serve_forever()
