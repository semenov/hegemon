"""What a listener makes of the voice: `tools/film.py hear` has GigaAM, on this computer, write down the pieces, and shows where that differs from the text.
A difference is a place to listen to, not always a mistake: the listener misses names. The recognizer is the one Hegemon dictates with."""
import base64, difflib, glob, json, os, re, subprocess

here = os.path.dirname(os.path.abspath(__file__)); root = os.path.dirname(os.path.dirname(here))


def words(s): return re.findall(r'[а-яa-z0-9]+', s.lower().replace('ё', 'е').replace('+', ''))


def hear(pieces, quiet=False):
    python = next(iter(glob.glob(os.path.expanduser('~/Library/Application Support/hegemon/gigaam/venv/bin/python'))), None)
    if not python: raise SystemExit('no recognizer here: docs/film.md, The voice')
    p = subprocess.Popen([python, root + '/backend/dictation_giga.py', os.path.expanduser('~/Library/Application Support/hegemon/gigaam/models')], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
    json.loads(p.stdout.readline()); wrong = total = 0
    for x in pieces:
        pcm = subprocess.run(['ffmpeg', '-v', 'error', '-i', x['wav'], '-af', 'apad=pad_dur=1', '-ar', '16000', '-ac', '1', '-f', 's16le', '-'], capture_output=True, check=True).stdout
        for m in (dict(id=x['id'], audio=base64.b64encode(pcm).decode()), dict(id=x['id'], end=True)): p.stdin.write(json.dumps(m) + '\n')
        p.stdin.flush(); text = ''
        while True:
            a = json.loads(p.stdout.readline()); text += a.get('text', '')
            if a.get('done') or a.get('error'): break
        want, got = words(x['spoken']), words(text); total += len(want)
        bad = [(' '.join(want[i:j]), ' '.join(got[k:l])) for op, i, j, k, l in difflib.SequenceMatcher(None, want, got, False).get_opcodes() if op != 'equal']
        wrong += sum(max(len(a.split()), len(b.split())) for a, b in bad)
        if not quiet: print(f"{x['id']}: " + ('as written' if not bad else '; '.join(f'«{a}» heard as «{b}»' for a, b in bad)), flush=True)
    p.stdin.close(); print(f'{wrong} words of {total} heard otherwise')
