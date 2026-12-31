"""Hegemon as somebody else has it: few projects, few agents (docs/testing.md).
Usage: stage-person.py <scratch dir> <case>, its server stopped. Cases:
  empty  Claude, no projects at all      fresh  Claude, one folder, nothing said yet
  one    Claude, one project             three  Claude, three unrelated projects
  two    Claude and Codex, two projects  many   all four, eleven projects
  begun  Claude, one project whose first two tasks have just come from the chat
  hq     many, with the chat over all projects begun      topics  many, with topics: one asks, one is unread, one from a message, two are old
Makes the state's folders, the projects (git) and a `claude` that sleeps. Start the server with TOWER_AGENTS=staged, <dir>/bin first in PATH."""
import json, os, shutil, subprocess, sys, time
S, case = os.path.abspath(sys.argv[1]), sys.argv[2]
hq, topics = case == 'hq', case == 'topics'
if hq or topics: case = 'many'
now = int(time.time() * 1000); m = 60000; H = 3600; D = 24 * H
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'state/topics', 'state/topic-folders', 'projects'): shutil.rmtree(f'{S}/{d}', ignore_errors=True) # its keys stay, so the app stays tied
for d in ('state/chats', 'state/tasks', 'projects', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)
for f in ('limits', 'codex-limits', 'go-plan', 'antigravity-limits', 'folders'):
    if os.path.exists(f'{S}/state/{f}.json'): os.remove(f'{S}/state/{f}.json')
write = lambda name, v: json.dump(v, open(f'{S}/state/{name}.json', 'w'), ensure_ascii=False)
# The lists of models as the real server has them: nothing private is in these files.
real = os.path.expanduser('~/Library/Application Support/hegemon/')
for f in ('models', 'codex-models', 'antigravity-models', 'opencode-levels'):
    if os.path.exists(real + f + '.json'): shutil.copy(real + f + '.json', S + '/state/')

on = dict(two=('claude', 'codex'), many=('claude', 'codex', 'opencode', 'antigravity')).get(case, ('claude',))
plans = dict(claude='pro', codex='plus', opencode='go', antigravity='')
write('agents', {a: dict(id=a, state='ready' if a in on else 'absent', plan=plans[a] if a in on else '', openrouter=a == 'opencode' and a in on) for a in plans})
win = lambda used, minutes, left, group=None: dict(used=used, minutes=minutes, resets=now // 1000 + left, **(dict(group=group) if group else {}))
write('limits', dict(status='allowed', unifiedWindows=dict(five_hour=dict(utilization=.38, resetsAt=now // 1000 + 2 * H + 1500), seven_day=dict(utilization=.21, resetsAt=now // 1000 + 3 * D))))
if 'codex' in on: write('codex-limits', dict(windows=[win(.12, 300, 4 * H), win(.03, 10080, 6 * D)], plan='plus', at=now // 1000))
if 'opencode' in on: write('go-plan', dict(windows=[win(.02, 300, H), win(.01, 10080, 3 * D), win(.05, 43200, 20 * D)], at=now // 1000))
if 'antigravity' in on: write('antigravity-limits', dict(windows=[win(.21, 300, 4 * H, 'gemini'), win(.07, 10080, 6 * D, 'gemini'), win(.08, 300, 4 * H, 'others'), win(.04, 10080, 6 * D, 'others')], at=now // 1000))
write('settings', dict(model='haiku'))

about = {}
def project(name, desc, said=None, ago=0, tasks=(), cards=False, model='haiku', model_id='claude-haiku-5-5'):
    d = f'{S}/projects/{name}'; os.makedirs(d)
    git = lambda *a: subprocess.run(['git', '-C', d, '-c', 'user.name=t', '-c', 'user.email=t@t', *a], check=True, stdout=subprocess.DEVNULL)
    git('init', '-q', '-b', 'main'); git('commit', '-q', '--allow-empty', '-m', 'first')
    about[name] = desc
    if said is None: return
    t = now - ago * m; n = len(about); id = f'{n:02}aaaaaa-1111-4222-8333-444444444444'
    items = [dict(id='u1', kind='user', text=said[0], ts=iso(t - 3 * m), state='sent'), dict(id='a1', kind='text', text=said[1], ts=iso(t), state='done'),
             dict(id='n1', kind='turn', ts=iso(t), duration_ms=42000)]
    if cards: items[2:2] = [dict(id=f'k{i}', kind='task', ts=iso(t), todo=dict(id=f'T-t{n}{"abcdefgh"[i]}xyz', key=f'hgm-t{n}{"abcdefgh"[i]}xyz', title=title, text=title + '.', status='new')) for i, (title, _) in enumerate(tasks)]
    json.dump(dict(meta=dict(id=id, project=name, title=name, created=iso(now - 9e8), updated=iso(t), started=True, prompt_rev=99, model=model, model_id=model_id,
                             engine='codex' if model.startswith('cx:') else '', context_tokens=48000, answered_at=t, read_at=now, auto={}), items=items),
              open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)
    for i, (title, status) in enumerate(tasks):
        key = f't{n}{"abcdefgh"[i]}xyz'; done = dict(done=now - (i + 1) * 40 * m, result='Готово и проверено.') if status == 'done' else {}
        if status == 'needs_you': done = dict(skipped='Экран готов.\n\nКакой звук поставить?')
        json.dump(dict(id='T-' + key, key='hgm-' + key, title=title, text=title + '.', auto=status == 'running', go=status == 'running', created=now - 300 * m, project=name,
                       status='new' if status == 'running' else status, order=i, updated=now - i * m, events=[dict(at=now - 300 * m, kind='added', text='')]) | done,
                  open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)

shop = ('flower-shop', 'Сайт цветочного магазина: каталог, корзина, доставка')
said = ('Сделай, чтобы корзина не терялась после обновления страницы, и письмо покупателю после заказа', 'Добавил обе как задачи. Первая уже идёт: корзина будет храниться в браузере, а после входа в аккаунт переедет на сервер.')
tasks = [('Корзина не теряется при обновлении', 'running'), ('Письмо покупателю после заказа', 'new'), ('Фильтр по цене в каталоге', 'new'), ('Кнопка «Купить» на телефоне', 'done'), ('Новые фото на главной', 'done')]
if case == 'fresh':
    project(*shop)
    for f in ('index.html', 'style.css', 'cart.js', 'README.md'): open(f'{S}/projects/{shop[0]}/{f}', 'w').write('\n') # for the examples of a first task
elif case == 'begun': project(*shop, said, 4, tasks[:2], cards=True)
elif case != 'empty':
    project(*shop, said, 4, tasks)
    if case in ('two', 'three', 'many'):
        project('thesis', 'Диплом: разбор данных опроса и графики', ('Построй графики по третьей главе', 'Готово, четыре графика лежат в figures. На третьем видно, что выборка до 25 лет маленькая.'), 190,
                [('Подписи к графикам на английском', 'new')], *(('cx:gpt-6-luna', 'gpt-6-luna') if case == 'two' else ()))
    if case in ('three', 'many'): project('home-lights', 'Свет дома по расписанию')
    if case == 'many':
        for i, n in enumerate(('meds', 'garden-planner', 'weather-station', 'home-inventory', 'recipes', 'invoices', 'running-log', 'old-blog')): project(n, 'Ещё один проект', ('Привет', 'Готово, проверил на телефоне.'), 300 + i * 500)
write('descriptions', {k: dict(text=v, source='manual', updated_at=iso(now)) for k, v in about.items()})

if hq: # one matter given to two projects, and what came of it
    id, t = '00aaaaaa-1111-4222-8333-444444444444', now - 9 * m
    rows = [dict(kind='user', text='Во всех сайтах поменяй телефон в подвале, новый: 555-01-23. Когда будет везде, скажи.', state='sent'),
            dict(kind='notice', text='Task for flower-shop: Новый телефон в подвале', chat='01aaaaaa-1111-4222-8333-444444444444'),
            dict(kind='notice', text='Task for thesis: Новый телефон в подвале', chat='02aaaaaa-1111-4222-8333-444444444444'),
            dict(kind='text', text='Дал по задаче обоим проектам. Скажу, когда телефон поменяется везде.', state='done'), dict(kind='turn', duration_ms=21000),
            dict(kind='user', text='**thesis**: Новый телефон в подвале', state='sent', **{'from': 'Done in thesis'}),
            dict(kind='text', text='Телефон поменян на обоих сайтах, старого нигде не осталось.', state='done'), dict(kind='turn', duration_ms=9000)]
    items = [dict(id=f'q{i}', ts=iso(t + i * 1000), **r) for i, r in enumerate(rows)]
    json.dump(dict(meta=dict(id=id, project='', title='HQ', created=iso(now - 9e8), updated=iso(t + 9000), started=True, prompt_rev=99, model='haiku', model_id='claude-haiku-5-5', context_tokens=31000,
                             answered_at=t, read_at=0, auto={}), items=items), open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)

if topics:
    os.makedirs(f'{S}/state/topics')
    def topic(n, title, ago, *said, unread=False, first=None, **meta):
        id, t, folder = f'{n:02}bbbbbb-1111-4222-8333-444444444444', now - ago * m, f'{n:02}bbbbbb'
        os.makedirs(f'{S}/state/topic-folders/{folder}')
        rows = ([first] if first else []) + [r for q, a in said for r in (dict(kind='user', text=q, state='sent'), dict(kind='text', text=a, state='done'), dict(kind='turn', duration_ms=9000))]
        items = [dict(id=f'p{i}', ts=iso(t - (len(rows) - i) * 1000), **r) for i, r in enumerate(rows)]
        json.dump(dict(meta=dict(id=id, project='topic/' + folder, title=title, created=iso(t - 9000), updated=iso(t), started=True, prompt_rev=99, model='haiku', model_id='claude-haiku-5-5',
                                 context_tokens=21000, answered_at=t, read_at=0 if unread else now, auto={}, **meta), items=items), open(f'{S}/state/topics/{id}.json', 'w'), ensure_ascii=False)
    topic(1, 'Какой роутер взять для дачи', 6, ('Какой роутер взять для дачи? Интернет через 4G, дом деревянный, 80 метров', 'Берите роутер со встроенным модемом LTE Cat 6 и двумя разъёмами под внешнюю антенну. Дерево Wi-Fi почти не глушит, второй точки не понадобится.\n\n- **Модем** Cat 6 держит две полосы сразу: вечером, когда вышка загружена, это заметно.\n- **Антенна** нужна, если телефон на даче показывает меньше трёх делений.'), unread=True)
    topic(2, 'Хранить корзину в браузере или на сервере', 50, ('А если человек оформляет с двух устройств?', 'Тогда корзина в браузере разъедется. Для входа в аккаунт её лучше держать на сервере, а гостю хватит браузера.'), topic_of='flower-shop',
          first=dict(kind='notice', text='About a message in flower-shop', chat='01aaaaaa-1111-4222-8333-444444444444', summary='Добавил обе как задачи. Первая уже идёт: корзина будет храниться в браузере, а после входа в аккаунт переедет на сервер.'))
    topic(3, 'Переименовать фото по дате съёмки', 1500, ('Как переименовать фотографии по дате съёмки?', 'Одной командой exiftool, имена получатся вида 2026-12-24_18-30-05.jpg. Скажите, где они лежат, и я сделаю.'))
    topic(4, 'Чем отличается HEIC от JPEG', 60 * 24 * 40, ('Чем отличается HEIC от JPEG?', 'HEIC вдвое меньше при том же качестве, но открывается не везде.'))
    topic(5, 'Билеты в Казань на майские', 60 * 24 * 60, ('Когда покупать билеты в Казань на майские?', 'За 90 дней открывается продажа, дешевле всего в первый день.'))
