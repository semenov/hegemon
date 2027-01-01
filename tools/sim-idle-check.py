"""tools/sim-idle.py's rules, with pretended simulators, programs and a line of its own; starts and stops nothing real. A second: python3 tools/sim-idle-check.py"""
import importlib.util, json, os, subprocess, sys, tempfile, threading, time
top = tempfile.mkdtemp(prefix='sim-idle.', dir=os.environ.get('HEGEMON_TMP')); sys.dont_write_bytecode = True
os.environ |= {'SIM_TOP': f'{top}/sims', 'HEGEMON_LOCKS': f'{top}/locks'}; os.environ.pop('SIM_IDLE', 0); os.environ.pop('SIM_ONLY', 0)
os.makedirs(f'{top}/sims'); os.makedirs(f'{top}/locks/.line')
spec = importlib.util.spec_from_file_location('w', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'sim-idle.py'))
w = importlib.util.module_from_spec(spec); spec.loader.exec_module(w)
bad = 0
def check(what, got, want):
    global bad
    if got != want: bad += 1; print(f'{what}: {got!r}, not {want!r}')
sim = lambda n, ipad='': w.Device(f'{n:08X}-0000-0000-0000-00000000000{"1" if ipad else "0"}', f'Hegemon copy {n}{ipad}', n, '')
emu = lambda n: w.Device(f'emulator-{5600 + 2 * n}', f'hegemon-{n}-36', n, '')
def goes(ages, lines=(), starts=()):
    r = w.unused(list(ages), {d.id: 1000 - a for d, a in ages.items()}, 1000, list(lines), list(starts))
    return r and r[0].name
a, b, c = sim(3), emu(5), sim(8)
check('room for all', goes({a: 299, b: 200}), None)
check('five minutes', goes({a: 301, b: 200}), a.name)
check('only the processors are short', goes({a: 200, b: 200}, [('cpu', 3)]), None)
check('its own task waits', goes({a: 100, b: 21}, [('memory', 5)]), b.name)
check('its own waits for its turn, another for memory', goes({a: 30, b: 30}, [('turn', 5), ('memory', None)]), b.name)
check('another waits', goes({a: 59, b: 61}, [('memory', 9)]), b.name)
check('another waits, just used', goes({a: 59, b: 5}, [('memory', 9)]), None)
check('its own waits, just started', goes({a: 19}, [('memory', 3)]), None)
check('a fourth is to start', goes({a: 61, b: 5, c: 5}, (), [(1, sim(9).id, 9)]), a.name)
check('a third is to start', goes({a: 61, b: 5}, (), [(1, sim(9).id, 9)]), None)
check("the project folder's", goes({emu(0): 200}, [('memory', 9)]), None)

me, heavy, shell = 100, 101, 102
def named(on, *programs, idle=()): return {d.name for d in on if d.id in w.named(on, {p: (up, c) for p, up, c in programs}, set(idle))}
check('a test runs', named([a, c], (me, 1, f'xcodebuild test -destination id={a.id}')), {a.name})
check('it only waits', named([a], (shell, 1, f'zsh -c x {a.id}'), (heavy, shell, f'hegemon heavy -- xcodebuild id={a.id}'), idle=[heavy]), set())
check('a script given its id', named([a], (shell, 1, f'sh check.sh {a.id}')), {a.name})
check('3 is not 31, nor its iPad', named([a], (me, 1, 'x Hegemon copy 31'), (shell, 1, 'x Hegemon copy 3 iPad')), set())
check('the iPad', named([sim(3, ' iPad')], (shell, 1, "x Hegemon copy 3 iPad'")), {'Hegemon copy 3 iPad'})
check('nor its Duo', named([a], (shell, 1, 'x Hegemon copy 3 Duo')), set())
q = '/sdk/emulator/qemu/darwin-aarch64/qemu-system-aarch64-headless -avd hegemon-5-36 -port 5610 -no-window'
check('its own programs', named([a, b], (me, 1, f'/L/CoreSimulator/Devices/{a.id}/x'), (heavy, 1, q), (shell, 1, 'hegemon make -- /sdk/emulator/emulator -avd hegemon-5-36 -port 5610')), set())
check('adb', named([b], (me, 1, 'adb -s emulator-5610 shell')), {b.name})
check('ours', [d[:3] for d in w.emulators({1: (0, q)})], [b[:3]])
check("others' emulators", w.emulators({1: (0, q.replace('hegemon-5-36', 'allo31')), 2: (0, '/opt/multipass/qemu-system-aarch64 -machine virt')}), [])
listed = {'devices': {'x': [dict(udid=str(i), name=n, state=s) for i, (n, s) in enumerate([('iPhone 17', 'Booted'), ('Hegemon copy 4', 'Booted'), ('Hegemon copy 5', 'Shutdown'), ('My Hegemon copy 4', 'Booted')])]}}
real = w.run; w.run = lambda *c: json.dumps(listed); check("others' simulators", [d.copy for d in w.simulators()], [4]); w.run = real

def ticket(id, **t):
    with open(f'{top}/locks/.line/{id}', 'w') as f: f.write(json.dumps(t) + ' ' * 100)
ticket('w-aaaa', pid=11, dir='/u/.hegemon/copies/hegemon-7/ios', need={'memory': 1}, lacks={'what': 'memory'})
ticket('w-bbbb', pid=12, dir='/u/.hegemon/copies/hegemon-8', need={'memory': 1}, held=5)
ticket('w-cccc', pid=13, dir='/u/.hegemon/copies/hegemon-9')
ticket('w-dddd', pid=14, dir='/u/.hegemon/copies/hegemon-9', need={'memory': 1}, lacks={'what': 'memory'}); os.utime(f'{top}/locks/.line/w-dddd', (1, 1))
check('who waits', w.waiting(), ([('memory', 7)], {11}))

# Slots: with two on, one of two scripts goes, the other when there's room.
on = [a, c]; w.simulators = lambda: on; w.programs = lambda: {}
wait = [subprocess.Popen(['sleep', '60']) for _ in range(2)]; went = []; real_print = print; w.print = lambda *a, **k: None; pause = time.sleep; w.time = type('T', (), dict(time=time.time, monotonic=time.monotonic, sleep=lambda s: pause(0.02)))
def start(i, d): w.slot(str(wait[i].pid), d.id, str(d.copy)); went.append(d.copy)
t = [threading.Thread(target=start, args=x, daemon=True) for x in ((0, sim(9)), (1, sim(10)))]
t[0].start(); pause(0.2); t[1].start(); pause(0.3)
check('one slot, two want it', went, [9])
on.append(sim(9)); pause(0.2); check('the first is on', went, [9])
on.remove(a); pause(0.3); check('another has gone', went, [9, 10])
for p in wait: p.kill(); p.wait()
check('scripts that have ended', (w.starters(), os.listdir(f'{top}/sims')), ([], []))
subprocess.run(['rm', '-rf', top])
print('ok' if not bad else f'{bad} wrong'); sys.exit(bad > 0)
