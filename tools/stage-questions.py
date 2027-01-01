# A chat's question that stays over the field whatever comes after it, for LunokodUITests/QuestionStays (hgm-cdvnxa).
# python3 tools/stage-questions.py <dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and lunokod.
# mimic: a question from before the server kept them, then news and the chat's words about them. meds: two questions, long ones.
# steno: a question that is the last word; live: "lunokod send steno --from X words" while it's open brings news, which the chat speaks of.
# booster: the last word, a long answer with three buttons, a task by the field (hgm-zcywqf); two old, answered questions above. clock: the same with one long sentence asked.
# atlas: four replies, a question a screen can hold, a finished task's card after it (hgm-vx2fx7). files: the same, but so many cards after it that the question is out of sight at the chat's end.
# From an agent's session that goes to the REAL server, whatever LUNOKOD_STATE says: LUNOKOD_SOCKET=<dir>/state/local.sock, and LUNOKOD_CHAT unset.
import json,time,sys,os
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-int(age*m)),state='sent' if kind=='user' else 'done',**k)
turn=lambda i,age,**k: dict(id=i,kind='turn',ts=iso(now-int(age*m)),duration_ms=41000,**k)
def chat(id,proj,items,steps=None,**k):
    for d in ('state/chats','projects/'+proj): os.makedirs(R+'/'+d,exist_ok=True)
    if steps: json.dump(steps,open(R+'/projects/'+proj+'/claude-mock.json','w'),ensure_ascii=False)
    json.dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now-3*m),started=True,prompt_rev=99,read_at=now,**k),items=items),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
news=lambda i,title,age: t('u-tn-'+i,'user','**'+title+'**',age,**{'from':'A task is done'})
chat('ffffffff-1111-4222-8333-444444444444','mimic',[
 t('a1','user','Что осталось до выпуска?',50),
 t('a2','text','Осталось выбрать имя: код готов, замеры сделаны.\n\nКак назвать выпуск?\n\n- → Назови «Хамелеон»\n- → Оставь номер',49),turn('a3',49),
 news('1','Собрать установщик',20),t('a4','text','Установщик собран: 12 МБ, ставится одной командой.',19.9),turn('a5',19.8),
 news('2','Проверить на чистом Маке',9),t('a6','text','На чистом Маке всё поставилось с первого раза. Осталось обновить описание, это уже делается.',8.9),turn('a7',8.8)],
 [{"sleep":2},{"say":"Хорошо, так и сделаю."}])
chat('ffffffff-2222-4222-8333-444444444444','meds',[
 t('b1','user','Перенеси сайт на новый сервер.',58),
 t('b2','text','Всё готово к переносу.\n\nСайт будет недоступен минут десять, пока домен не переключится на новый сервер, а почта за это время может прийти с опозданием. Переносить сейчас, пока посетителей мало, или подождать до ночи?\n\n- → Переноси сейчас\n- → Подожди до ночи\n- → Сначала сделай копию базы',57),turn('b3',57),
 news('3','Проверить резервные копии',30),
 t('b4','text','Копии в порядке, но самые старые занимают 40 ГБ.\n\nУдалить копии старше года?\n\n- → Да, удали\n- → Нет, оставь',29),turn('b5',29)],
 [{"sleep":1},{"say":"Понял."}],
 holds=True,question_n=2,questions=[
  dict(id='b2',n=1,text='Сайт будет недоступен минут десять, пока домен не переключится на новый сервер, а почта за это время может прийти с опозданием. Переносить сейчас, пока посетителей мало, или подождать до ночи?',replies=['Переноси сейчас','Подожди до ночи','Сначала сделай копию базы'],at=now-57*m),
  dict(id='b4',n=2,text='Удалить копии старше года?',replies=['Да, удали','Нет, оставь'],at=now-29*m)])
chat('ffffffff-3333-4222-8333-444444444444','steno',[
 t('c1','user','Как дела с распознаванием?',45),t('c2','text','Модель проверена на ста записях, ошибок вдвое меньше.\n\nПоставить её вместо прежней?\n\n- → Да, поставь\n- → Пока нет',44),turn('c3',44)],
 [{"sleep":2},{"say":"Ночная проверка прошла: все сто записей распознаны."}])
LONG='Вопрос про сборку 38 я снял, он устарел: на iPhone уже сборка 60 с Mimic. По отчётам на сервере видно, что **на 38-й сборке VPN ещё ни разу не включали**, ни на iPhone, ни на Mac.\n\nА в ней быстрое восстановление и исправление папиного алерта, и оба пока проверены только тестами. На iPhone сейчас испытывается Mimic, поэтому проверить их на обычном движке, как у родителей, можно на твоём Mac: сборка 38 там уже стоит.\n\n'
above=[x for n in range(8) for x in (t('p%d'%n,'user','Что с шагом %d?'%n,80-n),t('r%d'%n,'text','Шаг %d сделан, замеры лежат в журнале, замечаний нет. Следующий начнётся сам, как только освободится стенд.'%n+('\n\nПродолжать?\n\n- → Продолжай\n- → Стоп' if n in (3,7) else ''),79.5-n),turn('s%d'%n,79.4-n))]
chat('ffffffff-4444-4222-8333-444444444444','booster',above+[t('d1','user','Что со сборкой?',5),
 t('d2','text',LONG+'Включи VPN на Mac и скажи, подключился ли он.\n\n- → Включил, работает\n- → Включил, не подключается\n- → Займусь позже',4),turn('d3',4)],[{"sleep":2},{"say":"Хорошо."}])
chat('ffffffff-5555-4222-8333-444444444444','clock',above+[t('e1','user','А часы?',5),
 t('e2','text',LONG+'Оставить на циферблате секундную стрелку, которая тратит батарею быстрее, чем все остальные части вместе, но нравится тем, кто сверяет по ней время, или убрать её из всех видов, кроме спортивного, где без неё никак нельзя?\n\n- → Оставь\n- → Убери',4),turn('e3',4)],[{"sleep":2},{"say":"Хорошо."}])
done=lambda i,title,age: dict(id='task-'+i,kind='task',ts=iso(now-int(age*m)),todo=dict(id=i,key='hgm-'+i,title=title,text=title+'.',created=now-60*m,auto=True,by='chat',status='done',order=0,result='Сделано и проверено.',done=now-int(age*m)))
Q4='Когда ты прокручиваешь этот чат вверх и вниз с открытой карточкой, пока в фоне идёт счётчик, прокрутка остаётся такой же плавной, как без карточки, или всё ещё замирает примерно раз в секунду, и понятно ли тебе при этом, к какому вопросу относятся кнопки?'
R4=['Плавно, и всё понятно','Плавно, но выглядит криво','Всё ещё тормозит','Приложение ещё не обновилось']
for id,proj,n in (('ffffffff-6666-4222-8333-444444444444','atlas',1),('ffffffff-7777-4222-8333-444444444444','files',8)):
    chat(id,proj,above+[t('f1','user','Как проверить?',6),t('f2','text','Запустил счётчик на десять минут.\n\n'+Q4+'\n\n'+'\n'.join('- → '+r for r in R4),5),turn('f3',5)]+[done('%s%d'%(proj[:4],k),'Чат тормозит при карточке вопроса',4-k*.1) for k in range(n)],[{"sleep":2},{"say":"Хорошо."}])
os.makedirs(R+'/state/tasks',exist_ok=True)
json.dump(dict(id='T-boost1',key='hgm-boost1',title='Проверить алерт',text='Проверить алерт.',auto=False,created=now-30*m,project='booster',status='new',order=1,updated=now,events=[dict(at=now-30*m,kind='added',text='')]),open(S+'tasks/hgm-boost1.json','w'),ensure_ascii=False)
