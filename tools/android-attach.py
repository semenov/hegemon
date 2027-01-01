#!/usr/bin/env python3
"""What goes with a message on Android, the model and "Share", tried on this copy's emulator against a relay and a server of its own
(docs/android-attach.md): the system's pickers, a pasted picture, a secret, the model with the keyboard closed, sharing with and without a connection.
  tools/android.sh run && tools/android-attach.py <dir with relayd, lunokod and client.test> [port]
As android-writing.py; with `writing`, `sharing` or `again` (Android closes us with the page open) after the port only that, about a minute each; with `sharp` a sent screenshot as the chat shows it, half a minute: look at shots/sharp.png."""
import json, os, re, subprocess, sys, time
sys.dont_write_bytecode = True
from android_check import *

def state(what='chats'):
    out = ''
    for d, _, fs in os.walk(f'{S}/a/state/{what}'):
        for f in fs:
            try: out += open(os.path.join(d, f), errors='replace').read()
            except OSError: pass
    return out
def keyboard(): return 'mInputShown=true' in shell('dumpsys input_method')
def lying(): return len(shell(f'run-as {APP} ls no_backup/enclosed 2>/dev/null', quiet=True).split())
def first(*names): return next((n for n in names if seen(n)), None)
def share(*extra): shell(f'am start -W -a android.intent.action.SEND -n {APP}/.ShareActivity ' + ' '.join(extra))
def pick(n): # the photo picker's own page: its pictures are said as "Photo taken on ..."
    def there(): return [b for t, b in screen() if t.startswith(('Photo taken', 'Media taken'))]
    was = []
    def still(): nonlocal was; b = there(); ok = b and b == was; was = b; return ok and b # it slides in, and a tap before that hits nothing
    b = fits('the system shows the photos', still, 30)
    for x0, y0, x1, y1 in b[:n]: shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.5)

def main():
    os.makedirs(f'{S}/a/state', exist_ok=True)
    levels = [dict(id=x) for x in ('low', 'medium', 'high', 'xhigh', 'max')]
    json.dump([dict(value='default', displayName='Default (recommended)', description='Opus 5.6 · the best', resolvedModel='claude-opus-5-6', levels=levels, level='high'),
        dict(value='claude-opus-5-6', displayName='Opus 5.6', resolvedModel='claude-opus-5-6', levels=levels, level='high'),
        dict(value='claude-sonnet-5-6', displayName='Sonnet 5.6', resolvedModel='claude-sonnet-5-6', levels=levels, level='high'),
        dict(value='claude-haiku-5-5', displayName='Haiku 5.5', resolvedModel='claude-haiku-5-5')], open(f'{S}/a/state/models.json', 'w'))
    from_here = os.path.join(here, '../ios/Lunokod/Assets.xcassets/AppIcon.appiconset/icon.png')
    links = stage('a')
    shell('mkdir -p /sdcard/Pictures /sdcard/Download'); adb('push', from_here, '/sdcard/Pictures/icon.png'); open(S + '/Plan.txt', 'w').write('the plan\n' * 2000); adb('push', S + '/Plan.txt', '/sdcard/Download/Plan.txt')
    shell('content call --uri content://media --method scan_volume --arg external_primary', quiet=True)
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike'))
    if 'again' in sys.argv: return again()
    if 'sharp' in sys.argv: return sharp()
    if 'sharing' not in sys.argv: writing()
    if 'writing' not in sys.argv: sharing(); again()

def writing():
    shell(f'am start -W -n {APP}/.TestClip'); tap('city-bike'); fits('the chat is open', lambda: seen('Attach', 'Message')); time.sleep(1.5); shot('rest'); print('  ', [t for t, _ in screen()][-6:], flush=True)

    name = next(t for t, _ in reversed(screen()) if re.search('Opus|Sonnet|Default|Haiku', t)); tap(name)
    fits('the models, without the keyboard', lambda: seen('Haiku 5.5', 'Effort') and not keyboard()); time.sleep(0.7); shot('models')
    tap('Sonnet 5.6'); tap('Low'); tap('Done'); fits('its name is in the composer', lambda: seen('Sonnet 5.6 · Low') and not keyboard())
    fits('the computer has it', lambda: 'claude-sonnet-5-6' in state()); time.sleep(0.5); shot('picked')

    tap('Attach'); fits('what can be attached', lambda: seen('Photos', 'Camera', 'Files', 'Secret')); time.sleep(0.5); shot('attach')
    tap('Photos'); pick(2); n = fits('the picker\'s button', lambda: next((t for t, _ in screen() if re.match(r'(Add|Done)', t)), None)); tap(n)
    fits('two pictures in the field', lambda: lying() == 2 and seen('Remove')); time.sleep(1)
    tap('Attach'); time.sleep(0.5); tap('Files'); fits("the system's files", lambda: seen('Plan.txt') or seen('Downloads', 'Recent'), 30); shot('files')
    if not seen('Plan.txt'): tap('Show roots'); tap('Downloads')
    tap('Plan.txt'); fits('the file is there', lambda: seen('Plan.txt', 'Remove') and lying() == 3)
    tap('Attach'); time.sleep(0.5); tap('Secret'); fits('the page of a secret', lambda: seen('Token, key or password', 'Paste')); time.sleep(1); shell("input text 's3cret-value'"); time.sleep(0.5); shot('secret')
    tap('Add'); fits('a secret, without its value', lambda: seen('12 characters') and not seen('s3cret')); time.sleep(0.5); shot('attached')
    lies = shell(f'run-as {APP} grep -rl s3cret . 2>/dev/null', quiet=True); assert not lies, 'the secret lies on the phone: ' + lies
    assert 'drafts' in shell(f'run-as {APP} grep -rl Plan.txt . 2>/dev/null', quiet=True), 'that search finds nothing at all'
    tap('Send'); fits('sent whole, nothing of it stays', lambda: lying() == 0 and 'Plan.txt' in state(), 60); time.sleep(1.5); shot('sent')
    assert open(subprocess.run(['find', S + '/a', '-name', '*Plan*.txt', '-type', 'f'], capture_output=True, text=True).stdout.split('\n')[0]).read() == 'the plan\n' * 2000

    x = fits('the field', lambda: next((b for t, b in screen() if t.startswith(('Message', 'Queue'))), None)); shell(f'input tap {(x[0] + x[2]) // 2} {(x[1] + x[3]) // 2}'); fits('the keyboard', keyboard); time.sleep(0.5); shot('open')
    shell('input keyevent 279'); fits('a pasted picture', lambda: lying() == 1); shot('pasted'); tap('Remove'); fits('put away', lambda: lying() == 0); shell('input keyevent BACK'); time.sleep(0.5)
    shell('settings put system font_scale 2.0; wm density 540'); time.sleep(2); shot('large'); fits('the largest letters on a narrow phone', lambda: seen('Attach', 'Dictate')); shell('settings put system font_scale 1.0; wm density reset'); time.sleep(1.5)

def sharing():
    share('-t text/plain', "--es android.intent.extra.SUBJECT 'A bell'", '--es android.intent.extra.TEXT https://example.com/bell'); fits('the page over that app', lambda: seen('Where to', 'New topic', 'city-bike', 'https://example.com/bell')); time.sleep(0.7); shot('share')
    tap('city-bike'); tap('Send'); fits('shared', lambda: 'example.com/bell' in state(), 30)
    id = re.search(r'_id=(\d+)', shell("content query --uri content://media/external/images/media --projection _id --where \"_display_name='icon.png'\""))[1]
    share('-t image/png', '--grant-read-uri-permission', f'--eu android.intent.extra.STREAM content://media/external/images/media/{id}', f'-d content://media/external/images/media/{id}'); fits('a picture shared', lambda: lying() == 1 and seen('Where to')); time.sleep(1); shot('share-picture')
    tap('Cancel'); fits('put away with its page', lambda: lying() == 0)
    share('-t text/plain', f'--eu android.intent.extra.STREAM content://{APP}.files/camera/photo.jpg'); fits("our own files aren't given to anybody", lambda: seen("Couldn't read what was shared.")); tap('Cancel')

    off('relay'); fits('no connection', lambda: 'connected' in log()); time.sleep(2)
    share('-t text/plain', '--es android.intent.extra.TEXT Later-please'); tap('Send'); fits('it will go later', lambda: seen('Will be sent later'), 70); shot('later')
    start(*DEBUG); fits('it waits over the list', lambda: seen('Shared, not sent yet') or (shell('input keyevent BACK') and False), 30); time.sleep(0.5); shot('waiting')
    shell('input keyevent HOME'); time.sleep(1.5); shell(f'am kill {APP}'); fits('the app is ended', lambda: not shell(f'pidof {APP}', quiet=True).strip())
    on('relay'); time.sleep(20); assert 'Later-please' not in state() + state('topics')
    shell(f'cmd jobscheduler run -f {APP} 1'); fits('the system wakes it, and it goes', lambda: 'Later-please' in state() + state('topics') + state('rooms'), 60)

def again():
    """Another app comes over the page, Android ends ours, and one goes back: what was sent isn't offered once more, what wasn't is."""
    def left_and_back(first=''):
        # In one go: a page that has sent closes by itself after some seconds
        out = shell(f'{first} am start -W -a android.settings.SETTINGS >/dev/null; sleep 1.2; am kill {APP}; sleep 0.5; echo "pid:$(pidof {APP})"; dumpsys activity activities | grep -c "Hist.*ShareActivity"', quiet=True)
        assert re.search(r'pid:\s+[1-9]', out), 'not ended, or the page had closed before: ' + out
        shell('input keyevent BACK'); time.sleep(4)
    share('-t text/plain', '--es android.intent.extra.TEXT Not-sent-yet'); fits('the page', lambda: seen('Where to', 'Not-sent-yet')); left_and_back()
    fits('what was not sent is still there', lambda: seen('Where to', 'Not-sent-yet')); tap('Cancel')
    # The computer is away, so the page is still sending when it's ended: once it has sent, it closes by itself in a second
    off('a'); time.sleep(1); share('-t text/plain', '--es android.intent.extra.TEXT Only-once'); fits('the page', lambda: seen('Where to', 'Only-once')); tap('city-bike'); x0, y0, x1, y1 = next(b for t, b in reversed(screen()) if t == 'Send')
    left_and_back(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}; sleep 0.5;'); shot('again'); again = seen('Where to'); on('a'); start(*DEBUG); fits('sent', lambda: 'Only-once' in state(), 60); assert not again, 'the page has come once more'

def sharp():
    shell('am start -W -a android.settings.SETTINGS >/dev/null; sleep 2; screencap -p /sdcard/Pictures/page.png; content call --uri content://media --method scan_volume --arg external_primary')
    id = re.search(r'_id=(\d+)', shell("content query --uri content://media/external/images/media --projection _id --where \"_display_name='page.png'\""))[1]
    share('-t image/png', '--grant-read-uri-permission', f'--eu android.intent.extra.STREAM content://media/external/images/media/{id}', f'-d content://media/external/images/media/{id}'); fits('a screenshot shared', lambda: lying() == 1 and seen('Where to')); tap('city-bike'); tap('Send')
    fits('sent', lambda: lying() == 0, 30); time.sleep(3); start(*DEBUG); tap('city-bike'); fits('the chat is open', lambda: seen('Attach', 'Message')); time.sleep(3); shot('sharp')

run(main)
