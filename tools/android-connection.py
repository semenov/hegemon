#!/usr/bin/env python3
"""The Android app's connection, tried on this copy's emulator against a relay and two servers of its own (docs/android.md, The connection):
tied by a link and by the digits, the list through breaks of every kind, another computer, the app ended by Android, taken off, forgotten.
  tools/android.sh run && tools/android-connection.py <dir with relayd, lunokod and client.test> [port]
client.test: `../tools/go.sh test -c -o <dir>/client.test .` in backend/; it changes the chats, by TestSend with a stand-in for Claude.
Pictures go to <dir>/shots. Prints a line for each check, some two minutes; fails at the first that isn't so."""
import json, os, re, shutil, sys, threading, time
sys.dont_write_bytecode = True
from android_check import *

def names(): return [d['name'] for d in json.load(open(f'{S}/a/state/devices.json'))]
def mine():
    """This phone as the computer calls it: "... 2" when one of the same name was there from an earlier run."""
    called = shell('settings get global device_name').strip()
    return [n for n in names() if n.startswith(called)][-1]

def main():
    for d in ('newcomer', 'while-away'): shutil.rmtree(f'{S}/a/projects/{d}', ignore_errors=True) # of an earlier run
    links = stage('a', 'b')

    start(*DEBUG)
    fits('the first page', lambda: seen('Scan the code')); shot('first')
    opens(links['a'])
    fits('a link through another server is asked about', lambda: seen('Connect to MacBook Pro?', "not Lunokod's own")); shot('asked')
    tap('Cancel'); fits('no is no', lambda: seen('Scan the code') and connected() == 0)
    opens(links['a']); tap('Connect')
    fits('tied by the link, the projects are there', lambda: seen('MacBook Pro', 'city-bike', 'notes')); shot('list')
    key = shell(f'run-as {APP} ls -l no_backup/keys', quiet=True); assert ID['a'] in key, key

    call('a', dict(LUNOKOD_SEND_TEXT='<<<[{"cmd":"sleep 1"},{"say":"The first change."}]>>>'))
    fits('an answer changes the list', lambda: rows()[CHAT['a']].get('preview', '').startswith('The first change') and seen('The first change'))
    fits('what came as changes is what the whole has', same)
    os.makedirs(S + '/a/projects/newcomer'); fits('a new folder on the computer', lambda: folder('newcomer') and seen('Other projects · '))

    n = connected(); off('a'); fits('the server is gone: the reason is said, the list stays', lambda: seen('MacBook Pro is offline', 'city-bike'), 30); shot('offline')
    shell('input keyevent HOME'); fits('Android has ended the app', lambda: shell(f'am kill {APP}') is not None and not shell(f'pidof {APP}', quiet=True).strip())
    os.makedirs(S + '/a/projects/while-away'); start(*DEBUG)
    fits('started without a connection: the last list', lambda: seen('MacBook Pro is offline', 'city-bike'))
    n = connected(); on('a'); fits('the server is back: what was missed', lambda: connected() > n and folder('while-away'), 30)

    n = connected(); off('relay'); time.sleep(2); on('relay'); fits('the relay was started anew', lambda: connected() > n, 30)
    n = connected(); shell('svc wifi disable'); fits('from Wi-Fi to mobile: connected anew at once', lambda: connected() > n)
    n = connected(); shell('cmd connectivity airplane-mode enable'); time.sleep(3); shell('cmd connectivity airplane-mode disable'); shell('svc wifi enable'); fits('after the airplane mode', lambda: connected() > n, 40)
    time.sleep(4); n = same()
    for i, how in enumerate(('svc wifi disable', 'user_rotation 1', 'svc wifi enable', 'user_rotation 0')): # in the middle of an answer
        t = threading.Thread(target=call, args=('a', dict(LUNOKOD_SEND_TEXT='<<<[{"say":"%s"},{"cmd":"sleep 1"},{"say":"Change %d of four."}]>>>' % ('word ' * 60, i))))
        t.start(); time.sleep(1.5); shell(how if 'svc' in how else 'settings put system ' + how); t.join()
        fits(f'an answer, and {how} in its middle', lambda: rows()[CHAT['a']].get('preview', '').startswith(f'Change {i} '))
    fits('still what the whole has', lambda: same() > n)

    # Another computer, by its digits
    tap('Settings'); fits('the settings', lambda: seen('Language')); shell('input swipe 500 2000 500 300 200; sleep 1; input swipe 500 2000 500 300 200; sleep 1'); tap('Add a computer'); tap('Type the digits')
    code = re.search(r'\d{3} \d{3} \d{3}', cli('b', 'pair', '--no-wait'))[0]
    shell('input text ' + code.replace(' ', '')); time.sleep(1); shot('digits'); tap('Connect')
    fits('tied by the digits, over to it', lambda: seen('base', 'backups', 'monitoring'), 30)
    tap('base'); fits('both in the menu, each with how it is', lambda: seen('MacBook Pro', 'base', 'Waiting for you')); shot('two')
    tap('MacBook Pro'); fits('back to the first', lambda: seen('MacBook Pro', 'city-bike'))

    # The background
    socket = lambda: log().count('letting the connection go: nobody looks') == 2 # the other computer's, left a moment ago, and this one's
    left = time.time(); shell('input keyevent HOME'); fits('a while in the background: the socket is closed', socket, 30); assert time.time() - left > 9, 'too soon'
    n = connected(); start(); fits('back: connected at once', lambda: connected() > n, 5)

    name = mine(); cli('a', 'devices', 'revoke', name)
    fits('taken off the list: said at once', lambda: seen('no longer connected to MacBook Pro', 'Connect again', 'city-bike')); shot('removed')
    opens(link('a')); tap('Connect'); fits('a new code brings it back', lambda: seen('MacBook Pro', 'city-bike') and not seen('no longer'), 30)
    name = mine(); tap('Settings'); tap('Forget this Mac'); tap('Forget')
    fits('forgotten: the other one is there', lambda: seen('base', 'backups'))
    left = shell(f'run-as {APP} ls no_backup/keys no_backup/lists', quiet=True); assert ID['a'] not in left and ID['b'] in left, left
    fits('and the computer has taken this phone off', lambda: name not in names())

if __name__ == '__main__': run(main) # tools/android-push.py takes what's above
