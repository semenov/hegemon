"""What tasks made outside the project (MadeThings, docs/testing.md): one done, with things removed, kept and not removable; one that made only what's gone.
Usage: stage-made.py <scratch dir>, its server stopped."""
import json, os, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'projects/garden'): os.makedirs(f'{S}/{d}', exist_ok=True)
id = 'a1000000-1111-4222-8333-444444444444'
json.dump(dict(meta=dict(id=id, project='garden', title='garden', created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99),
               items=[dict(id='u1', kind='user', text='Привет', ts=iso(now - 90 * m), state='sent')]), open(f'{S}/state/chats/{id}.json', 'w'), ensure_ascii=False)
def task(key, title, result, made):
    json.dump(dict(id='T-' + key, key='hgm-' + key, title=title, text='Проверить сайт на чистой системе.', auto=True, created=now - 90 * m, project='garden', status='done', order=0, updated=now,
                   done=now - 20 * m, result=result, made=made, events=[dict(at=now - 90 * m, kind='added', text=''), dict(at=now - 80 * m, kind='started', text=''), dict(at=now - 20 * m, kind='done', text=result)]),
              open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)
box = 'c1f0' * 16
task('aa11aa', 'Проверить сайт на чистой системе', 'Сайт открывается и на чистой Ubuntu, и на iPhone 17.', [
    dict(kind='container', id=box, name='garden-web', state='removed', at=now), dict(kind='image', id='garden:test', state='gone', at=now),
    dict(kind='simulator', id='EC6346C4-53F9-4513-8C08-724FF4AFEF4A', name='garden iPhone 17', state='kept', why='на нём снимаются экраны для магазина, он нужен каждой проверке', at=now),
    dict(kind='volume', id='garden_db', trouble='volume is in use - [4f1c]', at=now, host='unix:///nowhere', born=1),
    dict(kind='vm', id='garden-old', tool='multipass', state='unsure', at=now), dict(kind='container', id='d2e1' * 16, name='garden-api', stopped=now, at=now, host='unix:///nowhere', born=1),
    dict(kind='elsewhere', id='Сервер garden-try в DigitalOcean', name='Сервер garden-try в DigitalOcean', at=now)])
task('aa22aa', 'Обновить базу', 'Готово.', [dict(kind='container', id=box, name='garden-db', state='gone', at=now), dict(kind='vm', id='garden-lab', state='removed', at=now)])
