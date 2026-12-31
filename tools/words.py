#!/usr/bin/env python3
"""The words of both apps against each other: tools/words.py. Every text is tr("English", "Русский") (trc too), in Swift and in Kotlin alike.
Fails if the Android app says in Russian something else than the iPhone's for the same English, or if a word varies in one language only.
What varies is "*", so "\\(n) files" and "$n files" are the same; of `if` and `?:` all the texts are taken, in their order.
-v: also what only the Android app says, with the iPhone's English for the same Russian if there is one (perhaps the English differs by mistake)."""
import os, re, sys
from collections import defaultdict
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__)))

def literal(s, i, swift):
    """The string that begins at s[i]: its text with "*" for what varies, and where it ends."""
    long = s.startswith('"""', i); end = '"""' if long else '"'; i += len(end); out = []
    while not s.startswith(end, i):
        c = s[i]
        if swift and s.startswith('\\(', i): i = close(s, i + 2, swift); out.append('*')
        elif not swift and s.startswith('${', i): i = close(s, i + 2, swift); out.append('*')
        elif not swift and c == '$' and re.match(r'[A-Za-z_]', s[i + 1]): i = re.compile(r'\w+').match(s, i + 1).end(); out.append('*')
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
        if s[i] == '"': i = literal(s, i, swift)[1]; continue
        if (j := comment(s, i, swift)): i = j; continue
        deep += (s[i] in '([{') - (s[i] in ')]}'); i += 1
    return i

def pairs(s, swift):
    """(where, English, Russian), each a tuple of the texts in that argument."""
    i = 0
    while i < len(s):
        if s[i] == '"':
            # What stands inside "\(tr(...))" counts too
            text, j = literal(s, i, swift)
            if '*' in text:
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
        if s[i] == '"':
            # A comparison (s == "x" ? ...) isn't said
            text, j = literal(s, i, swift)
            if not re.search(r'[=!]= $', s[:i][-3:]) and not re.search(r'\bformat: $|\bof: $|\bwith: $', s[:i][-8:]): args[-1].append(text)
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

def app(folder, ending, swift):
    out = defaultdict(lambda: defaultdict(list))
    for top, _, files in os.walk(os.path.join(root, folder)):
        for f in sorted(files):
            if f.endswith(ending):
                path = os.path.join(top, f); s = open(path, encoding='utf-8').read()
                try:
                    for at, en, ru in pairs(s, swift): out[en][ru].append(f'{os.path.relpath(path, root)}:{s.count(chr(10), 0, at) + 1}')
                except IndexError: sys.exit(f"{path}: can't be read, a string or a bracket isn't closed")
    return out

def main():
    iphone, android = app('ios/Hegemon', '.swift', True), app('android/app/src/main', '.kt', False)
    if len(iphone) < 1000 or not android: sys.exit(f'only {len(iphone)} and {len(android)} texts found: the search is broken')
    say = lambda t: ' | '.join(t)
    english = {ru: en for en, all in iphone.items() for ru in all}
    bad = own = 0
    for en, all in android.items():
        for ru, where in all.items():
            if en in iphone and ru not in iphone[en]:
                bad += 1; print(f'{where[0]}: "{say(en)}" is "{say(ru)}"')
                for r, w in iphone[en].items(): print(f'  on the iPhone "{say(r)}", {w[0]}')
            elif en not in iphone:
                own += 1
                if '-v' in sys.argv: print(f'{where[0]}: only here: "{say(en)}", "{say(ru)}"' + (f'; the iPhone has "{say(english[ru])}" for it' if ru in english else ''))
            if len(en) == len(ru) == 1 and ('*' in en[0]) != ('*' in ru[0]) and ru not in iphone.get(en, ()):
                bad += 1; print(f'{where[0]}: varies in one language only: "{say(en)}", "{say(ru)}"')
    print(f'{len(iphone)} texts on the iPhone, {len(android)} on Android, {own} of them only there' + (f'; {bad} to be mended' if bad else ': the same words'))
    sys.exit(bool(bad))
main()
