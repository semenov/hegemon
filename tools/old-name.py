#!/usr/bin/env python3
"""Where the names from before are still: Hegemon (until Jan 1, 2027), Tower before it, and hgm- (docs/renaming.md).

  tools/old-name.py         this repository: contents, names of files, branches. Fails where a place isn't on the list below
  tools/old-name.py --mac   also this Mac, only in the exact places that are ours; each is printed with what it is, a link is all right
  tools/old-name.py --list  what's allowed, how often it was met, and why
"""
import fnmatch, os, re, subprocess, sys
from pathlib import Path

root = Path(__file__).resolve().parent.parent
WORD = re.compile(r'(?i:hegemon|гегемон|ヘゲモン|헤게몬|tower)|(?<![A-Za-z0-9+/])hgm')

# (files, what may be there, why). A place is fine when one of these, in such a file, covers it.
ALLOWED = [
    ('*', r'hgm', "the tasks' numbers: chats, commits and the history name them"),
    ('*', r'hegemon-(code|push|direct|web|model|computer)-v1|tower-(blob|relay)-v1', 'what both sides sign or derive keys with'),
    ('*', r'(hegemon|tower)\.semenov\.ai', "the relay's addresses before, which go on working"),
    ('*', r'hegemon-82852', "Firebase's project, which Google doesn't rename"),
    ('docs/history.md docs/releases/* docs/renaming.md docs/contents.md CLAUDE.md', r'.+', 'tells of the old name'),
    ('tools/old-name.py backend/oldname.go backend/oldname_test.go ios/Lunokod/Net/OldName.swift', r'.+', 'the going over itself'),
    ('tools/vm/*', r'.+', 'tries the going over'),
    ('manual/*/install.md', r'`hegemon`', "the command of whoever hasn't updated yet"),
    ('docs/from-source.md docs/look.md', r'hegemon|tower', 'says what it was called, and the links to the command'),
    ('docs/friends-plan.md docs/protocol-review.md docs/protocol.md', r'tower', 'tells of the relay before and of words inside keys'),
    ('docs/engines.md', r'the tower chat', 'a chat by its name then'),
    ('Makefile .gitignore', r'hegemon|tower', 'the links to the command; what was built before'),
    ('backend/words.go backend/languages.go backend/main.go', r'hegemon', 'tells the agents and the reader of the old name'),
    ('backend/* tools/* relay/* android/* ios/* web/*', r'ai\.semenov\.(hegemon|tower)', 'the id before, to know it again'),
    ('backend/* tools/* android/* ios/* web/*', r'lunokod[|")/, ]+hegemon|LUNOKOD[|_\', ]+HEGEMON|Lunokod[|", ]+Hegemon|Hegemon\|Lunokod', 'known by either name'),
    ('backend/platform_linux.go', r'hegemon\.service', 'the service before'),
    ('backend/copies.go', r'put aside by Hegemon', 'a commit made before, to know it again'),
    ('backend/silence.go', r'hegemonsilent', "the agents' word before"),
    ('backend/update.go backend/main_test.go tools/film/stage.py', r'HEGEMON_|TOWER_', 'the variables before'),
    ('backend/release.go tools/release/main.go tools/release.sh relay/install.sh', r'hegemon', 'versions up to 0.1.2 know no other name of a release'),
    ('tools/mac-release.py', r"profile'?,? '?hegemon", "the keychain's profile for notarization"),
    ('ios/Lunokod/Model/Language.swift android/shared/kotlin/model/ServerText.kt web/src/model/words.ts backend/web/app.js', r'Hegemon', 'saved texts with the name before, shown with the new one'),
    ('ios/* android/* web/* backend/web/app.js', r'hegemon:?\\?[/"]|"tower"|HEGEMON_FROM|Tower began|Tower\'s own|hegemon"\)', "a link, a command or a server from before"),
    ('tools/deliver.py tools/deliver-check.py tools/sim.sh tools/sim-idle.py tools/android.sh tools/keep-mine.sh tools/restart-serve.sh', r'hegemon|tower', "until this Mac's folders, simulators and app have gone over"),
    ('ios/Lunokod/Views/Theme.swift android/shared/kotlin/views/Theme.kt docs/look.md', r'tower (light|beacon)', 'a light on a tower'),
    ('tools/film/* android/app/src/demo/assets/words.md backend/phone_e2e_test.go', r'tower', 'towers of a city, in the film and in examples'),
]
ALLOWED = [(files.split(), re.compile(what, 0 if 'Hegemon' in what or 'HEGEMON' in what else re.I), why) for files, what, why in ALLOWED]
met = [0] * len(ALLOWED)


def git(*a): return subprocess.run(['git', '-C', str(root), *a], capture_output=True, text=True, check=True).stdout


def fine(file, line, at):
    for i, (files, what, _) in enumerate(ALLOWED):
        if any(fnmatch.fnmatch(file, f) for f in files) and any(m.start() <= at < m.end() for m in what.finditer(line)):
            met[i] += 1
            return True
    return False


def repository():
    left = []
    for file in filter(None, git('ls-files', '-z', '-co', '--exclude-standard').split('\0')):
        path = root / file
        left += [f'{file}: its name' for m in WORD.finditer(file) if not fine(file, file, m.start())]
        if not path.is_file() or path.is_symlink(): continue
        data = path.read_bytes()
        if b'\0' in data[:8000]: continue
        for n, line in enumerate(data.decode('utf-8', 'replace').split('\n'), 1):
            left += [f'{file}:{n}: {line[max(0, m.start() - 60):m.end() + 60].strip()}' for m in WORD.finditer(line) if not fine(file, line, m.start())]
    for b in git('branch', '-a', '--format=%(refname:short)').split():
        if WORD.search(b) and not re.search(r'(^|/)hgm-[a-z0-9]{6}$', b): left.append(f'branch {b}')
    return left


def mac():
    """Only names, a level deep, never what's in the files: they're the user's."""
    home = Path.home()
    support = home / 'Library/Application Support'
    for where in [home, home / '.config', support, home / 'Library/LaunchAgents', home / 'Library/Logs', home / '.local/bin', Path('/Applications'),
                  home / 'Dev', home / '.claude/projects', home / '.lunokod', home / '.lunokod/copies', home / '.lunokod/deliver']:
        # The home folder itself isn't gone through: only our two names in it.
        names = ['.hegemon', '.tower'] if where == home else sorted(os.listdir(where)) if where.is_dir() else []
        for p in (where / n for n in names if re.search('hegemon|tower', n, re.I)):
            if p.is_symlink(): print(f'  link     {p} -> {os.readlink(p)}')
            elif p.exists(): print(f'  REMAINS  {p}')
    for file in [home / '.claude/CLAUDE.md', home / '.claude/settings.json', *(home / '.claude/projects').glob('-Users-*-Dev-*/memory/*.md')]:
        if file.is_file() and (n := len(re.findall('hegemon|tower', file.read_text(errors='replace'), re.I))): print(f'  words    {file}: {n}')


left = repository()
print('\n'.join(left))
if '--list' in sys.argv:
    for n, (files, what, why) in sorted(zip(met, ALLOWED), key=lambda x: -x[0]): print(f'{n:6}  {why}: {what.pattern}')
for n, (files, _, why) in zip(met, ALLOWED):
    if not n: print(f'no longer met, off the list with it: {why} ({" ".join(files)[:60]})')
if '--mac' in sys.argv:
    print('on this Mac:')
    mac()
print(f'{len(left)} places with an old name that nobody allowed' if left else f'fine: {sum(met)} places with an old name, each on the list')
sys.exit(bool(left))
