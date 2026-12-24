"""Two computers' chats for tools/two-computers.sh: a project of the same name on both, a task on the first."""
import json,os,sys,time
S=sys.argv[1]; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
def chat(box,n,name,q,a,ago,ask=False,unread=False):
    os.makedirs(f'{S}/{box}/projects/{name}',exist_ok=True); os.makedirs(f'{S}/{box}/state/chats',exist_ok=True)
    id=f'{n}0000000'[:8]+'-1111-4222-8333-44444444444'+('4' if box=='a' else '5'); t=now-ago*m
    items=[dict(id='u1',kind='user',text=q,ts=iso(t-m),state='sent'),dict(id='t1',kind='text',text=a,ts=iso(t),state='done')]
    if ask: items.append(dict(id='q1',kind='ask',state='pending',ts=iso(t),tool='AskUserQuestion',input=dict(questions=[dict(question='Какой порт взять?',header='Порт',multiSelect=False,options=[dict(label='8080',description=''),dict(label='3000',description='')])])))
    meta=dict(id=id,project=name,title=name,created=iso(t-9*m),updated=iso(t),started=True,prompt_rev=99,answered_at=t,read_at=0 if unread else t+1)
    json.dump(dict(meta=meta,items=items),open(f'{S}/{box}/state/chats/{id}.json','w'),ensure_ascii=False)
chat('a','a1','hegemon','Почему список прыгает?','Нашёл причину: строка меняла высоту, когда приходил текст.',4,unread=True)
chat('a','a2','city-bike','Какой велосипед взять для города?','Для города подойдёт лёгкий гибрид с крыльями.',95)
chat('a','a3','notes','Собери заметки за неделю','Готово: семь заметок, по одной на день.',1500)
chat('a','a4','family-photos','Разложи фото по годам','Разложил 2 310 снимков по годам.',3100)
chat('b','b1','site','Перенеси сайт на новый порт','Прежний порт занят, нужен другой.',12,ask=True)
chat('b','b2','backups','Проверь резервные копии','Копии за последние 30 дней на месте.',260)
chat('b','b3','monitoring','Поставь проверку диска','Проверка стоит, раз в час.',2900)
chat('b','b4','hegemon','Собери под Linux','Сборка прошла, тесты тоже.',4000)

os.makedirs(f'{S}/a/state/tasks',exist_ok=True)
json.dump(dict(id='T-aa11aa',key='hgm-aa11aa',title='Починить звонок',text='Звонок не звонит.',auto=False,created=now-9*m,project='hegemon',status='new',order=0,updated=now,
    events=[dict(at=now-9*m,kind='added',text='')]),open(f'{S}/a/state/tasks/hgm-aa11aa.json','w'),ensure_ascii=False)
os.makedirs(f'{S}/b/state/tasks',exist_ok=True)
json.dump(dict(id='T-bb11bb',key='hgm-bb11bb',title='Перенести сайт',text='На новый порт.',auto=True,created=now-9*m,project='site',status='blocked',skipped='Какой порт взять?',order=0,updated=now,
    events=[dict(at=now-9*m,kind='added',text='')]),open(f'{S}/b/state/tasks/hgm-bb11bb.json','w'),ensure_ascii=False)
