import SwiftUI

struct UsageReport: Decodable {
    struct Row: Decodable {
        let name: String
        let n: Int
        let values: [String: Double]
        let known: [String: Int]

        func isPartial(_ key: String) -> Bool {
            key != "estimate" && key != "usd" && known[key] != n
        }

        func compact(_ key: String) -> String {
            guard let x = values[key] else { return "—" }
            let prefix = isPartial(key) ? "≥ " : ""
            if key == "usd" || key == "estimate" { return prefix + UsageFormat.usd(x) }
            return prefix + UsageFormat.compact(x)
        }

        func exact(_ key: String) -> String {
            guard let x = values[key] else { return "—" }
            let prefix = isPartial(key) ? "≥ " : ""
            if key == "usd" || key == "estimate" { return prefix + UsageFormat.usd(x) }
            return prefix + UsageFormat.exact(x)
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

enum UsageFormat {
    private static func decimal(_ value: Double) -> String {
        var s = String(format: "%.1f", value)
        if s.hasSuffix(".0") { s.removeLast(2) }
        return tr(s, s.replacingOccurrences(of: ".", with: ","))
    }

    /// Compact token count: 850, 1.2K, 317K, 1.2M, 125M, 1.2B.
    static func compact(_ x: Double) -> String {
        let n = max(0, x)
        if n < 1_000 { return "\(Int(n.rounded()))" }
        if n < 9_950 { return decimal(n / 1_000) + "K" }
        if n < 999_500 { return "\(Int((n / 1_000).rounded()))K" }
        if n < 99_950_000 { return decimal(n / 1_000_000) + "M" }
        if n < 999_500_000 { return "\(Int((n / 1_000_000).rounded()))M" }
        return decimal(n / 1_000_000_000) + "B"
    }

    /// Exact integer grouped with narrow no-break spaces, never dots.
    static func exact(_ x: Double) -> String {
        let digits = String(Int(max(0, x).rounded()))
        guard digits.count > 3 else { return digits }
        var out = ""
        let rem = digits.count % 3
        for (i, ch) in digits.enumerated() {
            if i > 0 && (i - rem) % 3 == 0 { out.append("\u{202F}") }
            out.append(ch)
        }
        return out
    }

    static func usd(_ x: Double) -> String {
        if x == 0 { return "$0.00" }
        if x < 0.0001 { return "< $0.0001" }
        return x < 0.01 ? String(format: "$%.4f", x) : String(format: "$%.2f", x)
    }

    static func share(_ part: Double, of total: Double) -> String {
        guard total > 0, part > 0 else { return "0%" }
        let p = part / total * 100
        return p < 1 ? "<1%" : "\(Int(p.rounded()))%"
    }

    static func percent(_ fraction: Double) -> String {
        let p = max(0, fraction) * 100
        if p > 0 && p < 1 { return "<1%" }
        return "\(Int(p.rounded()))%"
    }
}

/// Standalone screen when opened from the main list.
struct UsageScreen: View {
    var body: some View {
        UsageView()
            .navigationTitle(tr("Token usage", "Расход токенов"))
            .navigationBarTitleDisplayMode(.inline)
    }
}

/// Panel presentation from AgentsSheet or SettingsSheet.
struct UsageSheet: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(tr("Token usage", "Расход токенов"))
                .font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                .besideCross()
                .padding(.horizontal, 16).padding(.top, 24)
            UsageView()
        }
        .background(Theme.ground)
        .panelLook(ground: Theme.ground)
    }
}

struct UsageView: View {
    @Environment(AppStore.self) private var store
    @State private var days = 7
    @State private var axis = "pool"
    @State private var filters: [String: String] = [:]
    @State private var filterOrder: [String] = []
    @State private var report: UsageReport?
    @State private var problem: String?
    @State private var offset = 0

    static let axes = ["pool", "model", "project", "task", "chat", "purpose"]

    static func heading(_ key: String) -> String {
        switch key {
        case "model": tr("Models", "Модели")
        case "project": tr("Projects", "Проекты")
        case "task": tr("Tasks", "Задачи")
        case "chat": tr("Chats", "Чаты")
        case "purpose": tr("Purpose", "Назначение")
        default: tr("Subscriptions", "Подписки")
        }
    }

    static func label(_ key: String, _ value: String, store: AppStore) -> String {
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
            if let taskKey = store.allTasks.first(where: { $0.todo.room == value })?.todo.key { return "◆ " + taskKey }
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

    private func drillDown(_ rowName: String, scroll: ScrollViewProxy) {
        guard let next = Self.axes.first(where: { $0 != axis && filters[$0] == nil }) else { return }
        Haptics.tap()
        reset()
        filters[axis] = rowName
        filterOrder.append(axis)
        axis = next
        withAnimation(.snappy(duration: 0.25)) { scroll.scrollTo("usage.top", anchor: .top) }
    }

    private func removeFilter(_ key: String) {
        Haptics.tap()
        reset()
        filters[key] = nil
        filterOrder.removeAll { $0 == key }
        axis = key
    }

    private func clearFilters() {
        Haptics.tap()
        reset()
        filters.removeAll()
        filterOrder.removeAll()
        axis = "pool"
    }

    var body: some View {
        ScrollViewReader { scroll in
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
                    .id("usage.top")

                    if !filterOrder.isEmpty {
                        UsageFilterBar(order: filterOrder, filters: filters, remove: removeFilter, clear: clearFilters)
                    }

                    if let problem {
                        Text(problem).font(.ui(14)).foregroundStyle(Theme.attention).padding(.horizontal, 4)
                    }

                    if let report {
                        if report.since > 0 {
                            Text(tr("Recorded since ", "Учёт с ") + UsageDates.short(report.since / 1000))
                                .font(.ui(13)).foregroundStyle(Theme.muted)
                                .padding(.horizontal, 4)
                        }
                        if report.gap {
                            Text(tr("Some records are missing", "Часть записей потеряна"))
                                .font(.ui(13)).foregroundStyle(Theme.attention)
                                .padding(.horizontal, 4)
                        }
                        UsageSummaryCard(report: report)
                        if report.total.n > 0 {
                            UsageBreakdownSection(
                                report: report,
                                axis: axis,
                                filters: filters,
                                selectAxis: { key in
                                    guard key != axis else { return }
                                    Haptics.tap()
                                    reset()
                                    axis = key
                                },
                                drillDown: { drillDown($0, scroll: scroll) },
                                loadMore: {
                                    Haptics.tap()
                                    offset = report.rows.count
                                }
                            )
                        }
                        if filters.isEmpty, !report.limits.isEmpty {
                            UsageLimitsCard(limits: report.limits)
                        }
                    } else if problem == nil {
                        ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
                    }
                }
                .font(.ui(14)).foregroundStyle(Theme.text)
                .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 32).readable()
            }
            .background(Theme.ground)
            .task(id: query) { await load() }
            .onChange(of: store.connection == .online) { _, online in
                if online { Task { await load() } }
            }
            .refreshable { await load() }
        }
    }
}

private enum UsageDates {
    static func short(_ seconds: Double) -> String {
        Language.shared.dates("dMMMHHmm").string(from: Date(timeIntervalSince1970: seconds))
    }
}

// MARK: Active filters

private struct UsageFilterBar: View {
    @Environment(AppStore.self) private var store
    let order: [String]
    let filters: [String: String]
    let remove: (String) -> Void
    let clear: () -> Void

    var body: some View {
        ScrollView(.horizontal) {
            HStack(spacing: 8) {
                ForEach(order, id: \.self) { key in
                    if let val = filters[key] {
                        Button { remove(key) } label: {
                            HStack(spacing: 6) {
                                Text(UsageView.label(key, val, store: store))
                                    .font(.ui(13.5, .medium)).foregroundStyle(Theme.violet).lineLimit(1)
                                Image(systemName: "xmark").font(.ui(10, .bold)).foregroundStyle(Theme.violet.opacity(0.8))
                            }
                            .padding(.horizontal, 12).frame(height: 32)
                            .background(Theme.violet.opacity(0.16), in: .capsule)
                            .contentShape(Capsule())
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("usage.filter." + key)
                    }
                }
                if order.count > 1 {
                    Button(action: clear) {
                        Text(tr("Reset", "Сбросить"))
                            .font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                            .padding(.horizontal, 10).frame(height: 32)
                            .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("usage.filter.reset")
                }
            }
            .padding(.horizontal, 16)
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.always, axes: .horizontal)
        .padding(.horizontal, -16)
    }
}

// MARK: Summary card

private struct UsageSummaryCard: View {
    let report: UsageReport
    @State private var details = false

    private struct Slice: Identifiable {
        let id: String
        let name: String
        let value: Double
        let color: Color
    }

    private var slices: [Slice] {
        let v = report.total.values
        let input = max(0, v["input"] ?? 0)
        let output = max(0, v["output"] ?? 0)
        let cache = min(input, max(0, (v["read"] ?? 0) + (v["write"] ?? 0)))
        let fresh = max(0, input - cache)
        var out: [Slice] = []
        if fresh > 0 {
            out.append(Slice(id: "input", name: cache > 0 ? tr("New input", "Новый вход") : tr("Input", "Вход"), value: fresh, color: Theme.violet))
        }
        if cache > 0 {
            out.append(Slice(id: "cache", name: tr("Cache", "Кэш"), value: cache, color: Theme.link))
        }
        if output > 0 {
            out.append(Slice(id: "output", name: tr("Output", "Выход"), value: output, color: Theme.accent))
        }
        return out
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            if report.total.n == 0 {
                Text(tr("No data for this period", "За этот период данных нет"))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
            } else {
                HStack(alignment: .firstTextBaseline, spacing: 7) {
                    Text(report.total.compact("total"))
                        .font(.ui(32, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                        .minimumScaleFactor(0.6).lineLimit(1)
                    Text(tr("tokens", "токенов"))
                        .font(.ui(16, .medium)).foregroundStyle(Theme.muted)
                }

                let parts = slices
                let sum = max(1, parts.reduce(0) { $0 + $1.value })
                if !parts.isEmpty {
                    GeometryReader { g in
                        let room = g.size.width - 2 * CGFloat(parts.count - 1)
                        let widths = parts.map { max(4, room * $0.value / sum) }
                        let over = widths.reduce(0, +) - room, top = widths.max() ?? 0
                        HStack(spacing: 2) {
                            ForEach(Array(parts.enumerated()), id: \.element.id) { i, x in
                                RoundedRectangle(cornerRadius: 3).fill(x.color)
                                    .frame(width: max(0, widths[i] == top ? top - over : widths[i]))
                            }
                        }
                    }
                    .frame(height: 12)
                    .accessibilityHidden(true)

                    VStack(spacing: 8) {
                        ForEach(parts) { x in
                            HStack(spacing: 9) {
                                RoundedRectangle(cornerRadius: 3).fill(x.color).frame(width: 10, height: 10)
                                Text(x.name).foregroundStyle(Theme.text)
                                Spacer(minLength: 8)
                                Text(UsageFormat.compact(x.value)).monospacedDigit().foregroundStyle(Theme.muted)
                                Text(UsageFormat.share(x.value, of: sum)).fontWeight(.semibold).monospacedDigit().foregroundStyle(Theme.text)
                                    .lineLimit(1).fixedSize()
                                    .frame(minWidth: 44, alignment: .trailing)
                            }
                            .font(.ui(14.5)).lineLimit(1)
                            .accessibilityElement(children: .combine)
                        }
                    }
                }

                if let service = report.service, let sv = service.values["total"], sv > 0 {
                    Theme.line.frame(height: 1)
                    HStack(spacing: 8) {
                        Text(tr("Of which service calls", "Из них служебные")).foregroundStyle(Theme.muted)
                        Spacer(minLength: 8)
                        Text(service.compact("total")).monospacedDigit().foregroundStyle(Theme.muted)
                        if let all = report.total.values["total"], all > 0 {
                            Text(UsageFormat.share(sv, of: all)).fontWeight(.semibold).monospacedDigit().foregroundStyle(Theme.text)
                                .lineLimit(1).fixedSize()
                                .frame(minWidth: 44, alignment: .trailing)
                        }
                    }
                    .font(.ui(14)).lineLimit(1)
                }

                if report.total.known["total"] != report.total.n {
                    Text(tr("Some calls have no token counts", "Для части вызовов нет числа токенов"))
                        .font(.ui(13)).foregroundStyle(Theme.attention)
                }

                Theme.line.frame(height: 1)
                DisclosureGroup(tr("Details", "Подробнее"), isExpanded: $details) {
                    detailsRows.padding(.top, 10)
                }
                .font(.ui(14, .medium)).tint(Theme.muted)
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private var detailsRows: some View {
        let v = report.total.values
        return VStack(spacing: 8) {
            detailRow(tr("Exact total", "Точно всего"), report.total.exact("total"))
            if (v["read"] ?? 0) > 0 {
                detailRow(tr("Cache read", "Чтение кэша"), report.total.exact("read"))
            }
            if (v["write"] ?? 0) > 0 {
                detailRow(tr("Cache write", "Запись кэша"), report.total.exact("write"))
            }
            if (v["reason"] ?? 0) > 0 {
                detailRow(tr("Reasoning", "Рассуждения"), report.total.exact("reason"))
            }
            if (v["estimate"] ?? 0) > 0 {
                detailRow(tr("Claude at API rates", "Claude по ценам API"), report.total.exact("estimate"))
            }
            if (v["usd"] ?? 0) > 0 {
                detailRow(tr("OpenRouter", "OpenRouter"), report.total.exact("usd"))
            }
            detailRow(tr("Calls", "Вызовов"), UsageFormat.exact(Double(report.total.n)))
        }
        .font(.ui(13.5))
    }

    private func detailRow(_ name: String, _ value: String) -> some View {
        HStack(spacing: 8) {
            Text(name).foregroundStyle(Theme.muted)
            Spacer(minLength: 8)
            Text(value).monospacedDigit().foregroundStyle(Theme.text)
        }
        .lineLimit(1)
    }
}

// MARK: Breakdown section

private struct UsageBreakdownSection: View {
    @Environment(AppStore.self) private var store
    let report: UsageReport
    let axis: String
    let filters: [String: String]
    let selectAxis: (String) -> Void
    let drillDown: (String) -> Void
    let loadMore: () -> Void

    private var availableAxes: [String] {
        UsageView.axes.filter { filters[$0] == nil }
    }

    private var canDrillDown: Bool {
        UsageView.axes.contains { $0 != axis && filters[$0] == nil }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            ScrollView(.horizontal) {
                HStack(spacing: 8) {
                    ForEach(availableAxes, id: \.self) { key in
                        let on = key == axis
                        Button { selectAxis(key) } label: {
                            Text(UsageView.heading(key))
                                .font(.ui(14, on ? .semibold : .medium))
                                .foregroundStyle(on ? Theme.text : Theme.muted)
                                .lineLimit(1)
                                .padding(.horizontal, 13).frame(height: 36)
                                .background(on ? Color.white.opacity(0.16) : Theme.raised, in: .capsule)
                                .contentShape(Capsule())
                        }
                        .buttonStyle(.plain)
                        .accessibilityAddTraits(on ? .isSelected : [])
                        .accessibilityIdentifier("usage.axis." + key)
                    }
                }
                .padding(.horizontal, 16)
            }
            .scrollIndicators(.hidden)
            .scrollBounceBehavior(.always, axes: .horizontal)
            .padding(.horizontal, -16)

            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .firstTextBaseline) {
                    Text(UsageView.heading(axis)).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    Text(tr("Tokens", "Токены")).font(.ui(13)).foregroundStyle(Theme.muted)
                }
                .padding(.horizontal, 16).padding(.top, 14).padding(.bottom, 10)

                let all = report.total.values["total"] ?? 0
                ForEach(Array(report.rows.enumerated()), id: \.element.name) { i, row in
                    if i > 0 { Theme.line.frame(height: 1).padding(.leading, 16) }
                    rowView(row, all: all)
                }

                if report.more {
                    Theme.line.frame(height: 1).padding(.leading, 16)
                    Button(action: loadMore) {
                        Text(tr("Show more", "Показать ещё"))
                            .font(.ui(14, .medium)).foregroundStyle(Theme.link)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 16).frame(height: 44)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            }
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    private func rowView(_ row: UsageReport.Row, all: Double) -> some View {
        let total = row.values["total"] ?? 0
        let frac = all > 0 ? min(1, max(0, total / all)) : 0
        let title = UsageView.label(axis, row.name, store: store)
        let taskTitle = axis == "task" ? store.allTasks.first(where: { $0.todo.key == row.name })?.todo.title : nil

        return Button {
            if canDrillDown { drillDown(row.name) }
        } label: {
            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 8) {
                    Text(title)
                        .font(.ui(14.5, .medium))
                        .foregroundStyle(axis == "project" ? Theme.violet : Theme.text)
                        .multilineTextAlignment(.leading)
                        .lineLimit(2)
                    Spacer(minLength: 8)
                    Text(row.compact("total"))
                        .font(.ui(14.5, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                        .layoutPriority(1)
                    if all > 0 {
                        Text(UsageFormat.share(total, of: all))
                            .font(.ui(13).monospacedDigit()).foregroundStyle(Theme.muted)
                            .lineLimit(1).fixedSize()
                            .frame(minWidth: 42, alignment: .trailing)
                    }
                    if canDrillDown {
                        Image(systemName: "chevron.right")
                            .font(.ui(11, .semibold)).foregroundStyle(Theme.faint)
                    }
                }
                if let taskTitle, !taskTitle.isEmpty {
                    Text(taskTitle).font(.ui(12.5)).foregroundStyle(Theme.muted).lineLimit(2)
                }
                GeometryReader { g in
                    ZStack(alignment: .leading) {
                        Capsule().fill(Theme.text.opacity(0.07))
                        Capsule().fill(axis == "project" ? Theme.violet : Theme.accent.opacity(0.75))
                            .frame(width: frac > 0 ? max(4, g.size.width * frac) : 0)
                    }
                }
                .frame(height: 4)
            }
            .padding(.horizontal, 16).padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(!canDrillDown)
        .accessibilityIdentifier("usage.row." + row.name)
    }
}

// MARK: Subscription limits card

private struct UsageLimitsCard: View {
    @Environment(AppStore.self) private var store
    let limits: [UsageReport.Window]

    private struct PoolGroup: Identifiable {
        let id: String
        let title: String
        let plan: String?
        let windows: [UsageReport.Window]
    }

    private var groups: [PoolGroup] {
        var order: [String] = []
        var byPool: [String: [UsageReport.Window]] = [:]
        for w in limits {
            if byPool[w.pool] == nil { order.append(w.pool) }
            byPool[w.pool, default: []].append(w)
        }
        return order.map { pool in
            let ws = byPool[pool] ?? []
            return PoolGroup(id: pool, title: UsageView.label("pool", pool, store: store), plan: ws.compactMap(\.plan).first(where: { !$0.isEmpty }), windows: ws)
        }
    }

    private func windowTitle(_ w: UsageReport.Window) -> String {
        let duration: String? = switch w.minutes {
        case 300: tr("5 hours", "5 часов")
        case 1440: tr("Day", "День")
        case 10080: tr("Week", "Неделя")
        case 43200: tr("Month", "Месяц")
        default: nil
        }
        let parts = [duration, w.group].compactMap { $0 }.filter { !$0.isEmpty }
        return parts.isEmpty ? tr("Limit", "Лимит") : parts.joined(separator: " · ")
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(tr("Subscription limits", "Лимиты подписок"))
                .font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)

            ForEach(Array(groups.enumerated()), id: \.element.id) { gi, group in
                if gi > 0 { Theme.line.frame(height: 1) }
                VStack(alignment: .leading, spacing: 12) {
                    HStack(alignment: .firstTextBaseline, spacing: 6) {
                        Text(group.title).font(.ui(14.5, .semibold)).foregroundStyle(Theme.text)
                        if let plan = group.plan {
                            Text(plan.prefix(1).uppercased() + plan.dropFirst())
                                .font(.ui(13)).foregroundStyle(Theme.muted)
                        }
                    }
                    ForEach(Array(group.windows.enumerated()), id: \.offset) { _, w in
                        windowMeter(w)
                    }
                }
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityIdentifier("usage.limits")
    }

    private func windowMeter(_ w: UsageReport.Window) -> some View {
        let isShort = (w.minutes ?? 0) <= 300
        let tint = isShort || w.used >= 0.8 ? LimitRing.limitColor(w.used) : Theme.accent
        let f = min(1, max(0, w.used))
        let note: String = {
            var parts: [String] = []
            if let resets = w.resets {
                parts.append(tr("Resets ", "Сброс ") + UsageDates.short(resets))
            }
            if let first = w.first, first != w.used {
                let delta = w.used - first
                let sign = delta > 0 ? "+" : ""
                parts.append("\(sign)\(UsageFormat.percent(abs(delta)))" + (w.firstAt.map { tr(" since ", " с ") + UsageDates.short($0) } ?? ""))
            }
            return parts.joined(separator: " · ")
        }()

        return VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text(windowTitle(w)).font(.ui(14)).foregroundStyle(Theme.muted)
                Spacer(minLength: 8)
                Text(UsageFormat.percent(w.used))
                    .font(.ui(14, .semibold).monospacedDigit())
                    .foregroundStyle(tint == Theme.accent ? Theme.text : tint)
            }
            GeometryReader { g in
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.text.opacity(0.07))
                    Capsule().fill(tint).frame(width: f > 0 ? max(6, g.size.width * f) : 0)
                }
            }
            .frame(height: 6)
            if !note.isEmpty {
                Text(note).font(.ui(12)).foregroundStyle(Theme.muted)
            }
        }
    }
}
