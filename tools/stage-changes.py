"""A project with finished tasks, to look at what each changed (docs/files.md, What a task changed): python3 tools/stage-changes.py <dir>. <dir>/projects/garden has
a task with every kind of file in it and another's work between its commits (hgm-chng22), one with 6000 lines and minified code (hgm-chng33), one whose work stayed on a branch of
the repository in repos/ (hgm-chng44), one without commits (hgm-chng55), one whose commit git has lost (hgm-chng66).
The server: LUNOKOD_STATE=<dir>/state LUNOKOD_CONFIG=<dir>/config.json lunokod serve."""
import json, os, shutil, subprocess, sys, time
S, here = os.path.abspath(sys.argv[1]), os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
P = S + '/projects'; g = P + '/garden'; now = int(time.time() * 1000); m = 60000
for d in ('/state/chats', '/state/tasks'): os.makedirs(S + d, exist_ok=True)
def git(d, *a): return subprocess.run(['git', '-C', d, '-c', 'user.name=T', '-c', 'user.email=t@localhost', *a], check=True, capture_output=True, text=True).stdout.strip()
def put(path, text, d=g):
    os.makedirs(os.path.dirname(d + '/' + path), exist_ok=True)
    open(d + '/' + path, 'wb' if isinstance(text, bytes) else 'w').write(text)
def commit(subject, d=g):
    git(d, 'add', '-A'); git(d, 'commit', '-qm', subject)
    return dict(hash=git(d, 'rev-parse', '--short', 'HEAD'), subject=subject)
def swap(path, *pairs):
    s = open(g + '/' + path).read()
    for a, b in pairs:
        assert a in s, a
        s = s.replace(a, b, 1)
    put(path, s)
json.dump({'projects_dir': P, 'sketches_dir': S + '/sketches', 'mac_name': 'Scratch'}, open(S + '/config.json', 'w'))
shutil.rmtree(g, ignore_errors=True); os.makedirs(g); git(g, 'init', '-q', '-b', 'main')
icon = open(here + '/ios/Lunokod/Assets.xcassets/AppIcon.appiconset/icon.png', 'rb').read()
other = next(open(os.path.join(d, f), 'rb').read() for d, _, fs in os.walk(here + '/tools') for f in sorted(fs) if f.endswith('.png') and os.path.getsize(os.path.join(d, f)) < 900000)
swift = 'import Foundation\n\n/// The garden, by its beds.\nstruct Garden {\n    var beds: [Bed]\n    let name: String\n\n' + '\n'.join(f'    func step{i}(_ a: Int) -> String {{\n        // step {i}\n        return "step {i}: \\(a)"\n    }}\n' for i in range(40)) + '}\n'
put('lunokod.json', '{"repos": {"site": {}}}\n'); put('.gitignore', 'repos/\n')
put('Sources/Garden/Garden.swift', swift); put('Sources/Garden/Old.swift', 'func old() {\n    print("nobody calls it")\n}\n')
put('art/icon.png', icon); put('tools/run.sh', '#!/bin/sh\necho watering\n'); put('README.md', '# Garden\n\nWaters the beds.\n'); put('.env', 'TOKEN=old-made-up\n')
commit('Begin')
swap('Sources/Garden/Garden.swift', ('    var beds: [Bed]\n', '    var beds: [Bed]\n    /// How long a bed is watered, in seconds; nil: until the soil is wet enough, which only the beds with a sensor can tell.\n    var wateredFor: Int?\n'),
     ('        // step 1\n        return "step 1: \\(a)"\n', '        /* watered by hand\n           before noon */\n        guard a > 0 else { return "dry" }\n        return "step 1, bed \\(a)"\n'))
put('Sources/Garden/Water.swift', 'import Foundation\n\n/// Opens the tap, waits, closes it.\nfunc water(_ bed: Bed, for seconds: Int) async throws {\n    try await bed.tap.open()\n    defer { bed.tap.close() }\n    try await Task.sleep(for: .seconds(seconds))\n}\n')
a1 = commit('Beds are watered for a time of their own')
os.remove(g + '/Sources/Garden/Old.swift'); put('art/icon.png', other); put('art/data.bin', bytes(range(256)) * 40); put('.env', 'TOKEN=new-made-up\n'); os.chmod(g + '/tools/run.sh', 0o755)
swap('README.md', ('Waters the beds.', 'Waters the beds, each for as long as it needs.'))
a2 = commit('The old way is gone')
swap('Sources/Garden/Garden.swift', ('"step 20: ', '"the other task was here: ')); put('Sources/Garden/Theirs.swift', '// of another task\n')
commit("Another task's work")
swap('Sources/Garden/Garden.swift', ('"step 39: ', '"the last step: '))
a3 = commit('The last step says so')
def big(n): return 'package main\n\n' + '\n'.join(f'// func{i} does it\nfunc func{i}(a int, b string) (string, error) {{\n\tif a > {i * n} {{\n\t\treturn fmt.Sprintf("%d and %s, and quite a long line that has to be wrapped on a phone", a, b), nil\n\t}}\n\treturn "", errors.New("no {i}")\n}}\n' for i in range(750))
put('made/big.go', big(1)); commit('Made')
put('made/big.go', big(2)); put('made/new.go', big(3)); put('made/min.js', 'var a=' + '+'.join(f'f({i},"x{i}")' for i in range(30000)) + ';\n')
for i in range(300): put(f'made/parts/part{i:03}.txt', f'part {i}\n')
b1 = commit('Made anew')
swap('README.md', ('# Garden', '# The garden')); commit('And others went on')
r = g + '/repos/site'
put('index.html', '<h1>Garden</h1>\n<p class="a">hi</p>\n', r); git(P, 'init', '-q', '-b', 'develop', r); commit('begin', r)
git(r, 'switch', '-qc', 'hgm-chng44'); put('index.html', '<h1>Garden</h1>\n<p class="a">Welcome to the <b>garden</b></p>\n', r); put('new.css', 'p { color: red }\n', r)
c1 = commit('Welcome', r); git(r, 'switch', '-q', 'develop')
chat = 'aaaaaaa7-1111-4222-8333-444444444444'
def task(key, title, repos, i, report):
    at = now - (i + 1) * 60 * m
    json.dump(dict(id='T-' + key, key=key, title=title, text=title + '.', created=at - 30 * m, done=at, result=report, project='garden', status='done', order=i, updated=at, auto=True,
        runs=[dict(started=at - 20 * m, ended=at, how='done', repos=repos)], events=[dict(at=at - 30 * m, kind='added'), dict(at=at - 20 * m, kind='started'), dict(at=at, kind='done', text=report)]), open(f'{S}/state/tasks/{key}.json', 'w'), ensure_ascii=False)
own = lambda *cs: dict(path='.', copy=1, branch='main', commits=list(cs))
task('hgm-chng22', 'У каждой грядки своё время полива', [own(a3, a2, a1)], 0, 'Каждая грядка поливается столько, сколько ей нужно.')
task('hgm-chng33', 'Большая переделка', [own(b1)], 1, 'Переделано много файлов сразу.')
task('hgm-chng44', 'Приветствие на сайте', [dict(path='repos/site', copy=1, branch='develop', unfinished=[dict(name='hgm-chng44', commits=[c1])])], 2, 'Приветствие готово, лежит на ветке hgm-chng44 в site.')
task('hgm-chng55', 'Проверить, хватает ли воды', [own()], 3, 'Хватает, ничего менять не пришлось.')
task('hgm-chng66', 'Давняя задача', [own(dict(hash='deadbee', subject='Long ago'))], 4, 'Сделано давно.')
iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
json.dump(dict(meta=dict(id=chat, project='garden', title='garden', created=iso, updated=iso, started=True, prompt_rev=99, auto=dict(paused=True)), items=[
    dict(id='u1', kind='user', text='Что сделано?', ts=iso, state='sent'), dict(id='x0', kind='text', text='Полив налажен: у каждой грядки своё время, и кран закрывается сам. Осталось приветствие на сайте.', ts=iso, state='done'), dict(id='x1', kind='text', text='hgm-chng22, hgm-chng33, hgm-chng44, hgm-chng55 и hgm-chng66.', ts=iso, state='done'), dict(id='n1', kind='turn', ts=iso, duration_ms=9000)]),
    open(f'{S}/state/chats/{chat}.json', 'w'), ensure_ascii=False)
print(chat)
