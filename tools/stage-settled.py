# A question asked twice, in a task and in the project's chat, for HegemonUITests/SettledLook (hgm-jw4c25).
# python3 tools/stage-settled.py <dir>, the scratch server stopped; <dir>/bin has tools/claude-mock.py as claude, and hegemon.
import json,time,sys,os
R=sys.argv[1]; S=R+'/state/'; now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-age*m),state='sent' if kind=='user' else 'done',**k)
def stage(chat,proj,key,title,question,replies,chats,steps):
    for d in ('state/chats','state/tasks','projects/'+proj): os.makedirs(R+'/'+d,exist_ok=True)
    json.dump(steps,open(R+'/projects/'+proj+'/claude-mock.json','w'),ensure_ascii=False)
    json.dump(dict(meta=dict(id=chat,project=proj,title=proj,created=iso(now-9e6),updated=iso(now),started=True,prompt_rev=24,auto=dict(paused=True)),items=[
     t('a1','user','Что сейчас по задачам?',6),t('a2','text',chats,5),dict(id='a3',kind='turn',ts=iso(now-5*m),duration_ms=3000)]),open(S+'chats/'+chat+'.json','w'),ensure_ascii=False)
    json.dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=title+'.',auto=True,created=now-30*m,project=proj,status='needs_you',order=1,updated=now,skipped=question,replies=replies,
     events=[dict(at=now-30*m,kind='added',text=''),dict(at=now-20*m,kind='started',text=''),dict(at=now-10*m,kind='asked',text=question)]),open(S+'tasks/hgm-'+key+'.json','w'),ensure_ascii=False)
stage('dddddddd-2222-4222-8333-444444444444','weather','st2dqk','Значки погоды','Значки готовы в двух видах.\n\nКакие значки взять?',['Цветные','Тонкие, одной линией'],
 'Всё, о чём договаривались, сделано. Осталась hgm-st2dqk: значки готовы в двух видах и ждут вас.\n\nКакие значки взять?\n\n- → Возьми цветные\n- → Возьми тонкие, одной линией',[{"say":"SILENT"}])
stage('dddddddd-3333-4222-8333-444444444444','clock','st3dqk','Вид часов','Оба вида готовы.\n\nСтрелки или цифры?',['Стрелки','Цифры'],
 'Ждёт вас hgm-st3dqk: оба вида часов готовы.\n\nСтрелки или цифры?\n\n- → Сделай стрелки\n- → Сделай цифры',[{"cmd":"echo Стрелки | hegemon task answer hgm-st3dqk"},{"say":"Передал в задачу."}])
