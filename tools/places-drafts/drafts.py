"""Drafts of connecting folders as projects (hgm-xq3u3c), on made-up folders: draft.sh turns them into pictures."""
F = "../../ios/Hegemon/Fonts/"
CSS = "".join(f"@font-face{{font-family:E;src:url({F}Exo2-{n}.ttf);font-weight:{w}}}" for n, w in (("Regular", 400), ("Medium", 500), ("SemiBold", 600), ("Bold", 700)))
CSS += f"@font-face{{font-family:M;src:url({F}JetBrainsMono-Regular.ttf)}}" + """
*{box-sizing:border-box;margin:0}
body{background:#08080a;font-family:E;color:#ECECEE;padding:28px;width:900px}
.grid{display:grid;grid-template-columns:402px 402px;gap:34px 40px}
.cap{font-size:25px;font-weight:600;margin:0 0 3px 6px}.sub{font-size:16.5px;color:#8B8B93;margin:0 0 12px 6px;height:42px;line-height:21px}
.ph{width:402px;height:750px;background:#161618;border-radius:38px;overflow:hidden;position:relative;border:1px solid #333339}
.row{display:flex;align-items:center}.sp{flex:1}
.mut{color:#8B8B93}.fnt{color:#5E5E66}.mint{color:#5CF2CF}.vio{color:#9D8CFF}
.ball{width:42px;height:42px;border-radius:50%;background:#26262a;border:1px solid #3a3a40;display:grid;place-items:center;flex:none}
.card{background:#212125;border-radius:18px;margin:0 16px;overflow:hidden}
.ln{height:1px;background:#ffffff12;margin-left:54px}
.go{height:54px;border-radius:27px;background:linear-gradient(90deg,#5CF2CF,#9D8CFF);color:#161618;font-weight:600;font-size:18px;display:flex;align-items:center;justify-content:center;gap:9px}
.dull{height:54px;border-radius:27px;background:#2C2C31;font-weight:600;font-size:17.5px;display:flex;align-items:center;justify-content:center;gap:9px}
.bot{position:absolute;left:16px;right:16px;bottom:26px}
.h1{font-size:29px;font-weight:700;line-height:35px}
.nm{font-size:18px;font-weight:600}.p{font-size:14.6px;color:#8B8B93;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tick{width:24px;height:24px;border-radius:7px;flex:none;display:grid;place-items:center;margin:0 15px 0 16px}
.sec{font-size:15.1px;font-weight:500;color:#8B8B93;margin:18px 16px 9px 22px}
.sheet{position:absolute;left:0;right:0;bottom:0;background:#212125;border-radius:28px 28px 0 0;padding:14px 20px 26px;box-shadow:0 0 0 900px #000a}
"""
def svg(d, s=18, c="#8B8B93", w=2, f="none"): return f'<svg style="flex:none" width="{s}" height="{s}" viewBox="0 0 24 24" fill="{f}" stroke="{c}" stroke-width="{w}" stroke-linecap="round" stroke-linejoin="round">{d}</svg>'
chev = svg('<path d="M9 5l7 7-7 7"/>', 14, "#5E5E66", 2.8)
back = svg('<path d="M15 5l-7 7 7 7"/>', 20, "#ECECEE", 2.4)
FOLD = '<path d="M3 7a2 2 0 0 1 2-2h4l2 2.5h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>'
folder = lambda c="#79B8FF", s=24: svg(FOLD, s, c, 1.8)
fplus = lambda c, s=22: svg(FOLD + '<path d="M12 10.5v5M9.500 13h5"/>', s, c, 1.9)
lock = svg('<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>', 16, "#8B8B93", 2)
plus = lambda c="#161618": svg('<path d="M12 5v14M5 12h14"/>', 20, c, 2.8)
mag = svg('<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/>', 22, "#ECECEE", 2.2)
x = svg('<path d="M6 6l12 12M18 6L6 18"/>', 19, "#ECECEE", 2.4)

def tick(on): return f'<span class="tick" style="background:#5CF2CF">{svg("<path d=\'M5 12.500l4.500 4.500L19 7.500\'/>", 17, "#161618", 3.4)}</span>' if on else '<span class="tick" style="border:2px solid #55555d"></span>'
def found(on, name, path, who, last=False):
    return f'<div class="row" style="padding:12px 14px 12px 0">{tick(on)}<div style="min-width:0;flex:1"><div class="nm">{name}</div><div class="p">{path}</div><div class="p fnt">{who}</div></div></div>' + ("" if last else '<div class="ln"></div>')
beacon = '<div style="width:15px;height:15px;border-radius:50%;background:#5CF2CF;box-shadow:0 0 26px 7px #5cf2cf55;margin:46px 0 20px 26px"></div>'
def ph(s): return f'<div class="ph">{s}</div>'
def cell(cap, sub, s): return f'<div><div class="cap">{cap}</div><div class="sub">{sub}</div>{ph(s)}</div>'
def page(name, *cells): open(name + ".html", "w").write(f'<meta charset="utf-8"><style>{CSS}</style><div class="grid">{"".join(cells)}</div>')

def chat(name, text, when, on=False):
    return f'<div style="display:flex;padding:15px 16px 0 0"><span style="width:8px;height:8px;border-radius:50%;background:{"#5CF2CF" if on else "#5E5E66"};margin:8px 15px 0 18px;flex:none"></span><div style="flex:1"><div class="row"><b style="font-size:18.5px;font-weight:600">{name}</b><span class="sp"></span><span class="fnt" style="font-size:15px">{when}</span></div><div class="mut" style="font-size:16px;line-height:20px;margin-top:4px">{text}</div></div></div>'
top = '<div class="row mut" style="padding:0 16px 8px 20px;font-size:15px"><span style="width:7px;height:7px;border-radius:50%;background:#4ADE9A;margin-right:7px"></span>MacBook Air</div>'
title = '<div style="font-size:32px;font-weight:700;padding:44px 20px 6px">Hegemon</div>'

# --- the first launch
f1 = beacon + '<div class="h1" style="padding:0 24px">Над чем вы работаете?</div><div class="mut" style="font-size:16.5px;line-height:21px;padding:8px 24px 18px">Эти папки знают ваши агенты. Отметьте нужные: они станут проектами, а сами останутся на месте.</div>'
f1 += '<div class="card">' + found(1, "flower-shop", "~/work/flower-shop", "Claude, Codex · сегодня") + found(1, "Диплом", "~/Documents/Диплом", "Claude · вчера · macOS спросит разрешение") + found(0, "old-site", "~/sites/old-site", "Codex · в августе", True) + '</div>'
f1 += f'<div class="row" style="padding:17px 24px;gap:12px;font-size:17px;font-weight:500">{fplus("#9D8CFF")}<span class="vio">Другая папка…</span></div>'
f1 += '<div class="bot"><div class="go">Подключить 2 проекта</div><div class="mut" style="text-align:center;font-size:16.5px;font-weight:500;padding-top:15px">Позже</div></div>'
def sug(n, p, last=False): return f'<div class="row" style="padding:12px 14px 12px 18px"><div style="flex:1;min-width:0"><div class="nm">{n}</div><div class="p">{p}</div></div><span style="border-radius:17px;background:#2C2C31;padding:7px 14px;font-size:15px;font-weight:600">Подключить</span></div>' + ("" if last else '<div class="ln" style="margin-left:18px"></div>')
f2 = title + top + '<div class="sec" style="margin-top:14px">Здесь вы уже работали с агентами</div><div class="card">' + sug("flower-shop", "~/work/flower-shop · сегодня") + sug("Диплом", "~/Documents/Диплом · вчера") + sug("old-site", "~/sites/old-site · в августе", True) + '</div>'
f2 += f'<div class="row" style="padding:17px 24px;gap:12px;font-size:17px;font-weight:500">{fplus("#9D8CFF")}<span class="vio">Другая папка…</span></div>'
f2 += f'<div class="bot row" style="justify-content:center"><div class="go" style="padding:0 28px">{plus()}Новый проект</div></div>'
page("first", cell("1. Отдельный шаг", "После агентов. Недавние уже отмечены, хватит одного нажатия", f1), cell("2. Сразу главный экран", "Без шага: найденное предлагается в пустом списке", f2))

# --- the button
lst = title + top + chat("flower-shop", "Корзина теперь переживает перезагрузку страницы.", "4 мин", True) + chat("Диплом", "Готово, четыре графика лежат в figures.", "3 ч")
bar = lambda extra="": f'<div class="bot row" style="justify-content:center;gap:12px"><span class="ball" style="width:54px;height:54px">{mag}</span>{extra}<div class="go" style="padding:0 26px">{plus()}Новый</div></div>'
b1 = f'''<div style="padding:40px 16px 0"><span class="ball">{back}</span></div><div style="padding:120px 24px 0">
<div style="width:12px;height:12px;border-radius:50%;background:#5CF2CF;box-shadow:0 0 22px 6px #5cf2cf55;margin:0 0 16px 4px"></div><div style="font-size:33px;font-weight:700">Новый проект</div>
<div class="mut" style="font-size:17.5px;line-height:22px;padding:10px 0 24px">Что-то сделать, исследовать или попробовать. Получит свою папку с именем по первому сообщению, потом его можно поменять.</div>
<div class="row"><div class="dull" style="padding:0 22px;height:50px">{fplus("#9D8CFF")}Подключить готовую папку</div></div></div>
<div class="bot" style="height:96px;border-radius:26px;background:#212125;border:1px solid #333339;padding:15px 18px;font-size:17.5px;color:#6d6d75">Сообщение</div>'''
b2 = lst + bar(f'<span class="ball" style="width:54px;height:54px">{fplus("#ECECEE", 25)}</span>')
def item(ic, a, b): return f'<div class="row" style="padding:14px 2px;gap:16px"><span class="ball" style="background:#2C2C31;border:0;width:46px;height:46px">{ic}</span><div><div class="nm">{a}</div><div class="p">{b}</div></div></div>'
b3 = lst + '<div class="sheet"><div style="width:38px;height:5px;border-radius:3px;background:#55555d;margin:0 auto 12px"></div>' + item(plus("#5CF2CF"), "Новый проект", "Папка появится сама") + item(fplus("#9D8CFF", 24), "Подключить папку", "Проект, который уже есть на компьютере") + '</div>'
page("button", cell("1. На экране нового проекта", "«Новый» работает как сейчас, а папка предлагается под подсказкой", b1), cell("2. Кнопка рядом с «Новый»", "На виду, но занимает место всегда, хотя нужна редко", b2), cell("3. «Новый» спрашивает", "Понятно, но каждому новому проекту на нажатие больше", b3))

# --- the folders
def fr(name, note="", c="#79B8FF", right=None, last=False):
    n = f'<div class="p">{note}</div>' if note else ""
    return f'<div class="row" style="padding:{"10px" if note else "14px"} 16px {"10px" if note else "14px"} 16px;gap:14px">{folder(c)}<div style="flex:1;min-width:0"><div style="font-size:17.5px;font-weight:500">{name}</div>{n}</div>{right or chev}</div>' + ("" if last else '<div class="ln"></div>')
def head(b, t, path): return f'<div class="row" style="padding:40px 16px 12px;gap:12px"><span class="ball">{b}</span><div><b style="font-size:19px;font-weight:600">{t}</b><div class="p" style="margin:0">{path}</div></div></div>'
g1 = head(x, "Подключить папку", "MacBook Air") + '<div class="sec" style="margin-top:6px">Здесь вы уже работали с агентами</div><div class="card">' + fr("old-site", "~/sites/old-site · Codex", "#9D8CFF", last=True) + '</div><div class="sec">Папки на компьютере</div><div class="card">' + fr("Desktop", "", right=lock) + fr("Dev", "все папки в ней уже в списке") + fr("Documents", "", right=lock) + fr("sites") + fr("work", last=True) + '</div>'
g2 = head(back, "work", "~/work") + '<div class="card" style="margin-top:8px">' + fr("api", "git") + fr("flower-shop", "уже в списке", "#5E5E66") + fr("mobile", "git") + fr("Макеты", last=True) + '</div><div class="bot"><div class="go">Подключить «work»</div><div class="mut" style="text-align:center;font-size:15px;line-height:19px;padding-top:12px">Нужна папка внутри? Откройте её</div></div>'
g3 = g1 + f'<div class="sheet"><div style="width:38px;height:5px;border-radius:3px;background:#55555d;margin:0 auto 20px"></div><div style="font-size:22px;font-weight:700">Подойдите к компьютеру</div><div class="mut" style="font-size:16.5px;line-height:22px;padding:9px 0 20px">Папку Documents охраняет macOS. Она спросит на экране компьютера, пустить ли туда hegemon. Пока там не нажмут «Разрешить», папка не откроется.</div><div class="go">Открыть Documents</div><div class="mut" style="text-align:center;font-size:16.5px;font-weight:500;padding-top:15px">Отмена</div></div>'
g4 = lst + '<div class="sheet"><div style="width:38px;height:5px;border-radius:3px;background:#55555d;margin:0 auto 20px"></div><div style="font-size:22px;font-weight:700">Убрать «api» из Hegemon?</div><div class="mut" style="font-size:16.5px;line-height:22px;padding:9px 0 20px">Папка ~/work/api останется на месте со всем, что в ней есть. Из приложения уйдут чат и задачи проекта.</div><div class="dull" style="color:#FF6B6B">Убрать из списка</div><div class="mut" style="text-align:center;font-size:16.5px;font-weight:500;padding-top:15px">Отмена</div></div>'
page("folders", cell("Начало", "Сверху то, что нашлось само; замок у папок, которые охраняет macOS", g1), cell("Внутри папки", "Нажатие открывает папку, кнопка внизу подключает открытую", g2), cell("Папка с замком", "Без этого нажатия Hegemon туда не заходит", g3), cell("Убрать проект", "У проектов из рабочей папки остаётся «В Корзину», как сейчас", g4))
