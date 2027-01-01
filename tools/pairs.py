#!/usr/bin/env python3
"""The app and the browser's page side by side, on the same made-up data (docs/web-app.md, App and page side by side). In <dir> is everything of it.
  tools/pairs.py <dir> up [<xctestrun's folder>]   builds the server and relay, stages the data, ties the app on tools/sim.sh's simulator and lets Safari in; the app is built before:
                                                   cd ios && xcodegen generate && xcodebuild build-for-testing ... -derivedDataPath build/sim
  tools/pairs.py <dir> up more                     the same with other data: what few tasks have on their page (a limit, a review, things made, how it's done)
  tools/pairs.py <dir> shoot [<words>...]          the pairs whose names have one of the words, or all: <dir>/pairs/<name>.png, the app on the left
  tools/pairs.py <dir> again [<words>...]          the same, but the page alone is shot, beside the app's pictures from before: twice as fast after a change of web/
  tools/pairs.py <dir> do app|web "<line>" ...     by hand, in the words of ios/HegemonUITests/Drive.swift; ends with a shot: <dir>/shots/hand.png
  tools/pairs.py <dir> page                        after a change of web/: builds it, puts it into the server and starts that anew
  tools/pairs.py <dir> tie                         ties the app and lets Safari in once more
  tools/pairs.py <dir> link                        a one-time link to the page, for another browser
  tools/pairs.py <dir> down                        stops what it started, the simulator too"""
import json, os, re, shutil, signal, subprocess, sys, time
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
S, what, rest = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3:]
PORT = 18571 + 100 * int(os.environ.get('HEGEMON_COPY') or 0)
ENV = {k: v for k, v in os.environ.items() if k != 'HEGEMON_CHAT'} | dict(TOWER_STATE=S + '/state', TOWER_CONFIG=S + '/config.json', HEGEMON_SOCKET=S + '/state/local.sock', TOWER_AGENTS='staged', PATH=S + '/bin:' + os.environ['PATH'])
run = lambda *a, **k: subprocess.run(a, check=True, **k)
read = lambda f: open(f'{S}/{f}').read().strip()
GARDEN, STENO, ATLAS = 'aaaaaaa7-1111-4222-8333-444444444444', 'dddddddd-3333-4222-8333-444444444444', 'dddddddd-1111-4222-8333-444444444444'
SHOP, SHOW, FULL, CARDS = '01aaaaaa-1111-4222-8333-444444444444', 'eeeeeeee-7777-4222-8333-555555555555', 'cccccccc-1111-4222-8333-444444444444', 'dddddddd-1111-4222-8333-444444444444'

def show():
    """A chat with an answer of every kind of text, things attached, ready answers."""
    from PIL import Image; import base64, io
    now = time.time(); iso = lambda ago: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(now - ago * 60)); os.makedirs(S + '/projects/atelier', exist_ok=True)
    def picture(color, size=(240, 160)):
        b = io.BytesIO(); Image.new('RGB', size, color).save(b, 'JPEG'); return base64.b64encode(b.getvalue()).decode()
    def whole(n, color, size):
        """The picture as sent, with lines and numbers on it: what's enlarged, and how sharp it is, can be seen."""
        from PIL import ImageDraw, ImageFont
        i = Image.new('RGB', size, color); d = ImageDraw.Draw(i); f = ImageFont.load_default(36); os.makedirs(f'{S}/state/images/{SHOW}', exist_ok=True)
        for x in range(0, size[0], 120):
            for y in range(0, size[1], 120): d.rectangle((x, y, x + 120, y + 120), outline='white', width=2); d.text((x + 14, y + 36), f'{x // 120}.{y // 120}', 'white', font=f)
        i.save(f'{S}/state/images/{SHOW}/x0-{n}', 'JPEG', quality=90)
    whole(0, '#7a5cff', (1440, 960)); whole(1, '#2aa58a', (960, 1440))
    text = '''## Что получилось

Лента **считается** на сервере, а страница *только рисует* её. Число живёт в `feed.ts`, подробнее на [сайте](https://example.com/a) и в задаче hgm-uuzmj6.

- Первый пункт, который длиннее одной строки и поэтому переносится на вторую
- Второй пункт
  - вложенный, с `кодом`
  - ещё один
1. Сначала так
2. Потом так

> Цитата из письма: «Сделайте, чтобы было видно сразу».

| Экран | Было, мс | Стало, мс |
|:--|--:|--:|
| Список | 420 | 80 |
| Чат с картинками | 1310 | 240 |

```swift
struct Feed: View {
    let rows: [Row] // видимые
    var body: some View { ForEach(rows) { RowView($0) } }
}
```

- [x] Сделано
- [ ] Осталось

---

### Дальше
Можно убрать старый код.

| Экран | Было | Стало | Кто | Когда |
|:--|--:|--:|:--|:--|
| Список проектов | 420 мс | 80 мс | `feed.ts` | вчера |
| Чат с картинками | 1310 мс | 240 мс | сервер | сегодня |'''
    items = [dict(kind='user', text='Посмотри снимки и скажи, что не так.\n\nВот ещё `файл` с числами: https://example.com/table', images=[picture('#7a5cff'), picture('#2aa58a', (160, 240))], files=[dict(name='Числа за декабрь.csv', size=48213)], state='sent', ago=40),
             dict(kind='thinking', text='Сначала сравню снимки, потом проверю числа в таблице. Похоже, что отступы считаются дважды: один раз в списке и ещё раз в строке.', state='done', duration_ms=9000, ago=39),
             dict(kind='text', text=text, state='done', ago=38), dict(kind='turn', duration_ms=94000, cost_usd=.31, ago=38),
             dict(kind='user', text='Вот это место', re='Число живёт в `feed.ts`', state='sent', ago=20),
             dict(kind='text', text='Старый код можно убрать сейчас или оставить до конца недели.\n\nУбрать старый код ленты сейчас?\n\n- → Да, убрать\n- → Оставить до пятницы\n- → Покажи, что там', state='done', ago=19), dict(kind='turn', duration_ms=8000, cost_usd=.02, ago=19)]
    items = [dict(id=f'x{i}', ts=iso(it.pop('ago')), **it) for i, it in enumerate(items)]
    json.dump(dict(meta=dict(id=SHOW, project='atelier', title='atelier', created=iso(5000), updated=iso(19), started=True, prompt_rev=99, context_tokens=64000, context_window=200000, model_id='claude-opus-5-6'), items=items), open(f'{S}/state/chats/{SHOW}.json', 'w'), ensure_ascii=False)

def stage_more():
    """Each of these has tasks of the same numbers, and some clear them all: staged apart, renumbered, then put together."""
    conf = lambda: json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=S + '/projects', mac_name='MacBook Air'), open(S + '/config.json', 'w'))
    for d in ('data', 'shots', 'pairs', 'drive'): os.makedirs(f'{S}/{d}', exist_ok=True)
    conf(); run('python3', HERE + '/tools/stage-review.py', S, env=ENV, stdout=subprocess.DEVNULL); conf()
    for tag, script in (('s', 'spare'), ('f', 'few'), ('m', 'made')):
        part = f'{S}/part-{tag}'; run('python3', f'{HERE}/tools/stage-{script}.py', part, env=ENV)
        for at, _, files in os.walk(part + '/state'):
            to = at.replace(part, S, 1); os.makedirs(to, exist_ok=True)
            for n in files:
                new = lambda t: re.sub(r'\b(hgm-|T-)([a-f])[a-f](\d\d[a-f]{2})\b', rf'\g<1>{tag}\2\3', t)
                open(f'{to}/{new(n)}', 'w').write(new(open(f'{at}/{n}').read()))
        shutil.copytree(part + '/projects', S + '/projects', dirs_exist_ok=True); shutil.rmtree(part)

def stage():
    if os.path.exists(S + '/more'): return stage_more()
    for d in ('state/chats', 'state/tasks', 'projects', 'bin', 'data', 'shots', 'pairs', 'drive'): os.makedirs(f'{S}/{d}', exist_ok=True)
    json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=S + '/projects', mac_name='MacBook Air'), open(S + '/config.json', 'w'))
    for a in (('schedules',), ('person', 'topics'), ('usage',), ('tasks',), ('task-page',), ('inbox', 'ru', 'pictures'), ('chat',), ('news',), ('stats', '20'), ('changes',)):
        r = subprocess.run(['python3', f'{HERE}/tools/stage-{a[0]}.py', S, *a[1:]], capture_output=True, text=True, env=ENV)
        if r.returncode: print(a, r.stderr[-400:])
    json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=S + '/projects', mac_name='MacBook Air'), open(S + '/config.json', 'w'))
    show()
    shutil.copy(HERE + '/tools/claude-mock.py', S + '/bin/claude'); os.chmod(S + '/bin/claude', 0o755)

def serve():
    log = open(S + '/serve.log', 'a'); p = subprocess.Popen([S + '/bin/hegemon', 'serve'], env=ENV, stdout=log, stderr=log, start_new_session=True); open(S + '/server.pid', 'w').write(str(p.pid)); time.sleep(3)
def stop(name):
    try: os.kill(int(read(name + '.pid')), signal.SIGTERM); os.remove(f'{S}/{name}.pid'); time.sleep(1)
    except (OSError, ValueError): pass
def build():
    run(HERE + '/tools/go.sh', 'build', '-o', S + '/hegemon.new', '.', cwd=HERE + '/backend'); os.makedirs(S + '/bin', exist_ok=True); os.replace(S + '/hegemon.new', S + '/bin/hegemon')
def link():
    for _ in range(30): # on a busy computer the door opens some seconds after the server has begun
        r = subprocess.run([S + '/bin/hegemon', 'web', '--link'], env=ENV, capture_output=True, text=True); m = re.search(r'http://\S+', r.stdout)
        if m: return m[0]
        time.sleep(1)
    sys.exit(r.stderr)

RU = '-quietPush|YES|-AppleLanguages|(ru)|-AppleLocale|ru_RU'
def drive(lines):
    r = subprocess.run([HERE + '/tools/drive.sh', S + '/drive'], input='\n'.join(lines), text=True, capture_output=True).stdout.strip()
    if r != 'ok': print('  ' + r.replace('\n', '\n  '))
def app(*lines, at=''): return [f'launch {RU}{"|" + at if at else ""}', 'sleep 2.5', *lines]
def web(path, *lines): return [f'safari {read("page")}?{time.time_ns()}{path}', 'sleep 2.5', *lines]
HISTORY = ['to today.all', 'tap today.all', 'sleep 1', 'to all.history', 'tap all.history', 'sleep 1']

def pairs():
    task = lambda chat, id, *a: (app('sleep 1', *a, at=f'-demoTask|{chat}/{id}'), web(f'#/chat/{chat}/task/{id}', *a))
    if os.path.exists(S + '/more'):
        few = lambda c: c + '000000-1111-4222-8333-444444444444'; doer, shop = 'd0e00000-1111-4222-8333-444444444444', 'aaaaaaa9-1111-4222-8333-444444444444'
        return {
            'limit-paused': task(doer, 'T-sa11aa', 'sleep 2'), 'limit-new': task(doer, 'T-sa22aa', 'sleep 2'), 'made': task(few('a1'), 'T-ma11aa'), 'made-gone': task(few('a1'), 'T-ma22aa'),
            'few': task(few('a0'), 'T-fb22bb'), 'few-next': task(few('e0'), 'T-fc11cc'), 'alone': task(few('e0'), 'T-fc22cc'), 'ways-menu': task(few('e0'), 'T-fc22cc', 'tap Ещё', 'sleep 1'), 'ways': task(few('e0'), 'T-fc22cc', 'tap Ещё', 'sleep 1', 'tap Как выполнять', 'sleep 1'),
            'review': task(shop, 'T-hgm-send22', 'sleep 1'), 'review-panel': task(shop, 'T-hgm-send22', 'sleep 1', 'tap Посмотреть, что уйдёт', 'sleep 4'),
        }
    chat = lambda id, *a, w=(), to='': (app(*a, at='-openChat|' + id), web(f'#/chat/{id}{to}', *w))
    return {
        'home': (app(), web('#/')), 'home-2': (app('up'), web('#/', 'up')), 'home-3': (app('up', 'up'), web('#/', 'up', 'up')),
        'chat-show': chat(SHOW), 'chat-show-2': chat(SHOW, 'down', w=['down']), 'chat-show-3': chat(SHOW, 'down', 'down', w=['down', 'down']), 'chat-show-4': chat(SHOW, 'down', 'down', 'down', w=['down', 'down', 'down']),
        'chat-full': chat(FULL), 'chat-full-2': chat(FULL, 'down', w=['down']), 'chat-full-3': chat(FULL, 'down', 'down', w=['down', 'down']), 'chat-full-4': chat(FULL, 'down', 'down', 'down', w=['down', 'down', 'down']),
        'chat-cards': chat(CARDS),
        'tasks-of': (app('tap Задачи', at='-openChat|' + CARDS), web(f'#/chat/{CARDS}/tasks')),
        'settings': (app('sleep 2', at='-demoSettings|YES'), web('#/settings')), 'settings-2': (app('sleep 2', 'up', at='-demoSettings|YES'), web('#/settings', 'up')),
        'usage': (app('sleep 1', at='-demoUsage|YES'), web('#/usage')), 'usage-2': (app('sleep 1', 'up', at='-demoUsage|YES'), web('#/usage', 'up')), 'usage-3': (app('sleep 1', 'up', 'up', at='-demoUsage|YES'), web('#/usage', 'up', 'up')),
        'files': (app('sleep 4', at='-demoFiles|garden'), web('#/files/garden')),
        'files-menu': (app('sleep 4', 'hold README.md', 'sleep 1', at='-demoFiles|garden'), web('#/files/garden', 'hold README.md', 'sleep 1')),
        'files-find': (app('sleep 4', 'tap files.query', 'sleep 3', 'type a', 'sleep 1', at='-demoFiles|garden'), web('#/files/garden', 'tap Найти файл', 'sleep 1', 'type a', 'sleep 1')),
        'changed': (app('sleep 4', at='-demoFiles|garden|-demoOpenFile|*'), web('#/files/garden/changed')),
        'task-changes': (app('sleep 4', at=f'-demoTask|{GARDEN}/T-hgm-chng22|-demoChanges|*'), web(f'#/chat/{GARDEN}/task/T-hgm-chng22/changes')),
        'task-change': (app('sleep 4', at=f'-demoTask|{GARDEN}/T-hgm-chng22|-demoChanges|Sources/Garden/Garden.swift'), web(f'#/chat/{GARDEN}/task/T-hgm-chng22/changes/4')),
        'file': (app('sleep 4', at='-demoFiles|garden|-demoOpenFile|README.md'), web('#/files/garden/at/README.md')),
        'file-menu': (app('sleep 4', 'tap file.menu', 'sleep 1', at='-demoFiles|garden|-demoOpenFile|README.md'), web('#/files/garden/at/README.md', 'tap Ещё', 'sleep 1')),
        'file-code': (app('sleep 4', at='-demoFiles|garden|-demoOpenFile|hegemon.json'), web('#/files/garden/at/hegemon.json')),
        'topics': (app('tap Темы'), web('#/', 'tap Темы')),
        'search': (app('tap Поиск', 'sleep 1', 'type ga'), web('#/', 'tap Поиск', 'sleep 1', 'type ga')),
        'inbox': (app('tap list.inbox'), web('#/inbox')), 'inbox-2': (app('tap list.inbox', 'up'), web('#/inbox', 'up')),
        'question': (app('tap Какой значок поставить'), web('#/', 'tap Какой значок поставить')), 'question-2': (app('tap Какой значок поставить', 'up'), web('#/', 'tap Какой значок поставить', 'up')),
        'permission': chat(STENO), 'atlas': chat(ATLAS),
        'permission-page': (app('tap Спросить подробнее', at='-openChat|' + STENO), web(f'#/chat/{STENO}', 'tap Спросить подробнее')),
        'model': chat(SHOW, 'tap chat.title', 'sleep 1', w=['tap atelier. Claude', 'sleep 1']),
        'pick': chat(SHOW, 'tap Haiku 5.5', 'sleep 1', w=['tap Агент и модель', 'sleep 1']), 'slash': chat(SHOW, 'tap composer.field', 'sleep 1', 'type /co', w=['tap Сообщение', 'sleep 1', 'type /co']),
        'attach': chat(SHOW, 'tap Прикрепить', 'sleep 1', w=['tap Прикрепить', 'sleep 1']),
        'field': chat(SHOW, 'tap composer.field', 'sleep 1', 'type Привет', w=['tap Сообщение', 'sleep 1', 'type Привет']),
        'new': (app('tap Новый проект', 'sleep 1'), web('#/new')), 'hold': chat(SHOW, 'down', 'hold Старый код', w=['down', 'hold Старый код']),
        'tasks': (app('to today.all', 'tap today.all', 'sleep 1'), web('#/tasks')), 'tasks-2': (app('to today.all', 'tap today.all', 'sleep 1', 'up'), web('#/tasks', 'up')),
        'tasks-hold': (app('to today.all', 'tap today.all', 'sleep 1', 'hold Поливать сад без нас'), web('#/tasks', 'hold Поливать сад без нас')),
        'task-new-one': (app('to today.all', 'tap today.all', 'sleep 1', 'tap Новая задача', 'sleep 1'), web('#/tasks/new')),
        'history': (app(*HISTORY), web('#/history')), 'history-2': (app(*HISTORY, 'up'), web('#/history', 'up')),
        'stats': (app(*HISTORY, 'tap Статистика', 'sleep 1'), web('#/history/stats')), 'stats-2': (app(*HISTORY, 'tap Статистика', 'sleep 1', 'up'), web('#/history/stats', 'up')),
        'feed': (app('to today.feed', 'tap today.feed', 'sleep 1'), web('#/feed')),
        'at-once': (app('tap Задачи', 'tap Сколько сразу', 'sleep 1', at='-openChat|' + CARDS), web(f'#/chat/{CARDS}/tasks', 'tap Сколько сразу', 'sleep 1')),
        'task-asks': task(GARDEN, 'T-b3wait'), 'task-asks-2': task(GARDEN, 'T-b3wait', 'up', 'up'), 'task-new': task('aaaaaaaa-1111-4222-8333-444444444444', 'T-uuzmj6'),
        'task-talk': (app('sleep 1', 'tap Чат задачи', 'sleep 2', at=f'-demoTask|{SHOP}/T-t1axyz'), web(f'#/chat/{SHOP}/task/T-t1axyz/talk')),
        'task-menu': task(GARDEN, 'T-b3wait', 'tap Ещё', 'sleep 1'), 'task-cancel': task(GARDEN, 'T-b3wait', 'tap Ещё', 'sleep 1', 'tap Отменить задачу', 'sleep 1'), 'task-who': task(SHOP, 'T-t1axyz', 'tap Кто делает', 'sleep 1'),
        'task-undo': task(GARDEN, 'T-hgm-chng22', 'tap Ещё', 'sleep 1', 'tap Убрать изменения', 'sleep 2'),
        'task-done': task(GARDEN, 'T-hgm-chng22'), 'task-done-2': task(GARDEN, 'T-hgm-chng22', 'up', 'up'), 'task-runs': task(SHOP, 'T-t1axyz'),
        'usage-of': (app('sleep 1', 'up', 'tap garden', at='-demoUsage|YES'), web('#/usage', 'up', 'tap garden')),
        'schedules': (app('tap 1 задача', 'sleep 1', 'tap schedules.open', 'sleep 1', at='-openChat|' + GARDEN), web(f'#/chat/{GARDEN}/tasks', 'tap По расписанию', 'sleep 1')),
        'schedule': (app('tap 1 задача', 'sleep 2', at=f'-openChat|{GARDEN}|-demoSchedule|sch-aaaaa'), web(f'#/chat/{GARDEN}/tasks', 'tap По расписанию', 'sleep 1', 'tap Проверить резервную копию', 'sleep 1')),
        'schedule-edit': (app('tap 1 задача', 'sleep 2', at=f'-openChat|{GARDEN}|-demoSchedule|edit:sch-aaaaa'), web(f'#/chat/{GARDEN}/tasks', 'tap По расписанию', 'sleep 1', 'tap Проверить резервную копию', 'sleep 1', 'tap Изменить', 'sleep 1')),
        'session-rename': chat(SHOW, 'tap chat.title', 'sleep 1', 'tap session.rename', 'sleep 1', w=['tap atelier. Claude', 'sleep 1', 'tap Переименовать', 'sleep 1']),
        'session-fresh': chat(SHOW, 'tap chat.title', 'sleep 1', 'tap session.reset', 'sleep 1', w=['tap atelier. Claude', 'sleep 1', 'tap Начать заново', 'sleep 1']),
        'row-menu': (app('to garden', 'hold garden', 'sleep 1'), web('#/', 'to garden', 'hold garden', 'sleep 1')), 'about': (app('to garden', 'hold garden', 'sleep 1', 'tap О проекте', 'sleep 2'), web('#/', 'to garden', 'hold garden', 'sleep 1', 'tap О проекте', 'sleep 2')),
        'picture': chat(SHOW, 'down', 'down', 'down', 'at 300 250', w=['down', 'down', 'down', 'at 300 250']),
        'dictation': (app('sleep 2', 'tap Диктовка', at='-demoSettings|YES'), web('#/settings/dictation')), 'devices': (app('sleep 1', at='-demoScreen|devices'), web('#/settings/devices')),
    }
def sheet(name, sides):
    from PIL import Image
    ims = [Image.open(p).convert('RGB') for p in sides]; ims = [i.resize((560, round(i.height * 560 / i.width))) for i in ims]
    o = Image.new('RGB', (1130, max(i.height for i in ims)), 'white'); [o.paste(i, (k * 570, 0)) for k, i in enumerate(ims)]; o.save(f'{S}/pairs/{name}.png')

def tie():
    page = link(); open(S + '/page', 'w').write(page.split('#')[0]); pair = re.search(r'hegemon://\S+', run(S + '/bin/hegemon', 'pair', '--no-wait', env=ENV, capture_output=True, text=True).stdout)[0]
    for k, v in (('AppleLanguages', ['-array', 'ru-RU']), ('AppleLocale', ['ru_RU'])): subprocess.run(['xcrun', 'simctl', 'spawn', read('sim'), 'defaults', 'write', '-g', k, *v]) # the page goes by Safari's
    drive([f'launch {RU}|-pairLink|{pair}', 'sleep 12', 'shot tied', f'safari {page}', 'sleep 5', 'shot let-in'])

if what == 'up':
    if 'more' in rest: os.makedirs(S, exist_ok=True); open(S + '/more', 'w').close(); rest.remove('more')
    os.makedirs(S + '/bin', exist_ok=True); build(); run(HERE + '/tools/go.sh', 'build', '-o', S + '/relayd', '.', cwd=HERE + '/relay'); stage()
    log = open(S + '/relay.log', 'w'); p = subprocess.Popen([S + '/relayd'], env=os.environ | dict(PORT=str(PORT), DATA_DIR=S + '/data', MAIL_FILE=S + '/letter.txt', PUBLIC_URL=f'http://127.0.0.1:{PORT}'), stdout=log, stderr=log, start_new_session=True); open(S + '/relay.pid', 'w').write(str(p.pid)); time.sleep(1); serve()
    sim = run(HERE + '/tools/sim.sh', capture_output=True, text=True).stdout.strip(); open(S + '/sim', 'w').write(sim)
    subprocess.run(['xcrun', 'simctl', 'uninstall', sim, 'ai.semenov.hegemon'])
    runs = rest[0] if rest else HERE + '/ios/build/sim/Build/Products'
    d = subprocess.Popen([HERE + '/tools/drive.sh', 'start', S + '/drive', runs, sim], start_new_session=True); open(S + '/drive.pid', 'w').write(str(d.pid))
    tie()
elif what == 'tie': tie()
elif what == 'stage': stop('server'); stage(); serve()
elif what == 'page': run(HERE + '/tools/web.sh', stdout=subprocess.DEVNULL); build(); stop('server'); serve()
elif what == 'link': print(link())
elif what == 'do':
    drive((['app'] if rest[0] == 'app' else ['safari']) + rest[1:] + ['shot hand']); shutil.move(S + '/drive/hand.png', S + '/shots/hand.png')
elif what in ('shoot', 'again'):
    all = {k: v for k, v in pairs().items() if not rest or any(w in k for w in rest)}
    for n, (k, (a, w)) in enumerate(all.items(), 1):
        t = time.time(); drive([*([*a, f'shot {k}-app'] if what == 'shoot' else []), *w, f'shot {k}-web'])
        try: sheet(k, [f'{S}/drive/{k}-app.png', f'{S}/drive/{k}-web.png']); print(f'{n}/{len(all)} {k} {time.time() - t:.0f} s', flush=True)
        except OSError as e: print(k, e)
elif what == 'down':
    open(S + '/drive/do', 'w').write('end\n'); time.sleep(2)
    for p in ('drive', 'server', 'relay'): stop(p)
    subprocess.run(['xcrun', 'simctl', 'shutdown', read('sim')])
