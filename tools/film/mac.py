"""The shots on the computer (docs/film.md): a clean virtual Mac (tools/vm.sh, docs/vm.md) in the film's language, seen and clicked over VNC, never this Mac's own screen.
A step: click = what's written or "x,y"; wait; type; key; drag = ["x,y", "x,y"]; sh = a command in it; digits = true reads the nine digits off the screen; sweep = true takes macOS's own notice away;
phone = steps for the phone (FilmHand), at the same time; mark, sleep beside any. All in pixels of 2880x1800."""
import json, os, re, shutil, signal, subprocess, time

from shoot import LANG, LOCALE, SPEAKS, Phone, Stage, filled, finish, notes, root, run, say, until

VM = root + '/tools/vm.sh'; RUN = os.path.expanduser('~/.hegemon/vm/run')
RELAY, FILES = 18480, 18481 # tools/vm/world.sh
APP = '/Applications/Hegemon.app'


def ssh(cmd, check=True): return run(VM, 'ssh', cmd, check=check)
def screen(*a, check=True): return run(VM, 'screen', *a, check=check)


class Mac:
    """The virtual one: the one that's on, or a new one, ended afterwards."""
    def __init__(self):
        self.p = None; self.ways = []
        # Asked more than once if there is one: a new one would wait for it to be ended.
        there = lambda: run(VM, 'ssh', 'echo in', check=False).strip() == 'in'
        if not there() and not (os.path.exists(RUN + '/screen') and any(time.sleep(3) or there() for _ in range(5))):
            say('the virtual Mac is starting')
            self.log = open('/tmp/hegemon-film-vm.log', 'w')
            self.p = subprocess.Popen(['hegemon', 'make', '--memory', '6G', '--', VM, 'up'] if os.environ.get('HEGEMON_CHAT') else [VM, 'up'], env={**os.environ, 'HEGEMON_VM_UNSIGNED': '1'}, stdout=self.log, stderr=subprocess.STDOUT)
            until(lambda: 'on: tools/vm.sh' in open('/tmp/hegemon-film-vm.log').read() or self.p.poll() is not None, 1800, 'the virtual Mac does not start')
        if ssh('cat ~/.film 2>/dev/null', check=False).strip() != 'ready ' + LANG: self.dress()

    def dress(self):
        """In the film's language, dark, with a name that's nobody's, and nothing on the desktop."""
        ssh(f"""defaults write -g AppleLanguages '("{LOCALE.replace('_', '-')}")'; defaults write -g AppleLocale {LOCALE}; defaults write -g AppleInterfaceStyle Dark
sudo scutil --set ComputerName MacBook; sudo scutil --set LocalHostName MacBook
defaults write com.apple.WindowManager StandardHideWidgets -bool true; defaults write com.apple.WindowManager StageManagerHideWidgets -bool true
defaults write com.apple.finder ShowHardDrivesOnDesktop -bool false; defaults write com.apple.finder CreateDesktop -bool false
defaults write com.apple.dock persistent-apps -array; defaults write com.apple.dock show-recents -bool false; defaults write com.apple.dock tilesize -int 56
mkdir -p ~/.local/bin ~/.config/hegemon; echo ready {LANG} > ~/.film""")
        with_app = root + '/ios/build/mac/Build/Products/Debug-maccatalyst/Hegemon.app'
        if not os.path.exists(with_app): raise SystemExit('build the app for the Mac first: docs/film.md, Before the first time')
        run(VM, 'put', with_app, '/Applications')
        ssh(f'''defaults write com.apple.dock persistent-apps -array-add '<dict><key>tile-data</key><dict><key>file-data</key><dict><key>_CFURLString</key><string>{APP}</string><key>_CFURLStringType</key><integer>0</integer></dict></dict></dict>' ''')
        run(VM, 'reboot')
        time.sleep(8)

    def anew(self):
        """As if the app had never been there."""
        ssh('''setopt nonomatch; osascript -e 'quit app id "ai.semenov.hegemon"' 2>/dev/null; pkill -x Hegemon; launchctl bootout gui/$(id -u)/ai.semenov.hegemon 2>/dev/null; pkill -x hegemon; killall usernoted NotificationCenter
rm -rf ~/.local/bin ~/Library/LaunchAgents/ai.semenov.hegemon.plist ~/Library/Application\\ Support/*egemon* ~/Library/Logs/hegemon* ~/.config/hegemon ~/Dev ~/Library/Saved\\ Application\\ State/{ai.semenov.hegemon,com.apple.finder}*; defaults write com.apple.finder NSQuitAlwaysKeepsWindows -bool false; killall -9 Finder
defaults delete ai.semenov.hegemon 2>/dev/null; mkdir -p ~/.local/bin ~/.config/hegemon; true''', check=False)
        time.sleep(3)
        for _ in range(2): screen('key', 'cmd+w'); time.sleep(.5) # Finder comes back with a window

    def sweep(self):
        """macOS's own notice, that something runs in the background, off the screen: it comes a moment after the app has begun, or not at all."""
        end = time.time() + 14
        while time.time() < end:
            for l in screen('texts').splitlines():
                at, words = l.split('\t', 1); x, y = map(int, at.split(','))
                if x > 2000 and y < 320 and re.search('Фоновая|фоновом|Объекты', words): screen('drag', f'2300,{y}', f'2870,{y}'); time.sleep(2); return
            time.sleep(1)

    def way(self, port):
        """The stage's relay at the same address in there."""
        ip = run(VM, 'ssh', "ipconfig getifaddr en0").strip()
        p = subprocess.Popen(['ssh', '-i', RUN + '/key', '-o', 'IdentitiesOnly=yes', '-o', 'StrictHostKeyChecking=no', '-o', 'UserKnownHostsFile=/dev/null', '-o', 'LogLevel=ERROR', '-o', 'ExitOnForwardFailure=yes', '-N', '-R', f'{port}:127.0.0.1:{port}', 'admin@' + ip])
        self.ways.append(p); time.sleep(2)

    def record(self, to):
        p = subprocess.Popen([os.path.expanduser('~/.hegemon/vm/bin/screen'), open(RUN + '/screen').read().strip(), 'record', to], stdout=subprocess.PIPE, text=True)
        return p, float(p.stdout.readline())

    def end(self):
        for p in self.ways: p.terminate()
        if self.p: run(VM, 'down', check=False); self.p.wait(120)


def act(mac, steps, tmp, phone, stage, starts):
    """Does the steps; returns the notes, as the phone's hand writes them."""
    said, words = [], {}
    def note(**n): said.append({'t': time.time(), **n})
    for s in steps:
        s = filled(s, words); mark = dict(mark=s['mark']) if 'mark' in s else {}
        if 'click' in s:
            at = s['click'] if re.fullmatch(r'\d+,\d+', s['click']) else screen('where', s['click'], s.get('for', 30), check=not s.get('maybe')).split('\t')[0]
            if not at.strip(): continue
            x, y = map(int, at.split(',')); x += s.get('dx', 0); y += s.get('dy', 0)
            note(do='tap', x=x / 2880, y=y / 1800, **mark); time.sleep(.5); screen('click', f'{x},{y}')
        elif 'wait' in s: screen('wait', s['wait'], s.get('for', 30)); note(do='seen', **mark)
        elif 'type' in s: note(do='type', **mark); screen('type', s['type'])
        elif 'key' in s: note(do='key', **mark); screen('key', s['key'])
        elif 'drag' in s: note(do='drag', **mark); screen('drag', *s['drag'])
        elif 'sh' in s: note(do='sh', **mark); ssh(s['sh'])
        elif 'digits' in s:
            words['digits'] = until(lambda: (m := re.search(r'\b(\d{3})\s?(\d{3})\s?(\d{3})\b', screen('texts'))) and ''.join(m.groups()), 30, 'no digits on the screen'); note(do='seen', **mark)
        elif 'sweep' in s: mac.sweep()
        elif 'phone' in s:
            rec, starts['phone'] = phone.record(tmp + '/phone.mp4')
            try: r = phone.act(s['phone'], tmp).wait(600)
            finally: rec.send_signal(signal.SIGINT); rec.wait(60)
            there = notes(tmp); said.extend(dict(n, of='phone') for n in there)
            if r or there[-1]['do'] != 'end': raise SystemExit(f'the phone broke off, see {tmp}: {there[-1:]}')
        elif mark: note(do='mark', **mark)
        if 'sleep' in s: time.sleep(s['sleep'])
    return said


def shoot(takes, F, port, key, phones):
    mac = Mac()
    try:
        for name, t in takes.items():
            if t.get('with_phone'): phones()
            say(f'shooting {name}, on the virtual Mac')
            tmp = f'{F}/takes/{name}.new'; shutil.rmtree(tmp, ignore_errors=True); os.makedirs(tmp)
            mac.anew(); stage = phone = None
            try:
                # Not -directAsked: the direct way to a computer in the same network needs macOS's leave, and without it the app says it's offline.
                app = f'open {APP} --args ' + ' '.join(f"'{x}'" for x in SPEAKS[:4])
                if t.get('with_phone'): phone = Phone(); phone.fresh()
                if t['begins'] == 'install': # the app alone; what it installs is from the virtual Mac's own relay
                    # The stand-in agent waits in ~ until a step puts it in place. A git, by name only: without one the app offers to install it.
                    run(VM, 'put', root + '/tools/vm/claude.pl', '.')
                    ssh(f"""D=/Library/Developer/CommandLineTools; sudo mkdir -p $D/usr/bin $D/usr/lib; sudo touch $D/usr/lib/libxcrun.dylib $D/usr/bin/xcrun; printf '#!/bin/sh\\necho git version 2.50.1\\n' | sudo tee $D/usr/bin/git >/dev/null; sudo chmod +x $D/usr/bin/*; sudo xcode-select -s $D; echo '{{"relay": "ws://127.0.0.1:{RELAY}"}}' > ~/.config/hegemon/config.json""")
                    app += f" -relay ws://127.0.0.1:{RELAY} -installFrom http://127.0.0.1:{RELAY}"
                else:
                    stage = Stage(port, t.get('world', 'new')); mac.way(port); app += f" -relay ws://127.0.0.1:{port}"
                    ssh(app + f" -pairLink '{stage.link()[0]}'"); screen('wait', 'Входящие', 60); mac.sweep()
                    if t.get('whole'): screen('double', '1700,100'); time.sleep(2); screen('drag', '637,600', '637,1150'); time.sleep(1) # the window over the whole screen, the list down to its projects
                before = filled(t.get('before', []), dict(app=app, port=str(port)))
                starts = {}; act(mac, before, tmp, phone, stage, starts)
                rec, starts['screen'] = mac.record(tmp + '/screen.mp4')
                try: said = act(mac, filled(t['step'], dict(app=app, port=str(port))), tmp, phone, stage, starts)
                finally: rec.send_signal(signal.SIGINT); rec.wait(60)
                finish(tmp, F, name, starts, said, key(name))
            except SystemExit: screen('shot', tmp + '/broke.png', check=False); raise
            finally:
                for p in mac.ways: p.terminate()
                mac.ways.clear()
                if stage: stage.end()
    finally: mac.end()
