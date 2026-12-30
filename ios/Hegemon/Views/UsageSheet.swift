import SwiftUI

// The limits' ring in the bar, and the OpenRouter balance. The limits' bars are LimitBar in UsageView.swift.

/// A labelled bar: what, how much, and a line under it.
struct Meter: View {
    let title: String
    let value: String
    let fraction: Double?
    let note: String?
    let tint: Color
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
                    Capsule().fill(tint)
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
    let windows: [UsageReport.Window]
    /// Whose it is, for VoiceOver.
    let whose: String

    /// The 5 hours, unless a longer one is used up, which stops the agent as well.
    private var window: UsageReport.Window? {
        let all = windows.filter { $0.group?.isEmpty != false } // without a single model's own
        return all.first { $0.state == "full" } ?? all.first
    }

    var body: some View {
        let fiveHour = window?.known
        let color = window.map(UsageForecast.ring) ?? Theme.accent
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
        .accessibilityLabel(whose + (fiveHour.map(ChatView.percent) ?? tr("unknown", "неизвестен")))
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

extension Balance {
    var lasts: String {
        runwayDays == nil ? tr("Nothing spent lately", "Трат в последнее время нет") : tr("Lasts \(runwayText) at this week's pace", "Хватит при темпе этой недели: \(runwayText)")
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
                Text(balance.lasts)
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
