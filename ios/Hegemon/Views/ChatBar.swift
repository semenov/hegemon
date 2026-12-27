import SwiftUI

// The chat's bar: the name's capsule, the limit's ring or the balance, and the session panel they open.

extension ChatView {
    private var openCode: Bool { ModelInfo.isOpenCode(chat.meta.model ?? "") }

    /// The name in a glass capsule with a second line, as Telegram's (the user asked): the agent and its
    /// model, and the context's size in its level's color. A tap opens the session. The phone's
    /// bar and the Mac's header both (the user asked the Mac to look as the phone does).
    var titleButton: some View {
        Button {
            Haptics.tap()
            panel = .session
        } label: {
            VStack(spacing: 1) {
                HStack(spacing: 5) {
                    if chat.meta.isPlanning { PlanningMark(size: 12.5) }
                    Text(chat.meta.name)
                        .font(.ui(15, .semibold))
                        .foregroundStyle(Theme.text)
                }
                AgentLine(meta: chat.meta, state: chat.state, models: store.models)
            }
            .lineLimit(1)
            .padding(.horizontal, 13)
            .padding(.vertical, 5)
            .titleGlass()
            // At work by itself: said here alone, on the capsule's edge, where it takes no room (ChatHold.swift). The panel has more, and Stop.
            .overlay(alignment: .topTrailing) {
                if chat.state.busy, !chat.state.works {
                    Circle().fill(Theme.accent).frame(width: 7, height: 7).padding(.top, 3).padding(.trailing, 9)
                        .transition(.opacity).accessibilityHidden(true)
                }
            }
            .animation(.easeInOut(duration: 0.3), value: chat.state.busy && !chat.state.works)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("chat.title")
    }

    /// The 5-hour limit's ring (Claude's, Codex's, OpenCode Go's; the free Antigravity's is a week), or the OpenRouter balance; it opens the usage panel.
    var menu: some View {
        Button {
            Haptics.tap()
            panel = .limits
        } label: {
            // The context is under the name now; the button is the 5-hour limit (the user asked),
            // or what is left on OpenRouter in OpenCode's chats.
            if openCode, !chat.meta.onGo {
                // The line under the name says OpenCode, the money is OpenRouter's.
                BalanceCoin(balance: store.balance).titleGlass().owner("OpenRouter")
            } else {
                TimelineView(.everyMinute) { t in // a window that resets meanwhile
                    if chat.meta.onGo {
                        LimitRing(fiveHour: store.goLimits?.goRing(at: t.date), whose: tr("OpenCode Go limit ", "Лимит OpenCode Go "))
                    } else if chat.meta.engine == .codex {
                        LimitRing(fiveHour: store.codexLimits?.windows.first?.current(at: t.date), whose: tr("Codex limit ", "Лимит Codex "))
                    } else if chat.meta.engine == .antigravity {
                        LimitRing(fiveHour: store.antigravityLimits?.of(chat.meta.model)?.goRing(at: t.date), whose: tr("Antigravity limit ", "Лимит Antigravity "))
                    } else {
                        LimitRing(fiveHour: store.limits?.current(at: t.date).fiveHour, whose: tr("Claude limit ", "Лимит Claude "))
                    }
                }
                    .frame(width: 44, height: 44)
                    .circleGlass()
            }
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("chat.menu")
        .sessionSheet(self)
    }

    fileprivate func sessionPanel<V: View>(_ v: V) -> some View {
        v
        .alert(actionError?.title ?? "", isPresented: Binding(get: { actionError != nil }, set: { if !$0 { actionError = nil } })) {
            Button("OK") {}
        } message: {
            Text(actionError?.message ?? "")
        }
        .sheet(item: $panel) { part in
            SessionSheet(chat: chat, limits: store.limits, balance: store.balance, part: part) { action in
                panel = nil
                switch action {
                case .compact: chat.compact()
                case .reset: Task { resetError = await chat.reset() }
                case .rename(let name): Task { renameError = await chat.rename(to: name) }
                case .delete:
                    Task {
                        if let e = await store.delete(chat.id) { actionError = ActionError(title: tr("Couldn't delete", "Не удалось удалить"), message: e) } else { dismiss() }
                    }
                case .pin(let pinned):
                    Task {
                        if let e = await store.pin(chat.id, pinned) { actionError = ActionError(title: pinned ? tr("Couldn't pin", "Не удалось закрепить") : tr("Couldn't unpin", "Не удалось открепить"), message: e) }
                    }
                case .archive(let archived):
                    Task {
                        if let e = await store.archive(chat.id, archived) {
                            actionError = ActionError(title: archived ? tr("Couldn't archive", "Не удалось убрать в архив") : tr("Couldn't unarchive", "Не удалось вернуть из архива"), message: e)
                        } else if archived {
                            dismiss() // it's out of the list now: back there
                        }
                    }
                }
            }
            .environment(store) // a sheet on the Mac doesn't get it by itself, and went down
        }
    }
}

private extension View {
    func sessionSheet(_ chat: ChatView) -> some View { chat.sessionPanel(self) }
}

/// Under the chat's name: the agent (grey), its model (lavender), the context's size once it's known, and always just these (the user asked): what the agent
/// is doing is said at the chat's end, and here it made the capsule jump in width. What doesn't fit gives way in
/// turn: a level in brackets, if the model's name has one, the end of the name. Never the agent, nor the context's number.
struct AgentLine: View {
    let meta: ChatMeta
    /// For VoiceOver only.
    let state: ChatState
    let models: [ModelInfo]

    private var context: String? { meta.contextTokens.map { "\(($0 + 500) / 1000)k" } }

    var body: some View {
        let model = Models.label((meta.model, meta.modelId), list: models), short = Models.withoutLevel(model)
        ViewThatFits(in: .horizontal) {
            line(model)
            line(short)
        }
        .font(.ui(11).monospacedDigit())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(spoken(model))
    }

    private func line(_ model: String) -> some View {
        HStack(spacing: 3) {
            Text(meta.engine.name).foregroundStyle(Theme.muted).layoutPriority(1)
            dot
            // Not a color the tokens can have: mint ran into them (the user picked lavender).
            Text(model).font(.ui(11, .medium).monospacedDigit()).foregroundStyle(Theme.codeText)
            // Nothing until the first answer tells the size: "new context" made the capsule wide, and a dash said nothing (the user).
            if let context {
                dot
                Text(context).foregroundStyle(tokens).layoutPriority(1)
            }
        }
    }

    /// Its level's color, but mint for the first one: a nicer green (the user asked). Only here: the session panel's
    /// meter keeps `Theme.green`.
    private var tokens: Color {
        guard let n = meta.contextTokens else { return Theme.muted }
        let level = ContextLevel(tokens: n)
        return level == .light ? Theme.accent : level.color
    }

    private var dot: some View { Text("·").foregroundStyle(Theme.muted).layoutPriority(1) }

    private func spoken(_ model: String) -> String {
        var all = [meta.engine.name, model, context.map { tr("\($0) context", "\($0) контекста") } ?? tr("new context", "новый контекст")]
        if state.status == "waiting" { all.append(tr("Waiting for you", "Ждёт вас")) }
        else if state.busy { all.append(state.status == "thinking" ? tr("Thinking…", "Думает…") : tr("Working…", "Работает…")) }
        if let n = state.background?.count, n > 0 { all.append(tr("\(n) in background", "\(n) в фоне")) }
        return all.joined(separator: ", ")
    }
}

private extension View {
    /// Whose money it is, on a plate over the button's lower edge, where the line under the chat's name doesn't say it. The
    /// limits' ring has none: it's always the agent's named there, and said twice it was odd (the user).
    func owner(_ name: String) -> some View {
        overlay(alignment: .bottom) {
            Text(name).font(.ui(9.5, .medium)).foregroundStyle(Theme.text.opacity(0.85))
                .lineLimit(1).fixedSize()
                .padding(.horizontal, 6).padding(.vertical, 1.5)
                .background(Theme.raised, in: Capsule())
                .overlay(Capsule().strokeBorder(Theme.line))
                .offset(y: 9)
                .accessibilityHidden(true) // the balance says it
        }
    }
}
