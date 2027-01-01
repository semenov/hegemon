"""New tasks that wait for the even pace (TaskPaced, docs/testing.md): Claude's week is at 62% with 45% of it over.
Usage: stage-pace.py <scratch dir>, in an empty folder, no server on it. The server goes with $S/bin first in PATH and LUNOKOD_AGENTS=staged."""
import json, os, subprocess, sys, time
here = os.path.dirname(os.path.abspath(__file__)); S = os.path.abspath(sys.argv[1])
subprocess.run([sys.executable, here + '/stage-doer.py', S], check=True)
now, m = int(time.time()), 60
five, week = now + 100 * m, now + int(7 * 86400 * .55)
json.dump(dict(status='allowed', resetsAt=five, unifiedWindows=dict(five_hour=dict(utilization=0.2, resetsAt=five), seven_day=dict(utilization=0.62, resetsAt=week))), open(S + '/state/limits.json', 'w'))
os.makedirs(S + '/state/usage', exist_ok=True)
window = lambda minutes, used, resets: dict(pool='Claude', plan='max', minutes=minutes, used=used, at=now, resets=resets)
json.dump([dict(at=now * 1000, limits=[window(300, .2, five), window(10080, .62, week)])], open(S + '/state/usage/000000001.json', 'w'))
json.dump(dict(push_done=True, pace=dict(claude=dict(even=True))), open(S + '/state/settings.json', 'w'))
for f in os.listdir(S + '/state/tasks'): os.remove(f'{S}/state/tasks/{f}')
for i, (key, title) in enumerate((('aa11aa', 'A search in the list'), ('aa22aa', 'Larger buttons'))):
    json.dump(dict(id='T-' + key, key='hgm-' + key, title=title, text='What to do, in a few words.', auto=True, created=(now - 90 * m) * 1000, project='doer', status='new', order=i, updated=now * 1000,
                   events=[dict(at=(now - 90 * m) * 1000, kind='added', text='')]), open(f'{S}/state/tasks/hgm-{key}.json', 'w'))
