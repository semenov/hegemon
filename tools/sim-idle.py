"""Shuts down the simulators of Hegemon's copies that nobody uses (hgm-6jwgga: eight of them held 45 GB). tools/sim.sh starts it; one is enough,
and it ends when none of them is on. Only those named "Hegemon copy <n>": others are other projects', or the user's.
In use: a program that names it is running (simctl, xcodebuild, a script given its id), or tools/sim.sh was asked for it, within the last five minutes.
What only waits for its turn (hegemon heavy) isn't use, nor the shell around it: xcodebuild starts it again by itself.
SIM_IDLE=<seconds> and SIM_ONLY=<id>, for trying it."""
import fcntl, json, os, re, subprocess, sys, time
IDLE = float(os.environ.get('SIM_IDLE', 300)); ONLY = os.environ.get('SIM_ONLY')
top = os.path.expanduser('~/.hegemon/sims'); os.makedirs(top, exist_ok=True)
lock = open(f'{top}/{"lock-" + ONLY if ONLY else "lock"}', 'w')
try: fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
except OSError: sys.exit()
run = lambda *c: subprocess.run(c, capture_output=True, text=True, timeout=120).stdout
def say(s):
    path = f'{top}/log'
    if os.path.exists(path) and os.path.getsize(path) > 200_000: os.replace(path, path + '.1')
    with open(path, 'a') as f: f.write(time.strftime('%Y-%m-%d %H:%M:%S ') + s + '\n')
def booted():
    try: all = json.loads(run('xcrun', 'simctl', 'list', 'devices', '-j'))['devices']
    except (ValueError, KeyError, subprocess.TimeoutExpired): return None  # can't be told now
    return {d['udid']: d['name'] for l in all.values() for d in l
            if d['state'] == 'Booted' and re.fullmatch(r'Hegemon copy \d+( iPad)?', d['name']) and ONLY in (None, d['udid'])}
waits = {'zsh', 'sh', 'bash', 'hegemon', 'pgrep', 'launchd_sim'}
def named(sims):  # those that a running program names
    out = set()
    for line in re.split(r'\n(?= *\d+ )', run('ps', '-axww', '-o', 'pid=,command=')):  # a command may have several lines
        line = line.strip().split(' ', 1)[-1]
        if '/CoreSimulator/Devices/' in line: continue  # the simulator's own programs
        for id, name in sims.items():
            if (id in line or name in line) and os.path.basename(line.split(' ')[0]) not in waits: out.add(id)
    return out
def wanted(id):  # how long ago tools/sim.sh was asked for it
    try: return time.time() - os.path.getmtime(f'{top}/{id}')
    except OSError: return 1e9
used, sims, looked, none = {}, {}, -1e9, 0
while True:
    now = time.monotonic()  # it stands still while the Mac sleeps
    if now - looked > 20:
        got = booted(); looked = now
        if got is not None:
            sims = got; none = 0 if sims else none + 1
            used = {id: used.get(id, now) for id in sims}
            if none > 6: break  # two minutes: a boot that waits for room asks for this anew
    for id in named(sims): used[id] = now
    for id in [i for i in sims if now - used[i] >= IDLE and wanted(i) >= IDLE]:
        run('xcrun', 'simctl', 'shutdown', id)
        say(f'{sims.pop(id)} ({id}): not used for {int(IDLE)} s, shut down')
    time.sleep(2)
