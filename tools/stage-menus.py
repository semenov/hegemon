"""A task in each state, for the look of its menu (TaskMenus/testLook, docs/testing.md).
Usage: stage-menus.py <scratch dir>, its server stopped. Makes the state's folders, the project (git) and a `claude` that sleeps."""
import json, os, shutil, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'projects'): shutil.rmtree(f'{S}/{d}', ignore_errors=True)
for d in ('state/chats', 'state/tasks', 'projects/shop', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)
git = lambda *a: subprocess.run(['git', '-C', f'{S}/projects/shop', '-c', 'user.name=t', '-c', 'user.email=t@t', *a], check=True, stdout=subprocess.DEVNULL)
git('init', '-q', '-b', 'main'); git('commit', '-q', '--allow-empty', '-m', 'first')

def task(key, order, title, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text='Коротко о том, что нужно сделать и как проверить.', auto=False, created=now - 90 * m,
             project='shop', status='new', order=order, updated=now, events=[dict(at=now - 90 * m, kind='added', text='')]) | k
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)

task('aa11aa', 0, 'Поиск по каталогу', auto=True, go=True)  # begins as the server starts
task('aa22aa', 1, 'Напоминания на часах', status='needs_you', skipped='Экран готов.\n\nКакой звук поставить?')
task('aa33aa', 2, 'Исправить отступы')
task('aa44aa', 3, 'Подсказки в поиске')
task('aa55aa', 0, 'Своё хранилище для задач', status='done', done=now - 40 * m, result='Готово и проверено.')
id = 'aaaaaaaa-1111-4222-8333-444444444444'
json.dump(dict(meta=dict(id=id, project='shop', title='shop', created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99, auto=dict(at_once=2, paused=True)),
               items=[dict(id='u1', kind='user', text='Привет', ts=iso(now - 90 * m), state='sent')]), open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)
