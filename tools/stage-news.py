# News of the tasks in the projects' chats, for HegemonUITests/NewsLook (hgm-evqfh3).
# python3 tools/stage-news.py <dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and hegemon.
# mimic: as in the user's picture (old, no word of what happened), then a card with news of it right above, news with words, several at once.
# HQ: news of what it gave out. steno: a restart, a program's message, moved work. relay: a failed turn, and the user's message in the middle.
import json,time,sys,os
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-int(age*m)),state='sent' if kind=='user' else 'done',**k)
turn=lambda i,age,**k: dict(id=i,kind='turn',ts=iso(now-int(age*m)),duration_ms=7200,cost_usd=0.06,**k)
tool=lambda i,name,cmd,out,age: dict(id=i,kind='tool',tool='Bash',tool_id=i,input=dict(command=cmd,description=name),result=out,state='done',ts=iso(now-int(age*m)),duration_ms=900)
news=lambda i,frm,text,age,*lines: t('u-tn-'+i,'user',text,age,**{'from':frm},**({'news':list(lines)} if lines else {}))
L=lambda what,key=None,title=None,**k: {a:b for a,b in dict(what=what,key=key,title=title,**k).items() if b}
def chat(id,proj,items,**k):
    for d in ('state/chats','state/tasks','projects/'+proj): os.makedirs(R+'/'+d,exist_ok=True)
    json.dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now-30*m),started=True,prompt_rev=99,read_at=now,**k),items=items),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
def task(key,title,status,events,**k):
    x=dict(id='T-'+key[4:],key=key,title=title,text=title+'.',auto=False,created=now-90*m,project='mimic',status=status,order=1,updated=now,events=[dict(at=now-int(a*m),kind=e,text=w) for a,e,w in events],**k)
    json.dump(x,open(S+'tasks/'+key+'.json','w'),ensure_ascii=False); return {a:x[a] for a in ('id','key','title','text','auto','created')}|({'done':x['done'],'result':x['result']} if 'done' in x else {})
os.makedirs(S+'tasks',exist_ok=True)
A=('hgm-6kymca','Новое приветствие: серверы и iPhone вместе'); B=('hgm-ssnqj6','Звонок рядом со скачиванием через QUIC замедлился'); C=('hgm-ctdudp','Серверы: поставить ускорение скачивания'); D=('hgm-dz8dp8','Большая проверка и сравнение с готовыми')
task(*A,'done',[(80,'added',''),(70,'started',''),(41,'done','Готово.')],done=now-41*m,result='Приветствие новое на серверах и на iPhone.')
task(*B,'new',[(80,'added',''),(40.5,'started','')])
c=task(*C,'done',[(80,'added',''),(60,'started',''),(43,'done','')],done=now-43*m,result='Ускорение стоит на обоих серверах: скачивание быстрее вдвое.')
d=task(*D,'done',[(80,'added',''),(39,'started',''),(20,'done','')],done=now-20*m,result='Mimic стоит продолжать.')
card=lambda i,x,age: dict(id=i,kind='task',todo=x,ts=iso(now-int(age*m)))
two='**%s** (%s)\n\n**%s** (%s)'%(A[1],A[0],B[1],B[0])
chat('eeeeeeee-1111-4222-8333-555555555555','mimic',[
 t('a1','user','Поставь ускорение и проверь звонок.',50),t('a2','text','Пока мерили, нашлась одна проблема: рядом с быстрым скачиванием через QUIC звонок стал запаздывать сильнее. Повторная проверка уже в очереди (hgm-ssnqj6).',49),turn('a3',49),
 card('task-1',c,43),
 news('1','Tasks',two,40),t('a4','thinking','Обе задачи правят соседние места.',39.9),tool('a5','Предупредить задачу о соседних работах',"hegemon task answer hgm-ssnqj6 <<'EOF'",'Passed on.',39.8),turn('a6',39.7,state='quiet'),
 t('a7','user','Хорошо.',30),t('a8','text','Продолжаю следить.',29.9),turn('a9',29.9),
 card('task-2',d,20),
 news('2','A task is done','**%s** (%s)'%(D[1],D[0]),19,L('done',*D)),tool('b1','Прочитать отчёт','hegemon task show hgm-dz8dp8','…',18.9),tool('b2','Поставить следующую задачу','hegemon task add','Added.',18.8),turn('b3',18.7,state='quiet'),
 news('3','Tasks','…',10,L('started',*B),L('asks','hgm-aaaaaa','Имя для выпуска'),L('failed','hgm-bbbbbb','Сборка для iPad'),L('waits','hgm-cccccc','Документация'),L('held')),
 tool('b4','Посмотреть, почему сорвалась сборка','hegemon task show hgm-bbbbbb','…',9.9),t('b5','text','Сборка для iPad не вышла: кончилось место на диске. Освободил его и запустил её снова.',9.7),turn('b6',9.6)])
chat('eeeeeeee-2222-4222-8333-555555555555','',[
 t('c1','user','Пусть сайт и приложение выйдут вместе.',58),t('c2','text','Поставил обе задачи.',57),turn('c3',57),
 news('4','Done in mimic-site','**mimic-site**: Сделать и выложить сайт (hgm-fsfmeu)',30),tool('c4','Запустить выпуск приложения','hegemon task start hgm-a2b3c4','Started.',29.8),turn('c5',29.7,state='quiet')])
chat('eeeeeeee-3333-4222-8333-555555555555','steno',[
 t('d1','user','Перенеси словарь.',58),t('d2','text','Переношу.',57),turn('d3',57),
 t('d4','user','Go on.',50,**{'from':'After a restart'}),t('d5','text','Перенёс.',49),turn('d6',49),
 news('s5','Message from Ночная проверка','Все сто записей распознаны',30),tool('d7','Записать итог','echo ok >> log','',29.9),turn('d8',29.8,state='quiet'),
 t('u-7777-1','user','Проверь, что словарь читается.',20,**{'from':'From HQ'}),t('d9','text','Читается.',19),turn('d10',19)])
chat('eeeeeeee-4444-4222-8333-555555555555','relay',[
 t('e1','user','Привет',46),t('e2','text','Привет!',45),turn('e3',45),
 news('6','A task has failed','**Нагрузка** (hgm-dddddd)',30,L('failed','hgm-dddddd','Нагрузка')),tool('e4','Посмотреть журнал','tail log','…',29.9),turn('e5',29.8,error='API Error: 529 Overloaded'),
 news('7','A task has started','**Нагрузка** (hgm-dddddd)',20,L('started','hgm-dddddd','Нагрузка')),tool('e6','Проверить очередь','hegemon task list','…',19.9),t('e7','user','А что с диском?',19.8),tool('e8','Посмотреть место на диске','df -h','…',19.7),t('e9','text','Места хватает.',19.6),turn('e10',19.5)])
