"""Tasks in every state, set by the user, the project's chat and another task, their cards in a chat: for tools/stack-check.py.
Usage: stage-stack.py <scratch dir>, its server stopped; then start it with <dir>/bin first in PATH (a `claude` that sleeps). Prints the chat's id."""
import json, os, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); P = S + '/projects/shop'; now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'state/links', 'projects/shop', 'projects/site', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
json.dump(dict(projects_dir=S + '/projects', sketches_dir=S + '/sketches', mac_name='Scratch'), open(S + '/config.json', 'w'))
open(S + '/bin/claude', 'w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S + '/bin/claude', 0o755)
git = lambda *a: subprocess.run(['git', '-C', P, '-c', 'user.name=t', '-c', 'user.email=t@localhost', *a], check=True, capture_output=True, text=True).stdout.strip()
git('init', '-q', '-b', 'main'); open(P + '/a.txt', 'w').write('one\n'); git('add', '-A'); git('commit', '-qm', 'first')
open(P + '/a.txt', 'w').write('one\ntwo\n'); git('commit', '-qam', 'Two'); commit = dict(hash=git('rev-parse', '--short', 'HEAD'), subject='Two')
A, B = 'aaaaaaaa-1111-4222-8333-444444444444', 'bbbbbbbb-1111-4222-8333-444444444444'
def dump(o, p): json.dump(o, open(f'{S}/state/{p}', 'w'), ensure_ascii=False)
e = lambda age, kind, text='', **k: dict(at=now - age * m, kind=kind, text=text, **k)
long = 'Найдено при описании протокола (hgm-aa11aa), подтверждено временным тестом.\n\n**Что не так.** Номера событий после запуска начинаются с нуля:\n\n- первое;\n- второе с `кодом`.\n\n```sh\nmake test\n```\n\n' + 'Ещё один абзац о том, что нужно сделать. ' * 12
cards = []
def task(key, order, title, status, ev=(), by=None, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text=long, auto=True, created=now - 90 * m, project='shop', status=status, order=order, updated=now, events=[e(90, 'added', by or '')] + list(ev)) | k
    if by: t['by'] = by
    dump(t, f'tasks/hgm-{key}.json'); cards.append({x: t[x] for x in ('id', 'key', 'title', 'text', 'created', 'by') if x in t})
runs = [dict(started=now - 60 * m, ended=now - 40 * m, how='done', repos=[dict(path='.', copy=1, branch='main', commits=[commit])])]
def room(n, key):
    id = f'dddddddd-1111-4222-8333-44444444444{n}'
    dump(dict(meta=dict(id=id, project='shop', title=key, created=iso(now - 60 * m), updated=iso(now), started=True, prompt_rev=99, of=A, task='T-' + key), items=[
        dict(id='u', kind='user', text=long, state='sent', ts=iso(now - 60 * m)), dict(id='t', kind='text', text='Готово.', state='done', ts=iso(now - 50 * m)), dict(id='n', kind='turn', ts=iso(now - 49 * m), duration_ms=2000)]), f'chats/{id}.json')
    return dict(room=id, session=dict(id=id), sent=True, tries=1)
talk = [e(70, 'started', 'claude'), e(60, 'step', 'Прочитал код и нашёл место'), e(50, 'step', 'Исправил, тесты проходят')]
task('aa11aa', 0, 'Идёт сейчас, от другой задачи', 'new', by='claude', go=True)
task('aa22aa', 1, 'Не начата, от другой задачи', 'new', by='claude')
task('aa33aa', 2, 'Не начата, от чата проекта', 'new', by='chat', readonly=True)
task('aa44aa', 3, 'Не начата, от человека', 'new', follows=True)
task('aa55aa', 4, 'Не начата, начнёт человек', 'new', auto=False, alone=True)
task('bb11bb', 5, 'Задан вопрос', 'needs_you', talk + [e(40, 'asked', 'Экран готов.\n\nКакой звук поставить?')], by='claude', skipped='Экран готов, лежит в ветке.\n\nКакой звук поставить?', replies=['Тихий', 'Никакого'], **room(1, 'bb11bb'))
task('bb22bb', 6, 'Не получилось', 'needs_you', talk + [e(40, 'failed', 'The tests fail')], failed=True, skipped='The tests fail', **room(2, 'bb22bb'))
task('cc11cc', 0, 'Готова, с коммитом', 'done', talk + [e(40, 'done', 'Готово и проверено.')], by='claude', done=now - 40 * m, result='Готово.\n\n- **Причина.** Счёт с нуля.\n- **Проверено.** Тестом.', runs=runs, **room(3, 'cc11cc'))
task('cc22cc', 0, 'Отменена', 'cancelled', [e(30, 'cancelled', 'Больше не нужна')], done=now - 30 * m, cancelled=True)
# Set by a task of another project, which waits for it; and one that waits itself.
side = lambda chat, name, key, title: dict(chat=chat, project=name, name=name, task='T-' + key, key='hgm-' + key, title=title)
link = lambda id, a, b: dump(dict(id=id, kind='need', created=now - 30 * m, to=dict(chat=b[0], project=b[1], name=b[1]), text=b[3], tasks=[dict(id='T-' + b[2], key='hgm-' + b[2], title=b[3])], **{'from': side(*a)}), f'links/{id}.json')
task('dd11dd', 7, 'Ждёт другой проект', 'new', [e(50, 'started', 'claude'), e(30, 'needs', 'hgm-ee11ee Поправить адрес', who='site')], sent=True, tries=1, parked=True)
task('dd22dd', 8, 'Поставлена из другого проекта', 'new', [], by='claude', **{'for': ['link-2']})
dump(dict(id='T-ee11ee', key='hgm-ee11ee', title='Поправить адрес', text=long, auto=True, created=now - 30 * m, project='site', status='new', order=0, updated=now, events=[e(30, 'added', 'claude', who='shop')], by='claude', **{'for': ['link-1']}), 'tasks/hgm-ee11ee.json')
dump(dict(id='T-ee22ee', key='hgm-ee22ee', title='Главная страница', text=long, auto=True, created=now - 30 * m, project='site', status='new', order=1, updated=now, events=[e(30, 'added')], sent=True, tries=1, parked=True), 'tasks/hgm-ee22ee.json')
link('link-1', (A, 'shop', 'dd11dd', 'Ждёт другой проект'), (B, 'site', 'ee11ee', 'Поправить адрес')); link('link-2', (B, 'site', 'ee22ee', 'Главная страница'), (A, 'shop', 'dd22dd', 'Поставлена из другого проекта'))
def chat(id, project, items, **auto):
    dump(dict(meta=dict(id=id, project=project, title=project, created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99, auto=auto), items=items), f'chats/{id}.json')
say = lambda i, kind, text, **k: dict(id=i, kind=kind, text=text, ts=iso(now - 90 * m), state='sent' if kind == 'user' else 'done', **k)
chat(A, 'shop', [say('u1', 'user', 'Что с задачами?'), say('x1', 'text', long + '\n\n| Что | Сколько |\n|---|---|\n| одно | 1 |\n')] + [dict(id='task-' + c['id'], kind='task', ts=iso(now - 80 * m), todo=c) for c in cards] + [say('x2', 'text', 'Вот они.'), dict(id='n1', kind='turn', ts=iso(now - 79 * m), duration_ms=9000)], at_once=2, paused=True)
chat(B, 'site', [say('u2', 'user', 'Привет'), say('x3', 'text', 'Привет!')], paused=True)
print(A)
