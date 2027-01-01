#!/usr/bin/env python3
"""A project's files, what a task changed and undoing it, sites, usage with the tasks' pace, the history's charts: on this copy's emulator, against a relay and servers of its
own (docs/android-files.md, docs/android-usage.md). "a" has the projects of stage-undo, stage-changes, stage-site, stage-usage and stage-stats, "b" is stage-pace.
  tools/android.sh run && tools/android-more.py <dir with relayd, lunokod and client.test> [port]
Five minutes; its screenshots are in <dir>/shots. Names of its parts after the port (usage, undo ...) run only those. With `hold` after the port it only stages, prints the links and stays until <dir>/stop appears: for looking around by hand."""
import json, os, re, shutil, sys, time
sys.dont_write_bytecode = True
for k in ('LUNOKOD_CHAT', 'LUNOKOD_TASK'): os.environ.pop(k, None) # what runs from here isn't a chat's
from android_check import *

def fill():
    A, C = S + '/a', S + '/c'
    for d in (A, S + '/b', C, S + '/data'): shutil.rmtree(d, ignore_errors=True)
    os.makedirs(S + '/data'); py = lambda f, *a: sh('python3', f'{here}/{f}.py', *a)
    py('stage-usage', A); [os.remove(f'{A}/state/chats/{n * 8}-1111-4222-8333-444444444444.json') for n in '12'] # those projects have chats below
    py('stage-undo', A, 'en'); py('stage-changes', C)
    # Both are of a "garden": this one becomes "beds"
    shutil.move(C + '/projects/garden', A + '/projects/beds')
    for d in ('chats', 'tasks'):
        for f in os.listdir(f'{C}/state/{d}'): open(f'{A}/state/{d}/{f}', 'w').write(re.sub(r'("(?:project|title)": ?)"garden"', r'\1"beds"', open(f'{C}/state/{d}/{f}').read()))
    os.makedirs(S + '/web', exist_ok=True); os.makedirs(A + '/projects/shop/web', exist_ok=True)
    if os.path.exists(S + '/web/node_modules'): shutil.copytree(S + '/web/node_modules', A + '/projects/shop/web/node_modules', symlinks=True)
    py('stage-site', A)
    if not os.path.exists(S + '/web/node_modules'): shutil.copytree(A + '/projects/shop/web/node_modules', S + '/web/node_modules', symlinks=True)
    py('stage-stats', A, '45', '6'); py('stage-pace', S + '/b')
def sites():
    """They outlive a server on purpose."""
    try: pids = [s['pid'] for s in json.load(open(S + '/a/state/sites.json')) if s.get('pid')]
    except FileNotFoundError: pids = []
    for p in pids:
        try: os.killpg(p, 15)
        except ProcessLookupError: pass

def hold():
    links = stage('a', 'b', fill=fill); start(*DEBUG); json.dump(links, open(S + '/links', 'w')); print('ready', flush=True)
    while not os.path.exists(S + '/stop'): time.sleep(0.5)
def back(): shell('input keyevent BACK'); time.sleep(0.8)
def down(): shell('input swipe 500 1800 500 1000 300'); time.sleep(0.6)
def home():
    for _ in range(8):
        if seen('Projects', 'Topics', 'Settings'): break
        back()
    for _ in range(3): shell('input swipe 500 700 500 1900 150')
    time.sleep(0.8)
def to(part):
    """Down to it, and in."""
    for i in range(9): # the last thing on a page stays at the bottom
        there = next((t for t, b in screen() if part in t and b[3] < (FOOT if i < 6 else 9999)), None)
        if there: time.sleep(0.4); return tap(there)
        down()
    sys.exit('nowhere: ' + part)
def link_at(row, x, y=33):
    """A word in a line of the answer: it's all one text to a reader."""
    x0, y0, _, _ = next(b for t, b in screen() if row in t); shell(f'input tap {x0 + x} {y0 + y}')
def garden(): return sh('git', '-C', S + '/a/projects/garden', 'log', '-1', '--format=%s').strip()

def first():
    fits('the main screen warns of a limit', lambda: seen("Won't last: Codex", 'done today')); time.sleep(1); shot('home')
def usage():
    tap('Usage'); fits('the limits', lambda: seen("Won't last until the reset: Codex", 'Runs out around')); shot('usage'); down(); fits('and what they go on', lambda: seen('38.6M'))
    to('More details'); fits('all of it by subscription and purpose', lambda: seen('38\u202f640\u202f444', 'OpenCode Go', 'Task work')); shot('details'); back()
    home(); tap('Usage'); to('Claude Code'); fits("an agent's page", lambda: seen('5-hour limit', 'When to start them')); to('Evenly')
    pace = lambda: json.load(open(S + '/a/state/settings.json')).get('pace', {}).get('claude')
    fits('evenly: the computer keeps it, and the forecast is another', lambda: pace() == dict(even=True) and seen('Tasks are held back')); tap('None'); tap('60%')
    fits('the ceiling', lambda: pace() == dict(even=True, cap=60) and seen('Tasks have reached 60%')); shot('pace'); home()
def agents():
    """One is signed out, another isn't there: their cards, and "Check again"."""
    fits('tied', lambda: seen('MacBook Pro', 'done today'), 40); f = S + '/a/state/agents.json'; was = open(f).read(); d = json.loads(was); d['codex']['state'] = 'signed_out'; d['opencode']['state'] = 'absent'
    off('a'); open(f, 'w').write(json.dumps(d)); on('a'); home(); fits('connected again', lambda: seen('MacBook Pro') and not seen('Connecting') and not seen('offline'), 40)
    tap('Usage'); fits('signed out: what to do', lambda: seen('Codex', 'Sign in needed', 'Sign in')); shot('signed-out'); to('Add an agent'); fits("the one that isn't there", lambda: seen('OpenCode', 'Not installed', 'Install')); shot('absent'); back()
    to('Check again'); fits('asked, and done with it', lambda: seen('Check again', 'Sign in needed')); off('a'); open(f, 'w').write(was); on('a'); fits('signed in elsewhere: the card goes by itself', lambda: seen('Check again') and not seen('Sign in needed'), 40); home()
def history():
    to('done today'); fits('the finished ones with their chart', lambda: seen('Today, December' if time.strftime('%m') == '12' else 'Today, ', 'in 7 days', 'Today · ')); shot('history')
    tap('Weeks'); fits('by weeks', lambda: seen('This week, ')); tap([t for t, _ in screen() if re.search(r'\w \d+ – .*: \d+$', t)][2]); fits('the list goes on from the week that was picked', lambda: seen('To today') and not seen('Today · ')); shot('week')
    tap('Statistics'); fits('how the tasks go', lambda: seen('How long a task takes', 'request to done', 'Where the time goes')); shot('statistics'); home()
def files():
    to('beds'); tap('Files'); fits("the project's files", lambda: seen('Changed', 'fresh.txt', 'README.md')); shot('files'); tap('Changed'); fits('what has changed', lambda: seen('Water.swift', 'deleted') and not seen('lunokod.json')); back()
    tap('.env'); fits('keys are covered', lambda: seen('There may be keys') and not seen('made-up')); back(); tap('Find a file by name'); time.sleep(0.5); shell('input text gar'); fits('found', lambda: seen('Garden.swift')); tap('Garden.swift'); fits('as code', lambda: seen('211 lines')); shot('code'); home()
    to('beds'); tap('Tasks'); to('У каждой грядки'); tap('What changed'); fits('what the task changed', lambda: seen('8 files', 'Old.swift')); tap('Garden.swift'); fits('its lines', lambda: seen('5 of 8', 'Later, after other work on this file')); shot('diff'); home()
def undo():
    to('garden'); tap('Tasks'); to('Watering in the evening'); fits("the task's page", lambda: seen('What changed')); tap('More'); tap('Undo changes'); fits('first what it means', lambda: seen('You can bring the changes back later.')); time.sleep(0.6); tap('Undo changes')
    fits('undone', lambda: seen('Changes undone') and garden() == 'Undo "Watering in the evening"'); shot('undone'); tap('Bring changes back'); tap('Bring back'); fits('and back', lambda: garden() == 'Bring back "Watering in the evening"' and not seen('Changes undone'))
    back(); to('The new price of soil'); fits("the task's page", lambda: seen('What changed')); tap('More'); tap('Undo changes'); fits("one that doesn't come apart", lambda: seen("can't be done cleanly", 'prices.txt', 'Have Claude do it')); home()
def site():
    to('shop'); fits('the chat with the links', lambda: seen('Сайт готов')); link_at('Сайт готов', 360); fits("a site that isn't running", lambda: seen("The site isn't running")); tap('Start')
    fits('it runs, and gets nothing foreign', lambda: seen('Hello from Vite', 'foreign: refused', 'big: 9000000'), 40); shot('site')
    open(S + '/a/projects/shop/web/text.js', 'w').write("export const text = 'Changed on the go'\n"); fits('changed on the go', lambda: seen('Changed on the go', 'socket: works')); back()
    link_at('Сайт готов', 110, 107); fits('a built page', lambda: seen('script: works', 'secrets: 403')); tap('Second page'); fits('another page', lambda: not seen('script: works')); back(); fits('back in the page', lambda: seen('script: works')); back()
    link_at('Плохие', 495); fits("a site that doesn't start", lambda: seen("The site isn't running")); tap('Start'); fits('why', lambda: seen("The site didn't start", 'no such module')); home()
def waits():
    opens(link('b')); tap('Connect'); fits('the other computer', lambda: seen('doer')); tap('Tasks'); to('A search in the list'); fits('why it waits, and till when', lambda: seen('spread evenly', '62% is used', 'waits till about')); shot('waits')
    tap('Start now'); fits('its agent is at it', lambda: json.load(open(S + '/b/state/tasks/hgm-aa11aa.json'))['status'] == 'running' and seen('In progress'))
PARTS = [first, usage, agents, history, files, undo, site, waits]
def main():
    """Each part begins and ends on the main screen, so one that fails doesn't hold up the rest."""
    links = stage('a', 'b', fill=fill); start(*DEBUG); opens(links['a']); tap('Connect'); bad = []
    beds = S + '/a/projects/beds/'; open(beds + 'README.md', 'a').write('\nA new line.\n'); open(beds + 'fresh.txt', 'w').write('new\n'); os.remove(beds + 'Sources/Garden/Water.swift')
    for part in [p for p in PARTS if p.__name__ in sys.argv] or PARTS:
        try: part()
        except SystemExit as e: print(f'{part.__name__}: {e}', flush=True); bad.append(part.__name__); start(); home()
    if bad: sys.exit('failed: ' + ', '.join(bad))

if __name__ == "__main__":
  try: run(hold if "hold" in sys.argv else main)
  finally: sites()
