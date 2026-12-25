"""Drafts of the app for somebody with one project and an agent or two (hgm-v8b3wf), on made-up data. Writes start.html, home.html,
limits.html; draft.sh turns them into pictures. The look comes from ../tasks-entry-drafts/drafts.py."""
import re, pathlib
src = (pathlib.Path(__file__).parent / "../tasks-entry-drafts/drafts.py").read_text()
exec(src[:src.index("# --- the screen")] + src[src.index("def page("):src.index('page("home.html"')])  # its styles and pieces, without writing its pages

PLUS = '<path d="M12 5v14M5 12h14"/>'; GEAR = '<circle cx="12" cy="12" r="3.2"/><path d="M12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2.1 2.1M16.3 16.3l2.1 2.1M18.4 5.6l-2.1 2.1M7.7 16.3l-2.1 2.1"/>'
MIC = '<rect x="9" y="3.5" width="6" height="11" rx="3" fill="#161618"/><path d="M6 11.5a6 6 0 0012 0M12 17.5V21"/>'
BULB = svg('<path d="M9 18h6M10 21h4M8.5 15a6 6 0 117 0"/>', 15, "#9D8CFF", 2)
AUR = "background:linear-gradient(100deg,#5CF2CF,#9D8CFF)"
SHOP = "Added both as tasks. The first one is under way: the basket will be kept in the browser."

def head(title="Hegemon"): return f'<div class="row" style="padding:14px 16px 0"><span class="sp"></span><span class="ball">{svg(GEAR, 21, "#8B8B93", 1.8)}</span></div><div style="font-size:32px;font-weight:700;padding:2px 20px 8px">{title}</div>'
def mac(right="Session limits"): return f'<div class="row mut" style="padding:0 16px 8px 20px;font-size:15px"><span style="width:7px;height:7px;border-radius:50%;background:#4ADE9A;margin-right:7px"></span>MacBook Air<span class="sp"></span>{right}</div>'
def wide(*agents):
    r = "".join(f'<div class="row" style="flex:1;gap:11px"><span style="width:42px">{re.search("<svg.*?</svg>", ring(p, n))[0]}</span><div><div style="font-size:16.5px;font-weight:500">{n}</div><div class="mut" style="font-size:14px">resets at {t}</div></div></div>' for p, n, t in agents)
    return f'<div style="display:flex;gap:12px;padding:2px 16px 12px 20px">{r}</div>'
CL = (38, "Claude", "11:05")
def tasks(need=0, run=1, new=2, done=2):
    three = "".join(f'<div class="c"><div class="n {c if n else "fnt"}">{n}</div><div class="l">{l}</div></div>' for n, l, c in ((need, "Needs you", "pink"), (run, "In progress", "mint"), (new, "Open", "blue")))
    d = "".join(f'<i style="height:{h}px"></i>' for h in (3, 3, 3, 3, 3, 3, 8, 3, 14, 20, 3, 11, 24, 9))
    return f'<div class="card" style="padding-bottom:4px"><div class="row" style="padding:12px 14px 3px 16px"><span style="font-size:19px;font-weight:600">Tasks</span><span class="sp"></span>{ALL}</div><div class="counts">{three}</div><div style="height:1px;background:#ffffff14;margin:4px 16px 0"></div><div class="row" style="padding:10px 14px 9px 16px;gap:8px"><span class="mint" style="font-size:20px;font-weight:600">{done}</span><span class="mut" style="font-size:15px">done today</span><span class="sp"></span><div class="bars" style="height:24px;width:120px;gap:3px">{d}</div>{chev()}</div></div>'
PLAN = chat(f'Planning {BULB}', "Talk over a new idea or a project: is it worth doing, and how", "")
FLOWER = chat("flower-shop", SHOP, "4m", "The basket survives a reload", True)
THESIS = chat("thesis", "Done, the four charts are in figures.", "3h")
def bottom(search=True, new="New"):
    s = f'<span style="width:58px;height:58px;border-radius:50%;background:#212125;border:1px solid #3a3a40;display:grid;place-items:center">{svg(MAG, 22, "#ECECEE", 2.4)}</span>' if search else ""
    return f'<div class="fade" style="height:110px"></div><div style="position:absolute;bottom:26px;left:0;right:0;display:flex;justify-content:center;gap:13px">{s}<span class="row" style="{AUR};height:58px;border-radius:29px;padding:0 24px;color:#161618;font-size:19px;font-weight:600;gap:8px">{svg(PLUS, 20, "#161618", 2.6)}{new}</span></div>'
def field2(words="Message", chip=True):
    c = f'<div class="row" style="justify-content:flex-end;padding:0 16px 9px"><span class="chip" style="background:#212125;border:1px solid #3a3a40">{svg("<path d=%sM10 7h10M10 17h10M4 7l1.5 1.5L8 6M4 17l1.5 1.5L8 16%s/>" % (chr(34), chr(34)), 17, "#5CF2CF", 2)} 3 tasks</span></div>' if chip else ""
    return f'<div style="position:absolute;bottom:22px;left:0;right:0">{c}<div class="row" style="margin:0 12px;height:54px;border-radius:27px;background:#212125;border:1px solid #3a3a40;padding:0 6px;gap:12px"><span class="ball" style="border:0;background:#2C2C31">{svg(PLUS, 20, "#8B8B93", 2.4)}</span><span class="fnt" style="font-size:18px">{words}</span><span class="sp"></span><span class="ball" style="border:0;{AUR}">{svg(MIC, 23, "#161618", 2)}</span></div></div>'
def scr(inner, h=790): return f'<div class="ph" style="height:{h}px">{inner}</div>'

def home_now(): return scr(head() + mac() + wide(CL) + tasks() + PLAN + FLOWER + bottom())
def talk():
    b = lambda t: f'<div style="background:#2E2E34;border-radius:20px;padding:12px 16px;margin:10px 16px 0 78px;font-size:18px;line-height:24px">{t}</div>'
    p = lambda t: f'<div style="padding:18px 16px 0;font-size:18px;line-height:26px">{t}</div>'
    r = re.search("<svg.*?</svg>", ring(38, ""))[0]
    top = f'<div class="bar"><span class="ball">{svg("<path d=%sM15 5l-7 7 7 7%s/>" % (chr(34), chr(34)), 20, "#ECECEE", 2.4)}</span><div style="text-align:center;background:#212125;border:1px solid #333339;border-radius:24px;padding:4px 16px"><div style="font-size:17px;font-weight:600">flower-shop</div><div class="mut" style="font-size:12.5px">Claude · <span style="color:#C9B8FF">Opus 5.6</span> · <span class="mint">48k</span></div></div><span style="width:42px">{r}</span></div>'
    return scr(top + '<div style="height:80px"></div>' + b("Keep the basket after a reload, and send the buyer a letter after an order") + p(SHOP + " Once the buyer signs in, it moves to the server.") + b("And a price filter in the catalogue") + p("Added it too, it goes third.") + field2())
def project_home():
    last = f'<div class="card" style="padding:14px 16px;margin-bottom:12px"><div class="row"><span style="font-size:19px;font-weight:600">Chat</span><span class="sp"></span><span class="fnt" style="font-size:15px;margin-right:8px">4m</span>{chev()}</div><div class="mut" style="font-size:16px;line-height:21px;margin-top:5px">{SHOP}</div></div>'
    run = f'<div class="row" style="height:46px;background:#212125;border-radius:13px;border-left:4px solid #5CF2CF;margin:12px 16px 0;padding:0 12px;font-size:16.5px">The basket survives a reload<span class="sp"></span>{chev()}</div>'
    return scr(head("flower-shop") + mac() + wide(CL) + last + tasks() + run + field2("Message flower-shop", False))
def home_first(): return scr(head() + mac() + wide(CL) + FLOWER + '<div style="height:20px"></div>' + tasks() + bottom(False, "New project"))
def home_same_order(): return scr(head() + mac() + wide(CL) + tasks() + FLOWER + bottom(False, "New project"))
def home_two(): return scr(head() + mac() + wide(CL) + tasks(new=3) + PLAN + FLOWER + THESIS + bottom())

def top(l): return scr(head() + l + tasks() + FLOWER + '<div class="fade"></div>', 520)
def meters():
    m = lambda n, p, t: f'<div style="flex:1"><div class="row" style="font-size:15px"><span>{n}</span><span class="sp"></span><b style="font-weight:600">{p}%</b></div><div style="height:6px;border-radius:3px;background:#333338;margin:7px 0 6px"><div style="height:6px;border-radius:3px;width:{p}%;background:#5CF2CF"></div></div><div class="mut" style="font-size:13.5px">{t}</div></div>'
    return mac("Claude") + f'<div style="display:flex;gap:22px;padding:2px 18px 14px 20px">{m("5 hours", 38, "resets at 11:05")}{m("Week", 21, "resets on Mon")}</div>'
SMALL = f'<span class="row" style="gap:8px">Claude <span style="width:26px;height:26px;display:grid">{re.search("<svg.*?</svg>", ring(38, ""))[0].replace("width=%s40%s height=%s40%s" % ((chr(34),) * 4), "width=%s26%s height=%s26%s" % ((chr(34),) * 4))}</span></span>'

page("start.html", [("Сейчас", "Список из одной строки, до чата ещё одно нажатие", home_now()),
    ("1. Сразу чат", "Приложение открывается в чате проекта, «назад» ведёт на главный", talk()),
    ("2. Проект вместо главного", "Имя проекта, чат, задачи и поле ввода на одном экране", project_home()),
    ("Когда появится второй проект", "В обоих вариантах приложение снова открывается списком", home_two())])
page("home.html", [("Сейчас", "Planning и поиск есть, хотя проект один", home_now()),
    ("1. Проект первым", "Planning и поиск появятся со вторым проектом, задачи ниже", home_first()),
    ("2. Порядок как у вас", "Тоже без Planning и поиска, но блок задач остаётся сверху", home_same_order()),
    ("Когда появится второй проект", "Всё на привычных местах, как у вас сейчас", home_two())])
page("limits.html", [("Сейчас: один агент", "Уже не четыре кольца: одно, и когда обновится", top(mac() + wide(CL))),
    ("Сейчас: два агента", "Два кольца в ряд", top(mac() + wide(CL, (12, "Codex", "13:40")))),
    ("1. В строке с компьютером", "Своей строки не занимает, но не видно, когда обновится", top(mac(SMALL) + '<div style="height:6px"></div>')),
    ("2. Две полоски", "Место есть, поэтому видна и неделя", top(meters()))])
