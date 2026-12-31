#!/usr/bin/env python3
"""The Android app's connection, tried on this copy's emulator against a relay and two servers of its own (docs/android.md, The connection):
tied by a link and by the digits, the list through breaks of every kind, another computer, the app ended by Android, taken off, forgotten.
  tools/android.sh run && tools/android-connection.py <dir with relayd, hegemon and client.test> [port]
client.test: `../tools/go.sh test -c -o <dir>/client.test .` in backend/; it changes the chats, by TestSend with a stand-in for Claude.
Pictures go to <dir>/shots. Prints a line for each check, some two minutes; fails at the first that isn't so."""
import html, json, os, re, shutil, subprocess, sys, threading, time, urllib.parse
S = os.path.realpath(sys.argv[1]); PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 18480 + int(os.environ.get('HEGEMON_COPY', 0))
here = os.path.dirname(os.path.realpath(__file__)); APP = 'ai.semenov.hegemon'
began = time.time(); running = {}; step = 0

def sh(*a, env=None, quiet=False):
    r = subprocess.run(a, capture_output=True, text=True, env={**os.environ, **(env or {})})
    if r.returncode and not quiet: sys.exit(f"{' '.join(a)[:200]}: {r.stdout[-800:]}{r.stderr[-800:]}")
    return r.stdout
def adb(*a, **k): return sh(here + '/android.sh', 'adb', *a, **k)
def shell(cmd, **k): return adb('shell', cmd, **k)
def fits(what, check, within=20):
    global step
    end = time.time() + within; last = None
    while time.time() < end:
        try: last = check()
        except (subprocess.SubprocessError, json.JSONDecodeError): last = None
        if last: step += 1; print(f'{step:2}  {time.time() - began:4.0f} s  {what}', flush=True); return last
        time.sleep(0.4)
    shot('failed'); print(log()[-3000:]); sys.exit(f'NOT SO: {what}')

# The relay and the servers
def env(b): return dict(TOWER_STATE=f'{S}/{b}/state', TOWER_CONFIG=f'{S}/{b}/config.json', TOWER_AGENTS='staged', PATH=f"{S}/bin:{os.environ['PATH']}")
def on(b):
    out = open(f'{S}/{b}.log', 'a')
    if b == 'relay': p = subprocess.Popen([S + '/relayd'], env={**os.environ, 'PORT': str(PORT), 'DATA_DIR': S + '/data', 'MAIL_FILE': S + '/letter', 'PUBLIC_URL': f'http://127.0.0.1:{PORT}'}, stdout=out, stderr=out)
    else: p = subprocess.Popen([S + '/hegemon', 'serve'], env={**os.environ, **env(b)}, stdout=out, stderr=out)
    running[b] = p
def off(b):
    p = running.pop(b); p.terminate(); p.wait()
def cli(b, *a): return sh(S + '/hegemon', *a, env=env(b))
def link(b):
    for _ in range(40):
        m = re.search(r'hegemon://\S+', cli(b, 'pair', '--no-wait'))
        if m: return m[0]
        time.sleep(0.5)
    sys.exit('no link')
def call(b, what):
    sh(S + '/client.test', '-test.run', '^TestSend$', '-test.count=1', env=dict(TOWER_E2E_LINK=link(b), TOWER_SEND_CHAT=CHAT[b], **what))
CHAT = dict(a='a2000000-1111-4222-8333-444444444444', b='b2000000-1111-4222-8333-444444444445')

# The app
DEBUG = ('--ez checkList true', '--ez byRelay true', f'--es relay ws://127.0.0.1:{PORT}') # with every new start: the last is where digits are looked up
def log(): return adb('logcat', '-d', '-s', 'hegemon', '-v', 'raw')
def start(*extra): shell(f'am start -W -n {APP}/.MainActivity ' + ' '.join(extra))
def opens(l): shell(f"am start -W -a android.intent.action.VIEW -d '{l}'")
def screen():
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml; rm -f /sdcard/ui.xml', quiet=True)
    # What's written, and what a reader for the blind would say: buttons with an icon have only that
    return [(html.unescape(t), tuple(map(int, m.groups()[1:]))) for m in re.finditer(r'<node ([^>]*)bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out) for t in re.findall(r'(?:text|content-desc)="([^"]+)"', m[1])]
def seen(*texts): s = [t for t, _ in screen()]; return all(any(x in t for t in s) for x in texts)
def tap(text):
    def there(): return next((b for t, b in reversed(screen()) if t == text), None)
    x0, y0, x1, y1 = fits(f'«{text}» is there', there); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}')
def shot(name): os.makedirs(S + '/shots', exist_ok=True); sh(here + '/android.sh', 'shot', f'{S}/shots/{name}.png')
def kept(b='a'): return json.loads(shell(f'run-as {APP} cat no_backup/lists/{ID[b]}.json', quiet=True))
def rows(): return {c['id']: c for c in kept()['list']['chats']}
def folder(name): return any(p['name'] == name for p in kept()['projects']) # without a chat it's folded away on the screen
def same():
    """The list made of changes is the whole one: the app asks for that itself and compares."""
    l = log()
    if 'APART' in l: sys.exit('the list came ' + re.search('APART.*', l)[0])
    return l.count('list check: same')
def connected(): return log().count('connected in')

def main():
    adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}'); shell(f'pm clear {APP}'); adb('logcat', '-c'); shell('settings put system accelerometer_rotation 0')
    for d in ('a/state', 'b/state', 'data', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
    shutil.copy(here + '/claude-mock.py', S + '/bin/claude'); os.chmod(S + '/bin/claude', 0o755)
    sh('python3', here + '/stage-two.py', S)
    for b, name in (('a', 'MacBook Pro'), ('b', 'base')): json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=f'{S}/{b}/projects', mac_name=name), open(f'{S}/{b}/config.json', 'w'))
    on('relay'); time.sleep(0.5); on('a'); on('b')
    links = dict(a=link('a'), b=link('b'))
    global ID; ID = {b: urllib.parse.parse_qs(l.split('?')[1])['mac'][0] for b, l in links.items()}

    start(*DEBUG)
    fits('the first page', lambda: seen('Scan the code')); shot('first')
    opens(links['a'])
    fits('a link through another server is asked about', lambda: seen('Connect to MacBook Pro?', "not Hegemon's own")); shot('asked')
    tap('Cancel'); fits('no is no', lambda: seen('Scan the code') and connected() == 0)
    opens(links['a']); tap('Connect')
    fits('tied by the link, the projects are there', lambda: seen('MacBook Pro', 'city-bike', 'notes')); shot('list')
    key = shell(f'run-as {APP} ls -l no_backup/keys', quiet=True); assert ID['a'] in key, key

    call('a', dict(TOWER_SEND_TEXT='<<<[{"cmd":"sleep 1"},{"say":"The first change."}]>>>'))
    fits('an answer changes the list', lambda: rows()[CHAT['a']].get('preview', '').startswith('The first change') and seen('The first change'))
    fits('what came as changes is what the whole has', same)
    os.makedirs(S + '/a/projects/newcomer'); fits('a new folder on the computer', lambda: folder('newcomer') and seen('Other projects · '))

    n = connected(); off('a'); fits('the server is gone: the reason is said, the list stays', lambda: seen('MacBook Pro is offline', 'city-bike'), 30); shot('offline')
    shell('input keyevent HOME'); fits('Android has ended the app', lambda: shell(f'am kill {APP}') is not None and not shell(f'pidof {APP}', quiet=True).strip())
    os.makedirs(S + '/a/projects/while-away'); start(*DEBUG)
    fits('started without a connection: the last list', lambda: seen('MacBook Pro is offline', 'city-bike'))
    n = connected(); on('a'); fits('the server is back: what was missed', lambda: connected() > n and folder('while-away'), 30)

    n = connected(); off('relay'); time.sleep(2); on('relay'); fits('the relay was started anew', lambda: connected() > n, 30)
    n = connected(); shell('svc wifi disable'); fits('from Wi-Fi to mobile: connected anew at once', lambda: connected() > n)
    n = connected(); shell('cmd connectivity airplane-mode enable'); time.sleep(3); shell('cmd connectivity airplane-mode disable'); shell('svc wifi enable'); fits('after the airplane mode', lambda: connected() > n, 40)
    time.sleep(4); n = same()
    for i, how in enumerate(('svc wifi disable', 'user_rotation 1', 'svc wifi enable', 'user_rotation 0')): # in the middle of an answer
        t = threading.Thread(target=call, args=('a', dict(TOWER_SEND_TEXT='<<<[{"say":"%s"},{"cmd":"sleep 1"},{"say":"Change %d of four."}]>>>' % ('word ' * 60, i))))
        t.start(); time.sleep(1.5); shell(how if 'svc' in how else 'settings put system ' + how); t.join()
        fits(f'an answer, and {how} in its middle', lambda: rows()[CHAT['a']].get('preview', '').startswith(f'Change {i} '))
    fits('still what the whole has', lambda: same() > n)

    # Another computer, by its digits
    tap('Settings'); tap('Add a computer'); tap('Type the digits')
    code = re.search(r'\d{3} \d{3} \d{3}', cli('b', 'pair', '--no-wait'))[0]
    shell('input text ' + code.replace(' ', '')); time.sleep(1); shot('digits'); tap('Connect')
    fits('tied by the digits, over to it', lambda: seen('base', 'backups', 'monitoring'), 30)
    tap('base'); fits('both in the menu, each with how it is', lambda: seen('MacBook Pro', 'base', 'Waiting for you')); shot('two')
    tap('MacBook Pro'); fits('back to the first', lambda: seen('MacBook Pro', 'city-bike'))

    # The background
    socket = lambda: log().count('letting the connection go: nobody looks') == 2 # the other computer's, left a moment ago, and this one's
    left = time.time(); shell('input keyevent HOME'); fits('a while in the background: the socket is closed', socket, 30); assert time.time() - left > 9, 'too soon'
    n = connected(); start(); fits('back: connected at once', lambda: connected() > n, 5)

    name = shell('settings get global device_name').strip(); cli('a', 'devices', 'revoke', name)
    fits('taken off the list: said at once', lambda: seen('no longer connected to MacBook Pro', 'Connect again', 'city-bike')); shot('removed')
    opens(link('a')); tap('Connect'); fits('a new code brings it back', lambda: seen('MacBook Pro', 'city-bike') and not seen('no longer'), 30)
    tap('Settings'); tap('Forget this Mac'); tap('Forget')
    fits('forgotten: the other one is there', lambda: seen('base', 'backups'))
    left = shell(f'run-as {APP} ls no_backup/keys no_backup/lists', quiet=True); assert ID['a'] not in left and ID['b'] in left, left
    fits('and the computer has taken this phone off', lambda: name not in cli('a', 'devices'))
    assert not re.search(r'FATAL|AndroidRuntime.*' + APP, adb('logcat', '-d', '-s', 'AndroidRuntime:E')), 'it crashed'
    print('all is well')

if __name__ == '__main__': # tools/android-push.py takes what's above
    try: main()
    finally:
        for b in list(running): off(b)
        shell('svc wifi enable', quiet=True); shell('settings put system user_rotation 0', quiet=True)
