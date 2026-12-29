"""How deep the main thread's stack goes on each screen, against an iPhone's 1008 KB (docs/testing.md, The stack).
Usage: python3 -u tools/stack-check.py <sim> <scratch dir staged by stage-stack.py, the server running, the app paired> [names of screens]. Fails over LIMIT. TOWER_SHOTS=<dir>: a picture of each."""
import os, re, subprocess, sys, time
LIMIT = 700  # KB: a phone's system frames and the user's own long texts come on top
sim, A = sys.argv[1], 'aaaaaaaa-1111-4222-8333-444444444444'; B = 'bbbbbbbb' + A[8:]
app = 'ai.semenov.hegemon'
run = lambda *a: subprocess.run(['xcrun', 'simctl', *a], capture_output=True, text=True)
t = lambda key, chat=A: ['-demoTask', f'{chat}/T-{key}']
screens = {'list': [], 'chat': ['-openChat', A], 'settings': ['-demoSettings', 'YES'], 'agents': ['-demoUsage', 'YES'], 'files': ['-demoFiles', 'shop'], 'stats': ['-demoScreen', 'stats'],
    'running, by a task': t('aa11aa'), 'new, by a task': t('aa22aa'), 'new, by the chat': t('aa33aa'), 'new, by the user': t('aa44aa'), 'new, not by itself': t('aa55aa'),
    'asks': t('bb11bb'), 'failed': t('bb22bb'), 'done': t('cc11cc'), 'changes': t('cc11cc') + ['-demoChanges', '*'], 'cancelled': t('cc22cc'), 'waits': t('dd11dd'), 'from another project': t('dd22dd')}
shots = os.environ.get('TOWER_SHOTS'); only = sys.argv[3:]; bad = 0; box = run('get_app_container', sim, app, 'data').stdout.strip(); log = box + '/Documents/probe.log'
todo = {n: a for n, a in screens.items() if not only or n in only}
for i, (name, args) in enumerate(todo.items(), 1):
    was = os.path.getsize(log) if os.path.exists(log) else 0
    out = run('launch', '--terminate-running-process', sim, app, '-quietPush', 'YES', '-deepStack', 'YES', *args).stdout
    time.sleep(6.5 if '-demoFiles' in args else 4)
    if shots: run('io', sim, 'screenshot', f'{shots}/{i:02} {name}.png')
    if os.path.getsize(log) < was: was = 0
    with open(log, 'rb') as f: f.seek(was); new = f.read().decode(errors='replace')
    kb = max([int(x) for x in re.findall(r'stack: (\d+) KB', new)] or [0])
    pid = out.split()[-1] if out.split() else '0'
    alive = subprocess.run(['ps', '-p', pid], capture_output=True).returncode == 0
    ok = alive and 0 < kb <= LIMIT; bad += not ok
    print(f'{i}/{len(todo)}  {kb:5} KB  {name}' + ('' if alive else '  CRASHED') + ('' if ok else '  <- too much'), flush=True)
sys.exit(bad > 0)
