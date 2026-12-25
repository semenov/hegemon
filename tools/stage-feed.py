"""A few days of what happens with tasks, for the feed (FeedView): stage-feed.py <scratch dir> [tasks].
After stage-tasks.py, with the scratch server stopped."""
import json, random, sys, time
S, n = sys.argv[1] + '/state/tasks/', int(sys.argv[2]) if len(sys.argv) > 2 else 70
random.seed(5)
now, m = int(time.time() * 1000), 60000
titles = ['Поиск по чатам', 'Тёмная тема на часах', 'Письмо покупателю после заказа', 'Export to PDF', 'Резервные копии раз в день', 'Приложение не закрывается по Cmd+Q, пока открыты настройки', 'Графики за месяц', 'Fix the typo in the README']
at = now - 25 * m
for i in range(n):
    key, at = 'f%05d' % i, at - random.randint(5, 70) * m
    t = at - 60 * m
    ev = [dict(at=t, kind='added', text=random.choice(['', 'chat', 'chat', 'claude', 'codex']))]
    if i % 9 == 4: ev[0] |= dict(text='script', who='Сервер мониторинга')
    t += 2000 if i % 2 else 30 * m
    ev += [dict(at=t, kind='started'), dict(at=t + 5 * m, kind='step', text='Прочитал код')]
    if i % 6 == 2:
        ev += [dict(at=t + 9 * m, kind='asked', text='Всё готово, кроме одного.\n\nПовторять пропущенный приём через 10 минут или сразу?'), dict(at=t + 14 * m, kind='answered', text='Через 10 минут'), dict(at=t + 14 * m + 900, kind='started')]
    if i % 11 == 5: ev += [dict(at=t + 16 * m, kind='failed', text='The program stopped unexpectedly'), dict(at=t + 17 * m, kind='answered', text='Давай ещё раз'), dict(at=t + 25 * m, kind='started')]
    report = 'Готово и стоит на телефоне: **поиск** находит и старые чаты, самые новые сверху.\n\nПодробности.'
    ev += [dict(at=at - 1000, kind='merged', text='Merged'), dict(at=at, kind='done', text=report)]
    json.dump(dict(id='F-' + key, key='hgm-' + key, title=random.choice(titles), text='Сделать.', auto=False, created=ev[0]['at'], done=at, result=report,
                   project=random.choice(['hegemon', 'hegemon', 'meds', 'old-site']), status='done', order=0, updated=at, events=ev), open(S + 'hgm-' + key + '.json', 'w'), ensure_ascii=False)
print(n, 'tasks')
