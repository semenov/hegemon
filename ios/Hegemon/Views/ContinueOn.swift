import SwiftUI

/// An agent that could take a chat or a task over now (backend: moves): signed in, with something left of its limit.
struct Move: Codable, Equatable, Sendable, Identifiable {
    var engine: String
    var model: String
    var name: String
    /// Too little is left of its limit for a task: that's kept for the chats.
    var low: Bool?
    var id: String { model }
    var on: Engine { Engine(model) }
}

/// "Go on with": a limit ran out, and the others that can go on from the same place, one tap each. Nothing
/// goes over by itself (the user, Dec 24). It asks only what `question` finds has to be asked.
struct ContinueOn: View {
    let moves: [Move]
    var title = tr("Go on from here with", "Продолжить отсюда на")
    /// None where nothing has been said yet, and Google's word is on the screen anyway.
    var question: (Move) -> SwitchAsk? = { _ in nil }
    let go: (Move) -> Void
    @State private var asking: SwitchAsk?

    var body: some View {
        if !moves.isEmpty {
            VStack(alignment: .leading, spacing: 9) {
                Text(title).font(.ui(13.5)).foregroundStyle(Theme.muted)
                FlowLayout(spacing: 8) {
                    ForEach(moves) { m in
                        Button {
                            Haptics.tap()
                            if let q = question(m) { asking = ask(q, m) } else { go(m) }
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
            .asksSwitch($asking)
        }
    }

    private func ask(_ q: SwitchAsk, _ m: Move) -> SwitchAsk {
        var q = q.going { go(m) }
        q.title = tr("Go on with \(m.on.name)?", "Продолжить на \(m.on.name)?")
        q.button = tr("Go on", "Продолжить")
        return q
    }
}

extension AppStore {
    /// Those that can go on where this one can't.
    func moves(from e: Engine) -> [Move] { (moves ?? []).filter { $0.on != e } }
    /// The same for a task alone, which would only be paused there.
    func taskMoves(from e: Engine) -> [Move] { moves(from: e).filter { $0.low != true } }
}

extension ChatModel {
    /// The agents that can take this chat over, a tap each.
    func continueOn(_ store: AppStore) -> ContinueOn {
        ContinueOn(moves: store.moves(from: meta.engine), question: { [self] in question(to: ModelPick($0.model), explains: false) }) { [self] in setModel(ModelPick($0.model)) }
    }

    /// The answer that a limit broke off is the chat's last, so another agent can take it up.
    func canContinue(_ box: ItemBox) -> Bool {
        guard box.item.limit == true, !state.works, !isPiece, let last = boxes.last(where: { !["notice", "task"].contains($0.item.kind) && !$0.item.isUnknown }) else { return false }
        return last === box
    }

    /// The chat's last answer broke off since its agent was signed out.
    var brokeOffSignedOut: Bool {
        guard !state.works, let last = boxes.last(where: { !["notice", "task"].contains($0.item.kind) && !$0.item.isUnknown }), last.item.kind == "turn" else { return false }
        return Engine(signedOut: last.item.signin, last.item.error) != nil
    }

    /// Takes that up again. The computer sees by itself whether there's something to take up, so twice does no harm.
    func goOn() { Task { [store, id] in _ = try? await store?.call("POST", "/api/chats/\(id)/goon") } }
}
