"""A scratch server, stopped: cancelled tasks beside all the other states (docs/projects-list.md, Cancelling).
python3 tools/stage-cancel.py $S [en]; start it with $S/bin first in PATH (a `claude` that only sleeps) and TOWER_AGENTS=staged. Then
HegemonUITests/CancelTask, testLook as often as wanted, testCancel once a staging."""
import json,time,sys,os,subprocess
S=sys.argv[1]; St=S+'/state/'; en=len(sys.argv)>2; now=int(time.time()*1000); m=60000
tr=lambda r,e: e if en else r
iso=lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(t/1000))
for d in ('state/chats','state/tasks','projects/garden','projects/shop','bin'): os.makedirs(S+'/'+d,exist_ok=True)
open(S+'/bin/claude','w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S+'/bin/claude',0o755)
json.dump(dict(projects_dir=S+'/projects'),open(S+'/config.json','w')) if not os.path.exists(S+'/config.json') else None
A,B='aaaaaaaa-1111-4222-8333-444444444444','bbbbbbbb-1111-4222-8333-444444444444'
e=lambda age,kind,text='',**k: dict(at=now-age*m,kind=kind,text=text,**k)
def dump(o,p): json.dump(o,open(St+p,'w'),ensure_ascii=False)
def chat(id,proj,items=[],**k): dump(dict(meta=dict(id=id,project=proj,title=proj,created=iso(now-9e7),updated=iso(now),started=True,prompt_rev=99,**k),items=[
 dict(id='u',kind='user',text=tr('Привет','Hello'),state='sent',ts=iso(now-90*m)),dict(id='t',kind='text',text=tr('Привет!','Hello!'),state='done',ts=iso(now-90*m)),*items,dict(id='n',kind='turn',ts=iso(now-89*m),duration_ms=2000)]),'chats/'+id+'.json')
def task(key,proj,order,title,text,status='new',**k):
    t=dict(dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=True,created=now-300*m,project=proj,status=status,order=order,updated=now,events=[e(300,'added','chat')]),**k); dump(t,'tasks/hgm-'+key+'.json'); return t
def cancelled(key,proj,order,title,text,age,why,who='',ev=[],**k):
    return task(key,proj,order,title,text,'done',cancelled=True,done=now-age*m,result=why,events=[e(300,'added','chat'),*ev,e(age,'cancelled',why,**({'who':who} if who else {}))],
        was=dict(id='T-'+key,key='hgm-'+key,text='',auto=True,created=now-300*m,readonly=False,alone=False,model=''),**k)
c=lambda h,s: dict(hash=h,subject=s)
go=[e(120,'started','claude'),e(100,'step',tr('Собрал корзину из двух частей','The cart is put together'))]
pay=cancelled('pay7aa','garden',0,tr('Оплата картой в корзине','Card payments in the cart'),tr('Сделать оплату картой прямо в корзине, без перехода на другой сайт.','Let people pay by card right in the cart, without leaving the site.'),40,
    tr('Решили принимать оплату только при получении: карта пока не нужна.','We take payment on delivery only, so cards are not needed for now.'),'chat',go,sent=True,tries=1,
    runs=[dict(started=now-120*m,ended=now-40*m,how='cancelled',repos=[dict(path='.',copy=1,branch='main',commits=[c('51b7aa4',tr('Корзина: сумма считается одним местом','The cart sums up in one place'))],unfinished=[dict(name='hgm-pay7aa',commits=[c('c09d3e1',tr('Форма карты, ещё без проверки номера','The card form, no check of the number yet'))])])])])
cancelled('fldr2b','garden',1,tr('Новые фотографии на главной','New photos on the front page'),tr('Поставить летние фотографии.','Put the summer photos there.'),70,'','',[e(90,'started','claude')],sent=True,tries=1,left='folder',
    runs=[dict(started=now-90*m,ended=now-70*m,how='cancelled',repos=[dict(path='.',branch='main')])])
cancelled('alng3c','shop',0,tr('Выгрузка цен для сада','A price list for the garden'),tr('Отдавать цены файлом.','Give the prices as a file.'),40,'','hgm-pay7aa')
task('dne4dd','garden',0,tr('Карта проезда','A map of the way'),tr('Добавить карту.','Add a map.'),'done',done=now-55*m,result=tr('Карта стоит на странице контактов.','The map is on the contacts page.'),events=[e(300,'added','chat'),e(80,'started','claude'),e(55,'done',tr('Карта стоит на странице контактов.','The map is on the contacts page.'))])
task('ask5ee','garden',0,tr('Поливать сад без нас','Water the garden without us'),tr('Придумать полив на время отпуска.','Think of watering for the holidays.'),'needs_you',sent=True,tries=1,replies=[tr('Капельный шланг','The drip hose'),tr('Сосед','The neighbour')],
    skipped=tr('Есть два способа, оба без лишних трат.\n\nЧем поливать?','There are two ways, both cheap.\n\nWhich one?'),events=[e(300,'added','chat'),e(30,'started','claude'),e(20,'asked',tr('Чем поливать?','Which one?'))])
task('run6ff','garden',0,tr('Каталог растений по сезонам','The plants by season'),tr('Разложить каталог по сезонам.','Sort the catalogue by season.'),go=True)
task('new7gg','garden',1,tr('Поиск по каталогу','A search in the catalogue'),tr('Искать по названию и по сорту.','Search by name and kind.'),auto=False)
task('nxt8hh','garden',2,tr('Подсказки в поиске','Hints in the search'),tr('Подсказывать названия, пока человек печатает.','Suggest names while one types.'),auto=False,follows=True)
task('los9jj','garden',3,tr('Возврат оплаты с карты','Refunds to the card'),tr('Возвращать деньги на карту.','Send the money back to the card.'),auto=False,lost=dict(key='hgm-pay7aa',name=pay['title'],auto=True))
card={k:pay[k] for k in ('id','key','title','text','created','cancelled','done','result')}
chat(A,'garden',[dict(id='task-'+card['id'],kind='task',ts=iso(now-90*m),state='done',todo=card),dict(id='nn',kind='notice',text='The task was cancelled',ts=iso(now-40*m),state='done')])
chat(B,'shop')
