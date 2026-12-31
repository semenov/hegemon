#!/usr/bin/env python3
"""The notes, a second: CLAUDE.md within 12 KB, every docs/....md that the project names is there, each note has its line in CLAUDE.md and in
docs/contents.md. Part of tools/test.sh. A note that grows over 30 KB is only told of: split it by topic."""
import pathlib, re, subprocess, sys

root = pathlib.Path(__file__).resolve().parent.parent
notes = {p.name for p in (root / "docs").glob("*.md")} | {"mine.md", "install.md"}  # not in git; steno's own
bad = []
size = (root / "CLAUDE.md").stat().st_size
if size > 12 * 1024:
    bad.append(f"CLAUDE.md is {size} bytes, 12 KB at most: it's read with every request. What not every session needs goes to docs/.")
for line in subprocess.run(["git", "grep", "-noIE", r"docs/[a-z0-9-]+\.md"], cwd=root, capture_output=True, text=True).stdout.splitlines():
    f, n, name = line.split(":", 2)
    if pathlib.Path(name).name not in notes and not re.search(r"_test\.go$|Tests/|^tools/notes-check|-check\.py$", f):
        bad.append(f"{f}:{n}: {name} isn't there")
for where, form in (("CLAUDE.md", "`{}`"), ("docs/contents.md", "`docs/{}`")):
    text = (root / where).read_text()
    bad += [f"{where} has no line for docs/{n}" for n in sorted(notes - {"contents.md", "install.md"}) if form.format(n) not in text and f"`docs/{n}`" not in text]
for p in sorted((root / "docs").glob("*.md")):
    if p.stat().st_size > 30 * 1024 and "-v" in sys.argv:
        print(f"{p.relative_to(root)}: {p.stat().st_size // 1024} KB")
print("\n".join(bad))
sys.exit(1 if bad else 0)
