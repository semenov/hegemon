#!/usr/bin/env python3
"""A chat of answers with big pictures, for the memory they take (docs/testing.md): stage-pictures.py <scratch dir> [<how many>], its server
stopped. The pictures are drawn here: in turn a phone's screenshot, a wide one and a photo's shape."""
import json, os, struct, sys, time, zlib
S = os.path.abspath(sys.argv[1]); count = int(sys.argv[2]) if len(sys.argv) > 2 else 24; now = time.time()
ID = 'ddddddd1-1111-4222-8333-444444444444'
for d in ('state/chats', 'projects/pictures'): os.makedirs(f'{S}/{d}', exist_ok=True)
def png(path, w, h, n):
    rows = bytearray()
    for y in range(h):
        c = bytes(((x // 40 * 31 + y // 40 * 57 + n * 40) % 256) if k < 3 else 0 for x in range(0, w, 40) for k in range(3)) if y % 40 == 0 else c
        if y % 40 == 0: line = b'\0' + b''.join(bytes(c[i * 3:i * 3 + 3]) * 40 for i in range(len(c) // 3))[:w * 3]
        rows += line
    chunk = lambda t, d: struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d))
    open(path, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(bytes(rows), 1)) + chunk(b'IEND', b''))
iso = lambda ago: time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(now - ago * 60))
items = []
for n in range(count):
    w, h = [(1206, 2622), (2560, 1440), (2400, 1800)][n % 3]
    png(f'{S}/projects/pictures/p{n}.png', w, h, n)
    items += [dict(id=f'u{n}', kind='user', text=f'Picture {n}?', state='sent', ts=iso(count - n)),
              dict(id=f'a{n}', kind='text', text=f'Here it is.\n\n![Picture {n}](p{n}.png)\n\nAnd a line under it.', state='done', ts=iso(count - n))]
json.dump(dict(meta=dict(id=ID, project='pictures', title='pictures', created=iso(900), updated=iso(0), started=True, prompt_rev=99), items=items),
          open(f'{S}/state/chats/{ID}.json', 'w'))
