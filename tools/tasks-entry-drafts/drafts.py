"""Drafts of the Tasks block and the screen behind it (hgm-enuvun), on made-up tasks.
python3 drafts.py writes home.html and screens.html; draft.sh turns them into pictures."""
F = "../../ios/Hegemon/Fonts/"
CSS = """
@font-face{font-family:E;src:url(%sExo2-Regular.ttf);font-weight:400}
@font-face{font-family:E;src:url(%sExo2-Medium.ttf);font-weight:500}
@font-face{font-family:E;src:url(%sExo2-SemiBold.ttf);font-weight:600}
@font-face{font-family:E;src:url(%sExo2-Bold.ttf);font-weight:700}
@font-face{font-family:M;src:url(%sJetBrainsMono-Regular.ttf)}
*{box-sizing:border-box;margin:0}
body{background:#08080a;font-family:E;color:#ECECEE;padding:28px;width:900px}
.grid{display:grid;grid-template-columns:402px 402px;gap:34px 40px}
.cap{font-size:25px;font-weight:600;margin:0 0 3px 6px}.sub{font-size:16.5px;color:#8B8B93;margin:0 0 12px 6px;height:42px;line-height:21px}
.ph{width:402px;background:#161618;border-radius:38px;overflow:hidden;position:relative;border:1px solid #333339}
.bar{display:flex;align-items:center;justify-content:space-between;padding:16px 16px 8px}
.ball{width:42px;height:42px;border-radius:50%%;background:#26262a;border:1px solid #3a3a40;display:grid;place-items:center}
.bar b{font-size:19px;font-weight:600}
.row{display:flex;align-items:center}.sp{flex:1}
.mut{color:#8B8B93}.fnt{color:#5E5E66}.mint{color:#5CF2CF}.pink{color:#FF6BA8}.blue{color:#79B8FF}.vio{color:#9D8CFF}
.card{background:#2C2C31;border-radius:18px;margin:0 16px}
.counts{display:flex}.c{flex:1;text-align:center;padding:7px 4px}
.n{font-size:24.6px;font-weight:600;line-height:29px}.l{font-size:13.6px;color:#8B8B93;white-space:nowrap}
.need{display:flex;align-items:center;gap:10px;padding:7px 16px;font-size:16.8px;white-space:nowrap}
.need i{width:3px;height:18px;border-radius:2px;background:#FF6BA8}
.sec{font-size:15.1px;font-weight:500;margin:20px 16px 10px 20px}
.t{background:#2C2C31;border-radius:18px;margin:0 16px 10px;padding:12px 14px 12px 18px;position:relative;overflow:hidden}
.t:before{content:"";position:absolute;left:0;top:0;bottom:0;width:4px;background:var(--e)}
.t .p{font-size:14.5px;font-weight:600;color:#9D8CFF}.t .h{font-size:17.9px;font-weight:600;line-height:22px;margin-top:3px}
.t .d{font-size:15.7px;line-height:19.5px;margin-top:4px;color:var(--d,#8B8B93)}
.bd{font-size:14px;font-weight:600;padding:3px 9px;border-radius:20px;margin-right:7px}
.m{margin-top:8px;font-size:14.5px;color:#5E5E66}.k{font-family:M;font-size:14px;color:#9D8CFF}
.se{height:44px;border-radius:22px;background:#2C2C31;margin:4px 16px 8px;display:flex;align-items:center;gap:10px;padding:0 14px;font-size:17.9px;color:#6d6d75}
.chip{height:38px;border-radius:19px;background:#2C2C31;padding:0 13px;display:flex;align-items:center;gap:6px;font-size:15.2px;font-weight:500;white-space:nowrap}
.bars{display:flex;align-items:flex-end;gap:5px}.bars i{flex:1;background:#5CF2CF;opacity:.38;border-radius:3px}.bars i:last-child{opacity:1}
.fade{position:absolute;left:0;right:0;bottom:0;height:70px;background:linear-gradient(transparent,#161618)}
.all{font-size:15.1px;font-weight:500;color:#ECECEE}
""" % ((F,) * 5)

def svg(d, s=18, c="#8B8B93", w=2): return f'<svg style="flex:none" width="{s}" height="{s}" viewBox="0 0 24 24" fill="none" stroke="{c}" stroke-width="{w}" stroke-linecap="round" stroke-linejoin="round">{d}</svg>'
def chev(c="#5E5E66", s=14): return svg('<path d="M9 5l7 7-7 7"/>', s, c, 2.8)
MAG = '<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/>'
DAYS = [6, 14, 9, 22, 31, 18, 27, 40, 35, 12, 48, 61, 44, 38]
def bars(h, w="100%", n=14, gap=5):
    d = DAYS[-n:]
    return f'<div class="bars" style="height:{h}px;width:{w};gap:{gap}px">' + "".join(f'<i style="height:{max(3, v / 61 * h):.0f}px"></i>' for v in d) + "</div>"

# --- the block on the main screen
COUNTS = [(1, "Needs you", "pink"), (3, "In progress", "mint"), (7, "Open", "blue"), (38, "Done", "mint")]
def counts(last="Done today", chevs=False):
    return '<div class="counts">' + "".join(f'<div class="c"><div class="n {c}">{n}</div><div class="l">{last if l == "Done" else l}</div></div>' for n, l, c in COUNTS) + "</div>"
NEED = '<div class="need"><i></i>Which logo to put on the site?<span class="sp"></span><span class="fnt" style="font-size:14.5px">bakery</span></div>'
ALL = f'<span class="all row" style="gap:4px">All {chev("#8B8B93")}</span>'

def block_now():
    return f'<div class="card" style="padding-bottom:8px"><div class="mut" style="font-size:15.1px;font-weight:500;padding:12px 16px 0">Tasks today</div>{counts("Done")}{NEED}</div>'
def block1():
    return f'<div class="card" style="padding-bottom:8px"><div class="row" style="padding:12px 14px 3px 16px"><span style="font-size:19px;font-weight:600">Tasks</span><span class="sp"></span>{ALL}</div>{counts()}{NEED}</div>'
def block2():
    tiles = "".join(f'<div style="flex:1;background:#2C2C31;border-radius:15px;padding:9px 0 9px 11px"><div class="row"><span class="n {c}">{n}</span><span class="sp"></span><span style="margin-right:7px;height:14px">{chev(s=12)}</span></div><div class="l" style="font-size:13px">{"Done today" if l == "Done" else l}</div></div>' for n, l, c in COUNTS)
    return f'<div><div class="row" style="padding:2px 18px 9px 20px"><span style="font-size:19px;font-weight:600">Tasks</span><span class="sp"></span>{ALL}</div><div style="display:flex;gap:7px;padding:0 16px">{tiles}</div><div class="card" style="margin-top:7px;padding:4px 0">{NEED}</div></div>'
def block3():
    three = "".join(f'<div class="c"><div class="n {c}">{n}</div><div class="l">{l}</div></div>' for n, l, c in COUNTS[:3])
    return f'''<div class="card" style="padding-bottom:4px"><div class="row" style="padding:12px 14px 3px 16px"><span style="font-size:19px;font-weight:600">Tasks</span><span class="sp"></span>{ALL}</div>
<div class="counts">{three}</div>{NEED}<div style="height:1px;background:#ffffff14;margin:4px 16px 0"></div>
<div class="row" style="padding:10px 14px 9px 16px;gap:8px"><span class="mint" style="font-size:20px;font-weight:600">38</span><span class="mut" style="font-size:15px">done today</span><span class="sp"></span>{bars(24, "120px", 14, 3)}{chev()}</div></div>'''

def ring(p, name, r=17):
    c = 2 * 3.14159 * r
    return f'<div class="c" style="padding:4px 0"><svg width="40" height="40" viewBox="0 0 40 40" style="display:block;margin:0 auto 3px"><circle cx="20" cy="20" r="{r}" fill="none" stroke="#333338" stroke-width="3"/><circle cx="20" cy="20" r="{r}" fill="none" stroke="#5CF2CF" stroke-width="3" stroke-dasharray="{c * p / 100} {c}" transform="rotate(-90 20 20)"/><text x="20" y="24.6" text-anchor="middle" fill="#ECECEE" font-size="13.5" font-weight="600" font-family="E">{p}</text></svg><span class="l">{name}</span></div>'
def chat(name, text, when, line=None, on=False):
    dot = f'<span style="width:8px;height:8px;border-radius:50%;background:{"#5CF2CF" if on else "#5E5E66"};margin:8px 15px 0 18px;flex:none"></span>'
    run = f'<div class="row" style="height:42px;background:#212125;border-radius:13px;border-left:4px solid #5CF2CF;margin-top:10px;padding:0 12px;font-size:16.5px">{line}<span class="sp"></span>{chev()}</div>' if line else ""
    return f'<div style="display:flex;padding:14px 16px 0 0">{dot}<div style="flex:1"><div class="row"><b style="font-size:18.5px;font-weight:600">{name}</b><span class="sp"></span><span class="fnt" style="font-size:15px">{when}</span></div><div class="mut" style="font-size:16px;line-height:20px;margin-top:4px">{text}</div>{run}</div></div>'
def home(block):
    return f'''<div class="ph" style="height:560px"><div style="font-size:32px;font-weight:700;padding:22px 20px 10px">Hegemon</div>
<div class="row mut" style="padding:0 16px 8px 20px;font-size:15px"><span style="width:7px;height:7px;border-radius:50%;background:#4ADE9A;margin-right:7px"></span>MacBook Pro<span class="sp"></span>Session limits</div>
<div class="counts" style="margin:0 16px 10px">{ring(26, "Claude")}{ring(12, "Codex")}{ring(4, "OpenCode")}{ring(28, "Antigravity")}</div>
{block}<div style="height:4px"></div>{chat("bakery", "The menu page is ready, prices are taken from the spreadsheet.", "2m", "Photos for the menu page", True)}{chat("weather", "Added the wind and the rain for three days ahead.", "1h")}<div class="fade"></div></div>'''

# --- the screen
def task(p, h, d, state, e, when, key, dc=None):
    c = {"m": ("#5CF2CF", "#5CF2CF29"), "p": ("#FF6BA8", "#FF6BA829"), "b": ("#79B8FF", "#79B8FF29")}[e]
    return f'<div class="t" style="--e:{c[0]};{"--d:" + dc if dc else ""}"><div class="p">{p}</div><div class="h">{h}</div><div class="d">{d}</div><div class="row m"><span class="bd" style="color:{c[0]};background:{c[1]}">{state}</span>{when}<span class="sp"></span><span class="k">◆ {key}</span></div></div>'
T_NEED = task("bakery", "Logo for the site", "Which logo to put on the site: the round one or the one with the wheat?", "Needs you", "p", "10m", "bak-4kd2", "#FF6BA8")
T_RUN = task("bakery", "Photos for the menu page", "Cropping the photos, 12 of 30", "In progress", "m", "25m", "bak-9xw1")
T_RUN2 = task("weather", "Wind on the map", "Reading the forecast's data", "In progress", "m", "4m", "wth-m3rr")
T_OPEN = task("weather", "Alerts about storms", "A push an hour before a storm", "Open", "b", "1h", "wth-77ab")
T_DONE = task("bakery", "Prices from the spreadsheet", "The prices on the site are taken from the spreadsheet each night.", "Done", "m", "2m", "bak-c0v5")
T_DONE2 = task("weather", "Rain for three days", "The rain is shown for three days ahead.", "Done", "m", "1h", "wth-p2qe")
T_DONE3 = task("bakery", "Opening hours", "The hours are at the top of every page.", "Done", "m", "2h", "bak-n5ya")
def nav(t="Tasks"): return f'<div class="bar"><span class="ball">{svg("<path d=&quot;M15 5l-7 7 7 7&quot;/>".replace("&quot;", chr(34)), 20, "#ECECEE", 2.4)}</span><b>{t}</b><span style="width:42px"></span></div>'
def field(q=None): return f'<div class="se">{svg(MAG, 18, "#8B8B93", 2.4)}' + (f'<span style="color:#ECECEE">{q}<span class="mint">|</span></span>' if q else "Search all tasks") + "</div>"
def sec(t, c): return f'<div class="sec {c}">{t}</div>'
def scr(inner): return f'<div class="ph" style="height:874px">{nav()}{inner}<div class="fade"></div></div>'
def s1():
    ch = f'<div class="card row" style="padding:12px 14px 12px 16px;gap:14px"><div style="flex:none"><div style="font-size:15.5px;font-weight:600">History</div><div class="mut" style="font-size:14px;margin-top:2px">278 in 7 days</div></div>{bars(38)}{chev()}</div>'
    return scr(field() + ch + sec("Needs you · 1", "pink") + T_NEED + sec("In progress · 3", "mint") + T_RUN + T_RUN2 + sec("Open · 7", "blue") + T_OPEN)
def s2():
    chips = "".join(f'<span class="chip" style="{"background:#ffffff29" if i == 3 else ""}"><span class="{c}">{l}</span><span class="mut" style="font-size:14px">{n}</span></span>' for i, (n, l, c) in enumerate(COUNTS))
    ch = f'<div class="card" style="padding:14px 16px 12px"><div class="row" style="align-items:flex-end;margin-bottom:12px"><div><div style="font-size:34px;font-weight:600;line-height:36px">38</div><div class="mut" style="font-size:15px">Today</div></div><span class="sp"></span><div class="mut" style="font-size:14px;text-align:right">278 in 7 days<br>1,204 in all</div></div>{bars(64)}</div>'
    return scr(field() + f'<div style="display:flex;gap:6px;margin:4px 16px 12px 0;font-size:14px;justify-content:flex-end">{chips}</div>' + ch + sec("Today · 38", "mint") + T_DONE + T_DONE2 + T_DONE3)
def s3():
    ch = f'<div class="card" style="padding:12px 14px 12px 16px"><div class="row"><span class="mint" style="font-size:15.5px;font-weight:600">Done today · 38</span><span class="sp"></span><span class="all row" style="gap:4px">History {chev("#8B8B93")}</span></div><div style="height:10px"></div>{bars(40)}</div><div style="height:10px"></div>'
    return scr(field() + sec("Needs you · 1", "pink") + T_NEED + sec("In progress · 3", "mint") + T_RUN + sec("Open · 7", "blue") + T_OPEN + '<div style="height:10px"></div>' + ch + T_DONE)
def s4():
    return scr(field("menu") + sec("In progress · 1", "mint") + T_RUN + sec("Open · 1", "blue") + task("bakery", "The menu in English", "Translate the menu, leave the names of the breads", "Open", "b", "3h", "bak-e8tz") + sec("Done · 14", "mint") + task("bakery", "The menu page", "The page with the menu is on the site, by sections.", "Done", "m", "Dec 23", "bak-2hh9") + task("bakery", "Menu on the phone", "The menu no longer slides off a narrow screen.", "Done", "m", "Dec 21", "bak-u61p"))

def page(name, cells):
    g = "".join(f'<div><div class="cap">{c}</div><div class="sub">{s}</div>{h}</div>' for c, s, h in cells)
    open(name, "w").write(f'<!doctype html><meta charset="utf-8"><style>{CSS}</style><div class="grid">{g}</div>')
page("home.html", [("Сейчас", "Не видно, что это кнопки", home(block_now())),
    ("1. Заголовок-вход", "Нажимаются и «Tasks / All ›», и каждая цифра", home(block1())),
    ("2. Четыре кнопки", "Каждая цифра на своей плитке со стрелкой", home(block2())),
    ("3. С графиком", "Готовые отдельной строкой с графиком", home(block3()))])
page("screens.html", [("1. График под поиском", "Небольшой график ведёт в историю, ниже то, что сейчас", s1()),
    ("2. Разделы вкладками", "Цифра с главного открывает свою вкладку, Done и есть история", s2()),
    ("3. График у готовых", "Сверху только то, что сейчас, график ниже, у «Done today»", s3()),
    ("Поиск, в любом варианте", "По всем задачам: открытым, в работе и готовым", s4())])
