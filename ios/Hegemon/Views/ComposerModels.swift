import SwiftUI

// The composer's model menu, and what the other menus of models share with it (the settings, "Who does it").

extension AppStore {
    /// The models of an agent that a menu offers: Claude's current ones only, without "More models" (the user asked, Dec 11);
    /// none of an agent that isn't on the Mac, nor OpenRouter's without its key.
    func offered(_ e: Engine) -> [ModelInfo] {
        let agent = agentList.first { $0.engine == e }
        guard agent?.state != .absent else { return [] }
        let paid = agent?.state != .ready || agent?.openRouter == true
        return (models.isEmpty ? Models.fallback : models).filter { $0.on == e && $0.overflow != true && (paid || !ModelInfo.isPaid($0.value)) }
    }
}

/// An agent's models in a menu, in parts by whose limit or money they use.
struct EngineModels<Row: View>: View {
    let models: [ModelInfo]
    @ViewBuilder let row: (ModelInfo) -> Row

    var body: some View {
        let go = models.filter { ModelInfo.isGo($0.value) }, paid = models.filter { ModelInfo.isPaid($0.value) }
        if models.first?.on == .antigravity {
            // Its Gemini and its Claude have a limit each.
            Section(tr("Google keeps the conversations", "Google хранит разговоры")) { ForEach(models.filter { ModelInfo.isGemini($0.value) }) { row($0) } }
            Section { ForEach(models.filter { !ModelInfo.isGemini($0.value) }) { row($0) } }
        } else if go.isEmpty, paid.isEmpty {
            ForEach(models) { row($0) }
        } else {
            if !go.isEmpty { Section(tr("Go subscription", "Подписка Go")) { ForEach(go) { row($0) } } }
            if !paid.isEmpty { Section(tr("OpenRouter, from the balance", "OpenRouter, с баланса")) { ForEach(paid) { row($0) } } }
        }
    }
}

/// What a menu of a chat's model holds: the composer's and the session panel's. Each engine has models of its own: Claude
/// Code Claude's, Codex OpenAI's, Antigravity Google's, OpenCode those of its Go subscription and of OpenRouter. A new chat
/// offers them all; a chat its own engine's, and the others' in submenus: picking one is confirmed (`switchesEngine`), since
/// it starts a session there that gets the conversation so far (backend/handoff.go).
struct ModelChoices: View {
    let store: AppStore // not from the environment: a menu's content may not get it on the Mac
    let model: String
    var new = false
    let busy: Bool
    /// The model's value, "" for the default.
    let set: (String) -> Void
    let ask: (ModelInfo) -> Void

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

    var body: some View {
        // The default is no model ("" for the Mac).
        let chosen = model.isEmpty ? "default" : model
        let now = Engine(chosen)
        let offered = Engine.allCases.filter { !store.offered($0).isEmpty }
        if new {
            // First the engine, then its model (the user asked for two items).
            ForEach(offered) { e in
                Menu(e.name) { EngineModels(models: store.offered(e)) { item($0, chosen) } }
            }
        } else {
            EngineModels(models: store.offered(now)) { item($0, chosen) }
            ForEach(offered.filter { $0 != now }) { e in
                Menu(busy ? e.name + tr(" · once it stops", " · когда остановится") : e.name) {
                    EngineModels(models: store.offered(e)) { x in Button { ask(x) } label: {
                        Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName)
                        if x.openCode, let d = Self.note(x) { Text(d) }
                    } }
                }
                .disabled(busy)
            }
        }
    }

    private func item(_ x: ModelInfo, _ chosen: String) -> some View {
        // A toggle: the menu puts its check in its own column (an image pushed the text over).
        Toggle(isOn: Binding(get: { x.value == chosen }, set: { _ in set(x.value == "default" ? "" : x.value) })) {
            Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName) // "(recommended)" wrapped
            if let d = Self.note(x) { Text(d) }
        }
    }
}

extension Composer {
    func modelPill(_ m: (id: String, label: String, set: (String) -> Void)) -> some View {
        Menu {
            ModelChoices(store: store, model: m.id, new: chatID == nil, busy: busy, set: m.set) { switchTo = $0 }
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
}

extension View {
    /// Asks before a chat goes over to another engine's model, then sets it.
    func switchesEngine(_ to: Binding<ModelInfo?>, set: @escaping (String) -> Void) -> some View {
        modifier(EngineSwitch(to: to, set: set))
    }
}

private struct EngineSwitch: ViewModifier {
    @Binding var to: ModelInfo?
    let set: (String) -> Void

    private var title: String {
        guard let x = to else { return "" }
        return tr("Switch to ", "Переключить на ") + (x.value == "default" ? "Claude" : x.displayName) + "?"
    }

    func body(content: Content) -> some View {
        content
        .confirmationDialog(title,
                            isPresented: Binding(get: { to != nil }, set: { if !$0 { to = nil } }),
                            titleVisibility: .visible) {
            Button(tr("Switch", "Переключить")) {
                if let x = to { set(x.value == "default" ? "" : x.value) }
                to = nil
            }
            Button(tr("Cancel", "Отмена"), role: .cancel) { to = nil }
        } message: {
            Text(to?.on == .codex
                 ? tr("Codex starts its own session, in the same folder. This conversation goes to it with your next message; it uses your ChatGPT plan.", "Codex начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; расходуются лимиты вашего плана ChatGPT.")
                 : to?.on == .antigravity
                 ? tr("Antigravity starts its own session, in the same folder. This conversation goes to it with your next message; it uses your Google account's limits. ", "Antigravity начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; расходуются лимиты вашего аккаунта Google. ") + Engine.googleKeeps
                 : ModelInfo.isGo(to?.value ?? "")
                 ? tr("OpenCode starts its own session, in the same folder. This conversation goes to it with your next message; it uses your OpenCode Go plan.", "OpenCode начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; расходуются лимиты подписки OpenCode Go.")
                 : to?.openCode == true
                 ? tr("OpenCode starts its own session, in the same folder. This conversation goes to it with your next message; it's paid from your OpenRouter balance.", "OpenCode начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; оплачивается с баланса OpenRouter.")
                 : tr("Claude starts its own session, in the same folder. This conversation goes to it with your next message.", "Claude начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением."))
        }
    }
}
