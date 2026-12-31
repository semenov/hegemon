import Foundation

/// What goes by the clock (backend/schedules.go): in its time an ordinary task of its project, in the chat over all of them a message.
/// Made by words in the chat; here it's looked at, paused, changed and deleted.
struct Schedule: Decodable, Identifiable, Equatable, Sendable {
    var id: String
    var chat: String
    var project: String
    var title: String
    var text: String
    /// "09:00", by the computer's clock.
    var at: [String]?
    /// 1 is Monday; neither these nor `dates`: every day.
    var days: [Int]?
    var dates: [Int]?
    /// Unix ms, instead of the three above.
    var once: Double?
    var next: Double?
    var paused: Bool?
    var readonly: Bool?
    @RowByRow var runs: [Run] = []
    var place: String { project.isEmpty ? ChatMeta.planning : project }

    struct Run: Decodable, Equatable, Sendable, Identifiable {
        var due: Double
        var at: Double
        var task: String?
        var key: String?
        var stage: String?
        /// Passed over: this task, of the run before, wasn't finished.
        var over: String?
        var id: Double { at }
        var date: Date { Date(timeIntervalSince1970: at / 1000) }
        /// When it was to be, if it came later: the computer slept.
        var late: Date? { at - due > 300_000 ? Date(timeIntervalSince1970: due / 1000) : nil }
    }

    var isPaused: Bool { paused == true }

    /// "On weekdays at 09:00".
    var rule: String { When(self).words }

    /// "tomorrow at 09:00".
    var nextWords: String {
        if isPaused { return tr("Paused", "На паузе") }
        guard let next else { return "" }
        return Self.moment(Date(timeIntervalSince1970: next / 1000))
    }

    static func moment(_ d: Date, now: Date = .now) -> String {
        let clock = TimeStamp.clock(d), c = Calendar.current
        if c.isDate(d, inSameDayAs: now) { return tr("today at \(clock)", "сегодня в \(clock)") }
        if let t = c.date(byAdding: .day, value: 1, to: now), c.isDate(d, inSameDayAs: t) { return tr("tomorrow at \(clock)", "завтра в \(clock)") }
        return Language.shared.dates("EEEdMMM").string(from: d) + ", " + clock
    }

    /// When it is, as one changes it.
    struct When: Equatable {
        enum Kind: CaseIterable { case daily, weekly, monthly, once }
        var kind: Kind
        var times: [String]
        var days: Set<Int>
        var dates: Set<Int>
        var once: Date

        init(_ s: Schedule) {
            kind = s.once != nil ? .once : s.days?.isEmpty == false ? .weekly : s.dates?.isEmpty == false ? .monthly : .daily
            times = s.at ?? ["09:00"]
            days = Set(s.days ?? [])
            dates = Set(s.dates ?? [])
            once = s.once.map { Date(timeIntervalSince1970: $0 / 1000) } ?? Calendar.current.date(byAdding: .day, value: 1, to: .now) ?? .now
        }

        /// Nothing is missing.
        var isWhole: Bool {
            switch kind {
            case .once: once > .now
            case .daily: !times.isEmpty
            case .weekly: !times.isEmpty && !days.isEmpty
            case .monthly: !times.isEmpty && !dates.isEmpty
            }
        }

        var body: [String: Any] {
            if kind == .once { return ["once": Int(once.timeIntervalSince1970 * 1000)] }
            return ["at": times, "days": kind == .weekly ? days.sorted() : [], "dates": kind == .monthly ? dates.sorted() : []]
        }

        /// 1 is Monday.
        static func day(_ n: Int) -> String {
            let f = Language.shared.dates("EEE")
            return f.shortStandaloneWeekdaySymbols[n % 7]
        }

        var words: String {
            if kind == .once { return tr("Once, ", "Один раз, ") + Schedule.moment(once) }
            let on: String
            switch days.sorted() {
            case _ where kind == .daily: on = tr("Every day", "Каждый день")
            case [1, 2, 3, 4, 5] where kind == .weekly: on = tr("On weekdays", "По будням")
            case [6, 7] where kind == .weekly: on = tr("On weekends", "По выходным")
            case let l where kind == .weekly: on = l.map(Self.day).joined(separator: ", ")
            default:
                let l = dates.sorted().map(String.init).joined(separator: ", ")
                on = tr("Every month on \(l)", "Каждый месяц, числа: \(l)")
            }
            return on + tr(" at ", " в ") + times.joined(separator: ", ")
        }
    }
}

extension AppStore {
    /// A call about one of them: nil, or what's wrong. What came of it comes with the list.
    func scheduleCall(_ method: String, _ id: String, _ more: String = "", _ body: [String: Any]? = nil) async -> String? {
        do { _ = try await call(method, "/api/schedules/\(id)\(more)", body: body); return nil } catch { return error.localizedDescription }
    }
}
