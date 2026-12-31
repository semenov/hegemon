#!/usr/bin/env python3
"""Writing in a chat on Android, tried on this copy's emulator against a relay and a server of its own, with a stand-in for Claude (docs/android.md,
Writing in a chat): send, the queue, Stop, ready answers, the agent's questions and permissions, the draft and what isn't sent through the app's end, a project's first message.
  tools/android.sh run && tools/android-writing.py <dir with relayd, hegemon and client.test> [port]
As android-connection.py; some three minutes, or one with `short` after the port: only a project's first message, with the keyboard."""
import json, os, re, sys, time
sys.dont_write_bytecode = True
from android_check import *

def said(text):
    """The numbers under which the computer has it, on its disk a second later: the chat's file and its tail."""
    out = ''
    for end in ('json', 'tail'):
        try: out += open(f"{S}/a/state/chats/{CHAT['a']}.{end}").read()
        except OSError: pass
    return set(re.findall(r'"id":"(u-[^"]+)","kind":"user","text":"' + text, out))
def write(text): # `input text` takes neither quotes nor newlines well: spaces are %s, the rest goes in quotes
    x0, y0, x1, y1 = fits('the field is there', field); shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.6)
    shell("input text '" + text.replace(' ', '%s') + "'"); time.sleep(0.4)
def field():
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml', quiet=True)
    m = re.findall(r'class="android.widget.EditText"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out)
    return tuple(map(int, m[-1])) if m else None
def send(text): write(text); tap('Send')
def does(*steps):
    """Said from another device, `input` can't type this. The chat isn't pulled to what nobody here waited for: the button leads there."""
    call('a', dict(TOWER_SEND_TEXT='<<<' + json.dumps(steps) + '>>>')); time.sleep(0.7)
    if seen('To the end of the chat'): tap('To the end of the chat')
def away():
    shell('input keyevent HOME'); time.sleep(1.5); shell(f'am kill {APP}')
    fits('Android has ended the app', lambda: not shell(f'pidof {APP}', quiet=True).strip())
def files(d): return shell(f"run-as {APP} sh -c 'cat no_backup/{d}/*.json no_backup/{d}/*/*.json 2>/dev/null'", quiet=True)

def main():
    links = stage('a')
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike'))
    tap('city-bike'); fits('the chat is open', lambda: seen('Claude', 'лёгкий гибрид')); shot('chat')
    send('Which tyres'); fits('sent, and answered', lambda: seen('Which tyres', 'Heard: Which tyres'), 40)
    fits('once, and nothing is left of it here', lambda: len(said('Which tyres')) == 1 and not files('outbox'))

    does({'cmd': 'sleep 40'}, {'say': 'Slept.'}); fits('at work: the button stops it', lambda: seen('Stop', 'Queue a message'))
    send('And the bell'); fits('it waits in line', lambda: seen('Queued, Claude will read it next')); shot('queue')
    tap('Stop'); fits('stopped, and the next one is answered', lambda: seen('Heard: And the bell'), 40)

    does({'say': 'I looked at both.\n\nWhich colour?\n\n- → Black\n- → Red'}); fits('a question with ready answers', lambda: seen('Which colour?', 'Black', 'Red') and not seen('Stop')); time.sleep(1.5); shot('question')
    tap('Red'); fits('answered by a tap', lambda: seen('Heard:') and said('Red'), 40)

    does({'ask': 'AskUserQuestion', 'input': {'questions': [{'question': 'Which lock?', 'header': 'Lock', 'multiSelect': False, 'options': [{'label': 'Folding', 'description': 'Fits the frame'}, {'label': 'Chain', 'description': ''}]}]}})
    fits("the agent's own question", lambda: seen('Which lock?', 'Folding', 'Something else')); time.sleep(1); shot('asked')
    tap('Chain'); fits('the agent has the answer', lambda: seen('You said: Chain'))
    does({'ask': 'ExitPlanMode', 'input': {'plan': 'Paint the frame.'}}); fits('a permission', lambda: seen('Allow', "Don't allow")); shot('permission')
    off('relay'); fits('no connection', lambda: seen('ffline') or seen('Connecting') or seen("can't") or seen('No '), 40); tap('Allow')
    fits("not said to be allowed when nobody heard it", lambda: seen("wasn't sent") and not seen('Allowed'), 60); shot('unsent-answer')
    write('Paint it green'); tap('Send'); fits('a message without a connection', lambda: seen('Send again', 'Remove'), 60); shot('not-sent')
    assert 'Paint it green' in files('outbox')
    write('A draft of more'); time.sleep(0.5); away(); start(*DEBUG)
    fits('both are there after the app was ended', lambda: seen('Paint it green', 'Send again', 'A draft of more'), 30); shot('after')
    n = connected(); on('relay'); fits('connected again', lambda: connected() > n, 90) # the server too waits between two tries; fits('nothing goes by itself', lambda: seen('Send again') and not said('Paint it green'))
    tap('Allow'); fits('allowed now', lambda: seen('You said: allow'), 30)
    tap('Send again'); fits('sent again, once', lambda: seen('Heard: Paint it green') and len(said('Paint it green')) == 1, 40); assert not files('outbox')
    assert seen('A draft of more')

    shell('settings put system user_rotation 1'); fits('turned: the draft is there', lambda: seen('A draft of more')); shot('turned'); shell('settings put system user_rotation 0'); time.sleep(1)
    shell('settings put system font_scale 2.0; wm density 540'); time.sleep(2); shot('large'); fits('the largest letters on a narrow phone', lambda: seen('A draft of more', 'Send')); shell('settings put system font_scale 1.0; wm density reset'); time.sleep(1.5)
    # Ended while the message is on its way
    tap('Send'); shell(f'am force-stop {APP}'); time.sleep(1); start(*DEBUG); tap('city-bike') if not seen('Message') else None
    fits('either there or not sent, never gone', lambda: seen('A draft of more'), 30); print('   on the computer:', len(said('A draft of more')), flush=True)
    shell('input keyevent BACK'); time.sleep(1); beginning()

def beginning():
    os.makedirs(S + '/a/projects/garden', exist_ok=True); time.sleep(3); shell('input swipe 500 1700 500 500'); time.sleep(1)
    tap('Other projects · 1'); fits('a project without a chat', lambda: shell('input swipe 500 1500 500 900') is not None and seen('garden'), 30); time.sleep(1)
    tap('garden'); fits('its first page', lambda: seen('garden', 'Empty project', 'Message')); time.sleep(1.5); shot('first')
    write('Dig a pond'); shot('keyboard')
    def up(): return int(re.search(r'\d+x(\d+)', shell('wm size'))[1]) - field()[3]
    fits('the field is over the keyboard', lambda: 'mInputShown=true' in shell('dumpsys input_method') and up() > 500)
    tap('Send'); fits('its chat is made and answers', lambda: seen('Dig a pond', 'Heard: Dig a pond'), 40); shot('made')
    shell('input keyevent BACK'); fits('back leads to the list', lambda: seen('garden', 'city-bike'))

def short():
    links = stage('a'); start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike')); beginning()

shell('settings put secure show_ime_with_hard_keyboard 1')
run(short if 'short' in sys.argv else main)
