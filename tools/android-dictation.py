#!/usr/bin/env python3
"""Dictation on Android, tried on this copy's emulator against a relay and a server of its own (docs/android-dictation.md): the questions before the
first one, the model loaded onto the computer, the words as they come, sent, turned, a call, no connection, the app left, no leave for the microphone.
  tools/android.sh run && tools/android-dictation.py <dir with relayd, lunokod, client.test and one.wav> [port]
As android-connection.py; some three minutes, or half of that with `end` after the port: only the questions, the settings and large letters. one.wav: 16 kHz, mono, 16 bits, played in place of the microphone (nothing is played aloud):
  say -v Milena -o <dir>/one.wav --data-format=LEI16@16000 "Купить новые шины для городского велосипеда. Проверить тормоза и смазать цепь. ..."
What the phone recognizes itself: tools/android-speech.py. The models come from ~/.lunokod/speech-model through the scratch relay."""
import os, re, sys, time
sys.dont_write_bytecode = True
os.environ['LUNOKOD_HEARING'] = os.path.realpath(sys.argv[1]) + '/hearing' # else a scratch server takes the real one's models
from android_check import *

PLAYS = f'--es dictateFile /data/data/{APP}/no_backup/one.wav'
def held(on): start('--ez dictateHeld ' + ('true' if on else 'false'))
def allow(yes): shell(f"pm {'grant' if yes else 'revoke'} {APP} android.permission.RECORD_AUDIO")
def words(*w): return any(all(x in t.lower() for x in w) for t, _ in screen())
def chat():
    out = ''
    for end in ('json', 'tail'):
        try: out += open(f"{S}/a/state/chats/{CHAT['a']}.{end}").read()
        except OSError: pass
    return out

def main():
    os.makedirs(S + '/data/models', exist_ok=True)
    kept = os.path.expanduser('~/.lunokod/speech-model')
    for v in os.listdir(kept):
        if not os.path.exists(f'{S}/data/models/{v}'): os.symlink(f'{kept}/{v}', f'{S}/data/models/{v}')
    links = stage('a')
    adb('push', S + '/one.wav', '/data/local/tmp/one.wav'); shell(f'chmod 644 /data/local/tmp/one.wav; run-as {APP} mkdir -p no_backup; run-as {APP} cp /data/local/tmp/one.wav no_backup/one.wav; rm /data/local/tmp/one.wav')
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); tap('city-bike')
    fits('the microphone says that it needs a download', lambda: seen('Dictate, needs a download')); shot('mic')
    tap('Dictate, needs a download'); fits('the emulator has too little memory for its own, and the computer is offered', lambda: seen('too little memory', 'On this phone', "isn't kept")); shot('weak')
    tap('On the computer'); fits('asked, with where the sound goes', lambda: seen('Download speech recognition to the computer?', "isn't kept")); shot('ask')
    tap('Download'); fits('its screen', lambda: seen('Downloading speech recognition') or seen('Getting it ready') or seen('Ready')); shot('loading')
    fits('the model is there', lambda: seen('Ready', 'Dictate'), 90); shot('ready')
    tap('Dictate'); fits('Android asks for the microphone', lambda: seen('record audio')); shot('leave')
    b = next(b for t, b in screen() if t == 'While using the app'); shell(f'input tap {(b[0] + b[2]) // 2} {(b[1] + b[3]) // 2}')
    fits('the real microphone hears', lambda: seen('Stop dictation', 'Speak') and 'microphone: source' in log()); shot('listens')
    shell('cmd sensor_privacy enable 0 microphone'); fits('switched off by the system: it says so', lambda: seen('Not recording')); shot('muted')
    shell('cmd sensor_privacy disable 0 microphone'); fits('and goes on by itself', lambda: not seen('Not recording') and seen('Stop dictation')); assert 'microphone: goes on' in log()
    tap('Discard dictation'); fits('dropped', lambda: seen('Dictate', 'Message') and not seen('Stop dictation'))

    if 'end' not in sys.argv: speaking()
    ending()

def speaking():
    start(PLAYS); tap('Dictate'); fits('the words come as they are said', lambda: words('шины')); shot('words')
    shell('settings put system user_rotation 1'); time.sleep(1.5); fits('turned, it goes on listening', lambda: seen('Stop dictation') and words('тормоза')); shot('turned'); shell('settings put system user_rotation 0'); time.sleep(1)
    fits('to the end', lambda: words('колесо')); tap('Stop dictation'); fits('in the field', lambda: seen('Send', 'Dictate') and words('шины', 'колесо')); shot('field')
    tap('Send'); fits('and sent', lambda: 'велосипеда' in chat())

    start(PLAYS); tap('Dictate'); fits('once more', lambda: words('шины')); held(True); fits('a call', lambda: seen('Not recording')); shot('call'); held(False)
    fits('it is over', lambda: seen('Stop dictation') and not seen('Not recording')); tap('Send'); fits('sent right away, once the last words are there', lambda: chat().count('Heard: Купить') >= 2, 30)

    start(PLAYS); tap('Dictate'); fits('and once more', lambda: words('шины')); off('relay'); fits('no connection', lambda: seen('No connection'), 40); shot('offline'); on('relay')
    fits('all that was said meanwhile is there', lambda: words('шины', 'тормоза', 'колесо'), 90)
    shell('input keyevent HOME'); time.sleep(4); start(); fits('left: heard to the end, and in the field', lambda: seen('Dictate', 'Send') and words('шины', 'колесо')); shot('left')

def ending():
    def again(*more):
        """Android ends the app when a leave is taken back, and it may open on its first page."""
        start(*DEBUG, *more); fits('open again', lambda: seen('General chat') or seen('Dictate')); tap('city-bike') if seen('General chat') else None
    allow(False); again()
    tap('Dictate'); tap("Don’t allow"); time.sleep(1.5)
    if not seen('Open the settings'): tap('Dictate'); tap("Don’t allow") # one that's taken back counts as a no already, on some versions
    fits('not allowed: the way to the settings', lambda: seen("can't use the microphone", 'Open the settings')); shot('refused'); tap('Cancel')
    shell('settings put system font_scale 2.0; wm density 540'); allow(True); again(PLAYS); tap('Dictate'); fits('the largest letters on a narrow phone', lambda: seen('Stop dictation', 'Send', 'Discard dictation')); time.sleep(2); shot('large'); tap('Discard dictation')
    shell('settings put system font_scale 1.0; wm density reset'); time.sleep(1)
    shell('input keyevent BACK'); tap('Settings'); tap('Dictation'); fits('the models to choose from', lambda: seen('GigaAM v4', 'Downloaded')); shot('models')

run(main)
