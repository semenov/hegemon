import SwiftUI

// The limits and the OpenRouter balance: the bar's ring and coin, and the meters in the panels.

/// Claude's 5-hour and weekly limits, how much is used and when they reset: in a chat's panel and
/// in the list's. A window that has reset since shows no number until Claude's next answer.
struct LimitMeters: View {
    let limits: Limits?

    var body: some View {
        TimelineView(.everyMinute) { t in
            let l = limits?.current(at: t.date)
            VStack(alignment: .leading, spacing: 18) {
                if let l, let f = l.fiveHour {
                    Meter(title: tr("Current session", "Текущая сессия"), value: ChatView.percent(f) + tr(" used", " занято"), fraction: f,
                          note: l.fiveHourResets.map { tr("Resets at ", "Обновится в ") + TimeStamp.clock($0) + SessionSheet.inTime($0) }, tint: LimitRing.limitColor(f))
                } else {
                    Meter(title: tr("Current session", "Текущая сессия"), value: "—", fraction: nil,
                          note: (limits?.fiveHour == nil ? "" : tr("It has reset. ", "Уже обновилась. ")) + tr("Known after Claude's next answer", "Станет известно после следующего ответа Claude"), tint: Theme.accent)
                }
                if let l, let w = l.week {
                    Meter(title: tr("This week", "Эта неделя"), value: ChatView.percent(w) + tr(" used", " занято"), fraction: w,
                          note: l.weekResets.map { tr("Resets ", "Обновится: ") + Language.shared.dates("EEEEjmm").string(from: $0) }, tint: Theme.accent)
                }
                ForEach(l?.modelWeeks ?? [], id: \.name) { w in
                    Meter(title: tr("This week, \(w.name)", "Эта неделя, \(w.name)"), value: ChatView.percent(w.used) + tr(" used", " занято"), fraction: w.used,
                          note: w.resets.map { tr("Resets ", "Обновится: ") + Language.shared.dates("EEEEjmm").string(from: $0) }, tint: Theme.accent)
                }
            }
        }
    }
}

/// Codex's limits, as Claude's above; the windows are what the plan has. OpenCode Go's and Antigravity's too.
struct CodexMeters: View {
    let limits: CodexLimits?
    var who = "Codex"

    static let go = "OpenCode Go"
    private var go: Bool { who == Self.go }
    /// Go's longest is the billing month, Codex's a plain number of days.
    private func name(_ w: CodexLimits.Window) -> String {
        go && (w.minutes ?? 0) > 7 * 24 * 60 ? tr("This month", "Этот месяц") : w.name
    }

    var body: some View {
        TimelineView(.everyMinute) { t in
            VStack(alignment: .leading, spacing: 18) {
                ForEach(Array((limits?.windows ?? []).enumerated()), id: \.offset) { _, w in
                    if let f = w.current(at: t.date) {
                        Meter(title: name(w), value: ChatView.percent(f) + tr(" used", " занято"), fraction: f,
                              note: w.resetsAt.map { w.short ? tr("Resets at ", "Обновится в ") + TimeStamp.clock($0) + SessionSheet.inTime($0)
                                  // A free plan's window is 30 days: a weekday alone would be the wrong week's.
                                  : tr("Resets ", "Обновится: ") + SessionSheet.day($0, now: t.date) },
                              tint: w.short ? LimitRing.limitColor(f) : Theme.accent)
                    } else {
                        Meter(title: name(w), value: "—", fraction: nil,
                              note: tr("It has reset. Known after \(who)'s next answer", "Уже обновилась. Станет известно после следующего ответа \(who)"), tint: Theme.accent)
                    }
                }
                if limits?.windows.isEmpty != false {
                    Meter(title: who == "Antigravity" ? tr("Limit", "Лимит") : tr("Current session", "Текущая сессия"), value: "—", fraction: nil,
                          note: tr("Known after \(who)'s next answer", "Станет известно после следующего ответа \(who)"), tint: Theme.accent)
                }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(go ? "go.limits" : who.lowercased() + ".limits")
    }
}

/// A labelled bar: what, how much, and a line under it.
struct Meter: View {
    let title: String
    let value: String
    let fraction: Double?
    let note: String?
    let tint: Color
    /// Pink above 80% (the limits); the context has its own colors.
    var warns = true
    /// Thin ticks on the bar where the colors change.
    var marks: [Double] = []

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(title).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer()
                Text(value).font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted)
            }
            GeometryReader { g in
                let f = min(1, max(0, fraction ?? 0))
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.text.opacity(0.07)) // on a card too
                    Capsule().fill(warns && f > 0.8 ? Theme.attention : tint)
                        .frame(width: f > 0 ? max(6, g.size.width * f) : 0)
                    ForEach(marks.filter { $0 > 0 && $0 < 1 }, id: \.self) { m in
                        Rectangle().fill(Theme.surface).frame(width: 2)
                            .offset(x: g.size.width * m - 1)
                    }
                }
            }
            .frame(height: 6)
            if let note {
                Text(note).font(.ui(12.5)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

/// The 5-hour limit as a ring with its percent inside: the session panel's round button.
struct LimitRing: View {
    let fiveHour: Double?
    /// Whose it is, for VoiceOver.
    var whose: String?

    /// Mint, yellow from 50%, pink from 80%.
    static func limitColor(_ f: Double) -> Color {
        f >= 0.8 ? Theme.attention : f >= 0.5 ? Theme.yellow : Theme.accent
    }

    var body: some View {
        let color = LimitRing.limitColor(fiveHour ?? 0)
        ZStack {
            Circle().inset(by: 1.5).stroke(Theme.text.opacity(0.14), lineWidth: 2.5)
            Circle().inset(by: 1.5)
                .trim(from: 0, to: min(1, max(fiveHour ?? 0, 0.03)))
                .stroke(color, style: StrokeStyle(lineWidth: 2.5, lineCap: .round))
                .rotationEffect(.degrees(-90))
                .opacity(fiveHour == nil ? 0 : 1)
                .shadow(color: color.opacity(0.6), radius: 3)
            // JetBrains Mono, the percent sign smaller (in Exo 2 it looked crooked, the user said).
            Group {
                if let f = fiveHour {
                    Text("\(Int((f * 100).rounded()))") + Text("%").font(.code(8, .semibold))
                } else {
                    Text("—")
                }
            }
                .font(.code(11, .semibold))
                .foregroundStyle(fiveHour == nil ? Theme.muted : Theme.text)
                .contentTransition(.numericText())
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .padding(.horizontal, 4)
        }
        .frame(width: 44, height: 44) // the ring along the button's edge (the user asked)
        .animation(.smooth(duration: 0.5), value: fiveHour)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel((whose ?? tr("5-hour limit ", "5-часовой лимит ")) + (fiveHour.map(ChatView.percent) ?? tr("unknown", "неизвестен")))
    }
}

/// The OpenRouter balance: a coin and the dollars left, in a capsule (the user picked it from four
/// drafts, after a tank filled against the credits ever bought, which meant nothing). The coin's
/// color says how long the money lasts at this week's pace: mint two weeks or more, yellow less,
/// pink under three days. The button of OpenCode chats, where Claude's show the 5-hour ring.
struct BalanceCoin: View {
    let balance: Balance?

    static func dollars(_ v: Double) -> String {
        v >= 0.01 || v == 0 ? String(format: "$%.2f", v) : String(format: "$%.4f", v)
    }

    var body: some View {
        let color = balance?.runwayColor ?? Theme.muted
        HStack(spacing: 5) {
            ZStack {
                Circle().fill(color.opacity(0.18))
                Circle().strokeBorder(color, lineWidth: 1.5)
                Text("$").font(.code(9, .bold)).foregroundStyle(color)
            }
            .frame(width: 16, height: 16)
            Text(balance.map { String(format: "%.2f", $0.left) } ?? "—")
                .lineLimit(1).fixedSize()
                .font(.code(12, .semibold))
                .foregroundStyle(balance == nil ? Theme.muted : Theme.text)
                .contentTransition(.numericText())
        }
        .padding(.horizontal, 12)
        .frame(height: 44)
        .animation(.smooth(duration: 0.5), value: balance?.left)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("OpenRouter balance ", "Баланс OpenRouter ") + (balance.map { Self.dollars($0.left) } ?? tr("unknown", "неизвестен")))
    }
}

/// The OpenRouter balance in the panel: what's left, large, how long it lasts, and the spending of
/// the day, week and month side by side (the user asked: a bar suited it no better than the tank).
struct BalanceSummary: View {
    let balance: Balance

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            VStack(alignment: .leading, spacing: 4) {
                Text(tr("OpenRouter balance", "Баланс OpenRouter")).font(.ui(13, .medium)).foregroundStyle(Theme.muted)
                Text(BalanceCoin.dollars(balance.left))
                    .font(.ui(34, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                    .contentTransition(.numericText())
                Text(balance.runwayDays == nil ? tr("Nothing spent lately", "Трат в последнее время нет") : tr("Lasts \(balance.runwayText) at this week's pace", "Хватит при темпе этой недели: \(balance.runwayText)"))
                    .font(.ui(13)).foregroundStyle(balance.runwayColor)
            }
            HStack(spacing: 0) {
                spent(tr("Today", "Сегодня"), balance.today)
                Rectangle().fill(Theme.line).frame(width: 1, height: 34)
                spent(tr("This week", "Эта неделя"), balance.week)
                Rectangle().fill(Theme.line).frame(width: 1, height: 34)
                spent(tr("This month", "Этот месяц"), balance.month)
            }
            .padding(.vertical, 12)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
        }
        .accessibilityIdentifier("balance.summary")
    }

    private func spent(_ title: String, _ v: Double) -> some View {
        VStack(spacing: 3) {
            Text(BalanceCoin.dollars(v)).font(.ui(17, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
            Text(title).font(.ui(12)).foregroundStyle(Theme.muted)
        }
        .frame(maxWidth: .infinity)
    }
}
