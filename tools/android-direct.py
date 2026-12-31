#!/usr/bin/env python3
"""The Android app's direct way, on this copy's emulator against a server and a relay of its own (docs/android.md, Directly): tied and working without the
relay, out of the house and home again, and the system's question about the local network, which Android 16 already can ask (not 10: it's left out there).
  tools/android.sh run && tools/android-direct.py <dir with relayd and hegemon> [port]
The emulator reaches this Mac's own address in its network as a phone at home does. Pictures go to <dir>/shots. A line for each check, a minute or two."""
import html, json, os, re, shutil, subprocess, sys, time
S = os.path.realpath(sys.argv[1]); PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 18580 + int(os.environ.get('HEGEMON_COPY', 0))
here = os.path.dirname(os.path.realpath(__file__)); APP = 'ai.semenov.hegemon'; began = time.time(); running = {}

def sh(*a, env=None, quiet=False):
    r = subprocess.run(a, capture_output=True, text=True, env={**os.environ, **(env or {})})
    if r.returncode and not quiet: sys.exit(f"{' '.join(a)[:200]}: {r.stdout[-800:]}{r.stderr[-800:]}")
    return r.stdout
def adb(*a, **k): return sh(here + '/android.sh', 'adb', *a, **k)
def shell(cmd, **k): return adb('shell', cmd, **k)
def log(): return adb('logcat', '-d', '-s', 'hegemon', '-v', 'raw')
def shot(name): os.makedirs(S + '/shots', exist_ok=True); sh(here + '/android.sh', 'shot', f'{S}/shots/{name}.png')
def fits(what, check, within=20):
    end = time.time() + within
    while time.time() < end:
        last = check()
        if last: print(f'{time.time() - began:4.0f} s  {what}', flush=True); return last
        time.sleep(0.3)
    shot('failed'); print(log()[-3000:], [t for t, _ in screen()]); sys.exit(f'NOT SO: {what}')
def screen():
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml; rm -f /sdcard/ui.xml', quiet=True)
    return [(html.unescape(m[1] or m[2]), tuple(map(int, m.groups()[2:]))) for m in re.finditer(r'text="([^"]*)"[^>]*content-desc="([^"]*)"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out)]
def seen(*texts): s = [t for t, _ in screen()]; return all(any(x in t for t in s) for x in texts)
def tap(text):
    x0, y0, x1, y1 = fits(f'«{text}» is there', lambda: next((b for t, b in reversed(screen()) if t == text), None)); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}')
def start(extra=''): shell(f'am start -W -n {APP}/.MainActivity {extra}')

ENV = dict(TOWER_STATE=S + '/state', TOWER_CONFIG=S + '/config.json', TOWER_AGENTS='staged', PATH=f"{S}/bin:{os.environ['PATH']}")
def on(b):
    out = open(f'{S}/{b}.log', 'a')
    running[b] = subprocess.Popen([S + '/relayd'] if b == 'relay' else [S + '/hegemon', 'serve'], stdout=out, stderr=out,
        env={**os.environ, **(dict(PORT=str(PORT), DATA_DIR=S + '/data', MAIL_FILE=S + '/letter', PUBLIC_URL=f'http://127.0.0.1:{PORT}') if b == 'relay' else ENV)})
def off(b): p = running.pop(b); p.terminate(); p.wait()
def relayed():
    n = joined(); on('relay')
    if 'server' not in running: on('server') # sooner than it would try again by itself
    fits('the server is on the relay', lambda: joined() > n, 40)
def joined(): return open(S + '/server.log').read().count('relay: connected to')
def link(): return re.search(r'hegemon://\S+', sh(S + '/hegemon', 'pair', '--no-wait', env=ENV))[0]
def ways(): return re.findall(r'connected in \d+ ms(, directly)?|(going over to the direct way)', log())
def direct(): return any(ways()[-1:] and ways()[-1])
def says(way): return lambda: seen(way)
def fresh(extra=''):
    shell(f'pm clear {APP}'); adb('logcat', '-c'); start(extra); fits('the first page', lambda: seen('Scan the code'), 40)
    shell(f"am start -W -a android.intent.action.VIEW -d '{link()}'"); tap('Connect')

def main():
    for f in ('relayd', 'hegemon'):
        if not os.path.exists(f'{S}/{f}'): sys.exit(f'no {f} in {S}: nothing is touched there')
    shutil.rmtree(S + '/state', ignore_errors=True)
    for d in ('state', 'data', 'bin', 'projects/shop'): os.makedirs(f'{S}/{d}', exist_ok=True)
    shutil.copy(here + '/claude-mock.py', S + '/bin/claude'); os.chmod(S + '/bin/claude', 0o755)
    json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=S + '/projects', mac_name='studio'), open(S + '/config.json', 'w'))
    on('server'); adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}')
    fits('the server listens in the network', lambda: os.path.exists(S + '/state/direct.json') and json.load(open(S + '/state/direct.json'))['at'])

    # There's no relay yet
    fresh(); fits('tied by the code without the relay, the projects are there', lambda: seen('shop') and direct() and 'tied directly' in log(), 30)
    tap('Settings'); fits('the settings say so', says('Directly, in one network')); shot('directly')
    relayed()
    shell('svc wifi disable'); fits('out of the house: by the relay', lambda: not direct() and seen("Through Lunokod's server"), 30); shot('relay')
    os.makedirs(S + '/projects/newcomer', exist_ok=True)
    shell('svc wifi enable'); fits('home again: directly', lambda: direct() and seen('Directly, in one network'), 40)
    shell('input keyevent BACK'); fits('what came meanwhile is there', says('newcomer'))
    off('relay'); start(); time.sleep(2); fits('without the relay it goes on', lambda: direct() and seen('newcomer')); off('server'); relayed()
    if int(shell('getprop ro.build.version.sdk')) >= 36:
        fresh('--ez asksNear true'); fits('first why', says('Work directly at home')); shot('why'); assert 'connected' not in log(), 'it went there before the answer'
        tap('Continue'); fits('then the system asks', lambda: any('Allow' in t for t, _ in screen())); shot('question')
        tap(next(t for t, _ in screen() if re.match("Don.t allow", t)))
        fits('a no: by the relay', lambda: seen('shop') and not direct(), 30)
        tap('Settings'); fits('the settings say what to do', says('Allow Nearby devices')); shot('refused')
        tap('Open the settings'); fits("the system's page of the app", lambda: not seen('Another computer'))
        shell(f'pm grant {APP} android.permission.NEARBY_WIFI_DEVICES'); start('--ez asksNear true')
        fits('allowed there: directly', lambda: direct() and seen('Directly, in one network'), 30)
    assert not re.search(r'FATAL', adb('logcat', '-d', '-s', 'AndroidRuntime:E')), 'it crashed'
    print('all is well')

if __name__ == '__main__':
    try: main()
    finally:
        for b in list(running): off(b)
        shell('svc wifi enable', quiet=True)
