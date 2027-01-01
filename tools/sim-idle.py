"""The simulators and Android emulators of Lunokod's copies: shuts down those nobody uses, and says when one more may start. Only those named
"Lunokod copy <n>", or lunokod-<n>-<Android> on our ports: any others are other projects', or the user's, and are never touched.
  watch                      started by tools/sim.sh and tools/android.sh; one is enough, it ends when none is on and none is to start
  slot <pid> <device> <copy> waits until fewer than MOST are on or about to start, ten minutes at most; <pid>: the script that starts it
How long an unused one lives (hgm-y4f7xx): five minutes. If something waits for memory, or for a slot, a minute, and 20 s if its own task's
command is among those that wait: that one can't use it meanwhile. One goes at a time, then it looks whether that was enough.
In use: a program that names it is running (simctl, xcodebuild, adb, a script given its id), or its script was asked for it lately.
What only waits for its turn (lunokod heavy) isn't use, nor the shell around it: xcodebuild starts a simulator again by itself.
SIM_IDLE=<seconds> (no wait is longer then), SIM_ONLY=<id or serial>, LUNOKOD_LOCKS, SIM_TOP=<folder>, for trying it."""
import collections, fcntl, glob, json, os, re, subprocess, sys, time
MOST = 3  # together: a simulator takes 9 GB, packed memory too, an emulator 4 to 5, a build beside them 3, of the Mac's 36
VERSION = 4  # raise it when this file changes: a newer one takes over from an older that still runs, from another copy
IDLE = float(os.environ.get('SIM_IDLE', 300)); SOON, OWN = min(60, IDLE), min(20, IDLE); ONLY = os.environ.get('SIM_ONLY')
home = os.path.expanduser('~/.lunokod'); was = os.path.expanduser('~/.hegemon')
if os.path.isdir(was) and not os.path.islink(was): home = was  # until the server has moved it (docs/renaming.md)
top = os.environ.get('SIM_TOP', f'{home}/sims'); locks = os.environ.get('LUNOKOD_LOCKS', f'{home}/locks')
adb = os.path.expanduser('~/Library/Android/sdk/platform-tools/adb')
Device = collections.namedtuple('Device', 'id name copy file')  # file: touched when its script is asked for it

def run(*c):
    try: return subprocess.run(c, capture_output=True, text=True, timeout=120).stdout
    except (OSError, subprocess.TimeoutExpired): return ''
def say(s):
    path = f'{top}/log'
    if os.path.exists(path) and os.path.getsize(path) > 200_000: os.replace(path, path + '.1')
    with open(path, 'a') as f: f.write(time.strftime('%Y-%m-%d %H:%M:%S ') + s + '\n')
def programs():  # pid: (parent, command); a command may have several lines
    out = {}
    for x in re.split(r'\n(?= *\d+ +\d+ )', run('ps', '-axww', '-o', 'pid=,ppid=,command=')):
        w = x.split(None, 2)
        if len(w) == 3: out[int(w[0])] = int(w[1]), w[2]
    return out
def simulators():  # None: it can't be told now
    try: all = json.loads(run('xcrun', 'simctl', 'list', 'devices', '-j'))['devices']
    except (ValueError, KeyError): return None
    return [Device(d['udid'], d['name'], int(m[1]), f"{top}/{d['udid']}") for l in all.values() for d in l
            if d['state'] != 'Shutdown' and (m := re.fullmatch(r'(?:Lunokod|Hegemon) copy (\d+)( iPad| Duo)?', d['name']))]
def emulators(ps):
    return [Device(f'emulator-{m[3]}', f'{m[1]}-{m[2]}-{m[3]}', int(m[2]), f'{home}/android/emulator-{m[4]}') for _, c in ps.values()
            if (m := re.match(r'\S*/qemu-system\S* .*-avd (lunokod|hegemon)-(\d+)-(\d+) .*-port (\d+)', c))]
def waiting():  # (what it lacks, its copy) of each heavy command that waits for room (backend/load.go), and their processes
    out, pids = [], set()
    for path in glob.glob(f'{locks}/.line/w-*'):
        try:
            if time.time() - os.path.getmtime(path) > 15: continue  # one that waits says so every two seconds
            with open(path) as f: t = json.load(f)
        except (OSError, ValueError): continue
        if t.get('held') or not t.get('need'): continue
        m = re.search(r'/copies/(?:lunokod|hegemon)-(\d+)(/|$)', t.get('dir', ''))
        out.append(((t.get('lacks') or {}).get('what'), int(m[1]) if m else None)); pids.add(t['pid'])
    return out, pids
def starters():  # (pid, device, copy) of the scripts that are to start one, who came first first
    out = []
    for path in glob.glob(f'{top}/start-*'):
        try:
            pid = int(path.rsplit('-', 1)[1]); os.kill(pid, 0)
            with open(path) as f: id, copy = f.read().split()
            out.append((os.stat(path).st_mtime_ns, pid, id, int(copy)))
        except ProcessLookupError: os.path.exists(path) and os.remove(path)
        except (OSError, ValueError): pass
    return [x[1:] for x in sorted(out)]
def named(on, ps, idle):  # those that a running program names; idle: the processes that only wait
    for pid in list(idle):  # and what's around them
        while pid in ps and pid > 1: idle.add(pid); pid = ps[pid][0]
    out = set()
    for pid, (_, c) in ps.items():
        if pid in idle or '/CoreSimulator/Devices/' in c or re.match(r'\S*(qemu-system|launchd_sim|pgrep|crashpad)', c) or '/emulator/emulator -avd ' in c or 'lunokod-android-idle' in c: continue
        out |= {d.id for d in on if re.search(re.escape(d.id) + r'(?!\d)|' + re.escape(d.name) + r'(?!\d| iPad| Duo)', c)}
    return out
def unused(on, used, now, lines, starts):
    """The next to go, and how long nobody has used it; used: when each was in use last."""
    coming = [s for s in starts if s[1] not in {d.id for d in on}]
    hurry = any(what == 'memory' for what, _ in lines) or len(on) + len(coming) > MOST
    waits = {copy for _, copy in lines} | {s[2] for s in coming}
    def key(d): return not (hurry and d.copy in waits), used[d.id] - now
    for d in sorted(on, key=key):
        age = now - used[d.id]
        # Copy 0 is the project's own folder: no agent's
        if age >= (IDLE if not hurry or not d.copy else OWN if d.copy in waits else SOON): return d, age
def shut(d):
    if d.id.startswith('emulator-'):
        run(adb, '-s', d.id, 'emu', 'kill')
    else: run('xcrun', 'simctl', 'shutdown', d.id)

def watch():
    lock = open(f'{top}/lock-v{VERSION}' + (f'-{ONLY}' if ONLY else ''), 'w')
    try: fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError: return
    used, sims, looked, none = {}, [], -1e9, 0
    while not any(int(m[1]) > VERSION for p in glob.glob(f'{top}/lock-v*') if (m := re.search(r'lock-v(\d+)$', p))):
        now, ps = time.monotonic(), programs()  # it stands still while the Mac sleeps
        starts = starters()
        if now - looked > 20:
            got = simulators(); looked = now
            if got is not None: sims = got
            none = 0 if sims or starts or emulators(ps) else none + 1
            if none > 6: break  # two minutes: whoever wants one asks for this anew
        on = [d for d in sims + emulators(ps) if ONLY in (None, d.id)]
        lines, idle = waiting(); busy = named(on, ps, idle)
        used = {d.id: now if d.id in busy else used.get(d.id, now) for d in on}
        for d in on:
            try: used[d.id] = max(used[d.id], now - max(time.time() - os.path.getmtime(d.file), 0))
            except OSError: pass
        if next := unused(on, used, now, lines, starts):
            d, age = next
            shut(d); looked = -1e9
            say(f'{d.name} ({d.id}): not used for {int(age)} s, shut down' + (', something waits for room' if age < IDLE else ''))
            time.sleep(5)  # what waits sees the room it left
        time.sleep(2)

def slot(pid, id, copy):
    mine = f'{top}/start-{pid}'  # the script removes it; if it can't, starters() does
    with open(mine + '~', 'w') as f: f.write(f'{id} {copy}')
    os.replace(mine + '~', mine)
    said = 0; began = time.monotonic()
    while time.monotonic() - began < 600:
        on = {d.id for d in (simulators() or []) + emulators(programs())}
        before = []
        for s in starters():
            if s[0] == int(pid): break
            if s[1] not in on: before.append(s[1])
        if id in on or len(on) + len(before) < MOST: return
        if time.monotonic() - said > 60 or not said:
            print(f'waiting: {len(on)} simulators and emulators of the copies are on and {len(before)} are about to start, {MOST} at most go together (by itself, ten minutes at most)', file=sys.stderr, flush=True)
            said = time.monotonic()
        time.sleep(3)

if __name__ == '__main__':
    os.makedirs(top, exist_ok=True)
    slot(*sys.argv[2:5]) if sys.argv[1:2] == ['slot'] else watch()
