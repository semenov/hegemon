#!/usr/bin/env python3
"""Secrets on Android, tried on this copy's emulator against a relay and a server of its own, with a stand-in for Claude (docs/android-secrets.md): the cards, the phone's code
before a value, the screen closed to pictures, the clipboard emptied in a minute, a key given in the chat and on its page, the screen "Secrets".
  tools/android.sh run && tools/android-secrets.py <dir with relayd, lunokod and client.test> [port] [cards|screen]
The emulator gets the code 1234 for it and loses it at the end. Some two minutes, a minute of them the clipboard's; one part alone is shorter."""
import re, shutil, sys, time
sys.dont_write_bytecode = True
from android_check import *
VALUE = 'made-up-value-4711'

def bounds(text, last=True): return next((b for t, b in (reversed(screen()) if last else screen()) if text in t), None)
def press(text):
    x0, y0, x1, y1 = fits(f'«{text}» is there', lambda: bounds(text)); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}')
def unlock():
    fits('the phone asks for its code', lambda: seen('PIN') or seen('Show a secret')); time.sleep(0.8)
    shell('input text 1234; input keyevent ENTER')
def closed(): return 'SECURE' in ' '.join(re.findall(r'(?:fl|flags)=[^\n]*', shell(f"dumpsys window windows | grep -A14 'Window #.*{NAMES}.MainActivity'")))
def typed(text): time.sleep(0.8); shell(f"input text '{text}'"); time.sleep(0.4)
def clip():
    """What's on the clipboard, by pasting it into the chat's field; the field is emptied again."""
    tap('Message'); time.sleep(1); shell('input keyevent PASTE'); time.sleep(0.8); got = seen(VALUE)
    if got: shell('input keyevent MOVE_END' + ' DEL' * len(VALUE)) # Ctrl+A can't be pressed from here before Android 13
    if 'mInputShown=true' in shell('dumpsys input_method | grep mInputShown'): shell('input keyevent BACK')
    time.sleep(0.5); return got

def cards():
    h = S + '/lunokod'
    open(S + '/cards.sh', 'w').write(f"""cat {S}/value | {h} secret put DEMO_TOKEN; {h} secret give DEMO_TOKEN; printf file > key.pem; {h} secret give --file key.pem
echo 'The **maps** on the site want it.' | {h} secret ask MAPS_KEY; echo 'The shop sends letters with it.' | {h} secret ask MAIL_KEY""")
    call('a', dict(LUNOKOD_SEND_TEXT='<<<' + json.dumps([dict(cmd=f'sh {S}/cards.sh'), dict(say='The cards are here.')]) + '>>>')); time.sleep(2)
    if seen('To the end of the chat'): tap('To the end of the chat')
    fits('the cards are there', lambda: seen('A key is needed', 'MAIL_KEY'), 40); time.sleep(1); shot('cards')

    press('Token, key or password' if seen('Token, key or password') else 'Paste the key'); fits('the panel', lambda: seen('Done')); typed('made-up-key-1'); shot('typing'); tap('Done')
    fits('dots on the card', lambda: seen('The key, 13 characters')); tap('Give it to the agent'); fits('given', lambda: seen('Given to the agent')); shot('given')

    press('Questions'); press('A key is needed: MAPS_KEY'); fits('the other one on its page', lambda: seen('MAPS_KEY', 'Give it to the agent')); time.sleep(0.6); shot('inbox'); shell('input keyevent BACK'); time.sleep(0.8); shell('input keyevent BACK'); fits('back in the chat', lambda: seen('MAIL_KEY'))
    for _ in range(6):
        if seen('A secret for you') and bounds('A secret for you')[1] > 300: break
        shell('input swipe 540 900 540 1500 300'); time.sleep(0.7)
    assert not closed(), 'closed to pictures with nothing shown'
    tap('Show the secret'); unlock(); fits('shown', lambda: seen('Hide the secret')); assert closed(), 'not closed to pictures'
    shot('shown-closed'); tap('Hide the secret'); fits('hidden', lambda: seen('Show the secret')); fits('open to pictures again', lambda: not closed())
    tap('Show the secret'); fits('shown, and not asked again', lambda: seen('Hide the secret')); shell('input keyevent HOME'); time.sleep(2); assert closed(), 'the recents could have seen it'
    start(); fits('hidden as it was left', lambda: seen('Show the secret')); fits('open to pictures again', lambda: not closed())
    press('Share'); unlock(); fits("the system's own sheet", lambda: 'ChooserActivity' in shell('dumpsys activity activities | grep -i resumedactivity')); time.sleep(1); shot('shared'); shell('input keyevent BACK'); time.sleep(1)
    start(); fits('the chat again', lambda: seen('Show the secret'))
    tap('Copy'); fits('copied, or the code first', lambda: seen('For a minute') or seen('PIN') or seen('Show a secret'))
    if not seen('For a minute'): unlock()
    fits('copied', lambda: seen('For a minute')); at = time.time(); shot('copied'); time.sleep(8); assert clip(), 'not on the clipboard' # the system's own note of it lies over the field
    shell('input keyevent HOME'); time.sleep(max(0, 68 - (time.time() - at))); start(); time.sleep(1); assert not clip(), 'still on the clipboard'; print('    and is gone from it', flush=True)

def main():
    part = sys.argv[3] if len(sys.argv) > 3 else ''
    shutil.rmtree(S + '/a', ignore_errors=True) # last time's secrets
    links = stage('a'); h = S + '/lunokod'
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); tap('city-bike'); fits('the chat is open', lambda: seen('лёгкий гибрид'))
    shell('locksettings set-pin 1234')
    open(S + '/value', 'w').write(VALUE) # not in the message: what's looked for on the phone's disk would be there
    if part != 'screen': cards()
    else: sh('sh', '-c', f'cd {S}/a/projects/city-bike && cat {S}/value | {h} secret put DEMO_TOKEN', env=env('a'))
    if part == 'cards': return
    shell('am force-stop ' + APP); start(*DEBUG, "--es page '{\"type\":\"app.lunokod.Route.Secrets\",\"project\":\"city-bike\"}'")
    fits('the screen', lambda: seen('This project', 'DEMO_TOKEN', 'For all projects')); shot('secrets')
    tap('More for DEMO_TOKEN'); fits('the menu', lambda: seen('Rename', 'Delete')); time.sleep(0.6); shot('menu'); tap('For all projects'); time.sleep(1.5); shot('moved')
    tap('Add a secret'); fits('the new one', lambda: seen('New secret')); typed('made-up-two'); shell('input keyevent ENTER'); typed('Bot%stoken'); fits('its name', lambda: seen('BOT_TOKEN')); shot('new'); tap('Add')
    fits('added', lambda: seen('More for BOT_TOKEN')); tap('More for BOT_TOKEN'); tap('Delete'); fits('asked', lambda: seen('Delete BOT_TOKEN?')); shot('delete'); tap('Delete'); fits('deleted', lambda: not seen('BOT_TOKEN'))
    kept = shell(f"run-as {APP} sh -c 'grep -rlE \"{VALUE}|made-up\" . 2>/dev/null'", quiet=True).strip(); assert not kept, 'on the disk: ' + kept
    assert VALUE not in adb('logcat', '-d') and 'made-up' not in log(), 'in the log'; print('    nothing of it on the disk or in the log', flush=True)

def pinned():
    try: main()
    except BaseException: shell('input keyevent WAKEUP', quiet=True); shot('end'); raise
    finally: shell('locksettings clear --old 1234', quiet=True)
run(pinned)
