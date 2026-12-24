"""Projects whose tasks go fewer at once than they may, one for each reason (TwoTasks/testFew, docs/testing.md).
Usage: stage-few.py <scratch dir>, its server stopped. Makes the state's folders, the projects (git) and a `claude` that sleeps."""
import json, os, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'projects', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)

def task(key, proj, order, title, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text='Коротко о том, что нужно сделать и как проверить.', auto=True, created=now - 9 * m,
             project=proj, status='new', order=order, updated=now, events=[dict(at=now - 9 * m, kind='added', text='')]) | k
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)

def project(id, name, auto):
    d = f'{S}/projects/{name}'; os.makedirs(d, exist_ok=True)
    git = lambda *a: subprocess.run(['git', '-C', d, '-c', 'user.name=t', '-c', 'user.email=t@t', *a], check=True, stdout=subprocess.DEVNULL)
    git('init', '-q', '-b', 'main'); git('commit', '-q', '--allow-empty', '-m', 'first')
    id += '000000-1111-4222-8333-444444444444'
    json.dump(dict(meta=dict(id=id, project=name, title=name, created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99, auto=auto),
                   items=[dict(id='u1', kind='user', text='Привет', ts=iso(now - 90 * m), state='sent')]), open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)

project('f0', 'folder', dict(at_once=1))  # the test sets 2 while the first is being done
task('aa11aa', 'folder', 0, 'Смена агента: чат вместе с задачами', go=True)
task('aa22aa', 'folder', 1, 'Сделать верх главного экрана красивее', answer='Да', pictures=3)
task('aa33aa', 'folder', 2, 'Картинки не видны на странице задачи', go=True, files=[dict(name='notes.txt', size=900)])
task('aa44aa', 'folder', 3, 'Проверить поиск по старым чатам')
project('a0', 'alone', dict(at_once=2))
task('bb11bb', 'alone', 0, 'Переписать хранилище', alone=True)
task('bb22bb', 'alone', 1, 'Поправить отступы')
project('e0', 'next', dict(at_once=2))
task('cc11cc', 'next', 0, 'Поправить отступы')
task('cc22cc', 'next', 1, 'Переписать хранилище', alone=True)
project('d0', 'limit', dict(at_once=2, until=now + 90 * m))  # nothing to start, so the server leaves the wait as it is
task('dd11dd', 'limit', 0, 'Поправить отступы', auto=False)
