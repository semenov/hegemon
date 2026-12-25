"""Drafts of installing an agent and signing in from the app (hgm-65uzfd): draft.sh turns them into pictures."""
F = "../../ios/Hegemon/Fonts/"
CSS = "".join(f"@font-face{{font-family:E;src:url({F}Exo2-{n}.ttf);font-weight:{w}}}" for n, w in (("Regular", 400), ("Medium", 500), ("SemiBold", 600), ("Bold", 700)))
CSS += f"@font-face{{font-family:M;src:url({F}JetBrainsMono-Regular.ttf)}}" + """
*{box-sizing:border-box;margin:0}
body{background:#08080a;font-family:E;color:#ECECEE;padding:28px;width:900px}
.grid{display:grid;grid-template-columns:402px 402px;gap:34px 40px}
.cap{font-size:25px;font-weight:600;margin:0 0 3px 6px}.sub{font-size:16.5px;color:#8B8B93;margin:0 0 12px 6px;height:42px;line-height:21px}
.ph{width:402px;height:750px;background:#161618;border-radius:38px;overflow:hidden;position:relative;border:1px solid #333339}
.row{display:flex;align-items:center}.sp{flex:1}
.mut{color:#8B8B93}.fnt{color:#5E5E66}.mint{color:#5CF2CF}
.ball{width:42px;height:42px;border-radius:50%;background:#26262a;border:1px solid #3a3a40;display:grid;place-items:center;flex:none}
.card{background:#212125;border-radius:18px;margin:0 16px 12px;padding:15px 16px}
.go{height:54px;border-radius:27px;background:linear-gradient(90deg,#5CF2CF,#9D8CFF);color:#161618;font-weight:600;font-size:18px;display:flex;align-items:center;justify-content:center;gap:9px}
.dull{height:54px;border-radius:27px;background:#2C2C31;font-weight:600;font-size:17.5px;display:flex;align-items:center;justify-content:center;gap:9px}
.pill{border-radius:17px;background:#2C2C31;padding:7px 14px;font-size:15px;font-weight:600;white-space:nowrap}
.pill.on{background:#5CF2CF;color:#161618}
.bot{position:absolute;left:16px;right:16px;bottom:26px}
.h1{font-size:29px;font-weight:700;line-height:35px;padding:0 24px}
.lead{font-size:16.5px;line-height:21px;padding:8px 24px 18px;color:#8B8B93}
.nm{font-size:18px;font-weight:600}.p{font-size:14.6px;line-height:19px;color:#8B8B93;margin-top:2px}
.code{font-family:M;font-size:14px;background:#0F0F11;border-radius:12px;padding:12px 14px;margin-top:10px}
.big{font-family:M;font-size:33px;letter-spacing:2px;text-align:center;background:#0F0F11;border-radius:16px;padding:20px 0}
.later{text-align:center;font-size:16.5px;font-weight:500;padding-top:15px;color:#8B8B93}
.spin{width:18px;height:18px;border-radius:50%;border:2.5px solid #5CF2CF33;border-top-color:#5CF2CF;flex:none}
"""
def svg(d, s=18, c="#8B8B93", w=2): return f'<svg style="flex:none" width="{s}" height="{s}" viewBox="0 0 24 24" fill="none" stroke="{c}" stroke-width="{w}" stroke-linecap="round" stroke-linejoin="round">{d}</svg>'
chev = svg('<path d="M9 5l7 7-7 7"/>', 14, "#5E5E66", 2.8)
back = svg('<path d="M15 5l-7 7 7 7"/>', 20, "#ECECEE", 2.4)
ok = svg('<path d="M5 12.5l4.500 4.500L19 7.500"/>', 18, "#5CF2CF", 3)
out = svg('<path d="M14 4h6v6M20 4l-9 9M18 14v5H5V6h5"/>', 19, "#161618", 2.4)
warn = svg('<path d="M12 4L2.500 20h19zM12 10v4M12 17.200v.1"/>', 18, "#FF6B6B", 2)
def cell(cap, sub, s): return f'<div><div class="cap">{cap}</div><div class="sub">{sub}</div><div class="ph">{s}</div></div>'
def page(name, *cells): open(name + ".html", "w").write(f'<meta charset="utf-8"><style>{CSS}</style><div class="grid">{"".join(cells)}</div>')
beacon = '<div style="width:15px;height:15px;border-radius:50%;background:#5CF2CF;box-shadow:0 0 26px 7px #5cf2cf55;margin:46px 0 20px 26px"></div>'
nav = f'<div style="padding:40px 16px 16px"><span class="ball">{back}</span></div>'

# --- which agent
def sub(n, who, price): return f'<div class="card row" style="gap:12px;padding:16px"><div style="flex:1"><div class="nm">{n}</div><div class="p">{who}</div><div class="p fnt">{price}</div></div>{chev}</div>'
p1 = beacon + '<div class="h1">Какая подписка у вас есть?</div><div class="lead">По ней и будет работать агент. Поставлю его на MacBook Air и помогу войти. Хватит одной.</div>'
p1 += sub("Claude", "Агент Claude Code от Anthropic", "Pro, Max или Ultra") + sub("ChatGPT", "Агент Codex от OpenAI", "Тариф ChatGPT, где есть Codex") + sub("OpenCode Go", "Агент OpenCode с разными моделями", "$10 в месяц, или баланс OpenRouter") + sub("Аккаунт Google", "Агент Antigravity от Google", "Google хранит разговоры с ним")
p1 += '<div class="bot"><div class="later">Позже</div></div>'
def ag(n, about, right, on=False): return f'<div class="card row" style="gap:12px"><div style="flex:1"><div class="nm">{n}</div><div class="p">{about}</div></div><span class="pill {"on" if on else ""}">{right}</span></div>'
p2 = beacon + '<div class="h1">Агенты</div><div class="lead">Они работают на MacBook Air. Для начала хватит одного.</div>'
p2 += ag("Codex", "Установлен, осталось войти", "Войти", True) + '<div class="p" style="margin:18px 24px 10px;font-size:15px">Можно добавить</div>'
p2 += ag("Claude Code", "Агент Anthropic, по подписке Claude", "Установить") + ag("OpenCode", "Много моделей, по подписке OpenCode Go", "Установить") + ag("Antigravity", "Агент Google, с аккаунтом Google", "Установить")
p2 += '<div class="bot"><div class="later">Позже</div></div>'
page("pick", cell("1. По подписке", "Человек знает свою подписку, а не названия агентов. Дальше всё идёт само", p1), cell("2. По агентам", "Как сейчас, только с кнопками вместо команд", p2))

# --- signing in
s1 = nav + '<div class="h1">Вход в ChatGPT</div><div class="lead">Codex уже стоит на MacBook Air. Откройте страницу OpenAI, войдите и введите там этот код.</div>'
s1 += '<div style="margin:6px 16px 0"><div class="big">ABCD-12345</div><div class="p" style="text-align:center;padding-top:10px">Код скопирован · действует ещё 14 минут</div></div>'
s1 += '<div class="card" style="margin-top:26px"><div class="nm" style="font-size:16px">Страница не принимает код?</div><div class="p">Разрешите вход по коду в настройках безопасности ChatGPT и начните заново.</div></div>'
s1 += f'<div class="bot"><div class="row mut" style="justify-content:center;gap:10px;font-size:15px;padding-bottom:16px"><span class="spin"></span>Жду, пока вы войдёте</div><div class="go">{out}Открыть страницу</div><div class="later">Отмена</div></div>'
def st(ic, t, c="#ECECEE"): return f'<div class="row" style="gap:12px;font-size:17px;padding:8px 24px;color:{c}"><span style="width:20px;display:grid;place-items:center">{ic}</span>{t}</div>'
s2 = nav + '<div class="h1">Вход в Claude</div><div class="lead">Вы за этим Маком, поэтому код не нужен: войдите на странице, которая открылась в браузере.</div>'
s2 += st(ok, "Claude Code установлен", "#8B8B93") + st('<span class="spin"></span>', "Жду вход в браузере") + '<div class="bot"><div class="dull">Открыть страницу ещё раз</div><div class="later">Отмена</div></div>'
s3 = nav + '<div class="h1">Вход в Claude</div><div class="lead">Claude Code установлен. Войти в Claude с телефона нельзя: Anthropic не разрешает другим приложениям передавать код входа.</div>'
s3 += '<div class="card"><div class="nm" style="font-size:16.5px">На MacBook Air</div><div class="p">Откройте там Hegemon и нажмите «Войти». Откроется браузер.</div></div>'
s3 += '<div class="card"><div class="nm" style="font-size:16.5px">Или в терминале, хоть по ssh</div><div class="code">claude auth login</div></div>'
s3 += '<div class="bot"><div class="row mut" style="justify-content:center;gap:10px;font-size:15px;padding-bottom:16px"><span class="spin"></span>Замечу сам, когда вы войдёте</div><div class="dull">Выбрать другую подписку</div></div>'
s4 = nav + '<div class="h1">Не получилось</div><div class="lead">Не удалось связаться с сайтом, откуда идёт загрузка. Проверьте интернет на MacBook Air.</div>'
s4 += '<div class="card"><div class="p" style="margin:0">Что сказал установщик</div><div class="code" style="font-size:12.5px;line-height:18px;color:#8B8B93">curl: (6) Could not resolve host: claude.ai</div></div><div class="card"><div class="nm" style="font-size:16px">Поставить самому</div><div class="code" style="font-size:12.5px">curl -fsSL https://claude.ai/install.sh | bash</div></div>'
s4 += '<div class="bot"><div class="go">Попробовать снова</div><div class="later">Позже</div></div>'
page("signin", cell("ChatGPT и OpenCode", "С любого устройства: код вводится на их странице", s1), cell("Claude и Google за этим Маком", "Агент сам открывает браузер и сам узнаёт, что вы вошли", s2), cell("Claude и Google с телефона", "Код пришлось бы проводить через Hegemon, поэтому так", s3), cell("Установка сорвалась", "Что случилось, повтор и запасной путь", s4))

# --- the chat
bub = lambda t: f'<div style="display:flex;justify-content:flex-end;padding:0 16px 18px"><div style="background:#2E2E34;border-radius:20px;padding:12px 16px;font-size:17px;line-height:22px;max-width:300px">{t}</div></div>'
top = f'<div class="row" style="padding:40px 16px 26px;gap:12px"><span class="ball">{back}</span><span class="sp"></span><b style="font-size:18px;font-weight:600">flower-shop</b><span class="sp"></span><span style="width:42px"></span></div>'
talk = top + bub("Добавь на сайт корзину") + '<div style="padding:0 20px 18px;font-size:17px;line-height:23px">Готово: корзина открывается с любой страницы и помнит товары.</div>' + bub("Теперь скидку от 5000 ₽")
err = f'<div class="row" style="gap:9px;padding:0 20px;font-size:15px;color:#FF6B6B">{warn}Claude вышел из аккаунта</div>'
c1 = talk + err + '<div class="bot" style="background:#212125;border:1px solid #333339;border-radius:26px;padding:18px"><div class="nm">Войдите в Claude</div><div class="p" style="font-size:15.5px;line-height:20px;margin:4px 0 16px">Вход на MacBook Air закончился. После него отправлю последнее сообщение снова.</div><div class="go">Войти</div><div class="later" style="padding-top:13px">Продолжить на Codex</div></div>'
box = '<div class="bot" style="height:96px;border-radius:26px;background:#212125;border:1px solid #333339;padding:15px 18px;font-size:17.5px;color:#6d6d75">Сообщение</div>'
c2 = talk + err + '<div class="bot row" style="bottom:134px;background:#212125;border-radius:18px;padding:11px 12px 11px 16px"><div style="flex:1;font-size:16px;font-weight:500">Claude ждёт входа</div><span class="pill on">Войти</span></div>' + box
page("chat", cell("1. На месте поля ввода", "Писать пока некому, поэтому вместо поля одна понятная кнопка", c1), cell("2. Полоска над полем", "Поле остаётся, но сообщение никто не прочтёт до входа", c2))
