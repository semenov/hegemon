#!/usr/bin/env python3
"""The hard cases of docs/android.md that no other script has (docs/android-cases.md), on this copy's emulator: a photo from the camera, the largest file and one above it, a file
chosen and windows inside a site, the screen thrown away in the background, stopped by force, a wrong clock, a link that opens the app, TalkBack.
  tools/android.sh run [29] && tools/android-hard.py <dir with relayd, hegemon and client.test> [port] [parts]
About three minutes; its screenshots are in <dir>/shots. The clock needs an image with root (all but Play's)."""
import json, os, shutil, sys, time
sys.dont_write_bytecode = True
for k in ('HEGEMON_CHAT', 'HEGEMON_TASK'): os.environ.pop(k, None)
from android_check import *
SITE = 'aaaaaaa9-1111-4222-8333-444444444444'
PAGE = '''<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>Built page</title><style>button,input{display:block;font-size:20px;margin:14px;height:44px}</style>
<input type="file" id="f" aria-label="Pick"><p id="got">none</p><button onclick="alert('An alert')">Alert</button><button onclick="got.textContent='said '+confirm('Sure?')">Confirm</button>
<button onclick="got.textContent='named '+prompt('A name?','Ada')">Prompt</button><button onclick="window.open('second.html')">Window</button>
<script>f.onchange=()=>f.files[0].text().then(t=>got.textContent='file '+f.files[0].name+' '+t.length)</script>'''
def fill():
    for d in ('a', 'data'): shutil.rmtree(f'{S}/{d}', ignore_errors=True)
    os.makedirs(S + '/data'); os.makedirs(S + '/a/state/chats'); sh('python3', here + '/stage-two.py', S); sh('python3', here + '/stage-site.py', S + '/a'); open(S + '/a/projects/shop/dist/index.html', 'w').write(PAGE)
def home():
    for _ in range(8):
        if seen('Projects', 'Topics', 'Settings'): return time.sleep(0.8)
        shell('input keyevent BACK'); time.sleep(0.8)
def gone(): fits('the app is ended', lambda: shell(f'am kill {APP}') is not None and not shell(f'pidof {APP}', quiet=True).strip())
def write(s): x = fits('the field', lambda: next((b for t, b in screen() if t.startswith(('Message', 'Queue'))), None)); shell(f'input tap {(x[0] + x[2]) // 2} {(x[1] + x[3]) // 2}'); time.sleep(0.6); shell('input text ' + s.replace(' ', '%s'))
def scanned(): shell('content call --uri content://media --method scan_volume --arg external_primary', quiet=True)
def lying(): return len(shell(f'run-as {APP} ls no_backup/enclosed 2>/dev/null', quiet=True).split())
def received(name): return next((os.path.getsize(os.path.join(d, f)) for d, _, fs in os.walk(S + '/a') for f in fs if name in f and 'projects/shop' not in d), 0)

def camera():
    tap('city-bike'); write('Look at'); tap('Attach'); time.sleep(0.5); tap('Camera'); time.sleep(3)
    for _ in range(4): # its first questions: where it is, what to keep
        t = next((x for x in ('NEXT', 'Next', 'While using the app', 'Don’t allow', 'DENY', 'Deny', 'ALLOW', 'Allow') if any(x == s for s, _ in screen())), None)
        if not t: break
        tap(t); time.sleep(1.2)
    shell('input keyevent HOME'); gone(); shell(f'am start -W -n {APP}/{NAMES}.MainActivity') # an app that's ended under the camera is the rule on a phone with little memory
    fits('the camera is on top again, or the chat with its draft', lambda: seen('Shutter') or seen('Look at')); shot('camera')
    if not seen('Shutter'): tap('Attach'); time.sleep(0.5); tap('Camera'); time.sleep(2)
    tap('Shutter'); tap('Done'); fits('the photo is in the field, with what was written', lambda: lying() == 1 and seen('Look at', 'Remove'), 30); time.sleep(0.8); shot('photo')
    tap('Send'); fits('sent', lambda: lying() == 0, 60); home()
def big():
    for mb in (150, 210): shell(f'mkdir -p /sdcard/Download; [ -f /sdcard/Download/film{mb}.bin ] || dd if=/dev/urandom of=/sdcard/Download/film{mb}.bin bs=1048576 count={mb} 2>/dev/null')
    scanned(); tap('city-bike')
    def pick(n): tap('Attach'); time.sleep(0.5); tap('Files'); fits("the system's files", lambda: seen(n) or shell('input swipe 500 1500 500 900') and False, 30); time.sleep(0.6); tap(n)
    pick('film150.bin'); fits('150 MB are in the field', lambda: lying() == 1 and seen('film150.bin', 'Remove'), 60); shot('big'); t = time.time(); tap('Send'); time.sleep(1.5); shot('big-goes')
    print('   memory while it goes:', re.search(r'TOTAL PSS:\s+(\d+)', shell(f'dumpsys meminfo {APP}') or '')[1], 'KB', flush=True)
    n = connected(); shell('svc wifi disable'); time.sleep(4); shell('svc wifi enable'); fits('it came whole, over a change of the network too', lambda: received('film150') == 150 << 20 and lying() == 0, 240); print(f'   {time.time() - t:.0f} s', flush=True)
    pick('film210.bin'); time.sleep(3); shot('too-big'); print('   210 MB:', [t for t, _ in screen() if 'MB' in t or 'large' in t or 'big' in t], flush=True)
    if seen('Remove'): tap('Remove')
    shell('rm -f /sdcard/Download/film*.bin'); home()
def site():
    shell('mkdir -p /sdcard/Download; echo 12345 > /sdcard/Download/Note.txt'); scanned(); start(f"--es page '{json.dumps(dict(type='ai.semenov.hegemon.Route.Chat', id=SITE))}'")
    b = fits('the chat with the links', lambda: next((b for t, b in screen() if 'Сайт готов' in t), None)); time.sleep(1); shell(f'input tap {b[0] + 110} {b[1] + 107}'); fits('the page', lambda: seen('Alert')); time.sleep(1)
    tap('Alert'); fits('its alert', lambda: seen('An alert')); shot('site-alert'); tap('OK'); tap('Confirm'); fits('its question', lambda: seen('Sure?')); tap('Cancel'); fits('no is no', lambda: seen('said false'))
    tap('Prompt'); fits('what it asks for', lambda: seen('A name?', 'Ada')); shot('site-prompt'); tap('OK'); fits('it has it', lambda: seen('named Ada'))
    b = fits('its field for a file', lambda: next((b for t, b in screen() if t.startswith(('Pick', 'Choose', 'No file'))), None)); shell(f'input tap {b[0] + 60} {(b[1] + b[3]) // 2}'); fits("the system's files", lambda: seen('Note.txt'), 30); tap('Note.txt'); fits('the page has the file', lambda: seen('file Note.txt 6')); shot('site-file')
    b = fits('once more', lambda: next((b for t, b in screen() if t.startswith(('Pick', 'Choose', 'No file', 'Note'))), None)); shell(f'input tap {b[0] + 60} {(b[1] + b[3]) // 2}'); fits("the system's files", lambda: seen('Note.txt') and not seen('Alert'), 30); shell('input keyevent BACK'); fits('nothing chosen, and the page goes on', lambda: seen('Alert'))
    tap('Window'); fits('a window of its own opens in place', lambda: seen('Second page')); shot('site-window'); shell('input keyevent BACK'); fits('and back', lambda: seen('Alert')); home()
def thrown():
    """Android throws the screen away while the app lives on (what "Don't keep activities" does each time), and then the app with it."""
    tap('city-bike'); write('A draft to keep'); time.sleep(0.8); shell('settings put global always_finish_activities 1'); shell('am start -W -a android.settings.SETTINGS'); time.sleep(3)
    print('   the screen is', 'thrown away' if f'{NAMES}.MainActivity' not in shell('dumpsys activity activities | grep -A3 "Hist "') or 'state=DESTROYED' in shell(f'dumpsys activity activities | grep -A40 "{APP}"') else 'kept', flush=True)
    start(); fits('the same chat, and the draft', lambda: seen('A draft to keep', 'city-bike')); shell('settings put global always_finish_activities 0')
    shell('input keyevent HOME'); time.sleep(1); gone(); start(); fits('ended too: the same', lambda: seen('A draft to keep', 'city-bike'))
    shell('cmd uimode night no'); shell('settings put system font_scale 1.3'); fits('the letters changed under it', lambda: seen('A draft to keep')); shell('settings put system font_scale 1.0; cmd uimode night yes'); home()
def forced():
    shell(f'am force-stop {APP}'); os.makedirs(S + '/a/projects/while-stopped', exist_ok=True); call('a', dict(TOWER_SEND_TEXT='While it was stopped')); start(*DEBUG)
    fits('opened after a stop by force: what was missed is there', lambda: folder('while-stopped') and 'While it was stopped' in json.dumps(kept()) or seen('While it was stopped'), 30); home()
def clock():
    adb('root', quiet=True); time.sleep(3); adb('wait-for-device'); adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}'); shell('settings put global auto_time 0'); real = int(time.time())
    try:
        for how, days in (('a day behind', -1), ('three days ahead', 3)):
            shell(f'date @{int(time.time()) + days * 86400} >/dev/null'); shell(f'am force-stop {APP}'); adb('logcat', '-c'); start(*DEBUG); fits(f'{how}: connected', lambda: connected() > 0, 30); shot('clock' + str(days))
            tap('city-bike'); write(f'Clock {abs(days)}'); tap('Send'); fits('sent and answered', lambda: seen(f'Heard: Clock {abs(days)}'), 40); time.sleep(0.5); shot(f'clock-chat{days}'); home()
    finally: shell(f'date @{int(time.time())} >/dev/null; settings put global auto_time 1'); adb('unroot', quiet=True); time.sleep(3); adb('wait-for-device'); adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}')
def links():
    """A scanned code's page opens the app itself, once Android trusts the relay's word for it (assetlinks.json, given out with a release): that word is said by hand here."""
    shell(f'pm set-app-links --package {APP} 1 hegemon.semenov.ai'); shell("input keyevent HOME; am start -W -a android.intent.action.VIEW -c android.intent.category.BROWSABLE -d 'https://hegemon.semenov.ai/pair#nonsense'"); time.sleep(2)
    print('   on top:', re.findall(r'(?:topResumedActivity|mResumedActivity|ResumedActivity)[:=].*', shell('dumpsys activity activities'))[:1], '|', [t for t, _ in screen()][:8], flush=True); shot('link')
    fits('the app, not the browser', lambda: APP + '/' in ' '.join(re.findall(r'ResumedActivity.*', shell('dumpsys activity activities')))); shell(f'pm set-app-links --package {APP} 0 hegemon.semenov.ai')
    if seen('Cancel'): tap('Cancel')
    home()
READER = 'com.google.android.marvin.talkback'
def finger(*points):
    """A touch as of the glass itself: TalkBack doesn't see those of `input`."""
    for x, y in points: adb('emu', 'event', 'mouse', str(x), str(y), '0', '1')
    adb('emu', 'event', 'mouse', *map(str, points[-1]), '0', '0')
def aloud():
    """TalkBack on: its frame goes from one thing to the next, a double tap presses. uiautomator would switch it off and this image has no voice, so it's seen in the pictures only."""
    if READER not in shell('pm list packages'): return print('   no TalkBack here', flush=True)
    home(); shell(f'settings put secure enabled_accessibility_services {READER}/{READER}.TalkBackService; settings put secure accessibility_enabled 1'); time.sleep(8); shell('input keyevent BACK'); start(); time.sleep(2); n = 0
    def on(steps):
        nonlocal n
        for _ in range(steps): finger((300, 1300), (600, 1300), (900, 1300)); time.sleep(0.8); shot(f'aloud{n:02}'); n += 1
    try:
        finger((400, 1180)); time.sleep(1); shot('aloud-touched'); on(8); finger((500, 1500)); finger((500, 1500)); time.sleep(2.5); shot('aloud-pressed'); on(8)
    finally: shell('settings delete secure enabled_accessibility_services; settings put secure accessibility_enabled 0')
    time.sleep(2); home()
PARTS = [links, aloud, site, camera, thrown, forced, big, clock]
def main():
    links = stage('a', fill=fill); start(*DEBUG); opens(links['a']); tap('Connect'); fits('connected', lambda: seen('city-bike')); bad = []
    for part in [p for p in PARTS if p.__name__ in sys.argv] or PARTS:
        try: part()
        except SystemExit as e: print(f'{part.__name__}: {e}', flush=True); sh('cp', f'{S}/shots/failed.png', f'{S}/shots/failed-{part.__name__}.png', quiet=True); bad.append(part.__name__); start(); home()
    if bad: sys.exit('failed: ' + ', '.join(bad))
if __name__ == '__main__': run(main)
