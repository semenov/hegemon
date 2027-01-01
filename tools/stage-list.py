"""The list with chats on every agent, short and long names, pinned, with tasks (ListModels, docs/testing.md).
Usage: stage-list.py <scratch dir> [<model new chats start on>], its server stopped. Makes the state's folders, the projects and a `claude` that sleeps."""
import json, os, shutil, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'projects', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)
# The lists of models as the real server has them: nothing private is in these files.
real = os.path.expanduser('~/Library/Application Support/lunokod/')
for f in ('models', 'codex-models', 'antigravity-models', 'opencode-levels'):
    if os.path.exists(real + f + '.json'): shutil.copy(real + f + '.json', S + '/state/')
json.dump({a: dict(id=a, state='ready') for a in ('claude', 'codex', 'opencode', 'antigravity')}, open(S + '/state/agents.json', 'w'))
# Without a subscription there are no models of Go's, nor their names.
json.dump(dict(windows=[dict(used=0.2, minutes=300, resets=now // 1000 + 9000)], models=[], at=now // 1000), open(S + '/state/go-plan.json', 'w'))
json.dump(dict(projects_dir=S + '/projects'), open(S + '/config.json', 'w')) if not os.path.exists(S + '/config.json') else None
json.dump(dict(model=sys.argv[2] if len(sys.argv) > 2 else 'haiku'), open(S + '/state/settings.json', 'w'))

def chat(n, project, model, model_id='', tasks=0, pinned=False):
    engine = 'codex' if model.startswith('cx:') else 'antigravity' if model.startswith('ag:') else 'opencode' if model[:3] in ('or:', 'go:') else ''
    if project: os.makedirs(f'{S}/projects/{project}', exist_ok=True)
    id = f'c0e000{n:02}-1111-4222-8333-444444444444'
    json.dump(dict(meta=dict(id=id, project=project, title=project, created=iso(now - 9e6), updated=iso(now - n * 7 * m), started=True, prompt_rev=99,
                             model=model, model_id=model_id, engine=engine, pinned=pinned, auto={}),
                   items=[dict(id='u1', kind='user', text='Look at the page and say what could be better there', ts=iso(now - n * 7 * m), state='sent')]),
              open(f'{S}/state/chats/{id}.json', 'w'))
    if pinned: folders[project] = dict(pinned=True)
    for i in range(tasks):
        t = dict(id=f'T-l{n:02}{i:03}', key=f'hgm-l{n:02}{i:03}', title='Something to do', text='In a few words.', auto=False, created=now - 9 * m,
                 project=project, status='new', order=i, updated=now, events=[dict(at=now - 9 * m, kind='added', text='')])
        json.dump(t, open(f'{S}/state/tasks/{t["key"]}.json', 'w'))

folders = {}
long = 'a-project-with-quite-a-long-name-for-a-row'
chat(1, 'meds', 'ag:gemini-4-neon-high')
chat(2, 'hangar', 'cx:gpt-6.3-astra', tasks=12)
chat(3, 'garden-planner', 'ag:gemini-4-neon-high', tasks=12, pinned=True)
chat(4, long, 'ag:gemini-4-neon-high', tasks=12, pinned=True)
chat(5, long + '-2', 'cx:gpt-6.3-astra')
chat(6, 'home-inventory-app', 'cx:gpt-6.3-astra', tasks=3)
chat(7, 'on-claude', 'opus', 'claude-opus-5-6', tasks=2)
chat(8, 'old-router', 'or:~deepseek/deepseek-flash-latest') # from before Dec 31: goes on with DeepSeek V4.1 Flash of Go
chat(9, 'gone-model', 'cx:gpt-0-gone')
chat(10, 'weather-station', 'go:deepseek-v4.1-flash-fast', tasks=1)
chat(11, '', 'ag:gemini-4-neon-high')
json.dump(folders, open(f'{S}/state/folders.json', 'w'))
