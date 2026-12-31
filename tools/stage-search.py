# A long chat to look for words in, for HegemonUITests/ChatSearching (hgm-kbkvgr): python3 tools/stage-search.py <empty dir>, the scratch
# server stopped; `projects_dir` in its config.json is <dir>/projects, and <dir>/bin, first in PATH, has tools/claude-mock.py as claude.
import json,os,sys,time
S=sys.argv[1]; now=time.time(); ID="cccccccc-5555-4222-8333-444444444444"
for d in ("state/chats","projects/harbor"): os.makedirs(f"{S}/{d}",exist_ok=True)
iso=lambda ago: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(now-ago*60))
items=[]
def add(ago,kind,**k): items.append(dict(id=f"i{len(items):04}",kind=kind,ts=iso(ago),**k))
def turn(ago,q,a):
    add(ago,"user",text=q,state="sent"); add(ago,"tool",tool="Bash",input={"command":"make test"},state="done",tool_id=f"t{len(items)}",result="ok")
    add(ago-1,"text",text=a,state="done"); add(ago-1,"turn",duration_ms=60000)
filler="Проверил причал и расписание судов: всё на месте, правок не понадобилось. Дальше по списку идут погрузка и журнал."
for n in range(300):
    ago=30000-n*60
    if n==60: turn(ago,"Каким цветом красим маяк?","Решили так.\n\n"+"\n\n".join(f"Пункт {i}. "+filler for i in range(1,16))+"\n\nВывод: маяк красим в **бирюзовый**, зелёный оставляем бую.\n\n"+"\n\n".join(f"Ещё {i}. "+filler for i in range(1,6)))
    elif n==200: turn(ago,"Запиши цвет в настройки","Записал:\n\n```yaml\nlighthouse:\n  color: бирюзовый\n```\n\n| Что | Цвет |\n|---|---|\n| Маяк | бирюзовый |\n| Буй | зеленый |")
    else: turn(ago,f"Вопрос {n} о гавани",f"Ответ {n}. {filler}")
add(9000,"fresh",text="New session: Claude starts fresh")
turn(50,"А зелёный буй где?","Буй у входа в гавань. Маяк, напомню, бирюзовый.")
json.dump(dict(meta=dict(id=ID,project="harbor",title="harbor",created=iso(40000),updated=iso(49),started=True,prompt_rev=99,context_tokens=87000,context_window=1000000),items=items),open(f"{S}/state/chats/{ID}.json","w"),ensure_ascii=False)
