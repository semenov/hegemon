"""One chat (dddddddd-...) with one task whose history has short, long and very long entries, for
TaskScreen/testHistory. The scratch server stopped: python3 tools/stage-task-history.py $S [days]
With "days" there are entries of earlier days before those, for TaskScreen/testHistoryDays."""
import json,os,sys,time
S=sys.argv[1]; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('state/chats','state/tasks','projects/log'): os.makedirs(S+'/'+d,exist_ok=True)
id='dddddddd-1111-4222-8333-444444444444'
json.dump(dict(meta=dict(id=id,project='log',title='log',created=iso(now-200*m),updated=iso(now),model='haiku',auto=dict(on=False)),items=[]),open(S+'/state/chats/'+id+'.json','w'))
e=lambda age,kind,text='': dict(at=now-age*m,kind=kind,text=text)
one='Причина целиком: карточки округляются шире колонки, она растёт на каждом проходе, кеш раскладки не вмещает три ширины, и все тексты чата измеряются заново. '
ev=[e(60,'added'),e(50,'started'),e(48,'step','Прочитал код'),e(44,'step',one+'Исправляю в hgm-k7f3xq, строки держатся ширины колонки. Конец записи.'),
 e(40,'step',(one*2)+'Конец записи в десяток строк.'),e(30,'step','Long: '+one*8+'Самый конец.'),e(20,'step','Проверяю под потоком ответа'),
 dict(e(16,'freed','Замеры закончились, а команда не вышла.'),who='chat'),dict(e(14,'stopped','Ходит по кругу: третий раз собирает одно и то же.'),who='chat'),e(12,'started'),
 e(10,'asked','Оставить так?')]
if 'days' in sys.argv[2:]:
    t=time.localtime(); at=lambda back,h,mi: int(time.mktime((t.tm_year,t.tm_mon,t.tm_mday-back,h,mi,0,0,0,-1))*1000)
    d=lambda back,h,mi,kind,text='': dict(at=at(back,h,mi),kind=kind,text=text)
    ev=[d(400,23,48,'added'),d(3,11,11,'started'),d(3,20,0,'step','Коротко'),d(1,0,2,'step',one+'Первая запись дня, длинная.'),d(1,1,11,'step','Ещё одна'),d(1,22,58,'step',one)]+ev
json.dump(dict(id='T-log',key='hgm-l2g4aa',title='Чат дёргается при прокрутке',text='Найти, почему.',created=now-60*m,project='log',status='needs_you',skipped='Оставить так?',order=0,updated=now,events=ev),open(S+'/state/tasks/hgm-l2g4aa.json','w'),ensure_ascii=False)
