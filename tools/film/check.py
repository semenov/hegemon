"""Is anything of the user's in the film (docs/film.md)? Reads what's written in a picture of each second and looks for their name, account, mail,
computer and projects. The words are taken from this computer as it runs, so that they aren't in git either."""
import glob, os, re, shutil, subprocess, tempfile

here = os.path.dirname(os.path.abspath(__file__)); F = os.path.expanduser('~/.hegemon/film')
OURS = {'city-rush', 'knockout', 'drone-show', 'ticket-hunter', 'hegemon', 'tower'} # the stage's own, and the app's


def out(*a): return subprocess.run(a, capture_output=True, text=True).stdout.strip()


def words():
    w = {out('id', '-un'), *out('id', '-F').split(), out('scutil', '--get', 'LocalHostName')}
    mail = out('git', '-C', here, 'config', 'user.email'); w |= {mail, *re.split(r'[.@]', mail.split('@')[0])}
    w |= set(out('git', '-C', here, 'config', 'user.name').split())
    w |= {d for d in os.listdir(os.path.expanduser('~/Dev')) if not d.startswith('.')}
    w = {x.lower() for x in w if len(x) > 3} - OURS - {'macbook'}
    ru = {}
    for a, b in dict(shch='щ', ya='я', yu='ю', zh='ж', kh='х', ch='ч', sh='ш', ts='ц').items(): ru[a] = b
    one = dict(zip('abvgdezijklmnoprstufyhcwxq', 'абвгдезийклмнопрстуфыхквкк'))
    def cyr(s):
        for a, b in ru.items(): s = s.replace(a, b)
        return ''.join(one.get(c, c) for c in s)
    names = {out('id', '-un').lower(), *out('id', '-F').lower().split()}
    return sorted(w | {cyr(n) for n in names if len(n) > 3})


def check(film, russian=True):
    """russian=False: neither is there to be anything in Cyrillic."""
    look = F + '/bin/look'; src = here + '/look.swift'
    if not os.path.exists(look) or os.path.getmtime(look) < os.path.getmtime(src):
        os.makedirs(F + '/bin', exist_ok=True); subprocess.run(['swiftc', '-O', src, '-o', look], check=True)
    d = tempfile.mkdtemp(prefix='hegemon-film-look.')
    try:
        subprocess.run(['ffmpeg', '-v', 'error', '-i', film, '-vf', 'fps=1', '-q:v', '3', d + '/%04d.jpg'], check=True)
        open(d + '/words', 'w').write('\n'.join(words() + ([] if russian else ['<cyrillic>'])))
        pics = sorted(glob.glob(d + '/*.jpg'))
        r = subprocess.run([look, d + '/words', *pics], capture_output=True, text=True, check=True).stdout.splitlines()
        r = [l for l in r if l.split('\t')[1] != 'math' or 'math' in re.sub(r'Math\.\w', '', l.split('\t')[2]).lower()] # JavaScript's, not a project of the user's
        if not russian: # in English a project's name may be an ordinary word, or a part of one ("allo" in "Allow"): the first is only shown
            r = [l for l in r if l.split('\t')[1] == '<cyrillic>' or re.search(r'(?<!\w)' + re.escape(l.split('\t')[1]) + r'(?!\w)', l.split('\t')[2].lower())]
            plain = set(open('/usr/share/dict/words').read().lower().split())
            for l in [l for l in r if l.split('\t')[1] in plain]: r.remove(l); print(f'  an ordinary word, look yourself: "{l.split(chr(9))[1]}" in: {l.split(chr(9))[2]}', flush=True)
        for l in sorted(r):
            f, w, t = l.split('\t'); print(f'  {int(os.path.basename(f)[:-4]) - 1} s: "{w}" in: {t}', flush=True)
        print(f'looked for the user\'s words in {len(pics)} pictures: {len(r)} found', flush=True)
        return len(r) + (not pics)
    finally: shutil.rmtree(d)


if __name__ == '__main__':
    import sys
    sys.exit(1 if check(sys.argv[1]) else 0)
