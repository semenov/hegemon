#!/usr/bin/env python3
"""The made-up computer the film is shot on (docs/film.md): stage.py make <dir> [new | busy | done], then stage.py serve <dir> <port>, which stays until it's ended; stage.py link <dir>: its link and digits.
A boxing coach with tasks in every state, a show of drones that asks for a permission, a hunter for cheap tickets; finished work of two weeks; limits of two agents.
The city game is made in front of the camera (new), is already there with its three tasks at work (busy), or with all of them done (done).
A relay of its own on <port>, the real server on a state of its own, and tools/claude-mock.py as `claude`, which plays agent.toml.
Nothing here is the user's: names, texts and folders are made up, no model is called."""
import json, os, re, shutil, signal, subprocess, sys, time, tomllib

here = os.path.dirname(os.path.abspath(__file__)); root = os.path.dirname(os.path.dirname(here))
cmd, S = sys.argv[1], os.path.abspath(sys.argv[2])
world = sys.argv[3] if cmd == 'make' and len(sys.argv) > 3 else 'new'
P = S + '/Dev'
GAME = os.path.expanduser('~/.lunokod/film/app') # tools/film/city/build.sh
film = tomllib.load(open(here + '/film.toml', 'rb'))
now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))


def put(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as f: f.write(text if isinstance(text, str) else json.dumps(text, ensure_ascii=False))


def git(d, *a):
    return subprocess.run(['git', '-C', d, '-c', 'user.name=Film', '-c', 'user.email=film@localhost', *a], check=True, capture_output=True, text=True).stdout.strip()


def rules():
    text = open(here + '/agent.toml').read().replace('${city}', here + '/city').replace('${icons}', GAME + '/icons').replace('${game}', GAME + '/City.app').replace('${phone}', os.environ.get('FILM_PHONE', 'none')).replace('${app}', film['name'])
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


WISH = 'Хочу приложение для айфона: захватываешь свой город на бегу. Неон, высотки, соперники. И крутой значок. Делай всё сразу!'
ID = lambda n: f'{n}{n}{n}{n}{n}{n}{n}{n}-1111-4222-8333-444444444444'
PUNCH = """import { pose } from './camera.js'

export function count(frames) {
  let hits = 0
  for (const f of frames) {
    const { wrist, elbow } = pose(f)
    if (wrist.speed > 4 && elbow.angle > 150) hits++
  }
  return hits
}
"""


def make():
    if os.path.exists(S): shutil.rmtree(S)
    for d in ('state/chats', 'state/tasks', 'state/usage', 'bin', 'data', 'Dev', 'home'): os.makedirs(f'{S}/{d}')
    put(S + '/config.json', dict(projects_dir=P, mac_name=film['computer']))
    put(S + '/bin/claude', f'#!/bin/sh\nCLAUDE_MOCK_MODEL=claude-opus-5-6 CLAUDE_MOCK_RULES={S}/agent.json exec python3 {root}/tools/claude-mock.py "$@"\n'); os.chmod(S + '/bin/claude', 0o755)
    rules(); boxing(); drones(); tickets(); usage()
    if world != 'new': city()


card = lambda i, ago, t: dict(id=i, kind='task', ts=iso(now - ago * m), state='done', todo=t)


def fill(n, items, **meta):
    f = f'{S}/state/chats/{ID(n)}.json'; c = json.load(open(f)); c['items'] = items; c['meta'] |= meta; put(f, c)


def boxing():
    done1 = """**Быстрая тройка теперь считается как три удара.** Раньше камера видела один длинный.

- Причина: между ударами рука не успевала вернуться, и счёт не сбрасывался.
- Проверено на 40 записях, проходят 22 теста.

Правка в файле [src/punch.js](src/punch.js)."""
    done2 = 'Удары видны и в полутёмном зале: ошибок **3 из 100** вместо 17.'
    project('knockout', 'Тренер по боксу в телефоне: видит удары через камеру.', {'src/punch.js': PUNCH}, ID(1), [])
    fast = task('c0mb03', 'knockout', 'Быстрая серия считается одним ударом', 'Джеб, джеб, кросс подряд считаются как один удар. Должно быть три.', 'done', 190, done=now - 165 * m, result=done1, sent=True, runs=[dict(started=now - 187 * m, ended=now - 165 * m, how='done')])
    dark = task('d4rkgm', 'knockout', 'Счёт ударов в тёмном зале', 'Вечером в зале камера теряет руки.', 'done', 180, done=now - 95 * m, result=done2, sent=True, runs=[dict(started=now - 126 * m, ended=now - 95 * m, how='done')])
    voice = task('v01cex', 'knockout', 'Голос тренера во время раунда', 'Тренер подсказывает голосом: выше руки, дыши, двигайся. Не чаще раза в пять секунд.', 'new', 80, 2)
    clock = task('r0undz', 'knockout', 'Таймер раундов на часах', 'Раунд три минуты, отдых одна, вибрация в начале и в конце.', 'new', 74, 4)
    fill(1, [
        said('b1', 'user', 'Бью быструю тройку, а он считает один удар. И вечером в зале вообще теряет руки.', 192),
        said('b2', 'text', """Две разные причины:

| Что | Почему | Ошибок |
|---|---|---|
| Быстрая серия | счёт не сбрасывается | 31 из 100 |
| Тёмный зал | мало света для камеры | 17 из 100 |

Завёл две задачи.""", 190),
        card('b3', 190, fast), card('b4', 180, dark), turn('b5', 179, 74),
        said('b6', 'user', 'Огонь! Теперь пусть подсказывает голосом, как живой тренер. И таймер раундов на часы.', 82),
        card('b7', 80, voice), card('b9', 74, clock),
        said('b10', 'text', 'Голос тренера уже делается, таймер следующий.', 73), turn('b11', 73, 12)])
    for n, (days, title) in enumerate([(1, 'Разбор защиты по видео'), (2, 'Сила удара по скорости руки'), (2, 'История тренировок'), (4, 'Апперкот и хук различаются'), (5, 'Работает без интернета'), (8, 'Музыка тише, когда говорит тренер'), (9, 'Левша или правша'), (13, 'Скелет поверх видео')]):
        older('knockout', f'box{n:03}', days, title)


def older(proj, key, days, title):
    at = days * 1440 + 90
    task(key, proj, title, title + '.', 'done', at + 40, done=now - at * m, result='Сделано и проверено, тесты проходят.', sent=True, runs=[dict(started=now - (at + 30) * m, ended=now - at * m, how='done')])


def drones():
    project('drone-show', 'Шоу дронов: рисуешь фигуру, сто дронов собирают её в небе.', {'swarm.py': 'import math\n'}, ID(2), [
        said('h1', 'user', 'Дракон в небе получился! Отправь на GitHub.', 40),
        said('h2', 'text', 'Все 31 тест проходят, дроны не сталкиваются. В открытый репозиторий уйдут три коммита, поэтому сначала спрошу.', 38),
        said('h3', 'ask', 'Отправляет код в открытый репозиторий', 26, state='held', tool='Bash', request_id='held-1', input=dict(command='git push origin main', description='Отправить три коммита на GitHub')),
        turn('h4', 26, 40)], holds=True)
    for n, (days, title) in enumerate([(0, 'Дракон из ста дронов'), (3, 'Дроны не сталкиваются'), (6, 'Фигура по рисунку пальцем'), (7, 'Огни в такт музыке'), (11, 'Посадка при слабой батарее')]): older('drone-show', f'dro{n:03}', days, title)


def tickets():
    project('ticket-hunter', 'Ловит дешёвые билеты и пишет, когда пора брать.', {'hunt.py': 'import json, sys\n'}, ID(3), [
        said('m1', 'user', 'Куда можно сорваться на выходные недорого?', 1520),
        said('m2', 'text', 'Лучшее на эти выходные, **Стамбул за 7 900 ₽**.\n\n| Куда | ₽ | К обычной цене |\n|---|---|---|\n| Стамбул | 7 900 | −46% |\n| Тбилиси | 9 400 | −31% |\n| Алтай | 11 200 | −28% |', 1500),
        turn('m3', 1500, 41)])
    for n, (days, title) in enumerate([(10, 'Сообщать, когда цена упала'), (12, 'Билеты с одной пересадкой')]): older('ticket-hunter', f'tic{n:03}', days, title)


def city():
    """The game as it is a while after it was asked for: with its three tasks at work, or all done."""
    page = lambda *names: {n: open(f'{here}/city/{n}').read() for n in names}
    project('city-rush', 'Захвати город: бежишь по улицам, и кварталы становятся твоими.', page('index.html') if world == 'done' else {}, ID(4), [])
    what = [('m4pcty', 'Карта и захват кварталов', 'Замкнул круг по улицам, и всё внутри твоё.', '**По городу можно бежать.** Замкнутый круг захватывает всё, что внутри.\n\n[Открыть первую версию](index.html)', 'Улицы и бегун на месте', 'Круг замыкается, квартал меняет цвет'),
            ('n30nxx', 'Неоновые высотки и соперники', 'Город объёмный: башни, окна, луна. Захваченный квартал светится цветом хозяина. Двое соперников отбирают чужое.', '**Город встал в полный рост, а в нём бегут Кира и Макс.** Захваченный квартал вырастает и загорается цветом хозяина.\n\n- Башни, окна, луна и звёзды.\n- Соперники не стесняются отбирать ваше.\n- На экране телефона движется плавно.\n\n[Открыть игру](index.html)', 'Башни стоят, в окнах горит свет', 'Кира и Макс вышли на старт'),
            ('1c0nzz', 'Значок приложения', 'Три варианта, заметных на домашнем экране.', '**Значок выбран: захваченный квартал.** Встанет на домашний экран вместе с приложением.', 'Три варианта нарисованы', 'Выбран захваченный квартал'),
            ('1ph0ne', 'Поставить на iPhone и часы', 'Собрать приложение и поставить на мой iPhone и Apple Watch.', '**«Захвати город» стоит на вашем iPhone и на часах.** Значок на домашнем экране.', 'Приложение собрано', 'Поставлено на iPhone и часы')]
    d, all = P + '/city-rush', []
    for n, (key, title, text, result, *steps) in enumerate(what):
        if world == 'busy': all.append(task(key, 'city-rush', title, text + ' Без спешки.', 'new', 4, n + 1)); continue
        commits = []
        if n == 1:
            subject = 'The city stands up in neon, Kira and Max run for it too'
            for k, v in page('rivals.js', 'skyline.js').items(): put(f'{d}/{k}', v)
            git(d, 'add', '-A'); git(d, 'commit', '-qm', subject); commits = [dict(hash=git(d, 'rev-parse', '--short', 'HEAD'), subject=subject)]
        done = now - (40 - n * 12) * m
        all.append(task(key, 'city-rush', title, text, 'done', 62, done=done, result=result, sent=True, runs=[dict(started=now - 60 * m, ended=done, how='done', repos=[dict(path='.', branch='main', commits=commits)])],
                        events=[dict(at=now - 62 * m, kind='added', text='chat'), dict(at=now - 60 * m, kind='started', text='claude'), dict(at=now - 56 * m, kind='step', text=steps[0]), dict(at=done - 3 * m, kind='step', text=steps[1]), dict(at=done, kind='done', text=result)]))
    fill(4, [said('c1', 'user', WISH, 63), *[card(f'c{n + 2}', 62, t) for n, t in enumerate(all)], said('c6', 'text', 'Завёл четыре задачи. Три идут сразу, каждая у своего агента, последняя поставит игру на телефон.', 61), turn('c7', 61, 9)],
         auto=dict(on=True, at_once=3, jobs=[]), pinned=True, updated=iso(now - m // 2))


def usage():
    s = now // 1000 - 60
    def limit(pool, minutes, used, passed, plan): return dict(pool=pool, plan=plan, minutes=minutes, used=used, at=s, resets=int(s + minutes * 60 * (1 - passed)))
    limits = [limit('Claude', 300, .34, .56, 'max'), limit('Claude', 10080, .41, .58, 'max'), limit('Codex', 300, .12, .3, 'plus'), limit('Codex', 10080, .2, .35, 'plus')]
    rows = [dict(at=(s - 3 * 86400) * 1000)]
    for i, (pool, model, proj, purpose, n) in enumerate([('Claude', 'claude-opus-5-6', 'city-rush', 'task', 18_400_000), ('Claude', 'claude-opus-5-6', 'knockout', 'task', 11_250_000), ('Claude', 'claude-sonnet-5-6', 'ticket-hunter', 'chat', 785_220), ('Codex', 'gpt-6.2-sol', 'drone-show', 'task', 6_850_200)]):
        rows.append(dict(at=(s - 1000 + i) * 1000, charges=[dict(pool=pool, model=model, project=proj, task='', purpose=purpose, chat='chat-' + proj, values=dict(input=n - n // 50, output=n // 50, total=n, read=n * 9 // 10, write=0, reason=0))]))
    rows.append(dict(at=s * 1000, limits=limits))
    put(S + '/state/usage/000000001.json', rows)
    put(S + '/state/limits.json', dict(unifiedWindows={k: dict(utilization=w['used'], resetsAt=w['resets']) for k, w in zip(['five_hour', 'seven_day'], limits)}))
    put(S + '/state/codex-limits.json', dict(windows=[dict(used=w['used'], minutes=w['minutes'], resets=w['resets']) for w in limits[2:]], plan='plus', at=s))
    put(S + '/state/agents.json', {k: dict(id=k, state=v, plan=p) for k, v, p in (('claude', 'ready', 'max'), ('codex', 'ready', 'plus'), ('opencode', 'absent', ''), ('antigravity', 'absent', ''))})


def serve(port):
    go = root + '/tools/go.sh'
    subprocess.run([go, 'build', '-o', S + '/bin/lunokod', '.'], cwd=root + '/backend', check=True)
    subprocess.run([go, 'build', '-o', S + '/relayd', '.'], cwd=root + '/relay', check=True)
    c = json.load(open(S + '/config.json')); c['relay'] = f'ws://127.0.0.1:{port}'; put(S + '/config.json', c)
    env = {k: v for k, v in os.environ.items() if not k.startswith(('LUNOKOD_', 'HEGEMON_', 'TOWER_', 'CLAUDE'))}
    relay = subprocess.Popen([S + '/relayd'], env={**env, 'PORT': port, 'DATA_DIR': S + '/data', 'MAIL_FILE': S + '/letter.txt', 'PUBLIC_URL': f'http://127.0.0.1:{port}'}, stdout=open(S + '/relay.log', 'w'), stderr=subprocess.STDOUT)
    server = subprocess.Popen([S + '/bin/lunokod', 'serve'], cwd=S, env={**env, 'PATH': S + '/bin:' + env['PATH'], 'LUNOKOD_STATE': S + '/state', 'LUNOKOD_CONFIG': S + '/config.json', 'LUNOKOD_AGENTS': 'staged', 'LUNOKOD_MODELS': 'app',
                               'GIT_AUTHOR_NAME': 'Film', 'GIT_AUTHOR_EMAIL': 'film@localhost', 'GIT_COMMITTER_NAME': 'Film', 'GIT_COMMITTER_EMAIL': 'film@localhost'}, stdout=open(S + '/serve.log', 'w'), stderr=subprocess.STDOUT)
    signal.signal(signal.SIGTERM, lambda *_: sys.exit())
    try:
        print('on', flush=True); server.wait()
    finally:
        for p in (server, relay): p.terminate()
        for p in (server, relay): p.wait(20)


def link():
    # LUNOKOD_SOCKET is the real server's in an agent's session: only the scratch one is asked here.
    env = {k: v for k, v in os.environ.items() if not k.startswith(('LUNOKOD_', 'HEGEMON_', 'TOWER_'))} | {'LUNOKOD_STATE': S + '/state', 'LUNOKOD_CONFIG': S + '/config.json'}
    print(subprocess.run([S + '/bin/lunokod', 'pair', '--no-wait'], env=env, check=True, capture_output=True, text=True).stdout)


dict(make=make, serve=lambda: serve(sys.argv[3]), link=link)[cmd]()
