"""A scratch server's state: a list of tasks some of which the manager has moved (docs/projects-list.md, The order).
python3 tools/stage-order.py $S; start it with $S/bin first in PATH (a `claude` that only sleeps). Then HegemonUITests/MovedTasks."""
import json,time,sys,os
S=sys.argv[1]; St=S+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('state/chats','state/tasks','projects/garden','bin'): os.makedirs(S+'/'+d,exist_ok=True)
open(S+'/bin/claude','w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S+'/bin/claude',0o755)
json.dump(dict(projects_dir=S+'/projects'),open(S+'/config.json','w'))
A='aaaaaaaa-1111-4222-8333-444444444444'
def dump(o,p): json.dump(o,open(St+p,'w'),ensure_ascii=False)
dump(dict(meta=dict(id=A,project='garden',title='garden',created=iso(now-9e7),updated=iso(now),started=True,prompt_rev=99,auto=dict(paused=True)),items=[
 dict(id='u',kind='user',text='Привет',state='sent',ts=iso(now-90*m)),dict(id='t',kind='text',text='Привет!',state='done',ts=iso(now-90*m)),dict(id='n',kind='turn',ts=iso(now-89*m),duration_ms=2000)]),'chats/'+A+'.json')
def task(key,order,title,by=None,to='',why=''):
    ev=[dict(at=now-300*m,kind='added',text='chat')]
    p={}
    if by:
        p=dict(place=dict(at=now-9*m,by=by,to=to,why=why,rank=1 if to=='first' else 7,**{'from':7}))
        ev.append(dict(at=now-9*m,kind='moved',text=why,who=by,place=to))
    dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=title+'.',auto=True,created=now-300*m,project='garden',status='new',order=order,updated=now,events=ev,**p),'tasks/hgm-'+key+'.json')
task('fix2aa',0,'Корзина теряет товары','chat','first','Без этого никто не может оформить заказ, а жалоб за утро уже пять.')
task('map3bb',1,'Карта проезда')
task('pay4cc',2,'Оплата картой','chat','before hgm-cat5dd','Её ждёт проект shop')
task('cat5dd',3,'Каталог растений по сезонам')
task('big6ee',4,'Новый вид всего сайта','hq','last','Крупная и не срочная')
