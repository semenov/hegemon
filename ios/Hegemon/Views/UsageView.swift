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
        let resets: Double?
        let minutes: Int?
        /// The computer's forecast (backend/forecast.go). None from a server before it.
        let state: String?
        let ends, lately: Double?
        let slower: Bool?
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

    private static var thousand: String { tr("K", "\u{00A0}тыс.") }
    private static var million: String { tr("M", "\u{00A0}млн") }
    private static var billion: String { tr("B", "\u{00A0}млрд") }

    /// Compact token count: 850, 1.2K, 317K, 1.2M, 125M, 1.2B.
    static func compact(_ x: Double) -> String {
        let n = max(0, x)
        if n < 1_000 { return "\(Int(n.rounded()))" }
        if n < 9_950 { return decimal(n / 1_000) + thousand }
        if n < 999_500 { return "\(Int((n / 1_000).rounded()))" + thousand }
        if n < 99_950_000 { return decimal(n / 1_000_000) + million }
        if n < 999_500_000 { return "\(Int((n / 1_000_000).rounded()))" + million }
        return decimal(n / 1_000_000_000) + billion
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
            .navigationTitle(UsageView.title)
            .navigationBarTitleDisplayMode(.inline)
    }
}

/// Panel presentation from AgentsSheet or SettingsSheet.
struct UsageSheet: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(UsageView.title)
                .font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                .besideCross()
                .padding(.horizontal, 16).padding(.top, 24)
            UsageView()
        }
        .background(Theme.ground)
        .panelLook(ground: Theme.ground)
    }
}

/// Two questions, in this order: will the limits last, and what they go on. All the rest is a tap deeper, in UsageDetail
/// (the user, Dec 30: the filters, six tabs and rows that jumped to another tab were too much).
struct UsageView: View {
    @Environment(AppStore.self) private var store
    @State private var days = 7
    @State private var axis = "project"
    @State private var report: UsageReport?
    @State private var problem: String?
    @State private var detail: UsageDetail.Of?

    static var title: String { tr("Usage and limits", "Расход и лимиты") }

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

    static func period(_ days: Int) -> String {
        switch days {
        case 1: tr("Today", "Сегодня")
        case 7: tr("7 days", "7 дней")
        case 30: tr("30 days", "30 дней")
        default: tr("All time", "Всё время")
        }
    }

    static func query(_ axis: String, days: Int, of: UsageDetail.Of? = nil, offset: Int = 0) -> [String: String] {
        var q = ["by": axis, "days": String(days), "offset": String(offset), "tz": TimeZone.current.identifier]
        if let of, !of.axis.isEmpty { q[of.axis] = of.name }
        return q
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
        case "model":
            let known = store.models.first(where: { $0.resolvedModel == value || $0.value.hasSuffix(":" + value) || $0.levels?.contains { $0.model?.hasSuffix(":" + value) == true } == true })
            return (known?.value == "default" ? known?.note : known?.displayName) ?? value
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

    private struct Shown: Equatable { let days: Int; let axis: String }

    private func load() async {
        let asked = Shown(days: days, axis: axis)
        problem = nil
        do {
            let page = try await store.loadUsage(Self.query(axis, days: days))
            guard !Task.isCancelled, asked == Shown(days: days, axis: axis) else { return }
            report = page
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    /// The limits as they are now: some are measured only every few hours by themselves.
    private func measure() async {
        await store.refreshAgents()
        guard !Task.isCancelled else { return }
        await load()
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                if let problem {
                    Text(problem).font(.ui(14)).foregroundStyle(Theme.attention).padding(.horizontal, 4)
                }
                if let report {
                    if !report.limits.isEmpty {
                        UsageLimits(limits: report.limits) { detail = .init(axis: "pool", name: $0) }
                    }
                    UsageSpent(report: report, days: $days, axis: $axis) { detail = $0 }
                } else if problem == nil {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
                }
            }
            .font(.ui(14)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 32).readable()
        }
        .background(Theme.ground)
        .task(id: Shown(days: days, axis: axis)) { await load() }
        .task { await measure() }
        .onChange(of: store.connection == .online) { _, online in
            if online { Task { await load() } }
        }
        .refreshable { await measure() }
        .panel(item: $detail, height: 720) { UsageDetail(of: $0, days: days).environment(store) }
    }
}

// MARK: The limits

/// What the computer's forecast says, in words.
enum UsageForecast {
    typealias Window = UsageReport.Window

    static func name(_ w: Window) -> String {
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

    static func isUnused(_ w: Window) -> Bool { w.state == "unused" || w.state == "over" || w.state == nil && w.used <= 0 }

    /// How much it asks to be looked at: 4 used up, 3 ends too early, 2 may end, 1 is close.
    static func trouble(_ w: Window) -> Int {
        switch w.state {
        case "full": 4
        case "short": w.slower == true ? 2 : 3
        case "tight": w.lately == nil ? 1 : 2
        default: w.lately == nil ? 0 : 2
        }
    }

    static func color(_ w: Window) -> Color {
        switch trouble(w) {
        case 3...: Theme.attention
        case 1, 2: Theme.yellow
        default: Theme.accent
        }
    }

    /// "at 23:45" today, "Jan 2, 08:00" otherwise.
    static func time(_ seconds: Double) -> String {
        let d = Date(timeIntervalSince1970: seconds)
        return Language.shared.dates(Calendar.current.isDateInToday(d) ? "HHmm" : "dMMMHHmm").string(from: d)
    }

    private static func span(_ seconds: Double) -> String {
        let minutes = Int((seconds / 60).rounded()), hours = Int((seconds / 3600).rounded())
        if minutes < 60 { return tr("\(minutes) min", "\(minutes) мин") }
        if hours < 48 { return tr("\(hours) h", "\(hours) ч") }
        return tr("\(Int((seconds / 86400).rounded())) days", many(Int((seconds / 86400).rounded()), "день", "дня", "дней"))
    }

    private static func end(_ at: Double, _ resets: Double) -> String {
        if at < Date().timeIntervalSince1970 + 60 { return tr("Runs out any minute", "Вот-вот закончится") }
        // To the hour, or ten minutes when it's soon: it isn't known better.
        let step: Double = at - Date().timeIntervalSince1970 < 5 * 3600 ? 600 : 3600, about = (at / step).rounded() * step
        return tr("Runs out around \(time(about)), \(span(resets - at)) before it resets", "Закончится около \(time(about)), за \(span(resets - at)) до сброса")
    }

    static func words(_ w: Window) -> String {
        let resets = w.resets ?? 0, at = resets > 0 ? time(resets) : ""
        let last: String? = w.lately.map { ($0 / 3600).rounded() * 3600 }.map { tr("At the pace of the last day it runs out around \(time($0))", "В темпе последних суток закончится около \(time($0))") }
        switch w.state {
        case "full": return at.isEmpty ? tr("Used up", "Закончился") : tr("Used up, resets \(at)", "Закончился, сброс \(at)")
        case "short":
            let s = end(w.ends ?? resets, resets)
            return w.slower == true ? s + tr(". At the pace of the last day it lasts", ". В темпе последних суток хватит") : s
        case "tight": return last ?? tr("Just about lasts until it resets \(at)", "Хватит впритык до сброса \(at)")
        case "lasts": return last ?? tr("Lasts until it resets \(at)", "Хватит до сброса \(at)")
        case "unused": return tr("Not being used", "Не тратится")
        case "early": return tr("Too early to say, resets \(at)", "Рано судить, сброс \(at)")
        case "stale": return tr("Measured \(time(w.at)), too old for a forecast", "Замер \(time(w.at)), для прогноза устарел")
        case "over": return tr("Has reset, not measured since", "Сбросился, нового замера нет")
        default: return at.isEmpty ? "" : tr("Resets \(at)", "Сброс \(at)")
        }
    }

    struct Pool: Identifiable {
        let id: String
        let windows: [Window]

        /// The one to show: with the most trouble, else the longest that's being spent.
        var main: Window {
            windows.max { a, b in
                let x = [trouble(a), isUnused(a) ? 0 : 1, a.minutes ?? 0], y = [trouble(b), isUnused(b) ? 0 : 1, b.minutes ?? 0]
                return x.lexicographicallyPrecedes(y)
            }!
        }
        var isIdle: Bool { windows.allSatisfy(isUnused) }
    }

    static func pools(_ limits: [Window]) -> [Pool] {
        let all = Dictionary(grouping: limits, by: \.pool).map { Pool(id: $0.key, windows: $0.value) }
        return all.sorted { a, b in
            let x = trouble(a.main), y = trouble(b.main)
            if x != y { return x > y }
            if a.isIdle != b.isIdle { return b.isIdle }
            return a.id < b.id
        }
    }

    static func verdict(_ pools: [Pool], _ name: (String) -> String) -> (String, Color) {
        func names(_ level: ClosedRange<Int>) -> String { pools.filter { level.contains(trouble($0.main)) }.map { name($0.id) }.joined(separator: ", ") }
        let full = names(4...4), short = names(3...3), may = names(1...2)
        if !full.isEmpty { return (tr("Used up: \(full)", "Лимит закончился: \(full)"), Theme.attention) }
        if !short.isEmpty { return (tr("Won't last until the reset: \(short)", "Не хватит до сброса: \(short)"), Theme.attention) }
        if !may.isEmpty { return (tr("May not last until the reset: \(may)", "Может не хватить до сброса: \(may)"), Theme.yellow) }
        let known = pools.filter { $0.main.state == "lasts" }
        if known.isEmpty { return (tr("Limits", "Лимиты"), Theme.text) }
        return (tr("The limits will last", "Лимитов хватит"), Theme.text)
    }
}

private struct UsageMeter: View {
    let value: Double
    let color: Color
    var height: CGFloat = 6

    var body: some View {
        GeometryReader { g in
            ZStack(alignment: .leading) {
                Capsule().fill(Theme.text.opacity(0.08))
                Capsule().fill(color).frame(width: value > 0 ? max(height, g.size.width * min(1, value)) : 0)
            }
        }
        .frame(height: height)
        .accessibilityHidden(true)
    }
}

private extension View {
    func usageCard() -> some View {
        frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }
}

/// A line for each subscription: the window that decides, and what will come of it.
private struct UsageLimits: View {
    @Environment(AppStore.self) private var store
    let limits: [UsageReport.Window]
    let open: (String) -> Void

    var body: some View {
        let pools = UsageForecast.pools(limits)
        let verdict = UsageForecast.verdict(pools) { UsageView.label("pool", $0, store: store) }
        VStack(alignment: .leading, spacing: 12) {
            Text(verdict.0).font(.ui(19, .semibold)).foregroundStyle(verdict.1)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 4)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("usage.verdict")
            VStack(spacing: 0) {
                ForEach(Array(pools.enumerated()), id: \.element.id) { i, pool in
                    if i > 0 { Theme.line.frame(height: 1).padding(.leading, 16) }
                    Button { Haptics.tap(); open(pool.id) } label: { row(pool) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("usage.limit." + pool.id)
                }
            }
            .usageCard()
        }
    }

    private func row(_ pool: UsageForecast.Pool) -> some View {
        let w = pool.main, color = UsageForecast.color(w)
        return VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                Text(UsageView.label("pool", pool.id, store: store)).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                if pool.isIdle {
                    Text(UsageForecast.words(w)).foregroundStyle(Theme.muted)
                } else {
                    Text(UsageForecast.name(w)).foregroundStyle(Theme.muted)
                    Text(UsageFormat.percent(w.used)).font(.ui(15.5, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                }
            }
            .lineLimit(1)
            if !pool.isIdle {
                UsageMeter(value: w.used, color: color)
                Text(UsageForecast.words(w)).font(.ui(13.5))
                    .foregroundStyle(UsageForecast.trouble(w) > 0 ? color : Theme.muted)
                    .multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 13)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

// MARK: What they go on

private struct UsageSpent: View {
    let report: UsageReport
    @Binding var days: Int
    @Binding var axis: String
    let open: (UsageDetail.Of) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("What it goes on", "На что уходит")).font(.ui(19, .semibold)).foregroundStyle(Theme.text)
                    .accessibilityAddTraits(.isHeader)
                Spacer(minLength: 8)
                Menu {
                    Picker("", selection: $days) {
                        ForEach([1, 7, 30, 0], id: \.self) { Text(UsageView.period($0)).tag($0) }
                    }
                } label: {
                    HStack(spacing: 4) {
                        Text(UsageView.period(days))
                        Image(systemName: "chevron.down").font(.ui(10, .semibold))
                    }
                    .font(.ui(14, .medium)).foregroundStyle(Theme.accent)
                    .frame(minHeight: 32).contentShape(Rectangle())
                }
                .accessibilityIdentifier("usage.period")
            }
            .padding(.horizontal, 4)
            ChoiceBar(all: ["project", "task", "model"], name: UsageView.heading, id: "usage.axis", picked: axis, fill: Theme.raised) { axis = $0 }
            VStack(spacing: 0) {
                if report.total.n == 0 {
                    Text(tr("Nothing in this time", "За это время ничего")).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity, alignment: .leading).padding(16)
                } else {
                    HStack {
                        Text(tr("Total", "Всего")).foregroundStyle(Theme.muted)
                        Spacer(minLength: 8)
                        Text(report.total.compact("total") + tr(" tokens", " токенов")).monospacedDigit().foregroundStyle(Theme.muted)
                    }
                    .padding(.horizontal, 16).padding(.top, 13).padding(.bottom, 3)
                    UsageRows(axis: axis, query: UsageView.query(axis, days: days), first: report) { open(.init(axis: axis, name: $0)) }
                    Theme.line.frame(height: 1).padding(.leading, 16)
                    Button { Haptics.tap(); open(.init(axis: "", name: "")) } label: {
                        HStack {
                            Text(tr("More details", "Подробнее"))
                            Spacer()
                            Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.faint)
                        }
                        .font(.ui(14.5, .medium)).foregroundStyle(Theme.text)
                        .padding(.horizontal, 16).frame(minHeight: 46).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("usage.details")
                }
            }
            .usageCard()
        }
    }
}

/// The largest five, and all of them when asked.
private struct UsageRows: View {
    @Environment(AppStore.self) private var store
    let axis: String
    let query: [String: String]
    let first: UsageReport
    var open: ((String) -> Void)?
    @State private var all = false
    @State private var further: [UsageReport.Row] = []
    @State private var more: Bool?

    private static let few = 5

    var body: some View {
        let rows = first.rows + further
        let total = first.total.values["total"] ?? 0
        VStack(spacing: 0) {
            ForEach(all ? rows : Array(rows.prefix(Self.few)), id: \.name) { row in
                if let open {
                    Button { Haptics.tap(); open(row.name) } label: { line(row, total) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("usage.row." + row.name)
                } else {
                    line(row, total)
                }
            }
            if !all && rows.count > Self.few || all && (more ?? first.more) {
                Button {
                    Haptics.tap()
                    if all { fetch(rows.count) } else { all = true }
                } label: {
                    Text(all ? tr("Show more", "Показать ещё") : tr("Show all", "Показать все"))
                        .font(.ui(14, .medium)).foregroundStyle(Theme.accent)
                        .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                        .padding(.horizontal, 16).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("usage.all." + axis)
            }
        }
        .padding(.bottom, 4)
        .onChange(of: query) { all = false; further = []; more = nil }
    }

    private func fetch(_ offset: Int) {
        let asked = query
        Task {
            var q = asked
            q["offset"] = String(offset)
            guard let page = try? await store.loadUsage(q), asked == query, offset == first.rows.count + further.count else { return }
            let known = Set((first.rows + further).map(\.name))
            further += page.rows.filter { !known.contains($0.name) }
            more = page.more && !page.rows.isEmpty
        }
    }

    private func line(_ row: UsageReport.Row, _ total: Double) -> some View {
        let x = row.values["total"] ?? 0
        let task = axis == "task" ? store.allTasks.first { $0.todo.key == row.name }?.todo.title : nil
        return VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(task ?? UsageView.label(axis, row.name, store: store))
                    .foregroundStyle(axis == "project" ? Theme.violet : Theme.text)
                    .lineLimit(2).multilineTextAlignment(.leading)
                Spacer(minLength: 8)
                Text(row.compact("total")).foregroundStyle(Theme.muted).layoutPriority(1)
                Text(UsageFormat.share(x, of: total)).fontWeight(.semibold).foregroundStyle(Theme.text)
                    .fixedSize().frame(minWidth: 42, alignment: .trailing)
            }
            .font(.ui(14.5).monospacedDigit())
            UsageMeter(value: total > 0 ? x / total : 0, color: axis == "project" ? Theme.violet : Theme.accent.opacity(0.75), height: 4)
        }
        .padding(.horizontal, 16).padding(.vertical, 9)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

// MARK: A tap deeper

/// One subscription, project, task or model; with an empty axis everything there is.
struct UsageDetail: View {
    struct Of: Identifiable, Equatable {
        let axis, name: String
        var id: String { axis + "/" + name }
    }

    let of: Of
    let days: Int
    @Environment(AppStore.self) private var store
    @State private var parts: [String: UsageReport] = [:]
    @State private var problem: String?

    private var axes: [String] {
        switch of.axis {
        case "pool": ["model", "project"]
        case "project": ["task", "model", "purpose"]
        case "task": ["model", "purpose"]
        case "model": ["project", "task"]
        default: ["pool", "purpose", "chat"]
        }
    }

    private var title: String {
        if of.axis.isEmpty { return tr("Usage in detail", "Расход подробно") }
        if of.axis == "task", let t = store.allTasks.first(where: { $0.todo.key == of.name })?.todo.title { return t }
        return UsageView.label(of.axis, of.name, store: store)
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text(title).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                    .accessibilityIdentifier("usage.detail")
                if let problem { Text(problem).foregroundStyle(Theme.attention) }
                if let any = parts[axes[0]] {
                    if of.axis == "pool" { windows(any.limits.filter { $0.pool == of.name }) }
                    Text(UsageView.period(days)).font(.ui(17, .semibold)).padding(.horizontal, 4).padding(.bottom, -8)
                    if any.total.n == 0 {
                        Text(tr("Nothing went through Hegemon in this time", "Через Hegemon за это время ничего не шло")).foregroundStyle(Theme.muted)
                    } else {
                        UsageSums(report: any, whole: of.axis.isEmpty)
                        ForEach(axes, id: \.self) { axis in
                            if let p = parts[axis] { section(axis, p) }
                        }
                    }
                } else if problem == nil {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
                }
            }
            .font(.ui(14)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).padding(.top, 24).padding(.bottom, 32)
        }
        .background(Theme.ground)
        .panelLook(ground: Theme.ground)
        .task { await load() }
    }

    private func load() async {
        for axis in axes {
            do { parts[axis] = try await store.loadUsage(UsageView.query(axis, days: days, of: of)) } catch {
                if !Task.isCancelled { problem = error.localizedDescription }
                return
            }
        }
    }

    private func windows(_ all: [UsageReport.Window]) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 14) {
                ForEach(Array(all.enumerated()), id: \.offset) { _, w in
                    let color = UsageForecast.color(w)
                    VStack(alignment: .leading, spacing: 6) {
                        HStack {
                            Text(UsageForecast.name(w))
                            Spacer(minLength: 8)
                            Text(UsageFormat.percent(w.used)).font(.ui(14.5, .semibold).monospacedDigit())
                        }
                        UsageMeter(value: w.used, color: color)
                        Text(UsageForecast.words(w)).font(.ui(13.5)).foregroundStyle(UsageForecast.trouble(w) > 0 ? color : Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            }
            .padding(16).usageCard()
            Text(tr("The percent comes from the provider and counts use outside Hegemon too. The forecast takes the average pace since the last reset. Below are only Hegemon's tokens; models use the limit up at different rates.",
                    "Процент сообщает сам сервис, в нём и расход вне Hegemon. Прогноз считается по среднему темпу с последнего сброса. Ниже только токены Hegemon; разные модели тратят лимит с разной скоростью."))
                .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 4)
        }
    }

    private func section(_ axis: String, _ p: UsageReport) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(UsageView.heading(axis)).font(.ui(15.5, .semibold)).padding(.horizontal, 4)
                .accessibilityAddTraits(.isHeader)
            UsageRows(axis: axis, query: UsageView.query(axis, days: days, of: of), first: p).padding(.top, 5).usageCard()
        }
    }
}

/// What the tokens are made of, and the money where it's known.
private struct UsageSums: View {
    let report: UsageReport
    let whole: Bool

    var body: some View {
        let v = report.total.values
        let input = v["input"] ?? 0, cache = min(input, (v["read"] ?? 0) + (v["write"] ?? 0))
        VStack(spacing: 9) {
            row(tr("Tokens", "Токенов"), report.total.exact("total"))
            row(tr("Read anew", "Прочитано заново"), UsageFormat.compact(input - cache))
            row(tr("Read from the cache or saved there", "Из кэша и в кэш"), UsageFormat.compact(cache))
            row(tr("Written by the model", "Написано моделью"), report.total.compact("output"))
            if let s = report.service?.values["total"], s > 0 {
                row(tr("Hegemon's own calls", "Служебные вызовы Hegemon"), UsageFormat.compact(s))
            }
            if (v["estimate"] ?? 0) > 0 { row(tr("Claude at API prices", "Claude по ценам API"), report.total.exact("estimate")) }
            if (v["usd"] ?? 0) > 0 { row(tr("Paid through OpenRouter", "Оплачено через OpenRouter"), report.total.exact("usd")) }
            if whole, report.since > 0 { row(tr("Counted since", "Учёт ведётся с"), Language.shared.dates("dMMMHHmm").string(from: Date(timeIntervalSince1970: report.since / 1000))) }
            if report.total.known["total"] != report.total.n { note(tr("Some calls have no token counts", "Для части вызовов нет числа токенов")) }
            if report.gap { note(tr("Some records are missing", "Часть записей потеряна")) }
        }
        .padding(16).usageCard()
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(13)).foregroundStyle(Theme.yellow).frame(maxWidth: .infinity, alignment: .leading)
    }

    private func row(_ name: String, _ value: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text(name).foregroundStyle(Theme.muted)
            Spacer(minLength: 8)
            Text(value).monospacedDigit().layoutPriority(1)
        }
    }
}
