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

/// A bar of the chart: a day, a week or a month.
struct DoneBar: Identifiable {
    let start: Date
    var n = 0
    var projects: [String: Int] = [:]
    var id: Date { start }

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
}

/// How many tasks were done today, yesterday and before (the user, Dec 24), at the top of their history: a bar a
/// day, week or month, the latest at the right, and the picked one's number.
struct DoneChart: View {
    let days: DoneDays
    @Binding var scale: DoneBar.Scale
    /// The picked bar; nil: the one going on now, also once the next day begins.
    @Binding var picked: Date?

    var body: some View {
        let bars = days.bars(scale)
        let bar = bars.first { $0.start == picked } ?? bars[bars.count - 1]
        VStack(alignment: .leading, spacing: 12) {
            ChoiceBar(all: DoneBar.Scale.allCases, name: \.name, id: "done.scale", picked: scale, fill: Theme.ground.opacity(0.6)) { s in
                withAnimation(.snappy(duration: 0.25)) { scale = s; picked = nil }
            }
            .padding(.horizontal, 12)
            HStack(alignment: .bottom) { // no taller with the button
                VStack(alignment: .leading, spacing: 0) {
                    Text("\(bar.n)").font(.ui(38, .semibold)).foregroundStyle(Theme.text)
                        .contentTransition(.numericText())
                        .accessibilityIdentifier("done.count")
                    Text(days.name(bar.start, scale)).font(.ui(14.5)).foregroundStyle(Theme.muted)
                        .lineLimit(1).minimumScaleFactor(0.8)
                        .accessibilityIdentifier("done.period")
                }
                Spacer(minLength: 12)
                if picked != nil {
                    // The latest bar may have slid far away.
                    Button { pick(nil) } label: {
                        Text(tr("To today", "К сегодня")).font(.ui(13.5, .medium)).foregroundStyle(Theme.text)
                            .padding(.horizontal, 13).frame(height: 32)
                            .background(Color.white.opacity(0.1), in: .capsule)
                            .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("done.today")
                } else {
                    VStack(alignment: .trailing, spacing: 2) {
                        Text(tr("\(days.week) in 7 days", "\(days.week) за 7 дней"))
                        Text(tr("\(days.total) in all", "\(days.total) всего"))
                    }
                    .font(.ui(13).monospacedDigit()).foregroundStyle(Theme.muted)
                }
            }
            .padding(.horizontal, 16)
            DoneBars(bars: bars, picked: bar.start, first: days.first(scale), label: { days.label($0, scale) }, name: { days.name($0, scale) }) { b in
                pick(b == bars.last?.start ? nil : b)
            }
            .id(scale) // each scale begins at its latest
        }
        .padding(.vertical, 12)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private func pick(_ d: Date?) {
        Haptics.tap()
        withAnimation(.snappy(duration: 0.25)) { picked = d }
    }

}

/// A few choices in a row, one picked.
struct ChoiceBar<T: Hashable>: View {
    let all: [T]
    let name: (T) -> String
    /// What each is called in the UI tests, before its own name.
    let id: String
    let picked: T
    let fill: Color
    let pick: (T) -> Void

    var body: some View {
        HStack(spacing: 4) {
            ForEach(all, id: \.self) { s in
                Button {
                    Haptics.tap()
                    pick(s)
                } label: {
                    Text(name(s)).font(.ui(14, .medium)).foregroundStyle(s == picked ? Theme.text : Theme.muted)
                        .frame(maxWidth: .infinity).frame(height: 32)
                        .background(s == picked ? Color.white.opacity(0.12) : .clear, in: .capsule)
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(s == picked ? .isSelected : [])
                .accessibilityIdentifier("\(id).\(s)")
            }
        }
        .padding(3)
        .background(fill, in: .capsule)
    }
}

/// The bars: they fill the width, and slide when there are more. Each has its number, so there's no axis.
private struct DoneBars: View {
    let bars: [DoneBar]
    let picked: Date
    /// The bar with the first task: what's before it is only there to fill the width.
    let first: Date
    let label: (Date) -> (String, String)
    let name: (Date) -> String
    let pick: (Date) -> Void

    private static let height: CGFloat = 96
    private static let slot: CGFloat = 46

    var body: some View {
        let most = CGFloat(max(1, bars.map(\.n).max() ?? 1))
        GeometryReader { g in
            let inner = g.size.width - 20
            let fit = max(1, Int(inner / Self.slot)) // whole ones, so none is cut at the left
            let shown = bars.suffix(max(fit, bars.count - (bars.firstIndex { $0.start >= first } ?? 0)))
            ScrollViewReader { scroll in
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
            // "To today".
            .onChange(of: picked) { _, d in if d == bars.last?.start { withAnimation(.snappy) { scroll.scrollTo(d, anchor: .trailing) } } }
            }
        }
        .frame(height: Self.height + 66)
    }

    private func bar(_ b: DoneBar, _ most: CGFloat) -> some View {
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
struct DoneDays {
    private var counts: [Date: TaskDays.Day] = [:]
    private var every: [Date: [String: Int]] = [:]
    private let today: Date
    private let earliest: Date
    private let cal: Calendar

    /// More than any screen fits: the empty ones before the first task fill the width.
    private static let least = 40

    /// `project`: only its tasks.
    init(_ all: TaskDays, project: String? = nil, now: Date) {
        // The Mac's dates are Gregorian whatever the device's calendar is; the week begins as on the device.
        let cal = Self.calendar
        self.cal = cal
        today = cal.startOfDay(for: TaskRow.dayStart(now, cal))
        for d in all.days {
            guard let date = Self.date(d.day) else { continue }
            let day = cal.startOfDay(for: date), n = project.map { d.projects[$0] ?? 0 } ?? d.n
            every[day] = d.projects
            if n > 0 { counts[day] = TaskDays.Day(day: d.day, n: n, projects: d.projects) }
        }
        earliest = counts.keys.min() ?? today
    }

    private static var calendar: Calendar {
        var cal = Calendar(identifier: .gregorian)
        cal.timeZone = .current
        cal.firstWeekday = Calendar.current.firstWeekday
        return cal
    }

    /// The Mac's "2026-12-24".
    static func date(_ day: String) -> Date? {
        let p = day.split(separator: "-").compactMap { Int($0) }
        guard p.count == 3 else { return nil }
        return calendar.date(from: DateComponents(year: p[0], month: p[1], day: p[2]))
    }

    private func start(_ d: Date, _ s: DoneBar.Scale) -> Date { cal.dateInterval(of: s.unit, for: d)?.start ?? d }
    private func back(_ days: Int) -> Date { cal.startOfDay(for: cal.date(byAdding: .day, value: -days, to: today) ?? today) }

    func first(_ s: DoneBar.Scale) -> Date { start(earliest, s) }

    /// From the first task, or further back to fill the screen, up to now.
    func bars(_ s: DoneBar.Scale) -> [DoneBar] {
        var sums: [Date: DoneBar] = [:]
        for (day, d) in counts {
            let at = start(day, s)
            var b = sums[at] ?? DoneBar(start: at)
            b.n += d.n
            b.projects.merge(d.projects, uniquingKeysWith: +)
            sums[at] = b
        }
        let from = first(s), now = start(today, s)
        var out: [DoneBar] = [], i = 0
        while true {
            guard let d = cal.date(byAdding: s.unit, value: -i, to: now) else { break }
            let at = start(d, s)
            if at < from, out.count >= Self.least { break }
            out.append(sums[at] ?? DoneBar(start: at))
            i += 1
        }
        return out.reversed()
    }

    /// The day a task was finished on, and how many were.
    func day(_ done: Date) -> Date { cal.startOfDay(for: TaskRow.dayStart(done, cal)) }
    func count(_ day: Date) -> Int { counts[day]?.n ?? 0 }

    /// When a bar's time ends: at 5:00 after its last day.
    func end(_ d: Date, _ s: DoneBar.Scale) -> Date {
        let next = cal.date(byAdding: s.unit, value: 1, to: d) ?? d
        return cal.date(bySettingHour: 5, minute: 0, second: 0, of: next) ?? next
    }

    var week: Int { (0..<7).reduce(0) { $0 + (counts[back($1)]?.n ?? 0) } }
    var total: Int { counts.values.reduce(0) { $0 + $1.n } }

    /// A bar's projects; nil: the one going on now. Of all projects, also when only one is shown.
    func projects(_ d: Date?, _ s: DoneBar.Scale) -> [String: Int] {
        let at = d ?? start(today, s)
        return every.reduce(into: [:]) { if start($1.key, s) == at { $0.merge($1.value, uniquingKeysWith: +) } }
    }

    // MARK: Words

    private func date(_ template: String, _ d: Date) -> String { Language.shared.dates(template).string(from: d) }

    /// Below a bar: "Thu" and "24"; a week's first day, "21" and "Dec"; "Dec" and the year.
    func label(_ d: Date, _ s: DoneBar.Scale) -> (String, String) {
        switch s {
        case .days: (date("EEE", d), "\(cal.component(.day, from: d))")
        case .weeks: ("\(cal.component(.day, from: d))", date("LLL", d))
        case .months: (date("LLL", d), String(cal.component(.year, from: d)))
        }
    }

    /// A day in the list: "Today", "Yesterday", "Tuesday, 22 December", with the year if it's another.
    func title(_ d: Date) -> String {
        if d == today { return tr("Today", "Сегодня") }
        if d == back(1) { return tr("Yesterday", "Вчера") }
        return capital(date(cal.component(.year, from: d) == cal.component(.year, from: today) ? "EEEEdMMMM" : "dMMMMy", d))
    }

    func name(_ d: Date, _ s: DoneBar.Scale) -> String {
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

/// The last two weeks in small bars, today's the bright one, on the main screen's block and over Done today: the way to
/// the history, no numbers. Today's is the count beside it, not the Mac's days, which are asked for once a day.
struct LatelyBars: View {
    let days: [Int]
    var height: CGFloat = 24
    var spacing: CGFloat = 3

    var body: some View {
        let most = CGFloat(max(1, days.max() ?? 1))
        HStack(alignment: .bottom, spacing: spacing) {
            ForEach(Array(days.enumerated()), id: \.offset) { i, n in
                RoundedRectangle(cornerRadius: min(3, height / 10), style: .continuous)
                    .fill(n == 0 ? Theme.faint.opacity(0.6) : Theme.accent.opacity(i == days.count - 1 ? 1 : 0.45))
                    .frame(height: n == 0 ? 2 : max(3, height * CGFloat(n) / most))
                    .frame(maxWidth: .infinity)
            }
        }
        .frame(height: height, alignment: .bottom)
        .accessibilityHidden(true)
    }
}

extension TaskDays {
    /// The last 14 days, `today` finished in the one going on.
    func lately(_ today: Int, now: Date) -> [Int] {
        DoneDays(self, now: now).bars(.days).suffix(14).dropLast().map(\.n) + [today]
    }
}
