import SwiftUI

/// An agent that could take a chat or a task over now (backend: moves): signed in, with something left of its limit.
struct Move: Codable, Equatable, Sendable, Identifiable {
    var engine: String
    var model: String
    var name: String
    var id: String { model }
    var on: Engine { Engine(model) }
}

/// "Go on with": a limit ran out, and the others that can go on from the same place, one tap each. Nothing
/// goes over by itself (the user, Dec 24). Antigravity asks first, since Google keeps what it's shown.
struct ContinueOn: View {
    let moves: [Move]
    let go: (Move) -> Void
    @State private var asking: Move?

    var body: some View {
        if !moves.isEmpty {
            VStack(alignment: .leading, spacing: 9) {
                Text(tr("Go on from here with", "Продолжить отсюда на")).font(.ui(13.5)).foregroundStyle(Theme.muted)
                FlowLayout(spacing: 8) {
                    ForEach(moves) { m in
                        Button {
                            Haptics.tap()
                            if m.on == .antigravity { asking = m } else { go(m) }
                        } label: {
                            HStack(spacing: 6) {
                                Text(m.on.name).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                                if m.name != m.on.name { Text(m.name).font(.ui(13.5)).foregroundStyle(Theme.muted) }
                            }
                            .lineLimit(1)
                            .padding(.horizontal, 14).padding(.vertical, 9)
                            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                            .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.accent.opacity(0.45)))
                            .contentShape(.rect(cornerRadius: 18, style: .continuous))
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("continue.\(m.on.name)")
                    }
                }
            }
            .confirmationDialog(tr("Go on with Antigravity?", "Продолжить на Antigravity?"),
                                isPresented: Binding(get: { asking != nil }, set: { if !$0 { asking = nil } }), titleVisibility: .visible) {
                Button(tr("Go on", "Продолжить")) {
                    if let m = asking { go(m) }
                    asking = nil
                }
                Button(tr("Cancel", "Отмена"), role: .cancel) { asking = nil }
            } message: { Text(Engine.googleKeeps) }
        }
    }
}

extension AppStore {
    /// Those that can go on where this one can't.
    func moves(from e: Engine) -> [Move] { (moves ?? []).filter { $0.on != e } }
}

extension ChatModel {
    /// The answer that a limit broke off is the chat's last, so another agent can take it up.
    func canContinue(_ box: ItemBox) -> Bool {
        guard box.item.limit == true, !state.busy, let last = boxes.last(where: { !["notice", "task"].contains($0.item.kind) }) else { return false }
        return last === box
    }

    /// What goes over with the chat to another agent and what doesn't, for the question before it.
    var switchWords: String {
        var s = tr("It gets this conversation: the latest messages whole, the earlier ones in short, and all of it as a file to look into.",
                   "Он получит этот разговор: последние сообщения целиком, более ранние коротко, и всё вместе файлом, чтобы заглянуть.")
        if state.busy {
            s += tr(" What's being done now is cut off, and it goes on from the same place.", " То, что делается сейчас, прервётся, и он продолжит с того же места.")
        }
        if let n = state.background?.count, n > 0 {
            s += tr(" What runs in the background is ended.", " То, что работает в фоне, остановится.")
        }
        let open = todos.filter { $0.done == nil }
        let go = open.filter { $0.chosen != true }, stay = open.count - go.count
        if !go.isEmpty {
            s += tr(" The project's tasks go too (\(go.count))", " Задачи проекта перейдут тоже (\(go.count))")
                + (go.contains { $0.running == true } ? tr(", the one being done from where it is.", ", начатая — с того же места.") : ".")
        }
        if stay > 0 { s += tr(" Those you picked an agent for stay with it (\(stay)).", " Те, для которых вы сами выбрали агента, останутся у него (\(stay)).") }
        return s
    }
}
