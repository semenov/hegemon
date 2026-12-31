#!/usr/bin/env python3
"""The made-up computer the film is shot on (docs/film.md): stage.py make <dir>, then stage.py serve <dir> <port>, which stays until it's ended; stage.py link <dir>: its link and digits.
A bakery with tasks in every state, a hiking app that asks for a permission, a home budget; finished work of two weeks; limits of two agents.
A relay of its own on <port>, the real server on a state of its own, and tools/claude-mock.py as `claude`, which plays agent.toml.
Nothing here is the user's: names, texts and folders are made up, no model is called."""
import json, os, re, shutil, signal, subprocess, sys, time, tomllib

here = os.path.dirname(os.path.abspath(__file__)); root = os.path.dirname(os.path.dirname(here))
cmd, S = sys.argv[1], os.path.abspath(sys.argv[2])
P = S + '/Dev'
film = tomllib.load(open(here + '/film.toml', 'rb'))
now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))


def put(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as f: f.write(text if isinstance(text, str) else json.dumps(text, ensure_ascii=False))


def git(d, *a):
    return subprocess.run(['git', '-C', d, '-c', 'user.name=Film', '-c', 'user.email=film@localhost', *a], check=True, capture_output=True, text=True).stdout.strip()


def garden():
    """The garden as it's first made and with the evening: one file, garden.html, has both."""
    whole = open(here + '/garden/garden.html').read()
    day = re.sub(r'[ \t]*// night>\n.*?// <night\n', '', whole, flags=re.S)
    put(S + '/garden/day.html', day); put(S + '/garden/night.html', re.sub(r'[ \t]*// (night>|<night)\n', '', whole))


def rules():
    text = open(here + '/agent.toml').read().replace('${garden}', S + '/garden').replace('${app}', film['name'])
    plays = tomllib.loads(text)['play']
    put(S + '/agent.json', plays)


def project(name, about, files, chat, items, **meta):
    d = f'{P}/{name}'; os.makedirs(d); git(d, 'init', '-q', '-b', 'main')
    for k, v in {'README.md': about + '\n', **files}.items(): put(f'{d}/{k}', v)
    git(d, 'add', '-A'); git(d, 'commit', '-qm', 'Start')
    put(f'{S}/state/chats/{chat}.json', dict(meta=dict(id=chat, project=name, title=name, created=iso(now - 20 * 1440 * m), updated=iso(now - 3 * m), started=True, prompt_rev=99, read_at=now, model='opus',
                                                       context_tokens=61000, context_window=200000, **meta), items=items))


def said(i, kind, text, ago, **k):
    return dict(id=i, kind=kind, text=text, ts=iso(now - int(ago * m)), state=k.pop('state', 'sent' if kind == 'user' else 'done'), **k)


def turn(i, ago, s): return dict(id=i, kind='turn', ts=iso(now - int(ago * m)), duration_ms=s * 1000)


def task(key, proj, title, text, status='new', ago=60, order=0, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text=text, auto=True, created=now - ago * m, project=proj, status=status, order=order, updated=now - 3 * m, by='chat',
             events=[dict(at=now - ago * m, kind='added', text='chat')]) | k
    put(f'{S}/state/tasks/hgm-{key}.json', t)
    return t


ID = lambda n: f'{n}{n}{n}{n}{n}{n}{n}{n}-1111-4222-8333-444444444444'
ORDER = """import { pay } from './bank.js'

export async function submit(form) {
  const order = read(form)
  const answer = await pay(order)
  if (answer.declined) location.reload()
  location.href = `/thanks/${answer.id}`
}
"""
PICKUP = """import { hours } from './settings.js'

// The first time that can be chosen: in an hour, while it's open.
export function slot(time) {
  const [open, close] = hours(new Date())
  if (time < open || time > close) throw new Error('closed then')
  return time
}
"""


def make():
    if os.path.exists(S): shutil.rmtree(S)
    for d in ('state/chats', 'state/tasks', 'state/usage', 'bin', 'data', 'Dev', 'home'): os.makedirs(f'{S}/{d}')
    put(S + '/config.json', dict(projects_dir=P, mac_name=film['computer']))
    put(S + '/bin/claude', f'#!/bin/sh\nCLAUDE_MOCK_MODEL=claude-opus-5-6 CLAUDE_MOCK_RULES={S}/agent.json exec python3 {root}/tools/claude-mock.py "$@"\n'); os.chmod(S + '/bin/claude', 0o755)
    garden(); rules()
    bakery(); trail(); budget(); usage()


def bakery():
    # The card's text and the history of what's finished.
    done1 = """**После отказа банка в форме остаются имя, телефон и пожелание.** Номер карты намеренно не сохраняется.

- Причина: после любого ответа банка страница загружалась заново.
- Проверено: проходят 14 тестов, два из них новые.

Правка в файле [src/order.js](src/order.js)."""
    done2 = 'Главная открывается за **1,4 с** вместо 6. Фотографии занимают 780 КБ вместо 9,2 МБ, каждый экран получает свой размер.'
    card = lambda i, ago, t: dict(id=i, kind='task', ts=iso(now - ago * m), state='done', todo=t)
    project('bakery', 'Сайт пекарни: витрина, заказы, самовывоз.', {'src/order.js': ORDER, 'src/pickup.js': PICKUP, 'src/settings.js': 'export const hours = () => [8, 20]\n'}, ID(1), [])
    d = P + '/bakery'
    put(d + '/src/order.js', ORDER.replace("  if (answer.declined) location.reload()\n", "  if (answer.declined) {\n    // The page isn't loaded anew: what was typed stays.\n    show(form, answer.reason)\n    return\n  }\n"))
    put(d + '/test/order.test.js', "import test from 'node:test'\nimport assert from 'node:assert'\nimport { submit } from '../src/order.js'\n\ntest('a declined card leaves the form alone', async () => {\n  const form = sample({ card: 'declined' })\n  await submit(form)\n  assert.equal(form.name.value, 'Anna')\n})\n")
    git(d, 'add', '-A'); base = git(d, 'rev-parse', 'HEAD'); git(d, 'commit', '-qm', 'Keep the order form after a declined payment')
    commit = dict(hash=git(d, 'rev-parse', '--short', 'HEAD'), subject='Keep the order form after a declined payment')
    form = task('f0rmfx', 'bakery', 'Форма заказа теряет введённое', 'Если карту отклонили, покупатель заполняет всю форму заново. Введённое должно оставаться.', 'done', 190, done=now - 165 * m, result=done1, sent=True,
                runs=[dict(started=now - 187 * m, ended=now - 165 * m, how='done', repos=[dict(path='.', branch='main', commits=[commit])])],
                events=[dict(at=now - 190 * m, kind='added', text='chat'), dict(at=now - 187 * m, kind='started', text='claude'), dict(at=now - 184 * m, kind='step', text='Причина найдена: страница загружается заново после ответа банка'),
                        dict(at=now - 172 * m, kind='step', text='Исправлено, добавлены два теста'), dict(at=now - 165 * m, kind='done', text=done1)])
    photos = task('ph0t0s', 'bakery', 'Лёгкие фотографии на витрине', 'Главная открывается на телефоне 6 секунд. Сделай фотографии легче без заметной потери качества.', 'done', 180, done=now - 95 * m, result=done2, sent=True,
                  runs=[dict(started=now - 126 * m, ended=now - 95 * m, how='done')], events=[dict(at=now - 180 * m, kind='added', text='chat'), dict(at=now - 95 * m, kind='done', text=done2)])
    q = 'Отправлять письмо о рождественском хлебе в пятницу утром или в субботу?'; replies = ['В пятницу утром', 'В субботу']
    need = dict(kind='decide', happened='Письмо о рождественском хлебе готово, его получат 412 покупателей. По пятницам письма открывают 38%, по субботам 29%.', need='Выбрать день отправки.',
                then='Письмо само уйдёт в этот день в 9:00.', advice='Пятница: в этот день письма открывают чаще.')
    text = '**Что произошло.** ' + need['happened'] + '\n\n**Что нужно от вас.** ' + need['need'] + '\n\n**Что будет дальше.** ' + need['then'] + '\n\n**Мой совет.** ' + need['advice'] + '\n\n' + q
    letter = task('n3wslt', 'bakery', 'Письмо о рождественском хлебе', 'Подготовь рассылку о рождественском хлебе для тех, кто согласился получать письма.', 'needs_you', 130, 1, skipped=text, need=need, replies=replies, sent=True,
                  events=[dict(at=now - 130 * m, kind='added', text='chat'), dict(at=now - 60 * m, kind='started', text='claude'), dict(at=now - 50 * m, kind='step', text='Письмо свёрстано, проверено на трёх экранах'), dict(at=now - 38 * m, kind='asked', text=text)])
    pickup = task('p1ckup', 'bakery', 'Время самовывоза в заказе', 'Покупатель выбирает, когда заберёт заказ. Только в часы работы, не раньше чем через час.', 'new', 80, 2)
    allergens = task('a11erg', 'bakery', 'Аллергены на странице каждого товара', 'Показать значками орехи, молоко, яйца и глютен, в списке добавить фильтр.', 'new', 75, 3)
    hours = task('h0urs1', 'bakery', 'Часы работы в праздники', 'Чтобы владелец сам задавал другие часы на отдельные дни, без программиста.', 'new', 74, 4)
    items = [
        said('b1', 'user', 'Если карту отклонили, форма заказа всё забывает. Почему так и можно ли исправить? И главная медленно открывается с телефона.', 192),
        said('b2', 'text', """Форма всё забывает, потому что после отказа страница загружается заново. Достаточно показать сообщение и не трогать поля.

Главная медленная по другой причине, из-за фотографий:

| Страница | Фотографии | На телефоне |
|---|---|---|
| Главная | 9,2 МБ | 6 с |
| Товар | 1,1 МБ | 1,5 с |

Я завёл две задачи.""", 190),
        card('b3', 190, form), card('b4', 180, photos), turn('b5', 179, 74),
        said('b6', 'user', 'Отлично! Теперь пусть покупатели выбирают, когда заберут заказ, и видят аллергены. И ещё часы работы в праздники.', 82),
        card('b7', 80, pickup), card('b8', 75, allergens), card('b9', 74, hours),
        said('b10', 'text', 'Время самовывоза делается первым, остальные две ждут очереди.', 73), turn('b11', 73, 12)]
    f = f'{S}/state/chats/{ID(1)}.json'; c = json.load(open(f)); c['items'] = items; c['meta']['pinned'] = True; put(f, c)
    for n, (days, title) in enumerate([(1, 'Карта с дорогой к пекарне'), (2, 'Заказы приходят пекарю на телефон'), (2, 'Цены с НДС'), (4, 'Поиск по каталогу'), (5, 'Корзина хранится неделю'), (8, 'Ошибки в английских текстах'), (9, 'Скидка постоянным покупателям'), (13, 'Ежедневная копия заказов')]):
        older('bakery', f'bak{n:03}', days, title)


def older(proj, key, days, title):
    at = days * 1440 + 90
    task(key, proj, title, title + '.', 'done', at + 40, done=now - at * m, result='Сделано и проверено, тесты проходят.', sent=True, runs=[dict(started=now - (at + 30) * m, ended=now - at * m, how='done')])


def trail():
    project('trail-app', 'Походные маршруты в телефоне, с картами без интернета.', {'Sources/Route.swift': 'struct Route: Codable {\n    var name: String\n    var points: [Point]\n}\n'}, ID(2), [
        said('h1', 'user', 'Карты на моём телефоне работают. Отправь на GitHub.', 40),
        said('h2', 'text', 'Все 31 тест проходят. В открытый репозиторий уйдут три коммита, поэтому сначала спрошу.', 38),
        said('h3', 'ask', 'Отправляет код в открытый репозиторий', 26, state='held', tool='Bash', request_id='held-1', input=dict(command='git push origin main', description='Отправить три коммита на GitHub')),
        turn('h4', 26, 40)], holds=True)
    for n, (days, title) in enumerate([(0, 'Карты без интернета'), (3, 'График высоты подъёма'), (6, 'Батарея: вдвое меньше в фоне'), (7, 'Мили или километры'), (11, 'Падение на пустом маршруте')]): older('trail-app', f'tra{n:03}', days, title)


def budget():
    project('home-budget', 'Считает банковские выписки по категориям.', {'report.py': 'import csv, sys\n'}, ID(3), [
        said('m1', 'user', 'Посчитай ноябрь по категориям.', 1520),
        said('m2', 'text', 'За ноябрь вышло **851,30 €**, на 6% меньше, чем в октябре.\n\n| Категория | € | К октябрю |\n|---|---|---|\n| Продукты | 412,80 | −3% |\n| Дом | 268,10 | −12% |\n| Кафе | 96,40 | +8% |\n| Транспорт | 74,00 | 0% |', 1500),
        turn('m3', 1500, 41)])
    for n, (days, title) in enumerate([(10, 'Читать выписки второго банка'), (12, 'Подписки отдельным списком')]): older('home-budget', f'bud{n:03}', days, title)


def usage():
    s = now // 1000 - 60
    def limit(pool, minutes, used, passed, plan): return dict(pool=pool, plan=plan, minutes=minutes, used=used, at=s, resets=int(s + minutes * 60 * (1 - passed)))
    limits = [limit('Claude', 300, .34, .56, 'max'), limit('Claude', 10080, .41, .58, 'max'), limit('Codex', 300, .12, .3, 'plus'), limit('Codex', 10080, .2, .35, 'plus')]
    rows = [dict(at=(s - 3 * 86400) * 1000)]
    for i, (pool, model, proj, purpose, n) in enumerate([('Claude', 'claude-opus-5-6', 'bakery', 'task', 18_400_000), ('Claude', 'claude-opus-5-6', 'bakery', 'chat', 3_250_000), ('Claude', 'claude-sonnet-5-6', 'home-budget', 'chat', 785_220), ('Codex', 'gpt-6.2-sol', 'trail-app', 'task', 9_850_200)]):
        rows.append(dict(at=(s - 1000 + i) * 1000, charges=[dict(pool=pool, model=model, project=proj, task='', purpose=purpose, chat='chat-' + proj, values=dict(input=n - n // 50, output=n // 50, total=n, read=n * 9 // 10, write=0, reason=0))]))
    rows.append(dict(at=s * 1000, limits=limits))
    put(S + '/state/usage/000000001.json', rows)
    put(S + '/state/limits.json', dict(unifiedWindows={k: dict(utilization=w['used'], resetsAt=w['resets']) for k, w in zip(['five_hour', 'seven_day'], limits)}))
    put(S + '/state/codex-limits.json', dict(windows=[dict(used=w['used'], minutes=w['minutes'], resets=w['resets']) for w in limits[2:]], plan='plus', at=s))
    put(S + '/state/agents.json', {k: dict(id=k, state=v, plan=p) for k, v, p in (('claude', 'ready', 'max'), ('codex', 'ready', 'plus'), ('opencode', 'absent', ''), ('antigravity', 'absent', ''))})


def serve(port):
    go = root + '/tools/go.sh'
    subprocess.run([go, 'build', '-o', S + '/bin/hegemon', '.'], cwd=root + '/backend', check=True)
    subprocess.run([go, 'build', '-o', S + '/relayd', '.'], cwd=root + '/relay', check=True)
    c = json.load(open(S + '/config.json')); c['relay'] = f'ws://127.0.0.1:{port}'; put(S + '/config.json', c)
    env = {k: v for k, v in os.environ.items() if not k.startswith(('HEGEMON_', 'TOWER_', 'CLAUDE'))}
    relay = subprocess.Popen([S + '/relayd'], env={**env, 'PORT': port, 'DATA_DIR': S + '/data', 'MAIL_FILE': S + '/letter.txt', 'PUBLIC_URL': f'http://127.0.0.1:{port}'}, stdout=open(S + '/relay.log', 'w'), stderr=subprocess.STDOUT)
    server = subprocess.Popen([S + '/bin/hegemon', 'serve'], cwd=S, env={**env, 'PATH': S + '/bin:' + env['PATH'], 'TOWER_STATE': S + '/state', 'TOWER_CONFIG': S + '/config.json', 'TOWER_AGENTS': 'staged', 'TOWER_MODELS': 'app',
                               'GIT_AUTHOR_NAME': 'Film', 'GIT_AUTHOR_EMAIL': 'film@localhost', 'GIT_COMMITTER_NAME': 'Film', 'GIT_COMMITTER_EMAIL': 'film@localhost'}, stdout=open(S + '/serve.log', 'w'), stderr=subprocess.STDOUT)
    signal.signal(signal.SIGTERM, lambda *_: sys.exit())
    try:
        print('on', flush=True); server.wait()
    finally:
        for p in (server, relay): p.terminate()
        for p in (server, relay): p.wait(20)


def link():
    # HEGEMON_SOCKET is the real server's in an agent's session: only the scratch one is asked here.
    env = {k: v for k, v in os.environ.items() if not k.startswith(('HEGEMON_', 'TOWER_'))} | {'TOWER_STATE': S + '/state', 'TOWER_CONFIG': S + '/config.json'}
    print(subprocess.run([S + '/bin/hegemon', 'pair', '--no-wait'], env=env, check=True, capture_output=True, text=True).stdout)


dict(make=make, serve=lambda: serve(sys.argv[3]), link=link)[cmd]()
