#!/usr/bin/env python3
"""What the chat and the tasks have of the iPhone's since hgm-4uzh44: search, a limit that ends by itself, taking a message back, quotes, a place of a site, deleted chats, another
agent, signing one in (docs/android-chat.md): on this copy's emulator, against a relay and servers of its own. "a" has a chat of each kind, with Claude's limit used up; "b" has agents
that aren't signed in (agent-mock.py), a home of its own and nothing of the real ones in its PATH.
  tools/android.sh run && tools/android-chat.py <dir with relayd, hegemon and client.test> [port] [parts] [hold]
Three minutes; screenshots in <dir>/shots. `hold` only stages, prints the links' file and stays until <dir>/stop appears."""
import glob, json, os, re, shutil, sys, time
sys.dont_write_bytecode = True
for k in ('HEGEMON_CHAT', 'HEGEMON_TASK'): os.environ.pop(k, None)
import android_check
from android_check import *

A, B = S + '/a', S + '/b'; now = int(time.time()); iso = lambda ago=0: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(now - ago * 60))
ORCHARD, QUEUE, GONE, SHUT = (c * 8 + '-7777-4222-8333-444444444444' for c in 'abcd')
def put(path, what): os.makedirs(os.path.dirname(path), exist_ok=True); open(path, 'w').write(what if isinstance(what, str) else json.dumps(what, ensure_ascii=False))
def got(path): return json.load(open(path))
def words(n, q, a, ago): return [dict(id=f'u{n}', kind='user', text=q, state='sent', ts=iso(ago)), dict(id=f'x{n}', kind='text', text=a, state='done', ts=iso(ago)), dict(id=f'n{n}', kind='turn', ts=iso(ago), duration_ms=2000)]
def chat(at, id, project, items, title=None, **meta): put(f'{at}/{id}.json', dict(meta=dict(id=id, project=project, title=title or project, created=iso(900), updated=iso(), started=True, prompt_rev=99) | meta, items=items))
def task(root, key, project, title, status='new', **k):
    put(f'{root}/state/tasks/hgm-{key}.json', dict(id='T-' + key, key='hgm-' + key, title=title, text=title + '.', auto=False, created=(now - 9000) * 1000, updated=now * 1000, project=project, status=status, order=0, events=[dict(at=(now - 9000) * 1000, kind='added', text='')]) | k)
def project(root, name, files={}):
    d = f'{root}/projects/{name}'; os.makedirs(d, exist_ok=True)
    for f, s in files.items(): put(f'{d}/{f}', s)
    g = ['git', '-C', d, '-c', 'user.name=t', '-c', 'user.email=t@t']; sh(*g, 'init', '-q', '-b', 'main'); sh(*g, 'add', '-A'); sh(*g, 'commit', '-q', '--allow-empty', '-m', 'first')

def fill():
    for d in (A, B, S + '/data'): shutil.rmtree(d, ignore_errors=True)
    os.makedirs(S + '/data'); py = lambda f, *a: sh('python3', f'{here}/{f}.py', *a)
    py('stage-usage', A); [os.remove(f) for f in glob.glob(A + '/state/chats/*.json')]; [os.rmdir(d) for d in glob.glob(A + '/projects/*')]
    py('stage-search', A); os.makedirs(A + '/projects/shop/web/node_modules/vite'); py('stage-site', A)
    f = A + '/state/limits.json'; l = got(f); l['unifiedWindows']['five_hour'] = dict(utilization=1.0, resetsAt=now + 3 * 3600); put(f, l)
    project(A, 'orchard', {'Trees.swift': ''.join(f'let tree{i} = {i}\n' for i in range(1, 40))}); chats = A + '/state/chats'
    chat(chats, ORCHARD, 'orchard', words(1, 'Which trees do we have?', 'Apples and pears.\n\nThe plums died in the frost.', 90) + [dict(id='u2', kind='user', text='Count them', state='sent', ts=iso(5)),
        dict(id='n2', kind='turn', ts=iso(4), error="You've hit your limit", limit=True, until=now + 3 * 3600, goes_on=now + 3 * 3600 + 60)], model='opus')
    task(A, 'plum11', 'orchard', 'Plant new plums', auto=True); at = (now - 600) * 1000
    task(A, 'pear22', 'orchard', 'Prune the pears', 'done', done=at, result='Pruned.', runs=[dict(started=at - 900_000, ended=at, how='done')], events=[dict(at=at - 1, kind='added', text=''), dict(at=at, kind='done', text='Pruned.'), dict(at=at + 1000, kind='sorted', who='added', text='hgm-plum11')])
    project(A, 'queue'); chat(chats, QUEUE, 'queue', words(1, 'Hello', 'Hello!', 60))
    os.makedirs(chats + '/deleted', exist_ok=True); chat(chats + '/deleted', GONE, 'topic/recipes', words(1, 'What to cook?', 'Soup.', 600), 'Recipes for winter')
    # The other computer: nobody is signed in there
    for d in ('home', 'in', 'bin', 'state'): os.makedirs(f'{B}/{d}')
    for f in ('agent-mock.py', 'claude-mock.py'): shutil.copy(f'{here}/{f}', B + '/bin'); os.chmod(f'{B}/bin/{f}', 0o755)
    for a in ('claude', 'codex'): os.symlink('agent-mock.py', f'{B}/bin/{a}')
    project(B, 'garden'); chat(B + '/state/chats', SHUT, 'garden', words(1, 'Hello', 'Hello!', 60) + [dict(id='u2', kind='user', text='Water the garden', state='sent', ts=iso(5)),
        dict(id='n2', kind='turn', ts=iso(4), error='Codex is signed out: run `codex login` in a terminal on the Mac, then send the message again', signin='codex')], engine='codex', model='cx:gpt-6-luna')
    task(B, 'fence1', 'garden', 'Mend the fence', 'needs_you', failed=True, model='sonnet', signin='claude', skipped='Claude is signed out: run `claude auth login` in a terminal on the Mac, and the task goes on by itself')
plain = android_check.env
def env(b): return plain(b) if b != 'b' else dict(TOWER_STATE=B + '/state', TOWER_CONFIG=B + '/config.json', HOME=B + '/home', PATH=B + '/bin:/usr/bin:/bin:/usr/sbin:/sbin', AGENTS_MOCK=B + '/in', BROWSER='/usr/bin/true')
android_check.env = env

def back(): shell('input keyevent BACK'); time.sleep(0.8)
def home():
    for _ in range(8):
        if seen('Projects', 'Topics', 'Settings'): break
        back()
    for _ in range(3): shell('input swipe 500 700 500 1900 150')
    time.sleep(0.8)
FOOT = 2050 if os.environ.get('ANDROID_PHONE') else 2290 # above the buttons at the bottom: a phone with larger letters has them higher
def place(part, foot=FOOT): return next((b for t, b in screen() if part in t and b[3] < foot), None)
def to(part, down=1000):
    for _ in range(9):
        if b := place(part): time.sleep(0.4); b = place(part) or b; return shell(f'input tap {(b[0] + b[2]) // 2} {(b[1] + b[3]) // 2}')
        shell(f'input swipe 500 1800 500 {1800 - down} 300' if down > 0 else f'input swipe 500 900 500 {900 - down} 300'); time.sleep(0.6)
    sys.exit('nowhere: ' + part)
def types(s): time.sleep(0.6); shell('input text ' + s.replace(' ', '%s')); time.sleep(0.5)
def hold_on(part, x=60, y=30, foot=FOOT):
    b = fits(f'«{part}» is there', lambda: place(part, foot)); time.sleep(0.6); b = place(part, foot) or b; shell(f'input swipe {b[0] + x} {b[1] + y} {b[0] + x} {b[1] + y} 900'); time.sleep(1)
def menu(word):
    """In the menu over what's selected: a window of its own, which the plain look at the screen doesn't have."""
    def there(): return re.search(rf'text="{word}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', shell('timeout 20 uiautomator dump --windows /sdcard/w.xml >/dev/null 2>&1; cat /sdcard/w.xml; rm -f /sdcard/w.xml', quiet=True))
    b = list(map(int, fits(f'«{word}» is in the menu', there).groups())); shell(f'input tap {(b[0] + b[2]) // 2} {(b[1] + b[3]) // 2}')
def items(root, id):
    """As the server has them on disk: the chat's file and what has changed since, its .tail."""
    at = f'{root}/state/chats/{id}'; all = {i['id']: i for i in got(at + '.json')['items']}
    for l in open(at + '.tail') if os.path.exists(at + '.tail') else []: all |= {i['id']: i for i in json.loads(l.split(' ', 1)[1]).get('put') or []}
    return list(all.values())

def limit():
    to('orchard'); fits('when it goes on by itself', lambda: seen('Goes on by itself at', "Don't go on", 'Go on from here with', 'OpenCode')); time.sleep(1); shot('limit')
    tap("Don't go on"); fits("told not to", lambda: not seen("Don't go on") and not any(i.get('goes_on') for i in items(A, ORCHARD))); shot('limit-off'); home()
def quote():
    to('orchard'); fits('the chat', lambda: seen('The plums died')); hold_on('The plums died'); tap('Select text'); time.sleep(1); hold_on('The plums died', 200, foot=9999); shot('selected'); menu('Reply')
    fits('the quote is in the field', lambda: seen('Remove the quote')); time.sleep(0.8); shot('quote'); tap('Remove the quote'); fits('and out of it', lambda: not seen('Remove the quote')); home()
def lines():
    to('orchard'); tap('Files'); tap('Trees.swift'); fits('the file', lambda: seen('let tree3')); time.sleep(1); hold_on('let tree3 ', 130); shot('lines-selected'); menu('Write about it')
    fits('its lines in the field', lambda: seen('Trees.swift:3', 'Remove the quote')); time.sleep(0.8); shot('lines'); types('Why three'); tap('Send'); fits('it went to the chat', lambda: any('`Trees.swift:3`' in (i.get('text') or '') and 'Why three' in i['text'] for i in items(A, ORCHARD)))
    shot('lines-sent'); home(); to('orchard'); fits('there with its quote', lambda: seen('Trees.swift:3', 'Why three')); time.sleep(0.6); shot('quoted'); home()
def queue():
    to('queue'); fits('the chat', lambda: seen('Hello!')); CHAT['a'] = QUEUE; call('a', dict(TOWER_SEND_TEXT='<<<[{"sleep": 40}, {"say": "Slept."}]>>>')); time.sleep(3)
    CHAT['a'] = QUEUE; call('a', dict(TOWER_SEND_TEXT='Paint it blue')); fits('it waits', lambda: seen('Take back')); shot('queued'); tap('Take back')
    fits('back in the field', lambda: not seen('Queued,') and [t for t, _ in screen()].count('Paint it blue') == 1); time.sleep(0.6); shot('taken'); home()
def search():
    to('harbor'); tap('Search'); fits('the page', lambda: seen('Words from any message')); time.sleep(0.8); shot('search-empty'); types('yaml'); fits('nothing by it, or its message', lambda: seen('yaml')); time.sleep(1)
    shell('input keyevent DEL DEL DEL DEL'); types('lighthouse'); fits('found in the old part', lambda: seen('lighthouse', 'color')); shot('search'); to('color'); fits('the place it stands at', lambda: seen('Записал', 'lighthouse')); time.sleep(1.2); shot('found'); home()
def another():
    to('orchard'); to('1 task'); to('Plant new plums'); fits('its limit and who could', lambda: seen('of the Claude limit is left', 'Go on from here with', 'Who does it', 'As in the chat')); time.sleep(0.8); shot('task-limit')
    tap('Who does it'); fits('the models, and as the chat', lambda: seen('As the chat')); time.sleep(0.8); shot('doer'); back(); to('OpenCode')
    model = lambda: got(A + '/state/tasks/hgm-plum11.json').get('model', ''); fits('OpenCode has it', lambda: model().startswith('go:') and seen('Picked for this task')); shot('task-codex'); home()
def sorted_():
    to('orchard'); to('1 task'); to('Prune the pears'); fits('what came of its report', lambda: seen('The project chat read the report and added')); shot('sorted'); home()
def deleted():
    to('Settings'); to('Deleted chats'); fits('what was deleted', lambda: seen('Recipes for winter', 'Topic, deleted')); shot('deleted'); tap('Restore'); fits('back', lambda: seen('Restored') and not os.path.exists(f'{A}/state/chats/deleted/{GONE}.json')); shot('restored'); home()
def site():
    to('Сайт готов'); fits('the chat with the links', lambda: seen('Сайт готов')); b = place('Сайт готов'); shell(f'input tap {b[0] + 110} {b[1] + 107}'); fits('a built page', lambda: seen('script: works'))
    tap('Show a place'); fits('what to do', lambda: seen('Tap the place you mean')); time.sleep(0.5); b = place('Built page', 9999); to('script: works'); fits('the field', lambda: seen("What's wrong here")); time.sleep(1); shot('place')
    tap("What's wrong here"); types('Make it red'); time.sleep(0.6); shot('place-words'); tap('Send'); fits('it went, with its picture', lambda: any('`dist/index.html` · `' in (i.get('text') or '') and 'Make it red' in i['text'] and i.get('files') or i.get('images') for i in items(A, 'aaaaaaa9-1111-4222-8333-444444444444'))); shot('place-sent'); home()
def signin():
    opens(link('b')); tap('Connect'); fits('the other computer', lambda: seen('garden')); time.sleep(1); shot('b-home'); to('Water the garden')
    fits('Codex is signed out', lambda: seen('signed out', 'Sign in to ChatGPT')); shot('signed-out'); tap('Sign in'); fits('the code', lambda: seen('Open')); time.sleep(1); shot('code')
    put(B + '/in/codex.in', ''); fits('connected', lambda: seen('Codex is connected')); time.sleep(0.5); shot('connected')
PARTS = [limit, quote, lines, queue, search, another, sorted_, deleted, site, signin]
def hold():
    links = stage('a', 'b', fill=fill); start(*DEBUG); put(S + '/links', links); opens(links['a']); tap('Connect'); print('ready', flush=True)
    while not os.path.exists(S + '/stop'): time.sleep(0.5)
def main():
    links = stage('a', 'b', fill=fill); start(*DEBUG); opens(links['a']); tap('Connect'); fits('connected', lambda: seen('orchard')); bad = []
    for part in [p for p in PARTS if p.__name__.strip('_') in sys.argv] or PARTS:
        try: part()
        except SystemExit as e: print(f'{part.__name__}: {e}', flush=True); sh('cp', f'{S}/shots/failed.png', f'{S}/shots/failed-{part.__name__}.png', quiet=True); bad.append(part.__name__); start(); home()
    if bad: sys.exit('failed: ' + ', '.join(bad))
if __name__ == '__main__': run(hold if 'hold' in sys.argv else main)
