#!/usr/bin/env python3
"""The page for other devices (docs/web-app.md, From other devices), on this computer or as it's served.
  tools/web-remote.py serve [port] [relay]  shows it on 127.0.0.1, 47436 by default, with the headers of web/host/nginx.conf; relay: a scratch one,
                                            ws://127.0.0.1:<port>, started with WEB_ORIGIN=http://127.0.0.1:<this port>. Without it the real one,
                                            which lets no page from here in: only the first screen is to be seen.
  tools/web-remote.py check <address>       whether what's served there is what this source makes, file by file, headers too"""
import hashlib, http.server, json, os, re, subprocess, sys, tempfile, urllib.error, urllib.request
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__)))
KINDS = {'.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json', '.webmanifest': 'application/manifest+json'}
REAL = 'lunokod.semenov.ai'

def headers():
    return dict(re.findall(r'^    add_header (\S+) "(.*)" always;$', open(os.path.join(root, 'web/host/nginx.conf'), encoding='utf-8').read(), re.M))
def build(relay=None):
    out = tempfile.mkdtemp(prefix='lunokod-web.', dir=os.environ.get('LUNOKOD_TMP'))
    subprocess.run([os.path.join(root, 'tools/web-host.sh'), out], check=True, stdout=sys.stderr, env={**os.environ, **({'VITE_RELAY': relay} if relay else {})})
    return os.path.join(out, 'site')

def serve(port=47436, relay=None):
    site, said = build(relay), headers()
    if relay: said['Content-Security-Policy'] = said['Content-Security-Policy'].replace(f'wss://{REAL} https://{REAL}', f'{relay} http{relay[2:]}')
    said.pop('Strict-Transport-Security') # no https here
    class Page(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            at = self.path.split('?')[0]; at = '/index.html' if at == '/' else at; path = os.path.realpath(site + at)
            there = path.startswith(os.path.realpath(site) + os.sep) and os.path.isfile(path)
            body = open(path, 'rb').read() if there else b''
            self.send_response(200 if there else 404)
            for k, v in said.items(): self.send_header(k, v)
            self.send_header('Content-Type', KINDS.get(os.path.splitext(at)[1], 'application/octet-stream')); self.send_header('Content-Length', str(len(body))); self.end_headers(); self.wfile.write(body)
        def log_message(self, *_): pass
    print(f'http://127.0.0.1:{port}/', flush=True)
    http.server.ThreadingHTTPServer(('127.0.0.1', port), Page).serve_forever()

def check(at):
    site, bad, n = build(), [], 0
    sha = lambda b: hashlib.sha256(b).hexdigest()[:16]
    for folder, _, files in os.walk(site):
        for f in files:
            name = os.path.relpath(os.path.join(folder, f), site); url = at.rstrip('/') + '/' + ('' if name == 'index.html' else name); n += 1
            try:
                with urllib.request.urlopen(url, timeout=20) as r: body, got = r.read(), r.headers
            except (urllib.error.URLError, OSError) as e: bad.append(f'{name}: {e}'); continue
            mine = open(os.path.join(folder, f), 'rb').read()
            if body != mine: bad.append(f'{name}: {sha(body)} there, {sha(mine)} here')
            bad += [f'{name}: {k} is {got.get(k)!r}' for k, v in headers().items() if got.get(k) != v]
    print('\n'.join(bad) or f'{n} files, all as this source makes them'); sys.exit(bool(bad))

a = sys.argv[1:]
if a[:1] == ['serve']: serve(*([int(a[1])] if a[1:] else []), *a[2:3])
elif a[:1] == ['check'] and len(a) == 2: check(a[1])
else: sys.exit(__doc__)
