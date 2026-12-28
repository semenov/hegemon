# A chat that's being read while its agent works by itself, for HegemonUITests/QuietTurns (hgm-wchedc).
# python3 tools/stage-quiet.py <dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and hegemon.
# mimic: a long chat. meds: it ends with a question, which stands over the field. steno: a short one, that fits the screen.
# lab: a task's card comes and then a long answer, so the card is above the screen (hgm-s4m3n2).
# tools/quiet-check.py runs it all and compares the frames.
import json,time,sys,os
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-int(age*m)),state='sent' if kind=='user' else 'done',**k)
turn=lambda i,age: dict(id=i,kind='turn',ts=iso(now-int(age*m)),duration_ms=7200)
def chat(n,proj,items):
    for d in ('state/chats','projects/'+proj): os.makedirs(R+'/'+d,exist_ok=True)
    json.dump([{'say':'Понял.'}],open(R+'/projects/'+proj+'/claude-mock.json','w'),ensure_ascii=False)
    id='dddddddd-%s-4222-8333-666666666666'%(str(n)*4)
    json.dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e6),updated=iso(now-30*m),started=True,prompt_rev=99,read_at=now),items=items),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
long=[x for n in range(70) for x in (t('p%d'%n,'user','Что с шагом %d?'%n,180-n),t('r%d'%n,'text','Шаг %d сделан, замеры лежат в журнале, замечаний нет. Следующий начнётся сам, как только освободится стенд, это минут через %d.'%(n,n+3),179.5-n),turn('s%d'%n,179.4-n))]
last='Сборка установлена на оба сервера, скачивание стало быстрее вдвое.\n\nЗвонок рядом с ним пока запаздывает: это видно по записям за ночь, и повторная проверка уже идёт. Когда она кончится, напишу, что вышло.'
chat(1,'mimic',long+[t('a1','user','Как дела?',40),t('a2','text',last,39),turn('a3',39)])
chat(2,'meds',long+[t('a1','user','Как дела?',40),t('a2','text',last+'\n\nУдалить копии старше года?\n\n- → Да, удали\n- → Нет, оставь',39),turn('a3',39)])
chat(3,'steno',[t('a1','user','Как дела?',40),t('a2','text',last,39),turn('a3',39)])

chat(4,'lab',long)
json.dump([{'sleep':5},{'say':'\n\n'.join('Проверка %d прошла: оба сервера отвечают, задержка в норме, записи звонков сохранены в журнале.'%n for n in range(1,15))}],open(R+'/projects/lab/claude-mock.json','w'),ensure_ascii=False)
os.makedirs(S+'tasks',exist_ok=True)
json.dump(dict(id='T-card',key='hgm-cccccc',project='lab',title='Проверка',text='Проверить.',created=now-9000000,auto=False,readonly=False,by='chat',status='new',order=0,events=[]),open(S+'tasks/hgm-cccccc.json','w'),ensure_ascii=False)
