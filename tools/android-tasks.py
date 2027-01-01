#!/usr/bin/env python3
"""Tasks and the inbox on Android, tried on this copy's emulator against a relay and a server of its own with the chats and tasks of stage-inbox.py
(docs/android.md, Tasks and the inbox): what waits, answered from there; a task's page with its comments, started, cancelled, returned; search and history.
  tools/android.sh run && tools/android-tasks.py <dir with relayd, lunokod and client.test> [port]      (lunokod also as backend/lunokod)
Three and a half minutes; with `attached` after the port only what goes with a comment, two and a half; with `pictures` those of questions, a minute; with `once` the number of tasks at once, half a minute. Its screenshots are in <dir>/shots."""
import json, os, re, shutil, sys, time
sys.dont_write_bytecode = True
from android_check import *
M = 60000

def fill(*more):
    sh('python3', here + '/stage-inbox.py', S + '/a', *more); shutil.copy(S + '/a/bin/claude', S + '/bin/claude')
    now = int(time.time() * 1000)
    for i, (key, title, text) in enumerate([('w1fence', 'Mend the fence', 'Mend the fence by the gate.\n\nThe boards lie in the shed.'), ('w2lawn', 'Sow the lawn', 'Sow the lawn anew by the house.')]):
        json.dump(dict(id='T-' + key, key='hgm-' + key, auto=False, project='garden', order=5 + i, updated=now, model='haiku', status='new', title=title, text=text, created=now - 50 * M, by='chat', events=[dict(at=now - 50 * M, kind='added', text='chat')]), open(f'{S}/a/state/tasks/hgm-{key}.json', 'w'))
def back(): shell('input keyevent BACK'); time.sleep(0.7)
def down(): shell('input swipe 500 1500 500 700 400'); time.sleep(0.6)
def clear(text):
    """Seen above the box one writes in: what lies under it is on the screen for a script too, and the tap went into the box (hgm-j3byf6)."""
    s = screen(); foot = min([b[1] for t, b in s if t in ('Attach', 'Прикрепить')] or [9999]) - 150
    return any(t == text and b[3] < foot for t, b in s)
def lies(key): return json.load(open(f'{S}/a/state/tasks/hgm-{key}.json'))
def write(text):
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml', quiet=True)
    x0, y0, x1, y1 = map(int, re.findall(r'class="android.widget.EditText"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out)[-1])
    shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.6); shell("input text '" + text.replace(' ', '%s') + "'"); time.sleep(0.4)

def lying(): return len(shell(f'run-as {APP} ls no_backup/enclosed 2>/dev/null', quiet=True).split())
def attach():
    """A file and a secret go into the field."""
    tap('Attach'); time.sleep(0.5); tap('Files'); fits("the system's files", lambda: seen('Plan.txt') or seen('Downloads', 'Recent'), 30)
    if not seen('Plan.txt'): tap('Show roots'); tap('Downloads')
    tap('Plan.txt'); fits('the file is there', lambda: seen('Plan.txt', 'Remove') and lying() == 1)
    tap('Attach'); time.sleep(0.5); tap('Secret'); fits('the page of a secret', lambda: seen('Token, key or password')); time.sleep(1); shell("input text 's3cret-value'"); time.sleep(0.5)
    tap('Add'); fits('a secret, without its value', lambda: seen('12 characters') and not seen('s3cret'))

def attached():
    """What goes with a comment, under a question and under a task."""
    links = stage('a', fill=fill)
    open(S + '/Plan.txt', 'w').write('the plan\n' * 2000); adb('push', S + '/Plan.txt', '/sdcard/Download/Plan.txt'); shell('content call --uri content://media --method scan_volume --arg external_primary', quiet=True)
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('Inbox: 4')); shell(f'am start -W -n {APP}/.TestClip')
    tap('Inbox: 4'); tap(fits('the inbox', lambda: next((t for t, _ in screen() if t.startswith('Buy atlas-maps.com')), None))); fits('a question', lambda: seen('What happened', 'Attach'))
    attach(); write('And after the first year'); shell('input keyevent 279'); fits('a pasted picture', lambda: lying() == 2); time.sleep(0.5); shot('question-attached')
    tap('Send'); fits('the agent answers under it', lambda: seen('it costs 14 dollars a year'), 60); fits('what came with it is under the words', lambda: seen('1 picture · Plan.txt · a secret') and lying() == 0); shot('question-said')
    back(); back(); tap('Tasks'); tap('Water the garden without us'); fits("a task's page", lambda: seen('Set by:', 'Attach'))
    attach(); shot('task-attached'); tap('Send'); fits('a comment without words', lambda: lying() == 0 and seen('Plan.txt · a secret') and not seen('Remove'), 60); time.sleep(1); shot('task-said')
    e = [e for e in lies('b3wait')['events'] if e.get('with')][-1]['with']; assert e['files'][0]['name'] == 'Plan.txt' and e['secrets'] == 1, e

def pictures():
    """Each at its answer, looked at large and chosen there; one long sheet."""
    links = stage('a', fill=lambda: fill('pictures'))
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('Inbox: 7')); tap('Inbox: 7'); fits('the inbox', lambda: seen('Which icon shall Compass')); time.sleep(3); shot('pictures-inbox')
    tap(next(t for t, _ in screen() if t.startswith('Which of the four'))); fits('a sheet', lambda: seen('Show all')); time.sleep(3); shot('pictures-sheet'); back()
    tap(next(t for t, _ in screen() if t.startswith('Which first screen'))); fits('three with long names', lambda: seen('Large cards, two in a row')); time.sleep(2); shot('pictures-three'); back()
    tap(next(t for t, _ in screen() if t.startswith('Which icon shall'))); fits('an icon at each answer', lambda: seen('The compass', 'The needle')); time.sleep(2); shot('pictures-icons')
    shell('input tap 300 1100'); fits('large, with its answer', lambda: seen('1 / 4', 'The compass')); time.sleep(1); shot('pictures-large')
    tap('The compass'); fits('chosen', lambda: seen('Waiting for you · 6')); shot('pictures-chosen')

def main():
    links = stage('a', fill=fill)
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('what waits is on the main screen', lambda: seen('May the agent run this command?', '1 more', 'Needs you')); shot('home')
    tap('Inbox: 4'); fits('the inbox', lambda: seen('Waiting for you · 4', 'Important · 1')); time.sleep(0.8); shot('inbox')
    tap('May the agent run this command?') if seen('May the agent run this command?') else tap(next(t for t, _ in screen() if 'rm -rf' in t))
    fits('a permission, whole', lambda: seen('Allow', "Don't allow", 'rm -rf')); time.sleep(0.8); shot('permission')
    tap("Don't allow"); fits('answered: it left the list', lambda: seen('Waiting for you · 3')); time.sleep(1)

    tap(next(t for t, _ in screen() if t.startswith('Buy atlas-maps.com'))); fits('a question with its parts', lambda: seen('What happened', 'What is needed from you')); time.sleep(0.8); shot('question')
    write('And after the first year'); tap('Send'); fits('asked back, and the agent answers under it', lambda: seen('it costs 14 dollars a year'), 40); shot('discussed')
    shell('input swipe 500 700 500 1900 200'); shell('input swipe 500 700 500 1900 200'); time.sleep(1)
    for _ in range(3):
        if clear('Yes, buy and move'): break
        down()
    tap('Yes, buy and move'); fits('decided: the page is closed', lambda: seen('Waiting for you · 2')); time.sleep(1); down(); down()
    fits('both lie under Closed with how they ended', lambda: seen('You: Yes, buy and move', "You didn't allow it")); shot('closed'); back()

    fits('the main screen says so', lambda: seen('Inbox: 2')); tap('Tasks'); fits('all tasks', lambda: seen('Needs you · 1', 'Not started · 2', 'Water the garden without us')); time.sleep(0.8); shot('tasks')
    tap('Water the garden without us'); fits("a task's page", lambda: seen('Set by:', 'Question')); time.sleep(0.8); shot('task')
    for _ in range(9):
        if seen('Comments'): break
        down()
    down(); shot('comments'); assert seen('How long does the hose last?') or seen('steps of Claude')
    back(); tap('Mend the fence'); fits("one that hasn't begun", lambda: seen('Not started yet', 'Auto-start', 'Change')); time.sleep(0.6); shot('new')
    tap('More'); tap('Start now'); fits('its agent is at it', lambda: lies('w1fence')['status'] != 'new' or lies('w1fence').get('session')); fits('and the page says so', lambda: not seen('Not started yet')); time.sleep(3); shot('started')
    tap("Task's chat"); fits("the task's chat", lambda: seen('Write to Claude', 'Mend the fence')); time.sleep(1); shot('session'); back(); back()

    down(); tap('Sow the lawn'); fits('the other one', lambda: seen('Not started yet')); tap('More'); tap('Cancel the task'); fits('asked why', lambda: seen('Cancel the task?', 'Why (optional)')); shot('cancel')
    write('Too late in the year'); tap('Cancel the task'); fits('cancelled, with the reason', lambda: seen('Return to work', 'Too late in the year', 'You cancelled it') and lies('w2lawn').get('cancelled'))
    tap('Return to work'); fits('returned', lambda: seen('Not started yet') and lies('w2lawn')['status'] == 'new' and not lies('w2lawn').get('cancelled')); tap('Change'); fits('its project\'s chat, with the number in the field', lambda: seen('hgm-w2lawn')); time.sleep(1); shot('change')
    back(); back(); fits('back to the page, the first back puts the keyboard away', lambda: seen('Not started yet')); back(); shell('input swipe 500 700 500 1900 200'); time.sleep(0.6)

    write('beds'); fits('found among the finished', lambda: seen('A plan of the beds') and not seen('Sow the lawn')); shot('found'); back(); back()
    if not seen('Inbox: 2'): back()
    tap('done today'); fits('the history', lambda: seen('Done tasks', 'A plan of the beds')); shot('done'); back()
    tap('Activity'); fits('what happened', lambda: seen('Water the garden without us')); time.sleep(0.6); shot('feed'); back()
    tap('garden'); fits("the project's chat: the ways to its questions and tasks", lambda: seen('Questions', 'tasks')); time.sleep(1); shot('chat')
    tap(next(t for t, _ in screen() if re.match(r'\d tasks', t))); fits("the project's tasks", lambda: seen('garden: tasks', 'Auto-start', 'At once')); time.sleep(0.6); shot('project')
    tap('At once'); fits('how many at once', lambda: seen('Tasks at once')); time.sleep(0.6); shot('at-once'); back()
    tap('Water the garden without us'); shell('settings put system font_scale 2.0; wm density 540'); time.sleep(2.5); shot('large'); down(); shot('large-2'); shell('settings put system font_scale 1.0; wm density reset; settings put system accelerometer_rotation 0; settings put system user_rotation 1'); time.sleep(4); shot('turned')
    shell('settings put system user_rotation 0'); time.sleep(1.5)
    for _ in range(9):
        if clear('The drip hose, 80 euros'): break
        down()
    tap('The drip hose, 80 euros'); fits('answered: the task goes on', lambda: lies('b3wait')['status'] != 'needs_you')

def once():
    """How many tasks go at once, by − and +, and it's the server's then."""
    links = stage('a', fill=fill); g = S + '/a/projects/garden'; os.makedirs(g, exist_ok=True); open(g + '/beds.txt', 'a').write('beds\n') # with git in its own folder its tasks may go side by side
    sh('sh', '-c', f'cd {g} && git init -q && git add -A && git -c user.name=t -c user.email=t@example.com commit -qm beds')
    start(*DEBUG); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('garden')); tap('garden'); fits('its chat', lambda: seen('Questions', 'tasks')); time.sleep(1)
    tap(next(t for t, _ in screen() if re.match(r'\d tasks', t))); fits("the project's tasks", lambda: seen('garden: tasks', 'At once')); tap('At once'); fits('the choice', lambda: seen('Tasks at once', 'One fewer', 'One more')); time.sleep(0.6); shot('once')
    def number(): return next((int(t) for t, b in reversed(screen()) if t.isdigit() and b[3] > 1200), None) # the large one, in the panel
    was = number(); x = {n: next(b for t, b in reversed(screen()) if t == n) for n in ('One fewer', 'One more')}
    def press(n, k): x0, y0, x1, y1 = x[n]; shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}; ' * k)
    press('One more', 1); fits('one more', lambda: number() == was + 1); press('One more', 1); fits('and one more', lambda: number() == was + 2); shot('once-more')
    def told(): return open(S + '/a.log').read().split('lunokod serve:')[-1].count('/auto → 200') # on the disk it's much later, and the row lies under the panel
    fits('the server has it', lambda: told() in (1, 2)); time.sleep(1); press('One fewer', 1); fits('one fewer', lambda: number() == was + 1); press('One fewer', was + 4); fits('one at least, and the button rests', lambda: number() == 1 and seen('go one after another')); shot('once-one')
    time.sleep(2); back(); fits("the row says it, the server's word", lambda: seen('At once') and any(t == '1' for t, _ in screen())); assert told() >= 2, 'never sent'

shell('settings put secure show_ime_with_hard_keyboard 1')
run(once if 'once' in sys.argv else attached if 'attached' in sys.argv else pictures if 'pictures' in sys.argv else main)
