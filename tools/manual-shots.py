#!/usr/bin/env python3
"""Shoots the pictures of the docs for people, manual/<language>/img/*.webp (docs/manual.md, New pictures), some two minutes a language:
  tools/manual-shots.py <folder> <language>…    <folder>: where `tools/drive.sh start <folder> …` listens
From the app's example, so no server is needed; the app in that simulator is tied to nothing."""
import subprocess, sys
from pathlib import Path
from PIL import Image  # python3 -m pip install pillow; cwebp comes with Homebrew's webp

ROOT = Path(__file__).resolve().parent.parent
WALK = """launch -startAtList|YES|-AppleLanguages|({lang})
sleep 2
shot first
to pair.example
tap pair.example
sleep 3
shot home
tap list.settings
sleep 1
shot settings
close
sleep 1
tap git push origin main
sleep 1
shot permission
back
tap list.agents
sleep 1
shot usage
back
tap list.inbox
sleep 1
shot inbox
back
tap today.all
sleep 1
tap schedules.open
sleep 1
shot schedules
tap schedules.close
sleep 1
back
sleep 1
tap home.topics
sleep 1
shot topics
tap home.projects
to row.bakery
tap row.bakery
sleep 2
shot chat
tap composer.model
sleep 1
shot models
tap model.done
sleep 1
at 41 750
sleep 1
shot files
back
sleep 1
at 320 750
sleep 1
shot tasks
tap hgm-n3wslt
sleep 1
shot question
back
to hgm-f0rmfx
tap hgm-f0rmfx
sleep 1
shot task-page
tap task.changes
sleep 1
shot changes"""
# Where each begins, below the bar "Example", and how high it is, in points of a screen 402 wide; 0: to the end of the screen
BAR, SHEET = 98, 66
CUT = {"first": (14, 0), "home": (BAR, 0), "settings": (SHEET, 0), "permission": (BAR, 600), "usage": (BAR, 0), "inbox": (BAR, 0), "schedules": (SHEET, 366),
       "topics": (BAR, 270), "chat": (BAR, 0), "models": (314, 0), "files": (BAR, 410), "tasks": (BAR, 0), "question": (BAR, 590), "task-page": (BAR, 0), "changes": (BAR, 220)}


def quiet(im, y):
    """The nearest place to y where nothing is written, so that no line is cut in two."""
    def blank(at):
        rows = im.crop((40, at - 8, im.width - 40, at + 8)).convert("L")
        low, high = rows.getextrema()
        return high - low < 14
    return next((at for d in range(0, 130, 3) for at in (y + d, y - d) if at + 8 < im.height and blank(at)), y)


def main():
    folder, langs = Path(sys.argv[1]), sys.argv[2:]
    for k, lang in enumerate(langs, 1):
        said = subprocess.run([ROOT / "tools/drive.sh", folder], input=WALK.format(lang=lang), text=True, capture_output=True).stdout.strip()
        if said != "ok":
            sys.exit(f"{lang}: {said}")
        out = ROOT / "manual" / lang / "img"
        out.mkdir(parents=True, exist_ok=True)
        for name, (top, high) in CUT.items():
            im = Image.open(folder / f"{name}.png").convert("RGB")
            points = im.width / 402
            top = round(top * points)
            end = quiet(im, top + round(high * points)) if high else im.height
            im = im.crop((0, top, im.width, end))
            im.resize((780, round(im.height * 780 / im.width)), Image.LANCZOS).save(folder / "cut.png")
            subprocess.run(["cwebp", "-quiet", "-q", "86", folder / "cut.png", "-o", out / f"{name}.webp"], check=True)
        print(f"{k}/{len(langs)} {lang}", flush=True)


if __name__ == "__main__":
    main()
