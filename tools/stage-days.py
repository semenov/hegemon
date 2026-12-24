"""Finished tasks over many days, for their history (DoneHistory): stage-days.py <scratch dir> <days> [most a day].
After stage-tasks.py, with the scratch server stopped."""
import json, random, sys, time
S, days, most = sys.argv[1] + '/state/tasks/', int(sys.argv[2]), int(sys.argv[3]) if len(sys.argv) > 3 else 50
random.seed(7)
now, total = int(time.time() * 1000), 0
for d in range(days):
    # Now and then a day off; yesterday always has some.
    for i in range(0 if d > 1 and random.random() < 0.2 else random.randint(1, most)):
        at = now - d * 86400000 - (random.randint(0, 600000) if d == 0 else random.randint(0, 36000000))
        total += 1
        key = 'd%05d' % total
        what = random.choice(['Поиск по чатам', 'Chart of done tasks', 'Напоминания на часах', 'Тёмная тема', 'Export to PDF', 'Резервные копии'])
        report = 'Готово, проверено на телефоне. ' + 'Подробности о том, что изменилось и почему. ' * random.randint(0, 40)
        if total % 500 == 7:
            report += 'Редкое слово: осьминог. ' + 'И ещё подробности. ' * 5
        json.dump(dict(id='D-' + key, key='hgm-' + key, title='%s, %d' % (what, total), text='Сделать: %s. Часть %d.' % (what, total), auto=False, created=at - 3600000, done=at,
                       result=report, project=random.choice(['hegemon'] * 3 + ['meds']), status='done', order=0, updated=at, events=[]),
                  open(S + 'hgm-' + key + '.json', 'w'))
print(total, 'tasks')
