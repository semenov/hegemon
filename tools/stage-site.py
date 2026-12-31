#!/usr/bin/env python3
"""A project with sites to look at from the app (docs/site.md): <dir>/projects/shop, its chat with the links, a task with a report.
tools/stage-site.py <dir>; run by tools/site.sh. Vite is installed there if it isn't yet."""
import json, os, subprocess, sys, time
S = sys.argv[1]; P = S + '/projects/shop'
def put(path, text, mode='w'):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, mode) as f: f.write(text)
# A server of Vite: a module changed on the go (WebSocket), a port that isn't the project's, a file above a frame's size, what's kept between visits
put(P + '/web/package.json', '{"name":"web","private":true,"type":"module","scripts":{"dev":"vite"},"devDependencies":{"vite":"^8.4.6"}}\n')
put(P + '/web/index.html', '<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>Vite shop</title></head><body><div id="app"></div><script type="module" src="/main.js"></script></body></html>\n')
put(P + '/web/style.css', 'body{font-family:system-ui;background:#fff;margin:0;padding:20px}h1{color:#0a7}\n')
put(P + '/web/text.js', "export const text = 'Hello from Vite'\n")
put(P + '/web/main.js', '''import './style.css'
import { text } from './text.js'
const el = document.querySelector('#app')
el.innerHTML = `<h1>${text}</h1><p id="sock">socket: ?</p><p id="far">foreign: ?</p><p id="files">big: ?</p><p id="kept">visits: ?</p><p><a href="/big.bin">Get the file</a></p>`
const p = (id, s) => document.getElementById(id).textContent = s
import.meta.hot?.accept('./text.js', m => { el.querySelector('h1').textContent = m.text; p('sock', 'socket: works') })
fetch('http://localhost:18499/').then(r => r.text()).then(t => p('far', 'foreign: LEAKED ' + t)).catch(() => p('far', 'foreign: refused'))
fetch('/big.bin').then(r => r.arrayBuffer()).then(b => p('files', 'big: ' + b.byteLength)).catch(e => p('files', 'big: ' + e))
localStorage.n = (+localStorage.n || 0) + 1; p('kept', 'visits: ' + localStorage.n)
''')
if not os.path.exists(P + '/web/public/big.bin'): put(P + '/web/public/big.bin', os.urandom(9_000_000), 'wb')
if not os.path.exists(P + '/web/node_modules/vite'): subprocess.run(['npm', 'install', '--no-audit', '--no-fund'], cwd=P + '/web', check=True)
# A page as a build leaves it: from the root of its own folder, and beside itself
put(P + '/dist/index.html', '<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>Built page</title><link rel="stylesheet" href="/assets/a.css"></head><body><h1>Built page</h1><p id="js">script: ?</p><p id="env">secrets: ?</p><img src="pic.svg" width="120"><p><a href="second.html">Second page</a></p><script src="/assets/a.js"></script></body></html>\n')
put(P + '/dist/second.html', '<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>Second</title><link rel="stylesheet" href="assets/a.css"><h1>Second page</h1>\n')
put(P + '/dist/pic.svg', '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="5" fill="#e63"/></svg>\n')
put(P + '/dist/assets/a.css', 'body{font-family:system-ui;background:#eef;padding:20px}h1{color:#53c}\n')
put(P + '/dist/assets/a.js', "document.getElementById('js').textContent = 'script: works'; fetch('/.env').then(r => document.getElementById('env').textContent = 'secrets: ' + r.status)\n")
put(P + '/.env', 'KEY=not-for-pages\n'); put(P + '/README.md', '# Shop\n')
chat = 'aaaaaaa9-1111-4222-8333-444444444444'
now = int(time.time() * 1000); iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
site = lambda port, cmd, d: dict(chat=chat, port=port, cmd=cmd, dir=d, at=now)
put(S + '/state/sites.json', json.dumps([site(5183, ['npm', 'run', 'dev', '--', '--port', '5183', '--strictPort'], 'web'), site(5184, ['sh', '-c', 'echo "Error: no such module: shop-server"; exit 1'], '')]))
say = lambda i, t: dict(id=f'x{i}', kind='text', text=t, ts=iso, state='done')
put(f'{S}/state/chats/{chat}.json', json.dumps(dict(meta=dict(id=chat, project='shop', title='shop', created=iso, updated=iso, started=True, prompt_rev=99, auto=dict(paused=True)), items=[
    dict(id='u1', kind='user', text='Покажи сайт', ts=iso, state='sent'),
    say(1, 'Сайт готов: [магазин](http://localhost:5183/), и собранная [страница](dist/index.html).\n\nПлохие: [чужой](http://localhost:18499/), [сломанный](http://127.0.0.1:5184/), [забытый](http://localhost:5185/).\n\nБез ссылки: http://localhost:5183/second и `localhost:5183`.'),
    dict(id='n1', kind='turn', ts=iso, duration_ms=9000)]), ensure_ascii=False))
key = 'hgm-site22'
report = 'Витрина переделана. Посмотреть: [магазин](http://localhost:5183/), [страница](dist/index.html).'
put(f'{S}/state/tasks/{key}.json', json.dumps(dict(id='T-' + key, key=key, title='Витрина магазина', text='Сделать витрину.', created=now - 9_000_000, done=now - 600_000, result=report, project='shop', status='done', order=0, updated=now - 600_000, auto=True,
    runs=[dict(started=now - 9_000_000, ended=now - 600_000, how='done')], events=[dict(at=now - 9_000_000, kind='added'), dict(at=now - 600_000, kind='done', text=report)]), ensure_ascii=False))
print(chat)
