"""After stage-tasks.py: meds' task with commits in two repositories and a session in two parts; demo, a git project whose
auto mode takes a task with real Claude once the server starts. python3 tools/stage-task-page.py $S"""
import json,sys,time
S=sys.argv[1]+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
f=S+'tasks/hgm-r4wq8n.json'; t=json.load(open(f))
c=lambda h,s: dict(hash=h,subject=s)
sid='bbbbbbbb-0000-4000-8000-000000000001'
t['title'],t['text']='Reminders on the watch','Show the medicine reminders on the watch.'
t['skipped'],t['replies']='The reminder itself works.\n\nShould a missed dose repeat after 10 minutes?',['Yes, repeat','No, once']
t['session']=dict(id=sid)
t['runs']=[dict(started=now-45*m,ended=now-14*m,session=sid,how='blocked',repos=[dict(path='app',branch='main',commits=[c('c09d3e1','Watch: reminders arrive')],unfinished=[dict(name='hgm-r4wq8n',commits=[c('e8820fd','Repeat a missed dose, no timing yet')])]),dict(path='server',branch='main',commits=[c('51b7aa4','Send reminders to the watch too'),c('40a1c55','Keep the time zone with a reminder')])])]
json.dump(t,open(f,'w'))
f=S+'chats/bbbbbbbb-1111-4222-8333-444444444444.json'; d=json.load(open(f)); at=lambda a:iso(now-a*m)
d['items']+=[dict(id='f1',kind='fresh',text='',session=sid,ts=at(45)),dict(id='u9',kind='user',text=t['text'],state='sent',ts=at(45)),dict(id='x9',kind='text',text='The reminder itself works. The rest is on a branch.',state='done',ts=at(15)),dict(id='t9',kind='turn',duration_ms=1860000,ts=at(14)),
 dict(id='f2',kind='fresh',text='',session='other',ts=at(10)),dict(id='u10',kind='user',text='Something else entirely',state='sent',ts=at(9))]
d['items']+=[dict(id='f3',kind='fresh',text='Back to the task: '+t['title'],session=sid,ts=at(8)),dict(id='u11',kind='user',text='Take the time zone from the phone',state='sent',ts=at(8)),dict(id='x11',kind='text',text='It comes from the phone now.',state='done',ts=at(7)),dict(id='t11',kind='turn',duration_ms=60000,ts=at(7))]
d['meta']['session']=sid; json.dump(d,open(f,'w'))
import os,subprocess
p=sys.argv[1]+'/projects/demo'
if not os.path.exists(p):
    os.makedirs(p); open(p+'/README.md','w').write('# Demo\n\nA tiny exmaple project.\n')
    for a in ('init -q -b main','config user.name t','config user.email t@t','add .','commit -qm Start'): subprocess.run(['git','-C',p]+a.split(),check=True)
id='cccccccc-1111-4222-8333-444444444444'
json.dump(dict(meta=dict(id=id,project='demo',title='demo',created=at(200),updated=at(1),model='haiku',auto=dict(on=True)),items=[]),open(S+'chats/'+id+'.json','w'))
json.dump(dict(id='T-demo',key='hgm-d3m2aa',auto=True,title='Fix the typo in the README',text='Fix the typo in the README and commit it.',created=now-3*m,project='demo',status='new',order=0,updated=now,events=[dict(at=now-3*m,kind='added')]),open(S+'tasks/hgm-d3m2aa.json','w'))
