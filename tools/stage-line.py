"""The line for a shared thing (ThingLine, docs/testing.md): stage-long.py's projects, whose tasks and chats hold and want one stand. Real `lunokod use`,
with locks of its own. Usage: stage-line.py <the dir stage-long.py was run on>, the server running with LUNOKOD_LOCKS=<dir>/locks; with a word
`room` after it, room on the computer instead (load.go): the server also with LUNOKOD_MACHINE=<dir>/machine.json, which `stage-long.py <dir> room` writes; ends when <dir>/stop is there."""
import glob, json, os, subprocess, sys, time
S = os.path.abspath(sys.argv[1]); H = S + '/bin/lunokod'
ID = lambda a: a + '000000-1111-4222-8333-444444444444'
env = lambda chat: dict(os.environ, LUNOKOD_LOCKS=S + '/locks', LUNOKOD_CHAT=chat, LUNOKOD_SOCKET=S + '/state/local.sock')
iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
os.makedirs(S + '/state/rooms', exist_ok=True)
for room, task in (('c1', 'T-aa11aa'), ('c2', 'T-aa22aa')): # the tasks' sessions
    json.dump(dict(meta=dict(id=ID(room), of=ID('a1'), task=task, project='speech', title='', created=iso, updated=iso, started=True, prompt_rev=99), items=[]), open(f'{S}/state/rooms/{ID(room)}.json', 'w'))
procs = []
def use(chat, what, cwd):
    procs.append(subprocess.Popen([H, 'use', 'test-stand', '--', 'sh', '-c', f'sleep 3000 # {what}'], env=env(chat), cwd=S + '/projects/' + cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)); time.sleep(1)
if sys.argv[2:] == ['room']:
    def heavy(chat, what, cwd, *flags):
        procs.append(subprocess.Popen([H, 'heavy', *flags, '--', 'sh', '-c', f'sleep 3000 # {what}'], env=env(chat) | {'LUNOKOD_MACHINE': S + '/machine.json'}, cwd=S + '/projects/' + cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)); time.sleep(1)
    heavy(ID('b1'), 'multipass launch --memory 6G', 'garden', '--memory', '6G')
    heavy(ID('c1'), 'make test-all', 'speech', '--memory', '8G')
    print(subprocess.run([H, 'load'], env=env(ID('a1')) | {'LUNOKOD_MACHINE': S + '/machine.json'}, capture_output=True, text=True).stdout, flush=True)
    while not os.path.exists(S + '/stop'): time.sleep(0.5)
    for p in procs: os.killpg(p.pid, 15)
    sys.exit()
use(ID('c1'), './measure.sh', 'speech'); use(ID('b1'), './photos.sh --all', 'garden'); use(ID('a1'), './smoke.sh', 'speech'); use(ID('c2'), './report.sh', 'speech')
def cid(what):
    for f in glob.glob(S + '/locks/.line/w-*'):
        t = json.load(open(f))
        if what in t['cmd']: return t['id']
print(subprocess.run([H, 'task', 'line'], env=env(ID('a1')), capture_output=True, text=True).stdout)
r = subprocess.run([H, 'task', 'move', cid('report.sh'), '--before', cid('smoke.sh')], env=env(ID('a1')), input='Отчёта ждёт выпуск, а быстрая проверка может подождать', capture_output=True, text=True)
print(r.stdout, r.stderr, flush=True)
while not os.path.exists(S + '/stop'): time.sleep(0.5)
for p in procs: os.killpg(p.pid, 15)
