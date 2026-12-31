#!/usr/bin/env python3
"""The Android app on a bad network, tried on this copy's emulator (docs/bad-network.md): what's sent gets there once and in order, by itself, whatever the network does.
  tools/android.sh run && tools/android-bad-net.py <empty dir with relayd and hegemon> [port] [case ...]
Its stand is tools/bad-net.py, a pretend Claude behind it. The cases, all of them in some four minutes, most of it waiting: refused hole asleep home ended picture.
A line for each check, and the seconds from when the network could again; pictures go to <dir>/shots."""
import json, os, struct, subprocess, sys, time, urllib.parse, urllib.request, zlib
sys.dont_write_bytecode = True
from android_check import *
CASES = sys.argv[3:]

def order(what): return urllib.request.urlopen(f'http://127.0.0.1:{PORT + 9}/{what}', timeout=30).read().decode()
def net(way='phone', **how): order(f'net?way={way}&' + urllib.parse.urlencode(how))
def heard(text): return int(order('heard?text=' + urllib.parse.quote(text)))
def lines(): return open(S + '/heard').read()
def field():
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml', quiet=True)
    m = re.findall(r'class="android.widget.EditText"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out)
    return tuple(map(int, m[-1])) if m else None
def write(text):
    x0, y0, x1, y1 = fits('the field is there', field); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.6)
    shell("input text '" + text.replace(' ', '%s') + "'"); time.sleep(0.4)
def send(text): write(text); tap('Send')
def outbox(): return shell(f"run-as {APP} sh -c 'cat no_backup/outbox/*.json 2>/dev/null'", quiet=True).strip()
def waits(): return seen('No connection. It will go by itself.', 'Remove')
def there(*texts, within=20):
    """All of them, each once, in this order; and nothing is left on the phone."""
    began = time.time(); fits(f'there: {", ".join(texts)}', lambda: all(heard(t) for t in texts), within); took = time.time() - began
    time.sleep(3); all_ = lines(); assert [all_.count(t) for t in texts] == [1] * len(texts), 'not once: ' + all_[-600:]
    at = [all_.index(t) for t in texts]; assert at == sorted(at), 'not in order: ' + all_[-600:]
    fits(f'   {took:.1f} s after the network, once; nothing is left here', lambda: not outbox())

def refused():
    """No network for 40 s."""
    net(state='refuse'); send('R one'); fits('no network: it says that it waits', waits, 30); shot('waits'); send('R two'); time.sleep(34)
    assert not heard('R one'); net(); there('R one', 'R two', within=10)

def hole():
    """There's a network, and nothing passes."""
    net(state='hole'); send('H one'); fits('nothing passes: it says that it waits', waits, 40); send('H two'); time.sleep(8); net(); there('H one', 'H two', within=15)

def asleep():
    """The computer behind the relay is silent."""
    order('server?do=sleep'); send('A one'); fits('the computer sleeps: it says that it waits', waits, 40); shot('asleep'); order('server?do=wake'); there('A one', within=30)

def home():
    """From the direct way to the relay, with a message in the middle of it."""
    if 'state UP' not in shell('ip addr show wlan0'): shell('cmd wifi connect-network AndroidWifi open') # the emulator forgets its own at times
    fits("the emulator's own Wi-Fi", lambda: 'state UP' in shell('ip addr show wlan0'), 40)
    shell(f'am force-stop {APP}'); start(f'--es relay ws://127.0.0.1:{PORT}'); tap('shop') # a new process: byRelay holds as long as the old one lives
    last = lambda: re.findall(r'connected in \d+ ms(, directly)?|(going over to the direct way)', log())[-1:]
    shell('svc wifi disable'); time.sleep(2); shell('svc wifi enable') # coming home: the direct way is tried at once, else after a minute if the relay was quicker
    fits('directly', lambda: any(last()[0]), 60); write('D one'); time.sleep(0.5)
    x0, y0, x1, y1 = next(b for t, b in reversed(screen()) if t == 'Send'); shell(f'svc wifi disable; input tap {(x0 + x1) // 2} {(y0 + y1) // 2}')
    there('D one'); fits('by the relay', lambda: not any(last()[0])); shell('svc wifi enable')

def ended():
    """The app is ended right after Send; then once more with no network, and begun again without one."""
    def end(): shell(f'am force-stop {APP}')
    def again(off=False):
        start(*DEBUG); fits('the list', lambda: seen("Hegemon's server doesn't answer", 'shop') if off else seen('shop')); time.sleep(1); tap('shop') # its card moves the list down
    net(delay=1500); write('E one'); x0, y0, x1, y1 = next(b for t, b in reversed(screen()) if t == 'Send'); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}; am force-stop {APP}')
    net(); time.sleep(1); print('   there before the new start:', heard('E one'), flush=True); again(); there('E one')
    net(state='refuse'); send('E two'); send('E three'); fits('they wait', waits, 30); end(); again(off=True); fits('they still wait after a new start', waits, 30); shot('again'); assert not heard('E two')
    net(); there('E two', 'E three', within=10)

def picture():
    """A slow network that breaks in the middle of a picture."""
    w = 1200; rows = b''.join(b'\0' + os.urandom(w * 3) for _ in range(w)); part = lambda k, d: struct.pack('>I', len(d)) + k + d + struct.pack('>I', zlib.crc32(k + d))
    open(S + '/noise.png', 'wb').write(b'\x89PNG\r\n\x1a\n' + part(b'IHDR', struct.pack('>IIBBBBB', w, w, 8, 2, 0, 0, 0)) + part(b'IDAT', zlib.compress(rows, 1)) + part(b'IEND', b''))
    shell('mkdir -p /sdcard/Pictures'); adb('push', S + '/noise.png', '/sdcard/Pictures/noise.png'); shell('content call --uri content://media --method scan_volume --arg external_primary', quiet=True)
    tap('Attach'); tap('Photos'); was = []
    def still(): nonlocal was; b = [b for t, b in screen() if t.startswith(('Photo taken', 'Media taken'))]; ok = b and b == was; was = b; return ok and b
    x0, y0, x1, y1 = fits('the system shows the photos', still, 30)[0]; shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.5)
    tap(fits("the picker's button", lambda: next((t for t, _ in screen() if re.match(r'(Add|Done)', t)), None))); fits('it is in the field', lambda: seen('Remove'))
    write('P one'); size = int(shell(f"run-as {APP} sh -c 'du -k no_backup/enclosed | tail -1'").split()[0]); net(rate=60000, delay=100); tap('Send')
    time.sleep(8); assert not heard('P one'), 'too soon to be broken'; n = connected(); net(state='cut', rate=60000, delay=100); fits(f'{size} KB, broken in the middle: connected again', lambda: connected() > n)
    slow = time.time(); fits('through the slow network, in parts', lambda: heard('P one'), 120); print(f'   {time.time() - slow:.0f} s, connections: {connected() - n}', flush=True)
    net(); there('P one'); assert connected() == n + 1, 'the slow network was taken for a dead one'; shot('picture')

def main():
    adb('reverse', f'tcp:{PORT}', f'tcp:{PORT}'); shell(f'pm clear {APP}'); adb('logcat', '-c'); shell('settings put secure show_ime_with_hard_keyboard 1')
    out = open(S + '/orders.log', 'w'); running['stand'] = subprocess.Popen([sys.executable, '-u', here + '/bad-net.py', S, str(PORT)], stdout=out, stderr=out)
    fits('the stand', lambda: 'ready' in open(S + '/orders.log').read(), 60)
    start(*DEBUG); opens(order('link')); tap('Connect'); fits('tied', lambda: seen('shop')); tap('shop'); send('Hello'); fits('the chat is there, and answers', lambda: heard('Hello') == 1 and seen('Heard: Hello'), 40)
    for case in (refused, hole, asleep, ended, picture, home):
        if not CASES or case.__name__ in CASES: print(case.__doc__.splitlines()[0], flush=True); case()

if __name__ == '__main__': run(main)
