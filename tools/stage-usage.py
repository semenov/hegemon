"""Sample counters for DoneStats/testUsage. Run against a new scratch state before serve."""
import json
import pathlib
import sys
import time

root = pathlib.Path(sys.argv[1]) / 'state' / 'usage'
root.mkdir(parents=True)
rows = []
at = int(time.time()) - 60
for pool, tokens in [('Codex', 985020), ('Claude', 785220), ('Antigravity · gemini', 250008), ('OpenCode Go', 12345)]:
    values = dict(input=tokens, output=1000, total=tokens+1000, read=7000, reason=225)
    item = dict(pool=pool, task='hgm-123456', model='Example', chat='chat', project='garden',
                purpose='events' if pool == 'Claude' else 'task', values=values)
    window = dict(pool=pool, minutes=300, used=.125, at=at)
    rows.append(dict(at=at*1000, charges=[item], limits=[window]))
(root / '000000001.json').write_text(json.dumps(rows))
