"""A scratch server, stopped: tasks that continue others, in every way (docs/projects-list.md, What it continues).
python3 tools/stage-continues.py $S [en]; start it with $S/bin first in PATH and TOWER_AGENTS=staged. Then HegemonUITests/Continues."""
import json,time,sys,os
S=sys.argv[1]; St=S+'/state/'; en=len(sys.argv)>2; now=int(time.time()*1000); m=60000
tr=lambda r,e: e if en else r
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('state/chats','state/tasks','projects/garden','bin'): os.makedirs(S+'/'+d,exist_ok=True)
open(S+'/bin/claude','w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S+'/bin/claude',0o755)
if not os.path.exists(S+'/config.json'): json.dump(dict(projects_dir=S+'/projects'),open(S+'/config.json','w'))
A='aaaaaaaa-1111-4222-8333-444444444444'
def dump(o,p): json.dump(o,open(St+p,'w'),ensure_ascii=False)
n=[0]
def task(key,title,status='new',**k):
    n[0]+=1
    dump(dict(dict(id='T-'+key,key='hgm-'+key,title=title,text=title+'.',auto=False,created=now-(300-n[0])*m,project='garden',status=status,order=n[0],updated=now,
        events=[dict(at=now-(300-n[0])*m,kind='added',text='chat')]),**k),'tasks/hgm-'+key+'.json')
of=lambda key,name: dict(id='T-'+key,key='hgm-'+key,name=name)
long=tr('Каталог растений по сезонам, с фотографиями и сроками посадки','The catalogue of plants by season, with photos and planting times')
done=dict(done=now-50*m,result=tr('Каталог разложен по сезонам.','The catalogue is sorted by season.'),room='11111111-1111-4222-8333-444444444444')
task('cat2aa',long,'done',**done)
task('ask3bb',tr('Чем поливать сад','What to water the garden with'),'needs_you',sent=True,tries=1,skipped=tr('Чем поливать?','Which one?'))
task('wat4cc',tr('Расписание полива','The watering times'),follows=True,after='T-ask3bb',waits='T-ask3bb')
task('src5dd',tr('Поиск по каталогу','A search in the catalogue'))
task('hnt6ee',tr('Подсказки в поиске','Hints in the search'),follows=True)
task('oth7ff',tr('Карта проезда','A map of the way'))
task('pic8gg',tr('Фотографии крупнее','Larger photos'),follows=True,ready=True,room=done['room'],continues=of('cat2aa','an old name'))
task('old9hh',tr('Сроки посадки таблицей','Planting times as a table'),follows=True,ready=True,room='22222222-1111-4222-8333-444444444444',continues=of('gne2jj',tr('Сроки посадки','Planting times')))
task('unk3kk',tr('Печать каталога','Printing the catalogue'),follows=True,ready=True,room='33333333-1111-4222-8333-444444444444')
task('end4mm',tr('Каталог на английском','The catalogue in English'),'done',done=now-5*m,result=tr('Переведён.','Translated.'),follows=True,ready=True,room=done['room'],continues=of('cat2aa',long))
dump(dict(meta=dict(id=A,project='garden',title='garden',created=iso(now-9e7),updated=iso(now),started=True,prompt_rev=99),items=[
 dict(id='u',kind='user',text=tr('Привет','Hello'),state='sent',ts=iso(now-90*m)),dict(id='t',kind='text',text=tr('Привет!','Hello!'),state='done',ts=iso(now-90*m)),dict(id='n',kind='turn',ts=iso(now-89*m),duration_ms=2000)]),'chats/'+A+'.json')
