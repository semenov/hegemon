# After stage-tasks.py, the scratch server stopped: task keys in every kind of text of lunokod's chat,
# leading to an open task here, another project's, one finished long ago (past the 30 the app has) and
# none. python3 tools/stage-task-links.py $S; then LunokodUITests/TaskLinks.
import json,time,sys
S=sys.argv[1]+'/state/'; now=int(time.time()*1000); day=86400000
def done(key,title,at,result,**k):
    json.dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=k.get('text','Text of '+title),created=at-day,project='lunokod',status='done',order=0,updated=now,done=at,result=result,
        events=[dict(at=at-day,kind='added'),dict(at=at-1000,kind='step',text='Same cause as hgm-r4wq8n'),dict(at=at,kind='done',text=result)]),open(S+'tasks/hgm-'+key+'.json','w'))
for i in range(32): done('fff%s%s%s'%('abcdefgh'[i//8],'abcdefgh'[i%8],'z'),'Filler %d'%i,now-2*day-i*1000,'Done.')
done('oldabc','The oldest task',now-60*day,'It went on in `hgm-m2xf7c`, see also hgm-uuzmj6.',text='Go on from hgm-r4wq8n')
f=S+'chats/aaaaaaaa-1111-4222-8333-444444444444.json'; c=json.load(open(f))
ts=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(now/1000-3600))
t=lambda i,kind,text,**k: dict(id=i,kind=kind,text=text,ts=ts,state='done',**k)
# Lines a little longer each: a key nobody knows at every place by the right edge, in an answer, a message and a table.
ladder=['w'*n+' and hgm-zzzzyy' for n in range(8,30,2)]
c['items']+=[t('w1','text','\n\n'.join(ladder)+'\n\n| Where | Task |\n|---|---|\n'+'\n'.join('| %s | see %s hgm-zzzzyy |'%('long words here '*3,'x'*n) for n in(3,6,9,12))),
 dict(t('w2','user','\n'.join(ladder)),state='sent'),dict(id='w3',kind='turn',ts=ts,duration_ms=9000)]
c['items']+=[dict(t('k4','user','A longer message of mine that wraps over a few lines, with hgm-r4wq8n in the middle of it and hgm-oldabc at its end'),state='sent'),
 dict(id='k5',kind='notice',ts=ts,text='A notice about hgm-uuzmj6'),
 dict(t('k1','user','What about hgm-uuzmj6?'),state='sent'),
 t('k2','text','The fix is in the task list as hgm-uuzmj6 and will start on its own.\n\n- another project: `hgm-r4wq8n`\n- long done: **hgm-oldabc**\n- nowhere: HGM-ZZZZZZ\n- a command: `git log --grep hgm-uuzmj6`\n- a link: [the site](https://example.com)\n\n| Task | State |\n|---|---|\n| hgm-m2xf7c | done |\n| `hgm-xtz35c` | open |'),
 dict(id='k3',kind='turn',ts=ts,duration_ms=9000)]
json.dump(c,open(f,'w'),ensure_ascii=False)
f=S+'tasks/hgm-k7f3xq.json'; k=json.load(open(f)); k['text']='hgm-m2xf7c broke it, fix the typo in the README\n\n'+'\n'.join(ladder); json.dump(k,open(f,'w'),ensure_ascii=False)
