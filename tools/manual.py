#!/usr/bin/env python3
"""Checks the docs for people, manual/ (docs/manual.md), in all their languages: links, pictures, the contents, that every word in bold is on the app's
screens in that language, that a translation has everything the English page has, and that no English page has changed since it was translated.
  tools/manual.py --changed                      what changed in the English pages since then
  tools/manual.py --translated tasks.md …|all    after translating that into all seven languages (or if there's nothing to translate in it)
  tools/manual.py --words                        the screens' words the English pages have, in every language"""
import hashlib, json, re, subprocess, sys
from collections import Counter, defaultdict
from pathlib import Path
import words

ROOT = Path(__file__).resolve().parent.parent
MANUAL = ROOT / "manual"
LANGUAGES = ["ru", *words.LANGUAGES]
COLORS = {"pink", "mint", "violet", "blue", "yellow", "gray"}
MARKS = MANUAL / "translated.json"  # {page: git's name of the English text it was translated from}


def screens():
    """{English word of a screen: {language: {how it's said there}}}, without what's put in: of "Paused till {1}" the part around it is enough."""
    def cut(s):
        return [p for p in (p.strip(" :：…\u00a0") for p in re.split(r"\{\d+[^}]*\}|\*", words.apart.sub("", s))) if p]
    out = defaultdict(lambda: defaultdict(set))
    apps = [words.app("ios/Hegemon", ".swift", True), words.app("web/src", (".ts", ".tsx"), None)]
    for en, russian in words.wanted(*apps)["app"].items():
        for k in cut(en)[:1]:
            out[k]["en"].add(k)
            for ru in russian: out[k]["ru"].update(cut(ru))
    for lang in words.LANGUAGES:
        for en, said in words.load("app", lang).items():
            for k in cut(en)[:1]: out[k][lang].update(cut(said))
    return out


def slug(head):  # as GitHub makes them, and the site's build.py
    head = re.sub(r"\{\w+\|([^}]*)\}", r"\1", head).replace("`", "").replace("**", "")
    return re.sub(r"[^\w\- ]", "", head.lower()).strip().replace(" ", "-")


def bare(text):  # without the code, which has no links or bold
    return re.sub(r"`[^`\n]*`", "`", re.sub(r"^ *```.*?^ *```", "", text, flags=re.S | re.M))


def heads(text): return [(len(a), slug(h)) for a, h in re.findall(r"^(#+) (.+)$", bare(text), re.M)]
def shown(body):
    """What's in bold or in a color, without the beginnings of tips."""
    body = re.sub(r"^> \*\*[^*]+\*\*", "", body, flags=re.M)
    return [("bold", w) for w in re.findall(r"\*\*([^*]+)\*\*", body)] + re.findall(r"\{(\w+)\|([^}]+)\}", body)
def blob(path):
    data = path.read_bytes()
    return hashlib.sha1(b"blob %d\0" % len(data) + data).hexdigest()


def links(text, pages, name):
    """Where the links lead, a heading by its number: it's called otherwise in each language."""
    out = Counter()
    for to in re.findall(r"(?<!!)\[[^]]*\]\(([^)\s]+)\)", bare(text)):
        page, _, place = to.partition("#")
        if not to.startswith("https://"):
            all = [s for _, s in heads(pages.get(page or name, ""))]
            to = f"{page or name}, heading {all.index(place)}" if place in all else page
        out[to] += 1
    return out


def shape(text):
    """What a translation has to have as the English does."""
    body = bare(text)
    said = lambda code: re.sub(r'"[^"\n]*"', '""', code)  # what's in quotes in a command is translated
    return {
        "headings": [n for n, _ in heads(text)],
        "pictures": re.findall(r"!\[[^]]*\]\(([^)\s]+)\)", body),
        "rows of tables": len(re.findall(r"^\|", body, re.M)),
        "points of lists": Counter(re.findall(r"^ *(-|\d+\.) ", body, re.M)),
        "tips": len(re.findall(r"^ *> \*\*", body, re.M)),
        "blocks of code": [re.sub(r"^ +", "", said(c), flags=re.M) for c in re.findall(r"^ *```.*?^ *```", text, re.S | re.M)],
        "words in ``": Counter(said(c) for c in re.findall(r"`([^`\n]+)`", re.sub(r"^ *```.*?^ *```", "", text, flags=re.S | re.M))),
    }


def differs(ours, english):
    if isinstance(ours, Counter):
        return ", ".join([f"without {k}" for k in english - ours] + [f"{k} isn't in the English" for k in ours - english])
    return f"{ours}, in the English {english}"


def check(marks):
    bad, screen = [], screens()
    english = {p.name: p.read_text() for p in (MANUAL / "en").glob("*.md")}
    for lang in ["en", *LANGUAGES]:
        here = MANUAL / lang
        pages = {p.name: p.read_text() for p in here.glob("*.md")}
        for n in sorted(set(english) - set(pages)):
            bad.append(f"{lang}/{n}: not there, the English page isn't translated")
        for n in sorted(set(pages) - set(english)):
            bad.append(f"{lang}/{n}: no such English page")
        listed = re.findall(r"^- \[[^]]+\]\(([^)]+)\)", pages.get("contents.md", ""), re.M)
        for n in sorted(set(pages) - set(listed) - {"contents.md", "index.md"}):
            bad.append(f"{lang}/{n}: not in contents.md")
        if lang != "en" and listed != re.findall(r"^- \[[^]]+\]\(([^)]+)\)", english["contents.md"], re.M):
            bad.append(f"{lang}/contents.md: other pages, or another order, than in the English")
        used = set()
        for name, text in sorted(pages.items()):
            say = lambda what: bad.append(f"{lang}/{name}: {what}")
            body = bare(text)
            if len(re.findall(r"^# ", body, re.M)) != 1:
                say("one title with # is needed")
            for picture, to in re.findall(r"(!?)\[[^]]*\]\(([^)\s]+)\)", body):
                page, _, place = to.partition("#")
                if to.startswith("https://"):
                    continue
                if picture:
                    used.add(to)
                    if not (here / to).is_file():
                        say(f"no picture {to}")
                elif (page or name) not in pages:
                    say(f"no page {to}")
                elif place and place not in [s for _, s in heads(pages[page or name])]:
                    say(f"no such heading: {to}")
            for color, w in shown(body):
                if color != "bold" and color not in COLORS:
                    say(f"no color {color}")
                if lang == "en" and w.strip(" :…") not in screen:
                    say(f"“{w}” isn't on the app's screens")
            if lang == "en" or name not in english:
                continue
            ours, theirs = shape(text), shape(english[name])
            for what in ours:
                if ours[what] != theirs[what]:
                    say(f"{what}: {differs(ours[what], theirs[what])}")
            if (a := links(text, pages, name)) != (b := links(english[name], english, name)):
                say(f"links: {differs(a, b)}")
            left = set(shown(body))
            for color, w in sorted(set(shown(bare(english[name])))):
                ways = screen.get(w.strip(" :…"), {}).get(lang, set())
                there = {(c, s) for c, s in shown(body) if c == color and s.strip(" :：…\u00a0") in ways}
                left -= there
                if not there:
                    say(f"“{w}” ({color}) is missing, on the screens it's {' / '.join(f'“{s}”' for s in sorted(ways)) or 'nowhere'}")
            for color, w in sorted(left):
                say(f"“{w}” ({color}) isn't what the screens say for a word of the English page")
        for p in sorted((here / "img").iterdir()) if (here / "img").is_dir() else []:
            if f"img/{p.name}" not in used:
                bad.append(f"{lang}/img/{p.name}: on no page")
    if marks:
        known = json.loads(MARKS.read_text())
        late = [n for n in sorted(english) if known.get(n) != blob(MANUAL / "en" / n)]
        for n in late:
            bad.append(f"en/{n}: has changed since it was translated")
        if late:
            bad.append(f"Whoever changes an English page changes it in {', '.join(LANGUAGES)} at once: tools/manual.py --changed says what, --translated {' '.join(late)} when it's done (docs/manual.md)")
        for n in sorted(set(known) - set(english)):
            bad.append(f"translated.json: no page {n}")
    return bad


def main():
    known = json.loads(MARKS.read_text()) if MARKS.exists() else {}
    if "--words" in sys.argv:
        screen = screens()
        all = sorted({w.strip(" :…") for p in (MANUAL / "en").glob("*.md") for _, w in shown(bare(p.read_text()))})
        print(json.dumps({w: {l: sorted(screen.get(w, {}).get(l, [])) for l in LANGUAGES} for w in all}, ensure_ascii=False, indent=1))
        return
    if "--changed" in sys.argv:
        for p in sorted((MANUAL / "en").glob("*.md")):
            if known.get(p.name) == blob(p):
                continue
            print(f"\n=== {p.name}", flush=True)
            r = p.name in known and subprocess.run(["git", "-C", str(ROOT), "diff", "--no-color", "--word-diff=plain", known[p.name], "--", str(p.relative_to(ROOT))], capture_output=True, text=True)
            print("\n".join(r.stdout.splitlines()[4:]) if r and not r.returncode else "new, or what it was translated from isn't in git here: compare the whole page")
        return
    if "--translated" in sys.argv:
        names = sys.argv[sys.argv.index("--translated") + 1:]
        pages = {p.name: p for p in (MANUAL / "en").glob("*.md")}
        if not names or (wrong := [n for n in names if n != "all" and n not in pages]):
            sys.exit(f"which pages? {', '.join(sorted(pages))}, or all")
        known = {n: s for n, s in known.items() if n in pages}
        for n in pages if "all" in names else names:
            known[n] = blob(pages[n])
        MARKS.write_text(json.dumps(dict(sorted(known.items())), indent=0) + "\n")
    bad = check(MARKS.exists())
    print("\n".join(bad) or f"manual: fine, {1 + len(LANGUAGES)} languages")
    sys.exit(bool(bad))


if __name__ == "__main__":
    main()
