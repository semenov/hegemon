#!/usr/bin/env python3
"""Every page of the Android app at the sizes and letters a phone may have, on this copy's emulator (docs/android-cases.md): pictures on one sheet for each,
and what a script can see by itself: a text or a button that's outside the screen, a button smaller than a finger.
  tools/android.sh run [29] && tools/android-sizes.py <dir with relayd, hegemon and client.test> <port> [narrow large wide fold tablet ...]
A minute for each size; without names all of them. The sheets are <dir>/sheets/<size>-<n>.png."""
import importlib.util, json, os, shutil, subprocess, sys, time
sys.dont_write_bytecode = True
for k in ('HEGEMON_CHAT', 'HEGEMON_TASK'): os.environ.pop(k, None)
from android_check import *
import android_check
def of(file): m = importlib.util.module_from_spec(spec := importlib.util.spec_from_file_location(file.replace('-', '_'), f'{here}/{file}.py')); spec.loader.exec_module(m); return m
more = of('android-more')
# pixels, dots to an inch, letters, language, on its side
SIZES = dict(narrow=('720x1280', 360, 1.0, 'en', 0), large=('720x1280', 360, 2.0, 'ru', 0), large_en=('720x1280', 360, 2.0, 'en', 0), usual=('1080x2400', 420, 1.0, 'ru', 0), big=('1080x2400', 420, 1.5, 'ru', 0),
             side=('1080x2400', 420, 1.0, 'en', 1), fold=('1346x1682', 320, 1.0, 'ru', 0), tablet=('2560x1600', 320, 1.0, 'en', 0))
def fill():
    more.fill(); D = S + '/i'; shutil.rmtree(D, ignore_errors=True); shutil.rmtree(S + '/b', ignore_errors=True)
    sh('python3', here + '/stage-inbox.py', D); os.makedirs(S + '/b')
    for d in ('state', 'projects'): shutil.move(f'{D}/{d}', f'{S}/b/{d}')
    shutil.copy(D + '/bin/claude', S + '/bin/claude'); shutil.rmtree(D)
def chats(b): return {m['project']: m['id'] for f in os.listdir(f'{S}/{b}/state/chats') if f.endswith('.json') for m in [json.load(open(f'{S}/{b}/state/chats/{f}')).get('meta', {})] if m.get('project')}
def r(kind, **k): return dict(type='ai.semenov.hegemon.Route.' + kind, **k)
def pages(b):
    c = chats(b); everywhere = [('home', r('Home')), ('settings', r('Settings')), ('devices', r('Devices')), ('new', r('Draft', project='')), ('inbox', r('Inbox')), ('tasks', r('Tasks'))]
    tasks = {p: next(json.load(open(f'{S}/{b}/state/tasks/{f}')) for f in sorted(os.listdir(f'{S}/{b}/state/tasks')) if f'"{p}"' in open(f'{S}/{b}/state/tasks/{f}').read()) for p in (('garden', 'beds') if b == 'a' else ('garden',))}
    if b == 'b':
        q = lambda p, i: r('Waiting', entry=f'q/{c[p]}/{i}')
        return everywhere + [('chat', r('Chat', id=c['atlas'])), ('question', q('atlas', 'a2')), ('permission', r('Waiting', entry=f"a/{c['steno']}/c2")), ('notice', r('Waiting', entry=f"n/{c['mimic']}/e3")), ('waiting-task', r('Task', chat=c['garden'], id=tasks['garden']['id'])),
            ('questions', r('Questions', chat=c['garden'])), ('project-tasks', r('ProjectTasks', chat=c['garden'])), ('feed', r('Feed')), ('search', r('Search', chat=c['atlas'])), ('pair', r('Pair')), ('speech', r('Speech')), ('consent', r('Consent')), ('add-device', r('AddDevice')), ('account', r('Account')), ('deleted', r('Deleted'))]
    return everywhere[:1] + [('usage', r('Usage')), ('usage-all', r('UsageOf', axis='', name='', days=7)), ('done', r('Done')), ('files', r('Files', project='beds')), ('code', r('File', project='beds', path='Sources/Garden/Garden.swift')), ('changes', r('TaskChanges', chat=c['beds'], id=tasks['beds']['id'])), ('change', r('Change', chat=c['beds'], id=tasks['beds']['id'], at=0)),
        ('task', r('Task', chat=c['beds'], id=tasks['beds']['id'])), ('links', r('Chat', id=c['shop']))]
def nodes():
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml', quiet=True)
    for m in re.finditer(r'<node ([^>]*?)bounds="\[(-?\d+),(-?\d+)\]\[(-?\d+),(-?\d+)\]"', out):
        a = dict(re.findall(r'([\w-]+)="([^"]*)"', m[1])); yield html.unescape(a.get('text') or a.get('content-desc') or ''), a.get('clickable') == 'true', tuple(map(int, m.groups()[1:]))
def unnamed():
    """Buttons a reader for the blind has no word for: neither they nor anything in them says one."""
    import xml.etree.ElementTree as X
    try: tree = X.fromstring(shell('cat /sdcard/ui.xml', quiet=True))
    except X.ParseError: return []
    return [n.get('bounds') for n in tree.iter('node') if n.get('clickable') == 'true' and n.get('package') == APP and not any(k.get('text') or k.get('content-desc') for k in n.iter('node'))]
def wrong(px, dpi):
    """Not what looks bad, only what can't be right: the eye goes over the sheets."""
    w, h = px; bad = []
    for text, press, (x0, y0, x1, y1) in nodes():
        if text and (x1 > w + 1 or x0 < 0 or x1 - x0 < 3 and y1 > y0): bad.append(f'outside: {text[:40]!r} {x0}-{x1} of {w}')
        if press and 0 < y0 and y1 < h - 4 and min(x1 - x0, y1 - y0) * 160 / dpi < 31: bad.append(f'small: {text[:40]!r} {(x1 - x0) * 160 // dpi}x{(y1 - y0) * 160 // dpi} dp')
    return bad + [f'says nothing: {b}' for b in unnamed()]
def go(page): shell(f"am start -n {APP}/{NAMES}.MainActivity --es page '{json.dumps(page)}'")
def sheet(name, files):
    os.makedirs(S + '/sheets', exist_ok=True)
    for i in range(0, len(files), 8): sh('montage', *files[i:i + 8], '-tile', '4x' if SIZES[name][4] == 0 and name != 'tablet' else '2x', '-geometry', '460x+8+8' if SIZES[name][4] == 0 and name != 'tablet' else '900x+8+8', '-background', '#555', f'{S}/sheets/{name}-{i // 8}.png'); print('   ', f'{S}/sheets/{name}-{i // 8}.png', flush=True)
def look(name, sides, links):
    px, dpi, letters, language, turned = SIZES[name]; w, h = map(int, px.split('x'))
    shell(f'wm size {px}; wm density {dpi}; settings put system font_scale {letters}; settings put system accelerometer_rotation 0; settings put system user_rotation {turned}; cmd locale set-app-locales {APP} --locales {language}'); time.sleep(2)
    if turned: w, h = h, w
    files = []
    for b in sides:
        for what, page in pages(b):
            go(page); time.sleep(1.5); shot(f'{name}-{b}-{what}'); files.append(f'{S}/shots/{name}-{b}-{what}.png')
            if 'quick' not in sys.argv:
                for l in wrong((w, h), dpi): print(f'    {name} {b} {what}: {l}', flush=True)
    sheet(name + '', files); print(f'{name} {"".join(sides)}: {len(files)} pages, {time.time() - began:.0f} s', flush=True)
def main():
    names = [n for n in SIZES if n in sys.argv] or list(SIZES); links = stage('a', 'b', fill=fill)
    start(*DEBUG)
    try:
        for b in 'ab':
            opens(links[b]); fits('asked', lambda: seen('Connect') or seen('Подключить')); tap('Connect' if seen('Connect') else 'Подключить'); time.sleep(3)
            for n in names: SIZES[f'{n}_{b}'] = SIZES[n]; look(f'{n}_{b}', [b], links)
            shell(f'wm size reset; wm density reset; settings put system font_scale 1.0; settings put system user_rotation 0; cmd locale set-app-locales {APP} --locales en'); time.sleep(1.5)
    finally: shell('wm size reset; wm density reset')
if __name__ == '__main__':
    try: run(main)
    finally: more.sites()
