# After stage-tasks.py, the scratch server stopped: a third project, site, whose task waits for two others;
# and its chat with what other agents wrote.
# python3 tools/stage-links.py $S; then HegemonUITests/LinkedTasksLook (docs/other-projects.md, Work for one another).
import json,time,sys,os
S=sys.argv[1]+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
os.makedirs(S+'links',exist_ok=True); os.makedirs(sys.argv[1]+'/projects/site',exist_ok=True)
e=lambda age,kind,text='',**k: dict(at=now-age*m,kind=kind,text=text,**k)
def task(key,proj,title,text,ev,**k):
    json.dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=True,created=now-60*m,project=proj,status='new',order=5,updated=now,events=ev,**k),open(S+'tasks/hgm-'+key+'.json','w'),ensure_ascii=False)
side=lambda chat,name,key='',title='': dict(chat=chat,project=name,name=name,**(dict(task='T-'+key,key='hgm-'+key,title=title) if key else {}))
A,B,C='aaaaaaaa-1111-4222-8333-444444444444','bbbbbbbb-1111-4222-8333-444444444444','cccccccc-1111-4222-8333-444444444444'
site=side(C,'site','st1abc','Выложить сайт')
def link(id,to,key,title,told):
    json.dump(dict(id=id,kind='need',created=now-20*m,**{'from':site},to=to,text=title,tasks=[dict(id='T-'+key,key='hgm-'+key,title=title,told=told)]),open(S+'links/'+id+'.json','w'),ensure_ascii=False)
link('link-one',side(A,'hegemon'),'fr2mnp','Освободить главную страницу','paused')
link('link-two',side(B,'meds'),'dm3qrs','Разделить домен между двумя приложениями','paused')
task('st1abc','site','Выложить сайт','Выложи сайт на главную страницу домена.',[e(60,'added',''),e(50,'started','claude'),e(48,'agreed','выложить сайт и убрать старую главную страницу'),
 e(45,'inquired','Кто сейчас отвечает на главной странице?',who='hegemon'),e(44,'heard','Главную отдаёт relay, её можно убрать.',who='hegemon'),
 e(30,'needs','hgm-fr2mnp Освободить главную страницу',who='hegemon'),e(29,'needs','hgm-dm3qrs Разделить домен между двумя приложениями',who='meds'),
 e(28,'waits','hgm-fr2mnp Освободить главную страницу; hgm-dm3qrs Разделить домен между двумя приложениями',who='hegemon, meds')],parked=True)
task('fr2mnp','hegemon','Освободить главную страницу','Убрать обработчик главной, остальные пути оставить.',[e(30,'added','claude',who='site')],by='claude',**{'for':['link-one']})
task('dm3qrs','meds','Разделить домен между двумя приложениями','Разрешить двум приложениям один домен.',[e(29,'added','claude',who='site')],by='claude',**{'for':['link-two']})
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-age*m),state='sent' if kind=='user' else 'done',**k)
json.dump(dict(meta=dict(id=C,project='site',title='site',created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=21,auto=dict(paused=True)),items=[
 t('s1','user','Перенеси в hegemon поиск по чатам и продолжай, когда будет готово.',58),t('s2','text','Передал. Продолжу, как только придёт результат.',57),
 t('s3','user','**Поиск по чатам** (hgm-c6hd2p)\n\nПоиск находит и сообщения старых чатов.\n\n- самые новые сверху\n- ключ: `search.v2`',40,**{'from':'Done in hegemon'}),
 t('s4','text','Поиск готов, подключаю его к сайту.',39),
 t('s5','user','Порт 8080 свободен?',20,**{'from':'Question from task hgm-dm3qrs of meds'}),t('s6','text','Нет, он занят: на нём сайт.',19),
 dict(id='s7',kind='turn',ts=iso(now-19*m),duration_ms=9000)]),open(S+'chats/'+C+'.json','w'),ensure_ascii=False)
