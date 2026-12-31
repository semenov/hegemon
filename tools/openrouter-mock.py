"""A stand-in for OpenRouter, to try OpenCode's paid models without spending: the real `opencode` runs, only what it (and
our servers: the gate, the balance, the relay's names) asks OpenRouter for is answered here. How to use it: docs/opencode.md, "OpenRouter, trying it".

usage: openrouter-mock.py [port] [requests.jsonl]

The model does what the last user message says, a JSON list of steps between <<< and >>>:
  {"say": "text"}  {"sleep": 2}  {"cmd": "ls"}
Anything else it repeats back. Each answer costs $0.01. The gate allows all, a new project is called "stand-in".
The balance is in the file <requests.jsonl>.credits (the credits bought, 10 without it); once they're spent every answer is a 402, as OpenRouter's.
"""
import json,os,re,sys,time
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
PORT=int(sys.argv[1]) if len(sys.argv)>1 else 8798
LOG=sys.argv[2] if len(sys.argv)>2 else None
COST=.01
MODELS=["~deepseek/deepseek-flash-latest","~z-ai/glm-flash-latest","minimax/minimax-m3.1-flash","~deepseek/deepseek-pro-latest","~moonshotai/kimi-pro-latest"]
spent=0.
def bought():
    try: return float(open(LOG+".credits").read())
    except Exception: return 10.
def text(c): return c if isinstance(c,str) else "".join(p.get("text","") for p in c or [])
class H(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def log_message(s,*a): pass
    def send(s,code,o):
        b=json.dumps(o).encode(); s.send_response(code); s.send_header("Content-Type","application/json"); s.send_header("Content-Length",str(len(b))); s.end_headers(); s.wfile.write(b)
    def do_GET(s):
        if s.path.endswith("/credits"): return s.send(200,{"data":{"total_credits":bought(),"total_usage":spent}})
        if s.path.endswith("/key"): return s.send(200,{"data":{"usage_daily":spent,"usage_weekly":spent,"usage_monthly":spent}})
        # OpenCode asks which models there are, and has no way to one that isn't named.
        print("GET",s.path,flush=True)
        s.send(200,{"data":[{"id":m,"name":m,"created":1789344000,"context_length":1000000,"architecture":{"input_modalities":["text"],"output_modalities":["text"]},"pricing":{"prompt":"0.00000002","completion":"0.0000001"},"top_provider":{"context_length":1000000,"max_completion_tokens":64000},"supported_parameters":["tools","reasoning"]} for m in MODELS]})
    def do_POST(s):
        global spent
        b=json.loads(s.rfile.read(int(s.headers.get("Content-Length",0))))
        if LOG: open(LOG,"a").write(json.dumps(b)+"\n")
        if spent+COST>bought()+1e-9:
            return s.send(402,{"error":{"message":"Insufficient credits. Add more using https://openrouter.ai/settings/credits","code":402}})
        spent+=COST
        ms=b.get("messages",[]); usage={"prompt_tokens":1200,"completion_tokens":30,"total_tokens":1230,"cost":COST}
        if not b.get("stream"): # ours: the gate wants JSON, a name is a word
            say=json.dumps({"allow":True,"reason":"The stand-in allows."}) if b.get("response_format") else "stand-in"
            return s.send(200,{"id":"x","model":b.get("model"),"choices":[{"index":0,"message":{"role":"assistant","content":say},"finish_reason":"stop"}],"usage":usage})
        steps,done=[{"say":"No script."}],0
        for m in ms:
            if m.get("role")=="user":
                t=text(m["content"]); f=re.search(r".*<<<(.*?)>>>",t,re.S)
                steps,done=(json.loads(f[1]) if f else [{"say":"Heard: "+t[-300:]}]),0
            elif m.get("role")=="tool": done+=1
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
