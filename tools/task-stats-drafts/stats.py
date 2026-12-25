"""Drafts of the statistics of tasks (hgm-559yuf), on made-up tasks and numbers: python3 stats.py writes
history.html and stats.html, draft.sh turns them into pictures. The pieces are those of tools/tasks-entry-drafts."""
import os, sys
sys.path.insert(0, os.path.abspath("../tasks-entry-drafts")); sys.dont_write_bytecode = True
here = os.getcwd()
os.chdir(os.environ["SCRATCH"]); import drafts as d; os.chdir(here)  # it writes its own pages as it's read
B, M, V, P = "#79B8FF", "#5CF2CF", "#9D8CFF", "#FF6BA8"
CSS = d.CSS + """
.st{background:#2C2C31;border-radius:18px;margin:0 16px 10px;padding:13px 16px 14px}
.hd{display:flex;align-items:center;font-size:15.8px;font-weight:600;margin-bottom:9px}
.big{font-size:25px;font-weight:600;line-height:29px;white-space:nowrap}.cp{font-size:13.6px;color:#8B8B93;line-height:17px}
.sk{display:flex;gap:2px;height:16px}.sk i{border-radius:3px}
.lg{display:flex;align-items:center;font-size:15px;margin-top:8px}.lg i{width:10px;height:10px;border-radius:3px;margin-right:9px}
.nt{font-size:13.4px;color:#5E5E66;margin-top:10px;line-height:17px}
.rw{display:flex;align-items:center;font-size:15.4px;margin-top:9px}.rw .b{height:8px;border-radius:3px;background:#5CF2CF73}
.seg{display:flex;margin:2px 16px 10px;background:#0f0f11aa;border-radius:18px;padding:3px}.seg b{flex:1;text-align:center;font-weight:500;font-size:15.5px;line-height:32px;border-radius:16px;color:#8B8B93}
.seg b.on{background:#ffffff1f;color:#ECECEE}"""
PARTS = [("In the queue", 62, "13m", B), ("Work", 27, "11m", M), ("Waiting to merge", 4, "1m", V), ("Waiting for you", 7, "9m", P)]
def head(t, right=""): return f'<div class="hd">{t}<span class="sp"></span>{right}</div>'
def num(v, c, s=1): return f'<div style="flex:{s}"><div class="big">{v}</div><div class="cp">{c}</div></div>'
def stack(): return '<div class="sk">' + "".join(f'<i style="width:{p}%;background:{c}"></i>' for _, p, _, c in PARTS) + "</div>"
def legend(): return "".join(f'<div class="lg"><i style="background:{c}"></i>{n}<span class="sp"></span><b style="font-weight:600">{p}%</b></div>' for n, p, m, c in PARTS)
MORE = f'<span class="all row" style="gap:4px;font-size:14.5px">All {d.chev("#8B8B93")}</span>'
def st(x): return f'<div class="st">{x}</div>'
def chart(h=70):
    seg = '<div class="seg" style="margin:0 0 10px">' + "".join(f'<b class="{"on" if i == 0 else ""}">{n}</b>' for i, n in enumerate(["Days", "Weeks", "Months"])) + "</div>"
    return st(seg + f'<div class="row" style="align-items:flex-end;margin-bottom:10px"><div><div style="font-size:36px;font-weight:600;line-height:38px">38</div><div class="mut" style="font-size:15px">Today, December 24</div></div><span class="sp"></span><div class="mut" style="font-size:14px;text-align:right">278 in 7 days<br>1,204 in all</div></div>' + d.bars(h))
def period(): return '<div style="display:flex;gap:8px;margin:2px 0 12px 16px">' + "".join(f'<span class="chip" style="{"background:#ffffff29" if i == 0 else ""}">{n}</span>' for i, n in enumerate(["7 days", "30 days", "All time"])) + "</div>"
field = f'<div class="se">{d.svg(d.MAG, 18, "#8B8B93", 2.4)}Words or hgm-…</div>'
def scr(t, x, h=874): return f'<div class="ph" style="height:{h}px">{d.nav(t)}{x}<div class="fade" style="height:50px"></div></div>'
chips = '<div style="display:flex;gap:8px;margin:0 0 4px 16px">' + "".join(f'<span class="chip" style="{"background:#ffffff29" if i == 0 else ""}"><span class="{"vio" if i else ""}">{n}</span><span class="mut" style="font-size:14px">{c}</span></span>' for i, (n, c) in enumerate([("All", 38), ("bakery", 24), ("weather", 14)])) + "</div>"
day = d.sec("Today · 38", "mint")

four = st(head("Statistics", MORE) + '<div style="display:flex">' + num("11m", "usual work", 1) + num("13m", "in the queue", 1.1) + num("84%", "no questions", 1.1) + num("38h", "of work", .8) + "</div>")
where = st(head("38m from request to done", d.chev("#8B8B93")) + stack() + '<div style="display:flex;margin-top:8px;font-size:13.8px;color:#8B8B93">' + "".join(f'<span style="margin-right:13px;white-space:nowrap"><i style="display:inline-block;width:8px;height:8px;border-radius:2px;background:{c};margin-right:5px"></i>{n} {p}%</span>' for (n, (_, p, _, c)) in zip(["Queue", "Work", "Merge", "You"], PARTS)) + "</div>")

def weeks():
    v = [71, 64, 66, 52, 45, 38]
    return '<div style="display:flex;align-items:flex-end;height:96px;gap:16px;margin-top:14px">' + "".join(f'<div style="flex:1;text-align:center;font-size:13.4px;color:{"#ECECEE" if i == 5 else "#8B8B93"}">{x}m<div style="height:{x * .72:.0f}px;margin:4px auto 0;width:22px;border-radius:4px 4px 0 0;background:#5CF2CF{"" if i == 5 else "73"}"></div></div>' for i, x in enumerate(v)) + '</div><div style="display:flex;gap:16px;margin-top:6px">' + "".join(f'<div class="cp" style="flex:1;text-align:center;white-space:nowrap;margin:0 -8px">{x}</div>' for x in ["17 Nov", "24 Nov", "1 Dec", "8 Dec", "15 Dec", "22 Dec"]) + "</div>"
time_ = st(head("How long a task takes") + '<div style="display:flex">' + num("38m", "request to done") + num("13m", "in the queue") + num("11m", "work") + "</div>" + weeks() + '<div class="nt">Medians: half the tasks take less. Work is mostly 5–18m.</div>')
goes = st(head("Where the time goes") + stack() + legend() + '<div class="nt">Waiting to merge is counted since December 25.</div>')
hours = st(head("Agents at work") + '<div style="display:flex">' + num("38h", "of work") + num("28h", "on the clock") + num("5", "at once at most") + "</div>" + '<div style="height:1px;background:#ffffff14;margin:12px 0 2px"></div>' + "".join(f'<div class="rw">{a}<span class="sp"></span><b style="font-weight:600">{b}</b><span class="mut" style="width:62px;text-align:right">{c}</span></div>' for a, b, c in [("Most done in a day", "61", "Dec 22"), ("Most hours in a day", "21h", "Dec 22"), ("The longest task", "8h 4m", "Dec 23")]))
own = st(head("On their own") + '<div style="display:flex;align-items:center;gap:14px"><div class="big">84%</div><div class="cp" style="font-size:15px">done without a question to you</div></div><div class="sk" style="height:8px;margin:10px 0 2px;background:#ffffff14;border-radius:4px"><i style="width:84%;background:#5CF2CF"></i></div>' + "".join(f'<div class="rw">{a}<span class="sp"></span><b style="font-weight:600">{b}</b></div>' for a, b in [("Asked you", 44), ("Broke off", 3), ("Came back for more", 5)]))
def rows(t, rs, note=""): 
    top = max(r[1] for r in rs)
    return st(head(t, '<span class="cp" style="font-weight:400">done · usual work</span>') + "".join(f'<div class="rw"><span style="width:112px;white-space:nowrap" class="{"vio" if t == "By project" else ""}">{n}</span><span class="b" style="width:{max(4, c / top * 110):.0f}px"></span><span class="sp"></span><b style="font-weight:600">{c}</b><span class="{"mut" if m != "—" else "fnt"}" style="width:48px;text-align:right">{m}</span></div>' for n, c, m in rs) + (f'<div class="nt">{note}</div>' if note else ""))
proj = rows("By project", [("bakery", 171, "13m"), ("weather", 82, "6m"), ("photo-book", 25, "9m")])
models = rows("By model", [("Opus 5.6", 251, "11m"), ("Sonnet 5.6", 19, "7m"), ("GPT-6 Luna", 8, "—")], "No time where fewer than 10 are done. Harder tasks go to stronger models, so this isn't a race.")
h1 = scr("Done tasks", field + chart() + four + chips + day + d.T_DONE + d.T_DONE2)
tabs = '<div class="seg"><b>Tasks</b><b class="on">Statistics</b></div>'
h2 = scr("Done tasks", tabs + period() + time_ + goes + hours)
h3 = scr("Done tasks", field + chart() + where + chips + day + d.T_DONE + d.T_DONE2)
def run(p, h, s, when, key, guess):
    g = f'<div class="d" style="font-size:14.5px">{guess}</div>' if guess else ""
    return f'<div class="t" style="--e:{M}"><div class="p">{p}</div><div class="h">{h}</div><div class="d">{s}</div>{g}<div class="row m"><span class="bd" style="color:{M};background:{M}29">In progress</span>{when}<span class="sp"></span><span class="k">◆ {key}</span></div></div>'
fc = scr("Tasks", d.field() + d.sec("In progress · 2", "mint") + run("bakery", "Photos for the menu page", "Cropping the photos, 12 of 30", "7m · usually 5–20m", "bak-9xw1", "") + run("photo-book", "Covers in two sizes", "Trying the sizes on the page", "4m", "pho-m3rr", "")
    + '<div class="cp" style="margin:6px 24px 0;font-size:15px;line-height:20px">In bakery enough tasks are done to say what is usual there. In photo-book there are too few, so nothing is said.</div>', 520)
def page(name, cells):
    g = "".join(f'<div><div class="cap">{c}</div><div class="sub">{s}</div>{h}</div>' for c, s, h in cells)
    open(name, "w").write(f'<!doctype html><meta charset="utf-8"><style>{CSS}</style><div class="grid">{g}</div>')
page("history.html", [("1. Четыре цифры", "Под графиком, «All ›» открывает всю статистику", h1), ("2. Вкладка", "«Tasks» и «Statistics» сверху, всё сразу внутри", h2),
    ("3. Куда ушло время", "Одна полоса, нажатие открывает всю статистику", h3), ("Прогноз на карточке", "В любом варианте: «usually 5–20m»", fc)])
page("stats.html", [("Вся статистика", "Начало: время и куда оно уходит", scr("Statistics", period() + time_ + goes + hours, 850)), ("Ниже на том же экране", "Самостоятельность, проекты, модели", scr("Statistics", own + proj + models, 850))])
