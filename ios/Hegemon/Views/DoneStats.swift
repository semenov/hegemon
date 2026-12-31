import SwiftUI

/// How the tasks go, counted on the Mac over all of them (backend/task_stats.go). Times in ms; what would say what's
/// usual is 0 or missing while too few are done.
struct TaskStats: Decodable, Equatable {
    struct Week: Decodable, Equatable { let week: String; let n: Int; let total: Double }
    struct Parts: Decodable, Equatable { let queue, work, merge, you, other: Double }
    struct Best: Decodable, Equatable { let n: Double; let day: String }
    struct Row: Decodable, Equatable, Identifiable {
        let name: String
        let n: Int
        let work: Double
        var id: String { name }
    }
    let since: String
    let done: Int
    let total, queue, work, low, high: Double
    let weeks: [Week]
    let parts: Parts?
    let mergeSince: String?
    let agents, clock: Double
    let most: Int
    let bestDone, bestHours, longest: Best?
    let asked, broke, reopened: Int
    let projects, models: [Row]

    private enum CodingKeys: String, CodingKey {
        case since, done, total, queue, work, low, high, weeks, parts, agents, clock, most, longest, asked, broke, reopened, projects, models
        case mergeSince = "merge_since", bestDone = "best_done", bestHours = "best_hours"
    }

    /// As on the Mac: with fewer nothing is said of what's usual.
    static let enough = 10
}

enum TaskSpan {
    /// "38m", "1.4h", "38h": a time as long as a task or a week of them.
    static func short(_ ms: Double) -> String {
        let m = ms / 60000
        if m < 1 { return tr("<1m", "<1 мин") }
        if m < 99.5 { return tr("\(Int(m.rounded()))m", "\(Int(m.rounded())) мин") }
        return hours(m / 60)
    }

    private static func hours(_ h: Double) -> String {
        var s = h < 9.95 ? String(format: "%.1f", h) : "\(Int(h.rounded()))"
        if s.hasSuffix(".0") { s.removeLast(2) }
        return tr("\(Language.shared.decimal(s))h", "\(Language.shared.decimal(s)) ч")
    }

    private static let dash = "\u{2060}–\u{2060}" // no line ends at it

    /// "5–20m", "30m–2h", of minutes.
    static func range(_ low: Int, _ high: Int) -> String {
        let span = "\(low)\(dash)\(high)"
        if high < 90 { return tr("\(span)m", "\(span) мин") }
        let to = hours(Double(high) / 60)
        if low < 60 { return tr("\(low)m", "\(low) мин") + dash + to }
        return hours(Double(low) / 60).filter { !$0.isLetter && !$0.isWhitespace } + dash + to
    }
}

/// The statistics of tasks (the user, Dec 25, who picked them as a tab of the history): how long they take, where the
/// time goes, the agents' hours, how many needed the user, by project and by model.
struct DoneStats: View {
    @Environment(AppStore.self) private var store
    @Environment(\.horizontalSizeClass) private var width
    @State private var period = Period.week
    @State private var got: [Period: TaskStats] = [:]
    @State private var problem: String?
    @State private var allProjects = false

    enum Period: Int, CaseIterable {
        case week = 7, month = 30, all = 0
        var name: String {
            switch self {
            case .week: tr("7 days", "7 дней")
            case .month: tr("30 days", "30 дней")
            case .all: tr("All time", "Всё время")
            }
        }
    }

    /// Asked again when one is finished, or the Mac is back.
    private struct Ask: Equatable { let period: Period; let done: [String]; let online: Bool }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 10) {
                periods
                if let s = got[period], !s.since.isEmpty { cards(s) }
            }
            .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 24)
            .readable()
        }
        .overlay { if got[period]?.since.isEmpty != false { empty } }
        .background(Theme.ground)
        .task(id: Ask(period: period, done: store.allTasks.filter { $0.todo.status == .done }.map(\.id), online: store.connection == .online)) {
            let p = period
            do {
                let s = try await store.loadTaskStats(days: p.rawValue)
                withAnimation(got[p] == nil ? nil : .snappy(duration: 0.25)) { got[p] = s }
                problem = nil
            } catch {
                if !Task.isCancelled { problem = error.localizedDescription }
            }
        }
    }

    private var periods: some View {
        HStack(spacing: 8) {
            ForEach(Period.allCases, id: \.self) { p in
                let on = p == period
                Button {
                    Haptics.tap()
                    period = p
                } label: {
                    Text(p.name).font(.ui(14, .medium)).foregroundStyle(on ? Theme.text : Theme.muted).lineLimit(1)
                        .padding(.horizontal, 13).frame(height: 36)
                        .background(on ? Color.white.opacity(0.16) : Theme.raised, in: .capsule)
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
                .accessibilityIdentifier("stats.period.\(p)")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder private var empty: some View {
        Group {
            if got[period] != nil {
                Text(tr("Once tasks are done, it's here how they went.", "Когда будут сделанные задачи, здесь будет видно, как они шли."))
            } else if let problem {
                Text(problem)
            } else {
                ProgressView().tint(Theme.muted)
            }
        }
        .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).padding(32)
        .accessibilityIdentifier("stats.empty")
    }

    // MARK: The cards

    @ViewBuilder private func cards(_ s: TaskStats) -> some View {
        note(many(s.done) + " · " + tr("counted since \(day(s.since))", "считается с \(day(s.since))"))
            .padding(.horizontal, 4).padding(.bottom, 2)
            .accessibilityIdentifier("stats.since")
        time(s)
        if let p = s.parts { goes(p, s.mergeSince) }
        if s.agents > 0 { agents(s) }
        if s.done > 0 {
            alone(s)
            rows(tr("By project", "По проектам"), s.projects, "project", Theme.violet)
            rows(tr("By model", "По моделям"), s.models, "model", Theme.text,
                 tr("Harder tasks go to stronger models, so this isn't a race.", "Сильным моделям достаются задачи труднее, так что это не соревнование."))
        }
    }

    private func many(_ n: Int) -> String {
        tr(n == 1 ? "1 task done" : "\(n) tasks done", Hegemon.many(n, "задача сделана", "задачи сделано", "задач сделано"))
    }

    private func time(_ s: TaskStats) -> some View {
        card(tr("How long a task takes", "Сколько занимает задача"), "time") {
            let few = tr("Too few tasks to say: it takes \(TaskStats.enough).", "Задач пока мало, чтобы судить: нужно \(TaskStats.enough).")
            if s.parts == nil, s.work == 0 {
                note(few)
            } else {
                HStack(alignment: .top, spacing: 8) {
                    number(s.parts == nil ? "—" : TaskSpan.short(s.total), tr("request to done", "от просьбы до готового"))
                    number(s.parts == nil ? "—" : TaskSpan.short(s.queue), tr("in the queue", "в очереди"))
                    number(s.work == 0 ? "—" : TaskSpan.short(s.work), tr("work", "работа"))
                }
                if s.weeks.filter({ $0.total > 0 }).count > 1 { weeks(Array(s.weeks.suffix(8))) }
                note(tr("Half the tasks take less.", "Половина задач занимает меньше.")
                    + (s.work == 0 ? "" : " " + tr("Half of them are worked on for \(TaskSpan.range(minutes(s.low), max(minutes(s.low) + 1, minutes(s.high)))).",
                                                     "Работа над половиной из них идёт \(TaskSpan.range(minutes(s.low), max(minutes(s.low) + 1, minutes(s.high)))).")))
            }
        }
    }

    private func minutes(_ ms: Double) -> Int { max(1, Int((ms / 60000).rounded())) }

    /// From the request to done, week by week, of all the time whatever the period.
    private func weeks(_ weeks: [TaskStats.Week]) -> some View {
        let most = weeks.map(\.total).max() ?? 1
        // The unit is in the title: with it the numbers run into each other.
        let long = most >= 99.5 * 60000
        let value = { (ms: Double) in
            let s = long ? String(format: "%.1f", ms / 3600_000) : "\(max(1, Int((ms / 60000).rounded())))"
            return Language.shared.decimal(s)
        }
        return VStack(alignment: .leading, spacing: 8) {
            Text(long ? tr("Request to done, by week, hours", "От просьбы до готового по неделям, ч")
                : tr("Request to done, by week, minutes", "От просьбы до готового по неделям, мин")).font(.ui(13)).foregroundStyle(Theme.muted)
            HStack(alignment: .bottom, spacing: 0) {
                ForEach(Array(weeks.enumerated()), id: \.element.week) { i, w in
                    let on = i == weeks.count - 1, d = DoneDays.date(w.week) ?? .now
                    VStack(spacing: 0) {
                        Text(w.total > 0 ? value(w.total) : "—").font(.ui(12, on ? .semibold : .regular)).foregroundStyle(on ? Theme.text : Theme.muted)
                            .lineLimit(1).minimumScaleFactor(0.6).padding(.bottom, 4)
                        UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4)
                            .fill(w.total > 0 ? Theme.accent.opacity(on ? 1 : 0.45) : Theme.faint.opacity(0.6))
                            .frame(width: 22, height: w.total > 0 ? max(4, 64 * w.total / most) : 2)
                        Text(Language.shared.dates("d").string(from: d)).foregroundStyle(on ? Theme.text : Theme.muted).padding(.top, 7)
                        Text(Language.shared.dates("LLL").string(from: d)).foregroundStyle(on ? Theme.muted : Theme.faint)
                    }
                    .font(.ui(11.5)).lineLimit(1)
                    .padding(.horizontal, 2)
                    .frame(maxWidth: .infinity)
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel(tr("Week of \(day(w.week))", "Неделя с \(day(w.week))") + ": " + (w.total > 0 ? TaskSpan.short(w.total) : tr("too few tasks", "мало задач")))
                    .accessibilityIdentifier("stats.week")
                }
            }
        }
        .padding(.top, 4)
    }

    private struct Part: Identifiable { let id: String; let name: String; let ms: Double; let color: Color }

    private func goes(_ p: TaskStats.Parts, _ since: String?) -> some View {
        let parts = [Part(id: "queue", name: tr("In the queue", "В очереди"), ms: p.queue, color: Theme.link),
                     Part(id: "work", name: tr("Work", "Работа"), ms: p.work, color: Theme.accent),
                     Part(id: "merge", name: tr("Waiting to merge", "Ждёт слияния"), ms: p.merge, color: Theme.violet),
                     Part(id: "you", name: tr("Waiting for you", "Ждёт вас"), ms: p.you, color: Theme.attention),
                     Part(id: "other", name: tr("Limits and other waits", "Лимиты и другие ожидания"), ms: p.other, color: Theme.muted)].filter { $0.ms > 0 }
        let all = max(1, parts.reduce(0) { $0 + $1.ms })
        return card(tr("Where the time goes", "Куда уходит время"), "goes") {
            GeometryReader { g in
                let room = g.size.width - 2 * CGFloat(parts.count - 1)
                // The thin ones are kept wide enough to see; the widest gives them the room.
                let widths = parts.map { max(4, room * $0.ms / all) }
                let over = widths.reduce(0, +) - room, top = widths.max() ?? 0
                HStack(spacing: 2) {
                    ForEach(Array(parts.enumerated()), id: \.element.id) { i, x in
                        RoundedRectangle(cornerRadius: 3).fill(x.color).frame(width: max(0, widths[i] == top ? top - over : widths[i]))
                    }
                }
            }
            .frame(height: 16)
            .accessibilityHidden(true)
            VStack(spacing: 8) {
                ForEach(parts) { x in
                    let share = (100 * x.ms / all).rounded()
                    HStack(spacing: 9) {
                        RoundedRectangle(cornerRadius: 3).fill(x.color).frame(width: 10, height: 10)
                        Text(x.name).foregroundStyle(Theme.text)
                        Spacer(minLength: 8)
                        Text(share < 1 ? "<1%" : "\(Int(share))%").fontWeight(.semibold).monospacedDigit().foregroundStyle(Theme.text)
                    }
                    .font(.ui(14.5)).lineLimit(1)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("stats.part.\(x.id)")
                }
            }
            if let since {
                note(tr("Waiting to merge is counted since \(day(since)); before that it's in the work.", "Ожидание слияния считается с \(day(since)), раньше оно входило в работу."))
            }
        }
    }

    private func agents(_ s: TaskStats) -> some View {
        card(tr("Agents at work", "Работа агентов"), "agents") {
            HStack(alignment: .top, spacing: 8) {
                number(TaskSpan.short(s.agents), tr("of work", "работы"))
                number(TaskSpan.short(s.clock), tr("on the clock", "по часам"))
                number("\(s.most)", tr("at once at most", "максимум сразу"))
            }
            Theme.line.frame(height: 1)
            VStack(spacing: 8) {
                if let b = s.bestDone { record(tr("Most done in a day", "Больше всего за день"), "\(Int(b.n))", b.day) }
                if let b = s.bestHours { record(tr("Most hours in a day", "Больше всего часов за день"), TaskSpan.short(b.n), b.day) }
                if let b = s.longest { record(tr("The longest task", "Самая долгая задача"), TaskSpan.short(b.n), b.day) }
            }
        }
    }

    private func record(_ name: String, _ value: String, _ when: String) -> some View {
        HStack(spacing: 8) {
            Text(name).foregroundStyle(Theme.text).minimumScaleFactor(0.8)
            Spacer(minLength: 4)
            Text(value).fontWeight(.semibold).monospacedDigit().foregroundStyle(Theme.text).fixedSize()
            Text(day(when, "dMMM")).foregroundStyle(Theme.muted).minimumScaleFactor(0.8).frame(width: 66, alignment: .trailing)
        }
        .font(.ui(14.5)).lineLimit(1)
        .accessibilityElement(children: .combine)
    }

    private func alone(_ s: TaskStats) -> some View {
        let share = Double(s.done - s.asked) / Double(max(1, s.done))
        return card(tr("On their own", "Самостоятельность"), "alone") {
            if s.done >= TaskStats.enough {
                HStack(spacing: 14) {
                    Text("\(Int((100 * share).rounded()))%").font(.ui(24, .semibold)).foregroundStyle(Theme.text)
                        .accessibilityIdentifier("stats.share")
                    Text(tr("done without a question to you", "сделаны без вопросов к вам")).font(.ui(14)).foregroundStyle(Theme.muted)
                }
                GeometryReader { g in
                    Capsule().fill(Theme.line)
                    Capsule().fill(Theme.accent).frame(width: g.size.width * share)
                }
                .frame(height: 8)
                .accessibilityHidden(true)
            }
            VStack(spacing: 8) {
                count(tr("Asked you", "Спрашивали вас"), s.asked)
                count(tr("Didn't go through", "Не получились"), s.broke)
                count(tr("Came back for more", "Возвращались на доработку"), s.reopened)
            }
        }
    }

    private func count(_ name: String, _ n: Int) -> some View {
        HStack {
            Text(name).foregroundStyle(Theme.text)
            Spacer(minLength: 8)
            Text("\(n)").fontWeight(.semibold).monospacedDigit().foregroundStyle(n == 0 ? Theme.muted : Theme.text)
        }
        .font(.ui(14.5)).lineLimit(1)
        .accessibilityElement(children: .combine)
    }

    /// A model comes by its id: "claude-opus-5-6" is "Opus 5.6" everywhere else.
    private func named(_ r: TaskStats.Row, _ id: String) -> String {
        id == "model" && (r.name.hasPrefix("claude-") || Engine(r.name) != .claude) ? Models.label((r.name, nil), list: store.models) : r.name
    }

    private func rows(_ title: String, _ all: [TaskStats.Row], _ id: String, _ color: Color, _ more: String? = nil) -> some View {
        let most = Double(all.first?.n ?? 1), shown = allProjects || all.count <= 7 ? all : Array(all.prefix(6))
        return card(title, id, tr("done · usual work", "сделано · обычно работы")) {
            VStack(spacing: 8) {
                ForEach(shown) { r in
                    HStack(spacing: 8) {
                        Text(named(r, id)).foregroundStyle(color).truncationMode(.middle).minimumScaleFactor(0.75)
                            .frame(width: width == .regular ? 220 : 128, alignment: .leading)
                        GeometryReader { g in
                            RoundedRectangle(cornerRadius: 3).fill(Theme.accent.opacity(0.45))
                                .frame(width: max(4, g.size.width * Double(r.n) / most), height: 8)
                                .frame(maxHeight: .infinity)
                        }
                        Text("\(r.n)").fontWeight(.semibold).monospacedDigit().foregroundStyle(Theme.text).fixedSize()
                        Text(r.work > 0 ? TaskSpan.short(r.work) : "—").foregroundStyle(r.work > 0 ? Theme.muted : Theme.faint)
                            .minimumScaleFactor(0.8).frame(width: 58, alignment: .trailing)
                    }
                    .font(.ui(14.5)).lineLimit(1)
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel("\(named(r, id)): \(r.n)" + (r.work > 0 ? ", " + TaskSpan.short(r.work) : ""))
                    .accessibilityIdentifier("stats.\(id)")
                }
            }
            if shown.count < all.count {
                Button {
                    Haptics.tap()
                    withAnimation(.snappy(duration: 0.25)) { allProjects = true }
                } label: {
                    Text(tr("Show all \(all.count)", "Показать все \(all.count)")).font(.ui(14, .medium)).foregroundStyle(Theme.link)
                        .frame(maxWidth: .infinity, alignment: .leading).frame(height: 32).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("stats.all")
            }
            let few = all.contains { $0.n < TaskStats.enough } ? tr("No time where fewer than \(TaskStats.enough) are done.", "Где сделано меньше \(TaskStats.enough), времени нет.") : nil
            let words = [few, more].compactMap { $0 }.joined(separator: " ")
            if !words.isEmpty { note(words) }
        }
    }

    // MARK: Pieces

    private func card(_ title: String, _ id: String, _ right: String = "", @ViewBuilder _ content: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .firstTextBaseline) {
                Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    .accessibilityAddTraits(.isHeader)
                    .accessibilityIdentifier("stats.card.\(id)")
                Spacer(minLength: 8)
                Text(right).font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .lineLimit(1)
            content()
        }
        .padding(.horizontal, 16).padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private func number(_ value: String, _ name: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(value).font(.ui(24, .semibold)).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.7)
            Text(name).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(2).fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("stats.number")
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
    }

    /// "December 23", "23 декабря".
    private func day(_ s: String, _ template: String = "dMMMM") -> String {
        DoneDays.date(s).map { Language.shared.dates(template).string(from: $0) } ?? s
    }
}
