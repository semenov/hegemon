"""Mockups of a task's page with its commits and its session (Dec 23). python3 draft.py <out dir>: PNGs by headless Chrome."""
import os, subprocess, sys
from PIL import Image
here = os.path.dirname(os.path.abspath(__file__)); fonts = os.path.realpath(os.path.join(here, "../../ios/Hegemon/Fonts"))
out = os.path.abspath(sys.argv[1]); os.makedirs(out, exist_ok=True)
CSS = """
@font-face{font-family:E;src:url(F/Exo2-Regular.ttf)}@font-face{font-family:E;font-weight:500;src:url(F/Exo2-Medium.ttf)}
@font-face{font-family:E;font-weight:600;src:url(F/Exo2-SemiBold.ttf)}@font-face{font-family:J;src:url(F/JetBrainsMono-Regular.ttf)}
*{box-sizing:border-box;margin:0}body{background:#0F0F11;color:#ECECEE;font:17px/1.4 E;padding:20px;display:flex;gap:28px;width:max-content;align-items:flex-start}
.col{width:390px}.cap{font:600 19px E;margin:0 4px 12px;color:#9D8CFF}
.ph{background:#212125;border-radius:34px;padding:20px 22px 16px;height:880px;display:flex;flex-direction:column;overflow:hidden}.ph.chat{background:#161618;padding:20px 16px 16px}
.bar{display:flex;align-items:center;margin-bottom:20px;font:17px E;color:#5CF2CF}.sp{flex:1}.dots{color:#ECECEE;letter-spacing:1px}
.head{display:flex;gap:13px;margin-bottom:18px}.head i{width:4px;border-radius:2px;background:var(--c);flex:none}.big{font:600 23px/1.25 E}
.meta{display:flex;font:14px E;color:#8B8B93;margin-top:7px}.id{font:12.5px J;color:#5E5E66}.f{color:#75757E}
p{margin-bottom:18px}h2{font:500 15px E;color:#8B8B93;margin:2px 0 9px}h2 span{color:#75757E;font-weight:400}
.row{display:flex;gap:10px;align-items:baseline;margin-bottom:9px;font:16px/1.35 E}.row time{font:13.5px E;color:#75757E;width:42px;flex:none}.row code{font:12.5px J;color:#75757E;width:62px;flex:none}
.sec{margin-bottom:20px}.mint{color:#5CF2CF}.pink{color:#FF6BA8}.mut{color:#8B8B93}
.link{display:flex;align-items:center;border-top:1px solid #ffffff14;border-bottom:1px solid #ffffff14;padding:13px 0;margin-bottom:20px;font:16.5px E}.link .f{font-size:14px;margin-right:9px}
.box{margin-top:auto;background:#2C2C31;border-radius:24px;padding:13px 17px;color:#75757E;font:17px E}
.bub{background:#2E2E34;border-radius:20px;padding:11px 15px;margin:0 0 16px 44px}.tool{background:#212125;border-radius:14px;padding:9px 13px;font:14.5px E;color:#8B8B93;margin-bottom:9px}
.ttl{flex:1;text-align:center;color:#ECECEE;min-width:0;font:600 16px/1.2 E}.ttl div{font:13px E;color:#75757E}.foot{font:13px E;color:#75757E;margin:2px 0 18px}
.div{display:flex;align-items:center;gap:10px;font:13.5px E;color:#75757E;margin:2px 0 16px}.div:before,.div:after{content:'';flex:1;height:1px;background:#ffffff14}
""".replace("url(F/", "url(file://" + fonts + "/")
def row(t, s, c=""): return f'<div class=row><time>{t}</time><span class="{c}">{s}</span></div>'
def com(h, s): return f'<div class=row><code>{h}</code><span>{s}</span></div>'
def bar(right=""): return f'<div class=bar><span>‹ Tasks</span><span class=sp></span>{right}<span class=dots>•••</span></div>'
def head(c, t, st, k): return f'<div class=head style="--c:{c}"><i></i><div style="flex:1"><div class=big>{t}</div><div class=meta><span>{st}</span><span class=sp></span><span class=id>{k}</span></div></div></div>'
def link(s): return f'<div class=link><span>Session</span><span class=sp></span><span class=f>{s}</span><span class=f style="margin:0">›</span></div>'
def ph(cap, body, chat=False): return f'<div class=col><div class=cap>{cap}</div><div class="ph {"chat" if chat else ""}">{body}</div></div>'
done = head("#5CF2CF66", "Search across all chats", 'Done · 20:14', "hgm-t9kd3v") + '<p>Search looks through every chat, archived ones too. Check it on a long word from an old chat.</p>'
C = [("a41f09c", "Search: an index of all chats"), ("7be2d10", "Search: results open at the message")]
H = [("19:40", "You added it", "mut"), ("19:52", "Claude started", "mut"), ("20:01", "The index is built, 55 chats", "")]
A = bar() + done + '<div class=sec><h2>Commits</h2>' + "".join(com(*c) for c in C) + '</div>' + link("22 min") + '<h2>History</h2>' + "".join(row(*h) for h in H) + row("20:14", "Done", "mint") + '<div class=box>Something to add</div>'
B = bar('<span style="margin-right:20px">Session</span>') + done + '<h2>History</h2>' + "".join(row(*h) for h in H) + row("20:06", f'{C[0][1]} <span class=id>{C[0][0]}</span>') + row("20:12", f'{C[1][1]} <span class=id>{C[1][0]}</span>') + row("20:14", "Done", "mint") + '<div class=box>Something to add</div>'
N = bar() + head("#FF6BA8", "Reminders on the watch", '<span class=pink>Needs you</span> · 14m', "hgm-r4wq8n") + '<p>The reminder itself works. Should a missed dose repeat after 10 minutes?</p>' \
  + '<div class=sec><h2>Commits <span>· app</span></h2>' + com("c09d3e1", "Watch: reminders arrive") + '<h2 style="margin-top:14px">Commits <span>· server</span></h2>' + com("51b7aa4", "Send reminders to the watch too") \
  + '<h2 style="margin-top:14px">Unfinished <span>· app, branch hgm-r4wq8n</span></h2>' + com("e8820fd", "Repeat a missed dose, no timing yet") + '</div>' + link("31 min") + '<h2>History</h2>' + row("18:20", "You added it", "mut") + row("18:31", "Claude started", "mut") + '<div class=box>Your answer</div>'
S = '<div class=bar><span>‹</span><div class=ttl>Search across all chats<div>Session · hgm-t9kd3v</div></div><span class=dots>•••</span></div>' \
  + '<div class=bub>Search across all chats, not only the names in the list.</div><p>I\'ll look at how the chats are stored first.</p><div class=tool>Read chat.go, 4 more steps</div><div class=tool>Edited search.go</div><p>Search looks through every chat, archived ones too.</p><div class=foot>20:14 · 22 min</div>' \
  + '<div class=div>Taken up again, 21:30</div><div class=bub>And in the names of files, too</div><p>File names are in the index now.</p><div class=foot>21:37 · 7 min</div><div class=box>Write in this session</div>'
CH = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
for name, body in {"1-page": ph("A. Sections", A) + ph("B. All in the history", B), "2-more": ph("Blocked, two repositories (as A)", N) + ph("The session, opened", S, True)}.items():
    f = os.path.join(out, name + ".html"); open(f, "w").write(f"<!doctype html><meta charset=utf-8><style>{CSS}</style>{body}")
    subprocess.run([CH, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=2", "--window-size=850,960", "--allow-file-access-from-files", "--virtual-time-budget=2000", f"--screenshot={out}/{name}.png", "file://" + f], capture_output=True, timeout=60)
    print(name, Image.open(f"{out}/{name}.png").size)
