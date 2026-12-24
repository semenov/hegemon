import SwiftUI

/// The days with finished tasks, counted on the Mac over all of them (backend: taskDays).
struct TaskDays: Decodable, Equatable {
    struct Day: Decodable, Equatable {
        let day: String // "2026-12-24", a day from 5:00 to 5:00
        let n: Int
        let projects: [String: Int]
    }
    let days: [Day]
}

/// How many tasks were done today, yesterday and before (the user, Dec 24), from the screen of all the
/// tasks: a bar a day, week or month, the latest at the right, and the picked one's number and projects.
struct DoneChart: View {
    @Environment(AppStore.self) private var store
    @State private var scale = Scale.days
    /// The picked bar; nil: the one going on now, also once the next day begins.
    @State private var picked: Date?
    @State private var problem: String?

    enum Scale: CaseIterable {
        case days, weeks, months
        var name: String {
            switch self {
            case .days: tr("Days", "Дни")
            case .weeks: tr("Weeks", "Недели")
            case .months: tr("Months", "Месяцы")
            }
        }
        var unit: Calendar.Component { self == .days ? .day : self == .weeks ? .weekOfYear : .month }
    }

    struct Bar: Identifiable {
        let start: Date
        var n = 0
        var projects: [String: Int] = [:]
        var id: Date { start }
    }

    var body: some View {
        Group {
            if let all = store.taskDays, !all.days.isEmpty {
                // By the minute: the day turns at 5:00 here as in Today's count.
                TimelineView(.everyMinute) { ctx in
                    ScrollView { content(History(all, now: ctx.date)).padding(.horizontal, 16).padding(.vertical, 12).readable() }
                }
            } else {
                empty
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Theme.ground)
        .navigationTitle(tr("Done tasks", "Сделанные задачи"))
        .navigationBarTitleDisplayMode(.inline)
        .task(id: Wants(done: store.allTasks.filter { $0.todo.status == .done }.map(\.id), online: store.connection == .online)) { await load() }
    }

    /// Counted again when a task is finished, reopened or deleted, and once the Mac is back.
    private struct Wants: Equatable { let done: [String]; let online: Bool }

    private func load() async {
        do {
            let days = try await store.loadTaskDays()
            problem = nil
            withAnimation(.snappy) { store.taskDays = days }
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    @ViewBuilder private var empty: some View {
        if let problem {
            Text(problem).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).padding(32)
        } else if store.taskDays == nil {
            ProgressView().tint(Theme.muted)
        } else {
            VStack(spacing: 10) {
                Text(tr("Nothing done yet", "Сделанных задач пока нет")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                Text(tr("Once a task is done, it's counted here.", "Когда задача будет сделана, она появится на графике."))
                    .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
            }
            .padding(32)
        }
    }

    // MARK: The screen

    @ViewBuilder private func content(_ h: History) -> some View {
        let bars = h.bars(scale)
        let bar = bars.first { $0.start == picked } ?? bars[bars.count - 1]
        VStack(alignment: .leading, spacing: 14) {
            VStack(alignment: .leading, spacing: 16) {
                scales
                VStack(alignment: .leading, spacing: 0) {
                    Text("\(bar.n)").font(.ui(44, .semibold)).foregroundStyle(Theme.text)
                        .contentTransition(.numericText())
                        .accessibilityIdentifier("done.count")
                    Text(h.name(bar.start, scale)).font(.ui(15)).foregroundStyle(Theme.muted)
                        .accessibilityIdentifier("done.period")
                }
                .padding(.horizontal, 16)
                DoneBars(bars: bars, picked: bar.start, first: h.first(scale), label: { h.label($0, scale) }, name: { h.name($0, scale) }) { b in
                    Haptics.tap()
                    withAnimation(.snappy(duration: 0.25)) { picked = b == bars.last?.start ? nil : b }
                }
                .id(scale) // each scale begins at its latest
            }
            .padding(.vertical, 14)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))

            HStack(spacing: 10) {
                tile(h.yesterday, tr("Yesterday", "Вчера"))
                tile(h.week, tr("Last 7 days", "За 7 дней"))
                tile(h.total, tr("In all", "Всего"))
            }
            if !bar.projects.isEmpty { projects(bar) }
        }
    }

    private var scales: some View {
        HStack(spacing: 4) {
            ForEach(Scale.allCases, id: \.self) { s in
                Button {
                    Haptics.tap()
                    withAnimation(.snappy(duration: 0.25)) { scale = s; picked = nil }
                } label: {
                    Text(s.name).font(.ui(14, .medium)).foregroundStyle(s == scale ? Theme.text : Theme.muted)
                        .frame(maxWidth: .infinity).frame(height: 34)
                        .background(s == scale ? Color.white.opacity(0.12) : .clear, in: .capsule)
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(s == scale ? .isSelected : [])
                .accessibilityIdentifier("done.scale.\(s)")
            }
        }
        .padding(3)
        .background(Theme.ground.opacity(0.6), in: .capsule)
        .padding(.horizontal, 14)
    }

    private func tile(_ n: Int, _ name: String) -> some View {
        VStack(alignment: .leading, spacing: 1) {
            Text("\(n)").font(.ui(22, .semibold)).foregroundStyle(n == 0 ? Theme.faint : Theme.text).contentTransition(.numericText())
            Text(name).font(.ui(12.5)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.8)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 14).padding(.vertical, 10)
        .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name): \(n)")
    }

    /// The picked bar's projects, the most first.
    private func projects(_ bar: Bar) -> some View {
        let list = bar.projects.sorted { ($1.value, $0.key.lowercased()) < ($0.value, $1.key.lowercased()) }
        let most = CGFloat(list.first?.value ?? 1)
        return VStack(alignment: .leading, spacing: 14) {
            Text(tr("By project", "По проектам")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            ForEach(list, id: \.key) { p in
                VStack(alignment: .leading, spacing: 6) {
                    HStack {
                        Text(p.key).font(.ui(15, .medium)).foregroundStyle(Theme.violet).lineLimit(1)
                        Spacer(minLength: 8)
                        Text("\(p.value)").font(.ui(15).monospacedDigit()).foregroundStyle(Theme.text)
                    }
                    GeometryReader { g in
                        Capsule().fill(Theme.accent.opacity(0.75)).frame(width: max(6, g.size.width * CGFloat(p.value) / most))
                    }
                    .frame(height: 6)
                }
                .accessibilityElement(children: .ignore)
                .accessibilityLabel("\(p.key): \(p.value)")
            }
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("done.projects")
    }
}

/// The bars: they fill the width, and slide when there are more. Each has its number, so there's no axis.
private struct DoneBars: View {
    let bars: [DoneChart.Bar]
    let picked: Date
    /// The bar with the first task: what's before it is only there to fill the width.
    let first: Date
    let label: (Date) -> (String, String)
    let name: (Date) -> String
    let pick: (Date) -> Void

    private static let height: CGFloat = 150
    private static let slot: CGFloat = 46

    var body: some View {
        let most = CGFloat(max(1, bars.map(\.n).max() ?? 1))
        GeometryReader { g in
            let inner = g.size.width - 20
            let fit = max(1, Int(inner / Self.slot)) // whole ones, so none is cut at the left
            let shown = bars.suffix(max(fit, bars.count - (bars.firstIndex { $0.start >= first } ?? 0)))
            ScrollView(.horizontal) {
                LazyHStack(alignment: .bottom, spacing: 0) {
                    ForEach(shown) { b in bar(b, most).frame(width: inner / CGFloat(fit)) }
                }
                .padding(.horizontal, 10)
            }
            .scrollIndicators(.hidden)
            // Also with nothing to slide: iOS 26 takes such a drag for Back.
            .scrollBounceBehavior(.always, axes: .horizontal)
            .defaultScrollAnchor(.trailing)
        }
        .frame(height: Self.height + 66)
    }

    private func bar(_ b: DoneChart.Bar, _ most: CGFloat) -> some View {
        let on = b.start == picked, words = label(b.start)
        return Button { pick(b.start) } label: {
            VStack(spacing: 0) {
                Spacer(minLength: 0)
                Text(b.n == 0 ? " " : "\(b.n)").font(.ui(12.5, on ? .semibold : .regular)).foregroundStyle(on ? Theme.text : Theme.muted)
                    .lineLimit(1).minimumScaleFactor(0.7).padding(.bottom, 4)
                UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4)
                    .fill(b.n == 0 ? Theme.faint.opacity(0.6) : Theme.accent.opacity(on ? 1 : 0.45))
                    .frame(width: 22, height: b.n == 0 ? 2 : max(4, Self.height * CGFloat(b.n) / most))
                VStack(spacing: 0) {
                    Text(words.0).foregroundStyle(on ? Theme.text : Theme.muted)
                    Text(words.1).foregroundStyle(on ? Theme.muted : Theme.faint)
                }
                .font(.ui(11.5)).lineLimit(1).minimumScaleFactor(0.7)
                .padding(.top, 7)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name(b.start)): \(b.n)")
        .accessibilityAddTraits(on ? [.isButton, .isSelected] : .isButton)
        .accessibilityIdentifier("done.bar")
    }
}

/// The Mac's days on this device's calendar: every day has its place, those with nothing done too.
private struct History {
    private var counts: [Date: TaskDays.Day] = [:]
    private let today: Date
    private let earliest: Date
    private let cal: Calendar

    /// More than any screen fits: the empty ones before the first task fill the width.
    private static let least = 40

    init(_ all: TaskDays, now: Date) {
        // The Mac's dates are Gregorian whatever the device's calendar is; the week begins as on the device.
        var cal = Calendar(identifier: .gregorian)
        cal.timeZone = .current
        cal.firstWeekday = Calendar.current.firstWeekday
        self.cal = cal
        today = cal.startOfDay(for: TaskRow.dayStart(now, cal))
        for d in all.days {
            let p = d.day.split(separator: "-").compactMap { Int($0) }
            guard p.count == 3, let date = cal.date(from: DateComponents(year: p[0], month: p[1], day: p[2])) else { continue }
            counts[cal.startOfDay(for: date)] = d
        }
        earliest = counts.keys.min() ?? today
    }

    private func start(_ d: Date, _ s: DoneChart.Scale) -> Date { cal.dateInterval(of: s.unit, for: d)?.start ?? d }
    private func back(_ days: Int) -> Date { cal.startOfDay(for: cal.date(byAdding: .day, value: -days, to: today) ?? today) }

    func first(_ s: DoneChart.Scale) -> Date { start(earliest, s) }

    /// From the first task, or further back to fill the screen, up to now.
    func bars(_ s: DoneChart.Scale) -> [DoneChart.Bar] {
        var sums: [Date: DoneChart.Bar] = [:]
        for (day, d) in counts {
            let at = start(day, s)
            var b = sums[at] ?? DoneChart.Bar(start: at)
            b.n += d.n
            b.projects.merge(d.projects, uniquingKeysWith: +)
            sums[at] = b
        }
        let from = first(s), now = start(today, s)
        var out: [DoneChart.Bar] = [], i = 0
        while true {
            guard let d = cal.date(byAdding: s.unit, value: -i, to: now) else { break }
            let at = start(d, s)
            if at < from, out.count >= Self.least { break }
            out.append(sums[at] ?? DoneChart.Bar(start: at))
            i += 1
        }
        return out.reversed()
    }

    var yesterday: Int { counts[back(1)]?.n ?? 0 }
    var week: Int { (0..<7).reduce(0) { $0 + (counts[back($1)]?.n ?? 0) } }
    var total: Int { counts.values.reduce(0) { $0 + $1.n } }

    // MARK: Words

    private func date(_ template: String, _ d: Date) -> String { Language.shared.dates(template).string(from: d) }

    /// Below a bar: "Thu" and "24"; a week's first day, "21" and "Dec"; "Dec" and the year.
    func label(_ d: Date, _ s: DoneChart.Scale) -> (String, String) {
        switch s {
        case .days: (date("EEE", d), "\(cal.component(.day, from: d))")
        case .weeks: ("\(cal.component(.day, from: d))", date("LLL", d))
        case .months: (date("LLL", d), String(cal.component(.year, from: d)))
        }
    }

    func name(_ d: Date, _ s: DoneChart.Scale) -> String {
        let now = d == start(today, s)
        switch s {
        case .days:
            let day = date("dMMMM", d)
            if now { return tr("Today, \(day)", "Сегодня, \(day)") }
            if d == back(1) { return tr("Yesterday, \(day)", "Вчера, \(day)") }
            return capital(date("EEEEdMMMM", d))
        case .weeks:
            let f = DateIntervalFormatter()
            f.locale = Language.shared.locale
            f.calendar = cal
            f.dateTemplate = "dMMMM"
            let days = f.string(from: d, to: cal.date(byAdding: .day, value: 6, to: d) ?? d)
            return now ? tr("This week, \(days)", "Эта неделя, \(days)") : days
        case .months:
            let month = date("LLLLy", d)
            return now ? tr("This month, \(month)", "Этот месяц, \(month)") : capital(month)
        }
    }

    private func capital(_ s: String) -> String { s.prefix(1).uppercased() + s.dropFirst() }
}
