#!/usr/bin/env python3
"""Deleting the computer's email from the Android app (docs/devices.md), on this copy's emulator against a relay and two servers of its own.
  tools/android.sh run && tools/android-email.py <dir with relayd and lunokod> [port]
Pictures go to <dir>/shots, the last ones in Russian."""
import json, re, subprocess, sys, urllib.request
sys.dont_write_bytecode = True
from android_check import *

MAIL = 'vera@example.com'
sent = 0
def sign_in(b):
    global sent
    while time.time() < sent + 62: shell('true'); time.sleep(5) # the relay sends an address one letter a minute; an emulator nobody calls is shut down
    sent = time.time()
    if os.path.exists(S + '/letter'): os.remove(S + '/letter')
    p = subprocess.Popen([S + '/lunokod', 'login', MAIL], env={**os.environ, **env(b)}, stdout=subprocess.DEVNULL)
    token = fits(f'{b}: the letter', lambda: os.path.exists(S + '/letter') and re.search(r'/signin#(\S+)', open(S + '/letter').read()))[1]
    urllib.request.urlopen(urllib.request.Request(f'http://127.0.0.1:{PORT}/v1/signin/confirm', json.dumps({'token': token}).encode()))
    assert p.wait(20) == 0
def on_relay():
    return any(MAIL.encode() in open(os.path.join(d, f), 'rb').read() for d, _, fs in os.walk(S + '/data') for f in fs)

def main():
    links = stage('a', 'b'); sign_in('a'); sign_in('b'); assert on_relay()
    start(*DEBUG); opens(links['a']); tap('Connect')
    fits('tied', lambda: seen('MacBook Pro', 'city-bike'), 30)
    tap('Settings'); fits('the settings', lambda: seen('Email')); tap('Email')
    fits('signed in, with the button', lambda: seen(MAIL, 'Delete the email from the server'), 90); shot('email')

    off('a'); tap('Delete the email from the server')
    fits('the computer is off: what to do', lambda: seen('turn this computer on and come back here'), 60); shot('off')
    n = connected(); on('a'); fits('it is back', lambda: connected() > n, 40)

    tap('Delete the email from the server')
    fits('asked, for two computers', lambda: seen(f'Delete {MAIL}?', '2 computers are signed in')); shot('asked')
    tap('Cancel'); fits('no is no', lambda: seen(MAIL, 'Sign out') and on_relay())
    tap('Delete the email from the server'); tap('Delete')
    fits('deleted', lambda: seen("Deleted from Lunokod's server", MAIL)); shot('gone')
    assert not on_relay(), 'the relay still has it'
    fits('the other computer is out too', lambda: MAIL not in sh(S + '/lunokod', 'login', env=env('b'), quiet=True))
    tap('Sign in with an email'); fits('the page asks for an email', lambda: seen('Send the letter'))

    sign_in('a'); shell(f'cmd locale set-app-locales {APP} --locales ru')
    fits('signed in anew, in Russian', lambda: seen(MAIL, 'Удалить почту с сервера'), 90); shot('email-ru')
    tap('Удалить почту с сервера'); fits('asked, for this one alone', lambda: seen('только этот компьютер')); shot('asked-ru')
    tap('Удалить'); fits('deleted', lambda: seen('Удалена с сервера Lunokod')); shot('gone-ru')
    assert not on_relay()
    shell('input keyevent BACK'); shell('input keyevent BACK'); fits('still tied, the projects are there', lambda: seen('MacBook Pro', 'city-bike'))

if __name__ == '__main__':
    try: run(main)
    finally: shell(f'cmd locale set-app-locales {APP} --locales ""', quiet=True)
