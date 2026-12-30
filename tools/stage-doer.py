"""Tasks in every state, done by models with names short and long (TaskEngine/testLooks, docs/testing.md).
Usage: stage-doer.py <scratch dir> [--switch], its server stopped. --switch is for SwitchOnce: nothing runs, `claude` is
claude-mock.py, and the other agents' programs do nothing. Makes the state's folders, the project (git) and a `claude` that sleeps."""
import json, os, shutil, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); now = int(time.time() * 1000); m = 60000
iso = lambda t: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(t / 1000))
for d in ('state/chats', 'state/tasks', 'projects/doer', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
open(f'{S}/bin/claude', 'w').write('#!/bin/sh\nexec sleep 100000\n'); os.chmod(f'{S}/bin/claude', 0o755)
# The lists of models as the real server has them: nothing private is in these files.
real = os.path.expanduser('~/Library/Application Support/hegemon/')
for f in ('models', 'codex-models', 'antigravity-models', 'opencode-levels'):
    if os.path.exists(real + f + '.json'): shutil.copy(real + f + '.json', S + '/state/')
json.dump({a: dict(id=a, state='ready', openrouter=a == 'opencode') for a in ('claude', 'codex', 'opencode', 'antigravity')}, open(S + '/state/agents.json', 'w'))
json.dump(dict(projects_dir=S + '/projects'), open(S + '/config.json', 'w')) if not os.path.exists(S + '/config.json') else None
git = lambda *a: subprocess.run(['git', '-C', S + '/projects/doer', '-c', 'user.name=t', '-c', 'user.email=t@t', *a], check=True, stdout=subprocess.DEVNULL)
git('init', '-q', '-b', 'main'); git('commit', '-q', '--allow-empty', '-m', 'first')

def task(key, order, title, status='new', **k):
    t = dict(id='T-' + key, key='hgm-' + key, title=title, text='What to do, in a few words.', auto=False, created=now - 9 * m, project='doer',
             status=status, order=order, updated=now, events=[dict(at=now - 9 * m, kind='added', text='')]) | k
    json.dump(t, open(f'{S}/state/tasks/hgm-{key}.json', 'w'), ensure_ascii=False)

task('aa11aa', 0, 'Running', go=True)
task('aa22aa', 1, 'As the chat')
task('aa33aa', 2, 'Codex', model='cx:gpt-6.3-astra', effort='medium')
task('aa44aa', 3, 'Go', model='go:deepseek-v4.1-flash-fast', effort='high')
task('aa55aa', 4, 'Paid', model='or:anthropic/claude-fable-5.1', effort='medium')
task('aa66aa', 5, 'Google', model='ag:gemini-4-hydrogen-xhigh')
task('aa77aa', 6, 'Very long', model='or:nvidia/nemotron-4-super-ultra-long-context-preview', effort='medium')
task('bb11bb', 7, 'Asks', 'needs_you', skipped='The screen is ready.\n\nShould it repeat?', replies=['Yes', 'No'])
task('bb22bb', 8, 'Finished', 'done', done=now - 5 * m, result='It works.')
json.dump(dict(meta=dict(id='d0e00000-1111-4222-8333-444444444444', project='doer', title='doer', created=iso(now - 9e6), updated=iso(now), started=True, prompt_rev=99,
                         model='opus', effort='medium', auto={}),
               items=[dict(id='u1', kind='user', text='Hello', ts=iso(now - 90 * m), state='sent')]), open(S + '/state/chats/d0e00000-1111-4222-8333-444444444444.json', 'w'))
if '--switch' in sys.argv:
    os.remove(f'{S}/state/tasks/hgm-aa11aa.json')
    shutil.copy(os.path.dirname(os.path.abspath(__file__)) + '/claude-mock.py', S + '/bin/claude')
    for a in ('codex', 'opencode', 'agy'):
        open(f'{S}/bin/{a}', 'w').write('#!/bin/sh\nexit 1\n'); os.chmod(f'{S}/bin/{a}', 0o755)
    f = S + '/state/chats/d0e00000-1111-4222-8333-444444444444.json'
    c = json.load(open(f)); c['meta']['auto'] = dict(paused=True)
    c['items'] += [dict(id='x1', kind='text', text='Hello!', ts=iso(now - 90 * m), state='done'), dict(id='n1', kind='turn', ts=iso(now - 89 * m), duration_ms=2000)]
    json.dump(c, open(f, 'w'))
