# The tasks as a third column, for LunokodUITests/WideChat testColumn and testColumnWindow (docs/mac-ipad.md).
# python3 tools/stage-column.py <empty dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and lunokod.
# booster: a long chat with tasks in every state. empty: no tasks. The chat over all the projects. The rest is stage-tasks.py's and stage-questions.py's.
import json,sys,time,os,subprocess
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000; here=os.path.dirname(os.path.abspath(__file__))
for d in ('state/chats','state/tasks','projects/lunokod','projects/meds','projects/empty'): os.makedirs(R+'/'+d,exist_ok=True)
for s in ('stage-tasks.py','stage-questions.py'): subprocess.run([sys.executable,here+'/'+s,R],check=True)
os.remove(S+'chats/ffffffff-2222-4222-8333-444444444444.json') # meds a second time
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
def task(i,title,status,**k):
    json.dump(dict(id='T-boost%d'%i,key='hgm-boost%d'%i,title=title,text=title+'.',auto=True,created=now-90*m,project='booster',status=status,order=i,updated=now,events=[dict(at=now-90*m,kind='added',text='')],**k),open(S+'tasks/hgm-boost%d.json'%i,'w'),ensure_ascii=False)
task(2,'Собрать сборку для старых телефонов','needs_you',skipped='Сборка готова.\n\nПоддерживать iOS 16?',replies=['Да','Нет'])
for i,t in enumerate(('Переделать экран подключения для узких телефонов','Повторное подключение после сна','Записывать причину обрыва в журнал'),3): task(i,t,'new')
for i,t in enumerate(('Обновить описание в магазине','Проверить расход батареи за ночь','Перевести настройки на английский'),6): task(i,t,'done',done=now-i*m,result='Сделано и проверено на двух телефонах.')
def chat(id,project,ask,say):
    json.dump(dict(meta=dict(id=id,project=project,title=project,created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=99),items=[dict(id='z1',kind='user',text=ask,ts=iso(now-m),state='sent'),dict(id='z2',kind='text',text=say,ts=iso(now-m),state='done')]),open(S+'chats/'+id+'.json','w'),ensure_ascii=False)
chat('eeeeeeee-1111-4222-8333-444444444444','empty','Что здесь?','Пока ничего: проект пустой.')
chat('eeeeeeee-2222-4222-8333-444444444444','','Что в работе?','Ждёт ответа одна задача, остальные в очереди.')
if not os.path.exists(R+'/config.json'): json.dump(dict(projects_dir=R+'/projects'),open(R+'/config.json','w'))
