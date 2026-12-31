#!/usr/bin/env python3
"""How smooth the app is on a real phone (docs/android-cases.md, On a real phone): the frames of a growing answer, of scrolling under it and in a long chat, the start, the phone's own
keyboard with a short draft and a long one, the scanner. Only the trial build, with ANDROID_PHONE set, as android-phone.py; a debug build, so a release is smoother than this.
  tools/android-smooth.py <dir with relayd, hegemon and client.test> [port]
A minute and a half."""
import json, os, re, shutil, subprocess, sys, time
sys.dont_write_bytecode = True
from android_check import *
CHAT['a'] = 'a2000000-1111-4222-8333-444444444444'
WORDS = 'The **river** runs past the old mill, and `make water` turns its wheel twice a day. '
LONG = '\n\n'.join(['## Part ' + str(i) + '\n\n' + WORDS * 4 + '\n\n- one thing\n- another *thing*\n\n```swift\nlet a = ' + str(i) + '\nprint(a)\n```' for i in range(9)])
def frames(what, work):
    shell(f'dumpsys gfxinfo {APP} reset >/dev/null'); work(); out = shell(f'dumpsys gfxinfo {APP}')
    n = lambda p: (re.search(p, out) or [0, '?'])[1]
    print(f"   {what}: {n(r'Total frames rendered: (.+)')} frames, late {n(r'Janky frames: (.+)')}; ms at 50/90/99%: {n(r'50th percentile: (.+)ms')} / {n(r'90th percentile: (.+)ms')} / {n(r'99th percentile: (.+)ms')}", flush=True)
def fling(n):
    for i in range(n): shell(f"input swipe 540 {'700 540 1900' if i % 4 < 2 else '1900 540 700'} 160"); time.sleep(0.5)
def end():
    if seen('To the end of the chat'): tap('To the end of the chat'); time.sleep(1)
def keyboard(): return 'mInputShown=true' in shell('dumpsys input_method')
def field(): return next(b for t, b in screen() if t.startswith(('Message', 'Queue', 'Short', 'A long')))
def fill():
    for d in ('a', 'data'): shutil.rmtree(f'{S}/{d}', ignore_errors=True)
    os.makedirs(S + '/data'); os.makedirs(S + '/a/state/chats'); sh('python3', here + '/stage-two.py', S)
    at = f"{S}/a/state/chats/{CHAT['a']}.json"; c = json.load(open(at)); first = c['items']; c['items'] = []
    for i in range(60): c['items'] += [dict(first[0], id=f'u{i}x', text=f'Question {i}'), dict(first[1], id=f't{i}x', text=f'Answer {i}\n\n' + LONG[:900])]
    json.dump(c, open(at, 'w'))
def main():
    links = stage('a', fill=fill); start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); time.sleep(2)
    for i in range(3):
        shell('input keyevent HOME'); time.sleep(1); shell(f'am crash {APP}' if PHONE else f'am force-stop {APP}'); time.sleep(1.5)
        print('   from nothing to the first picture:', re.search(r'TotalTime: (\d+)', shell(f'am start -W -n {APP}/{NAMES}.MainActivity --ez overLock true'))[1], 'ms', flush=True)
        shot(f'start{i}')
    start(*DEBUG); fits('the list', lambda: seen('city-bike')); frames('scrolling the main screen', lambda: fling(8)); shell('input swipe 500 700 500 1900 150'); time.sleep(1); tap('city-bike'); time.sleep(2)
    frames('a long chat', lambda: fling(12)); start(f"--es page '{json.dumps(dict(type='ai.semenov.hegemon.Route.Home'))}'"); time.sleep(1); tap('city-bike'); time.sleep(1.5); end()
    ask = lambda: subprocess.Popen([S + '/client.test', '-test.run', '^TestSend$', '-test.count=1'], env={**os.environ, 'TOWER_E2E_LINK': link('a'), 'TOWER_SEND_CHAT': CHAT['a'], 'TOWER_SEND_TEXT': '<<<' + json.dumps([dict(say=LONG)]) + '>>>'}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    p = ask(); time.sleep(3); end(); frames('an answer that grows', lambda: time.sleep(9)); shot('grows'); p.wait(); time.sleep(3)
    end(); p = ask(); time.sleep(3); frames('scrolling while it grows', lambda: fling(10)); p.wait(); time.sleep(3)
    start(f"--es page '{json.dumps(dict(type='ai.semenov.hegemon.Route.Home'))}'"); time.sleep(1); tap('city-bike'); time.sleep(1.5)
    x0, y0, x1, y1 = field(); shell(f'input tap {x0 + 60} {(y0 + y1) // 2}'); fits("the phone's own keyboard", keyboard); time.sleep(0.8); shot('keyboard'); shell('input text Short'); time.sleep(0.5); shell('input keyevent BACK'); fits('it went', lambda: not keyboard()); time.sleep(0.7); shot('short')
    b = field(); print('   a short draft at rest, its row:', b, flush=True); shell(f'input tap {b[0] + 60} {(b[1] + b[3]) // 2}'); fits('the keyboard again', keyboard); shell("input text '%sdraft%sthat%sgoes%son%sand%son%sover%smore%sthan%sone%srow%sof%sthe%sfield'"); shell('input keyevent BACK'); time.sleep(1); shot('long')
    start(f"--es page '{json.dumps(dict(type='ai.semenov.hegemon.Route.Pair'))}'"); time.sleep(1); tap('Scan the code'); time.sleep(3); shot('scanner'); print('   camera:', shell('dumpsys media.camera | grep -m2 -E "Client Package Name|Device [0-9] is open"').strip() or 'not open', flush=True); shell('input keyevent BACK')
if __name__ == '__main__': run(main)
