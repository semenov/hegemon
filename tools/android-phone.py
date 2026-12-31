#!/usr/bin/env python3
"""The app tried on a real phone (docs/android.md, On a real phone): a chat, and speech recognized on the phone, whose model is loaded with the app away and ended.
  tools/android.sh gradle :app:assembleDebug -Ptrial
  ANDROID_PHONE=<serial> ANDROID_ADB_SERVER_PORT=5039 tools/android-phone.py <dir with relayd, hegemon and one.wav, as for android-speech.py> [port]
Only the trial build is touched, ai.semenov.hegemon.trial, never the app its owner uses; it's removed at the end (KEEP=1: it stays). The phone has to be unlocked."""
import os, sys, time
sys.dont_write_bytecode = True
os.environ['TOWER_HEARING'] = os.path.realpath(sys.argv[1]) + '/hearing' # else a scratch server takes the real one's models
from android_check import *
if not PHONE: sys.exit(__doc__)
MODEL = 'gigaam-v4-rnnt-640-int8'
def pid(): return shell(f'pidof {APP}', quiet=True).strip()
def came(): return int((shell(f'run-as {APP} du -sk no_backup/speech', quiet=True).split() or ['0'])[0]) // 1024
def ready(): return MODEL in shell(f'run-as {APP} ls no_backup/speech', quiet=True).split()
def paces(): return re.findall(r'a step takes (\d+) ms', log())
def memory(): return ' '.join(shell(f'dumpsys meminfo {APP} | grep -E "TOTAL PSS" | head -1').split())

def main():
    os.makedirs(S + '/data/models', exist_ok=True)
    if not os.path.exists(f'{S}/data/models/{MODEL}'): os.symlink(os.path.expanduser('~/.hegemon/speech-model/') + MODEL, f'{S}/data/models/{MODEL}')
    adb('install', '-r', here + '/../android/app/build/outputs/apk/debug/app-debug.apk')
    links = stage('a')
    adb('push', S + '/one.wav', '/data/local/tmp/one.wav')
    shell(f'chmod 644 /data/local/tmp/one.wav; run-as {APP} mkdir -p no_backup; run-as {APP} cp /data/local/tmp/one.wav no_backup/one.wav; rm /data/local/tmp/one.wav; pm grant {APP} android.permission.RECORD_AUDIO')
    start(*DEBUG, f'--es dictateFile /data/data/{APP}/no_backup/one.wav'); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); shot('list'); tap('city-bike')
    time.sleep(2); shot('chat')
    tap('Dictate, needs a download'); fits('this phone is thought strong enough', lambda: seen('Download speech recognition?', 'without the network')); shot('ask')
    tap('Download'); fits('on its way', lambda: came() > 5); shell('input keyevent HOME'); a = came(); time.sleep(4); b = came()
    print(f'    out of sight: {a} MB, 4 s later {b}'); one = pid()
    shell('am kill ' + APP); time.sleep(1); print('    am kill was enough:', pid() != one)
    if pid() == one: shell('am crash ' + APP); time.sleep(1); c = came(); print(f'    ended at {c} MB; ready: {ready()}')
    fits('Android started it again for the loading', lambda: pid() not in ('', one), 90); fits('the model is here, with nobody opening the app', ready, 150)
    time.sleep(4); print('    a step on silence, ms:', paces())
    start(*DEBUG, f'--es dictateFile /data/data/{APP}/no_backup/one.wav'); time.sleep(2)
    if not seen('Dictate'): tap('city-bike')
    time.sleep(1); before = memory(); tap('Dictate'); time.sleep(6); shot('dictating'); print('    memory before:', before, '| while dictating:', memory())
    fits('to the end', lambda: any('колесо' in t for t, _ in screen()), 60); time.sleep(1); tap('Stop dictation'); fits('in the field', lambda: seen('Send', 'Dictate')); time.sleep(1); shot('words')
    print('   ', next(t for t, _ in screen() if 'колесо' in t)); print('    steps, ms:', paces())
    tap('Send'); tap('Agree'); fits('sent, and answered', lambda: not seen('Agree') and log().count('connected in') and not seen('Working')); time.sleep(4); shot('sent')
    cold()

def cold():
    """The model isn't in memory: how long until the first words. The sound of that time isn't lost."""
    shell('input keyevent HOME'); time.sleep(3); print('    memory out of sight:', memory()); start(); time.sleep(1); tap('Dictate'); t = time.time()
    fits('the first words with the model not in memory yet', lambda: any('Купить' in t for t, _ in screen()[-12:]) and seen('Stop dictation')); print(f'    {time.time() - t:.1f} s after the tap'); shot('cold'); tap('Stop dictation')
    time.sleep(3); print('    steps, ms:', paces())

try: run(main)
finally:
    print(log()[-2500:])
    if not os.environ.get('KEEP'): adb('uninstall', APP, quiet=True); adb('reverse', '--remove', f'tcp:{PORT}', quiet=True)
