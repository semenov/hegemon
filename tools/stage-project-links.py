# Stages a scratch server for HegemonUITests/ProjectLinks:
# General chat, three project chats (voice-app, text-app, shop-api),
# one project without a chat (draft-project), and a task mentioning #shop-api.
# Usage: python3 tools/stage-project-links.py <scratch-dir>
import json, os, sys, time

root = sys.argv[1]
state = os.path.join(root, 'state')
proj = os.path.join(root, 'projects')
for d in [os.path.join(state, 'chats'), os.path.join(state, 'tasks'),
          os.path.join(proj, 'voice-app'),
          os.path.join(proj, 'text-app'),
          os.path.join(proj, 'shop-api'),
          os.path.join(proj, 'draft-project')]:
    os.makedirs(d, exist_ok=True)

now = int(time.time() * 1000)
ts = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(now / 1000 - 300))

def item(i, kind, text, **k):
    d = dict(id=i, kind=kind, text=text, ts=ts, state='done')
    d.update(k)
    return d

def write_chat(cid, project, title, items, todos=None):
    c = dict(
        meta=dict(id=cid, project=project, title=title, engine='claude', model='claude-haiku-4-5', started=True, prompt_rev=99),
        items=items,
        todos=todos or [],
        seq=len(items),
    )
    with open(os.path.join(state, 'chats', cid + '.json'), 'w') as f:
        json.dump(c, f, ensure_ascii=False, indent=2)

# General chat (project == "")
general_id = '11111111-1111-4111-8111-111111111111'
write_chat(general_id, '', 'General chat', [
    item('g1', 'text', 'Бэкенд ещё убирает старый адрес, а `shop-api` должен убрать старый туннель на сервере.'),
    dict(id='g2', kind='turn', ts=ts, duration_ms=4200),
    item('g3', 'user', 'В каком проекте я делал голосовую диктовку? Посмотри и #shop-api.', state='sent'),
    item('g4', 'text',
         'В проекте `voice-app`. Это приложение для диктовки, речь распознаёт прямо на телефоне.\n\n'
         'Есть ещё #text-app и #draft-project, а команда `hegemon projects`, путь `text-app/src` и #not-a-project не должны быть ссылками.\n\n'
         '| Проект | Статус |\n|---|---|\n| #voice-app | готов |\n| `shop-api` | в работе |'),
    dict(id='g5', kind='turn', ts=ts, duration_ms=5100),
])

# voice-app chat + a task referencing #shop-api
voice_id = '22222222-2222-4222-8222-222222222222'
task_id = 'T-proj01'
write_chat(voice_id, 'voice-app', 'voice-app', [
    item('v1', 'user', 'Проверь связь с сервером.', state='sent'),
    item('v2', 'text', 'Голосовая диктовка готова. Если нужен сервер, переходи в #shop-api или `text-app`.'),
    dict(id='v3', kind='turn', ts=ts, duration_ms=3000),
], todos=[
    dict(id=task_id, key='hgm-proj01', title='Проверить туннель', text='Сверить настройки с #shop-api и обновить конфиг.',
         status='open', order=0, created=now - 60000, updated=now, events=[dict(at=now - 60000, kind='added')])
])
with open(os.path.join(state, 'tasks', 'hgm-proj01.json'), 'w') as f:
    json.dump(dict(id=task_id, key='hgm-proj01', title='Проверить туннель',
                   text='Сверить настройки с #shop-api и обновить конфиг.',
                   project='voice-app', status='open', order=0, created=now - 60000, updated=now,
                   events=[dict(at=now - 60000, kind='added')]), f, ensure_ascii=False)

# shop-api chat
shop_id = '33333333-3333-4333-8333-333333333333'
write_chat(shop_id, 'shop-api', 'shop-api', [
    item('m1', 'user', 'Как там туннель?', state='sent'),
    item('m2', 'text', 'Туннель на сервере работает стабильно. Можно вернуться в #voice-app.'),
    dict(id='m3', kind='turn', ts=ts, duration_ms=2500),
])

# text-app chat
txt_id = '44444444-4444-4444-8444-444444444444'
write_chat(txt_id, 'text-app', 'text-app', [
    item('k1', 'text', 'Текстовый редактор с подсказками.'),
    dict(id='k2', kind='turn', ts=ts, duration_ms=2000),
])

print(general_id)
