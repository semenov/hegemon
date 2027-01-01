"""A project around a repository with a finished task whose branch can be sent for review (docs/workshop.md, A request for the branch): python3 tools/stage-review.py <dir> [en].
Nothing leaves the computer: the repository's address says github.com, and git goes to <dir>/far.git; gh is <dir>/bin/gh, which opens request 12 and gives what's in <dir>/said.json.
The server: PATH=<dir>/bin:$PATH LUNOKOD_AGENTS=staged LUNOKOD_STATE=<dir>/state LUNOKOD_CONFIG=<dir>/config.json lunokod serve. LunokodUITests/ReviewTask, once a staging."""
import json, os, shutil, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); en = 'en' in sys.argv[2:]
P = S + '/projects'; g = P + '/shop'; far = S + '/far.git'; now = int(time.time() * 1000); m = 60000
tr = lambda r, e: e if en else r
for d in ('/state/chats', '/state/tasks', '/bin'): os.makedirs(S + d, exist_ok=True)
def program(name, text): open(S + '/bin/' + name, 'w').write(text); os.chmod(S + '/bin/' + name, 0o755)
program('claude', '#!/bin/sh\n[ "$1" = --version ] && echo "2.1.0 (Claude Code)" && exit\nexec sleep 100000\n')
pull = '{"number":12,"html_url":"https://github.com/example/backend/pull/12","state":"open"}'
program('gh', f'''#!/bin/sh
echo "$@" >> '{S}/asked'
case "$*" in
*"--method POST"*) echo '{pull}' ;;
*issues/12/comments*) cat '{S}/said.json' ;;
*pulls/12) echo '{pull}' ;;
*) echo '[]' ;;
esac
''')
said = tr('Название корзины лучше вынести в настройки.', 'The name of the basket belongs in the settings.')
json.dump([dict(body=said, created_at=time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()), user=dict(login='ann', type='User'))], open(S + '/said.json', 'w'), ensure_ascii=False)
def git(d, *a): return subprocess.run(['git', '-C', d, *a], check=True, capture_output=True, text=True).stdout.strip()
def repo(d):
    os.makedirs(d); git(d, 'init', '-q', '-b', 'main')
def named(d): git(d, 'config', 'user.name', 'T'); git(d, 'config', 'user.email', 't@localhost')
def commit(d, path, text, subject):
    open(d + '/' + path, 'w').write(text); git(d, 'add', '-A'); git(d, 'commit', '-qm', subject)
    return dict(hash=git(d, 'rev-parse', '--short', 'HEAD'), subject=subject)
json.dump({'projects_dir': P, 'sketches_dir': S + '/sketches', 'mac_name': 'Scratch'}, open(S + '/config.json', 'w'))
shutil.rmtree(g, ignore_errors=True); shutil.rmtree(far, ignore_errors=True); repo(g); named(g)
r = g + '/repos/backend'; repo(r); named(r)
commit(r, 'basket.py', 'def total(items):\n    return sum(items)\n', 'Basket')
address = 'git@github.com:example/backend.git'
subprocess.run(['git', 'clone', '-q', '--bare', r, far], check=True)
git(r, 'config', 'remote.origin.url', address); git(r, 'config', 'remote.origin.fetch', '+refs/heads/*:refs/remotes/origin/*'); git(r, 'config', f'url.{far}.insteadOf', address)
git(r, 'switch', '-qc', 'hgm-send22')
c1 = commit(r, 'basket.py', 'def total(items):\n    return round(sum(items), 2)\n', 'Round the total to cents')
c2 = commit(r, 'test_basket.py', 'from basket import total\n\n\ndef test_total():\n    assert total([0.1, 0.2]) == 0.3\n', 'Test the total')
git(r, 'switch', '-q', 'main')
json.dump({'repos': {'backend': {'url': address}}}, open(g + '/lunokod.json', 'w')); open(g + '/.gitignore', 'w').write('/repos/\n'); git(g, 'add', '-A'); git(g, 'commit', '-qm', 'Begin')
chat = 'aaaaaaa9-1111-4222-8333-444444444444'
report = tr('Сумма корзины округляется до копеек. Лежит в backend, на ветке hgm-send22.', 'The basket\'s total is rounded to cents. In backend, on the branch hgm-send22.')
json.dump(dict(id='T-hgm-send22', key='hgm-send22', title=tr('Округлить сумму корзины', 'Round the basket\'s total'), text=tr('Сумма бывает 0.30000000000000004.', 'The total is 0.30000000000000004 at times.'),
    created=now - 50 * m, done=now - 5 * m, result=report, project='shop', status='done', order=0, updated=now, auto=True, by='chat',
    runs=[dict(started=now - 40 * m, ended=now - 5 * m, how='done', repos=[dict(path='repos/backend', copy=1, branch='main', unfinished=[dict(name='hgm-send22', commits=[c2, c1])])])],
    drafts=[dict(repo='backend', title='Round the basket total to cents', text='Sums of floats came out as 0.30000000000000004.\n\n- total() rounds to two digits\n- a test for it', branch='fix/basket-total')],
    events=[dict(at=now - 50 * m, kind='added', text='chat'), dict(at=now - 40 * m, kind='started', text='claude'), dict(at=now - 5 * m, kind='done', text=report)]),
    open(f'{S}/state/tasks/hgm-send22.json', 'w'), ensure_ascii=False)
iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
json.dump(dict(meta=dict(id=chat, project='shop', title='shop', created=iso, updated=iso, started=True, prompt_rev=99, auto=dict(paused=True)), items=[
    dict(id='u1', kind='user', text=tr('Что сделано?', 'What is done?'), ts=iso, state='sent'), dict(id='x1', kind='text', text='hgm-send22.', ts=iso, state='done'), dict(id='n1', kind='turn', ts=iso, duration_ms=1000)]),
    open(f'{S}/state/chats/{chat}.json', 'w'), ensure_ascii=False)
print(chat)
