import SwiftUI

// The agents on the Mac: the panel over the list with what's used of their limits, and their half of the screen it
// opens (UsageView): what's installed, signed in, will the limits last, and what to do where something is missing (the
// user asked, Dec 24, in place of a bare ring with Claude's 5 hours; one screen with the usage since Dec 31). Whoever has only one agent, or
// none, sees that and no more: nothing here assumes which ones there are.

/// An agent as the Mac found it (agents.go).
struct AgentInfo: Codable, Equatable, Sendable {
    var id: String
    var state: String // ready | signed_out | no_plan | closed | absent | unknown
    var plan: String?
    var metered: Bool?
    var openrouter: Bool?
    /// What to type for it in a terminal there, where its name alone may not be found.
    var program: String?
    /// When it has to be signed in to anew, unix ms, where its program says (backend/agent_login.go).
    var signinEnds: Double?

    enum CodingKeys: String, CodingKey { case id, state, plan, metered, openrouter, program, signinEnds = "signin_ends" }
}

/// One agent with what's known of it.
struct Agent: Identifiable {
    enum State: Equatable { case ready, signedOut, noPlan, closed, absent, unknown }
    let engine: Engine
    var state: State
    var plan: String?
    /// Paid by use, with a key: no limits.
    var metered = false
    var openRouter = false
    var signInEnds: Double?
    var id: Engine { engine }
    /// Its sign-in ends in days: by which day. It may end up to three days before the one named.
    var endsSoon: Date? {
        guard state == .ready, let e = signInEnds.map({ Date(timeIntervalSince1970: $0 / 1000) }), e.timeIntervalSinceNow < 6 * 86400 else { return nil }
        return e
    }
}

/// How much of an agent's limits is used, for the panel: a part for each limit of its own (Antigravity's
/// Gemini and Claude). It's the session's, the 5 hours (the user, Dec 24: by the tightest window it was mostly the
/// week, and nobody could tell which). A longer one takes its place, named, when 80% of it is gone, more than of the
/// session's: it would stop the agent unexpectedly; or where the plan has no 5 hours. A model's own week isn't here.
struct AgentGauge: Identifiable {
    struct Part {
        var used: Double?
        /// Which window it is, "wk", and in full for VoiceOver, when it isn't the session.
        var tag: String?, window: String?, resets: Date?
        /// The bars' (UsageForecast).
        var color = Theme.accent
        /// The window itself; nil when nothing is known of it.
        var of: UsageReport.Window?

        init() {}
        /// A ring of one window's own (UsageCell).
        init(only w: UsageReport.Window) { (used, resets, color, of) = (w.known, w.resetsAt, UsageForecast.ring(w), w) }
        init(_ windows: [UsageReport.Window]) {
            let all = windows.filter { $0.group?.isEmpty != false }
            let session = all.first(where: \.isShort)
            let long = all.filter { !$0.isShort && $0.known != nil }.max { $0.used < $1.used }
            let used = session?.known
            if let long, session == nil || long.used >= 0.8 && long.used > (used ?? 0) {
                (self.used, of) = (long.used, long)
                (tag, window, resets, color) = (UsageForecast.tag(long), UsageForecast.title(long), long.resetsAt, UsageForecast.ring(long))
            } else if let session, let used {
                (self.used, of) = (used, session)
                (resets, color) = (session.resetsAt, UsageForecast.ring(session))
            }
        }
    }
    let engine: Engine
    var parts: [Part] = []
    var balance: Balance?
    var metered = false
    var id: Engine { engine }

    var worst: Part? { parts.max { ($0.used ?? -1) < ($1.used ?? -1) } }
    var text: String {
        if let balance { return BalanceCoin.dollars(balance.left) }
        if metered { return "API" }
        return worst?.used.map(ChatView.percent) ?? "—"
    }
    var color: Color {
        if let balance { return balance.runwayColor == Theme.accent ? Theme.text : balance.runwayColor }
        guard let w = worst, w.used != nil else { return Theme.muted }
        return w.color == Theme.accent ? Theme.text : w.color
    }
    /// "used" is said once, by the panel's title; VoiceOver hears each cell alone.
    var spoken: String {
        if balance != nil { return engine.name + ": " + tr("balance ", "баланс ") + text }
        if metered { return engine.name + ": " + tr("paid by use", "оплата по расходу") }
        return engine.name + ": " + (worst?.used == nil ? tr("limits not known yet", "лимиты пока неизвестны") : tr("\(text) used", "занято \(text)") + (worst?.window.map { ", " + $0 } ?? ""))
    }

    init(_ engine: Engine, _ part: Part) { (self.engine, parts) = (engine, [part]) }

    @MainActor init(_ a: Agent, _ store: AppStore, at now: Date) {
        engine = a.engine
        switch a.engine {
        case .openCode:
            if store.goLimits != nil { parts = [Part(store.windows("OpenCode Go", at: now))] }
            else if let b = store.balance { balance = b }
        case _ where a.metered: metered = true
        case .claude: parts = [Part(store.windows("Claude", at: now))]
        case .codex: parts = [Part(store.windows("Codex", at: now))]
        case .antigravity:
            parts = ["gemini", "others"].map { store.windows("Antigravity · " + $0, at: now) }.filter { !$0.isEmpty }.map(Part.init)
        }
        if parts.isEmpty { parts = [Part()] }
    }
}

extension Agent {
    /// Why nothing can be started on it; nil when something can, or it hasn't said.
    var missing: String? {
        switch state {
        case .ready, .unknown, .absent: nil
        case .signedOut: tr("sign in needed", "нужен вход")
        case .noPlan: tr("no subscription", "нет подписки")
        case .closed: tr("closed", "доступ закрыт")
        }
    }
}

extension AppStore {
    /// All four, in one order. A server from before it told of them, and one that hasn't asked yet: those whose limits
    /// are known are there.
    var agentList: [Agent] {
        Engine.allCases.map { e in
            let id = e == .openCode ? "opencode" : e.name.lowercased()
            let known: Bool = switch e {
            case .claude: limits != nil
            case .codex: codexLimits != nil
            case .openCode: goLimits != nil || balance != nil
            case .antigravity: antigravityLimits != nil
            }
            guard let i = agents?.first(where: { $0.id == id }), i.state != "unknown" else {
                return Agent(engine: e, state: known ? .ready : .unknown, openRouter: balance != nil)
            }
            let state: Agent.State = switch i.state {
            case "ready": .ready
            case "signed_out": .signedOut
            case "no_plan": .noPlan
            case "closed": .closed
            case "absent": .absent
            default: .unknown
            }
            return Agent(engine: e, state: state, plan: i.plan, metered: i.metered == true, openRouter: i.openrouter == true, signInEnds: i.signinEnds)
        }
    }

    /// Whether there's anything to show: an agent, or the certainty that there's none.
    var agentsKnown: Bool {
        let all = agentList
        return listLoaded && (all.contains { $0.state == .ready } || !all.contains { $0.state == .unknown })
    }

    /// "Claude, Codex", or how many when they don't fit in a line.
    var agentsWord: String {
        let ready = agentList.filter { $0.state == .ready }.map(\.engine.name)
        return ready.isEmpty ? tr("None connected", "Не подключены") : ready.count < 3 ? ready.joined(separator: ", ") : tr("\(ready.count) connected", "Подключено: \(ready.count)")
    }
}

// MARK: The panel over the list

/// A card's title that is a button: a tile with an icon, the title, how things are, an arrow in a circle. The same over both cards on the
/// main screen, the usage and the tasks (the user, Dec 31: "they're too small", "important elements": the ways there were a word of 13 points).
struct HomeHead: View {
    let icon: String
    let title: String
    let tint: Color
    var note = ""
    var noteColor = Theme.muted
    private let k = ChatRow.k
    /// The system's text size: the text grows by itself, what's around it by this.
    @ScaledMetric(relativeTo: .body) private var grown = 1.0

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: icon).font(.ui(13.5 * k, .semibold)).foregroundStyle(tint)
                .frame(width: 30 * k * grown, height: 30 * k * grown)
                .background(tint.opacity(0.15), in: .rect(cornerRadius: 9, style: .continuous))
            Text(title).font(.ui(17 * k, .semibold)).foregroundStyle(Theme.text).fixedSize()
            Spacer(minLength: 6)
            Text(note).font(.ui(13.5 * k, .medium)).foregroundStyle(noteColor).lineLimit(1).minimumScaleFactor(0.6)
            Image(systemName: "chevron.right").font(.ui(11.5 * k, .bold)).foregroundStyle(Theme.text)
                .frame(width: 28 * k * grown, height: 28 * k * grown)
                .background(Theme.text.opacity(0.1), in: .circle)
        }
        .padding(.leading, 12).padding(.trailing, 12)
        .frame(height: 44 * k * grown)
        .contentShape(Rectangle())
    }
}

/// A part of a card answers the finger.
struct CardPress: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(Theme.text.opacity(configuration.isPressed ? 0.07 : 0))
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

/// The usage: a card like the tasks', with a ring for each agent in place of the numbers. Without a background (the user's pick, Dec 24) nobody
/// saw that it can be tapped.
struct AgentsPanel: View {
    @Environment(AppStore.self) private var store
    let open: () -> Void
    private let k = ChatRow.k
    @ScaledMetric(relativeTo: .body) private var grown = 1.0
    @Environment(\.dynamicTypeSize) private var type
    /// With the system's large text the cells go one under another, each with the card's width.
    private var tall: Bool { type >= .xxLarge }

    var body: some View {
        TimelineView(.everyMinute) { t in
            let all = store.agentList
            let gauges = all.filter { $0.state == .ready }.map { AgentGauge($0, store, at: t.date) }
            let cells = UsageCell.all(all.filter { $0.state == .ready }, gauges, store, at: t.date)
            let verdict = head(gauges, store.limitsInShort(at: t.date))
            Button(action: open) {
                VStack(spacing: 0) {
                    if gauges.isEmpty { invitation(all).padding(.leading, 12).padding(.trailing, 12).padding(.vertical, 13) }
                    else {
                        HomeHead(icon: "chart.bar.fill", title: tr("Usage", "Расход"), tint: Theme.accent, note: tall ? "" : verdict.0, noteColor: verdict.1)
                        if tall, !verdict.0.isEmpty {
                            Text(verdict.0).font(.ui(13.5 * k, .medium)).foregroundStyle(verdict.1).multilineTextAlignment(.leading)
                                .frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 12).padding(.bottom, 8)
                        }
                        Group { if cells.isEmpty { rings(gauges) } else { self.cells(cells) } }
                            .padding(.horizontal, 1...2 ~= cells.count || tall && !cells.isEmpty ? 12 : 4).padding(.top, 1).padding(.bottom, 10)
                    }
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(CardPress())
            .dynamicTypeSize(...DynamicTypeSize.accessibility3)
            .background(Theme.raised)
            .clipShape(.rect(cornerRadius: 18, style: .continuous))
            .accessibilityElement(children: .ignore)
            .accessibilityLabel((gauges.isEmpty ? tr("Agents. None connected", "Агенты. Не подключены") : tr("Limits. ", "Лимиты. ") + (cells.isEmpty ? gauges.map(\.spoken) : cells.map(\.spoken)).joined(separator: ". ") + (verdict.0.isEmpty ? "" : ". " + verdict.0)))
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("list.agents")
        }
    }

    /// Four: a ring for each, over the tasks' numbers.
    private func rings(_ gs: [AgentGauge]) -> some View {
        HStack(alignment: .top, spacing: 0) {
            ForEach(gs) { g in
                VStack(spacing: 4) {
                    AgentRing(gauge: g, size: 42 * k * min(grown, 1.6))
                    HStack(spacing: 3) {
                        Text(g.engine.name).font(.ui(12.5 * k)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.75)
                        if let tag = g.worst?.tag {
                            Text(tag).font(.ui(11 * k, .medium)).foregroundStyle(g.color == Theme.text ? Theme.muted : g.color).lineLimit(1).fixedSize()
                        }
                    }
                }
                .frame(maxWidth: .infinity)
            }
        }
    }

    /// Fewer: what's in the rings is said beside them, or under them where there are three.
    private func cells(_ cs: [UsageCell]) -> some View {
        let under = cs.count > 2 && !tall
        let row = tall ? AnyLayout(VStackLayout(alignment: .leading, spacing: 10)) : AnyLayout(HStackLayout(alignment: under ? .top : .center, spacing: under ? 0 : 12))
        return row {
            ForEach(cs) { c in
                if under {
                    VStack(spacing: 4) {
                        if let g = c.gauge { AgentRing(gauge: g, size: 42 * k * grown) }
                        VStack(spacing: 1) { words(c, 13, 1) }
                    }
                    .padding(.horizontal, 3)
                    .frame(maxWidth: .infinity)
                } else {
                    HStack(spacing: 11) {
                        if let g = c.gauge { AgentRing(gauge: g, size: 48 * k * grown) }
                        VStack(alignment: .leading, spacing: 1) { words(c, 14.5, 2) }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
    }

    @ViewBuilder private func words(_ c: UsageCell, _ size: CGFloat, _ lines: Int) -> some View {
        Group {
            if let title = c.title { Text(title).font(.ui(size * k, .medium)).foregroundStyle(Theme.text) }
            ForEach(Array(c.lines.prefix(c.gauge == nil ? 3 : lines).enumerated()), id: \.offset) { _, l in
                HStack(spacing: 6) {
                    Text(l.text).foregroundStyle(l.color)
                    if let value = l.value { Spacer(minLength: 4); Text(value).monospacedDigit().foregroundStyle(Theme.text) }
                }
                .font(.ui(12.5 * k))
            }
        }
        .lineLimit(1).minimumScaleFactor(0.65)
    }

    /// An only agent's name has no place at the rings, they are its windows: it's said here, unless the words have it.
    private func head(_ gs: [AgentGauge], _ v: (String, Color)) -> (String, Color) {
        guard gs.count == 1, let name = gs.first?.engine.name, !v.0.contains(name) else { return v }
        return (v.0.isEmpty ? name : name + ": " + v.0.prefix(1).lowercased() + v.0.dropFirst(), v.1)
    }

    private func invitation(_ all: [Agent]) -> some View {
        let out = all.filter { $0.state != .absent && $0.state != .unknown }.map(\.engine.program)
        return HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 3) {
                Text(tr("Connect an agent", "Подключите агента")).font(.ui(15.5 * k, .semibold)).foregroundStyle(Theme.text)
                Text(out.isEmpty ? trc("Claude Code, Codex, OpenCode or Antigravity: it does the work on your Mac.", "Claude Code, Codex, OpenCode или Antigravity: он и работает на вашем Маке.")
                     : trc("On your Mac, but can't work yet: ", "Есть на Маке, но пока не работает: ") + out.joined(separator: ", "))
                    .font(.ui(13 * k)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                    .multilineTextAlignment(.leading)
            }
            Spacer(minLength: 4)
            Image(systemName: "chevron.right").font(.ui(11.5 * k, .bold)).foregroundStyle(Theme.ground)
                .frame(width: 28 * k, height: 28 * k).background(Theme.accent, in: .circle)
        }
    }
}

/// A part of the usage card when there are fewer than four agents. The user, Dec 31: "it should look good with one model too", the free room taken
/// by something of use. Three: an agent each, with its reset. Two: also its other window. One: a ring for each of its windows, with when it resets and
/// how long till then, or when it runs out.
struct UsageCell: Identifiable {
    struct Line {
        var text: String
        var color = Theme.muted
        /// At the right end: a table's.
        var value: String?
    }
    let id: String
    var gauge: AgentGauge?
    var title: String?
    var lines: [Line] = []

    var spoken: String {
        let ring = gauge.flatMap { $0.balance == nil && !$0.metered && $0.worst?.used != nil ? tr("\($0.text) used", "занято \($0.text)") : nil }
        let rest = ([ring].compactMap { $0 } + lines.map { $0.text + ($0.value.map { " " + $0 } ?? "") }).joined(separator: ", ")
        return [title, rest].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: ": ")
    }

    /// Empty with four: they have the rings and their names alone.
    @MainActor static func all(_ agents: [Agent], _ gauges: [AgentGauge], _ store: AppStore, at now: Date) -> [UsageCell] {
        guard agents.count < 4 else { return [] }
        guard agents.count == 1, let a = agents.first, let g = gauges.first else { return gauges.map { of($0, store, at: now, few: agents.count < 3) } }
        if let b = g.balance { return money(g, b) }
        if g.metered {
            return [UsageCell(id: "api", gauge: g, title: tr("Paid by use", "Оплата по расходу"), lines: [Line(text: tr("An API key, without a plan's limits", "Ключ API, без лимитов подписки"))])]
        }
        let pools = AgentNow(a, store, at: now).pools.filter { !$0.windows.isEmpty }
        if pools.count > 1 { // Antigravity's Gemini and the others
            return pools.map { p in
                let part = AgentGauge.Part(p.windows)
                return UsageCell(id: p.id, gauge: AgentGauge(a.engine, part), title: UsageView.group(p.id), lines: about(part, p.windows, now))
            }
        }
        // A model's own week only when it's what won't last: the head speaks of it then.
        let windows = (pools.first?.windows ?? []).filter { $0.group?.isEmpty != false || UsageForecast.trouble($0) > 0 }
            .sorted { ($0.minutes ?? 0) < ($1.minutes ?? 0) }.prefix(3)
        if windows.isEmpty {
            let soon = a.engine == .openCode ? [] : [Line(text: tr("They come with its first answers", "Появятся с первыми ответами"))]
            return [UsageCell(id: "none", gauge: g, title: tr("Limits not known yet", "Лимиты пока неизвестны"), lines: soon)]
        }
        return windows.enumerated().map { i, w in
            var cell = UsageCell(id: "\(i)", gauge: AgentGauge(a.engine, .init(only: w)), title: UsageForecast.name(w))
            if windows.count == 1 { // the whole width: in full words
                cell.lines = [UsageForecast.words(w), UsageForecast.reset(w, now: now) ?? left(w, now)?.text ?? ""].filter { !$0.isEmpty }.map { Line(text: $0) }
            } else {
                let next = ends(w) ?? left(w, now)
                cell.lines = [reset(w), next].compactMap { $0 }
                if windows.count > 2, let e = ends(w) { cell.lines = [e] } // room for one
            }
            return cell
        }
    }

    /// One of two or three agents.
    @MainActor private static func of(_ g: AgentGauge, _ store: AppStore, at now: Date, few: Bool) -> UsageCell {
        var cell = UsageCell(id: g.engine.name, gauge: g, title: g.engine.name)
        if let b = g.balance {
            cell.lines = [Line(text: tr("balance ", "баланс ") + BalanceCoin.dollars(b.left))]
            if b.runwayDays != nil { cell.lines.append(lasts(b)) }
        } else if g.metered {
            cell.lines = [Line(text: tr("paid by use", "по расходу"))]
        } else if g.parts.count > 1, few {
            cell.lines = zip(["Gemini", "Claude"], g.parts).map { name, p in
                Line(text: name + " " + (p.used.map(UsageFormat.percent) ?? "—"), color: p.color == Theme.accent ? Theme.muted : p.color)
            }
        } else {
            let part = g.worst ?? .init(), pool = part.of?.pool ?? g.engine.name
            cell.lines = about(part, store.windows(pool, at: now), now)
        }
        return cell
    }

    private static func money(_ g: AgentGauge, _ b: Balance) -> [UsageCell] {
        let spent = [(tr("Today", "Сегодня"), b.today), (tr("Week", "Неделя"), b.week), (tr("Month", "Месяц"), b.month)]
        return [UsageCell(id: "balance", gauge: g, title: "OpenRouter", lines: [Line(text: tr("balance ", "баланс ") + BalanceCoin.dollars(b.left))] + (b.runwayDays == nil ? [] : [lasts(b)])),
                UsageCell(id: "spent", lines: spent.map { Line(text: $0.0, value: BalanceCoin.dollars($0.1)) })]
    }

    private static func lasts(_ b: Balance) -> Line { Line(text: b.runwayText, color: b.runwayColor == Theme.accent ? Theme.muted : b.runwayColor) }

    /// When the ring's window resets, and how much of the one that isn't in the ring is used.
    private static func about(_ p: AgentGauge.Part, _ windows: [UsageReport.Window], _ now: Date) -> [Line] {
        let other = windows.filter { $0 != p.of && $0.known != nil && ($0.group?.isEmpty != false || UsageForecast.trouble($0) > 0) }
            .max { (UsageForecast.trouble($0), $0.used) < (UsageForecast.trouble($1), $1.used) }
        guard let w = p.of else { return [other.map(brief) ?? Line(text: tr("not known yet", "пока неизвестно"))] }
        // A longer one in the ring is named.
        let first = w.isShort ? reset(w) : Line(text: UsageForecast.name(w) + (w.resetsAt.map { tr(", till ", ", до ") + day($0) } ?? ""))
        return [first, other.map(brief)].compactMap { $0 }
    }

    private static func brief(_ w: UsageReport.Window) -> Line {
        Line(text: UsageForecast.name(w) + " " + UsageFormat.percent(w.used), color: tint(w))
    }

    private static func tint(_ w: UsageReport.Window) -> Color { UsageForecast.trouble(w) > 0 ? UsageForecast.color(w) : Theme.muted }
    private static func day(_ d: Date) -> String { Language.shared.dates("dMMM").string(from: d) }
    private static func when(_ d: Date, _ w: UsageReport.Window) -> String { w.isShort || Calendar.current.isDateInToday(d) ? TimeStamp.clock(d) : day(d) }

    private static func reset(_ w: UsageReport.Window) -> Line? {
        if w.state == "over" { return Line(text: tr("has reset", "сбросился")) }
        if UsageForecast.isUnused(w) && w.isShort { return Line(text: tr("not being used", "не тратится")) }
        return w.resetsAt.map { Line(text: tr("resets ", "сброс ") + when($0, w)) }
    }

    /// When it runs out, if that's before the reset.
    private static func ends(_ w: UsageReport.Window) -> Line? {
        if w.state == "full" { return nil }
        if let at = w.state == "short" ? w.ends : w.lately {
            let d = Date(timeIntervalSince1970: at)
            return Line(text: tr("runs out ", "кончится ") + (d.timeIntervalSinceNow < 60 ? tr("any minute", "вот-вот") : "~" + when(d, w)), color: tint(w))
        }
        return w.state == "tight" ? Line(text: tr("barely lasts", "впритык"), color: tint(w)) : nil
    }

    private static func left(_ w: UsageReport.Window, _ now: Date) -> Line? {
        guard let d = w.resetsAt, w.state != "over", !(UsageForecast.isUnused(w) && w.isShort) else { return nil }
        let m = Int(d.timeIntervalSince(now) / 60), days = Int((Double(m) / 1440).rounded())
        guard m > 0 else { return nil }
        if m < 60 { return Line(text: tr("in \(m) min", "через \(m) мин")) }
        if m < 48 * 60 { return Line(text: m < 24 * 60 ? tr("in \(m / 60) h \(m % 60) min", "через \(m / 60) ч \(m % 60) мин") : tr("in \(m / 60) h", "через \(m / 60) ч")) }
        return Line(text: tr("in \(days) days", "через " + many(days, "день", "дня", "дней")))
    }
}

/// How much of an agent's session is used, as a ring with the percent in it; where two limits are counted apart
/// (Antigravity's Gemini and Claude), two, one in the other, and the larger number.
struct AgentRing: View {
    let gauge: AgentGauge
    let size: CGFloat

    var body: some View {
        let line = size * 0.085, two = gauge.parts.count > 1
        ZStack {
            if gauge.balance != nil || gauge.metered {
                Circle().inset(by: line / 2).stroke(gauge.balance?.runwayColor ?? Theme.muted.opacity(0.5), lineWidth: line * 0.6)
            } else {
                ForEach(Array(gauge.parts.enumerated()), id: \.offset) { i, p in
                    let inset = line / 2 + CGFloat(i) * (line + 1.2)
                    Circle().inset(by: inset).stroke(Theme.text.opacity(0.13), lineWidth: line)
                    Circle().inset(by: inset).trim(from: 0, to: min(1, max(p.used ?? 0, 0.02)))
                        .stroke(p.color, style: StrokeStyle(lineWidth: line, lineCap: .round)).rotationEffect(.degrees(-90))
                        .opacity((p.used ?? 0) > 0 ? 1 : 0)
                }
            }
            Text(inside).font(.ui(size * (two ? 0.25 : 0.29), .semibold).monospacedDigit()).foregroundStyle(gauge.color)
                .contentTransition(.numericText()).lineLimit(1).minimumScaleFactor(0.6)
                .dynamicTypeSize(.large) // by the ring's size, which grows itself
                .padding(.horizontal, line * (two ? 2 : 1) + 1)
        }
        .frame(width: size, height: size)
        .animation(.smooth(duration: 0.5), value: gauge.parts.map(\.used))
    }

    private var inside: String {
        if let b = gauge.balance { return "$\(Int(b.left))" }
        if gauge.metered { return "API" }
        return gauge.worst?.used.map { "\(Int(($0 * 100).rounded()))" } ?? "—"
    }
}

// MARK: On the screen (UsageView)

/// The agents with their limits, the first half of the one screen for both: a line for each, what's wrong with it or whether its
/// limits will last. All its windows and models are a tap deeper (UsageDetail); what isn't installed is behind "Add an agent".
struct AgentsOverview: View {
    @Environment(AppStore.self) private var store
    let asking: Bool
    let ask: () -> Void
    /// The screen's, not a card's: that one goes once the agent is there, and would take the sheet away.
    @Binding var connecting: Engine?
    let open: (UsageDetail.Of) -> Void
    @State private var adding = false

    var body: some View {
        let all = store.agentList, here = all.filter { $0.state != .absent }
        if store.listLoaded, store.agents == nil, !here.contains(where: { $0.state == .ready }) {
            UpdateComputerNote(why: tr("The Hegemon there is from before this check.", "Hegemon там ещё без этой проверки."))
                .padding(16).usageCard()
        } else if !store.agentsKnown {
            ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 32)
        } else if here.isEmpty {
            AgentsList(connecting: $connecting)
        } else {
            TimelineView(.everyMinute) { t in list(here, t.date, more: all.count > here.count) }
        }
    }

    private func list(_ here: [Agent], _ now: Date, more: Bool) -> some View {
        let lines = here.map { AgentNow($0, store, at: now) }.enumerated().sorted { a, b in
            (a.element.order, a.offset) < (b.element.order, b.offset)
        }.map(\.element)
        let verdict = verdict(lines)
        return VStack(alignment: .leading, spacing: 12) {
            Text(verdict.0).font(.ui(19, .semibold)).foregroundStyle(verdict.1)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 4)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("usage.verdict")
            VStack(spacing: 0) {
                ForEach(Array(lines.enumerated()), id: \.element.id) { i, line in
                    if i > 0 { Theme.line.frame(height: 1).padding(.leading, 16) }
                    if line.agent.state == .ready {
                        Button { Haptics.tap(); open(.init(axis: "pool", name: line.first)) } label: { AgentRow(line: line) }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("agent." + line.agent.engine.name)
                    } else {
                        AgentCard(agent: line.agent) { connecting = $0 }
                    }
                }
            }
            .usageCard()
            HStack(spacing: 12) {
                if more {
                    Button { Haptics.tap(); adding = true } label: { small(tr("Add an agent", "Добавить агента")) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("agents.add")
                }
                Spacer(minLength: 8)
                if asking {
                    ProgressView().controlSize(.small).tint(Theme.muted).frame(minHeight: 32)
                } else {
                    Button { Haptics.tap(); ask() } label: { small(tr("Check again", "Проверить снова")) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("agents.check")
                }
            }
            .padding(.horizontal, 4).padding(.top, -4)
        }
        .panel(isPresented: $adding) { AddAgentSheet().environment(store) }
    }

    private func small(_ s: String) -> some View {
        Text(s).font(.ui(14, .medium)).foregroundStyle(Theme.accent).frame(minHeight: 32).contentShape(Rectangle())
    }

    /// Whether the limits will last; without a working agent, that.
    private func verdict(_ lines: [AgentNow]) -> (String, Color) {
        let ready = lines.filter { $0.agent.state == .ready }
        if ready.isEmpty { return (tr("No agent can work yet", "Пока ни один агент не может работать"), Theme.attention) }
        let pools = ready.flatMap(\.pools).filter { !$0.windows.isEmpty }.map { UsageForecast.Pool(id: $0.id, windows: $0.windows) }
        return UsageForecast.verdict(pools) { UsageView.label("pool", $0, store: store) }
    }
}

/// An agent as its line has it.
private struct AgentNow: Identifiable {
    let agent: Agent
    let pools: [(id: String, windows: [UsageReport.Window])]
    var balance: Balance?
    var paysOpenRouter = false
    var id: Engine { agent.engine }

    /// Whose page a tap opens.
    var first: String { pools.first?.id ?? agent.engine.pools(agent, goes: false)[0] }

    /// First who has to be signed in, then by the limits' trouble, then who only lacks a subscription: that may be on purpose.
    var order: Int {
        switch agent.state {
        case .signedOut, .closed: 0
        case .ready: 10 - (pools.compactMap { p in p.windows.map(UsageForecast.trouble).max() }.max() ?? 0)
        default: 20
        }
    }

    @MainActor init(_ a: Agent, _ store: AppStore, at now: Date) {
        agent = a
        let names = a.engine.pools(a, goes: store.goLimits != nil)
        paysOpenRouter = names.contains("OpenRouter")
        balance = store.balance
        let known = a.metered ? [] : names.filter { $0 != "OpenRouter" }.map { (id: $0, windows: store.windows($0, at: now)) }
        // Antigravity's second group only where there is one.
        pools = known.enumerated().filter { $0.offset == 0 || !$0.element.windows.isEmpty }.map(\.element)
    }
}

extension AppStore {
    /// Whether the limits last, in two or three words: the rings have only the 5 hours, this has all the windows. Empty while there's no forecast.
    func limitsInShort(at now: Date) -> (String, Color) {
        let mine = agentList.filter { $0.state == .ready }.compactMap { a -> (String, [UsageReport.Window])? in
            let all = AgentNow(a, self, at: now).pools.flatMap(\.windows)
            return all.isEmpty ? nil : (a.engine.name, all)
        }
        func at(_ level: Int) -> [String] { mine.filter { $0.1.map(UsageForecast.trouble).max() == level }.map(\.0) }
        func who(_ names: [String]) -> String { names.count == 1 ? names[0] : "\(names.count)" }
        let full = at(4), short = at(3), may = at(2) + at(1)
        if !full.isEmpty { return (tr("Used up: ", "Закончился: ") + who(full), Theme.attention) }
        if !short.isEmpty { return (tr("Won't last: ", "Не хватит: ") + who(short), Theme.attention) }
        if !may.isEmpty { return (tr("Barely lasts: ", "Впритык: ") + who(may), Theme.yellow) }
        return mine.contains { $0.1.contains { $0.state == "lasts" } } ? (tr("Limits will last", "Лимитов хватит"), Theme.muted) : ("", Theme.muted)
    }
}

extension Engine {
    /// The subscriptions its work is counted under (`UsageReport.Window.pool`).
    fileprivate func pools(_ a: Agent, goes: Bool) -> [String] {
        switch self {
        case .claude: ["Claude"]
        case .codex: ["Codex"]
        case .openCode: (goes ? ["OpenCode Go"] : []) + (a.openRouter || !goes ? ["OpenRouter"] : [])
        case .antigravity: ["Antigravity · gemini", "Antigravity · others"]
        }
    }

    /// Whose subscription that is.
    init?(pool: String) {
        switch pool {
        case "Claude": self = .claude
        case "Codex": self = .codex
        case "OpenCode Go", "OpenRouter": self = .openCode
        case _ where pool.hasPrefix("Antigravity"): self = .antigravity
        default: return nil
        }
    }
}

extension AppStore {
    /// The subscriptions the page of this one has a switch between: its agent's.
    func pools(beside pool: String) -> [String] {
        guard let e = Engine(pool: pool) else { return [pool] }
        let all = e.pools(agent(e), goes: goLimits != nil).filter { !$0.hasSuffix("others") || !windows($0).isEmpty }
        return all.contains(pool) ? all : [pool]
    }
}

private struct AgentRow: View {
    let line: AgentNow

    var body: some View {
        let one = line.pools.count == 1 ? line.pools.first.flatMap { main($0) } : nil
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 7) {
                Circle().fill(Theme.accent).frame(width: 7, height: 7).alignmentGuide(.firstTextBaseline) { $0[.bottom] + 2 }
                    .accessibilityLabel(tr("Connected", "Подключён"))
                Text(line.agent.engine.program).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                if let p = line.agent.plan, !p.isEmpty { Text(p.prefix(1).uppercased() + p.dropFirst()).foregroundStyle(Theme.muted) }
                Spacer(minLength: 8)
                if let one { share(one) }
                Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.faint)
            }
            .lineLimit(1)
            if let e = line.agent.endsSoon {
                words(tr("Sign in again soon: this one ends by \(e.formatted(.dateTime.day().month(.wide).locale(Locale(identifier: "en_US"))))",
                         "Скоро нужен новый вход: этот закончится не позже \(e.formatted(.dateTime.day().month(.wide).locale(Locale(identifier: "ru_RU"))))"), Theme.attention)
            }
            if line.agent.metered {
                words(tr("Paid by use, with an API key", "Оплата по расходу, по ключу API"))
            }
            ForEach(line.pools, id: \.id) { p in
                if line.pools.count > 1 {
                    HStack(alignment: .firstTextBaseline, spacing: 6) {
                        Text(UsageView.group(p.id)).font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                        Spacer(minLength: 8)
                        if let m = main(p) { share(m) } else { idle(p.windows) }
                    }
                    .padding(.top, p.id == line.pools[0].id ? 0 : 5)
                }
                if line.pools.count == 1 || main(p) != nil { limits(p.windows, p.id) }
            }
            if line.paysOpenRouter { balance }
        }
        .font(.ui(14))
        .padding(.horizontal, 16).padding(.vertical, 13)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }

    /// The window that decides, if anything is spent.
    private func main(_ p: (id: String, windows: [UsageReport.Window])) -> UsageReport.Window? {
        guard !p.windows.isEmpty else { return nil }
        let pool = UsageForecast.Pool(id: p.id, windows: p.windows)
        return pool.isIdle ? nil : pool.main
    }

    @ViewBuilder private func share(_ w: UsageReport.Window) -> some View {
        Text(UsageForecast.name(w)).foregroundStyle(Theme.muted)
        Text(UsageFormat.percent(w.used)).font(.ui(15.5, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
    }

    /// The deciding window with its bar, the others in a line under it.
    @ViewBuilder private func limits(_ all: [UsageReport.Window], _ pool: String) -> some View {
        if let w = main((pool, all)) {
            UsageMeter(value: w.used, color: UsageForecast.color(w))
            VStack(alignment: .leading, spacing: 3) {
                words(UsageForecast.words(w), UsageForecast.trouble(w) > 0 ? UsageForecast.color(w) : Theme.muted)
                let rest = all.filter { $0 != w }
                if !rest.isEmpty {
                    rest.enumerated().reduce(Text("")) { text, x in
                        let (i, w) = x
                        return text + Text(i > 0 ? " · " : "").foregroundStyle(Theme.muted)
                            + Text(UsageForecast.brief(w)).foregroundStyle(UsageForecast.trouble(w) > 0 ? UsageForecast.color(w) : Theme.muted)
                    }
                    .font(.ui(13)).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
                }
            }
        } else {
            idle(all)
        }
    }

    private func idle(_ all: [UsageReport.Window]) -> some View {
        words(all.isEmpty ? tr("Limits are known after its next answer", "Лимиты станут известны после следующего ответа")
              : all.contains { $0.state == "over" } ? tr("Has reset, not measured since", "Сбросился, нового замера нет") : tr("Not being used", "Не тратится"))
    }

    private var balance: some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("OpenRouter balance", "Баланс OpenRouter")).foregroundStyle(Theme.muted)
                Spacer(minLength: 8)
                Text(line.balance.map { BalanceCoin.dollars($0.left) } ?? "—").font(.ui(15.5, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
            }
            if let b = line.balance { words(b.lasts, b.runwayColor == Theme.accent ? Theme.muted : b.runwayColor) }
        }
    }

    private func words(_ s: String, _ color: Color = Theme.muted) -> some View {
        Text(s).font(.ui(13)).foregroundStyle(color).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
    }
}

/// Those that aren't on the computer.
private struct AddAgentSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var connecting: Engine?

    var body: some View {
        let absent = store.agentList.filter { $0.state == .absent }
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                Text(tr("Add an agent", "Добавить агента")).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                ForEach(absent) { AgentCard(agent: $0) { connecting = $0 }.usageCard() }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
        .connects($connecting, store)
        .onChange(of: absent.isEmpty && connecting == nil) { _, done in if done { dismiss() } }
    }
}

/// Where no agent is there yet, and at the first launch with a server that can't set them up: all of them, with what to do.
struct AgentsList: View {
    @Binding var connecting: Engine?
    @Environment(AppStore.self) private var store

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(tr("Connect an agent", "Подключите агента")).font(.ui(19, .semibold)).foregroundStyle(Theme.text)
                .accessibilityIdentifier("agents.none")
            Text(trc("They do the work on your Mac. One is enough to begin.", "Они работают на вашем Маке. Для начала хватит одного."))
                .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                .padding(.bottom, 4)
            ForEach(store.agentList) { AgentCard(agent: $0) { connecting = $0 }.usageCard() }
        }
    }
}

extension View {
    func usageCard() -> some View {
        frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }
}

/// An agent that can't work yet, and what to do.
private struct AgentCard: View {
    @Environment(AppStore.self) private var store
    let agent: Agent
    let connect: (Engine) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(agent.engine.program).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(word.0).font(.ui(13.5, .medium)).foregroundStyle(word.1)
            }
            switch agent.state {
            case .ready: EmptyView()
            case .signedOut where store.setsUpAgents: go(tr("Sign in", "Войти"))
            case .signedOut:
                step(linux ? tr("Sign in: run this in a terminal on the computer.", "Войдите: выполните это в терминале на компьютере.")
                     : tr("Sign in: run this in Terminal on the Mac.", "Войдите: выполните это в Терминале на Маке."), agent.engine.signInCommand(store))
                if linux { note(signInHow) }
                if agent.engine == .openCode { key }
            case .noPlan where store.setsUpAgents: go(tr("What to do", "Что сделать"))
            case .noPlan:
                note(tr("Signed in, but without the OpenCode Go subscription, which Hegemon works through.", "Вход есть, но нет подписки OpenCode Go, через которую работает Hegemon."))
                key
            case .closed:
                note(tr("Google has closed Antigravity to this account. Its words are in the chat where it happened.", "Google закрыл этому аккаунту доступ к Antigravity. Его слова есть в том чате, где это случилось."))
            case .absent where store.setsUpAgents:
                note(about)
                if agent.engine == .antigravity { note(Engine.googleKeeps) }
                go(tr("Install", "Установить"))
            case .absent:
                note(about)
                step(linux ? tr("Install: run this in a terminal on the computer.", "Установите: выполните это в терминале на компьютере.")
                     : tr("Install: run this in Terminal on the Mac.", "Установите: выполните это в Терминале на Маке."), agent.engine.install.0)
                Link(destination: agent.engine.install.1) {
                    Text(tr("How to install", "Как установить")).font(.ui(14, .medium)).foregroundStyle(Theme.link)
                }
                if agent.engine == .antigravity { note(Engine.googleKeeps) }
            case .unknown:
                if store.agents == nil && store.listLoaded {
                    UpdateComputerNote(why: tr("The Hegemon there is from before this check.", "Hegemon там ещё без этой проверки."))
                } else {
                    note(tr("It hasn't answered yet.", "Пока не ответил."))
                }
            }
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("agent." + agent.engine.name)
    }

    /// The computer does the rest (AgentSetup.swift).
    private func go(_ s: String) -> some View {
        Button { Haptics.tap(); connect(agent.engine) } label: { Text(s).frame(maxWidth: .infinity) }
            .buttonStyle(QuietButton(ground: Theme.accent.opacity(0.14), ink: Theme.accent))
            .accessibilityIdentifier("agent.go." + agent.engine.name)
    }

    private var word: (String, Color) {
        switch agent.state {
        case .ready: (tr("Connected", "Подключён"), Theme.accent)
        case .signedOut: (tr("Sign in needed", "Нужен вход"), Theme.attention)
        case .noPlan: (tr("No subscription", "Нет подписки"), Theme.attention)
        case .closed: (tr("Closed", "Доступ закрыт"), Theme.red)
        case .absent: (tr("Not installed", "Не установлен"), Theme.muted)
        case .unknown: (tr("Not known", "Неизвестно"), Theme.muted)
        }
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
    }

    private var key: some View {
        note(Engine.openRouterKey)
    }

    private func step(_ s: String, _ command: String) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            note(s)
            CommandBox(command: command)
        }
    }

    private var linux: Bool { Computer.shared.linux }

    /// Without a browser there (docs/linux.md, "Signing the agents in").
    private var signInHow: String {
        switch agent.engine {
        case .claude: tr("The command shows a link: open it on any device, sign in, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите и вставьте код со страницы обратно в терминал.")
        case .codex: tr("The command shows a link and a code: open the link on any device and type the code there. Sign-in by a code may first have to be allowed in ChatGPT's security settings.", "Команда покажет ссылку и код: откройте ссылку на любом устройстве и введите там код. Сначала вход по коду, возможно, придётся разрешить в настройках безопасности ChatGPT.")
        case .openCode: tr("For the Go subscription pick OpenCode account: it shows a link, open it on any device and sign in.", "Для подписки Go выберите OpenCode account: команда покажет ссылку, откройте её на любом устройстве и войдите.")
        case .antigravity: tr("The command shows a link: open it on any device, sign in with Google, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите в Google и вставьте код со страницы обратно в терминал.")
        }
    }

    private var about: String {
        switch agent.engine {
        case .claude: tr("Anthropic's agent, on a Claude subscription.", "Агент Anthropic, по подписке Claude.")
        case .codex: tr("OpenAI's agent, on a ChatGPT plan.", "Агент OpenAI, по тарифу ChatGPT.")
        case .openCode: tr("An open agent with many models, on the OpenCode Go subscription or an OpenRouter balance.", "Открытый агент со многими моделями, по подписке OpenCode Go или с баланса OpenRouter.")
        case .antigravity: tr("Google's agent, with a Google account.", "Агент Google, с аккаунтом Google.")
        }
    }
}

extension Engine {
    /// What to type in a terminal there. A new Mac's PATH doesn't have the folder the agents' installers put them into.
    @MainActor func signInCommand(_ store: AppStore) -> String {
        guard let p = store.agents?.first(where: { $0.id == agentID })?.program else { return signInLine }
        return ([p] + signInLine.split(separator: " ").dropFirst().map(String.init)).joined(separator: " ")
    }

    @MainActor private var signInLine: String {
        switch self {
        case .claude: "claude auth login"
        case .codex: Computer.shared.linux ? "codex login --device-auth" : "codex login"
        case .openCode: Computer.shared.linux ? "opencode auth login opencode" : "opencode auth login"
        case .antigravity: Computer.shared.linux ? "agy login --no-browser" : "agy"
        }
    }

    /// From their own pages, Dec 24.
    var install: (String, URL) {
        switch self {
        case .claude: ("curl -fsSL https://claude.ai/install.sh | bash", URL(string: "https://code.claude.com/docs/en/setup")!)
        case .codex: ("curl -fsSL https://chatgpt.com/codex/install.sh | sh", URL(string: "https://learn.chatgpt.com/docs/codex/cli")!)
        case .openCode: ("curl -fsSL https://opencode.ai/v2/install | bash", URL(string: "https://opencode.ai/docs/")!)
        case .antigravity: ("curl -fsSL https://antigravity.google/cli/install.sh | bash", URL(string: "https://antigravity.google/download")!)
        }
    }

    static var openRouterKey: String {
        trc("Without the subscription it works from an OpenRouter balance: put its key into the file .openrouter_token in your home folder on the Mac.",
            "Без подписки он работает с баланса OpenRouter: положите его ключ в файл .openrouter_token в домашней папке на Маке.")
    }
}
