"""Sample counters for DoneStats/testUsage. Run against a new scratch state before serve (TOWER_AGENTS=staged).

Claude's week ends too early, OpenCode Go's month about when it resets, Codex's week has just begun, Antigravity lasts.
With `fine` as the second argument all of them last."""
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


rows.append(dict(at=now * 1000, limits=[
    limit('Claude', 300, .12, .4, 'max'), limit('Claude', 10080, .3 if fine else .62, .59, 'max'),
    limit('Codex', 300, 0, 0, 'plus'), limit('Codex', 10080, .04, .06, 'plus'),
    limit('OpenCode Go', 300, 0, 0), limit('OpenCode Go', 10080, 0, .5), limit('OpenCode Go', 43200, .1 if fine else .5, .5),
    limit('Antigravity · gemini', 300, .05, .3), limit('Antigravity · gemini', 10080, .17, .85),
    limit('Antigravity · others', 300, 0, 0), limit('Antigravity · others', 10080, 0, .85),
]))
(root / '000000001.json').write_text(json.dumps(rows))
