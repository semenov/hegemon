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
    /// Who has it now, and what the next one gets, for the question.
    let from: SwitchAsk.Side
    let lines: [SwitchAsk.Line]
    let go: (Move) -> Void
    @State private var asking: SwitchAsk?

    var body: some View {
        if !moves.isEmpty {
            VStack(alignment: .leading, spacing: 9) {
                Text(tr("Go on from here with", "Продолжить отсюда на")).font(.ui(13.5)).foregroundStyle(Theme.muted)
                FlowLayout(spacing: 8) {
                    ForEach(moves) { m in
                        Button {
                            Haptics.tap()
                            if m.on == .antigravity { asking = ask(m) } else { go(m) }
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

    private func ask(_ m: Move) -> SwitchAsk {
        SwitchAsk(title: tr("Go on with \(m.on.name)?", "Продолжить на \(m.on.name)?"), button: tr("Go on", "Продолжить"),
                  from: from, to: .init(agent: m.on.name, model: m.name), lines: lines + SwitchAsk.price(m.model)) { go(m) }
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
}
