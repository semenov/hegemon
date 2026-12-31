#!/usr/bin/env python3
"""The film about Lunokod, made and made again by one command (docs/film.md):
  tools/film.py                      whatever is out of date: voice, shots, picture; the film is ~/.hegemon/film/film.mp4
  tools/film.py --scene result       that scene alone, as ~/.hegemon/film/scene-result.mp4
  tools/film.py voice [piece ...]    the voice alone; read: how each piece was read, with the stresses; hear: what a listener makes of it
  tools/film.py shoot [take ...]     these takes anew (all without a name), as after a change of the app; new: those never shot
  tools/film.py --in en ...          the same in English, all of it apart: ~/.hegemon/film/en/film.mp4; its words: tools/film/en
  tools/film.py list                 pieces with their lengths, and what's out of date
  tools/film.py web                  the finished film made light for the site: ~/.hegemon/film/film-web.mp4 and film-web.jpg
What's said and shown: tools/film/scenes/*.toml. What's pressed: tools/film/takes/*.toml. The app's name, the voice: tools/film/film.toml;
FILM_VOICE=silero/eugene before the command tries another voice."""
import base64, glob, hashlib, json, os, re, shutil, signal, subprocess, sys, time, tomllib

root = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); here = root + '/tools/film'
F = os.path.expanduser('~/.hegemon/film')
load = lambda f: tomllib.load(open(f, 'rb'))


def translated(lang):
    """tools/film in another language, a copy in ~/.hegemon/film/<lang>/src that all the rest then works from: whatever Russian stands in its files is put in the
    words of <lang>/screens.toml, film.toml and words.toml are that language's own, and what's made goes to its own folder. Russian without a word there: stop."""
    own = f'{here}/{lang}'; to = f'{F}/{lang}/src'; table = load(own + '/screens.toml'); left = {}
    if bad := [v for v in table.values() if re.search('[\'"\u0400-\u04ff]', v.strip("'") if v[0] == "'" else v) and v != 'lang="en"']: raise SystemExit(f'{lang}/screens.toml: a quote or Russian in {bad}')
    every = re.compile('|'.join(re.escape(k) for k in sorted(table, key=len, reverse=True)))
    for f in glob.glob(here + '/**/*', recursive=True):
        rel = os.path.relpath(f, here); name = os.path.basename(f)
        if os.path.isdir(f) or rel.split('/')[0] in (lang, '__pycache__'): continue
        text = open(own + '/' + name if rel in ('film.toml', 'words.toml') else f).read()
        if rel not in ('check.py', 'hear.py', 'voices.py') and not rel.startswith('scenes/'): # those have Russian of their own; the scenes' words are in <lang>/scenes.toml
            text = every.sub(lambda m: table[m[0]], text)
            if x := re.findall('[^\n]*[\u0400-\u04ff][^\n]*', text): left[rel] = x
        text = text.replace('os.path.dirname(os.path.dirname(here))', repr(root)).replace("'~/.hegemon/film/app'", f"'~/.hegemon/film/{lang}/app'")
        os.makedirs(os.path.dirname(f'{to}/{rel}'), exist_ok=True)
        if not os.path.exists(f'{to}/{rel}') or open(f'{to}/{rel}').read() != text: open(f'{to}/{rel}', 'w').write(text); shutil.copymode(f, f'{to}/{rel}')
    if left: raise SystemExit(f'no words for this in tools/film/{lang}/screens.toml:\n' + '\n'.join(f'  {k}: {l.strip()}' for k, v in left.items() for l in v))
    return to


words = None # what's said, in another language: the words of a piece over those of ../scenes
if '--in' in sys.argv:
    i = sys.argv.index('--in'); lang = sys.argv[i + 1]; del sys.argv[i:i + 2]
    words = load(f'{here}/{lang}/scenes.toml'); here = translated(lang); F += '/' + lang
sys.path.insert(0, here)
film = load(here + '/film.toml')
if v := os.environ.get('FILM_VOICE'): film['voice'] |= dict(zip(('engine', 'speaker'), v.split('/'))) # silero/eugene: to try one
sha = lambda *x: hashlib.sha256(json.dumps(x, ensure_ascii=False, sort_keys=True).encode()).hexdigest()[:12]
say = lambda *x: print(*x, flush=True)
APP = 'ai.semenov.hegemon'
PORT = 18471 + 100 * int(os.environ.get('HEGEMON_COPY') or 0)


def run(*a, **k):
    r = subprocess.run([str(x) for x in a], capture_output=True, text=True, **k)
    if r.returncode: raise SystemExit(f'{" ".join(map(str, a))[:300]}\n{(r.stdout + r.stderr)[-2500:]}')
    return r.stdout


def length(f): return float(run('ffprobe', '-v', 'error', '-show_entries', 'format=duration', '-of', 'csv=p=0', f))


def named(x):
    if isinstance(x, str): return x.replace('${app}', film['name'])
    if isinstance(x, list): return [named(i) for i in x]
    if isinstance(x, dict): return {k: named(v) for k, v in x.items()}
    return x


# ---- the script ----

def scenes():
    out = []
    for f in sorted(glob.glob(here + '/scenes/*.toml')):
        s = load(f); s['id'] = os.path.basename(f)[:-5].split('-', 1)[1]
        if words is not None:
            s['title'] = words[s['id']]['title']
            for p in s['piece']:
                for k in ('text', 'say', 'big', 'how', 'note', 'card'): # none of the Russian ones is left
                    if k in words[s['id']][p['id']]: p[k] = words[s['id']][p['id']][k]
                    elif k in ('say', 'how'): p.pop(k, None)
                    elif k in p: raise SystemExit(f"{s['id']}-{p['id']} has no {k} in that language")
        for n, p in enumerate(s['piece']):
            p['id'] = f"{s['id']}-{p.get('id', n + 1)}"
            p['spoken'] = spoken(p.get('say') or p['text']); p['text'] = named(p['text'])
            v = film['voice']; p['told'] = f"[{p['how']}] {p['spoken']}" if 'how' in p and v['engine'] == 'eleven' else p['spoken'] # only that one understands how
            p['wav'] = f"{F}/voice/{p['id']}-{v['engine']}-{sha(v['speaker'], v['speed'], p['told'], *([v['model'], v['stability']] if v['engine'] == 'eleven' else []))}.wav"
        out.append(s)
    return out


def spoken(text):
    text = text.replace('${app}', film['name_said'])
    for w, by in sorted(load(here + '/words.toml').items(), key=lambda x: -len(x[0])):
        text = re.sub(rf'(?<![\w-]){re.escape(w)}(?![\w-])', by, text, flags=re.I)
    if words is None and (left := re.findall(r'[A-Za-z]+', text)): raise SystemExit(f'the voice can\'t say {left}: add to tools/film/words.toml, or a `say` to the piece: {text}')
    return text


# ---- the voice ----

def voice(pieces):
    import voices
    os.makedirs(F + '/voice', exist_ok=True)
    todo = [p for p in pieces if not os.path.exists(p['wav'])]
    if not todo: return
    say(f"voice: {len(todo)} of {len(pieces)} pieces, {film['voice']['engine']} {film['voice']['speaker']}")
    raw = [(p['told'], p['wav'][:-4] + '.raw.wav') for p in todo]
    voices.ENGINES[film['voice']['engine']](raw, dict(film['voice'], language=film.get('language', 'ru')))
    for n, (p, (_, r)) in enumerate(zip(todo, raw), 1):
        # One loudness for all, without the quiet at the ends: the pauses are the film's.
        trim = 'silenceremove=start_periods=1:start_threshold=-50dB:start_silence=0.04'
        clean = f"{trim},areverse,{trim},areverse,atempo={film['voice']['speed']}"
        m = subprocess.run(['ffmpeg', '-hide_banner', '-i', r, '-af', clean + ',ebur128', '-f', 'null', '-'], capture_output=True, text=True).stderr
        gain = -17 - float(re.findall(r'I:\s+(-?[\d.]+) LUFS', m)[-1])
        run('ffmpeg', '-y', '-v', 'error', '-i', r, '-af', f'{clean},volume={gain:.2f}dB,alimiter=limit=0.89:level=false', '-ar', 48000, '-ac', 1, p['wav'])
        os.remove(r)
        if os.path.exists(r[:-4] + '.read'): os.replace(r[:-4] + '.read', p['wav'][:-4] + '.read')
        for old in glob.glob(f"{F}/voice/{p['id']}-{film['voice']['engine']}-" + '[0-9a-f]' * 12 + '.*'):
            if not old.startswith(p['wav'][:-4]): os.remove(old)
        say(f"  {n}/{len(todo)} {p['id']} {length(p['wav']):.1f} s")


# ---- the shots: tools/film/shoot.py ----

def take_key(name):
    """A take is out of date once what's pressed in it, or what the stand-ins play, has changed. The app's own changes: `shoot`."""
    files = [f'{here}/takes/{name}.toml', here + '/agent.toml', here + '/stage.py', *sorted(glob.glob(here + '/city/*'))]
    return sha(film['name'], film['computer'], *[open(f).read() for f in files])


def takes_of(some): return list(dict.fromkeys(v['take'] for s in some for p in s['piece'] for v in views(p) if 'take' in v))


def stale(name):
    try: return open(f'{F}/takes/{name}/key').read() != take_key(name)
    except OSError: return True


def shoot(names):
    import shoot as s
    node()
    s.shoot(names, F, PORT, take_key)


# ---- the picture ----

def views(p): return p.get('view') or []


def marks(take):
    return json.load(open(f'{F}/takes/{take}/marks.json'))


def moment(take, at):
    """'sent', 'sent+1.5' or a number of seconds."""
    if isinstance(at, (int, float)): return float(at)
    m = re.fullmatch(r'([^+-]+?)\s*([+-]\s*[\d.]+)?', at); all = marks(take)['marks']
    if m[1] not in all: raise SystemExit(f'take {take} has no mark {m[1]}: {", ".join(all)}')
    return all[m[1]] + float((m[2] or '0').replace(' ', ''))


def parts_of(v):
    """From where to where of the take: one part, or with `parts` several, one after another."""
    return [(moment(v['take'], a), moment(v['take'], b)) for a, b, *_ in v.get('parts') or [(v['from'], v['to'])]]


def cut(v, seconds):
    """A shot of exactly that length: faster than life if it's longer than the words, its last picture held if it's shorter."""
    kind = 'phone' if v.get('of') == 'phone' else load(f"{here}/takes/{v['take']}.toml")['on']
    src = f"{F}/takes/{v['take']}/{v.get('of', 'screen')}.mp4"; info = marks(v['take'])
    parts = parts_of(v); whole = sum(b - a for a, b in parts)
    rate = max(1.0, min(whole / seconds, v.get('fastest', film['look']['fastest'])))
    key = sha(open(f"{F}/takes/{v['take']}/id").read(), v, parts, round(seconds, 3), 4)
    out = f'{F}/cut/{key}.mp4'
    if not os.path.exists(out):
        os.makedirs(F + '/cut', exist_ok=True)
        of = [x for a, b in parts for x in ('-ss', f'{a:.3f}', '-t', f'{b - a:.3f}', '-i', src)]
        joined = ''.join(f'[{i}:v]setpts=PTS-STARTPTS[p{i}];' for i in range(len(parts))) + ''.join(f'[p{i}]' for i in range(len(parts))) + f'concat=n={len(parts)}:v=1:a=0'
        run('ffmpeg', '-y', '-v', 'error', *of, '-filter_complex', f'{joined},setpts=PTS/{rate:.5f},fps=30,tpad=stop_mode=clone:stop_duration=60,format=yuv420p', '-t', f'{seconds:.3f}',
            '-c:v', 'h264_videotoolbox', '-b:v', '14M', '-g', 15, '-an', out + '.part.mp4')
        os.replace(out + '.part.mp4', out)
    touches, looks, gone = [], [], 0
    for i, (a, b) in enumerate(parts):
        if (own := v['parts'][i][2:] if 'parts' in v else []): looks.append(dict(at=round(gone / rate * 30), look=own[0]))
        touches += [dict(t, at=(gone + t['t'] - a) / rate) for t in info['touches'] if t.get('of', 'screen') == v.get('of', 'screen') and a - (0 if i else 1.2) <= t['t'] <= b]
        gone += b - a
    return dict(kind=kind, src=f'cut/{key}.mp4', touches=touches, looks=looks, size=info['size'][v.get('of', 'screen')], rate=rate)


def plan(s, number, last):
    """What Remotion draws: every piece with its frames, its shots cut to them."""
    pieces = []
    for p in s['piece']:
        speech = length(p['wav']); seconds = max(speech + p.get('pause', film['voice']['pause']), p.get('least', 0))
        for v in views(p):
            if 'take' in v: # it can't go faster than film.toml lets it: then the picture goes on in silence
                need = sum(b - a for a, b in parts_of(v)) / v.get('fastest', film['look']['fastest'])
                seconds = max(seconds, need)
        frames = round(seconds * 30)
        shots = [dict(v, **(cut(v, frames / 30) if 'take' in v else {})) for v in views(p)]
        pieces.append(dict(id=p['id'], frames=frames, text=p['text'], draw=p.get('draw', ''), look={k: p[k] for k in ('at', 'tone', 'note', 'zoom') if k in p}, big=named(p.get('big', '')), card=named(p.get('card')) if 'card' in p else None, shots=shots, wav='voice/' + os.path.basename(p['wav']), speech=speech))
    return dict(id=s['id'], number=number, last=last, title=named(s.get('title', '')), pieces=pieces, frames=sum(p['frames'] for p in pieces), name=film['name'], shown=film['look']['shown'])


def node():
    d = F + '/node'; os.makedirs(d, exist_ok=True)
    want = open(here + '/remotion/package.json').read()
    if not os.path.exists(d + '/node_modules') or not os.path.exists(d + '/package.json') or open(d + '/package.json').read() != want:
        say('Remotion: installing into ~/.hegemon/film/node')
        open(d + '/package.json', 'w').write(want); first = os.path.expanduser('~/.hegemon/film/node')
        if d != first and os.path.exists(first + '/node_modules') and not os.path.exists(d + '/node_modules'): run('cp', '-Rc', first + '/node_modules', d) # takes no room
        run('npm', 'install', '--no-audit', '--no-fund', cwd=d)
    if os.path.exists(d + '/src'): shutil.rmtree(d + '/src')
    shutil.copytree(here + '/remotion/src', d + '/src')
    # Inside the text itself: a font that's loaded holds the render up, or isn't there in its first frames.
    face = lambda n, w: "@font-face{font-family:'Exo 2';font-weight:%d;src:url(data:font/ttf;base64,%s)}" % (w, base64.b64encode(open(f'{root}/ios/Hegemon/Fonts/{n}.ttf', 'rb').read()).decode())
    open(d + '/src/fonts.ts', 'w').write('export const fonts = ' + json.dumps(face('Exo2-Regular', 400) + face('Exo2-SemiBold', 600) + face('Exo2-Bold', 700) + face('JetBrainsMono-Regular', 400).replace('Exo 2', 'JetBrains Mono')) + ';\n')
    return d


def picture(some, every):
    d = None; out = []
    for s in some:
        props = plan(s, every.index(s['id']) + 1, s['id'] == every[-1])
        src = [open(f).read() for f in sorted(glob.glob(here + '/remotion/src/*'))]
        key = sha(props, src); f = f"{F}/scene-{s['id']}.mp4"; out.append(f)
        if os.path.exists(f) and os.path.exists(f + '.key') and open(f + '.key').read() == key: continue
        d = d or node()
        say(f"picture: {s['id']}, {props['frames'] / 30:.0f} s")
        json.dump(props, open(f"{d}/{s['id']}.json", 'w'), ensure_ascii=False)
        p = subprocess.run(['npx', 'remotion', 'render', 'src/index.ts', 'Scene', f + '.part.mp4', f"--props={d}/{s['id']}.json", f'--public-dir={d}/public', '--codec=h264', '--crf=20', '--concurrency=6', '--log=error',
                            '--audio-codec=aac', '--pixel-format=yuv420p'], cwd=public(d))
        if p.returncode: raise SystemExit(f"{s['id']} isn't drawn")
        os.replace(f + '.part.mp4', f); open(f + '.key', 'w').write(key)
    return out


def public(d):
    """What the picture is drawn from. Links, so that Remotion doesn't copy the shots each time."""
    os.makedirs(d + '/public', exist_ok=True)
    for n in ('voice', 'cut'):
        if not os.path.islink(f'{d}/public/{n}'): os.symlink(f'{F}/{n}', f'{d}/public/{n}')
    return d


def music(some):
    """The bed under the voice, reckoned by tools/film/music.mjs: how full it is where, from the scenes (`music` of a scene or a piece)."""
    parts, at = [], 0.0
    for s in some:
        for p, drawn in zip(s['piece'], json.load(open(f"{F}/node/{s['id']}.json"))['pieces']):
            level = ('none', 'calm', 'full').index(p.get('music') or s.get('music', 'calm'))
            if not parts or parts[-1]['level'] != level: parts.append(dict(at=round(at, 3), level=level))
            at += drawn['frames'] / 30
    run('node', here + '/music.mjs', F + '/music.wav', json.dumps(parts), f'{at:.3f}')
    return F + '/music.wav'


def join(files, some):
    lst = F + '/join.txt'; open(lst, 'w').write(''.join(f"file '{f}'\n" for f in files)); out = F + '/film.mp4'
    loud = film['look'].get('music', 0)
    # Quieter while somebody speaks, up again in the pauses.
    mix = ['-i', music(some), '-filter_complex', f'[0:a]aresample=48000,aformat=channel_layouts=stereo,asplit[v][k];[1:a]volume={loud}[m];[m][k]sidechaincompress=threshold=0.02:ratio=4:attack=30:release=500[b];[v][b]amix=inputs=2:normalize=0:duration=first,alimiter=limit=0.9:level=false[a]', '-map', '0:v', '-map', '[a]'] if loud else []
    run('ffmpeg', '-y', '-v', 'error', '-f', 'concat', '-safe', 0, '-i', lst, *mix, '-c:v', 'copy', '-c:a', 'aac', '-b:a', '160k', '-movflags', '+faststart', out)
    used = {x['src'] for f in glob.glob(F + '/node/*.json') if os.path.basename(f) not in ('package.json', 'package-lock.json') for p in json.load(open(f)).get('pieces', []) for x in p['shots'] if 'src' in x}
    for f in glob.glob(F + '/cut/*'):
        if 'cut/' + os.path.basename(f) not in used: os.remove(f)
    return out


def web():
    """For the site: half the weight, the smallest text as sharp as before. The index comes first (it plays at once), a key frame every 2 s (seeking)."""
    film, out = F + '/film.mp4', F + '/film-web.mp4'
    import check
    if check.check(film, russian=words is None): raise SystemExit('NOT to be shown: there are words of the user\'s in it, see above')
    run('ffmpeg', '-y', '-v', 'error', '-i', film, '-c:v', 'libx264', '-preset', 'slow', '-crf', 26, '-profile:v', 'high', '-pix_fmt', 'yuv420p', '-g', 60,
        '-c:a', 'aac', '-b:a', '128k', '-map_metadata', -1, '-movflags', '+faststart', out + '.part.mp4')
    os.replace(out + '.part.mp4', out)
    run('ffmpeg', '-y', '-v', 'error', '-i', F + '/film.jpg', '-vf', 'scale=1600:-2', '-q:v', 4, F + '/film-web.jpg')
    say(f'{out}: {os.path.getsize(out) / 1e6:.0f} MB of {os.path.getsize(film) / 1e6:.0f}')


def main(a):
    only = None
    if '--scene' in a: i = a.index('--scene'); only = a[i + 1]; del a[i:i + 2]
    all = scenes(); every = [s['id'] for s in all]
    if only and only not in every: raise SystemExit(f'scenes: {", ".join(every)}')
    some = [s for s in all if only in (None, s['id'])]
    pieces = [p for s in some for p in s['piece']]; what = a[0] if a else 'all'
    if what in ('voice', 'read', 'hear'):
        if a[1:]: pieces = [p for p in pieces if any(p['id'].startswith(x) for x in a[1:])]
        voice(pieces)
        if what == 'read':
            for p in pieces: r = p['wav'][:-4] + '.read'; say(f"{p['id']}: " + (open(r).read() if os.path.exists(r) else p['spoken']))
        if what == 'hear': import hear; hear.hear(pieces, language=film.get('language', 'ru'))
    elif what == 'shoot':
        names = takes_of(some)
        shoot([n for n in names if stale(n)] if a[1:] == ['new'] else a[1:] or names)
    elif what == 'list':
        for s in some:
            say(f"\n{s['id']}: {s.get('title', '')}")
            for p in s['piece']: say(f"  {p['id']:14} {length(p['wav']) if os.path.exists(p['wav']) else 0:5.1f} s  {p['text']}")
        say('\nto shoot: ' + (', '.join(n for n in takes_of(some) if stale(n)) or 'nothing'))
    elif what == 'web': web()
    elif what == 'all':
        voice(pieces)
        if old := [n for n in takes_of(some) if stale(n)]: shoot(old)
        files = picture(some, every)
        out = files[0] if only else join(files, some)
        import check; bad = check.check(out, russian=words is None)
        say(f'{out}: {int(length(out) // 60)}:{length(out) % 60:04.1f}, {os.path.getsize(out) / 1e6:.0f} MB')
        if bad: raise SystemExit('NOT to be shown: there are words of the user\'s in it, see above')
    else: raise SystemExit(__doc__)


if __name__ == '__main__': main(sys.argv[1:])
