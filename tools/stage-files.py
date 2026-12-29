"""Projects to look at the files of (docs/files.md, Trying it): python3 tools/stage-files.py <dir> [ru]. <dir>/projects gets "hegemon", a clone of this one with
changes, a deleted file, things left out of git, keys, a picture and a file of 6000 lines; "around", which lies around a repository; "plain", without git. <dir>/state gets their chats.
The server: TOWER_STATE=<dir>/state TOWER_CONFIG=<dir>/config.json hegemon serve."""
import json, os, shutil, subprocess, sys, time
S, here = os.path.abspath(sys.argv[1]), os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
P = S + '/projects'
os.makedirs(S + '/state/chats', exist_ok=True); os.makedirs(P, exist_ok=True)
def git(d, *a): subprocess.run(['git', '-C', d, '-c', 'user.name=T', '-c', 'user.email=t@localhost', *a], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
def put(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, 'w').write(text)
json.dump({'projects_dir': P, 'sketches_dir': S + '/sketches', 'mac_name': 'Scratch'}, open(S + '/config.json', 'w'))
h = P + '/hegemon'
if not os.path.exists(h):
    subprocess.run(['git', 'clone', '-q', '--depth', '1', 'file://' + here, h], check=True)
    git(h, 'checkout', '-q', '-b', 'files-look')
    s = open(h + '/backend/feed.go').read().split('\n')
    s[30:31] = ['// A line of its own', s[30], '// and one more']; del s[60:63]
    put(h + '/backend/feed.go', '\n'.join(s))
    os.remove(h + '/backend/moved.go'); shutil.rmtree(h + '/tools/capsule-color-drafts')
    put(h + '/backend/new_thing.go', 'package main\n\n// new\nfunc newThing() string { return "new" }\n')
    open(h + '/.git/info/exclude', 'a').write('.env\nnode_modules/\n')
    put(h + '/.env', 'TOKEN=not-a-real-one\n')
    put(h + '/ios/build/log.txt', 'made\n')
    put(h + '/node_modules/x/index.js', 'x\n')
    put(h + '/samples/big.go', 'package main\n\n' + '\n'.join(f'// func{i} does it\nfunc func{i}(a int, b string) (string, error) {{\n\tif a > {i} {{\n\t\treturn fmt.Sprintf("%d and %s, and quite a long line that has to be wrapped on a phone", a, b), nil\n\t}}\n\treturn "", errors.New("no {i}")\n}}\n' for i in range(750)))
    put(h + '/samples/min.js', 'var a=' + '+'.join(f'f({i},"x{i}")' for i in range(30000)) + ';\n')
    put(h + '/samples/page.html', '<!doctype html>\n<html lang="en">\n<head>\n  <style>\n    .a { color: #fff; margin: 0 4px }\n  </style>\n</head>\n<body>\n  <p class="a">It\'s a page, 12 words</p>\n  <script>\n    const n = document.querySelector(".a"); // find\n  </script>\n</body>\n</html>\n')
    put(h + '/samples/run.sh', '#!/bin/bash\nset -euo pipefail\nfor f in *.txt; do\n  echo "file: $f" | tee -a log # don\'t stop\ndone\ncat <<EOF > out\nit\'s here\nEOF\necho done\n')
    put(h + '/samples/conf.toml', '[server]\nport = 8080 # the port\nname = "x"\ntags = ["a", "b"]\n')
    put(h + '/samples/deploy.yaml', "# it's here\nname: deploy\non:\n  push:\n    branches: [main]\nsteps:\n  - run: don't stop\n    if: true\n")
    put(h + '/samples/model.py', 'from dataclasses import dataclass\n\n@dataclass\nclass Point:\n    """Two numbers."""\n    x: int = 0\n\n    def far(self) -> float:\n        return (self.x ** 2) ** 0.5  # it\'s far\n')
    put(h + '/samples/lib.rs', "pub fn first<'a>(s: &'a str) -> Option<char> {\n    let c = s.chars().next()?; // the 'first'\n    println!(\"{}\", c);\n    Some(c)\n}\n")
    put(h + '/samples/view.tsx', 'import { useState } from "react";\n\nexport function View({ name }: { name: string }) {\n  const [n, setN] = useState<number>(0);\n  return <button onClick={() => setN(n + 1)}>{`${name}: ${n}`}</button>;\n}\n')
    put(h + '/samples/query.sql', "select id, count(*) from tasks -- all\nwhere name = 'x' group by id;\n")
    os.symlink('/etc', h + '/samples/etc')
    open(h + '/samples/data.bin', 'wb').write(bytes(range(256)) * 40)
a = P + '/around'
if not os.path.exists(a):
    put(a + '/hegemon.json', '{"repos": {"site": {}}}\n'); put(a + '/.gitignore', 'repos/\n'); put(a + '/notes.md', '# Notes\n\nOf the site.\n')
    git(P, 'init', '-q', '-b', 'main', a); git(a, 'add', '-A'); git(a, 'commit', '-qm', 'begin')
    r = a + '/repos/site'
    put(r + '/index.html', '<p>hi</p>\n'); git(P, 'init', '-q', '-b', 'develop', r); git(r, 'add', '-A'); git(r, 'commit', '-qm', 'begin')
    put(r + '/index.html', '<p>hello</p>\n'); put(r + '/new.css', 'p { color: red }\n')
put(P + '/plain/readme.txt', 'No git here\n'); put(P + '/plain/src/main.c', '#include <stdio.h>\nint main(void) { return 0; }\n')
now = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
for i, n in enumerate(['hegemon', 'around', 'plain']):
    cid = f'aaaaaaa{i}-1111-4222-8333-444444444444'
    json.dump(dict(meta=dict(id=cid, project=n, title=n, created=now, updated=now, started=True, prompt_rev=99, auto=dict(paused=True)), items=[
        dict(id='u1', kind='user', text='Покажи файлы проекта', ts=now, state='sent'), dict(id='x1', kind='text', text='Они под кнопкой «Файлы».', ts=now, state='done'), dict(id='n1', kind='turn', ts=now, duration_ms=9000)]),
        open(f'{S}/state/chats/{cid}.json', 'w'), ensure_ascii=False)
    print(n, cid)
