import json,time
import sys; S=sys.argv[1]+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
def task(key,proj,status,order,title,text,age,**k):
    t=dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=status=='new' and order!=1,created=now-age*m,project=proj,status=status,order=order,updated=now,events=[dict(at=now-age*m,kind='added',text=k.get('by',''))]+k.pop('ev',[]),**k)
    json.dump(t,open(S+'tasks/hgm-'+key+'.json','w'),ensure_ascii=False); return t
e=lambda age,kind,text='': dict(at=now-age*m,kind=kind,text=text)
a=task('uuzmj6','hegemon','new',0,'Сообщать Claude о смене рабочей папки','Если мы создали скетч, поработали в нём и потом сделали его проектом, нужно кидать Claude сообщение, что рабочая папка изменилась: путь может влиять на работу.',150)
b=task('xtz35c','hegemon','new',1,"Показывать фоновые задачи Claude и статус сессии",'Нужно место для фоновых задач, которые запускает сам Claude. И автоплей должен учитывать, что ход вернулся, а сессия ещё не закончилась.',90,by='claude',pictures=2,files=[dict(name='notes.txt',size=900)])
task('k7f3xq','hegemon','new',2,'','Fix the typo in the README',5)
task('m2xf7c','hegemon','done',0,'Своё хранилище для задач','Хранить задачи отдельно от чатов.',300,pictures=1,done=now-60*m,result='У каждой задачи свой файл с полной историей. Старые перенесены.',ev=[e(200,'started'),e(180,'step','Прочитал, как задачи хранятся в чате'),e(120,'step','Хранилище готово, тесты проходят'),e(60,'done','У каждой задачи свой файл')])
task('c6hd2p','hegemon','done',1,'Поиск по чатам','Искать и по старым чатам.',320,done=now-80*m,result='Поиск находит и сообщения старых чатов, самые новые сверху.',ev=[e(110,'started'),e(80,'done','Поиск находит и старые чаты')])
task('r4wq8n','meds','needs_you',0,'Напоминания на часах','Сделать напоминания о лекарствах на часах.',200,secrets=1,skipped='Экран и уведомление готовы, лежат в ветке watch.\n\nПовторять пропущенный приём через 10 минут?',replies=['Да, повторять','Нет, один раз'],ev=[e(100,'started'),e(80,'step','Сделал экран для часов'),e(14,'asked','Повторять пропущенный приём через 10 минут?')])
short={k:v for k,v in b.items() if k in('id','key','title','text','created','by','pictures','files')}
def chat(id,proj,items):
    json.dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=5,auto=dict(paused=True)),items=items),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
t=lambda i,kind,text,**k: dict(id=i,kind=kind,text=text,ts=iso(now-90*m),state='done',**k)
chat('aaaaaaaa-1111-4222-8333-444444444444','hegemon',[dict(t('u1','user','И ещё фоновым задачам Claude нужно место получше. Но это потом, не сейчас.'),state='sent'),t('x1','text','Отложил:'),dict(id='task-'+b['id'],kind='task',ts=iso(now-90*m),todo=short),t('x2','text','Продолжаю с поиском по чатам.'),dict(id='n1',kind='turn',ts=iso(now-89*m),duration_ms=9000)])
chat('bbbbbbbb-1111-4222-8333-444444444444','meds',[dict(t('u2','user','Привет'),state='sent'),t('x3','text','Привет!'),dict(id='n2',kind='turn',ts=iso(now-89*m),duration_ms=2000)])
