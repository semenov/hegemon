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

    struct Window: Decodable, Equatable, Sendable {
        var pool: String
        var plan, group: String?
        var used, at: Double
        var resets: Double?
        var minutes: Int?
        /// The computer's forecast (backend/forecast.go). None from a server before it.
        var state: String?
        var ends, lately: Double?
        var slower: Bool?
        /// The ceiling for tasks, in percent (backend/pace.go).
        var cap: Int?
        /// From when on the reading is too old for a forecast.
        var old: Double?

        /// As it is now, if nothing was heard since.
        func at(_ now: Date) -> Window {
            var w = self
            let t = now.timeIntervalSince1970
            if let resets, resets > 0, resets <= t { w.state = "over" }
            else if used >= 1 { w.state = "full" }
            else if state != nil, let old, t > old { w.state = "stale" }
            else if state == "held", let ends, ends <= t { w.state = "paced" }
            if w.state != state { (w.ends, w.lately, w.slower) = (nil, nil, nil) }
            return w
        }
        /// nil once it has reset: the number was the old window's.
        var known: Double? { state == "over" ? nil : used }
        var isShort: Bool { (minutes ?? 300) < 24 * 60 }
        var resetsAt: Date? { resets.flatMap { $0 > 0 ? Date(timeIntervalSince1970: $0) : nil } }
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

/// The same over another screen: from the settings, from a chat whose agent can't work.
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

/// The agents and what they use, the one screen for both (the user, Dec 31: "why are these two different screens at all"). In this
/// order: does every agent work and will its limits last (AgentsOverview), and what they go on. All the rest is a tap deeper, in
/// UsageDetail (the user, Dec 30: the filters, six tabs and rows that jumped to another tab were too much).
struct UsageView: View {
    @Environment(AppStore.self) private var store
    @State private var days = 7
    @State private var axis = "project"
    @State private var report: UsageReport?
    @State private var problem: String?
    @State private var detail: UsageDetail.Of?
    @State private var asking = false
    @State private var connecting: Engine?
    @Environment(\.scenePhase) private var phase

    static var title: String { tr("Agents and usage", "Агенты и расход") }
    /// The computer counts what's spent.
    private var counts: Bool { store.server?.can("usage") == true }

    /// A subscription where its agent is named already.
    static func group(_ pool: String) -> String {
        pool == "Antigravity · others" ? "Claude / GPT" : pool == "Antigravity · gemini" ? "Gemini" : pool
    }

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
            switch key {
            case "task": return tr("Chats, not tasks", "Чаты, не задачи")
            case "chat": return tr("Not from a chat", "Не из чатов")
            default: return tr("Unspecified", "Не указано")
            }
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
        guard counts else { return }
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

    /// The agents and the limits as they are now: some are measured only every few hours by themselves.
    private func measure() async {
        guard !asking else { return }
        asking = true
        await store.refreshAgents()
        asking = false
        guard !Task.isCancelled else { return }
        await load()
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                if let problem {
                    Text(problem).font(.ui(14)).foregroundStyle(Theme.attention).padding(.horizontal, 4)
                }
                AgentsOverview(asking: asking, ask: { Task { await measure() } }, connecting: $connecting) { detail = $0 }
                if let report {
                    if report.total.n > 0 || store.anyAgentReady {
                        UsageSpent(report: report, days: $days, axis: $axis) { detail = $0 }
                    }
                } else if problem == nil, counts, store.agentsKnown {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
                }
            }
            .font(.ui(14)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 32).readable()
        }
        .background(Theme.ground)
        .task(id: Shown(days: days, axis: axis)) { await load() }
        .task { await measure() }
        .onChange(of: phase) { _, now in if now == .active { Task { await measure() } } } // back from signing in elsewhere
        .onChange(of: counts) { _, now in if now { Task { await load() } } }
        .onChange(of: store.connection == .online) { _, online in
            if online { Task { await load() } }
        }
        .refreshable { await measure() }
        .panel(item: $detail, height: 720) { UsageDetail(of: $0, days: days).environment(store) }
        .connects($connecting, store)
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

    /// The same where there's room, over a bar.
    static func title(_ w: Window) -> String {
        let days = (w.minutes ?? 0) / (24 * 60)
        let s: String
        if w.isShort {
            // Not "session": that's no limit to anybody but Claude Code.
            let h = max(1, Int((Double(w.minutes ?? 300) / 60).rounded()))
            s = tr("\(h)-hour limit", "Лимит на " + many(h, "час", "часа", "часов"))
        } else {
            // OpenCode Go's longest is the billing month, Codex's a plain number of days.
            s = days == 7 ? tr("This week", "Эта неделя") : days > 7 && w.pool == "OpenCode Go" ? tr("This month", "Этот месяц") : tr("\(days) days", many(days, "день", "дня", "дней"))
        }
        return s + (w.group.map { $0.isEmpty ? "" : ", " + $0.capitalized } ?? "")
    }

    /// For a small place.
    static func tag(_ w: Window) -> String {
        let days = (w.minutes ?? 0) / (24 * 60)
        return days == 7 ? tr("wk", "нед.") : days >= 28 ? tr("mo", "мес.") : tr("\(days) d", "\(days) дн")
    }

    /// A ring's: the bar's, where there's a forecast; without one a ring alone has to warn, yellow from 50% of the 5 hours, pink from 80%.
    static func ring(_ w: Window) -> Color {
        if trouble(w) > 0 || lasts(w) { return color(w) }
        return w.used >= 0.8 ? Theme.attention : w.isShort && w.used >= 0.5 ? Theme.yellow : Theme.accent
    }

    /// There's enough till the reset, also where only because the tasks are held back.
    static func lasts(_ w: Window) -> Bool { ["lasts", "held", "paced", "stops", "capped"].contains(w.state) }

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
        default: w.state == "capped" ? Theme.yellow : Theme.accent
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
        case "held":
            return tr("New tasks wait till about \(time(w.ends ?? resets)): it's used faster than evenly", "Новые задачи ждут примерно до \(time(w.ends ?? resets)): лимит тратится быстрее ровного темпа")
        case "paced": return tr("Tasks are held back so that it lasts until it resets \(at)", "Задачи придерживаются, чтобы хватило до сброса \(at)")
        case "stops":
            let about = ((w.ends ?? resets) / 3600).rounded() * 3600
            return tr("At this pace tasks pause at \(w.cap ?? 100)% around \(time(about)), the rest is for chats", "В этом темпе задачи встанут на \(w.cap ?? 100)% около \(time(about)), остальное для чатов")
        case "capped": return tr("Tasks have reached \(w.cap ?? 100)% and wait for the reset \(at). Chats go on", "Задачи дошли до \(w.cap ?? 100)% и ждут сброса \(at). Чаты работают")
        case "unused": return tr("Not being used", "Не тратится")
        case "early": return tr("Too early to say, resets \(at)", "Рано судить, сброс \(at)")
        case "stale": return tr("Measured \(time(w.at)), too old for a forecast", "Замер \(time(w.at)), для прогноза устарел")
        case "over": return tr("Has reset, not measured since", "Сбросился, нового замера нет")
        default: return at.isEmpty ? "" : tr("Resets \(at)", "Сброс \(at)")
        }
    }

    /// When it resets, in a line of its own, where `words` leave it out.
    static func reset(_ w: Window, now: Date) -> String? {
        guard let d = w.resetsAt, w.state != "over", !(w.state == "unused" && w.isShort) else { return nil } // unspent, the 5 hours haven't begun
        let says = w.state == nil || ["full", "early", "unknown", "paced", "capped"].contains(w.state) || ["lasts", "tight"].contains(w.state) && w.lately == nil
        if says { return nil }
        return w.isShort ? tr("Resets at ", "Сброс в ") + TimeStamp.clock(d) + SessionSheet.inTime(d) : tr("Resets ", "Сброс: ") + SessionSheet.day(d, now: now)
    }

    /// "5 hours 7%, resets 03:50": in a line with others.
    static func brief(_ w: Window) -> String {
        guard let used = w.known else { return name(w) + " —" }
        let s = name(w) + " " + UsageFormat.percent(used)
        guard used > 0, let at = w.resets, at > 0 else { return s }
        return s + tr(", resets \(time(at))", ", сброс \(time(at))")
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

    static func verdict(_ pools: [Pool], _ name: (String) -> String) -> (String, Color) {
        func names(_ level: ClosedRange<Int>) -> String { pools.filter { level.contains(trouble($0.main)) }.map { name($0.id) }.joined(separator: ", ") }
        let full = names(4...4), short = names(3...3), may = names(1...2)
        if !full.isEmpty { return (tr("Used up: \(full)", "Лимит закончился: \(full)"), Theme.attention) }
        if !short.isEmpty { return (tr("Won't last until the reset: \(short)", "Не хватит до сброса: \(short)"), Theme.attention) }
        if !may.isEmpty { return (tr("May not last until the reset: \(may)", "Может не хватить до сброса: \(may)"), Theme.yellow) }
        let known = pools.filter { lasts($0.main) }
        if known.isEmpty { return (tr("Agents", "Агенты"), Theme.text) }
        return (tr("The limits will last", "Лимитов хватит"), Theme.text)
    }
}

struct UsageMeter: View {
    let value: Double
    let color: Color
    var height: CGFloat = 6
    /// Where the tasks stop, 0...1.
    var mark: Double?

    var body: some View {
        GeometryReader { g in
            ZStack(alignment: .leading) {
                Capsule().fill(Theme.text.opacity(0.08))
                Capsule().fill(color).frame(width: value > 0 ? max(height, g.size.width * min(1, value)) : 0)
            }
            .frame(height: g.size.height)
            .overlay(alignment: .leading) { // over the bar, which stays as high as without it
                if let mark {
                    Capsule().fill(Theme.text).frame(width: 2, height: height + 8)
                        .background(Theme.raised.padding(.horizontal, -1.5)) // apart from the bar's own color
                        .offset(x: g.size.width * min(1, max(0, mark)) - 1)
                }
            }
        }
        .frame(height: height)
        .accessibilityHidden(true)
    }
}

/// A window of a subscription's limit: how much is used, will it last, when it resets. The one bar for all the places that have room
/// for it: a chat's panel and a subscription's page.
struct LimitBar: View {
    let window: UsageReport.Window
    let now: Date

    var body: some View {
        let w = window, color = UsageForecast.color(w), words = UsageForecast.words(w), reset = UsageForecast.reset(w, now: now)
        // The words name the reset themselves: how long till then goes after them.
        let soon = reset == nil && w.isShort && !["over", "unused"].contains(w.state) ? w.resetsAt.map(SessionSheet.inTime) ?? "" : ""
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(UsageForecast.title(w)).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(w.known.map { UsageFormat.percent($0) + tr(" used", " потрачено") } ?? "—").font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted)
            }
            UsageMeter(value: w.known ?? 0, color: color, mark: w.cap.map { Double($0) / 100 })
            VStack(alignment: .leading, spacing: 3) {
                if !words.isEmpty {
                    Text(words + soon).foregroundStyle(UsageForecast.trouble(w) > 0 ? color : Theme.muted)
                }
                if let reset { Text(reset).foregroundStyle(Theme.muted) }
                if let cap = w.cap, w.state != "stops", w.state != "capped" {
                    Text(tr("The mark is the ceiling for tasks, \(cap)%", "Отметка: потолок для задач, \(cap)%")).foregroundStyle(Theme.muted)
                }
            }
            .font(.ui(13)).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("limit.bar")
    }
}

/// All the windows of one subscription (`UsageReport.Window.pool`).
struct LimitBars: View {
    @Environment(AppStore.self) private var store
    let pool: String

    /// Whose answer tells them, where nothing is known.
    private var who: String { pool.hasPrefix("Antigravity") ? "Antigravity" : pool }

    var body: some View {
        TimelineView(.everyMinute) { t in
            let all = store.windows(pool, at: t.date)
            VStack(alignment: .leading, spacing: 18) {
                ForEach(Array(all.enumerated()), id: \.offset) { _, w in LimitBar(window: w, now: t.date) }
                if all.isEmpty {
                    Meter(title: tr("Limit", "Лимит"), value: "—", fraction: nil,
                          note: tr("Known after \(who)'s next answer", "Станет известно после следующего ответа \(who)"), tint: Theme.accent)
                }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier((pool == "OpenCode Go" ? "go" : who.lowercased()) + ".limits")
    }
}

extension AppStore {
    /// A subscription's windows as they are now, the shorter first: the one place all the bars, rings and words take them from.
    func windows(_ pool: String, at now: Date = .now) -> [UsageReport.Window] {
        let told = (forecast ?? []).filter { $0.pool == pool }
        return (told.isEmpty ? untold(pool) : told).map { $0.at(now) }
    }

    /// From a server before the forecast, or one that has none yet: only what's used and when it resets.
    private func untold(_ pool: String) -> [UsageReport.Window] {
        func plain(_ used: Double, _ minutes: Int?, _ resets: Double?, _ group: String? = nil) -> UsageReport.Window {
            .init(pool: pool, group: group, used: used, at: 0, resets: resets, minutes: minutes)
        }
        func all(_ l: CodexLimits?) -> [UsageReport.Window] { l?.windows.map { plain($0.used, $0.minutes, $0.resets) } ?? [] }
        switch pool {
        case "Claude":
            return (limits?.unifiedWindows ?? [:]).sorted { $0.key < $1.key }.compactMap { k, w in // five_hour, seven_day, seven_day_opus
                guard let used = w.utilization, k == "five_hour" || k.hasPrefix("seven_day") else { return nil }
                return plain(used, k == "five_hour" ? 300 : 7 * 24 * 60, w.resetsAt, k.hasPrefix("seven_day_") ? String(k.dropFirst("seven_day_".count)) : nil)
            }
        case "Codex": return all(codexLimits)
        case "OpenCode Go": return all(goLimits)
        default: return all(antigravityLimits.map { l in CodexLimits(windows: l.windows.filter { pool == "Antigravity · " + ($0.group ?? "gemini") }) })
        }
    }
}

extension ChatMeta {
    /// The subscription whose limits the chat goes by.
    var limitPool: String {
        switch engine {
        case .openCode: return "OpenCode Go"
        case .codex: return "Codex"
        case .antigravity: return "Antigravity · " + (ModelInfo.isGemini(model ?? "") ? "gemini" : "others")
        default: return "Claude"
        }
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

/// The largest five, and all of them when asked. What belongs to none of them is always there, last and apart.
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
        let rows = named, rest = first.rows.first { $0.name == "@none" }
        let total = first.total.values["total"] ?? 0
        VStack(spacing: 0) {
            ForEach(all ? rows : Array(rows.prefix(Self.few)), id: \.name) { row in
                entry(row, total)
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
            if let rest {
                if !rows.isEmpty { Theme.line.frame(height: 1).padding(.leading, 16).padding(.vertical, 4) }
                entry(rest, total)
            }
        }
        .padding(.bottom, 4)
        .onChange(of: query) { all = false; further = []; more = nil }
    }

    private var named: [UsageReport.Row] { (first.rows + further).filter { $0.name != "@none" } }

    @ViewBuilder private func entry(_ row: UsageReport.Row, _ total: Double) -> some View {
        if let open {
            Button { Haptics.tap(); open(row.name) } label: { line(row, total) }
                .buttonStyle(.plain)
                .accessibilityIdentifier("usage.row." + row.name)
        } else {
            line(row, total)
        }
    }

    private func fetch(_ offset: Int) {
        let asked = query
        Task {
            var q = asked
            q["offset"] = String(offset)
            guard let page = try? await store.loadUsage(q), asked == query, offset == named.count else { return }
            let known = Set((first.rows + further).map(\.name))
            further += page.rows.filter { !known.contains($0.name) }
            more = page.more
        }
    }

    private func line(_ row: UsageReport.Row, _ total: Double) -> some View {
        let x = row.values["total"] ?? 0
        let rest = row.name == "@none"
        let task = axis == "task" ? store.allTasks.first { $0.todo.key == row.name }?.todo.title : nil
        return VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(task ?? UsageView.label(axis, row.name, store: store))
                    .foregroundStyle(rest ? Theme.muted : axis == "project" ? Theme.violet : Theme.text)
                    .lineLimit(2).multilineTextAlignment(.leading)
                Spacer(minLength: 8)
                Text(row.compact("total")).foregroundStyle(Theme.muted).layoutPriority(1)
                Text(UsageFormat.share(x, of: total)).fontWeight(.semibold).foregroundStyle(Theme.text)
                    .fixedSize().frame(minWidth: 42, alignment: .trailing)
            }
            .font(.ui(14.5).monospacedDigit())
            UsageMeter(value: total > 0 ? x / total : 0, color: rest ? Theme.muted : axis == "project" ? Theme.violet : Theme.accent.opacity(0.75), height: 4)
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

    /// Another subscription of the same agent, where it has two: the switch under its name.
    @State private var of: Of
    let days: Int
    @Environment(AppStore.self) private var store
    @State private var parts: [String: UsageReport] = [:]
    @State private var problem: String?

    init(of: Of, days: Int) {
        _of = State(initialValue: of)
        self.days = days
    }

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
        if of.axis == "pool", let e = Engine(pool: of.name) { return e.program }
        return UsageView.label(of.axis, of.name, store: store)
    }

    /// The agent's state, which its line on the screen had only as a dot.
    @ViewBuilder private var agent: some View {
        if let e = Engine(pool: of.name) {
            let a = store.agent(e), plan = a.plan ?? "", pools = store.pools(beside: of.name)
            let there = store.mac.map { tr("Connected on \($0.name)", "Подключён на \($0.name)") } ?? tr("Connected", "Подключён")
            if a.state == .ready {
                Text(there + (plan.isEmpty ? "" : " · " + plan.prefix(1).uppercased() + plan.dropFirst())).foregroundStyle(Theme.muted)
                    .padding(.top, -12)
                    .accessibilityIdentifier("agent.state")
            }
            if pools.count > 1 {
                ChoiceBar(all: pools, name: UsageView.group, id: "usage.pool", picked: of.name, fill: Theme.raised) { of = .init(axis: "pool", name: $0) }
            }
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text(title).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                    .accessibilityIdentifier("usage.detail")
                if of.axis == "pool" { agent; windows }
                if let problem { Text(problem).foregroundStyle(Theme.attention) }
                if let any = parts[axes[0]] {
                    Text(UsageView.period(days)).font(.ui(17, .semibold)).padding(.horizontal, 4).padding(.bottom, -8)
                    if any.total.n == 0 {
                        Text(tr("Nothing went through Hegemon in this time", "Через Hegemon за это время ничего не шло")).foregroundStyle(Theme.muted)
                    } else {
                        UsageSums(report: any, whole: of.axis.isEmpty)
                        ForEach(axes, id: \.self) { axis in
                            if let p = parts[axis] { section(axis, p) }
                        }
                    }
                } else if problem == nil, store.server?.can("usage") == true {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
                }
            }
            .font(.ui(14)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).padding(.top, 24).padding(.bottom, 32)
        }
        .background(Theme.ground)
        .panelLook(ground: Theme.ground)
        .task(id: of) { await load() }
    }

    private func load() async {
        guard store.server?.can("usage") == true else { return }
        (parts, problem) = ([:], nil)
        for axis in axes {
            do {
                let page = try await store.loadUsage(UsageView.query(axis, days: days, of: of))
                guard !Task.isCancelled else { return }
                parts[axis] = page
            } catch {
                if !Task.isCancelled { problem = error.localizedDescription }
                return
            }
        }
    }

    @ViewBuilder private var windows: some View {
        if of.name == "OpenRouter" {
            Text(tr("What was paid there until Dec 31. Hegemon doesn't use OpenRouter any more.", "Это оплачено до 31 декабря. Больше Hegemon через OpenRouter не работает."))
                .foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
        } else if let e = Engine(pool: of.name), store.agent(e).metered {
            Text(tr("Works with an API key and is paid by use: there are no limits to show.", "Работает по ключу API с оплатой по расходу: лимитов нет."))
                .foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
        } else {
            VStack(alignment: .leading, spacing: 10) {
                LimitBars(pool: of.name).padding(16).usageCard()
                Text(tr("The percent comes from the provider and counts use outside Hegemon too. The forecast takes the average pace since the last reset. Below are only Hegemon's tokens; models use the limit up at different rates.",
                        "Процент сообщает сам сервис, в нём и расход вне Hegemon. Прогноз считается по среднему темпу с последнего сброса. Ниже только токены Hegemon; разные модели тратят лимит с разной скоростью."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                    .padding(.horizontal, 4)
                if let e = Engine(pool: of.name) { PaceCard(engine: e, windows: store.windows(of.name)).padding(.top, 8) }
            }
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
