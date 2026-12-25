"""Drafts of the server's part of "This Mac" in the Mac app's settings (hgm-8z6cxg): draft.sh turns them into pictures."""
F = "../../ios/Hegemon/Fonts/"
CSS = "".join(f"@font-face{{font-family:E;src:url({F}Exo2-{n}.ttf);font-weight:{w}}}" for n, w in (("Regular", 400), ("Medium", 500), ("SemiBold", 600), ("Bold", 700)))
CSS += """
*{box-sizing:border-box;margin:0}
body{background:#08080a;font-family:E;color:#ECECEE;padding:28px;width:1080px}
.grid{display:grid;grid-template-columns:496px 496px;gap:34px 32px;align-items:start}
.cap{font-size:25px;font-weight:600;margin:0 0 3px 6px}.sub{font-size:17px;color:#8B8B93;margin:0 0 12px 6px;line-height:22px;min-height:44px}
.pan{background:#212125;border-radius:26px;padding:20px 20px 22px;border:1px solid #333339;position:relative}
.sec{font-size:15.5px;font-weight:500;color:#8B8B93;margin:0 0 9px 16px}
.card{background:#2C2C31;border-radius:18px;overflow:hidden}
.r{padding:13px 16px}.t{display:flex;align-items:baseline;gap:14px}.t b{font-size:18px;font-weight:600;flex:1}
.n{font-size:15.5px;line-height:20px;color:#9a9aa2;margin-top:3px}.a{color:#5CF2CF;font-size:17px;font-weight:500;white-space:nowrap}
.red{color:#FF6B6B}.ln{height:1px;background:#ffffff14;margin-left:16px}
.dot{display:inline-block;width:9px;height:9px;border-radius:50%;margin-right:9px;vertical-align:2px}
.dlg{background:#2C2C31;border:1px solid #45454d;border-radius:20px;padding:20px 22px;margin-top:14px}
.dlg h3{font-size:19px;font-weight:600;margin-bottom:7px}.dlg p{font-size:16.2px;line-height:21px;color:#b4b4bb}
.bs{display:flex;gap:10px;justify-content:flex-end;margin-top:16px}.b{border-radius:12px;padding:9px 18px;font-size:16.5px;font-weight:600;background:#3b3b42}.go{background:linear-gradient(90deg,#5CF2CF,#9D8CFF);color:#161618}
"""
G, Y, R, M = "#4ADE9A", "#F5C84B", "#FF6B6B", "#77777f"
def row(t, note="", *acts, dot=None):
    d = f'<span class="dot" style="background:{dot}"></span>' if dot else ""
    a = "".join(f'<span class="a{" red" if x[0] == "-" else ""}">{x.lstrip("-")}</span>' for x in acts)
    return f'<div class="r"><div class="t"><b>{d}{t}</b>{a}</div>' + (f'<div class="n">{note}</div>' if note else "") + '</div>'
def card(*rows): return '<div class="card">' + '<div class="ln"></div>'.join(rows) + '</div>'
def pan(*x, title="Этот Мак"): return f'<div class="pan"><div class="sec">{title}</div>{"".join(x)}</div>'
def dlg(h, p, *b): return f'<div class="dlg"><h3>{h}</h3><p>{p}</p><div class="bs">' + "".join(f'<span class="b{" go" if i == len(b) - 1 else ""}">{x}</span>' for i, x in enumerate(b)) + '</div></div>'
def cell(c, s, x): return f'<div><div class="cap">{c}</div><div class="sub">{s}</div>{x}</div>'
def page(n, *c): open(n + ".html", "w").write(f'<meta charset="utf-8"><style>{CSS}</style><div class="grid">{"".join(c)}</div>')

folder = row("Новые проекты", "Появляются в ~/Dev", "Изменить")
log = row("Журнал", "Если что-то не работает. Для отправки сохраняется без имён, путей и переписки.", "Открыть", "Сохранить")
voice = row("Голосовой ввод", "Микрофон есть в поле сообщения.", "-Убрать")
remove = row("Убрать сервер", "Проекты и чаты останутся на диске.", "-Убрать")
ok = row("Сервер работает", "Версия 0.1.0, последняя. Обновляется сам.", "Перезапустить", dot=G)

page("variants",
     cell("1. Всё сразу в разделе", "Состояние и все действия видны без лишних нажатий", pan(card(ok, folder, log, voice, remove))),
     cell("2. Строка и своё окно", "Раздел короткий, но до перезапуска на одно нажатие дальше",
          pan(card(row("Сервер", "Работает, версия 0.1.0", '<span style="color:#77777f">›</span>', dot=G), voice)) + '<div style="height:16px"></div>' + pan(card(ok, folder, log, remove), title="‹ &nbsp;Сервер на этом Маке")))
page("states",
     cell("Агенты работают", "Перезапуск спрашивает и говорит, кого прервёт", pan(card(ok)) + dlg("Перезапустить сервер?", "Сейчас работают: flower-shop, Диплом. Сервер подождёт удобного момента, не дольше минуты. Прерванное продолжится само.", "Отмена", "Перезапустить")),
     cell("Есть новая версия", "Кнопка нужна, если не хочется ждать, пока обновится сам", pan(card(row("Сервер работает", "Версия 0.1.0. Вышла 0.2.0.", "Обновить", "Перезапустить", dot=G)))),
     cell("Не отвечает или упал", "Работает и без интернета. Зависший сервер завершается и запускается снова", pan(card(row("Сервер не отвечает", "Запущен, но молчит. Перезапуск обычно помогает.", "Перезапустить", dot=R))) + '<div style="height:12px"></div>' + pan(card(row("Сервер не запускается", "Включается и сразу падает. Причина в журнале.", "Попробовать ещё", dot=R))) ),
     cell("Остановлен", "Например, выключен в настройках macOS", pan(card(row("Сервер остановлен", "Агенты здесь не работают, с телефона сюда не попасть.", "Запустить", dot=M)))),
     cell("Другая папка", "Окно macOS для выбора, потом это объяснение", pan(card(folder)) + dlg("Новые проекты в ~/Projects?", "Прежние проекты (12) останутся в списке и на своих местах, ничего не переезжает. Папки, которые уже есть в ~/Projects, тоже станут проектами.", "Отмена", "Изменить")),
     cell("Собран из исходников", "Ваш случай: всё, кроме обновления и удаления", pan(card(row("Сервер работает", "Собран из исходников: обновляется через make install.", "Перезапустить", dot=G), folder, log))),
     cell("Мак только экран", "Сервера здесь нет, и ничего лишнего не видно", pan(card(row("Сервера здесь нет", "Агенты работают на другом компьютере. Можно поставить сервер и сюда.", "Установить")))))
