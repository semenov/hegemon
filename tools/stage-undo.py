"""A project with finished tasks whose changes can be undone, or not (docs/task-store.md, Undoing what a task changed): python3 tools/stage-undo.py <dir> [en] [busy].
<dir>/projects/garden is a real repository, <dir>/remote.git what it was pushed to. hgm-undo22 comes apart cleanly (another's later work in one of its files, something
not committed, hgm-undo33 goes on from it), hgm-undo44 doesn't, hgm-undo55 left its work on a branch in repos/, hgm-undo66 changed nothing, hgm-undo77 waited for its turn and
then didn't go. With busy hgm-undo88 is merging, so an undo waits.
The server: PATH=<dir>/bin:$PATH LUNOKOD_AGENTS=staged LUNOKOD_STATE=<dir>/state LUNOKOD_CONFIG=<dir>/config.json lunokod serve. LunokodUITests/UndoTask, testUndo once a staging."""
import json, os, shutil, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); en = 'en' in sys.argv[2:]; busy = 'busy' in sys.argv[2:]
P = S + '/projects'; g = P + '/garden'; now = int(time.time() * 1000); m = 60000
tr = lambda r, e: e if en else r
for d in ('/state/chats', '/state/tasks', '/bin'): os.makedirs(S + d, exist_ok=True)
open(S + '/bin/claude', 'w').write('#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n'); os.chmod(S + '/bin/claude', 0o755)
def git(d, *a): return subprocess.run(['git', '-C', d, *a], check=True, capture_output=True, text=True).stdout.strip()
def put(path, text, d=g):
    os.makedirs(os.path.dirname(d + '/' + path), exist_ok=True); open(d + '/' + path, 'w').write(text)
def commit(subject, d=g):
    git(d, 'add', '-A'); git(d, 'commit', '-qm', subject)
    return dict(hash=git(d, 'rev-parse', '--short', 'HEAD'), subject=subject)
def swap(path, a, b):
    s = open(g + '/' + path).read(); assert a in s, a
    put(path, s.replace(a, b, 1))
def repo(d):
    os.makedirs(d); git(d, 'init', '-q', '-b', 'main'); git(d, 'config', 'user.name', 'T'); git(d, 'config', 'user.email', 't@localhost')
json.dump({'projects_dir': P, 'sketches_dir': S + '/sketches', 'mac_name': 'Scratch'}, open(S + '/config.json', 'w'))
shutil.rmtree(g, ignore_errors=True); shutil.rmtree(S + '/remote.git', ignore_errors=True); repo(g)
put('.gitignore', 'repos/\n'); put('watering.py', ''.join(f'def bed{i}():\n    return "bed {i}"\n\n' for i in range(30))); put('prices.txt', 'seeds 3\n\n\n\nsoil 5\n'); put('notes.md', '# Garden\n')
commit('Begin')
swap('watering.py', '"bed 2"', '"bed 2, in the evening"'); put('timer.py', 'import time\n\n\ndef wait(minutes):\n    time.sleep(minutes * 60)\n'); a1 = commit('Beds are watered in the evening')
swap('watering.py', '"bed 5"', '"bed 5, in the evening"'); a2 = commit('The fifth bed too')
subprocess.run(['git', 'init', '-q', '--bare', S + '/remote.git'], check=True); git(g, 'remote', 'add', 'origin', S + '/remote.git'); git(g, 'push', '-q', 'origin', 'main')
put('rain.py', 'def rain():\n    return False\n'); b1 = commit('No watering in the rain')
swap('prices.txt', 'soil 5', 'soil 6'); c1 = commit('Soil is dearer')
swap('prices.txt', 'seeds 3', 'seeds 4'); c2 = commit('Seeds are dearer')
swap('prices.txt', 'seeds 4', 'seeds 5')
swap('prices.txt', 'soil 6', 'soil 7'); swap('watering.py', '"bed 25"', '"bed 25, by hand"'); commit('Others went on')
put('notes.md', '# Garden\n\nNot committed yet.\n')
r = g + '/repos/site'; repo(r); put('index.html', '<h1>Garden</h1>\n', r); commit('begin', r)
git(r, 'switch', '-qc', 'hgm-undo55'); put('index.html', '<h1>Welcome</h1>\n', r); s1 = commit('Welcome', r); git(r, 'switch', '-q', 'main')
chat = 'aaaaaaa8-1111-4222-8333-444444444444'
def task(key, title, repos, i, report, **k):
    at = now - (i + 1) * 60 * m
    t = dict(dict(id='T-hgm-' + key, key='hgm-' + key, title=title, text=title + '.', created=at - 30 * m, done=at, result=report, project='garden', status='done', order=i, updated=at, auto=True, by='chat',
        runs=[dict(started=at - 20 * m, ended=at, how='done', repos=repos)],
        events=[dict(at=at - 30 * m, kind='added', text='chat'), dict(at=at - 20 * m, kind='started', text='claude'), dict(at=at, kind='done', text=report)]), **k)
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)
own = lambda *cs: [dict(path='.', copy=1, branch='main', commits=list(cs))]
task('undo22', tr('Полив по вечерам', 'Watering in the evening'), own(a2, a1), 3, tr('Грядки поливаются по вечерам.', 'The beds are watered in the evening.'))
task('undo33', tr('Не поливать в дождь', 'No watering in the rain'), own(b1), 2, tr('В дождь полива нет.', 'No watering while it rains.'), continues=dict(id='T-hgm-undo22', key='hgm-undo22', name=''))
task('undo44', tr('Новая цена земли', 'The new price of soil'), own(c1), 1, tr('Цена исправлена.', 'The price is right.'))
task('undo55', tr('Приветствие на сайте', 'A welcome on the site'), [dict(path='repos/site', copy=1, branch='main', unfinished=[dict(name='hgm-undo55', commits=[s1])])], 4, tr('Лежит на ветке.', 'On its branch.'))
task('undo66', tr('Хватает ли воды', 'Is there enough water'), own(), 5, tr('Хватает.', 'There is.'))
task('undo77', tr('Цена, вторая попытка', 'The price, once more'), own(c2), 6, tr('Готово.', 'Done.'), undoing=dict(at=now, why='changed'))
if busy:
    task('undo88', tr('Каталог растений', 'The plants'), [], 0, '', status='running', done=0, result='', running=True, sent=True, tries=1, runs=[dict(started=now - 9 * m, repos=[dict(path='.', copy=1, branch='main')])])
iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
auto = dict(on=True, now='T-hgm-undo88', jobs=[dict(task='T-hgm-undo88', copy=1, base='main', merge='now', merge_at=1)]) if busy else dict(paused=True)
json.dump(dict(meta=dict(id=chat, project='garden', title='garden', created=iso, updated=iso, started=True, prompt_rev=99, auto=auto), items=[
    dict(id='u1', kind='user', text=tr('Что сделано?', 'What is done?'), ts=iso, state='sent'), dict(id='x1', kind='text', text='hgm-undo22, hgm-undo33, hgm-undo44, hgm-undo55, hgm-undo66, hgm-undo77.', ts=iso, state='done'), dict(id='n1', kind='turn', ts=iso, duration_ms=1000)]),
    open(f'{S}/state/chats/{chat}.json', 'w'), ensure_ascii=False)
print(chat)
