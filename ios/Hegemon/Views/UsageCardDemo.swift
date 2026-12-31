#if DEBUG
import SwiftUI

/// The usage card of the main screen with every set of agents, to look at without a server: `-demoUsageCard <page>`, 1 an agent alone, 2 alone too,
/// 3 two agents, 4 three and four. `-demoWidth 375` as wide as a narrow iPhone (otherwise the screen's).
struct UsageCardDemo: View {
    static var page: Int { UserDefaults.standard.integer(forKey: "demoUsageCard") }

    private struct Case { let name: String; let store: AppStore }

    var body: some View {
        let width = UserDefaults.standard.double(forKey: "demoWidth")
        ScrollView {
            VStack(alignment: .leading, spacing: 5) {
                ForEach(Array(Self.cases(Self.page).enumerated()), id: \.offset) { _, c in
                    Text(c.name).font(.ui(10)).foregroundStyle(Theme.faint).padding(.top, 4)
                    AgentsPanel {}.environment(c.store)
                }
            }
            .padding(.horizontal, 16)
            .frame(width: width > 0 ? width : nil)
        }
        .frame(maxWidth: .infinity).background(Theme.ground).preferredColorScheme(.dark)
    }

    private static let now = Date.now.timeIntervalSince1970
    private static let h = 3600.0, d = 86400.0

    private static func w(_ pool: String, _ minutes: Int, _ used: Double, _ left: Double, _ state: String? = "lasts", ends: Double? = nil, lately: Double? = nil, group: String? = nil) -> UsageReport.Window {
        .init(pool: pool, group: group, used: used, at: now, resets: now + left, minutes: minutes, state: state, ends: ends.map { now + $0 }, lately: lately.map { now + $0 })
    }

    private static func make(_ name: String, _ ready: [String], out: String? = nil, metered: Bool = false, balance: Balance? = nil, _ windows: [UsageReport.Window] = []) -> Case {
        let s = AppStore(mac: nil)
        s.agents = ["claude", "codex", "opencode", "antigravity"].map { AgentInfo(id: $0, state: ready.contains($0) ? "ready" : $0 == out ? "signed_out" : "absent", metered: metered && ready.first == $0) }
        s.forecast = windows
        if windows.contains(where: { $0.pool == "OpenCode Go" }) { s.goLimits = CodexLimits(windows: []) }
        s.balance = balance
        return Case(name: name, store: s)
    }

    private static func cases(_ page: Int) -> [Case] {
        let claude = [w("Claude", 300, 0.07, 2.2 * h), w("Claude", 10080, 0.43, 3.1 * d)]
        let codex = [w("Codex", 300, 0.62, 1.4 * h, "short", ends: 0.7 * h), w("Codex", 10080, 0.12, 6 * d)]
        let go = [w("OpenCode Go", 300, 0.31, 4 * h), w("OpenCode Go", 10080, 0.55, 2 * d), w("OpenCode Go", 43200, 0.71, 11 * d, "tight")]
        let gemini = [w("Antigravity · gemini", 300, 0.22, 3 * h), w("Antigravity · gemini", 10080, 0.35, 5 * d)]
        let others = [w("Antigravity · others", 300, 0.58, 1 * h), w("Antigravity · others", 10080, 0.4, 5 * d)]
        let money = Balance(total: 50, used: 37.6, today: 0.42, week: 3.85, month: 12.31, at: now)
        switch page {
        case 1: return [
            make("Claude; Codex signed out", ["claude"], out: "codex", claude),
            make("Codex, runs out", ["codex"], codex),
            make("OpenCode Go", ["opencode"], go),
            make("OpenCode, OpenRouter", ["opencode"], balance: money),
            make("Antigravity", ["antigravity"], gemini + others),
            make("Antigravity free, a week alone", ["antigravity"], [w("Antigravity · gemini", 10080, 0.35, 5 * d), w("Antigravity · others", 10080, 0.9, 5 * d, "short", ends: 2 * d)]),
        ]
        case 2: return [
            make("Claude, no forecast", ["claude"], [w("Claude", 300, 0.55, 2.2 * h, nil), w("Claude", 10080, 0.43, 3.1 * d, nil)]),
            make("Claude, 5 hours used up, a model's week runs out", ["claude"], [w("Claude", 300, 1, 0.6 * h, "full"), w("Claude", 10080, 0.43, 3.1 * d), w("Claude", 10080, 0.8, 3.1 * d, "short", ends: 1.5 * d, group: "opus")]),
            make("Claude, unspent, the week fast lately", ["claude"], [w("Claude", 300, 0, 5 * h, "unused"), w("Claude", 10080, 0.3, 5 * d, "lasts", lately: 3 * d)]),
            make("Codex free, a month alone", ["codex"], [w("Codex", 43200, 0.35, 12 * d)]),
            make("Claude, nothing known", ["claude"]),
            make("Claude by a key", ["claude"], metered: true),
        ]
        case 3: return [
            make("Claude, Codex", ["claude", "codex"], claude + codex),
            make("Claude, Antigravity", ["claude", "antigravity"], claude + gemini + others),
            make("Claude, its week in the ring, OpenRouter", ["claude", "opencode"], balance: money, [w("Claude", 300, 0.1, 2 * h), w("Claude", 10080, 0.92, 1.5 * d, "short", ends: 1 * d)]),
            make("Codex, OpenCode Go", ["codex", "opencode"], codex + go),
            make("Claude by a key, Codex unknown", ["claude", "codex"], metered: true),
            make("Antigravity, OpenCode unknown", ["antigravity", "opencode"], gemini + others),
        ]
        default: return [
            make("Claude, Codex, OpenCode Go", ["claude", "codex", "opencode"], claude + codex + go),
            make("Claude, Codex, Antigravity", ["claude", "codex", "antigravity"], claude + [w("Codex", 10080, 0.3, 4 * d)] + gemini + others),
            make("Claude by a key, OpenRouter, Codex unknown", ["claude", "codex", "opencode"], metered: true, balance: money),
            make("All four", ["claude", "codex", "opencode", "antigravity"], claude + codex + go + gemini + others),
            make("None, Claude signed out", [], out: "claude"),
        ]
        }
    }
}
#endif
