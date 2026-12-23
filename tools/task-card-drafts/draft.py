"""Mockups of the task card and the places it's in (Dec 23). python3 draft.py <out dir>: PNGs by headless Chrome."""
import os, subprocess, sys
here = os.path.dirname(os.path.abspath(__file__)); fonts = os.path.join(here, "../../ios/Hegemon/Fonts")
out = os.path.abspath(sys.argv[1]); os.makedirs(out, exist_ok=True)
CSS = """
@font-face{font-family:E;src:url(FONTS/Exo2-Regular.ttf)}@font-face{font-family:E;font-weight:500;src:url(FONTS/Exo2-Medium.ttf)}
@font-face{font-family:E;font-weight:600;src:url(FONTS/Exo2-SemiBold.ttf)}@font-face{font-family:J;src:url(FONTS/JetBrainsMono-Regular.ttf)}
*{box-sizing:border-box;margin:0}body{width:390px;background:#161618;color:#ECECEE;font:17px/1.35 E;padding:18px 16px 22px}
h1{font:600 24px E;margin-bottom:10px}h2{font:500 15px E;color:#8B8B93;margin:18px 4px 8px}h2.p{color:#FF6BA8}h2:first-child{margin-top:0}
.card{background:#2C2C31;border-radius:18px;padding:12px 14px;margin-bottom:9px;display:flex;gap:12px;align-items:center}
.b{flex:1;min-width:0}.head{display:flex;align-items:center;gap:7px;font:13.5px E;color:#75757E;margin-bottom:4px}
.id{font:13px J;color:#9D8CFF}.pr{color:#ECECEE;font-weight:500}.sp{flex:1}.t{font:600 18px/1.28 E}.d{font:15px/1.35 E;color:#8B8B93;margin-top:3px;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.pink{color:#FF6BA8}.mint{color:#5CF2CF}.g{width:14px;height:14px;flex:none}
.play{width:40px;height:40px;border-radius:50%;background:#5CF2CF22;display:grid;place-items:center;flex:none}
.grip{width:14px;flex:none;display:grid;gap:4px}.grip i{height:1.5px;background:#5E5E66}
.chip{font:13px J;color:#9D8CFF;background:#9D8CFF22;padding:2px 7px;border-radius:7px}.st{font:500 13px E;padding:2px 8px;border-radius:9px}
.rail{position:relative;overflow:hidden;padding-left:19px}.rail:before{content:'';position:absolute;left:0;top:0;bottom:0;width:4px;background:var(--c)}
.txt{font:17.5px/1.45 E;margin:14px 0 6px}.big{font:600 23px/1.25 E;margin-top:8px}.btn{height:48px;border-radius:24px;background:linear-gradient(120deg,#5CF2CF,#9D8CFF);color:#161618;font:600 18px E;display:grid;place-items:center;margin:16px 0}
.edit{background:#2C2C31;border-radius:18px;padding:12px 14px;border:1.5px solid #9D8CFF;margin-top:12px;font:17.5px/1.45 E}
.row{display:flex;gap:10px;align-items:baseline;margin:9px 0;font:16px/1.35 E}.row time{font:13.5px E;color:#75757E;width:42px;flex:none}
.muted{color:#8B8B93}.bubble{background:#2E2E34;border-radius:20px;padding:11px 15px;margin:0 0 16px 50px;font:18px/1.35 E}.say{font:18.5px/1.45 E;margin:0 2px 12px}
hr{border:0;height:1px;background:#ffffff14;margin:26px 0}.bar{display:flex;align-items:center;margin-bottom:14px;color:#8B8B93;font:17px E}
""".replace("FONTS", "file://" + os.path.realpath(fonts))
G = {"new": '<circle cx="7" cy="7" r="5.6" fill="none" stroke="#8B8B93" stroke-width="1.6"/>',
     "run": '<circle cx="7" cy="7" r="5.6" fill="none" stroke="#5CF2CF" stroke-width="1.6"/><path d="M7 3.6a3.4 3.4 0 0 1 0 6.8z" fill="#5CF2CF"/>',
     "need": '<circle cx="7" cy="7" r="6.4" fill="#FF6BA8"/><path d="M7 3.4v4.2M7 9.8v.6" stroke="#161618" stroke-width="1.8" stroke-linecap="round"/>',
     "done": '<circle cx="7" cy="7" r="6.4" fill="#5CF2CF"/><path d="M4 7.2l2.1 2.1L10 5.2" stroke="#161618" stroke-width="1.7" fill="none" stroke-linecap="round" stroke-linejoin="round"/>'}
g = lambda s: f'<svg class=g viewBox="0 0 14 14">{G[s]}</svg>'
PLAY = '<div class=play><svg width=14 height=14><path d="M3 1.5L12.5 7L3 12.5z" fill="#5CF2CF"/></svg></div>'
GRIP = '<div class=grip><i></i><i></i><i></i></div>'
# state, key, project, title, description, time
A = ("need", "hgm-r4wq8n", "meds", "Reminders on the watch", "Should a missed dose repeat after 10 minutes?", "14m")
B = ("run", "hgm-t9kd3v", "hegemon", "Search across all chats", "Building the index, 37 of 55 chats", "6m")
C = ("new", "hgm-j8h825", "hegemon", "Tell Claude the folder has changed", "When a sketch becomes a project, Claude should hear about the new path", "2h")
C2 = ("new", "hgm-8ydv8y", "hegemon", "Show Claude's background tasks", "They need a clearer place, and auto mode has to wait for them", "1h")
D = ("done", "hgm-m2xf7c", "hegemon", "Tasks have a store of their own", "Every task is kept, with an ID and its history", "20:14")
def card(x, project=False, grip=False, play=True):
    s, k, p, t, d, w = x; col = {"need": "pink"}.get(s, "")
    pr = f'<span class=pr>{p}</span>' if project else ""
    return f'<div class=card>{GRIP if grip and s=="new" else ""}<div class=b><div class=head>{g(s)}<span class=id>{k}</span>{pr}<span class=sp></span>{w}</div><div class=t>{t}</div><div class="d {col}">{d}</div></div>{PLAY if play and s=="new" else ""}</div>'
def cardB(x):
    s, k, p, t, d, w = x
    return f'<div class=card>{g(s)}<div class=b><div class=t>{t}</div><div class="d {"pink" if s=="need" else ""}">{d}</div><div class=head style="margin:6px 0 0"><span class=chip>{k}</span>{w}</div></div>{PLAY if s=="new" else ""}</div>'
def cardC(x):
    s, k, p, t, d, w = x; c = {"need": "#FF6BA8", "run": "#5CF2CF", "new": "#5E5E66", "done": "#5CF2CF66"}[s]
    n = {"need": "Needs you", "run": "In progress", "new": "Next", "done": "Done"}[s]
    return f'<div class="card rail" style="--c:{c}"><div class=b><div class=t>{t}</div><div class="d {"pink" if s=="need" else ""}">{d}</div><div class=head style="margin:6px 0 0"><span>{n}</span><span class=sp></span><span class=id>{k}</span></div></div>{PLAY if s=="new" else ""}</div>'
four = (A, B, C, D)
def page(edit):
    text = "When a sketch becomes a project, its folder moves. Claude should get a message with the new path, since the work may depend on it."
    top = f'<div class=bar><span>‹ Tasks</span><span class=sp></span><span>{"<b class=mint>Save</b>" if edit else "•••"}</span></div>'
    head = f'<div class=head>{g("new")}<span class=id>{C[1]}</span><span class=pr>hegemon</span><span class=sp></span>Next · 2h</div><div class=big>{C[3]}</div>'
    if edit: return top + head + f'<div class=edit>{text}<span class=mint>|</span></div>'
    return top + head + f'<div class=txt>{text}</div><div class=btn>▶&nbsp; Start</div><h2>History</h2><div class=row><time>18:21</time><span>You added it</span></div><div class=row><time>18:40</time><span>You changed the text</span></div>'
P = {
 "1-cards": "<h2>A. Header line: state, ID, time</h2>" + "".join(map(card, four)) + "<hr><h2>B. Title first, ID below as a tag</h2>" + "".join(map(cardB, four)) + "<hr><h2>C. Colored edge, state in words</h2>" + "".join(map(cardC, four)),
 "2-lists": "<h1>All projects</h1><h2 class=p>Needs you · 1</h2>" + card(A, True) + "<h2>In progress · 1</h2>" + card(B, True) + "<h2>Next · 1</h2>" + card(C, True) + "<hr><h1>One project's tasks</h1><h2>Next · 2</h2>" + card(C, grip=True) + card(C2, grip=True) + "<h2>Done · 1</h2>" + card(D),
 "3-page": page(False) + "<hr><h2>After a tap on the text</h2>" + page(True),
 "4-chat": '<div class=bubble>And Claude\'s background tasks need a better place. Later, not now.</div><div class=say>Put aside as a task:</div>' + card(C2) + '<div class=say style="margin-top:18px">Going on with the search.</div><hr><h2>The same card later, by itself</h2>' + card(("run",) + C2[1:4] + ("Looking at how they\'re listed now", "2m")) + card(("done",) + C2[1:4] + ("They have a section of their own, and auto mode waits", "21:05")),
}
CH = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
for name, body in P.items():
    f = os.path.join(out, name + ".html"); open(f, "w").write(f"<!doctype html><meta charset=utf-8><style>{CSS}</style>{body}")
    subprocess.run([CH, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=3", "--window-size=500,1700", "--allow-file-access-from-files", "--virtual-time-budget=2000", f"--screenshot={out}/{name}.png", "file://" + f], capture_output=True, timeout=60)
    from PIL import Image, ImageChops
    im = Image.open(f"{out}/{name}.png").convert("RGB").crop((0, 0, 1170, 5100))
    box = ImageChops.difference(im, Image.new("RGB", im.size, (0x16, 0x16, 0x18))).getbbox()
    im.crop((0, 0, 1170, min(box[3] + 54, 5100))).save(f"{out}/{name}.png"); print(name, im.size, box)
