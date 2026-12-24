import SwiftUI

// The composer's model menu.

extension Composer {
    /// A model's line under its name: OpenCode's prices only, "$0.02 in · $0.20 out" per
    /// million; for Claude only what Default is ("Opus 5.5"), the rest go by name (the user
    /// found the descriptions too long).
    static func note(_ x: ModelInfo) -> String? {
        if x.openCode {
            guard let d = x.description else { return nil }
            let prices = d.matches(of: /\$[0-9.]+/).map { String(d[$0.range]) }
            return prices.count == 2 ? tr("\(prices[0]) in · \(prices[1]) out", "\(prices[0]) вход · \(prices[1]) выход") : d
        }
        guard x.value == "default", let d = x.description else { return nil }
        return d.components(separatedBy: " · ").first
    }

    func modelPill(_ m: (id: String, label: String, set: (String) -> Void)) -> some View {
        // The Mac's list; older Claude models are left out. The default is
        // no model ("" for the Mac).
        let list = store.models.isEmpty ? Models.fallback : store.models
        let chosen = m.id.isEmpty ? "default" : m.id
        func item(_ x: ModelInfo) -> some View {
            // A toggle: the menu puts its check in its own column (an image pushed the text over).
            Toggle(isOn: Binding(get: { x.value == chosen }, set: { _ in m.set(x.value == "default" ? "" : x.value) })) {
                Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName) // "(recommended)" wrapped
                if let d = Self.note(x) { Text(d) }
            }
        }
        // Each engine has models of its own: Claude Code Claude's, Codex OpenAI's, Antigravity Google's, OpenCode
        // those of its Go subscription and of OpenRouter. A new chat offers them all; a chat its own engine's, and the others' in
        // submenus: picking one is confirmed, since it starts a session there that gets the
        // conversation so far (backend/handoff.go).
        // Claude's current models only, without "More models" (the user asked, Dec 11).
        let models = { (e: Engine) in list.filter { $0.on == e && $0.overflow != true } }
        let now = Engine(chosen)
        // OpenCode's are in two parts, by who pays: the Go subscription, and the OpenRouter balance.
        @ViewBuilder func byPayer<V: View>(_ e: Engine, @ViewBuilder _ row: @escaping (ModelInfo) -> V) -> some View {
            let all = models(e), go = all.filter { ModelInfo.isGo($0.value) }
            if e == .antigravity {
                // Its Gemini and its Claude have a limit each.
                Section(tr("Google keeps the conversations", "Google хранит разговоры")) { ForEach(all.filter { ModelInfo.isGemini($0.value) }) { row($0) } }
                Section { ForEach(all.filter { !ModelInfo.isGemini($0.value) }) { row($0) } }
            } else if go.isEmpty {
                ForEach(all) { row($0) }
            } else {
                Section(tr("Go subscription", "Подписка Go")) { ForEach(go) { row($0) } }
                Section(tr("OpenRouter, from the balance", "OpenRouter, с баланса")) { ForEach(all.filter { !go.contains($0) }) { row($0) } }
            }
        }
        let offered = Engine.allCases.filter { !models($0).isEmpty }
        return Menu {
            if chatID == nil {
                // A new chat: first the engine, then its model (the user asked for two items).
                ForEach(offered) { e in
                    Menu(e.name) { byPayer(e) { item($0) } }
                }
            } else {
                byPayer(now) { item($0) }
                ForEach(offered.filter { $0 != now }) { e in
                    Menu(busy ? e.name + tr(" · once it stops", " · когда остановится") : e.name) {
                        byPayer(e) { x in Button { switchTo = x } label: {
                            Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName)
                            if x.openCode, let d = Self.note(x) { Text(d) }
                        } }
                    }
                    .disabled(busy)
                }
            }
        } label: {
            Text(m.label)
                .font(.ui(15, .medium))
                .foregroundStyle(Theme.text.opacity(0.9))
                .padding(.horizontal, 14)
                .frame(height: 36)
                .background(Theme.raised, in: Capsule())
        }
        .menuOrder(.fixed) // as Claude Code lists them; opening upward, iOS would turn them around
    }

    // Apart from the body: the compiler gives up on it otherwise.
    var switchTitle: String {
        guard let x = switchTo else { return "" }
        return tr("Switch to ", "Переключить на ") + (x.value == "default" ? "Claude" : x.displayName) + "?"
    }
}
