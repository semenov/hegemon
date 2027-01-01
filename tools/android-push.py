#!/usr/bin/env python3
"""Notifications on the Android emulator, without Google (docs/android.md, Notifications): a relay and two servers of its own, and tools/fake-google.py,
which hands the relay's messages to the app as Google's services do. Real answers come, to the app on the screen, off it, ended, on a locked phone.
  tools/android.sh run && tools/android-push.py <dir with relayd, lunokod and client.test, as for android-connection.py> [port]
With FIREBASE_KEY in the environment (lunokod secret run FIREBASE_KEY -- tools/android-push.py ...) the messages go through the real Google, to the
address it gave the app: fewer checks, nothing pretended.
Pictures go to <dir>/shots. Prints a line for each check, some two minutes; fails at the first that isn't so."""
import base64, importlib.util, json, os, re, shutil, subprocess, sys, time, urllib.parse
here = os.path.dirname(os.path.realpath(__file__))
spec = importlib.util.spec_from_file_location('connection', here + '/android-connection.py'); c = importlib.util.module_from_spec(spec); spec.loader.exec_module(c)
from_c = 'S PORT APP CHAT DEBUG sh adb shell fits on off cli link call log start opens seen tap shot screen'.split()
globals().update({n: getattr(c, n) for n in from_c})
GOOGLE = PORT + 100; ADDRESS = 'pretend:' + 'A' * 40
REAL = os.environ.pop('FIREBASE_KEY', None)
serial = f"emulator-{5600 + 2 * int(os.environ.get('LUNOKOD_COPY', 0))}"

def shade():
    """What stands there: tag -> (channel, title, text)."""
    out = {}
    for r in shell('dumpsys notification --noredact').split('NotificationRecord(')[1:]:
        head = r[:r.find('\n')]
        if f'pkg={APP} ' not in head: continue
        get = lambda k: (re.search(r'android\.' + k + r'=String \((.*?)\)\n', r, re.S) or ['', ''])[1]
        tag = re.search(r' tag=(\S+)', head)[1]
        if tag != 'null' and tag not in out and 'ranker_group' not in tag: out[tag] = (re.search(r'channel=(\w+)', r)[1], get('title'), get('text'))
    return out
def has(title, words, channel): return [t for t, n in shade().items() if n[0] == channel and title in n[1] and words in n[2]]
def answer(text, b='a', **more): call(b, dict(LUNOKOD_SEND_TEXT='<<<[{"say":%s}]>>>' % json.dumps(text, ensure_ascii=False), **more))
def state(b, change=None):
    p = f'{S}/{b}/state/devices.json'; d = json.load(open(p))
    if change: change([x for x in d if x.get('kind') == 'android'][-1]); json.dump(d, open(p, 'w')) # TestSend's phones come after it
    return d
def device(b='a'): return [d for d in state(b) if d.get('kind') == 'android'][-1] # the ones before are of earlier runs
def pretend():
    c.running['google'] = subprocess.Popen(['python3', here + '/fake-google.py', S + '/google', str(GOOGLE), serial, os.environ.get('ADB', os.path.expanduser('~/Library/Android/sdk/platform-tools/adb'))])
    fits('the pretend Google is there', lambda: os.path.exists(S + '/google/account.json') and os.path.getsize(S + '/google/account.json'))
    os.environ.update(GOOGLE_PUSH_KEY=base64.b64encode(open(S + '/google/account.json', 'rb').read()).decode(), GOOGLE_PUSH_HOST=f'http://127.0.0.1:{GOOGLE}')
def ended(): shell('input keyevent HOME'); fits('the app is ended', lambda: shell(f'am kill {APP}') is not None and not shell(f'pidof {APP}', quiet=True).strip())
def main():
    adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}'); shell(f'pm clear {APP}'); time.sleep(3); adb('logcat', '-c'); shell('settings put system accelerometer_rotation 0')
    shell('input keyevent KEYCODE_WAKEUP'); shell('wm dismiss-keyguard') # an earlier run has turned the lock screen on
    shell('locksettings set-disabled false', quiet=True); shell('cmd notification set_dnd off', quiet=True)
    for b in 'ab': shutil.rmtree(f'{S}/{b}', ignore_errors=True) # an earlier run's devices have the same address
    for d in ('a/state', 'b/state', 'data', 'bin', 'google'): os.makedirs(f'{S}/{d}', exist_ok=True)
    for f in ('google.log', 'account.json'):
        if os.path.exists(f'{S}/google/{f}'): os.remove(f'{S}/google/{f}')
    shutil.copy(here + '/claude-mock.py', S + '/bin/claude'); os.chmod(S + '/bin/claude', 0o755)
    sh('python3', here + '/stage-two.py', S)
    for b, name in (('a', 'MacBook Pro'), ('b', 'base')): json.dump(dict(relay=f'ws://127.0.0.1:{PORT}', projects_dir=f'{S}/{b}/projects', mac_name=name), open(f'{S}/{b}/config.json', 'w'))
    if REAL: os.environ['GOOGLE_PUSH_KEY'] = base64.b64encode(REAL.encode()).decode()
    else: pretend()
    on('relay'); os.environ.pop('GOOGLE_PUSH_KEY'); time.sleep(0.5); on('a'); on('b')
    run = lambda: start(*DEBUG[1:], *(() if REAL else ('--es pushAddress ' + ADDRESS,)))

    run(); fits('the first page', lambda: seen('Scan the code'))
    opens(link('b')); tap('Connect'); fits('tied to the second computer', lambda: seen('base', 'backups'), 30)
    opens(link('a')); tap('Connect'); fits('tied to the first', lambda: seen('MacBook Pro', 'city-bike'), 30)
    if int(shell('getprop ro.build.version.sdk')) >= 33: # before that they're allowed from the start
        fits('asked about notifications, with why', lambda: seen('Notifications', 'when an answer is ready')); shot('ask')
        assert not device().get('push_token'), 'an address before they were allowed'
        tap('Allow'); time.sleep(1); shot('ask-system'); tap('Allow')
        fits('the question is gone', lambda: not seen('when an answer is ready'))
    fits('the computer has the address', lambda: (len(device().get('push_token') or '') > 100 if REAL else device().get('push_token') == ADDRESS) and device()['push_kind'] == 'google', 60)

    shell('input keyevent HOME'); time.sleep(1)
    answer('Для города подойдёт гибрид.')
    first = fits('off the screen: an answer comes, decrypted, among the done', lambda: has('city-bike', 'гибрид', 'done'))
    answer('Или складной.')
    fits('the next one stands in its place', lambda: has('city-bike', 'складной', 'done') == first and not has('city-bike', 'гибрид', 'done'))
    ended(); shell('input keyevent KEYCODE_SLEEP'); time.sleep(1)
    answer('Какой цвет взять?\n\n- → Красный\n- → Синий')
    fits('the app ended, the phone asleep: a question comes, loud', lambda: has('city-bike', 'Какой цвет', 'questions'), 30)
    shell('input keyevent KEYCODE_WAKEUP'); time.sleep(1.5); shot('locked'); shell('wm dismiss-keyguard'); time.sleep(1)
    cli('b', 'push-test', 'The disk is nearly full'); fits('from the other computer, which names itself', lambda: has('Lunokod', 'disk is nearly', 'questions'))
    shell('cmd statusbar expand-notifications'); time.sleep(1.5); shot('shade')
    rest(run)
    if not REAL: strange(run)
    assert not re.search(r'FATAL|AndroidRuntime.*' + APP, adb('logcat', '-d', '-s', 'AndroidRuntime:E')), 'it crashed'
    print('all is well')

def rest(run):
    tap('The disk is nearly full'); fits('a tap goes over to the computer it came from', lambda: seen('base', 'backups')); shot('tapped')
    fits('and the tapped one is gone', lambda: not has('Lunokod', 'disk is nearly', 'questions'))
    # To the page, and nothing about it while it's on the screen
    shell('input keyevent HOME'); time.sleep(1); answer('Взял гибрид.'); fits('an answer again', lambda: has('city-bike', 'Взял гибрид', 'done'))
    shell('cmd statusbar expand-notifications'); time.sleep(1.5); tap('Взял гибрид.')
    fits("a tap opens the chat's page, on its computer", lambda: seen('city-bike') and not seen('Projects') and not seen('backups')); shot('page'); time.sleep(1)
    answer('Доставят в среду.'); time.sleep(4); assert not has('city-bike', 'Доставят', 'done'), 'a note about the chat on the screen'
    fits('about the chat on the screen nothing comes', lambda: True)
    shell('input keyevent HOME'); time.sleep(1.5); answer('Или в четверг.'); fits('off the screen it does again', lambda: has('city-bike', 'в четверг', 'done'))
    run(); shell('input keyevent BACK'); fits('back from the page leads to the list', lambda: seen('MacBook Pro', 'Projects'))
    shell('input keyevent HOME')
    if REAL:
        time.sleep(1); shell('dumpsys battery unplug'); shell('input keyevent KEYCODE_SLEEP'); shell('dumpsys deviceidle force-idle')
        try: answer('Какой замок?\n\n- → Цепь\n- → Скоба'); fits('in deep sleep (Doze): a question comes', lambda: has('city-bike', 'Какой замок', 'questions'), 30)
        finally: shell('dumpsys deviceidle unforce'); shell('dumpsys battery reset'); shell('input keyevent KEYCODE_WAKEUP')
def strange(run):
    # Not for this phone's key
    was = open(f'{S}/a/state/devices.json').read()
    state('a', lambda d: d.update(key=base64.b64encode(b'\x09' + os.urandom(31)).decode()))
    cli('a', 'push-test', 'Never seen'); open(f'{S}/a/state/devices.json', 'w').write(was)
    fits("one that can't be opened says so much", lambda: has('Lunokod', 'New message', 'questions') and not has('', 'Never seen', 'questions'))
    # Late ones: how they're counted is in NotesTest; here the two that were, and what's said then
    ended(); now = int(time.time() * 1000)
    shell(f'''run-as {APP} sed -i '/name=.late./d; s|</map>|<string name="late">300,400;{now - 26 * 3600_000},{now - 5 * 3600_000};0</string></map>|' shared_prefs/notifications.xml''')
    run(); fits('the second late one within a week: how to mend it', lambda: seen('Notifications come late')); shot('late'); tap('OK'); fits('read, it goes', lambda: not seen('Notifications come late'))
    # The address is dead
    shell('input keyevent HOME'); time.sleep(1); state('a', lambda d: d.update(push_token='dead' + 'A' * 40)) # on the screen it would tell the living one again
    assert 'UNREGISTERED' in sh(S + '/lunokod', 'push-test', 'x', env=c.env('a'), quiet=True)

if __name__ == '__main__':
    try: main()
    finally:
        for b in list(c.running): off(b)
        shell('cmd statusbar collapse', quiet=True)
