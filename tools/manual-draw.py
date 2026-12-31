#!/usr/bin/env python3
"""Draws the schemes of the docs for people, manual/<language>/img/*.svg, in all languages (docs/manual.md). Run from the project: tools/manual-draw.py"""
import re
M,V,P,B,T,U,R,L='#5CF2CF','#9D8CFF','#FF6BA8','#79B8FF','#ECECEE','#A3A3AC','#2C2C31','#4A4A52'
# The words of the schemes, in every language: ru, de, fr, es, pt-BR, ja, ko. What the screens say too is as they say it.
LANGS=('ru','de','fr','es','pt-BR','ja','ko')
SAID={
 'Fix the form':('Почини форму','Repariere das','Corrige ça','Arregla esto','Conserte isso','フォームを直して','양식을 고쳐 줘'),
 'On it':('Делаю','Mach ich','Je m’en occupe','Me pongo','Já estou vendo','対応します','시작할게요'),
 'Done':('Готово','Fertig','Terminé','Hecho','Concluído','完了','완료'),
 'Your phone':('Ваш телефон','Dein Telefon','Votre téléphone','Tu teléfono','Seu celular','スマートフォン','휴대폰'),
 'Your computer':('Ваш компьютер','Dein Computer','Votre ordinateur','Tu ordenador','Seu computador','コンピュータ','컴퓨터'),
 'Agents':('Агенты','Agenten','Agents','Agentes','Agentes','エージェント','에이전트'),
 'Projects':('Проекты','Projekte','Projets','Proyectos','Projetos','プロジェクト','프로젝트'),
 'Chats and tasks':('Чаты и задачи','Chats und Aufgaben','Chats et tâches','Chats y tareas','Chats e tarefas','チャットとタスク','채팅과 작업'),
 'at home':('дома','zu Hause','à la maison','en casa','em casa','自宅では','집에서는'),
 'directly':('напрямую','direkt','en direct','directo','direto','直接','직접'),
 'Our relay':('Наш relay','Unser Relay','Notre relay','Nuestro relay','Nosso relay','Relay','Relay'),
 'can’t read it':('не может прочесть','kann nichts lesen','ne peut rien lire','no puede leerlo','não consegue ler','中身は読めない','내용을 볼 수 없음'),
 'away from home, encrypted from end to end':('вне дома, со сквозным шифрованием','unterwegs, Ende-zu-Ende-verschlüsselt','en déplacement, chiffré de bout en bout','fuera de casa, cifrado de extremo a extremo','fora de casa, criptografado de ponta a ponta','外出先では、エンドツーエンドで暗号化','밖에서는 종단 간 암호화로'),
 'You say what you want':('Вы говорите, что нужно','Du sagst, was du willst','Vous dites ce que vous voulez','Dices lo que quieres','Você diz o que quer','やりたいことを伝える','원하는 것을 말해요'),
 '“Let customers pick a time”':('«Пусть покупатель выбирает время»','„Kunden sollen eine Zeit wählen können“','« Laisse les clients choisir l’heure »','«Que los clientes elijan la hora»','“Deixe o cliente escolher o horário”','「受け取り時間を選べるようにして」','‘손님이 시간을 고르게 해 줘’'),
 'It gets a place in the queue':('Задача встаёт в очередь','Sie kommt in die Warteschlange','Elle prend place dans la file d’attente','Entra en la cola','Ela entra na fila','キューに入る','대기열에 들어가요'),
 'several requests, several tasks':('несколько просьб — несколько задач','mehrere Wünsche, mehrere Aufgaben','plusieurs demandes, plusieurs tâches','varias peticiones, varias tareas','vários pedidos, várias tarefas','頼みごとの数だけタスクに','부탁이 여럿이면 작업도 여럿'),
 'An agent works on it':('Агент работает','Ein Agent arbeitet daran','Un agent y travaille','Un agente trabaja','Um agente trabalha','エージェントが作業','에이전트가 작업해요'),
 'you can close the app':('приложение можно закрыть','du kannst die App schließen','vous pouvez fermer l’app','puedes cerrar la app','você pode fechar o app','アプリは閉じてもOK','앱을 닫아도 돼요'),
 'It checks itself and reports':('Проверяет себя и пишет отчёт','Er prüft sich selbst und berichtet','Il se vérifie et fait son rapport','Se revisa y presenta un informe','Ele confere tudo e faz o relatório','自分で確認して報告','스스로 확인하고 보고해요'),
 'what’s done, what changed':('что сделано, что изменилось','was fertig ist, was sich geändert hat','ce qui est fait, ce qui a changé','qué se hizo, qué cambió','o que foi feito, o que mudou','できたことと、変わったところ','한 일과 바뀐 것'),
 'Has a question?':('Есть вопрос?','Eine Frage?','Une question ?','¿Alguna duda?','Alguma dúvida?','質問があれば','궁금한 게 있으면'),
 'It asks and waits':('Спросит и подождёт','Er fragt und wartet','Il la pose et attend','Pregunta y espera','Pergunta e espera','聞いて待つ','묻고 기다려요'),
 'Not started':('Не начата','Nicht begonnen','Non commencée','Sin empezar','Não iniciada','未着手','시작 전'),
 'its turn comes':('подходит очередь','sie ist an der Reihe','son tour arrive','le llega el turno','chega a vez dela','順番が来る','차례가 되면'),
 'In progress':('В работе','In Arbeit','En cours','En curso','Em andamento','進行中','진행 중'),
 'Needs you':('Ждёт вас','Braucht dich','À vous de jouer','Te necesita','Precisa de você','要対応','확인 필요'),
 'a question,':('вопрос,','eine Frage,','une question,','una pregunta,','uma pergunta,','質問や','질문이나'),
 'a permission':('разрешение','eine Erlaubnis','une autorisation','un permiso','uma permissão','許可の確認','권한 요청'),
 'Waiting':('В ожидании','Wartet','En attente','En espera','Em espera','待機中','대기 중'),
 'a long build,':('долгая сборка,','ein langer Build,','un long build,','un build largo,','um build longo,','長いビルドや','긴 빌드나'),
 'other work':('другая работа','andere Arbeit','un autre travail','otro trabajo','outro trabalho','ほかの作業','다른 작업'),
 'Your project, main branch':('Ваш проект, основная ветка','Dein Projekt, Hauptbranch','Votre projet, branche principale','Tu proyecto, rama principal','Seu projeto, branch principal','プロジェクト（メインのブランチ）','내 프로젝트, 기본 브랜치'),
 'Pick-up time':('Время выдачи','Abholzeit','Heure de retrait','Hora de recogida','Hora da retirada','受け取り時間','픽업 시간'),
 'Holiday hours':('Часы в праздники','Feiertagszeiten','Horaires de fêtes','Horario festivo','Horário de feriado','祝日の営業時間','휴일 영업시간'),
 'Prices':('Цены','Preise','Prix','Precios','Preços','価格','가격'),
 'Waits to merge':('Ждёт слияния','Wartet aufs Mergen','À fusionner','Espera la fusión','Espera o merge','マージ待ち','병합 대기'),
 'copy':('копия','Kopie','copie','copia','cópia','コピー','사본'),
 'Merged one at a time':('Вливаются по одной','Einzeln gemergt','Fusionnées une par une','Se fusionan de una en una','Merge de uma por vez','ひとつずつマージ','하나씩 병합'),
 'The five-hour limit':('Лимит на пять часов','Das 5-Stunden-Limit','La limite de cinq heures','El límite de cinco horas','O limite de cinco horas','5時間の上限','5시간 한도'),
 'chats and tasks':('чаты и задачи','Chats und Aufgaben','chats et tâches','chats y tareas','chats e tarefas','チャットとタスク','채팅과 작업'),
 'tasks pause here, the rest is for chats':('здесь задачи встают на паузу, остаток для чатов','hier pausieren Aufgaben, der Rest ist für Chats','ici les tâches s’arrêtent, le reste est pour les chats','aquí se pausan las tareas, el resto es para los chats','aqui as tarefas pausam, o resto é para os chats','ここでタスクは一時停止、残りはチャット用','여기서 작업은 멈추고 나머지는 채팅용'),
 'Tasks paused':('Задачи на паузе','Aufgaben pausiert','Tâches en pause','Tareas en pausa','Tarefas em pausa','一時停止','작업 일시 정지'),
 'Reset':('Сброс','Reset','Remise à zéro','Renovación','Renovação','リセット','초기화'),
 'Tasks go on':('Задачи идут','Es geht weiter','Tâches reprises','Tareas en marcha','Tarefas seguem','タスク再開','작업 계속'),
}
# How much room a text has; a longer one is drawn smaller. Not here: as much as it takes.
ROOM={'Fix the form':94,'On it':94,'Done':94,'Your phone':122,'Your computer':158,'Agents':126,'Projects':126,'Chats and tasks':126,'at home':130,'directly':130,'Our relay':140,
 'can’t read it':140,'away from home, encrypted from end to end':470,'An agent works on it':200,'you can close the app':200,'It checks itself and reports':400,'Has a question?':128,'It asks and waits':128,
 'Needs you':112,'Waiting':112,'a question,':136,'a permission':136,'a long build,':136,'other work':136,'Pick-up time':134,'Holiday hours':134,'Prices':134,'In progress':112,'Waits to merge':128,
 'Merged one at a time':284,'tasks pause here, the rest is for chats':460,'Tasks paused':128,'Reset':100,'Tasks go on':128}
def say(s):
    if m:=re.fullmatch(r'copy (\d)',s): return s if LANG=='en' else SAID['copy'][LANGS.index(LANG)]+' '+m[1]
    if LANG=='en' or not re.search('[a-z]',s): return s
    return SAID[s][LANGS.index(LANG)]
def wide(s,z,w=400): # about how wide it is
    return sum(z*(1 if ord(c)>0x2e80 else .3 if c in ' .,:;!’’“”„«»il·I?' else .64 if c.isupper() else .56 if ord(c)<0x400 else .6) for c in s)*(1.05 if w>=600 else 1)
def tx(x,y,s,c=T,z=16,w=400,a='middle'):
    z=max(z,15.5) # on a phone it's drawn at 0.7 of this
    fit=ROOM.get(s); s=say(s)
    if LANG!='en' and fit and wide(s,z,w)>fit: z=round(z*fit/wide(s,z,w),1)
    return f'<text x="{x}" y="{y}" fill="{c}" font-size="{z}" font-weight="{w}" text-anchor="{a}">{s}</text>'
def bx(x,y,w,h,c=None,f=R,r=14,d=''): return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" fill="{f}"'+(f' stroke="{c}" stroke-width="1.5"' if c else '')+(f' stroke-dasharray="{d}"' if d else '')+'/>'
def ln(d,c=L,m=True,dash=''): return f'<path d="{d}" fill="none" stroke="{c}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"'+(f' stroke-dasharray="{dash}"' if dash else '')+'/>'
def hd(x,y,dr,c=L): # arrow head
    p={'r':f'M{x-7} {y-6}L{x} {y}L{x-7} {y+6}','l':f'M{x+7} {y-6}L{x} {y}L{x+7} {y+6}','d':f'M{x-6} {y-7}L{x} {y}L{x+6} {y-7}','u':f'M{x-6} {y+7}L{x} {y}L{x+6} {y+7}'}[dr]
    return ln(p,c)
def pill(x,y,s,c,w,h=34):
    if LANG!='en': w=min(max(w,round(wide(say(s),16,600))+26),140)
    return f'<rect x="{x-w/2}" y="{y-h/2}" width="{w}" height="{h}" rx="{h/2}" fill="{c}" fill-opacity=".18"/>'+tx(x,y+5.5,s,c,16,600)
def save(n,w,h,*b): open(f'manual/{LANG}/img/{n}.svg','w').write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w*7//8}" height="{h*7//8}" font-family="Exo 2, system-ui, sans-serif">\n'+'\n'.join(b)+'\n</svg>\n')
def draw():
    # parts
    save('parts',480,330,
     bx(10,20,130,180,M), bx(24,40,102,34,f='#212125',r=9), tx(75,62,'Fix the form',T,13), bx(24,84,102,34,f='#212125',r=9), tx(75,106,'On it',M,13), bx(24,128,102,34,f='#212125',r=9), tx(75,150,'Done',M,13), tx(75,188,'Your phone',U,14),
     bx(300,20,170,180,V), tx(385,52,'Your computer',T,16,600), bx(316,68,138,34,f='#212125',r=9), tx(385,90,'Agents',V,14), bx(316,108,138,34,f='#212125',r=9), tx(385,130,'Projects',V,14), bx(316,148,138,34,f='#212125',r=9), tx(385,170,'Chats and tasks',V,14),
     ln('M150 90H290',M), hd(290,90,'r',M), hd(150,90,'l',M), tx(220,76,'at home',U,14), tx(220,114,'directly',U,14),
     ln('M75 200V262H165',V,dash='2 7'), ln('M315 262H385V200',V,dash='2 7'), hd(385,206,'u',V), hd(75,206,'u',V),
     bx(165,232,150,60,L), tx(240,258,'Our relay',T,16,600), tx(240,279,'can’t read it',U,13), tx(240,318,'away from home, encrypted from end to end',U,14))
    # task path (vertical)
    def st(y,n,c,a,b): return f'<circle cx="34" cy="{y}" r="17" fill="{c}" fill-opacity=".18"/>'+tx(34,y+6,str(n),c,17,700)+tx(68,y-3,a,T,17,600,'start')+tx(68,y+18,b,U,14,400,'start')
    rows=[(B,'You say what you want','“Let customers pick a time”'),(B,'It gets a place in the queue','several requests, several tasks'),(M,'An agent works on it','you can close the app'),(M,'It checks itself and reports','what’s done, what changed')]
    b=[]
    for i,(c,a,d) in enumerate(rows):
        y=34+i*78; b.append(st(y,i+1,c,a,d))
        if i<3: b+= [ln(f'M34 {y+23}V{y+53}'),hd(34,y+54,'d')]
    y=34+2*78
    b+=[bx(330,y-38,140,76,P,f='#2C2C31'),tx(400,y-8,'Has a question?',P,15,600),tx(400,y+15,'It asks and waits',U,13),ln(f'M272 {y-4}H322',P,dash='2 7'),hd(323,y-4,'r',P)]
    save('task-path',480,306,*b)
    # states
    save('states',480,330,
     pill(240,30,'Not started',B,130), ln('M240 50V96'),hd(240,97,'d'),tx(252,78,'its turn comes',U,14,400,'start'),
     pill(240,120,'In progress',M,130),
     ln('M172 112H96V166'),hd(96,167,'d'), ln('M126 190H190V142'),hd(190,141,'u'),
     pill(72,190,'Needs you',P,116), tx(72,228,'a question,',U,14),tx(72,246,'a permission',U,14), tx(158,212,'you answer',U,14,400,'start') if 0 else '',
     ln('M308 112H384V166'),hd(384,167,'d'), ln('M354 190H290V142'),hd(290,141,'u'),
     pill(408,190,'Waiting',V,106), tx(408,228,'a long build,',U,14),tx(408,246,'other work',U,14),
     ln('M240 140V270'),hd(240,271,'d'), tx(240,0,'') ,
     pill(240,296,'Done',M,90))
    # copies
    b=[bx(10,10,460,44,L),tx(26,38,'Your project, main branch',T,16,600,'start')]
    for i,(n,c,s,w) in enumerate([('Pick-up time',M,'In progress',112),('Holiday hours',M,'In progress',112),('Prices',V,'Waits to merge',134)]):
        x=10+i*157; b+=[ln(f'M{x+73} 54V92'),hd(x+73,93,'d'),bx(x,98,146,98,c),tx(x+73,124,n,T,16,600),tx(x+73,145,f'copy {i+1}',U,13),pill(x+73,172,s,c,w,28).replace('font-size="16"','font-size="15.5"')]
        b+=[ln(f'M{x+73} 196V222H240V250' if i!=1 else f'M{x+73} 196V250',V)]
    b+=[hd(240,251,'d',V),bx(90,258,300,44,V),tx(240,286,'Merged one at a time',V,16,600)]
    save('copies',480,312,*b)
    # limit
    save('limit',480,214,
     tx(10,24,'The five-hour limit',T,16,600,'start'),
     '<rect x="10" y="42" width="460" height="26" rx="13" fill="#2C2C31"/>',
     '<path d="M23 42H437V68H23A13 13 0 0 1 23 42Z" fill="#5CF2CF" fill-opacity=".75"/>','<path d="M441 42H457A13 13 0 0 1 457 68H441Z" fill="#9D8CFF"/>',
     tx(210,60,'chats and tasks','#161618',14,600), ln('M439 34V76',P), tx(470,24,'95%',P,16,600,'end'),
     ln('M439 84V104',L), tx(470,122,'tasks pause here, the rest is for chats',U,14,400,'end'),
     bx(10,146,140,52,L),tx(80,177,'Tasks paused',V,15,600), ln('M156 172H176'),hd(177,172,'r'),
     bx(184,146,112,52,L),tx(240,177,'Reset',T,15,600), ln('M302 172H322'),hd(323,172,'r'),
     bx(330,146,140,52,L),tx(400,177,'Tasks go on',M,15,600))
for LANG in ('en',*LANGS): draw()
