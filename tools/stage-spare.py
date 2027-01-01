"""Tasks paused with little left of Claude's limit (TaskSpare, docs/testing.md).
Usage: stage-spare.py <scratch dir> [--used-up: nothing at all is left], in an empty folder, no server on it. The server goes with $S/bin first in PATH and LUNOKOD_AGENTS=staged."""
import json, os, subprocess, sys, time
here = os.path.dirname(os.path.abspath(__file__)); S = os.path.abspath(sys.argv[1])
subprocess.run([sys.executable, here + '/stage-doer.py', S], check=True)
now, m, C = int(time.time() * 1000), 60000, 'd0e00000-1111-4222-8333-444444444444'
reset = now // 1000 + 100 * 60
json.dump(dict(status='allowed', resetsAt=reset, unifiedWindows=dict(five_hour=dict(utilization=1.0 if "--used-up" in sys.argv else 0.96, resetsAt=reset), seven_day=dict(utilization=0.4, resetsAt=reset + 300000))),
          open(S + '/state/limits.json', 'w'))
for f in os.listdir(S + '/state/tasks'): os.remove(f'{S}/state/tasks/{f}')
os.makedirs(S + '/state/rooms', exist_ok=True)
room = 'd0e00000-2222-4222-8333-444444444444'
def task(key, order, title, **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text='What to do, in a few words.', auto=True, created=now - 90 * m, project='doer', status='new', order=order, updated=now,
             events=[dict(at=now - 90 * m, kind='added', text='')]) | k
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)
task('aa11aa', 0, 'Paused in the middle', running=True, sent=True, tries=1, room=room, runs=[dict(started=now - 40 * m)])
task('aa22aa', 1, 'Waits its turn')
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
chat = json.load(open(f'{S}/state/chats/{C}.json'))
until = (reset + 60) * 1000
chat['meta']['auto'] = dict(on=True, at_once=1, jobs=[dict(task='T-aa11aa', sent=True, spare=True, until=until)])
json.dump(chat, open(f'{S}/state/chats/{C}.json', 'w'))
json.dump(dict(meta=dict(id=room, project='doer', title='Paused in the middle', created=iso(now - 40 * m), updated=iso(now), started=True, prompt_rev=99, model='opus', of=C, task='T-aa11aa'),
               items=[dict(id='u1', kind='user', text='What to do, in a few words.', ts=iso(now - 40 * m), state='sent'), dict(id='a1', kind='text', text='The first half is there.', ts=iso(now - 9 * m), state='done'),
                      dict(id='n1', kind='notice', text="Paused: little is left of the agent's limit, and it's kept for your chats. The task goes on by itself once the limit is back", ts=iso(now - 8 * m)),
                      dict(id='t1', kind='turn', ts=iso(now - 8 * m), duration_ms=1900000)]), open(f'{S}/state/rooms/{room}.json', 'w'))
