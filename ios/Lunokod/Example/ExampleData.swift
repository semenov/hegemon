import UIKit

// What's on the example's computer: three made-up projects, their talks, tasks and files. Written by hand as a computer would send it.

extension ExampleComputer {
    func task(_ id: String, _ key: String, _ title: String, _ text: String, stage: String, ago: Double) -> Fields {
        ["id": id, "key": key, "title": title, "text": text, "stage": stage, "created": Self.ms(ago), "auto": true, "alone": false, "readonly": false, "model": "", "engine": "claude", "by": "claude"]
    }

    private func user(_ id: String, _ ago: Double, _ text: String) -> Fields { ["id": id, "kind": "user", "role": "user", "state": "sent", "ts": Self.time(ago), "text": text] }
    private func text(_ id: String, _ ago: Double, _ text: String) -> Fields { ["id": id, "kind": "text", "state": "done", "ts": Self.time(ago), "text": text] }
    private func tool(_ id: String, _ ago: Double, _ name: String, _ input: Fields, _ result: String) -> Fields {
        ["id": id, "kind": "tool", "tool": name, "tool_id": id, "input": input, "result": result, "state": "done", "ts": Self.time(ago)]
    }
    private func turn(_ id: String, _ ago: Double, _ seconds: Int) -> Fields { ["id": id, "kind": "turn", "ts": Self.time(ago), "duration_ms": seconds * 1000] }
    private func card(_ id: String, _ ago: Double, _ task: Fields) -> Fields { ["id": id, "kind": "task", "ts": Self.time(ago), "todo": task] }
    private func asks(_ id: String, _ ago: Double, _ text: String, _ question: String, _ replies: [String], brief: Fields, then: String, otherwise: String) -> Fields {
        let tail = question + "\n\n" + replies.map { "- → " + $0 }.joined(separator: "\n")
        return ["id": id, "kind": "text", "state": "done", "ts": Self.time(ago), "at": Self.ms(ago), "text": text + "\n\n" + tail, "tail": tail, "question": question, "replies": replies, "brief": brief, "then": then, "else": otherwise]
    }
    private func chat(_ id: String, _ project: String, _ title: String, ago: Double, engine: Engine = .claude, _ more: Fields = [:]) -> Fields {
        let model = engine == .codex ? "cx:gpt-6.2-sol" : ""
        return ["id": id, "project": project, "title": title, "created": Self.time(60 * 24 * 20), "updated": Self.time(ago), "model": model, "model_id": engine == .codex ? "gpt-6.2-sol" : "claude-opus-5-6", "engine": engine.word,
                "context_tokens": 61000, "context_window": 200_000, "session_turns": 6, "session_since": Self.ms(ago + 90) / 1000].merging(more) { _, b in b }
    }
    private func done(_ t: Fields, _ ago: Double, _ minutes: Double, _ result: String, _ more: Fields = [:]) -> Fields {
        t.merging(["done": Self.ms(ago), "began": Self.ms(ago + minutes), "sent": true, "result": result]) { _, b in b }.merging(more) { _, b in b }
    }
    private func step(_ ago: Double, _ text: String) -> Fields { ["at": Self.ms(ago), "text": text] }

    func fillIn() {
        projects = [
            ["name": "bakery", "description": tr("A bakery's site: the shop window, orders, pick-up", "Сайт пекарни: витрина, заказы, самовывоз"), "modified": Self.time(3), "last_chat": Self.time(3), "chats": 1, "git": true, "pinned": true, "chat": "example-bakery"],
            ["name": "trail-app", "description": tr("Hiking routes for the phone, with maps that work offline", "Походные маршруты в телефоне, с картами без интернета"), "modified": Self.time(26), "last_chat": Self.time(26), "chats": 1, "git": true, "chat": "example-trail"],
            ["name": "home-budget", "description": tr("Adds up the bank's statements by category", "Считает банковские выписки по категориям"), "modified": Self.time(1500), "last_chat": Self.time(1500), "chats": 1, "git": true, "chat": "example-budget"],
        ]
        files = ExampleData.files
        bakery()
        trail()
        budget()
        others()
        order = ["example-bakery", "example-trail", "example-budget", "example-all", "example-bread", "example-name", "example-room"]
        schedules = [["id": "s-1", "chat": "example-bakery", "project": "bakery", "title": tr("Check the site's links", "Проверить ссылки на сайте"),
                      "text": tr("Go through all the pages, find links that lead nowhere and put them right.", "Пройти все страницы, найти ссылки, которые никуда не ведут, и исправить их."),
                      "at": ["09:00"], "days": [1, 2, 3, 4, 5], "runs": [Fields]()] as Fields,
                     ["id": "s-2", "chat": "example-budget", "project": "home-budget", "title": tr("Add up last month", "Подвести итог месяца"),
                      "text": tr("Read the new statements and write a report by category.", "Прочитать новые выписки и написать отчёт по категориям."),
                      "at": ["10:00"], "dates": [1], "runs": [Fields]()] as Fields]
        notices = [["id": "n-1", "kind": "notice", "need": "know", "at": Self.ms(200), "chat": "example-bakery", "project": "bakery", "by": ["kind": "chat", "engine": "claude"],
                    "question": tr("The bakery's certificate was renewed by itself and is good until March.", "Сертификат сайта пекарни продлился сам и действует до марта.")]]
        past = [["id": "p-1", "kind": "question", "need": "decide", "at": Self.ms(1600), "closed": Self.ms(1580), "how": "answered", "chat": "example-bakery", "project": "bakery", "by": ["kind": "agent", "engine": "claude"],
                 "question": tr("Shall the prices be shown with VAT?", "Показывать цены с НДС?"), "replies": [tr("Yes, with VAT", "Да, с НДС"), tr("No, without", "Нет, без")], "answer": tr("Yes, with VAT", "Да, с НДС")]]
    }

    // MARK: The bakery

    private func bakery() {
        var form = task("t-form", "hgm-f0rmfx", tr("The order form loses what was typed", "Форма заказа теряет введённое"),
                        tr("If the card is declined, the customer has to fill in the whole form again. Keep what was typed.", "Если карту отклонили, покупатель заполняет всю форму заново. Введённое должно оставаться."), stage: "done", ago: 190)
        form = done(form, 165, 22, tr("""
            **After a declined payment the form keeps the name, the phone and the note.** The card's number isn't kept, on purpose.

            - The cause: the page was loaded anew after every answer of the bank.
            - Checked: 14 tests pass, two of them new; tried with a declined test card.

            ![The order form](design/order-form.png)

            The change is in [src/order.js](src/order.js).
            """, """
            **После отказа банка в форме остаются имя, телефон и пожелание.** Номер карты намеренно не сохраняется.

            - Причина: после любого ответа банка страница загружалась заново.
            - Проверено: проходят 14 тестов, два из них новые; опробовано с тестовой картой, которую банк отклоняет.

            ![Форма заказа](design/order-form.png)

            Правка в файле [src/order.js](src/order.js).
            """), ["steps": [step(184, tr("Found it: the page is loaded anew after the bank's answer", "Причина найдена: страница загружается заново после ответа банка")), step(172, tr("Fixed, two tests added", "Исправлено, добавлены два теста"))],
                   "work": ["parts": [["commits": [["hash": "4f1c2ab", "subject": "Keep the order form after a declined payment"]]]]] as Fields])
        changes["t-form"] = [ExampleData.change("src/order.js", "changed", ExampleData.orderDiff),
                             ExampleData.change("test/order.test.js", "added", ExampleData.testDiff)]
        var photos = task("t-photos", "hgm-ph0t0s", tr("Lighter photos in the shop window", "Лёгкие фотографии на витрине"),
                          tr("The front page takes 6 s on a phone. Make the photos lighter with no visible loss.", "Главная открывается на телефоне 6 секунд. Сделай фотографии легче без заметной потери качества."), stage: "done", ago: 180)
        photos = done(photos, 95, 31, tr("The front page opens in **1.4 s** instead of 6. The photos went from 9.2 MB to 780 KB; each screen gets its own size.",
                                         "Главная открывается за **1,4 с** вместо 6. Фотографии занимают 780 КБ вместо 9,2 МБ, каждый экран получает свой размер."),
                      ["model": "cx:gpt-6.2-sol", "engine": "codex"])
        changes["t-photos"] = [ExampleData.change("src/photos.js", "added", ExampleData.photosDiff)]

        let pickup = task("t-pickup", "hgm-p1ckup", tr("Pick-up time in the order", "Время самовывоза в заказе"),
                          tr("Let the customer choose when to pick the order up. Only while the bakery is open, not sooner than in an hour.", "Покупатель выбирает, когда заберёт заказ. Только в часы работы, не раньше чем через час."), stage: "running", ago: 80)
            .merging(["running": true, "sent": true, "began": Self.ms(14), "usual": [20, 40], "room": "example-room",
                      "steps": [step(12, tr("The opening hours are read from the settings", "Часы работы берутся из настроек")), step(4, tr("The choice of time is in the form, the tests are being written", "Выбор времени есть в форме, пишутся тесты"))]]) { _, b in b }
        let question = tr("Shall the newsletter go out on Friday morning or on Saturday?", "Отправлять рассылку в пятницу утром или в субботу?")
        let letter = task("t-letter", "hgm-n3wslt", tr("A letter about the Christmas bread", "Письмо о рождественском хлебе"),
                          tr("Prepare a newsletter about the Christmas bread for the customers who agreed to get letters.", "Подготовь рассылку о рождественском хлебе для тех, кто согласился получать письма."), stage: "needs_you", ago: 130)
            .merging(["sent": true, "began": Self.ms(60), "asked": Self.ms(38), "question": question, "replies": [tr("Friday morning", "В пятницу утром"), tr("Saturday", "В субботу")],
                      "skipped": tr("The letter is ready, 412 customers get it. On Fridays 38% open the letters, on Saturdays 29%.", "Письмо готово, его получат 412 покупателей. По пятницам письма открывают 38%, по субботам 29%.") + "\n\n" + question,
                      "brief": ["happened": tr("The letter about the Christmas bread is ready, 412 customers get it.", "Письмо о рождественском хлебе готово, его получат 412 покупателей."),
                                "need": tr("Choose the day it's sent.", "Выбрать день отправки."), "then": tr("It goes out by itself at 9:00 on that day.", "Письмо само уйдёт в этот день в 9:00."),
                                "advice": tr("Friday: more people open letters then.", "Пятница: в этот день письма открывают чаще.")]]) { _, b in b }
        let allergens = task("t-allerg", "hgm-a11erg", tr("Allergens on every product's page", "Аллергены на странице каждого товара"), tr("Show nuts, milk, eggs and gluten with small signs, with a filter in the list.", "Показать значками орехи, молоко, яйца и глютен, в списке добавить фильтр."), stage: "new", ago: 75)
        let hours = task("t-hours", "hgm-h0urs1", tr("Holiday hours", "Часы работы в праздники"), tr("Let the owner set other hours for single days, with no programmer.", "Чтобы владелец сам задавал другие часы на отдельные дни, без программиста."), stage: "new", ago: 74)

        var c = Chat(row: chat("example-bakery", "bakery", "bakery", ago: 3, ["pinned": true]))
        c.items = [
            user("b-1", 192, tr("If the card is declined, the order form forgets everything. Why, and can it be fixed? The front page is slow on a phone too.", "Если карту отклонили, форма заказа всё забывает. Почему так и можно ли исправить? И главная медленно открывается с телефона.")),
            ["id": "b-2", "kind": "thinking", "state": "done", "ts": Self.time(192), "duration_ms": 6000, "text": tr("First the form: what happens after the bank's answer.", "Сначала форма: что происходит после ответа банка.")],
            tool("b-3", 191, "Grep", ["pattern": "declined", "path": "src"], "src/order.js:9:  if (answer.declined) location.reload()"),
            tool("b-4", 191, "Read", ["file_path": "src/order.js"], ExampleData.files["bakery"]!["src/order.js"]!),
            tool("b-5", 190, "Bash", ["command": "npm test", "description": tr("Run the tests", "Запустить тесты")], "✓ 12 tests passed (1.8 s)"),
            text("b-6", 190, tr("""
                The form forgets because after a refusal the page is loaded anew:

                ```js
                if (answer.declined) location.reload()
                ```

                It's enough to show the message and leave the fields alone. The front page is slow for another reason, the photos:

                | Page | Photos | On a phone |
                |---|---|---|
                | Front page | 9.2 MB | 6 s |
                | A product | 1.1 MB | 1.5 s |

                I've made two tasks of it, they go side by side.
                """, """
                Форма всё забывает, потому что после отказа страница загружается заново:

                ```js
                if (answer.declined) location.reload()
                ```

                Достаточно показать сообщение и не трогать поля. Главная медленная по другой причине, из-за фотографий:

                | Страница | Фотографии | На телефоне |
                |---|---|---|
                | Главная | 9,2 МБ | 6 с |
                | Товар | 1,1 МБ | 1,5 с |

                Я завёл две задачи, они идут одновременно.
                """)),
            card("b-7", 190, form), card("b-8", 190, photos), turn("b-9", 189, 74),
            ["id": "b-10", "kind": "user", "role": "news", "state": "sent", "ts": Self.time(95), "from": "News of the tasks", "text": "",
             "news": [["what": "done", "key": "hgm-f0rmfx", "title": form["title"]!], ["what": "done", "key": "hgm-ph0t0s", "title": photos["title"]!]] as [Fields]],
            user("b-11", 82, tr("Great! Now let people choose when they pick the order up, and show the allergens. And set holiday hours.", "Отлично! Теперь пусть покупатели выбирают, когда заберут заказ, и видят аллергены. И ещё часы работы в праздники.")),
            card("b-12", 80, pickup), card("b-13", 75, allergens), card("b-14", 74, hours),
            asks("b-15", 3, tr("The pick-up time (hgm-p1ckup) is being done, the other two wait for their turn. The faster front page and the form are ready, but customers don't see them yet.",
                               "Время самовывоза (hgm-p1ckup) уже делается, две другие ждут очереди. Быстрая главная и форма готовы, но покупатели их ещё не видят."),
                 tr("Shall the bakery's new version go online tonight after closing time?", "Выложить новую версию сайта пекарни сегодня вечером, после закрытия?"), [tr("Yes, tonight", "Да, сегодня вечером"), tr("No, I'll look at it first", "Нет, сначала посмотрю")],
                 brief: ["happened": tr("The order form and the faster front page are ready and tested.", "Форма заказа и быстрая главная готовы и проверены."), "need": tr("Say whether they may go online tonight.", "Сказать, можно ли выложить их сегодня вечером."),
                         "then": tr("The site is updated at 20:00, in a minute.", "Сайт обновится в 20:00, это займёт минуту.")],
                 then: tr("Good: the new version goes online at 20:00, and I'll write here once it's there.", "Хорошо: новая версия выйдет в 20:00, напишу здесь, когда она будет на месте."),
                 otherwise: tr("All right, nothing goes online until you say so.", "Хорошо, без вашего слова ничего не выложу.")),
            turn("b-16", 3, 12),
        ]
        c.todos = [letter, pickup, allergens, hours]
        c.done = [photos, form] + older("bakery", [
            (1, tr("A map with the way to the bakery", "Карта с дорогой к пекарне")), (2, tr("Orders come to the baker's phone", "Заказы приходят пекарю на телефон")), (2, tr("Prices with VAT", "Цены с НДС")), (4, tr("Search in the catalog", "Поиск по каталогу")),
            (5, tr("The basket keeps for a week", "Корзина хранится неделю")), (8, tr("Mistakes in the English texts", "Ошибки в английских текстах")), (9, tr("Discount for regular customers", "Скидка постоянным покупателям")), (13, tr("A daily copy of the orders", "Ежедневная копия заказов")),
        ])
        chats["example-bakery"] = c

        var room = Chat(row: chat("example-room", "bakery", pickup["title"] as! String, ago: 4), room: true)
        room.items = [
            ["id": "r-1", "kind": "user", "role": "letter", "from": "The task", "state": "sent", "ts": Self.time(14), "text": pickup["text"]!, "by": ["kind": "app"]],
            tool("r-2", 13, "Read", ["file_path": "src/pickup.js"], ExampleData.files["bakery"]!["src/pickup.js"]!),
            text("r-3", 12, tr("The opening hours are in the settings already, so I take them from there: when they change, the choice of time changes too.", "Часы работы уже есть в настройках, беру их оттуда: изменятся они, изменится и выбор времени.")),
            tool("r-4", 5, "Edit", ["file_path": "src/order.js", "old_string": "  const order = read(form)", "new_string": "  const order = read(form)\n  order.pickup = slot(form.time.value)"], "The file has been updated."),
            text("r-5", 4, tr("The form has the choice of time. Now the tests: closing time, an order five minutes before it, a holiday.", "В форме есть выбор времени. Теперь тесты: время закрытия, заказ за пять минут до него, праздник.")),
        ]
        room.state = ["status": "working", "running": true, "activity": "Running the tests", "activity_ru": "Запускает тесты", "since": Self.time(1), "turn_start": Self.time(14)]
        chats["example-room"] = room
    }

    // MARK: The hiking app: an agent asks for a permission

    private func trail() {
        var maps = task("t-maps", "hgm-maps01", tr("Maps without the internet", "Карты без интернета"), tr("Download the map of a route beforehand.", "Скачивать карту маршрута заранее."), stage: "done", ago: 420)
        (maps["model"], maps["engine"], maps["by"]) = ("cx:gpt-6.2-sol", "codex", "codex")
        maps = done(maps, 300, 48, tr("A route's map is downloaded with one button and works in airplane mode. A day's route takes some 18 MB.", "Карта маршрута скачивается одной кнопкой и работает в авиарежиме. Маршрут на день занимает около 18 МБ."))
        let command = "git push origin main"
        var c = Chat(row: chat("example-trail", "trail-app", "trail-app", ago: 26, engine: .codex))
        c.items = [
            user("h-1", 40, tr("The maps work on my phone. Send it to GitHub.", "Карты на моём телефоне работают. Отправь на GitHub.")),
            tool("h-2", 39, "Bash", ["command": "swift test", "description": tr("Run the tests", "Запустить тесты")], "Test Suite 'All tests' passed.\n\tExecuted 31 tests, with 0 failures"),
            text("h-3", 38, tr("All 31 tests pass. Three commits go to the public repository, so I ask first.", "Тесты проходят, все 31. В открытый репозиторий уйдут три коммита, поэтому сначала спрошу.")),
            ["id": "h-4", "kind": "ask", "state": "pending", "tool": "Bash", "tool_id": "h-4", "request_id": "h-4", "ts": Self.time(26), "at": Self.ms(26),
             "input": ["command": command, "description": tr("Send three commits to GitHub", "Отправить три коммита на GitHub")],
             "brief": ["happened": tr("The offline maps are ready, 31 tests pass.", "Карты без интернета готовы, 31 тест проходит."), "need": tr("Allow sending three commits to the public repository.", "Разрешить отправку трёх коммитов в открытый репозиторий.")],
             "out": "To github.com:example/trail-app.git\n   a81f0c2..5d9e713  main -> main",
             "then": tr("Sent: three commits are on GitHub.", "Отправлено: три коммита на GitHub."), "else": tr("All right, the commits stay on the computer.", "Хорошо, коммиты остаются на компьютере.")],
        ]
        c.state = ["status": "waiting", "running": true, "activity": "Waiting for you", "activity_ru": "Ждёт вас", "since": Self.time(26)]
        c.todos = [task("t-gpx", "hgm-gpx001", tr("Open routes from other apps", "Открывать маршруты из других приложений"), tr("Take GPX files by “Share”.", "Принимать файлы GPX через «Поделиться»."), stage: "new", ago: 41)]
        c.done = [maps] + older("trail-app", [
            (3, tr("The height of a climb on a chart", "График высоты подъёма")), (6, tr("Battery: half as much in the background", "Батарея: вдвое меньше в фоне")), (7, tr("Units: miles or kilometres", "Мили или километры")), (11, tr("A crash with an empty route", "Падение на пустом маршруте")),
        ], engine: .codex)
        chats["example-trail"] = c
    }

    // MARK: The budget: read, a question with choices is over

    private func budget() {
        var c = Chat(row: chat("example-budget", "home-budget", "home-budget", ago: 1500))
        let question = tr("Where do café bills go?", "Куда относить счета из кафе?"), own = tr("A category of their own", "В отдельную категорию")
        c.items = [
            user("m-1", 1520, tr("Add up November by category.", "Посчитай ноябрь по категориям.")),
            ["id": "m-2", "kind": "ask", "state": "answered", "tool": "AskUserQuestion", "tool_id": "m-2", "request_id": "m-2", "ts": Self.time(1516), "answer": own,
             "input": ["questions": [["question": question, "header": tr("Cafés", "Кафе"), "multiSelect": false, "options": [["label": tr("With groceries", "К продуктам")], ["label": own]]] as Fields]]],
            tool("m-3", 1512, "Bash", ["command": "python3 report.py data/2026-11.csv", "description": tr("Add up November", "Посчитать ноябрь")], "groceries 412.80\nhome 268.10\ncafes 96.40\ntransport 74.00"),
            text("m-4", 1500, tr("""
                November came to **€851.30**, 6% less than October.

                | Category | € | Against October |
                |---|---|---|
                | Groceries | 412.80 | −3% |
                | Home | 268.10 | −12% |
                | Cafés | 96.40 | +8% |
                | Transport | 74.00 | 0% |

                The table for all months: [data/2026-11.csv](data/2026-11.csv).
                """, """
                За ноябрь вышло **851,30 €**, на 6% меньше, чем в октябре.

                | Категория | € | К октябрю |
                |---|---|---|
                | Продукты | 412,80 | −3% |
                | Дом | 268,10 | −12% |
                | Кафе | 96,40 | +8% |
                | Транспорт | 74,00 | 0% |

                Сама таблица: [data/2026-11.csv](data/2026-11.csv).
                """)),
            turn("m-5", 1500, 41),
        ]
        c.done = older("home-budget", [(10, tr("Read the statements of a second bank", "Читать выписки второго банка")), (12, tr("Subscriptions in a list of their own", "Подписки отдельным списком"))])
        chats["example-budget"] = c
    }

    // MARK: The chat over all projects, and two topics

    private func others() {
        var all = Chat(row: chat("example-all", "", "", ago: 50))
        all.items = [
            user("g-1", 52, tr("What's going on?", "Что сейчас идёт?")),
            text("g-2", 51, tr("""
                - #bakery: the pick-up time is being done (hgm-p1ckup). The Christmas letter waits for you: Friday or Saturday.
                - #trail-app: the offline maps are ready, Codex asks whether it may send them to GitHub.
                - #home-budget: nothing going on.
                """, """
                - #bakery: делается время самовывоза (hgm-p1ckup). Письмо о рождественском хлебе ждёт вас: пятница или суббота.
                - #trail-app: карты без интернета готовы, Codex спрашивает, можно ли отправить их на GitHub.
                - #home-budget: ничего не идёт.
                """)),
            turn("g-3", 50, 9),
        ]
        chats["example-all"] = all

        var bread = Chat(row: chat("example-bread", "topic/bread", tr("Why sourdough doesn't rise", "Почему не поднимается закваска"), ago: 600))
        bread.items = [user("w-1", 602, tr("Why does my sourdough rise so slowly in winter?", "Почему зимой закваска поднимается так медленно?")),
                       text("w-2", 600, tr("Most likely it's the temperature. At **18 °C** it needs about twice as long as at 24 °C.\n\n1. Keep it in the oven with only the lamp on.\n2. Feed it with warm water, about 30 °C.\n3. Take more starter: a third instead of a fifth.",
                                           "Скорее всего, дело в температуре. При **18 °C** ей нужно примерно вдвое больше времени, чем при 24 °C.\n\n1. Держите её в духовке с одной включённой лампочкой.\n2. Подкармливайте тёплой водой, около 30 °C.\n3. Берите больше закваски: треть вместо пятой части.")),
                       turn("w-3", 600, 7)]
        chats["example-bread"] = bread

        var name = Chat(row: chat("example-name", "topic/name", tr("A name for the hiking app", "Название для походного приложения"), ago: 2900, engine: .codex))
        name.items = [user("a-1", 2902, tr("Suggest a name for a hiking app: short, easy to say.", "Предложи название для походного приложения: короткое, легко произнести.")),
                      text("a-2", 2900, tr("**Trailhead**, **Ridge**, **Waymark**. I'd take Waymark: it's a sign on a path, and it's easy to find in a search.", "**Тропа**, **Гребень**, **Вешка**. Я бы взял «Вешку»: это знак на тропе, и её легко найти поиском.")),
                      turn("a-3", 2900, 5)]
        chats["example-name"] = name
    }

    /// Finished ones of the last two weeks, for the history and its charts: days ago, title.
    private func older(_ project: String, _ all: [(Double, String)], engine: Engine = .claude) -> [Fields] {
        let letters = Array("abcdefghjkmnpqrstuvwxyz")
        return all.enumerated().map { n, t in
            let ago = t.0 * 1440 + Double(n % 3) * 70, key = "hgm-" + project.prefix(4).filter(\.isLetter).padding(toLength: 4, withPad: "x", startingAt: 0) + "\(n % 10)" + String(letters[n])
            var x = task("t-\(project)-\(n)", key, t.1, t.1, stage: "done", ago: ago + 90)
            (x["engine"], x["by"], x["model"]) = (engine.word, engine.word, engine == .codex ? "cx:gpt-6.2-sol" : "")
            return done(x, ago, 18 + Double(n * 3), tr("Done and checked, the tests pass.", "Сделано и проверено, тесты проходят."))
        }
    }

    // MARK: Agents

    func agents() -> [Fields] { [["id": "claude", "state": "ready", "plan": "max"], ["id": "codex", "state": "ready", "plan": "plus"], ["id": "opencode", "state": "absent"], ["id": "antigravity", "state": "absent"]] }

    func models() -> [Fields] {
        let levels: [Fields] = ["low", "medium", "high"].map { ["id": $0] }
        return [["value": "default", "resolvedModel": "claude-opus-5-6", "displayName": "Default", "description": "Opus 5.6", "levels": levels, "level": "medium"],
                ["value": "sonnet", "resolvedModel": "claude-sonnet-5-6", "displayName": "Sonnet 5.6", "levels": levels, "level": "medium"],
                ["value": "haiku", "resolvedModel": "claude-haiku-5-5", "displayName": "Haiku 5.5"],
                ["value": "cx:gpt-6.2-sol", "resolvedModel": "gpt-6.2-sol", "displayName": "GPT-6.2 Sol", "engine": "codex", "levels": levels, "level": "medium"]]
    }

    func windows() -> [Fields] {
        let now = Self.ms() / 1000, hour = 3600.0
        func w(_ pool: String, _ plan: String, _ minutes: Int, _ used: Double, _ left: Double) -> Fields {
            ["pool": pool, "plan": plan, "minutes": minutes, "used": used, "at": now, "resets": now + left * hour, "state": "lasts", "old": now + 24 * hour]
        }
        return [w("Claude", "max", 300, 0.34, 2.2), w("Claude", "max", 10080, 0.41, 70), w("Codex", "plus", 300, 0.12, 3.5), w("Codex", "plus", 10080, 0.2, 110)]
    }
}

enum ExampleData {
    static let files: [String: [String: String]] = [
        "bakery": [
            "README.md": "# Bakery\n\nThe shop window, orders and pick-up.\n\n```sh\nnpm install\nnpm test\nnpm start\n```\n",
            "package.json": "{\n  \"name\": \"bakery\",\n  \"scripts\": { \"start\": \"node src/server.js\", \"test\": \"node --test\" }\n}\n",
            ".env": "BANK_KEY=not-a-real-key\n",
            "design/order-form.png": "png",
            "src/order.js": """
            import { pay } from './bank.js'
            import { slot } from './pickup.js'

            export async function submit(form) {
              const order = read(form)
              order.pickup = slot(form.time.value)
              const answer = await pay(order)
              if (answer.declined) {
                return show(form, answer.reason) // what was typed stays
              }
              location.href = `/thanks/${answer.id}`
            }

            """,
            "src/pickup.js": """
            import { hours } from './settings.js'

            // The first time that can be chosen: in an hour, while it's open.
            export function slot(time) {
              const [open, close] = hours(new Date())
              if (time < open || time > close) throw new Error('closed then')
              return time
            }

            """,
            "src/photos.js": "export const sizes = [320, 640, 1280]\n\nexport function source(photo, width) {\n  const size = sizes.find((s) => s >= width) ?? 1280\n  return `/photos/${photo}-${size}.avif`\n}\n",
            "test/order.test.js": "import test from 'node:test'\nimport assert from 'node:assert'\nimport { submit } from '../src/order.js'\n\ntest('a declined card leaves the form alone', async () => {\n  const form = sample({ card: 'declined' })\n  await submit(form)\n  assert.equal(form.name.value, 'Anna')\n})\n",
        ],
        "trail-app": [
            "README.md": "# Trail\n\nHiking routes with maps that work offline.\n",
            "Package.swift": "// swift-tools-version: 6.0\nimport PackageDescription\n\nlet package = Package(name: \"Trail\", targets: [.target(name: \"Trail\")])\n",
            "Sources/Trail/Route.swift": "struct Route: Codable {\n    var name: String\n    var points: [Point]\n\n    /// Metres along the path.\n    var length: Double {\n        zip(points, points.dropFirst()).reduce(0) { $0 + $1.0.distance(to: $1.1) }\n    }\n}\n",
            "Sources/Trail/OfflineMap.swift": "actor OfflineMap {\n    private var tiles: [Tile.ID: Data] = [:]\n\n    func download(_ route: Route) async throws {\n        for id in Tile.along(route, zoom: 10...16) where tiles[id] == nil {\n            tiles[id] = try await Tile.load(id)\n        }\n    }\n}\n",
        ],
        "home-budget": [
            "README.md": "# Home budget\n\n`python3 report.py data/2026-11.csv`\n",
            "report.py": "import csv, sys\nfrom collections import Counter\n\ntotal = Counter()\nfor row in csv.DictReader(open(sys.argv[1])):\n    total[row['category']] += float(row['amount'])\n\nfor name, amount in total.most_common():\n    print(name, f'{amount:.2f}')\n",
            "data/2026-11.csv": "category,amount\ngroceries,412.80\nhome,268.10\ncafes,96.40\ntransport,74.00\n",
        ],
    ]

    static let orderDiff = """
    @@ -4,6 +4,10 @@
     export async function submit(form) {
       const order = read(form)
       const answer = await pay(order)
    -  if (answer.declined) location.reload()
    +  if (answer.declined) {
    +    // The page isn't loaded anew: what was typed stays.
    +    show(form, answer.reason)
    +    return
    +  }
       location.href = `/thanks/${answer.id}`
     }
    """
    static let testDiff = whole("test/order.test.js")
    static let photosDiff = whole("src/photos.js")
    /// A new file, as git shows it.
    private static func whole(_ path: String) -> String {
        let lines = files["bakery"]![path]!.split(separator: "\n", omittingEmptySubsequences: false)
        return "@@ -0,0 +1,\(lines.count) @@\n" + lines.map { "+" + $0 }.joined(separator: "\n")
    }
    /// One changed file of a task, its lines counted.
    static func change(_ path: String, _ state: String, _ text: String) -> [String: Any] {
        let lines = text.split(separator: "\n")
        return ["path": path, "state": state, "add": lines.filter { $0.hasPrefix("+") }.count, "del": lines.filter { $0.hasPrefix("-") }.count, "text": text]
    }

    /// The order form's picture, drawn: no photograph in the app for it.
    @MainActor static func shopPage() -> UIImage {
        let size = CGSize(width: 720, height: 900)
        let f = UIGraphicsImageRendererFormat()
        f.scale = 1
        return UIGraphicsImageRenderer(size: size, format: f).image { c in
            let ink = UIColor(red: 0.24, green: 0.17, blue: 0.12, alpha: 1), crust = UIColor(red: 0.80, green: 0.52, blue: 0.26, alpha: 1)
            UIColor(red: 0.98, green: 0.96, blue: 0.92, alpha: 1).setFill()
            c.fill(CGRect(origin: .zero, size: size))
            func say(_ s: String, _ x: CGFloat, _ y: CGFloat, _ pt: CGFloat, _ color: UIColor = ink, bold: Bool = false) {
                (s as NSString).draw(at: CGPoint(x: x, y: y), withAttributes: [.font: Fonts.ui(pt, bold ? .bold : .regular), .foregroundColor: color])
            }
            func box(_ r: CGRect, _ color: UIColor, _ radius: CGFloat = 14) { color.setFill(); UIBezierPath(roundedRect: r, cornerRadius: radius).fill() }
            crust.setFill()
            UIBezierPath(ovalIn: CGRect(x: 48, y: 48, width: 72, height: 52)).fill()
            say(tr("Your order", "Ваш заказ"), 144, 48, 36, bold: true)
            var y: CGFloat = 140
            for (name, value) in [(tr("Name", "Имя"), tr("Anna", "Анна")), (tr("Phone", "Телефон"), "555 0142"), (tr("Note", "Пожелание"), tr("Sliced, please", "Нарежьте, пожалуйста"))] {
                say(name, 48, y, 20, ink.withAlphaComponent(0.6))
                box(CGRect(x: 48, y: y + 34, width: 624, height: 72), .white)
                say(value, 72, y + 50, 26)
                y += 136
            }
            box(CGRect(x: 48, y: y + 10, width: 624, height: 96), UIColor(red: 0.99, green: 0.89, blue: 0.86, alpha: 1))
            say(tr("The bank declined the card. Try another one:", "Банк отклонил карту. Попробуйте другую:"), 72, y + 26, 21)
            say(tr("everything you typed is still here.", "всё, что вы ввели, осталось."), 72, y + 58, 21)
            box(CGRect(x: 48, y: y + 140, width: 624, height: 84), crust, 42)
            say(tr("Pay €12.40", "Оплатить 12,40 €"), 250, y + 160, 28, .white, bold: true)
        }
    }
}
