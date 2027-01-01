"""A task's page in every state, and a talk on it with a stand-in for Claude, for free (UI test TaskTalk):
  python3 tools/stage-talk.py $S [ru]      ($S an empty folder; the server built in backend/ is copied to $S/bin)
  PATH=$S/bin:$PATH LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json $S/bin/lunokod serve
With `card` in place of `ru`: for UI test ChatTaskLive. Any message in the chat files a task, and that takes a step every 3 s.
The stand-in answers what's asked on the page; words with "yes" or "да" it takes for the decision, and does the task in half a minute."""
import json,os,shutil,subprocess,sys,time
S=os.path.abspath(sys.argv[1]); ru=sys.argv[2:]==['ru']; card=sys.argv[2:]==['card']; tr=lambda en,r: r if ru else en
root=os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
for d in ('state/chats','state/tasks','bin','projects/garden'): os.makedirs(f'{S}/{d}',exist_ok=True)
json.dump(dict(projects_dir=S+'/projects'),open(S+'/config.json','w'))
shutil.copy(root+'/backend/lunokod',S+'/bin/lunokod')
mock=open(root+'/tools/claude-mock.py').read()
a='def steps(text):\n'; assert mock.count(a)==1
mock=mock.replace(a,a+'''    words = text.split("</lunokod-note>")[-1].lower()
    open(%r, "a").write(text + "\\n=====\\n")
    if "lunokod task go" in text:
        if "yes" in words or "да" in words:
            return [{"cmd": "lunokod task go"}, {"say": %r}]
        return [{"sleep": 3}, {"say": %r}]
    if "lunokod task done" in text:
        return [{"cmd": "lunokod task step %s"}, {"sleep": 25}, {"cmd": "echo '%s' | lunokod task done"}, {"say": "Done."}]
''' % (S+'/heard.txt',tr('Good, I go on with the drip hose.','Хорошо, делаю с капельным шлангом.'),
 tr('The hose costs about **30 euros** more, and it saves some 40 minutes of watering a week. If you are away in July, only the hose keeps the tomatoes alive.\n\nI would still take the hose.','Шланг дороже примерно на **30 евро**, зато экономит минут 40 полива в неделю. Если в июле вас не будет, помидоры выживут только со шлангом.\n\nЯ бы всё-таки взял шланг.'),
 tr('Laid out where the hose goes','Разметил, где пройдёт шланг'),tr('The hose is laid; the timer waters at 6 in the morning.','Шланг проложен, таймер поливает в 6 утра.')))
if card:
    mock=mock.replace('{"sleep": 25}',', '.join('{"sleep": 3}, {"cmd": "lunokod task step \'Read page %d\'"}'%n for n in range(1,31)))
open(S+'/bin/claude','w').write(mock); os.chmod(S+'/bin/claude',0o755)
p=S+'/projects/garden'
if not os.path.exists(p+'/.git'):
    open(p+'/README.md','w').write('# Garden\n')
    for a in ('init -q -b main','config user.name t','config user.email t@t','add .','commit -qm Start'): subprocess.run(['git','-C',p]+a.split(),check=True)
now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
e=lambda age,kind,text='',**k: dict(at=now-age*m,kind=kind,text=text,**k)
order=0
def task(key,status,title,text,age,**k):
    global order; order+=1
    t=dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=False,created=now-age*m,project='garden',status=status,order=order,updated=now,model='haiku',
           events=[e(age,'added',k.get('by',''))]+k.pop('ev',[]),**k)
    json.dump(t,open(f'{S}/state/tasks/hgm-{key}.json','w'),ensure_ascii=False)
long=tr('''The garden behind the house dries out in July, when we are away for two weeks, and last year half of the tomatoes died.

Think of a way to water it without us. What matters:

- it works two weeks with nobody there;
- no digging up of the lawn, the pipes stay above the ground;
- it can be taken away for the winter by one person;
- the neighbour's tap must not be used, only ours by the kitchen.

Look at what is sold ready-made first, and compare at least two ways with their prices. Write down what to buy, in one list, and how to put it together, step by step.''','''Сад за домом в июле засыхает, когда мы уезжаем на две недели, и в прошлом году половина помидоров погибла.

Придумай, как поливать его без нас. Что важно:

- две недели работает, пока никого нет;
- газон не перекапывать, трубы остаются над землёй;
- на зиму это может убрать один человек;
- соседский кран не трогать, только наш у кухни.

Сначала посмотри, что продаётся готовым, и сравни хотя бы два способа с ценами. Напиши одним списком, что купить, и по шагам, как собрать.''')
asks=tr('''The garden has to be watered for two weeks in July while you are away. What is left to decide is how the water gets to the beds.

A drip hose lies along the beds and waters each plant at the root; it costs 80 euros. A sprinkler stands in the middle and costs 50, but wets the paths too and needs twice the water. I advise the hose.

Which one do I plan for?''','''Сад нужно поливать две недели в июле, пока вас нет. Осталось решить, как вода попадёт к грядкам.

Капельный шланг лежит вдоль грядок и поливает каждое растение у корня, он стоит 80 евро. Разбрызгиватель стоит посередине и обойдётся в 50, но мочит и дорожки, и воды берёт вдвое больше. Советую шланг.

На что рассчитывать?''')
hose=[tr('The drip hose','Капельный шланг'),tr('The sprinkler','Разбрызгиватель')]
task('a2new5','new',tr('Paint the garden shed','Покрасить сарай'),long,6)
task('b3wait','needs_you',tr('Water the garden without us','Поливать сад без нас'),long,200,skipped=asks,replies=hose,by='claude',
     ev=[e(120,'started'),e(110,'step',tr('Compared five sets that are sold','Сравнил пять готовых наборов')),e(60,'asked',asks)])
task('c4talk','needs_you',tr('A bench by the pond','Скамейка у пруда'),tr('Make a bench by the pond.','Сделать скамейку у пруда.'),300,replies=[tr('Oak','Дуб'),tr('Larch','Лиственница')],
     skipped=tr('The bench by the pond is measured, and only the wood is left to choose.\n\nOak or larch?','Скамейка у пруда размечена, осталось выбрать дерево.\n\nДуб или лиственница?'),
     ev=[e(100,'started'),e(80,'asked',tr('Oak or pine?','Дуб или сосна?')),e(70,'said',tr('Does pine last outside?','А сосна на улице долго простоит?')),
         e(69,'replied',tr('Five years or so, then it rots at the ground. Larch lasts for twenty and costs much the same, so I put it in place of pine.','Лет пять, потом гниёт у земли. Лиственница стоит двадцать и по цене почти такая же, поэтому предлагаю её вместо сосны.')),
         e(69,'asked',tr('The bench by the pond is measured, and only the wood is left to choose.\n\nOak or larch?','Скамейка у пруда размечена, осталось выбрать дерево.\n\nДуб или лиственница?'))])
task('d5fail','needs_you',tr('Order seeds for the spring','Заказать семена на весну'),tr('Put together the order of seeds.','Собрать заказ семян.'),400,failed=True,skipped='Not answered: the server stopped. Send it again',
     ev=[e(100,'started'),e(90,'failed','Not answered: the server stopped. Send it again')])
hist=tr('The plan is ready. ','План готов. ')*30
task('e6done','done',tr('A plan of the beds','План грядок'),long,500,by='claude',done=now-30*m,
     result=tr('The plan of the beds is in `beds.md`: six beds, tomatoes on the sunny side.\n\n**Check:** whether two metres are enough for the path.','План грядок лежит в `beds.md`: шесть грядок, помидоры на солнечной стороне.\n\n**Проверьте:** хватит ли двух метров на дорожку.'),
     ev=[e(100,'started'),e(80,'step',tr('Short: measured the garden','Коротко: измерил сад')),e(70,'step',hist),e(30,'done',tr('The plan of the beds','План грядок'))])
task('f7goes','new',tr('Tie up the roses','Подвязать розы'),long,20); f=S+'/state/tasks/hgm-f7goes.json'; t=json.load(open(f)); t.update(auto=True,go=True,readonly=True); json.dump(t,open(f,'w'),ensure_ascii=False)
json.dump(dict(meta=dict(id='eeeeeeee-1111-4222-8333-444444444444',project='garden',title='garden',created=iso(now-9e6),updated=iso(now),model='haiku',auto=dict(on=True)),items=[]),open(S+'/state/chats/eeeeeeee-1111-4222-8333-444444444444.json','w'))
if card:
    os.remove(f) # it would go first
    json.dump([dict(say='I put it in the list.'),dict(cmd="printf 'Look at the forum.%s' | lunokod task add --read-only --title 'Hosters by the forum'"%('\\nmore'*18)),
               dict(say='Added the task. It looks at the forum and at the hosters with servers there.')],open(p+'/claude-mock.json','w'))
    # Finished long ago: past the 30 the app gets, its card is still in the chat.
    for n in range(32): task('h%05d'%n,'done','Weeding, week %d'%(n+1),'Weed the beds.',9000-n*100,done=now-(8000-n*100)*m,result='Weeded.',ev=[e(8900-n*100,'started'),e(8000-n*100,'done','Weeded.')])
    c=S+'/state/chats/eeeeeeee-1111-4222-8333-444444444444.json'; d=json.load(open(c)); old=json.load(open(S+'/state/tasks/hgm-h00000.json'))
    d['items']=[dict(id='task-'+old['id'],kind='task',ts=iso(now-8000*m),todo={k:old[k] for k in ('id','key','title','text','created','done','result')})]
    json.dump(d,open(c,'w'))
