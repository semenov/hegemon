#!/usr/bin/env python3
"""The browser's page (docs/web-app.md) with made-up chats and no server behind it: tools/web-demo.py [port], 47435 by default. It gives the built page
of backend/web as it is, with web/demo/demo.js before it, which stands in for the connection. For looking at it, on a phone too:
lunokod site --port 47435 -- python3 tools/web-demo.py"""
import http.server, json, os, sys
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__)))
KINDS = {'.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.ttf': 'font/ttf', '.json': 'application/json'}

class Page(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        at = self.path.split('?')[0]
        try:
            if at.startswith('/words/') and at.endswith('.json') and at.count('/') == 2:
                lang, b = at[7:-5], os.path.join(root, 'backend')
                load = lambda f: json.load(open(os.path.join(b, f), encoding='utf-8'))
                body = json.dumps({'server': load('russian.json')} if lang == 'ru' else {'app': load(f'words/app-{lang}.json'), 'server': load(f'words/server-{lang}.json')}).encode()
            elif at == '/': body = open(os.path.join(root, 'backend/web/index.html'), 'rb').read().replace(b'<script ', b'<script src="/demo.js"></script><script ', 1)
            else:
                folder = os.path.join(root, 'web/demo' if at == '/demo.js' else 'backend/web'); path = os.path.realpath(folder + at)
                if not path.startswith(os.path.realpath(folder) + os.sep): raise FileNotFoundError
                body = open(path, 'rb').read()
        except OSError: return self.send_error(404)
        self.send_response(200)
        self.send_header('Content-Type', KINDS.get(os.path.splitext(at)[1], KINDS['.html'] if at == '/' else 'application/octet-stream'))
        self.send_header('Content-Length', str(len(body))); self.send_header('Cache-Control', 'no-cache'); self.end_headers(); self.wfile.write(body)
    def log_message(self, *_): pass

http.server.ThreadingHTTPServer(('127.0.0.1', int(sys.argv[1]) if len(sys.argv) > 1 else 47435), Page).serve_forever()
