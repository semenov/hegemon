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

/// Under an answer that a limit broke off: the chat goes on by itself, when, and a way to have it not.
struct LimitWait: View {
    let at: Date
    /// The reset's time is known; else the computer only looks again then.
    let known: Bool
    let stop: () async -> Void
    @State private var stopping = false

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            TimelineView(.everyMinute) { t in
                Text(Self.words(at, known: known, now: t.date))
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("limit.goesOn")
            }
            Button {
                Haptics.tap()
                stopping = true
                Task { await stop(); stopping = false }
            } label: {
                Text(tr("Don't go on", "Не продолжать")).font(.ui(13.5, .semibold)).foregroundStyle(Theme.link)
                    .padding(.vertical, 9).padding(.trailing, 20)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(stopping).opacity(stopping ? 0.5 : 1)
            .accessibilityIdentifier("limit.dont")
        }
    }

    static func words(_ d: Date, known: Bool, now: Date) -> String {
        guard d > now else { return tr("Goes on by itself any moment now", "Сейчас продолжу сам") }
        let far = d.timeIntervalSince(now) >= 86400
        let when = far ? SessionSheet.day(d, now: now) : TimeStamp.clock(d) + SessionSheet.inTime(d)
        if !known { return tr("When the limit resets isn't known. It tries again by itself at ", "Когда обновится лимит, неизвестно. Попробую сам в ") + when }
        return far ? tr("Goes on by itself: ", "Продолжу сам: ") + when : tr("Goes on by itself at ", "Продолжу сам в ") + when
    }
}

/// Under an answer that the server's end broke off. It never goes on by itself: the chat may be what brings the server down.
struct GoOnButton: View {
    let go: () async -> Void
    @State private var going = false

    var body: some View {
        Button {
            Haptics.tap()
            going = true
            Task { await go(); going = false }
        } label: {
            Text(tr("Go on", "Продолжить")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                .padding(.horizontal, 16).padding(.vertical, 11)
                .background(Theme.raised, in: .rect(cornerRadius: 20, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 20, style: .continuous).strokeBorder(Theme.accent.opacity(0.45)))
                .contentShape(.rect(cornerRadius: 20, style: .continuous))
        }
        .buttonStyle(.plain)
        .disabled(going).opacity(going ? 0.5 : 1)
        .accessibilityIdentifier("turn.goOn")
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
        box.item.limit == true && isEnd(box)
    }

    /// The server's end broke the chat's last answer off: it goes on when you say so (GoOnButton).
    func wasCut(_ box: ItemBox) -> Bool { box.item.cut == true && isEnd(box) }

    private func isEnd(_ box: ItemBox) -> Bool {
        guard !state.works, !isPiece, let last = boxes.last(where: { !["notice", "task"].contains($0.item.kind) && !$0.item.isUnknown }) else { return false }
        return last === box
    }

    /// The chat's last answer broke off since its agent was signed out.
    var brokeOffSignedOut: Bool {
        guard !state.works, let last = boxes.last(where: { !["notice", "task"].contains($0.item.kind) && !$0.item.isUnknown }), last.item.kind == "turn" else { return false }
        return Engine(signedOut: last.item.signin, last.item.error) != nil
    }

    /// Takes that up again. The computer sees by itself whether there's something to take up, so twice does no harm.
    func goOn() { Task { [store, id, hears] in guard await Consent.shared.ask(hears) else { return }; _ = try? await store?.call("POST", "/api/chats/\(id)/goon") } }
}
