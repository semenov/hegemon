"""A scratch server's state: tasks by the clock (docs/projects-list.md, By the clock), in a project and in the general chat.
python3 tools/stage-schedules.py $S; start it with $S/bin first in PATH. Then the app with -demoSchedule list | sch-aaaaa | edit:sch-aaaaa."""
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
H='dddddddd-1111-4222-8333-444444444444'
dump(dict(meta=dict(id=H,project='',title='',created=iso(now-9e7),updated=iso(now-60*m),started=True,prompt_rev=99),items=[
 dict(id='u-sch-ccccc-1',kind='user',text='Что сделано за сутки и что ждёт моего ответа, по всем проектам? Коротко.',state='sent',**{'from':'On schedule'},ts=iso(now-90*m)),
 dict(id='t',kind='text',text='Доброе утро. Вас ждёт один вопрос в garden: оплата картой.\n\nСделано за сутки: корзина больше не теряет товары.',state='done',ts=iso(now-89*m)),dict(id='n',kind='turn',ts=iso(now-89*m),duration_ms=2000)]),'chats/'+H+'.json')
day=1440*m; due=[now-day*n for n in range(1,5)]
def task(key,n,title,status,**more):
    dump(dict(id='sch-aaaaa-%d'%(due[n]//1000),key='hgm-'+key,title=title,text='Проверь резервную копию.',auto=True,by='schedule',created=due[n],project='garden',status=status,order=n,updated=now,events=[dict(at=due[n],kind='added',text='schedule')],**more),'tasks/hgm-'+key+'.json')
task('dnn2aa',3,'Проверить резервную копию','done',done=due[3]+5*m,result='Копия на месте, 2,1 ГБ, читается.')
task('dnn3aa',2,'Проверить резервную копию','done',done=due[2]+5*m,result='Копия на месте.')
task('ask4aa',1,'Проверить резервную копию','needs_you',skipped='Копия за вчера вдвое меньше обычной. Сделать её заново?')
def run(n,key,at=None,over=None): return dict(due=due[n],at=at or due[n],**(dict(over='hgm-'+over) if over else dict(task='sch-aaaaa-%d'%(due[n]//1000),key='hgm-'+key)))
dump([dict(id='sch-aaaaa',project='garden',title='Проверить резервную копию',text='Проверь, что ночная копия на месте и читается. Если всё в порядке, ответь одной строкой.',at=['09:00'],days=[1,2,3,4,5],next=now+day,created=now-9*day,readonly=True,
  runs=[run(0,'',over='ask4aa'),run(1,'ask4aa'),run(2,'dnn3aa',at=due[2]+180*m),run(3,'dnn2aa')]),
 dict(id='sch-bbbbb',project='garden',title='Обновить зависимости',text='Обнови зависимости и прогони тесты.',at=['03:00'],dates=[1,15],paused=True,created=now-9*day),
 dict(id='sch-ccccc',project='',title='Утренняя сводка',text='Что сделано за сутки и что ждёт моего ответа, по всем проектам? Коротко.',at=['09:00'],next=now+day,created=now-9*day,runs=[dict(due=now-90*m,at=now-90*m)])],'schedules.json')
