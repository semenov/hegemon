# What programs sent (hegemon send), for a look at it: a chat with a message and a task from a program.
# python3 tools/stage-send.py <dir>, the scratch server stopped; then HegemonUITests/SendLook (docs/other-projects.md, hegemon send).
import json,time,sys,os
S=sys.argv[1]+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('chats','tasks','../projects/homebase'): os.makedirs(S+d,exist_ok=True)
A='dddddddd-1111-4222-8333-444444444444'
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-age*m),state='sent' if kind=='user' else 'done',**k)
json.dump(dict(meta=dict(id=A,project='homebase',title='homebase',created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=24,auto=dict(paused=True)),items=[
 t('a1','user','О сбоях бэкапа говори сразу.',58),t('a2','text','Хорошо.',57),dict(id='a3',kind='turn',ts=iso(now-57*m),duration_ms=3000),
 t('a4','user','Бэкап упал: на диске `backup` кончилось место.\n\nЖурнал: /tmp/backup.log',12,**{'from':'Message from Ночной бэкап'}),
 t('a5','text','Ночной бэкап не прошёл: на диске кончилось место. Прошлая копия цела.',11),
 dict(id='a6',kind='turn',ts=iso(now-11*m),duration_ms=9000)]),open(S+'chats/'+A+'.json','w'),ensure_ascii=False)
json.dump(dict(id='T-send',key='hgm-sn2dqk',title='Освободить место для бэкапа',text='Посмотри, что занимает диск backup.',auto=True,created=now-10*m,project='homebase',status='new',order=1,updated=now,by='script',
 events=[dict(at=now-10*m,kind='added',text='script',who='Ночной бэкап')]),open(S+'tasks/hgm-sn2dqk.json','w'),ensure_ascii=False)
