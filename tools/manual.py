#!/usr/bin/env python3
"""Checks the docs for people, manual/ (docs/manual.md): links, pictures, the contents, and that every word in bold is on the app's screens."""
import json, re, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
COLORS = {"pink", "mint", "violet", "blue", "yellow", "gray"}
words = [w for w in json.loads((ROOT / "backend/words/app-de.json").read_text())]
plain = {re.sub(r"\s*‹.*›$", "", w).strip(" :…") for w in words}
# "Paused till {1}": the part before what's put in is enough
begins = {w.split("{1}")[0].strip(" :") for w in words if "{1}" in w}


def slug(head):  # as GitHub makes them, and the site's build.py
    head = re.sub(r"\{\w+\|([^}]*)\}", r"\1", head).replace("`", "").replace("**", "")
    return re.sub(r"[^\w\- ]", "", head.lower()).strip().replace(" ", "-")


def bare(text):  # without the code, which has no links or bold
    return re.sub(r"`[^`\n]*`", "`", re.sub(r"^ *```.*?^ *```", "", text, flags=re.S | re.M))


bad = []
for lang in sorted(p for p in (ROOT / "manual").iterdir() if p.is_dir()):
    pages = {p.name: p.read_text() for p in lang.glob("*.md")}
    heads = {n: {slug(h) for h in re.findall(r"^#+ (.+)$", bare(t), re.M)} for n, t in pages.items()}
    listed = re.findall(r"^- \[[^]]+\]\(([^)]+)\)", pages["contents.md"], re.M)
    for n in sorted(set(pages) - set(listed) - {"contents.md", "index.md"}):
        bad.append(f"{lang.name}/{n}: not in contents.md")
    used = set()
    for name, text in sorted(pages.items()):
        say = lambda what: bad.append(f"{lang.name}/{name}: {what}")
        body = bare(text)
        if len(re.findall(r"^# ", body, re.M)) != 1:
            say("one title with # is needed")
        for shown, to in re.findall(r"(!?)\[[^]]*\]\(([^)\s]+)\)", body):
            page, _, place = to.partition("#")
            if to.startswith("https://"):
                continue
            if shown:
                used.add(to)
                if not (lang / to).is_file():
                    say(f"no picture {to}")
            elif (page or name) not in pages:
                say(f"no page {to}")
            elif place and place not in heads[page or name]:
                say(f"no such heading: {to}")
        for color, _ in re.findall(r"\{(\w+)\|([^}]+)\}", body):
            if color not in COLORS:
                say(f"no color {color}")
        if lang.name == "en":
            screen = re.findall(r"\*\*([^*]+)\*\*", re.sub(r"^> \*\*[^*]+\*\*", "", body, flags=re.M))
            for w in screen + [b for _, b in re.findall(r"\{(\w+)\|([^}]+)\}", body)]:
                if w.strip(" :…") not in plain and w not in begins:
                    say(f"“{w}” isn't on the app's screens")
    for p in sorted((lang / "img").iterdir()):
        if f"img/{p.name}" not in used:
            bad.append(f"{lang.name}/img/{p.name}: on no page")
print("\n".join(bad) or "manual: fine")
sys.exit(bool(bad))
