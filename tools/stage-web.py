# A chat whose answer shows a picture of the computer's own and some from "the internet", and the site they're on, for
# FromOutside/testPictures: python3 tools/stage-web.py <scratch dir> <port>, the scratch server stopped. The site goes on until it's stopped.
import json, os, struct, sys, time, zlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
S, port = sys.argv[1], int(sys.argv[2])
ID = "eeeeeeee-1111-4222-8333-444444444444"
now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())

def png(w, h, color, rows=None):
    piece = lambda t, d: struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    data = zlib.compress((b"\0" + bytes(color) * w) * (rows or h))
    return b"\x89PNG\r\n\x1a\n" + piece(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + piece(b"IDAT", data) + piece(b"IEND", b"")

for d in ("state/chats", "projects/web", "shots"): os.makedirs(f"{S}/{d}", exist_ok=True)
open(f"{S}/projects/web/own.png", "wb").write(png(300, 120, (92, 242, 207)))
open(f"{S}/shots/asked.txt", "w").close()
at = f"http://127.0.0.1:{port}"
text = f"""From this computer:

![Own](own.png)

From elsewhere:

![Small]({at}/small.png)

![Endless]({at}/endless.png)

![Huge]({at}/huge.png)

![Page]({at}/page.png)

![](https://a-rather-long-name-that-says-nothing.of-the-owner.example.com/chart.png?q=what-was-read)"""
items = [dict(id="i0", kind="user", ts=now, text="Show me", state="sent"), dict(id="i1", kind="text", ts=now, text=text, state="done"), dict(id="i2", kind="turn", ts=now, duration_ms=1000)]
json.dump(dict(meta=dict(id=ID, project="web", title="web", created=now, updated=now, started=True), items=items), open(f"{S}/state/chats/{ID}.json", "w"))

class Site(BaseHTTPRequestHandler):
    def do_GET(self):
        open(f"{S}/shots/asked.txt", "a").write(self.path + "\n")
        self.send_response(200)
        self.send_header("Content-Type", "image/png")
        self.end_headers()
        try:
            if self.path == "/endless.png":
                sent = 0
                while sent < 1 << 30: self.wfile.write(b"\0" * 65536); sent += 65536
            elif self.path == "/huge.png": self.wfile.write(png(60000, 60000, (1, 2, 3), 10))
            elif self.path == "/page.png": self.wfile.write(b"<html>not a picture</html>")
            else: self.wfile.write(png(300, 120, (157, 140, 255)))
        except OSError:
            open(f"{S}/site.log", "a").write(f"{self.path}: hung up after {sent >> 20} MB\n")
    def log_message(self, *a): pass
ThreadingHTTPServer(("127.0.0.1", port), Site).serve_forever()
