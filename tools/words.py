#!/usr/bin/env python3
"""The words of the interface in all its languages (docs/language.md): tools/words.py. In the code every text is tr("English", "Русский") (trc too),
in Swift, in Kotlin and in the browser's page (web/, TypeScript) alike; the server's are in backend/russian.json; the other languages in backend/words, app-*.json and server-*.json.
Fails if the Android app or the page says in Russian something else than the iPhone's for the same English, if a word varies in one language only, or if a
text isn't translated.
What varies is "*" (in the apps' files "{1}", "{2}"), so "\\(n) files" and "$n files" are the same; of `if` and `?:` all the texts are taken.
  tools/words.py --put < new.json   {"English": {"de": "…", "fr": "…", "es": "…", "pt-BR": "…", "ja": "…", "ko": "…"}, …}: puts them where they belong
  tools/words.py --missing [de]     what isn't translated, ready to be filled in, with its Russian and the place
  tools/words.py --tidy             takes out what nothing says any more
-v: also what only the Android app or the page says, with the iPhone's English for the same Russian if there is one (perhaps the English differs by mistake)."""
import json, os, re, sys
from collections import defaultdict
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__)))

HOLE = '\x01'
# `swift` below is the language of the code: True Swift, False Kotlin, None TypeScript.
def opens(s, i, swift): return s[i] == '"' or swift is None and s[i] == '`'
def literal(s, i, swift):
    """The string that begins at s[i]: its text with HOLE for what varies, and where it ends."""
    long = s.startswith('"""', i) and swift is not None; end = '"""' if long else s[i]; i += len(end); out = []
    while not s.startswith(end, i):
        c = s[i]
        if swift and s.startswith('\\(', i): i = close(s, i + 2, swift); out.append(HOLE)
        elif (swift is False or end == '`') and s.startswith('${', i): i = close(s, i + 2, swift); out.append(HOLE)
        elif swift is False and c == '$' and re.match(r'[A-Za-z_]', s[i + 1]): i = re.compile(r'\w+').match(s, i + 1).end(); out.append(HOLE)
        elif c == '\\' and (swift or not long):
            u = re.compile(r'\\u\{([0-9a-fA-F]+)\}|\\u([0-9a-fA-F]{4})').match(s, i)
            if u: out.append(chr(int(u[1] or u[2], 16))); i = u.end()
            else: out.append({'n': '\n', 't': '\t'}.get(s[i + 1], s[i + 1])); i += 2
        else: out.append(c); i += 1
    text = ''.join(out)
    return re.sub(r'\s*\n\s*', '\n', text).strip() if long else text, i + len(end)

letter = re.compile(r"'(?:\\u[0-9a-fA-F]{4}|\\.|[^'\\\n])'")
def comment(s, i, swift):
    """Past what's no code there: a comment, a letter of Kotlin's ('"', '{')."""
    if not swift and (m := letter.match(s, i)): return m.end()
    if s.startswith('//', i): return (s.find('\n', i) + 1 or len(s)) - 1
    if s.startswith('/*', i): return s.find('*/', i) + 2

def close(s, i, swift):
    """Past the bracket that closes the one before s[i]."""
    deep = 1
    while deep:
        if opens(s, i, swift): i = literal(s, i, swift)[1]; continue
        if (j := comment(s, i, swift)): i = j; continue
        deep += (s[i] in '([{') - (s[i] in ')]}'); i += 1
    return i

def pairs(s, swift):
    """(where, English, Russian), each a tuple of the texts in that argument."""
    if swift is None: # between the tags of JSX an apostrophe is no string: only the calls are looked at
        for m in re.finditer(r'(?<![\w.])(?<!function )trc?\(', s):
            if (p := call(s, m.end(), swift)): yield (m.start(), *p)
        return
    i = 0
    while i < len(s):
        if s[i] == '"':
            # What stands inside "\(tr(...))" counts too
            text, j = literal(s, i, swift)
            if HOLE in text:
                for m in re.finditer(r'\btrc?\(', s[i:j]):
                    if (p := call(s, i + m.end(), swift)): yield (i + m.start(), *p)
            i = j
        elif (j := comment(s, i, swift)): i = j
        elif (m := re.compile(r'\btrc?\(').match(s, i)) and (i == 0 or not re.match(r'[\w.]', s[i - 1])) and not re.search(r'fun[c]? $', s[:i][-6:]):
            if (p := call(s, m.end(), swift)): yield (i, *p)
            i = m.end()
        else: i += 1

def call(s, i, swift):
    args, deep = [[]], 0
    while True:
        if opens(s, i, swift):
            # A comparison (s == "x" ? ...) isn't said
            text, j = literal(s, i, swift)
            if not re.search(r'[=!]=\s$', s[:i][-3:]) and not re.search(r'\bformat: $|\bof: $|\bwith: $', s[:i][-8:]): args[-1].append(text)
            i = j; continue
        if (j := comment(s, i, swift)): i = j; continue
        if s[i] in ')]}':
            if not deep: break
            deep -= 1
        elif s[i] in '([{': deep += 1
        elif s[i] == ',' and not deep: args.append([])
        i += 1
    args = [tuple(a) for a in args if a]
    return args if len(args) == 2 else None

def glued(s, swift, path):
    """A text put together with "+" can't be found among the translations."""
    for m in re.finditer(r'(?<![\w.])trc?\(', s):
        i, deep = m.end(), 0
        while s[i] not in ',)' or deep:
            if opens(s, i, swift):
                i = literal(s, i, swift)[1]
                if re.match(r'\s*\+', s[i:]): sys.exit(f"{os.path.relpath(path, root)}:{s.count(chr(10), 0, i) + 1}: say the English whole, without +, or it can't be translated")
                continue
            if (j := comment(s, i, swift)): i = j; continue
            deep += (s[i] in '([{') - (s[i] in ')]}'); i += 1

def app(folders, ending, swift):
    out = defaultdict(lambda: defaultdict(list))
    for top, _, files in (w for folder in folders.split() for w in os.walk(os.path.join(root, folder))):
        for f in sorted(files):
            if f.endswith(ending):
                path = os.path.join(top, f); s = open(path, encoding='utf-8').read()
                try:
                    for at, en, ru in pairs(s, swift): out[en][ru].append(f'{os.path.relpath(path, root)}:{s.count(chr(10), 0, at) + 1}')
                    glued(s, swift, path)
                except IndexError: sys.exit(f"{path}: can't be read, a string or a bracket isn't closed")
    return out

NAME = 'Lunokod'
folder = os.path.join(root, 'backend/words')
def flat(s): return '\n'.join(l for l in (l.strip() for l in s.split('\n')) if l) if '\n' in s else s
def key(t):
    """As the apps look for it (Phrase.swift): "{1} files"."""
    n = iter(range(1, 99))
    return flat(re.sub(HOLE, lambda _: '{%d}' % next(n), t)).replace(NAME, '{app}')

def wanted(*apps):
    """What has to be translated: {English: (Russian, where)} for the apps, and for the server."""
    ours, server = {}, {}
    for all in apps:
        for en, said in all.items():
            for ru, where in said.items():
                for i, t in enumerate(en):
                    if not re.search(r'[^\W\d_]', re.sub(HOLE, '', t)): continue
                    was = ours.setdefault(key(t), {})
                    was.setdefault((ru[i] if len(en) == len(ru) else ' | '.join(ru)).replace(HOLE, '*'), where[0])
    pieces = json.load(open(os.path.join(folder, 'pieces.json'), encoding='utf-8'))
    for en, ru in json.load(open(os.path.join(root, 'backend/russian.json'), encoding='utf-8')).items(): server[en.replace(NAME, '{app}')] = {ru: 'backend/russian.json'}
    for en in pieces['texts'] + pieces['names']: server.setdefault(en.replace(NAME, '{app}'), {'': 'backend/words/pieces.json'})
    return {'app': ours, 'server': server}

LANGUAGES = ['de', 'fr', 'es', 'pt-BR', 'ja', 'ko']
def path(kind, lang): return os.path.join(folder, f'{kind}-{lang}.json')
def load(kind, lang):
    try: return json.load(open(path(kind, lang), encoding='utf-8'))
    except FileNotFoundError: return {}
def save(kind, lang, all):
    with open(path(kind, lang), 'w', encoding='utf-8') as f: json.dump(dict(sorted(all.items())), f, ensure_ascii=False, indent=0); f.write('\n')

apart = re.compile(r' ‹(.*)›$', re.S)
def wrong(kind, en, said, known):
    """What's wrong with a translation, if anything."""
    base = apart.sub('', en)
    if base not in known: return 'nothing says it any more (--tidy)'
    if (m := apart.search(en)) and m[1] not in known[base]: return f'nothing has this Russian any more: {m[1]} (--tidy)'
    if not said.strip(): return 'empty'
    n = base.count('*') if kind == 'server' else len(set(re.findall(r'\{(\d+)\}', base)))
    used = {int(x) for x in re.findall(r'\{(\d+)[|}]', said)}
    if used - set(range(1, n + 1)): return f'it has no {{{max(used)}}}'
    if lost := set(range(1, n + 1)) - used: return f'{{{min(lost)}}} is missing'
    if re.search(r'\{(?!\d+(\|[^|{}]*\|[^|{}]*)?\}|app\})', said) and '{' not in re.sub(r'\{\w+\}', '', base): return 'a bracket that is no {1}, {1|one|more} or {app}'
    if NAME in said: return f'"{NAME}" is {{app}} in a translation'
    if kind == 'app' and '\n' not in base:
        for side, f in (('begins', lambda s: s.lstrip(' ')), ('ends', lambda s: s.rstrip(' '))):
            if (f(base) != base) != (f(said) != said) and not said.endswith(('\u3000', '：', '、', '。')) and not (side == 'begins' and said[0] in '、。（') : return f'it {side} with a space in one language only'

def main():
    iphone, android = app('ios/Hegemon', '.swift', True), app('android/shared android/app/src/main android/desktop/src/main', '.kt', False)
    web = app('web/src', ('.ts', '.tsx'), None)
    if len(iphone) < 1000 or not android or not web: sys.exit(f'only {len(iphone)}, {len(android)} and {len(web)} texts found: the search is broken')
    want = wanted(iphone, android, web, *(app('ios/' + f, '.swift', True) for f in ('Shared', 'HegemonWidget', 'HegemonShare', 'HegemonNotify')))
    if '--put' in sys.argv:
        new = json.load(sys.stdin); bad = 0
        for lang in LANGUAGES:
            for kind, known in want.items():
                all = load(kind, lang); n = 0
                for en, said in new.items():
                    if kind == 'server' and apart.sub('', en) not in known or lang not in said: continue
                    if kind == 'app' and apart.sub('', en) not in known:
                        if apart.sub('', en) not in want['server']: bad += 1; print(f'{lang}: nothing says "{en}"')
                        continue
                    if (why := wrong(kind, en, said[lang], known)): bad += 1; print(f'{lang}: "{en}" is "{said[lang]}": {why}'); continue
                    all[en] = said[lang]; n += 1
                if n: save(kind, lang, all); print(f'{kind}-{lang}: {n} put in')
        sys.exit(bool(bad))
    if '--tidy' in sys.argv:
        for lang in LANGUAGES:
            for kind, known in want.items():
                all = load(kind, lang); kept = {en: s for en, s in all.items() if not (wrong(kind, en, s, known) or '').endswith('(--tidy)')}
                if len(kept) < len(all): save(kind, lang, kept); print(f'{kind}-{lang}: {len(all) - len(kept)} taken out')
        return
    if '--missing' in sys.argv:
        only = [a for a in sys.argv[1:] if a in LANGUAGES] or LANGUAGES; out = {}
        for kind, known in want.items():
            for en, ru in known.items():
                if (langs := [l for l in only if en not in load_once(kind, l)]): out[en] = {'ru': ' / '.join(ru), 'where': ', '.join(dict.fromkeys(ru.values())), **{l: '' for l in langs}}
        print(json.dumps(out, ensure_ascii=False, indent=1)); return
    iphone, android, web = ({tuple(t.replace(HOLE, '*') for t in en): {tuple(t.replace(HOLE, '*') for t in ru): w for ru, w in all.items()} for en, all in a.items()} for a in (iphone, android, web))
    say = lambda t: ' | '.join(t)
    english = {ru: en for en, all in iphone.items() for ru in all}
    bad, own = 0, [0, 0]
    for n, en, all in [(n, en, all) for n, a in enumerate((android, web)) for en, all in a.items()]:
        for ru, where in all.items():
            if en in iphone and ru not in iphone[en]:
                bad += 1; print(f'{where[0]}: "{say(en)}" is "{say(ru)}"')
                for r, w in iphone[en].items(): print(f'  on the iPhone "{say(r)}", {w[0]}')
            elif en not in iphone:
                if n and en in android and set(all) <= set(android[en]): continue
                own[n] += 1
                if '-v' in sys.argv: print(f'{where[0]}: only here: "{say(en)}", "{say(ru)}"' + (f'; the iPhone has "{say(english[ru])}" for it' if ru in english else ''))
            if len(en) == len(ru) == 1 and ('*' in en[0]) != ('*' in ru[0]) and ru not in iphone.get(en, ()):
                bad += 1; print(f'{where[0]}: varies in one language only: "{say(en)}", "{say(ru)}"')
    print(f'{len(iphone)} texts on the iPhone, {len(android)} on Android, {own[0]} of them only there, {len(web)} in the browser, {own[1]} only there' + (f'; {bad} to be mended' if bad else ': the same words'))
    sys.exit(bool(bad + others(want)))

once = {}
def load_once(kind, lang): return once.setdefault((kind, lang), load(kind, lang))

def others(want):
    """The other languages: what's missing or wrong there. A language counts from its first file on."""
    bad, missing = 0, defaultdict(list)
    for lang in LANGUAGES:
        if not os.path.exists(path('app', lang)): continue
        for kind, known in want.items():
            all = load_once(kind, lang)
            for en in known:
                if en not in all: missing[en].append(lang)
            for en, said in all.items():
                if (why := wrong(kind, en, said, known)): bad += 1; print(f'{os.path.relpath(path(kind, lang), root)}: "{en}" is "{said}": {why}')
    for en, langs in list(missing.items())[:40]: print(f'not translated into {", ".join(langs)}: "{en}"')
    if missing: print(f'{len(missing)} texts are to be translated, by whoever wrote them: tools/words.py --missing gives them, --put takes them back (docs/language.md, A new text)')
    for en, other in odd(want['app']): bad += 1; print(f'Android would take "{en}" for "{other}": word one of them differently')
    return bad + len(missing)

def odd(known):
    """Android finds a text by its shape (Wordbook.kt): two shapes mustn't be taken for each other."""
    hole = re.compile(r'\{\d+\}'); shapes = sorted(((hole.split(k), k) for k in known if hole.search(k)), key=lambda p: (len(''.join(p[0])), p[0][0]), reverse=True)
    whole = {k for k in known if not hole.search(k)}
    def cut(s, parts):
        if not s.startswith(parts[0]): return
        at = len(parts[0])
        for i, p in enumerate(parts[1:], 1):
            end = (len(s) - len(p) if s.endswith(p) else -1) if i == len(parts) - 1 else s.find(p, at)
            if end <= at: return
            at = end + len(p)
        return True
    for parts, k in shapes:
        for fill in ('3', 'shop'):
            s = hole.sub(fill, k)
            other = s if s in whole else next((o for p, o in shapes if cut(s, p)), k)
            if other != k: yield k, other; break
if __name__ == '__main__': main()
