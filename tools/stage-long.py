"""Tasks that wait for a long command of theirs (LongRuns, docs/testing.md): one with a copy of its own, the next at work meanwhile, and one in a
project without git, where the others wait too. The commands really run.
Usage: stage-long.py <scratch dir with bin/hegemon> [room], its server stopped; room: for stage-line.py's, where the next task isn't begun."""
import json, os, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'state/links', 'state/runs', 'projects', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)

def task(key, proj, order, title, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text='Коротко о том, что нужно сделать и как проверить.', auto=True, created=now - 90 * m,
             project=proj, status='new', order=order, updated=now, events=[dict(at=now - 90 * m, kind='added', text='')]) | k
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)

def project(id, name, auto, repo=True):
    d = f'{S}/projects/{name}'; os.makedirs(d, exist_ok=True)
    git = lambda *a: subprocess.run(['git', '-C', d, '-c', 'user.name=t', '-c', 'user.email=t@t', *a], check=True, stdout=subprocess.DEVNULL)
    if repo and not os.path.isdir(d + '/.git'): git('init', '-q', '-b', 'main'); git('commit', '-q', '--allow-empty', '-m', 'first')
    id += '000000-1111-4222-8333-444444444444'
    json.dump(dict(meta=dict(id=id, project=name, title=name, created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99, auto=auto),
                   items=[dict(id='u1', kind='user', text='Привет', ts=iso(now - 90 * m), state='sent')]), open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)
    return id

def run(link, chat, proj, key, title, then, what, steps, copy, minutes):
    folder = f'{S}/state/runs/{link}'; os.makedirs(folder, mode=0o700, exist_ok=True)
    script = f'i={steps}; while [ $i -lt 200 ]; do i=$((i+1)); echo "$i/200 {what}"; sleep 20; done'
    p = subprocess.Popen([f'{S}/bin/hegemon', 'runner', folder], stdin=subprocess.PIPE, stdout=subprocess.PIPE, start_new_session=True)
    p.stdin.write(json.dumps(['/bin/sh', '-c', script]).encode()); p.stdin.close()
    print(link, p.stdout.readline().decode().strip())
    json.dump(dict(id=link, kind='run', created=now - minutes * m, **{'from': dict(chat=chat, project=proj, name=proj, task='T-' + key, key='hgm-' + key, title=title)}, to={}, text=title,
                   run=dict(no=1, title=title, then=then, cmd='make test-all', dir=f'{S}/projects/{proj}', folder=folder, copy=copy)), open(f'{S}/state/links/{link}.json', 'w'), ensure_ascii=False)

if sys.argv[2:] == ['room']: # overloaded, so a new task waits, ten minutes at most; 7 GB can still be used
    G = 1 << 30
    json.dump(dict(Memory=36 * G, Free=9 * G, Disk=900 * G, DiskFree=300 * G, Load=70, Cores=14), open(f'{S}/machine.json', 'w'))

began = [dict(at=now - 90 * m, kind='added', text=''), dict(at=now - 80 * m, kind='started', text=''), dict(at=now - 70 * m, kind='step', text='Набор вопросов готов, 200 штук')]
c = project('a1', 'speech', dict(at_once=1))
task('aa11aa', 'speech', 0, 'Сравнить три модели речи', parked=True, sent=True, holds=1, runs=[dict(started=now - 80 * m, ended=now - 65 * m, how='waiting', repos=[dict(path='.', copy=1, branch='main')])],
     events=began + [dict(at=now - 66 * m, kind='runs', text='Прогон моделей на 200 вопросах')])
task('aa22aa', 'speech', 1, 'Поправить отступы в отчёте', go=sys.argv[2:] != ['room'])
# The sections: begun and stopped, begun and in line, and two not begun, to be put in another order.
task('aa33aa', 'speech', 2, 'Записать пример для новой модели', sent=True, auto=False)
task('aa44aa', 'speech', 3, 'Описать, как запускать проверку', sent=sys.argv[2:] != ['room'])
task('aa55aa', 'speech', 4, 'Добавить график точности')
task('aa66aa', 'speech', 5, 'Проверить модель на шумных записях')
run('lnaaaaaaaa', c, 'speech', 'aa11aa', 'Прогон моделей на 200 вопросах', 'Сравнить точность трёх моделей и записать таблицу в `results.md`', 'верных 81%', 36, 1, 66)
c = project('b1', 'garden', dict(at_once=1, jobs=[dict(task='T-bb11bb', sent=True, waits='folder')]), repo=False)
task('bb11bb', 'garden', 0, 'Проверить все фотографии', running=True, sent=True, runs=[dict(started=now - 40 * m)], events=began + [dict(at=now - 30 * m, kind='runs', text='Проверка снимков')])
task('bb22bb', 'garden', 1, 'Подписать новые фотографии')
run('lnbbbbbbbb', c, 'garden', 'bb11bb', 'Проверка снимков', 'Починить те, что не открываются', 'IMG_2041.jpg', 120, 0, 30)
