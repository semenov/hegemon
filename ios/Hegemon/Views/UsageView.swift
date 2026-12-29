import SwiftUI

struct UsageReport: Decodable {
    struct Row: Decodable {
        let name: String
        let n: Int
        let values: [String: Double]
        let known: [String: Int]

        func amount(_ key: String) -> String {
            guard let x = values[key] else { return "—" }
            let prefix = known[key] == n || key == "estimate" || key == "usd" ? "" : "≥ "
            if key == "usd" || key == "estimate" {
                return prefix + (x > 0 && x < 0.00001 ? "< $0.00001" : String(format: "$%.5f", x))
            }
            return prefix + Int(x).formatted(.number.locale(Language.shared.locale))
        }
    }
    struct Window: Decodable {
        let pool: String
        let plan, group: String?
        let used, at: Double
        let resets, first, firstAt: Double?
        let minutes: Int?
    }
    let since: Double
    let gap, more: Bool
    let total: Row
    let service: Row?
    var rows: [Row]
    let limits: [Window]
}

struct UsageView: View {
    @Environment(AppStore.self) private var store
    @State private var days = 7
    @State private var axis = "pool"
    @State private var filters: [String: String] = [:]
    @State private var report: UsageReport?
    @State private var problem: String?
    @State private var offset = 0
    @State private var details = false
    @State private var limits = false
    private let axes = ["pool", "model", "project", "task", "chat", "purpose"]

    private func heading(_ key: String) -> String {
        switch key {
        case "model": tr("Models", "Модели")
        case "project": tr("Projects", "Проекты")
        case "task": tr("Tasks", "Задачи")
        case "chat": tr("Chats", "Чаты")
        case "purpose": tr("Purpose", "Назначение")
        default: tr("Subscriptions and API", "Подписки и API")
        }
    }

    private func label(_ key: String, _ value: String) -> String {
        if value == "@none" {
            return key == "task" ? tr("Outside tasks", "Вне задач") : tr("Unspecified", "Не указано")
        }
        switch key {
        case "project":
            if value == "@hq" { return tr("General chat", "Общий чат") }
            if value == "@topics" { return tr("Topics", "Темы") }
        case "chat":
            let chat = store.chats.first { $0.id == value } ?? store.topics?.first { $0.id == value }
            if let chat { return chat.title.isEmpty ? chat.project : chat.title }
            if let key = store.allTasks.first(where: { $0.todo.room == value })?.todo.key { return "◆ " + key }
            return String(value.prefix(8))
        case "pool":
            if value == "Antigravity · others" { return "Antigravity · Claude / GPT" }
            if value == "Antigravity · gemini" { return "Antigravity · Gemini" }
        case "purpose":
            switch value {
            case "check": return tr("Service · pending questions", "Служебные · проверка вопросов")
            case "resume": return tr("Service · resuming", "Служебные · возобновление")
            case "events", "tasks": return tr("Service · task events", "Служебные · события задач")
            case "script": return tr("Service · scripts", "Служебные · скрипты")
            case "name": return tr("Service · project names", "Служебные · названия проектов")
            case "title": return tr("Service · topic titles", "Служебные · заголовки тем")
            case "description": return tr("Service · descriptions", "Служебные · описания")
            case "compact": return tr("Service · compaction", "Служебные · сжатие")
            case "gate": return tr("Service · permissions", "Служебные · разрешения")
            case "ask": return tr("Service · requests from chats", "Служебные · запросы из чатов")
            case "news": return tr("Service · replies from chats", "Служебные · ответы из чатов")
            case "task": return tr("Task work", "Работа над задачами")
            case "topic": return tr("Topics", "Темы")
            default: return tr("Chat", "Переписка")
            }
        default: break
        }
        return value
    }

    private var query: [String: String] {
        var q = filters
        q["by"] = axis
        q["days"] = String(days)
        q["offset"] = String(offset)
        q["tz"] = TimeZone.current.identifier
        return q
    }

    private func load() async {
        let args = query
        problem = nil
        do {
            var page = try await store.loadUsage(args)
            guard !Task.isCancelled, args == query else { return }
            if offset > 0, let report { page.rows = Array(report.rows.prefix(offset)) + page.rows }
            report = page
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    private func reset() {
        offset = 0
        report = nil
    }

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 12) {
                ChoiceBar(all: [1, 7, 30, 0], name: { d in
                    switch d {
                    case 1: tr("Today", "Сегодня")
                    case 7: tr("7 days", "7 дней")
                    case 30: tr("30 days", "30 дней")
                    default: tr("All", "Всё")
                    }
                }, id: "usage.period", picked: days, fill: Theme.raised) { d in
                    if days != d { reset(); days = d }
                }
                ForEach(filters.keys.sorted(), id: \.self) { key in
                    Button {
                        reset()
                        filters[key] = nil
                        axis = key
                    } label: {
                        HStack {
                            Text(label(key, filters[key] ?? ""))
                            Spacer()
                            Image(systemName: "xmark.circle.fill")
                        }.font(.ui(14, .medium)).foregroundStyle(Theme.violet)
                    }
                }
                if let problem { Text(problem).foregroundStyle(Theme.attention) }
                if let report {
                    summary(report)
                    if report.total.n > 0 { breakdown(report) }
                    if filters.isEmpty { windows(report.limits) }
                    explanation
                } else if problem == nil {
                    ProgressView().frame(maxWidth: .infinity).padding()
                }
            }
            .font(.ui(14)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).padding(.bottom, 40).readable()
        }
        .background(Theme.ground)
        .task(id: query) { await load() }
        .onChange(of: store.connection == .online) { _, online in
            if online { Task { await load() } }
        }
        .refreshable { await load() }
    }

    private func date(_ seconds: Double) -> String {
        Language.shared.dates("dMMMHHmm").string(from: Date(timeIntervalSince1970: seconds))
    }

    private func summary(_ r: UsageReport) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            if r.since > 0 {
                Text(tr("Recorded since ", "Учёт с ") + date(r.since / 1000)).font(.ui(12)).foregroundStyle(Theme.muted)
            }
            if r.gap { Text(tr("Some records are missing", "Часть записей потеряна")).foregroundStyle(Theme.attention) }
            if r.total.n == 0 {
                Text(tr("No data for this period", "За этот период данных нет"))
            } else {
                Text(r.total.amount("total")).font(.ui(29, .semibold)).foregroundStyle(Theme.accent).minimumScaleFactor(0.6).lineLimit(1)
                pair(tr("Input", "Вход"), r.total.amount("input"))
                pair(tr("Output", "Выход"), r.total.amount("output"))
                if let service = r.service {
                    pair(tr("Of which service work", "Из них служебные"), service.amount("total"))
                }
                DisclosureGroup(tr("Cache, reasoning and cost", "Кэш, рассуждения и стоимость"), isExpanded: $details) {
                    VStack(spacing: 7) {
                        pair(tr("Cache read", "Чтение кэша"), r.total.amount("read"))
                        pair(tr("Cache write", "Запись кэша"), r.total.amount("write"))
                        pair(tr("Reasoning", "Рассуждения"), r.total.amount("reason"))
                        pair(tr("Claude at API rates", "Claude по ценам API"), r.total.amount("estimate"))
                        pair(tr("OpenRouter reports", "По данным OpenRouter"), r.total.amount("usd"))
                    }.padding(.top, 8)
                }.tint(Theme.accent)
                if r.total.known["total"] != r.total.n {
                    Text(tr("Some calls have no token counts.", "Для части вызовов нет числа токенов.")).foregroundStyle(Theme.attention)
                }
            }
        }.frame(maxWidth: .infinity, alignment: .leading).padding(16).background(Theme.surface, in: RoundedRectangle(cornerRadius: 17))
    }

    private func pair(_ name: String, _ value: String) -> some View {
        HStack {
            Text(name).foregroundStyle(Theme.muted)
            Spacer()
            Text(value).monospacedDigit()
        }
    }

    @ViewBuilder private func breakdown(_ r: UsageReport) -> some View {
        Menu {
            ForEach(axes, id: \.self) { key in
                Button(heading(key)) {
                    if key != axis || filters[key] != nil { reset(); filters[key] = nil; axis = key }
                }
            }
        } label: {
            HStack {
                Text(heading(axis)).font(.ui(17, .semibold))
                Image(systemName: "chevron.down").font(.ui(12, .bold))
                Spacer()
                Text(tr("Tokens", "Токены")).font(.ui(12)).foregroundStyle(Theme.muted)
            }.foregroundStyle(Theme.accent).padding(.vertical, 4)
        }
        ForEach(r.rows, id: \.name) { row in
            Button {
                if let next = axes.first(where: { $0 != axis && filters[$0] == nil }) {
                    reset()
                    filters[axis] = row.name
                    axis = next
                }
            } label: {
                VStack(alignment: .leading, spacing: 6) {
                    HStack {
                        Text(label(axis, row.name)).multilineTextAlignment(.leading)
                        Spacer()
                        Text(row.amount("total")).font(.ui(14, .semibold)).layoutPriority(1)
                    }
                    if let total = row.values["total"], let all = r.total.values["total"], all > 0 {
                        GeometryReader { g in
                            Capsule().fill(Theme.violet).frame(width: g.size.width * min(1, total / all))
                        }.frame(height: 4).background(Theme.raised, in: Capsule())
                    }
                    if axis == "task", let title = store.allTasks.first(where: { $0.todo.key == row.name })?.todo.title {
                        Text(title).font(.ui(12)).foregroundStyle(Theme.muted).lineLimit(2)
                    }
                }.padding(.vertical, 3).contentShape(Rectangle())
            }.buttonStyle(.plain).accessibilityIdentifier("usage.row." + row.name)
        }
        if r.more {
            Button(tr("More", "Ещё")) { offset = r.rows.count }.tint(Theme.accent)
        }
    }

    private func windows(_ list: [UsageReport.Window]) -> some View {
        DisclosureGroup(tr("Subscription limits", "Лимиты подписок"), isExpanded: $limits) {
            VStack(alignment: .leading, spacing: 10) {
                Text(tr("Latest readings across the account, including other apps. Shared limits cannot be divided among models or tasks.", "Последние данные по аккаунту, включая другие приложения. Общий лимит нельзя точно разделить между моделями или задачами."))
                if list.isEmpty { Text(tr("No readings", "Нет данных")) }
                ForEach(list.indices, id: \.self) { i in
                    let w = list[i]
                    let name = [label("pool", w.pool), w.plan, w.group].compactMap { $0 }.joined(separator: " · ")
                    let duration = [300: tr("5 hours", "5 часов"), 1440: tr("Day", "День"), 10080: tr("Week", "Неделя"), 43200: tr("Month", "Месяц")][w.minutes ?? 0]
                    VStack(alignment: .leading, spacing: 3) {
                        Text(name).foregroundStyle(Theme.text)
                        pair(duration ?? "—", w.used.formatted(.percent.precision(.fractionLength(0...2))))
                        if let first = w.first, let at = w.firstAt, first != w.used {
                            Text(tr("First reading ", "Первый замер ") + date(at) + " · " + first.formatted(.percent.precision(.fractionLength(0...2)))).font(.ui(12))
                        }
                        Text(date(w.at) + (w.resets.map { tr(" · resets ", " · сброс ") + date($0) } ?? "")).font(.ui(12))
                    }
                }
            }.foregroundStyle(Theme.muted).padding(.top, 10)
        }.tint(Theme.accent).padding(14).background(Theme.surface, in: RoundedRectangle(cornerRadius: 15))
    }

    private var explanation: some View {
        Text(tr("Tap a row to filter. Cache is part of input, reasoning is part of output. ≥ marks a partial sum and — means unknown. Claude reports an estimate. Codex, Go and Antigravity do not report charges. Task events include silent replies. Shared sessions are counted once. Interrupted calls can be incomplete.",
                "Нажмите строку, чтобы отобрать данные. Кэш входит во вход, рассуждения — в выход. ≥ означает неполную сумму, прочерк — нет данных. У Claude указана оценка. Codex, Go и Antigravity не сообщают списания. События задач включают ответы SILENT. Общие сессии учтены один раз. Прерванные вызовы могут быть учтены частично."))
            .font(.ui(12)).foregroundStyle(Theme.muted)
    }
}
