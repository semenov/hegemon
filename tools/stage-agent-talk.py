# What agents write to each other in the projects' chats, for HegemonUITests/AgentTalkLook (hgm-ywa979).
# python3 tools/stage-agent-talk.py <dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and hegemon.
# mimic: an open question to the user, then a task's question with a long answer, as chats had them before the server marked them.
# meds: a letter from another project, a question of another project's task, one with the user's message in the middle, a failed one.
# steno, relay: live. relay's task (start it) asks steno's chat, which answers for a while.
import json,time,sys,os
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-int(age*m)),state='sent' if kind=='user' else 'done',**k)
turn=lambda i,age,**k: dict(id=i,kind='turn',ts=iso(now-int(age*m)),duration_ms=41000,**k)
tool=lambda i,name,cmd,out,age: dict(id=i,kind='tool',tool='Bash',tool_id=i,input=dict(command=cmd,description=name),result=out,state='done',ts=iso(now-int(age*m)),duration_ms=900)
def chat(id,proj,items,steps=None,**k):
    for d in ('state/chats','state/tasks','projects/'+proj): os.makedirs(R+'/'+d,exist_ok=True)
    if steps: json.dump(steps,open(R+'/projects/'+proj+'/claude-mock.json','w'),ensure_ascii=False)
    json.dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now-30*m),started=True,prompt_rev=99,read_at=now,**k),items=items),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
LONG='''Да, инструмент остался, целиком. Он во временной папке macOS, поэтому сначала скопируйте нужное к себе, вне репозитория:

`T=/var/folders/18/T/tmp.kS3FChwakn`

**Исходник:** `$T/q/crates/probe` (`src/main.rs`, `src/inner.rs`). Это отдельный крейт поверх link, carrier-tls, carrier-quic и qos.

'''+'\n'.join('- `probe step%d` гоняет замеры вперемежку, копирует всё на сервер, обходит минуты наблюдения и убирает за собой.'%i for i in range(1,16))+'\n\nПароли в журналах не записаны.'
chat('eeeeeeee-1111-4222-8333-444444444444','mimic',[
 t('a1','user','Что осталось до выпуска?',50),
 t('a2','text','Осталось выбрать имя: код готов, замеры сделаны.\n\nКак назвать выпуск?\n\n- → Назови «Хамелеон»\n- → Оставь номер',49),turn('a3',49),
 t('u-ln-aaaa-1','user','Остался ли инструмент прошлых замеров, `probe`? Если да, где он лежит и как его запускать: нужны те же замеры на новой сборке.',21,**{'from':'Question from task hgm-j2q7pg of mimic'}),
 t('a4','thinking','Посмотрю во временной папке, журналы замеров должны быть там.',20.9),tool('a5','Найти папку замеров','ls -la $T','probe\nmix.sh',20.8),tool('a6','Прочитать скрипт замеров','cat $T/mix.sh','#!/bin/sh',20.7),
 t('a7','text',LONG,20.4),turn('a8',20.3)])
chat('eeeeeeee-2222-4222-8333-444444444444','meds',[
 t('b1','user','Перенеси в hegemon поиск по чатам и продолжай, когда будет готово.',58),t('b2','text','Передал. Продолжу, как только придёт результат.',57),turn('b3',57),
 t('u-re-bbbb-0','user','**Поиск по чатам** (hgm-c6hd2p)\n\nПоиск находит и сообщения старых чатов.\n\n- самые новые сверху\n- ключ: `search.v2`',40,**{'from':'Done in hegemon'}),
 t('b4','text','Поиск готов, подключаю его к сайту.',39),turn('b5',39),
 t('u-ln-bbbb-1','user','Порт 8080 свободен?',30,**{'from':'Question from task hgm-dm3qrs of site'}),t('b6','text','Нет, он занят: на нём сайт.',29),turn('b7',29,about='u-ln-bbbb-1'),
 t('u-ln-bbbb-2','user','Когда освободится?',20,**{'from':'Question from task hgm-dm3qrs of site'}),t('b8','text','Смотрю расписание.',19.8),
 t('b9','user','А что с резервной копией?',19.7),t('b10','text','Копия сделана ночью. Порт освободится завтра.',19.5),turn('b11',19.4),
 t('u-ln-bbbb-3','user','А порт 9090?',10,**{'from':'Question from task hgm-dm3qrs of site'}),turn('b12',9.9,about='u-ln-bbbb-3',error='API Error: 529 Overloaded')])
chat('eeeeeeee-3333-4222-8333-444444444444','steno',[
 t('c1','user','Как дела с распознаванием?',45),t('c2','text','Всё работает: последняя проверка прошла без ошибок.',44),turn('c3',44)],
 [{"sleep":6},{"cmd":"ls"},{"say":"Модель лежит в `~/models`. "+"Она загружается один раз и живёт в памяти, пока ею пользуются. "*14}])
chat('eeeeeeee-4444-4222-8333-444444444444','relay',[t('d1','user','Привет',46),t('d2','text','Привет!',45),turn('d3',45)],
 [{"cmd":"echo 'Где лежит модель распознавания и сколько она живёт в памяти?' | hegemon task ask steno"},{"cmd":"hegemon task wait"}])
json.dump(dict(id='T-ag4rel',key='hgm-ag4rel',title='Узнать про модель',text='Узнай у steno про модель.',auto=False,created=now-30*m,project='relay',status='new',order=1,updated=now,
 events=[dict(at=now-30*m,kind='added',text='')]),open(S+'tasks/hgm-ag4rel.json','w'),ensure_ascii=False)
