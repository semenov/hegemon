# A chat with every kind of row, for a look at how they read (InRussian): python3 tools/stage-chat.py <scratch dir>, the
# scratch server stopped; it needs <dir>/state/chats and <dir>/projects/showcase.
import json,sys,time
S=sys.argv[1]; now=time.time(); ID="cccccccc-1111-4222-8333-444444444444"
iso=lambda ago: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(now-ago*60))
items=[]
def add(ago,kind,**k): items.append(dict(id=f"i{len(items)}",kind=kind,ts=iso(ago),**k))
def tool(ago,name,inp,**k): add(ago,"tool",tool=name,input=inp,state="done",tool_id=f"t{len(items)}",result="готово",**k)
P="/Users/x/Dev/hegemon/"
add(4400,"user",text="Старое сообщение",state="sent"); add(4399,"text",text="Старый ответ",state="done"); add(4399,"turn",duration_ms=65000,cost_usd=0.4)
add(4300,"fresh",text="New session: Claude starts fresh")
add(1500,"user",text="Вчерашнее",state="sent",**{"from":"Moved from Planning"}); add(1499,"text",text="Ответ",state="done"); add(1499,"turn",duration_ms=4200,cost_usd=0.02,error="Reached the turn limit")
add(200,"compact",text="Conversation compacted: 310k → 21k tokens",summary="Что обсуждали и что решили.\n\nВторой абзац.")
add(50,"user",text="Поправь список и прогони тесты",state="sent"); add(49,"thinking",text="",state="done",duration_ms=14000)
tool(48,"Bash",{"command":"cat backend/tasks.go"})
tool(47,"Bash",{"command":"python3 - <<'E'\np='chat.go'; s=open(p).read()\nopen(p,'w').write(s)\nE\ngo test ./..."},duration_ms=75000)
tool(46,"Read",{"file_path":P+"backend/chat.go"})
tool(45,"Edit",{"file_path":P+"backend/chat.go","old_string":"a","new_string":"b\nc"},duration_ms=5000)
tool(44,"Write",{"file_path":P+"notes.md","content":"\n".join("line %d"%i for i in range(60))})
tool(43,"Grep",{"pattern":"setStatus","path":"backend"}); tool(43,"WebFetch",{"url":"https://example.com/x"}); tool(42,"WebSearch",{"query":"swift observation"})
tool(41,"Agent",{"description":"","subagent_type":"Explore"})
tool(41,"Bash",{"command":"make build","description":"Собрать проект"},bg=dict(task="b1",status="failed",summary="failed with exit code 2"))
add(40,"text",text="Готово, вот код:\n\n```\nabc\n```\n\n[чат](x)",state="done")
add(40,"notice",text="Background command “Собрать проект” failed (exit code 2)"); add(39,"notice",text="Switched to the default model")
add(38,"notice",text="Claude stopped unexpectedly: signal: killed",state="error"); add(37,"notice",text="Moved to meds",chat="bbbbbbbb-1111-4222-8333-444444444444")
add(36,"ask",tool="Bash",input={"command":"rm -rf build"},state="denied",request_id="r1"); add(35,"turn",duration_ms=734000,cost_usd=1.23)
add(3,"user",text="А ещё добавь поиск",state="queued"); items[-1]["id"]="u-queued"
json.dump(dict(meta=dict(id=ID,project="showcase",title="showcase",created=iso(5000),updated=iso(3),started=True,prompt_rev=5,context_tokens=187000,context_window=1000000,model_id="claude-opus-5-6"),items=items),open(f"{S}/state/chats/{ID}.json","w"),ensure_ascii=False)
