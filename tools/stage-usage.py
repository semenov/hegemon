"""Sample counters for DoneStats/testUsage, and a chat with each agent for DoneStats/testLimits. Run against a new scratch state
before serve (LUNOKOD_AGENTS=staged).

Claude's week ends too early, but not at the last day's pace; Codex's 5 hours end too early, its week has just begun; OpenCode Go's month
ends about when it resets; Antigravity lasts. With `fine` as the second argument all of them last; with `plain` there's no forecast,
as from a server before it."""
import json
import pathlib
import sys
import time

root = pathlib.Path(sys.argv[1]) / 'state' / 'usage'
root.mkdir(parents=True)
fine = sys.argv[2:] == ['fine']
now = int(time.time()) - 60
HOUR, DAY = 3600, 86400

rows = [dict(at=(now - 3 * DAY) * 1000)]
work = [
    ('Claude', 'claude-opus-5-6', 'garden', 'hgm-123456', 'task', 18_400_000),
    ('Claude', 'claude-opus-5-6', 'garden', '', 'chat', 3_250_000),
    ('Claude', 'claude-sonnet-5-6', 'shop', '', 'events', 785_220),
    ('Codex', 'gpt-6.2-sol', 'shop', 'hgm-aaaaaa', 'task', 9_850_200),
    ('Antigravity · gemini', 'gemini-4-neon-medium', 'recipes', 'hgm-bbbbbb', 'task', 6_120_000),
    ('OpenCode Go', 'deepseek-v4.1-flash', '@topics', '', 'topic', 123_450),
    ('Codex', 'codex-auto-review', 'shop', 'hgm-aaaaaa', 'gate', 58_000),
    ('Claude', 'claude-haiku-5-5', 'weather', '', 'description', 5_574),
    ('OpenCode Go', 'deepseek-v4.1-flash', 'old-site', '', 'chat', 48_000),
]
for i, (pool, model, project, task, purpose, n) in enumerate(work):
    values = dict(input=n - n // 50, output=n // 50, total=n, read=n * 9 // 10, write=0, reason=n // 200)
    if pool == 'Claude':
        values['estimate'] = n / 1e6
    rows.append(dict(at=(now - 1000 + i) * 1000, charges=[dict(
        pool=pool, model=model, project=project, task=task, purpose=purpose, chat='chat-' + project, values=values)]))


def limit(pool, minutes, used, passed, plan=''):
    """passed: how much of the window is over, 0...1."""
    return dict(pool=pool, plan=plan, minutes=minutes, used=used, at=now, resets=int(now + minutes * 60 * (1 - passed)))


limits = [
    limit('Claude', 300, .12, .4, 'max'), limit('Claude', 10080, .3 if fine else .62, .59, 'max'),
    limit('Codex', 300, .1 if fine else .5, .3, 'plus'), limit('Codex', 10080, .04, .06, 'plus'),
    limit('OpenCode Go', 300, 0, 0), limit('OpenCode Go', 10080, 0, .5), limit('OpenCode Go', 43200, .1 if fine else .5, .5),
    limit('Antigravity · gemini', 300, .05, .3), limit('Antigravity · gemini', 10080, .17, .85),
    limit('Antigravity · others', 300, 0, 0), limit('Antigravity · others', 10080, 0, .85),
]
if sys.argv[2:] != ['plain']:
    if not fine:
        rows.append(dict(at=(now - DAY) * 1000, limits=[{**limits[1], 'used': .615, 'at': now - DAY}]))
    rows.append(dict(at=now * 1000, limits=limits))
(root / '000000001.json').write_text(json.dumps(rows))

# What the list had before the forecast, and a chat with each agent.
state = root.parent


def windows(pool):
    return [dict(used=w['used'], minutes=w['minutes'], resets=w['resets'], **({'group': w['pool'].split(' · ')[1]} if ' · ' in w['pool'] else {}))
            for w in limits if w['pool'].startswith(pool)]


def put(name, what):
    (state / name).write_text(json.dumps(what))


put('limits.json', dict(unifiedWindows={k: dict(utilization=w['used'], resetsAt=w['resets']) for k, w in zip(['five_hour', 'seven_day'], limits)}))
put('codex-limits.json', dict(windows=windows('Codex'), plan='plus', at=now))
put('go-plan.json', dict(windows=windows('OpenCode'), at=now))
put('antigravity-limits.json', dict(windows=windows('Antigravity'), at=now))
put('agents.json', {k: dict(id=k, state='ready', plan=p) for k, p in dict(claude='max', codex='plus', opencode='go', antigravity='').items()})
(state / 'chats').mkdir(exist_ok=True)
stamp = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(now))
for n, (project, engine, model) in enumerate([('garden', '', 'opus'), ('shop', 'codex', 'cx:gpt-6.2-sol'), ('recipes', 'antigravity', 'ag:gemini-4-neon-medium'), ('weather', 'opencode', 'go:deepseek-v4.1-flash')], 1):
    chat = f'{n}{n}{n}{n}{n}{n}{n}{n}-1111-4222-8333-444444444444'
    (root.parent.parent / 'projects' / project).mkdir(parents=True, exist_ok=True)
    put(f'chats/{chat}.json', dict(meta=dict(id=chat, project=project, title=project, created=stamp, updated=stamp, started=True, engine=engine, model=model, context_tokens=87000, context_window=400000),
                                   items=[dict(id='u-1', kind='user', ts=stamp, text='What is left to do here?', state='sent'), dict(id='t-1', kind='text', ts=stamp, text='Two things: the list and its search.', state='done'),
                                          dict(id='e-1', kind='turn', ts=stamp, duration_ms=4200)]))
