#!/usr/bin/env python3
"""Speech recognized on the phone itself, tried on this copy's emulator with the real model (docs/android-dictation.md, On the phone itself): loaded from
a scratch relay with a break in the middle, dictated with no relay at all, a slow phone that's offered the computer, one of little memory, the settings.
  tools/android.sh run && tools/android-speech.py <dir with relayd, lunokod and one.wav> [port]
As android-dictation.py, a minute and a half; nothing is played aloud, nothing leaves this Mac. <dir>/one.txt, if it's there: what the computer's
`hear` made of one.wav, to be the same here."""
import os, sys, time
sys.dont_write_bytecode = True
os.environ['LUNOKOD_HEARING'] = os.path.realpath(sys.argv[1]) + '/hearing' # else a scratch server takes the real one's models
from android_check import *

PLAYS = f'--es dictateFile /data/data/{APP}/no_backup/one.wav'
STRONG = '--ei speechMemory 7500'
def words(*w): return any(all(x in t.lower() for x in w) for t, _ in screen())
def has(what): return what in shell(f'run-as {APP} ls no_backup/speech', quiet=True)

def main():
    os.makedirs(S + '/data/models', exist_ok=True)
    v = 'gigaam-v4-rnnt-640-int8'
    if not os.path.exists(f'{S}/data/models/{v}'): os.symlink(os.path.expanduser('~/.lunokod/speech-model/') + v, f'{S}/data/models/{v}')
    links = stage('a')
    adb('push', S + '/one.wav', '/data/local/tmp/one.wav'); shell(f'chmod 644 /data/local/tmp/one.wav; run-as {APP} mkdir -p no_backup; run-as {APP} cp /data/local/tmp/one.wav no_backup/one.wav; rm /data/local/tmp/one.wav; pm grant {APP} android.permission.RECORD_AUDIO')
    start(*DEBUG, STRONG, PLAYS); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); tap('city-bike')
    tap('Dictate, needs a download'); fits('asked: here, or the computer', lambda: seen('Download speech recognition?', 'without the network', 'On the computer')); shot('ask-here')
    tap('Download'); fits('on its way', lambda: has(v)); off('relay'); shot('loading-here'); time.sleep(3)
    on('relay'); fits('goes on by itself after a break', lambda: seen('Ready', 'Dictate'), 90); shot('ready-here')
    print('    ' + '; '.join(l for l in log().splitlines() if 'speech:' in l)[-400:])
    off('relay'); tap('Dictate'); fits('no relay, and the words come', lambda: words('шины'), 30); shot('words-here')
    fits('to the end', lambda: words('колесо'), 60); time.sleep(2); tap('Stop dictation'); fits('in the field', lambda: seen('Send', 'Dictate') and words('шины', 'колесо'))
    said = next(t for t, _ in screen() if 'колесо' in t); print('    ' + said)
    if os.path.exists(S + '/one.txt'): assert said == open(S + '/one.txt').read().strip(), 'not as the computer hears it'
    print('    ' + '; '.join(l for l in log().splitlines() if 'a step takes' in l)); print('    ' + ' '.join(shell(f'dumpsys meminfo {APP} | grep -E "TOTAL PSS|Native Heap" | head -2').split()))
    on('relay')
    start(STRONG, '--ei speechStep 900'); tap('Dictate'); time.sleep(4); tap('Stop dictation'); time.sleep(3)
    fits('connected again', lambda: seen('Claude') and not seen('Connecting'), 60) # without that the phone does it, however slow
    tap('Dictate'); fits('a slow phone is offered the computer', lambda: seen('recognizes speech too slowly', 'On the computer', 'On this phone')); shot('slow'); tap('Cancel')
    shell('input keyevent BACK'); time.sleep(1)
    if not seen('Settings'): shell('input keyevent BACK')
    tap('Settings'); tap('Dictation'); fits('where it works, in the settings', lambda: seen('GigaAM v4', 'On this phone', 'On the computer')); shot('settings-here')

run(main)
