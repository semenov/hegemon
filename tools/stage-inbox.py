"""Questions of every kind from several projects, with a stand-in for Claude that answers under them, for free (UI test Inbox; docs/inbox.md):
  python3 tools/stage-inbox.py $S [ru] [pictures]      ($S an empty folder; the server built in backend/ is copied to $S/bin)
  env -u LUNOKOD_CHAT -u LUNOKOD_SOCKET PATH=$S/bin:$PATH LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json $S/bin/lunokod serve
atlas: a chat's question with its parts, asked a while ago, with much said since. garden: a task's, handed on to by the chat and edited; a plain question of
the chat's as its last word. steno: a request to run a command that holds. mimic: an important notice. Closed ones are in the history.
Under a question the stand-in answers in three seconds; words with "yes, buy" or "да, купи" it takes for the decision (lunokod task go).
`pictures`: three questions more, with pictures (needs Pillow): compass: four icons, each at its answer; ferry: one long sheet; loom: three screens with long names."""
import json,os,shutil,subprocess,sys,time
S=os.path.abspath(sys.argv[1]); ru='ru' in sys.argv[2:]; tr=lambda en,r: r if ru else en
root=os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
for d in ('state/chats','state/tasks','bin'): os.makedirs(f'{S}/{d}',exist_ok=True)
json.dump(dict(projects_dir=S+'/projects'),open(S+'/config.json','w'))
if not os.path.exists(S+'/bin/lunokod'): shutil.copy(root+'/backend/lunokod',S+'/bin/lunokod')
mock=open(root+'/tools/claude-mock.py').read()
a='def steps(text):\n'; assert mock.count(a)==1
mock=mock.replace(a,a+'''    words = text.split("</lunokod-note>")[-1].lower()
    open(%r, "a").write(text + "\\n=====\\n")
    if "lunokod task go" in text:
        import re as r
        key = (r.findall(r"lunokod task go ?(q\\d+)?", text) or [""])[0]
        if "yes, buy" in words or "да, купи" in words:
            return [{"cmd": ("lunokod task go " + key).strip()}, {"say": %r}]
        return [{"sleep": 3}, {"say": %r}]
''' % (S+'/heard.txt',tr('Agreed: I buy atlas-maps.com for a year and tell you once the site is on it.','Хорошо, покупаю atlas-maps.com на год и скажу, когда сайт на него переедет.'),
 tr('After the first year it costs **14 dollars** a year, the same as now: the price of this registrar does not grow. You can stop the renewal any day.','После первого года продление стоит **14 долларов**, столько же, сколько сейчас: у этого регистратора цена не растёт. Отключить продление можно в любой день.')))
open(S+'/bin/claude','w').write(mock); os.chmod(S+'/bin/claude',0o755)
now=int(time.time()*1000); m=60000
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
t=lambda i,kind,text,age,**k: dict(id=i,kind=kind,text=text,ts=iso(now-int(age*m)),state=k.pop('state','sent' if kind=='user' else 'done'),**k)
turn=lambda i,age: dict(id=i,kind='turn',ts=iso(now-int(age*m)),duration_ms=41000)
ID=lambda n: 'dddddddd-%d%d%d%d-4222-8333-444444444444'%(n,n,n,n)
def chat(n,proj,items,**k):
    p=f'{S}/projects/{proj}'; os.makedirs(p,exist_ok=True)
    if not os.path.exists(p+'/.git'):
        open(p+'/README.md','w').write('# '+proj+'\n')
        for a in ('init -q -b main','config user.name t','config user.email t@t','add .','commit -qm Start'): subprocess.run(['git','-C',p]+a.split(),check=True)
    json.dump([dict(sleep=2),dict(say=tr('Good, I do it so.','Хорошо, так и сделаю.'))],open(p+'/claude-mock.json','w'))
    json.dump(dict(meta=dict(id=ID(n),project=proj,title=proj,created=iso(now-9e6),updated=iso(now-3*m),started=True,prompt_rev=99,read_at=now,model='haiku',holds=True,**k),items=items),open(f'{S}/state/chats/{ID(n)}.json','w'),ensure_ascii=False)
brief=dict(kind='decide',
 happened=tr('The site of Atlas is ready and stands on a temporary address. For people to find it, it needs a name of its own, and atlas-maps.com is free. It costs **14 dollars** a year at the registrar where your other names are.','Сайт Атласа готов и пока открывается по временному адресу. Чтобы его находили, нужно своё имя, и atlas-maps.com свободно. Оно стоит **14 долларов** в год у того же регистратора, где остальные ваши имена.'),
 need=tr('To look and to decide:\n1. Open the site on its temporary address: is all in its place?\n2. Read the name aloud: is it easy to say?\n3. Say whether to buy it for your money.','Посмотреть и решить:\n1. Откройте сайт по временному адресу: всё ли на месте?\n2. Прочитайте имя вслух: легко ли его произнести?\n3. Скажите, покупать ли это имя за ваши деньги.'),
 then=tr('- Yes: I buy it and move the site, that takes an hour.\n- No: the site stays on the temporary address.\n\nUntil you answer nothing is bought, the rest of the work goes on.','- Да: куплю и перенесу сайт, это займёт час.\n- Нет: сайт останется на временном адресе.\n\nПока вы не ответили, ничего не покупается, остальная работа идёт.'),
 advice=tr('Buy it: nobody holds the name now, and it may be taken.','Купить: сейчас имя свободно, и его могут занять.'))
q=tr('Buy atlas-maps.com for 14 dollars a year and move the site of Atlas to it?','Купить имя atlas-maps.com за 14 долларов в год и перенести на него сайт Атласа?')
r=[tr('Yes, buy and move','Да, купи и перенеси'),tr('No, leave it as it is','Нет, оставь как есть')]
more=[x for n in range(14) for x in (t('p%d'%n,'user',tr('What about step %d?','Что с шагом %d?')%n,80-n),t('r%d'%n,'text',tr('Step %d is done, the measurements are in the log, nothing to remark. The next one begins by itself.','Шаг %d сделан, замеры лежат в журнале, замечаний нет. Следующий начнётся сам, как только освободится стенд.')%n,79.5-n),turn('s%d'%n,79.4-n))]
chat(1,'atlas',[t('a1','user',tr('How is the site?','Как там сайт?'),95),t('a2','text',tr('The site is ready.','Сайт готов.')+'\n\n'+q+'\n\n'+'\n'.join('- → '+x for x in r),94),turn('a3',94)]+more,
 question_n=1,questions=[dict(id='a2',n=1,text=q,replies=r,at=now-94*m,brief=brief)])
q2=tr('Shall the tomatoes stand by the south wall this year, so that they get more sun?','Посадить помидоры в этом году у южной стены, чтобы им было больше солнца?'); r2=[tr('Yes, by the south wall','Да, у южной стены'),tr('No, where they were','Нет, где были')]
chat(2,'garden',[t('b1','user',tr('Where do the tomatoes go?','Куда помидоры?'),41),t('b2','text',tr('I have looked at the light over the day.','Посмотрел, как падает свет в течение дня.')+'\n\n'+q2+'\n\n'+'\n'.join('- → '+x for x in r2),40),turn('b3',40)],
 question_n=1,questions=[dict(id='b2',n=1,text=q2,replies=r2,at=now-40*m)])
chat(3,'steno',[t('c1','user',tr('Clean up the old builds.','Убери старые сборки.'),31),t('c2','ask',tr('It deletes files outside the project','Удаляет файлы вне проекта'),30,state='held',tool='Bash',request_id='held-1',input=dict(command='rm -rf ~/builds/steno-2025*',description='Delete the builds of 2025')),turn('c3',30)])
n=dict(kind='know',happened=tr('Mimic lives on the server you pay for by the hour. At today\'s pace the 20 dollars you put there last until Thursday.','Mimic живёт на сервере, который оплачивается по часам. При нынешнем расходе 20 долларов, которые вы туда положили, хватит до четверга.'),then=tr('Without money the server stops on Thursday, and the site with it. Nothing is lost for a month.','Без денег сервер в четверг остановится, а с ним и сайт. Данные хранятся ещё месяц.'))
nt=tr('The money for the Mimic server runs out on Thursday','Деньги на сервер Mimic закончатся в четверг')
chat(4,'mimic',[t('e1','user',tr('How are things?','Как дела?'),21),t('e2','text',tr('All goes on by the plan.','Всё идёт по плану.'),20.5),dict(id='e3',kind='notice',text=nt,state='important',input=n,ts=iso(now-20*m)),turn('e4',20)])
e=lambda age,kind,text='',**k: dict(at=now-age*m,kind=kind,text=text,**k)
who=lambda kind,**k: dict(kind=kind,**k)
was=tr('Think of a way to water the garden without us.\n\n- it works two weeks with nobody there;\n- it costs 100 euros at most.','Придумай, как поливать сад без нас.\n\n- две недели работает, пока никого нет;\n- стоит не больше 100 евро.')
is_=tr('Think of a way to water the garden without us.\n\n- it works two weeks with nobody there;\n- it costs 150 euros at most;\n- the lawn is not dug up.','Придумай, как поливать сад без нас.\n\n- две недели работает, пока никого нет;\n- стоит не больше 150 евро;\n- газон не перекапывать.')
tq=tr('Shall I plan the garden for a drip hose, 80 euros, or for a sprinkler, 50?','Рассчитывать полив сада на капельный шланг за 80 евро или на разбрызгиватель за 50?')
hose=[tr('The drip hose, 80 euros','Капельный шланг за 80 евро'),tr('The sprinkler, 50 euros','Разбрызгиватель за 50 евро')]
need=dict(kind='decide',happened=tr('The garden has to be watered for two weeks in July while you are away. I compared five sets: a hose lies along the beds and waters each plant at the root, a sprinkler wets the paths too and takes twice the water.','Сад нужно поливать две недели в июле, пока вас нет. Сравнил пять наборов: шланг лежит вдоль грядок и поливает каждое растение у корня, а разбрызгиватель мочит и дорожки и берёт вдвое больше воды.'),need=tr('1. Look at the beds: is there room for a hose along them?\n2. Say which of the two to plan for.','1. Посмотрите на грядки: ляжет ли вдоль них шланг?\n2. Скажите, что из двух взять.'),then=tr('I write the list of what to buy and how to put it together. Nothing is bought.','Напишу список, что купить и как собрать. Сам ничего не покупаю.'),advice=tr('The hose.','Шланг.'))
L=[('What happened.','Что произошло.','happened'),('What is needed from you.','Что нужно от вас.','need'),('What follows.','Что будет дальше.','then'),('My advice.','Мой совет.','advice')]
ask='\n\n'.join('**%s**%s%s'%(tr(a,b),'\n\n' if need[k][:2] in ('1.','- ') else ' ',need[k]) for a,b,k in L)+'\n\n'+tq
def task(key,**k):
    json.dump(dict(id='T-'+key,key='hgm-'+key,auto=False,project='garden',order=1,updated=now,model='haiku',**k),open(f'{S}/state/tasks/hgm-{key}.json','w'),ensure_ascii=False)
task('b3wait',status='needs_you',title=tr('Water the garden without us','Поливать сад без нас'),text=is_,created=now-200*m,by='chat',skipped=ask,need=need,replies=hose,
 events=[e(200,'added','chat'),e(150,'edited',is_,was=was,by=who('chat')),e(120,'started','claude'),e(110,'step',tr('Looked at what is sold ready-made','Посмотрел, что продаётся готовым')),e(105,'step',tr('Compared five sets with their prices','Сравнил пять наборов с ценами')),e(100,'step',tr('Measured the beds by the photos','Измерил грядки по фотографиям')),
  e(90,'answered',tr('The user has said it in the chat:\n\n> and don\'t touch the neighbour\'s tap, please\n\nSo only our tap by the kitchen.','Пользователь написал в чате:\n\n> и соседский кран не трогай, пожалуйста\n\nЗначит, только наш кран у кухни.'),by=who('chat')),
  e(85,'said',tr('How long does the hose last?','А сколько шланг прослужит?')),e(84,'replied',tr('Five or six summers, if it is taken in for the winter.','Лет пять-шесть, если убирать на зиму.')),e(60,'asked',ask)])
task('e6done',status='done',title=tr('A plan of the beds','План грядок'),text=tr('Draw a plan of the beds.','Нарисовать план грядок.'),created=now-500*m,done=now-90*m,result=tr('The plan is in `beds.md`: six beds.','План лежит в `beds.md`: шесть грядок.'),events=[e(500,'added',''),e(400,'started','claude'),e(90,'done',tr('The plan is in `beds.md`: six beds.','План лежит в `beds.md`: шесть грядок.'))])
E=lambda i,n,proj,kind,q,age,**k: dict(id=i,kind=kind,need=k.pop('need','decide'),at=now-age*m,chat=ID(n),project=proj,question=q,by=dict(kind='chat',name=proj,engine='claude'),**k)
json.dump(dict(open=[],notices=[E(f'n/{ID(4)}/e3',4,'mimic','notice',nt,20,need='know',item='e3',brief=n)],
 history=[E(f'q/{ID(1)}/z1',1,'atlas','question',tr('Shall the map open on the whole world or on your town?','Открывать карту на всём мире или на вашем городе?'),300,item='z1',closed=now-280*m,how='answered',answer=tr('On my town','На моём городе')),
  E(f'q/{ID(2)}/z2',2,'garden','question',tr('Shall I ask about the fence once more in the spring?','Спросить о заборе ещё раз весной?'),400,item='z2',closed=now-350*m,how='taken',why=tr('the neighbour has mended the fence','сосед сам починил забор')),
  E(f'a/{ID(3)}/z3',3,'steno','ask',tr('May the agent run this command?','Разрешить агенту эту команду?'),500,item='z3',need='allow',command='git push --force',closed=now-490*m,how='denied')]),open(S+'/state/inbox.json','w'),ensure_ascii=False)

if 'pictures' in sys.argv[2:]:
    import hashlib,io
    from PIL import Image,ImageDraw,ImageFont
    font=lambda size: ImageFont.truetype('/System/Library/Fonts/SFNS.ttf',size)
    def icon(ground,mark,size=512,kind=0):
        im=Image.new('RGB',(size,size),ground); d=ImageDraw.Draw(im); u=size/512
        if kind==0: d.ellipse([96*u,96*u,416*u,416*u],outline=mark,width=int(30*u)); d.polygon([(256*u,140*u),(300*u,256*u),(256*u,372*u),(212*u,256*u)],fill=mark)
        elif kind==1: d.polygon([(256*u,80*u),(330*u,256*u),(256*u,432*u),(182*u,256*u)],fill=mark)
        elif kind==2: [d.line([(96*u,(150+n*70)*u),(416*u,(110+n*70)*u)],fill=mark,width=int(26*u)) for n in range(4)]
        else: d.ellipse([130*u,90*u,382*u,342*u],fill=mark); d.polygon([(150*u,280*u),(362*u,280*u),(256*u,450*u)],fill=mark); d.ellipse([206*u,166*u,306*u,266*u],fill=ground)
        return im
    looks=[('#10243f','#6fd3ff',0),('#2b1036','#ffb3e6',1),('#0f2d20','#8ff0b5',2),('#3a1c0c','#ffc58a',3)]
    def keep(chat,im,**k):
        b=io.BytesIO(); im.save(b,'PNG'); id='b-'+hashlib.sha256(b.getvalue()).hexdigest()[:24]; d=f'{S}/state/images/{ID(chat)}'; os.makedirs(d,exist_ok=True)
        open(f'{d}/{id}','wb').write(b.getvalue()); r=min(1,800/im.width,2000/im.height); b=io.BytesIO()
        im.resize((int(im.width*r),int(im.height*r))).save(b,'JPEG',quality=82); open(f'{d}/{id}-s','wb').write(b.getvalue())
        return dict(id=id,w=im.width,h=im.height,**k)
    def asks(n,proj,before,q,replies,pics,**k):
        chat(n,proj,[t('f1','user',tr('How is it going?','Как успехи?'),12),t('f2','text',before+'\n\n'+q+'\n\n'+'\n'.join('- → '+x for x in replies),11),turn('f3',11)],question_n=1,questions=[dict(id='f2',n=1,text=q,replies=replies,at=now-(8+n)*m,pictures=pics,**k)])
    names=[tr('The compass','Компас'),tr('The needle','Стрелка'),tr('The waves','Волны'),tr('The pin','Метка')]
    asks(5,'compass',tr('Four icons are drawn, each seen well at a small size too.','Нарисовал четыре значка, каждый хорошо виден и в малом размере.'),tr('Which icon shall Compass have on the phone?','Какой значок поставить приложению Compass?'),names,
     [keep(5,icon(a,b,kind=c),alt=names[i],reply=names[i]) for i,(a,b,c) in enumerate(looks)])
    sheet=Image.new('RGB',(1360,3600),'#f4f1ea'); d=ImageDraw.Draw(sheet); d.text((70,60),tr('Ferry: the icon, 4 variants','Ferry: значок, 4 варианта'),fill='#222',font=font(64))
    for i,(a,b,c) in enumerate(looks):
        y=200+i*840; d.text((70,y),f'{i+1}. {names[i]}',fill='#222',font=font(52)); sheet.paste(icon(a,b,620,c),(70,y+90)); sheet.paste(icon(a,b,300,c),(760,y+90)); sheet.paste(icon(a,b,150,c),(1120,y+90))
        d.text((760,y+430),tr('On the home screen,\nin the settings and in\na notification','На экране «Домой»,\nв настройках\nи в уведомлении'),fill='#666',font=font(40),spacing=14)
    os.makedirs(f'{S}/projects/ferry',exist_ok=True); sheet.save(f'{S}/projects/ferry/sheet.png'); all_=tr('All the variants','Все варианты')
    asks(6,'ferry',tr('Here they are on one sheet:','Вот они на одном листе:')+f'\n\n![{all_}](sheet.png)',tr('Which of the four icons on the sheet shall Ferry have?','Какой из четырёх значков с листа поставить приложению Ferry?'),names,[keep(6,sheet,alt=all_,in_text=True)])
    long=[tr('The list on top, the button below','Список сверху, кнопка внизу'),tr('Large cards, two in a row','Крупные карточки по две в ряд'),tr('A calendar with the days','Календарь с днями недели')]; pics=[]
    for i,(a,b,c) in enumerate(looks[:3]):
        im=Image.new('RGB',(600,1300),a); d=ImageDraw.Draw(im); d.rounded_rectangle([40,80,360,140],20,fill=b)
        for r in range(6 if i==0 else 4): [d.rounded_rectangle([x,200+r*(130 if i==0 else 250),x+w,300+r*(130 if i==0 else 250)+(0 if i==0 else 110)],24,outline=b,width=6) for x,w in ([(40,520)] if i==0 else [(40,245),(315,245)] if i==1 else [(40+q_*132,120) for q_ in range(4)])]
        pics.append(keep(7,im,alt=long[i],reply=long[i]))
    asks(7,'loom',tr('Tried the first screen in three ways.','Попробовал первый экран тремя способами.'),tr('Which first screen shall Loom open with?','С какого первого экрана начинать приложению Loom?'),long+[tr('None of them','Ни один')],pics)
