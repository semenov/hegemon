# A scratch server, stopped: tasks of the project site that have asked tasks of hegemon, which has no free place.
# python3 tools/stage-asked.py $S; start it with $S/bin first in PATH (a `claude` that only sleeps): hgm-an5wer then answers now,
# hgm-pl4ces has to work for its answer and waits for a place. Then HegemonUITests/AskedTasksLook (docs/other-projects.md).
import json,time,sys,os
S=sys.argv[1]; St=S+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('state/chats','state/tasks','state/links','projects/hegemon','projects/site','bin'): os.makedirs(S+'/'+d,exist_ok=True)
open(S+'/bin/claude','w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S+'/bin/claude',0o755)
A,C='aaaaaaaa-1111-4222-8333-444444444444','cccccccc-1111-4222-8333-444444444444'
e=lambda age,kind,text='',**k: dict(at=now-age*m,kind=kind,text=text,**k)
def dump(o,p): json.dump(o,open(St+p,'w'),ensure_ascii=False)
def chat(id,proj,**k): dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=99,**k),items=[
 dict(id='u',kind='user',text='Привет',state='sent',ts=iso(now-90*m)),dict(id='t',kind='text',text='Привет!',state='done',ts=iso(now-90*m)),dict(id='n',kind='turn',ts=iso(now-89*m),duration_ms=2000)]),'chats/'+id+'.json')
def room(n,of,proj,key):
    id='dddddddd-1111-4222-8333-44444444444%d'%n; chat(id,proj,of=of,task='T-'+key,session=id); return id
def task(key,proj,order,title,text,ev,**k): dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=True,created=now-60*m,project=proj,status='new',order=order,updated=now,events=ev,**k),'tasks/hgm-'+key+'.json')
side=lambda chat,name,key,title: dict(chat=chat,project=name,name=name,task='T-'+key,key='hgm-'+key,title=title)
def asked(n,key,title,sub,subtitle,question,quick,**k):
    l='link-'+key
    task(key,'hegemon',n,title,title+' по заметкам проекта и проверить, что всё работает.',[e(60,'added',''),e(50,'started','claude'),e(48,'step','Собрал и проверил на чистом Маке'),
      e(30,'needs','hgm-'+sub+' '+subtitle,who='site'),e(28,'waits','hgm-'+sub+' '+subtitle,who='site')],sent=True,tries=1,room=room(n,A,'hegemon',key),**k)
    task(sub,'site',n,subtitle,subtitle+' на странице, в обоих языках.',[e(30,'added','claude',who='hegemon'),e(29,'started','claude'),e(27,'asked',question)],sent=True,tries=1,by='claude',
      room=room(n+4,C,'site',sub),parked=True,relay=l,asked=question,**{'for':[l]})
    dump(dict(id=l,kind='need',created=now-30*m,to=dict(chat=C,project='site',name='site'),text=subtitle,tasks=[dict(id='T-'+sub,key='hgm-'+sub,title=subtitle,told='asks: '+question[:200])],
      replies=[dict(at=now-27*m,how='asks',key='hgm-'+sub,title=subtitle,text=question,quick=quick)],**{'from':side(A,'hegemon',key,title)}),'links/'+l+'.json')
chat(A,'hegemon'); chat(C,'site')
task('run111','hegemon',0,'Лента по всем проектам','Собрать ленту событий.',[e(60,'added','')],go=True)
asked(1,'an5wer','Выпустить новую версию','sb1aaa','Поправить текст об установке','Правка готова, но выложить сайт не дала проверка команд.\n\nМожно выложить сайт с новым текстом?',0,alone=True,parked=True)
asked(2,'pl4ces','Перенести главную страницу','sb2bbb','Поменять адрес в меню','Какой адрес будет у новой главной страницы?',2,go=True)
task('fresh1','hegemon',3,'Поиск по заметкам','Искать и в заметках.',[e(5,'added','')])
