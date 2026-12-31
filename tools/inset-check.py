#!/usr/bin/env python3
"""What stands under a chat (its box, the buttons over it, a question's card) may not ask SwiftUI for its own layout: with such a view there every
change in the chat, each second of a counter too, goes through the layout of all its rows, 0.75 s a frame. It has come three times:
hgm-cwsswm, hgm-gc4zcs (ViewThatFits), hgm-sewyq8 (anchors and a GeometryReader). docs/chat-ui.md, "The box under the chat".
tools/test-app.sh runs it. How it is on the screen: tools/scroll-check.py."""
import pathlib, re, sys
views = pathlib.Path(__file__).resolve().parent.parent / "ios/Hegemon/Views"
bad = re.compile(r"\b(ViewThatFits|GeometryReader|anchorPreference|transformAnchorPreference|(?:overlay|background)PreferenceValue)\b")
files = {f: None for f in sorted(views.glob("Composer*.swift"))}
files |= {views / "QuestionCard.swift": None, views / "AgentSetup.swift": None, views / "TaskList.swift": "struct TasksLine"}
found = 0
for f, only in files.items():
    inside = only is None
    for n, line in enumerate(f.read_text().split("\n"), 1):
        if only and not inside: inside = line.startswith(only)
        elif only and line == "}": break
        m = inside and bad.search(line.split("//")[0])
        if m:
            print(f"{f.relative_to(views.parent.parent.parent)}:{n}: {m[1]} under the chat makes its scroll lag (docs/chat-ui.md, The box under the chat)")
            found = 1
    if not inside: sys.exit(f"{f.name}: no {only}; tools/inset-check.py has to look elsewhere")
sys.exit(found)
