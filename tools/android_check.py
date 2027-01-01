"""What the checks of the Android app on the emulator share: a relay and servers of their own in <dir>, the screen read and tapped (android-connection.py, android-writing.py, android-tasks.py)."""
import base64, html, json, os, re, shutil, subprocess, sys, threading, time, urllib.parse
S = os.path.realpath(sys.argv[1]); PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 18480 + int(os.environ.get('LUNOKOD_COPY', 0))
here = os.path.dirname(os.path.realpath(__file__)); NAMES = 'app.lunokod'
# On a real phone (docs/android-cases.md, On a real phone) only the trial build is touched, never the app its owner uses, and nothing of the system's settings
PHONE = os.environ.get('ANDROID_PHONE'); APP = NAMES + ('.trial' if PHONE else '')
FOOT = 2050 if PHONE else 2290 # above the buttons at the bottom: that phone has larger letters
began = time.time(); running = {}; step = 0

def sh(*a, env=None, quiet=False):
    r = subprocess.run(a, capture_output=True, text=True, env={**os.environ, **(env or {})})
    if r.returncode and not quiet: sys.exit(f"{' '.join(a)[:200]}: {r.stdout[-800:]}{r.stderr[-800:]}")
    return r.stdout
def adb(*a, **k):
    """Over Wi-Fi a phone's adb breaks off now and then: connected anew, and once more."""
    for _ in range(5 if PHONE else 0):
        r = subprocess.run([here + '/android.sh', 'adb', *a], capture_output=True, text=True)
        if not r.returncode or not re.search(r'protocol fault|error: closed|not found|offline|waiting for device|failed to install[^\n]*: *$|connection reset', r.stderr.strip()): break
        print('    adb broke off:', r.stderr.strip()[-90:], flush=True); time.sleep(2); subprocess.run([os.path.expanduser('~/Library/Android/sdk/platform-tools/adb'), 'connect', PHONE], capture_output=True, timeout=30); time.sleep(1)
    else: return sh(here + '/android.sh', 'adb', *a, **k)
    if r.returncode and not k.get('quiet'): sys.exit(f"{' '.join(a)[:200]}: {r.stdout[-800:]}{r.stderr[-800:]}")
    return r.stdout
def shell(cmd, **k):
    if PHONE and re.search(r'\b(settings put|svc|wm (size|density)|locksettings|set_dnd|reboot)\b', cmd): return ''
    return adb('shell', cmd, **k)
def fits(what, check, within=20):
    global step
    end = time.time() + within; last = None
    while time.time() < end:
        try: last = check()
        except (subprocess.SubprocessError, json.JSONDecodeError, FileNotFoundError): last = None
        if last: step += 1; print(f'{step:2}  {time.time() - began:4.0f} s  {what}', flush=True); return last
        time.sleep(0.4)
    shot('failed'); print(log()[-3000:]); sys.exit(f'NOT SO: {what}')

# The relay and the servers
def env(b): return dict(LUNOKOD_STATE=f'{S}/{b}/state', LUNOKOD_CONFIG=f'{S}/{b}/config.json', LUNOKOD_AGENTS='staged', PATH=f"{S}/bin:{os.environ['PATH']}")
def on(b):
    out = open(f'{S}/{b}.log', 'a')
    if b == 'relay': p = subprocess.Popen([S + '/relayd'], env={**os.environ, 'PORT': str(PORT), 'DATA_DIR': S + '/data', 'MAIL_FILE': S + '/letter', 'PUBLIC_URL': f'http://127.0.0.1:{PORT}'}, stdout=out, stderr=out)
    else: p = subprocess.Popen([S + '/lunokod', 'serve'], env={**os.environ, **env(b)}, stdout=out, stderr=out)
    running[b] = p
def off(b):
    p = running.pop(b); p.terminate(); p.wait()
def cli(b, *a): return sh(S + '/lunokod', *a, env=env(b))
def link(b):
    for _ in range(40):
        m = re.search(r'lunokod://\S+', cli(b, 'pair', '--no-wait'))
        if m: return m[0]
        time.sleep(0.5)
    sys.exit('no link')
def call(b, what):
    sh(S + '/client.test', '-test.run', '^TestSend$', '-test.count=1', env=dict(LUNOKOD_E2E_LINK=link(b), LUNOKOD_SEND_CHAT=CHAT[b], **what))
CHAT = dict(a='a2000000-1111-4222-8333-444444444444', b='b2000000-1111-4222-8333-444444444445')

# The app
DEBUG = ('--ez checkList true', '--ez byRelay true', f'--es relay ws://127.0.0.1:{PORT}') # with every new start: the last is where digits are looked up
def log(): return adb('logcat', '-d', '-s', 'lunokod', '-v', 'raw')
# On a phone over its lock, as an alarm clock is: nobody is there to unlock it, and the lock stays. No card about consent either, as on the emulator
def start(*extra): shell('input keyevent WAKEUP; ' * bool(PHONE) + f'am start -W -n {APP}/{NAMES}.MainActivity ' + ' '.join(extra) + ' --ez overLock true --ez asksConsent false' * bool(PHONE))
def speaks(language):
    """The app's language; before Android 13 the system keeps none for an app, and it does so itself."""
    if int(shell('getprop ro.build.version.sdk')) >= 33: return shell(f'cmd locale set-app-locales {APP} --locales {language}')
    kept = base64.b64encode(f'<map><string name="language">{language}</string></map>'.encode()).decode()
    shell(f"am force-stop {APP}; run-as {APP} sh -c 'mkdir -p shared_prefs; echo {kept} | base64 -d > shared_prefs/settings.xml'"); start(*DEBUG)
def opens(l): shell(f"am start -W -a android.intent.action.VIEW -p {APP} -d '{l}'")
def screen():
    out = shell('timeout 20 uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml; rm -f /sdcard/ui.xml', quiet=True)
    # Android 12 puts what's just off the screen at 0,0. What's written, and what a reader for the blind would say: buttons with an icon have only that
    return [(html.unescape(t), tuple(map(int, m.groups()[1:]))) for m in re.finditer(r'<node ([^>]*)bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out) if m[5] != '0' for t in re.findall(r'(?:text|content-desc)="([^"]+)"', m[1])]
def seen(*texts): s = [t for t, _ in screen()]; return all(any(x in t for t in s) for x in texts)
def tap(text):
    def there(): return next((b for t, b in reversed(screen()) if t == text), None)
    x0, y0, x1, y1 = fits(f'«{text}» is there', there); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}')
def shot(name): os.makedirs(S + '/shots', exist_ok=True); sh(here + '/android.sh', 'shot', f'{S}/shots/{name}.png')
ID = {}
def kept(b='a'): return json.loads(shell(f'run-as {APP} cat no_backup/lists/{ID[b]}.json', quiet=True))
def rows(): return {c['id']: c for c in kept()['list']['chats']}
def folder(name): return any(p['name'] == name for p in kept()['projects']) # without a chat it's folded away on the screen
def same():
    """The list made of changes is the whole one: the app asks for that itself and compares."""
    l = log()
    if 'APART' in l: sys.exit('the list came ' + re.search('APART.*', l)[0])
    return l.count('list check: same')
def connected(): return log().count('connected in')

def stage(*boxes, fill=None):
    """The app without anything, the relay and the servers with their chats, or with what `fill` puts there. Returns each one's link; ID has their numbers."""
    adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}'); shell(f'pm clear {APP}'); adb('logcat', '-c'); shell('settings put system accelerometer_rotation 0'); shell('cmd statusbar collapse; input keyevent WAKEUP' + '; wm dismiss-keyguard; settings put secure stylus_handwriting_enabled 0' * (not PHONE), quiet=True) # Android 10 starts locked, and `am start -W` waits there for good; the shade stays down after another script
    for d in ('a/state', 'b/state', 'data', 'bin'): os.makedirs(f'{S}/{d}', exist_ok=True)
    shutil.copy(here + '/claude-mock.py', S + '/bin/claude'); os.chmod(S + '/bin/claude', 0o755)
    if fill: fill()
    else: sh('python3', here + '/stage-two.py', S)
    on('relay'); time.sleep(0.5)
    for b in boxes:
        json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=f'{S}/{b}/projects', mac_name=dict(a='MacBook Pro', b='base')[b]), open(f'{S}/{b}/config.json', 'w')); on(b)
    links = {b: link(b) for b in boxes}
    ID.update({b: urllib.parse.parse_qs(l.split('?')[1])['mac'][0] for b, l in links.items()})
    return links
def whole():
    l = adb('logcat', '-d', '-s', 'AndroidRuntime:E')
    assert l.count('FATAL') <= l.count('shell-induced crash'), 'it crashed' # those are ours: am crash (android-phone.py)
def run(main):
    try: main(); whole(); print('all is well')
    finally:
        for b in list(running): off(b)
        shell('svc wifi enable', quiet=True); shell('settings put system user_rotation 0; settings put system font_scale 1.0; wm density reset', quiet=True)
