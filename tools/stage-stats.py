"""Finished tasks with their runs, questions and waits, for the statistics (DoneStats): stage-stats.py <scratch dir> <days> [most a day].
After stage-tasks.py, with the scratch server stopped. The names are made up."""
import json, random, sys, time
S, days, most = sys.argv[1] + '/state/tasks/', int(sys.argv[2]), int(sys.argv[3]) if len(sys.argv) > 3 else 14
random.seed(5)
now, total, m = int(time.time() * 1000), 0, 60000
names = ['hegemon'] * 6 + ['weather'] * 3 + ['photo-book', 'meds', 'bakery'] + ['recipes', 'garden', 'travel', 'a-very-long-project-name'] * (days > 3)
who = [('', 'claude-opus-5-6')] * 9 + [('', 'claude-sonnet-5-6')] * 3 + [('cx:gpt-6-luna', ''), ('go:deepseek-v4.1-flash', '')]
for d in range(days):
    for i in range(random.randint(1, most)):
        total += 1
        key, project, (model, ran) = 's%05d' % total, random.choice(names), random.choice(who)
        slow = 1 + d / 30  # they were slower before
        at = now - d * 86400000 - random.randint(0, 600 if d else 60) * m
        runs, events = [], []
        def run(ms, how):
            global at
            r = dict(started=at, ended=at + ms, how=how, session=key)
            if how == 'done' and random.random() < .5:
                r['pauses'] = [{'for': 'merge', 'from': at + ms // 2, 'to': at + ms // 2 + random.randint(1, 4) * m}]
            elif random.random() < .02:
                r['pauses'] = [{'for': 'limit', 'from': at + ms // 3, 'to': at + ms // 3 * 2}]
            runs.append(r)
            at += ms
        # Laid out from its creation on, then moved so that it's done in time.
        end, created = at, at
        at += int(random.expovariate(1 / 15) * slow * m)
        work = lambda: int(random.lognormvariate(2.4, .7) * slow * m) + m
        if random.random() < .16:
            run(work(), 'blocked')
            events.append(dict(at=at, kind='asked', text='Which one?'))
            at += int(random.expovariate(1 / 40) * m)
            events.append(dict(at=at, kind='answered', text='The first'))
            at += random.randint(0, 10) * m
        elif random.random() < .02:
            run(work(), 'failed')
            events.append(dict(at=at, kind='failed', text='It broke off'))
            at += random.randint(5, 60) * m
        run(work(), 'done')
        events.append(dict(at=at, kind='done', text='Done'))
        off = at - end
        for r in runs:
            r['started'] -= off; r['ended'] -= off
            for p in r.get('pauses', []): p['from'] -= off; p['to'] -= off
        for e in events: e['at'] -= off
        json.dump(dict(id='S-' + key, key='hgm-' + key, title='%s, %d' % (random.choice(['Menu page', 'Weekend forecast', 'Covers in two sizes', 'Export to PDF']), total), text='Make it.', auto=True,
                       created=created - off, done=end, result='Done and checked.', model=model, ran=ran, project=project, status='done', order=0, updated=end, runs=runs, events=events),
                  open(S + 'hgm-' + key + '.json', 'w'))
print(total, 'tasks')
