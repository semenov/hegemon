"""The shots of the film (docs/film.md): each take is a recording of the real app, on a stage made anew for it (tools/film/stage.py), and the
moments of its steps. takes/<name>.toml says what is pressed; ~/.hegemon/film/takes/<name>/ gets screen.mp4 (and phone.mp4), marks.json.
Marks are seconds from the beginning of the recording. A touch is kept with its place in shares of the screen: the picture draws it."""
import json, os, plistlib, re, shutil, signal, subprocess, sys, time, tomllib
from concurrent.futures import ThreadPoolExecutor, wait

here = os.path.dirname(os.path.abspath(__file__)); root = os.path.dirname(os.path.dirname(here))
APP = 'ai.semenov.hegemon'; RUNNER = APP + '.uitests.xctrunner'
say = lambda *x: print(*x, flush=True)
film = tomllib.load(open(here + '/film.toml', 'rb')); LANG, LOCALE = film.get('language', 'ru'), film.get('locale', 'ru_RU')


def run(*a, check=True, **k):
    r = subprocess.run([str(x) for x in a], capture_output=True, text=True, **k)
    if check and r.returncode: raise SystemExit(f'{" ".join(map(str, a))[:300]}\n{(r.stdout + r.stderr)[-3000:]}')
    return r.stdout


def until(what, seconds, why):
    end = time.time() + seconds
    while time.time() < end:
        if x := what(): return x
        time.sleep(.3)
    raise SystemExit(f'{why} in {seconds} s')


class Stage:
    """The made-up computer, made anew."""
    def __init__(self, port, world='new'):
        self.dir = f'/tmp/hegemon-film-{port}'; self.port = port
        run('python3', here + '/stage.py', 'make', self.dir, world)
        self.p = subprocess.Popen(['python3', '-u', here + '/stage.py', 'serve', self.dir, str(port)], stdout=open(self.dir + '/stage.log', 'w'), stderr=subprocess.STDOUT, start_new_session=True)
        log = self.dir + '/serve.log'
        until(lambda: self.p.poll() is None and os.path.exists(log) and 'relay: connected' in open(log).read(), 180, 'the stage does not start')

    def link(self):
        out = run('python3', here + '/stage.py', 'link', self.dir)
        return re.search(r'hegemon://\S+', out)[0], re.search(r'\d{3} \d{3} \d{3}', out)[0].replace(' ', '')

    def end(self, keep=False):
        self.p.terminate(); self.p.wait(40)
        if not keep: shutil.rmtree(self.dir, ignore_errors=True)


class Phone:
    """The simulator of this copy (tools/sim.sh) and the hand on it, ios/HegemonUITests/FilmHand.swift."""
    used = None

    def __init__(self):
        self.app = root + '/ios/build/sim/Build/Products/Debug-iphonesimulator/Hegemon.app'
        if not os.path.exists(self.app): raise SystemExit('build the app first: docs/film.md, Before the first time')
        self.id = run(root + '/tools/sim.sh').split()[-1]; self.home(LOCALE.replace('_', '-'), LOCALE); Phone.used = self
        run('xcrun', 'simctl', 'status_bar', self.id, 'override', '--time', '9:41', '--batteryState', 'charged', '--batteryLevel', '100', '--wifiBars', '3', '--cellularBars', '4', '--operatorName', '')
        run('xcrun', 'simctl', 'ui', self.id, 'appearance', 'dark')

    def home(self, language, locale, ours=True):
        """The home screen in the film's language, on one page, without the test's own icon: that one goes into the folder. SpringBoard reads it as the simulator starts."""
        lib = os.path.expanduser(f'~/Library/Developer/CoreSimulator/Devices/{self.id}/data/Library'); icons = lib + '/SpringBoard/IconState.plist'; own = lib + '/Preferences/.GlobalPreferences.plist'
        prefs = plistlib.load(open(own, 'rb')); state = plistlib.load(open(icons, 'rb')); there = [i for l in state['iconLists'] for i in l]
        folder = next((i for i in there if isinstance(i, dict) and i.get('listType') == 'folder'), None)
        if prefs['AppleLanguages'][0] == language and prefs.get('AppleLocale') == locale and (not ours or len(state['iconLists']) == 1 and RUNNER not in there): return
        run('xcrun', 'simctl', 'shutdown', self.id)
        prefs['AppleLanguages'] = [language, *[l for l in prefs['AppleLanguages'] if l != language]]; prefs['AppleLocale'] = locale; plistlib.dump(prefs, open(own, 'wb'), fmt=plistlib.FMT_BINARY)
        if folder and ours:
            folder['iconLists'] = [[*[i for i in folder['iconLists'][0] if i != RUNNER], RUNNER]]
            state['iconLists'] = [[i for i in there if isinstance(i, str) and i not in (RUNNER, APP, 'film.city')] + [folder]]; state['listUniqueIdentifiers'] = state['listUniqueIdentifiers'][:1]
            plistlib.dump(state, open(icons, 'wb'), fmt=plistlib.FMT_BINARY)
        run(root + '/tools/sim.sh')

    def leave(self): self.home('en-US', 'en_US@rg=rszzzz', False) # as other work expects it: tests press "Allow"

    def fresh(self):
        [run('xcrun', 'simctl', 'uninstall', self.id, x, check=False) for x in (APP, 'film.city')]; run('xcrun', 'simctl', 'install', self.id, self.app)

    def record(self, to):
        p = subprocess.Popen(['xcrun', 'simctl', 'io', self.id, 'recordVideo', '--codec', 'h264', '--force', to], stderr=subprocess.PIPE, text=True)
        for l in p.stderr:
            if 'Recording started' in l: break
        else: raise SystemExit('the simulator records nothing')
        # The recording's own clock may begin seconds later than it says: a flash of light at a known moment tells how much (finish).
        began = time.time(); ui = lambda how: run('xcrun', 'simctl', 'ui', self.id, 'appearance', how)
        run('xcrun', 'simctl', 'launch', self.id, 'com.apple.Preferences'); time.sleep(4); ui('light'); open(to[:-4] + '.flash', 'w').write(str(time.time())); time.sleep(1.5); ui('dark'); time.sleep(.5)
        run('xcrun', 'simctl', 'terminate', self.id, 'com.apple.Preferences') # or the app says "back to Settings" above
        return p, began

    def act(self, steps, d):
        json.dump(steps, open(d + '/steps.json', 'w'), ensure_ascii=False)
        tests = next(root + '/ios/build/sim/Build/Products/' + f for f in os.listdir(root + '/ios/build/sim/Build/Products') if f.endswith('.xctestrun'))
        env = {**os.environ, 'TEST_RUNNER_FILM_STEPS': d + '/steps.json', 'TEST_RUNNER_FILM_LOG': d + '/log.jsonl'}
        return subprocess.Popen(['xcodebuild', 'test-without-building', '-xctestrun', tests, '-destination', 'id=' + self.id, '-only-testing:HegemonUITests/FilmHand', '-resultBundlePath', d + '/run.xcresult'],
                                env=env, stdout=open(d + '/test.log', 'w'), stderr=subprocess.STDOUT)


def flash(video):
    """When the screen turned light, in the recording's own seconds."""
    raw = subprocess.run(['ffmpeg', '-v', 'error', '-t', '20', '-i', video, '-vf', 'scale=16:16,format=gray', '-f', 'rawvideo', '-'], capture_output=True).stdout
    light = [sum(raw[i:i + 256]) / 256 for i in range(0, len(raw), 256)]
    for i in range(1, len(light)):
        if light[i] > 150 and light[max(0, i - 6)] < 90: return i / 30 - 0.4 # it's a fade, measured
    raise SystemExit(f'no flash in {video}')


class Lost(Exception): """The simulator didn't record all of it: once more."""


def astray(video, touches, begin):
    """How far the notes are from the recording, in seconds, and whether what's shown is all there. After the flash it may lose whole seconds (14 or 15, as the app
    is started): a touch is followed at once by a change on the screen, so that shift is right at which most of them are. If the first touches after `begin`, the
    take's first mark, are at it too, the seconds went before what's shown. If not, the take is done again."""
    n = 24 * 52; raw = subprocess.run(['ffmpeg', '-v', 'error', '-i', video, '-vf', 'fps=20,scale=24:52,format=gray', '-f', 'rawvideo', '-'], capture_output=True).stdout
    much = [sum(abs(a - b) for a, b in zip(raw[i - n:i], raw[i:i + n])) / n > 1.2 for i in range(n, len(raw), n)]
    begins = {i for i, x in enumerate(much) if x and not any(much[max(0, i - 4):i])}
    def fit(by): return sum(any(round((t + by) * 20) + d in begins for d in range(1, 9)) for t in touches)
    shifts = [i / 20 for i in range(-600, 101)]; best = max(map(fit, shifts)); good = [x for x in shifts if fit(x) == best]
    at = good[len(good) // 2]; ok = best >= 3 and best >= 1.4 * max(fit(x) for x in shifts if abs(x - at) > 1)
    say(f'  touches seen on the recording: {best} of {len(touches)}, {at:+.2f} s' + ('' if ok else ', not used'))
    if not ok or abs(at) <= .3: return 0.0, True
    return at, sum(any(round((t + at) * 20) + d in begins for d in range(-4, 13)) for t in [t for t in touches if t >= begin][:3]) >= 2


def notes(d): return [json.loads(l) for l in open(d + '/log.jsonl') if l.strip()] if os.path.exists(d + '/log.jsonl') else []


SPEAKS = ['-AppleLanguages', f'({LANG})', '-AppleLocale', LOCALE, '-directAsked', 'YES']


def paired(link):
    """The app tied to the stage, past its first questions: the beginning of a take, before what's shown."""
    return [dict(launch=SPEAKS + ['-pairLink', link]), dict(tap='Разрешить', whole=True, maybe=True, **{'for': 12}), dict(tap='launch.done', maybe=True, **{'for': 5}),
            dict(launch=SPEAKS), dict(wait='list.settings', **{'for': 40}), dict(sleep=3)]


def filled(x, by):
    if isinstance(x, str):
        for k, v in by.items(): x = x.replace('${' + k + '}', v)
        return x
    if isinstance(x, list): return [filled(i, by) for i in x]
    if isinstance(x, dict): return {k: filled(v, by) for k, v in x.items()}
    return x


def finish(tmp, F, name, starts, all, key):
    """Marks and touches from the notes, then the take takes its place, whole."""
    size = {}
    for of in starts:
        # Recorded only as something moves: made even, or a cut would begin with the next change and not with what stood there.
        run('ffmpeg', '-y', '-v', 'error', '-i', f'{tmp}/{of}.mp4', '-vf', 'fps=30,format=yuv420p', '-c:v', 'h264_videotoolbox', '-b:v', '16M', '-g', '30', '-an', f'{tmp}/{of}.even.mp4')
        os.replace(f'{tmp}/{of}.even.mp4', f'{tmp}/{of}.mp4')
        w, h = run('ffprobe', '-v', 'error', '-select_streams', 'v', '-show_entries', 'stream=width,height', '-of', 'csv=p=0', f'{tmp}/{of}.mp4').strip().split(',')[:2]; size[of] = [int(w), int(h)]
        if os.path.exists(f'{tmp}/{of}.flash'): starts[of] = float(open(f'{tmp}/{of}.flash').read()) - flash(f'{tmp}/{of}.mp4')
        if hits := [n['t'] - starts[of] for n in all if n['do'] == 'tap' and n.get('of', 'screen') == of] if os.path.exists(f'{tmp}/{of}.flash') else []:
            by, there = astray(f'{tmp}/{of}.mp4', hits, min([n['t'] for n in all if 'mark' in n and n.get('of', 'screen') == of], default=0) - starts[of])
            if not there: raise Lost(f'{name}: the recording lost {-by:.0f} s')
            starts[of] -= by
    marks, touches = {}, []
    for n in all:
        of = n.get('of', 'screen'); t = round(n['t'] - starts[of], 3)
        if 'mark' in n: marks[n['mark']] = t
        if n['do'] in ('tap', 'swipe') and 'x' in n: touches.append(dict(t=t, of=of, **{k: round(n[k], 4) for k in ('x', 'y', 'dx', 'dy') if k in n}))
    json.dump(dict(marks=marks, touches=touches, size=size), open(tmp + '/marks.json', 'w'), ensure_ascii=False, indent=1)
    open(tmp + '/key', 'w').write(key); open(tmp + '/id', 'w').write(str(time.time()))
    to = f'{F}/takes/{name}'; shutil.rmtree(to, ignore_errors=True); os.rename(tmp, to)
    say(f'  {name}: ' + ', '.join(f'{k} {v:.1f}' for k, v in marks.items()))


def phone_take(name, t, F, port, key):
    tmp = f'{F}/takes/{name}.new'; shutil.rmtree(tmp, ignore_errors=True); os.makedirs(tmp)
    phone = Phone(); os.environ['FILM_PHONE'] = phone.id; stage = Stage(port, t.get('world', 'new')); bad = True
    try:
        phone.fresh(); link, digits = stage.link()
        steps = (paired(link) if t.get('begins', 'paired') == 'paired' else []) + filled(t['step'], dict(digits=digits, stage=stage.dir))
        rec, start = phone.record(tmp + '/screen.mp4')
        try: r = phone.act(steps, tmp).wait(900)
        finally: rec.send_signal(signal.SIGINT); rec.wait(60)
        all = notes(tmp)
        if r or not all or all[-1]['do'] != 'end':
            words = [l for l in open(tmp + '/test.log') if 'error:' in l]
            raise SystemExit(f'take {name} broke off, see {tmp}: ' + (words[0][:600] if words else str(all[-1:])))
        shutil.rmtree(tmp + '/run.xcresult', ignore_errors=True)
        finish(tmp, F, name, dict(screen=start), all, key); bad = False
    finally:
        if bad: # what the stage came to, to look at
            subprocess.run(['cp', '-R', stage.dir + '/state/tasks', stage.dir + '/serve.log', stage.dir + '/agent.json.heard', tmp], capture_output=True)
        stage.end()


def page_take(name, t, F, key):
    """The game itself, wide: drawn picture by picture (page.mjs), not recorded."""
    tmp = f'{F}/takes/{name}.new'; shutil.rmtree(tmp, ignore_errors=True); os.makedirs(tmp)
    run('node', here + '/page.mjs', F + '/node', json.dumps(dict(page=f"{here}/{t['page']}", size=t['size'], seconds=t['seconds'], touches=t['touches'], style=t.get('style', ''), out=tmp + '/screen.mp4')))
    kept(name, tmp, F, dict(begin=0, end=t['seconds']) | t.get('marks', {}), t['size'], key)


def watch_take(name, t, F, key):
    """The game on a watch: a simulator made for it and deleted after."""
    tmp = f'{F}/takes/{name}.new'; shutil.rmtree(tmp, ignore_errors=True); os.makedirs(tmp)
    id = run('xcrun', 'simctl', 'create', 'Hegemon film watch', 'com.apple.CoreSimulator.SimDeviceType.Apple-Watch-Series-10-46mm', re.findall(r'com.apple.CoreSimulator.SimRuntime.watchOS\S+', run('xcrun', 'simctl', 'list', 'runtimes', 'available'))[-1]).strip()
    try:
        run(*(['hegemon', 'heavy', '--memory', '3G', '--'] if os.environ.get('HEGEMON_CHAT') else []), 'xcrun', 'simctl', 'bootstatus', id, '-b')
        run('xcrun', 'simctl', 'install', id, F + '/app/CityWatch.app')
        run('xcrun', 'simctl', 'launch', id, 'film.city.watch'); time.sleep(8); run('xcrun', 'simctl', 'terminate', id, 'film.city.watch') # the first launch is slow
        rec = subprocess.Popen(['xcrun', 'simctl', 'io', id, 'recordVideo', '--codec', 'h264', '--force', tmp + '/raw.mp4'], stderr=subprocess.PIPE, text=True)
        for l in rec.stderr:
            if 'Recording started' in l: break
        run('xcrun', 'simctl', 'launch', id, 'film.city.watch'); time.sleep(t['seconds']); rec.send_signal(signal.SIGINT); rec.wait(60)
        run('ffmpeg', '-y', '-v', 'error', '-i', tmp + '/raw.mp4', '-vf', 'fps=30,format=yuv420p', '-c:v', 'h264_videotoolbox', '-b:v', '8M', '-an', tmp + '/screen.mp4')
    finally: run('xcrun', 'simctl', 'shutdown', id, check=False); run('xcrun', 'simctl', 'delete', id, check=False)
    kept(name, tmp, F, dict(begin=0, end=t['seconds']) | t.get('marks', {}), [416, 496], key)


def kept(name, tmp, F, marks, size, key):
    json.dump(dict(marks=marks, touches=[], size=dict(screen=size)), open(tmp + '/marks.json', 'w')); open(tmp + '/key', 'w').write(key); open(tmp + '/id', 'w').write(str(time.time()))
    to = f'{F}/takes/{name}'; shutil.rmtree(to, ignore_errors=True); os.rename(tmp, to)


def shoot(names, F, port, key):
    run('bash', here + '/city/build.sh', F + '/app')
    os.makedirs(F + '/takes', exist_ok=True)
    takes = {n: tomllib.load(open(f'{here}/takes/{n}.toml', 'rb')) for n in names}
    def phones():
        for n, t in takes.items():
            if t['on'] == 'page': say(f'drawing {n}'); page_take(n, t, F, key(n))
            if t['on'] == 'watch': say(f'shooting {n}, on the watch'); watch_take(n, t, F, key(n))
            if t['on'] == 'phone':
                for again in (2, 1, 0):
                    say(f'shooting {n}, on the phone')
                    try: phone_take(n, t, F, port, key(n)); break
                    except Lost as e:
                        say(f'  {e}')
                        if not again: raise SystemExit(f'take {n}: three times seconds are lost')
    # Both at once, each with a stage of its own; what needs the two together goes last.
    with ThreadPoolExecutor(1) as one:
      try:
        there = one.submit(phones)
        if mac := dict(sorted(((n, t) for n, t in takes.items() if t['on'] == 'mac'), key=lambda x: x[1].get('with_phone', False))):
            import mac as m; m.shoot(mac, F, port + 1, key, there.result)
        there.result()
      finally:
        wait([there])
        if Phone.used: Phone.used.leave()
