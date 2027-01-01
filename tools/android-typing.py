#!/usr/bin/env python3
"""How the words of a dictation come on Android's screen (docs/android-dictation.md, How it moves): the model on the device itself, one.wav in place of the microphone, the screen recorded.
  tools/android.sh run && tools/android-typing.py <dir with relayd, lunokod, client.test and one.wav, as for android-speech.py> [port] [name of the video]
On a real phone ANDROID_PHONE and ANDROID_ADB_SERVER_PORT, and the trial build put there before, as android-phone.py. The video is <dir>/<name>.mp4; what it shows, frame by frame: tools/typing-frames.py."""
import os, re, sys, time
sys.dont_write_bytecode = True
os.environ['LUNOKOD_HEARING'] = os.path.realpath(sys.argv[1]) + '/hearing'
from android_check import *
V = 'gigaam-v4-rnnt-640-int8'; NAME = sys.argv[3] if len(sys.argv) > 3 else 'typing'
STRONG = '' if PHONE else '--ei speechMemory 7500'; LENGTH = int(os.path.getsize(S + '/one.wav') / 32000) + 3
def has(): return V in shell(f'run-as {APP} ls no_backup/speech', quiet=True).split()
def main():
    os.makedirs(S + '/data/models', exist_ok=True)
    if not os.path.exists(f'{S}/data/models/{V}'): os.symlink(os.path.expanduser('~/.lunokod/speech-model/') + V, f'{S}/data/models/{V}')
    links = stage('a')
    adb('push', S + '/one.wav', '/data/local/tmp/one.wav')
    shell(f'chmod 644 /data/local/tmp/one.wav; run-as {APP} mkdir -p no_backup; run-as {APP} cp /data/local/tmp/one.wav no_backup/one.wav; rm /data/local/tmp/one.wav; pm grant {APP} android.permission.RECORD_AUDIO')
    start(*DEBUG, STRONG, f'--es dictateFile /data/data/{APP}/no_backup/one.wav'); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); tap('city-bike')
    tap('Dictate, needs a download'); tap('Download'); fits('the model is here', has, 240); time.sleep(4)
    if seen('Ready'): tap('Dictate') # its screen offers to begin
    else: tap('Dictate')
    fits('in memory', lambda: any('Купить' in t for t, _ in screen()), 40); tap('Discard dictation'); time.sleep(1); shot('rest')
    x0, y0, x1, y1 = next(b for t, b in reversed(screen()) if t == 'Dictate')
    shell(f'dumpsys gfxinfo {APP} reset >/dev/null; (screenrecord --bit-rate 24000000 --time-limit {LENGTH + 2} /data/local/tmp/typing.mp4 &) ; sleep 1; input tap {(x0 + x1) // 2} {(y0 + y1) // 2}; sleep {LENGTH + 3}')
    print('\n'.join('   ' + l.strip() for l in shell(f'dumpsys gfxinfo {APP}').splitlines() if re.match(r'\s*(Total frames|Janky frames:|\d+th perc)', l)))
    print('    steps, ms:', re.findall(r'a step takes (\d+) ms', log())); shot(NAME)
    adb('pull', '/data/local/tmp/typing.mp4', f'{S}/{NAME}.mp4'); shell('rm /data/local/tmp/typing.mp4'); tap('Discard dictation')
try: run(main)
finally:
    if PHONE and not os.environ.get('KEEP'): adb('uninstall', APP, quiet=True); adb('reverse', '--remove', f'tcp:{PORT}', quiet=True)
