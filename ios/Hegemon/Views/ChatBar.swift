import SwiftUI

// The chat's bar: the name's capsule, the limit's ring or the balance, and the session panel they open.

extension ChatView {
    private var openCode: Bool { ModelInfo.isOpenCode(chat.meta.model ?? "") }

    /// The name in a glass capsule with a second line, as Telegram's (the user asked): what the agent
    /// is doing, or the context's size in its level's color. A tap opens the session. The phone's
    /// bar and the Mac's header both (the user asked the Mac to look as the phone does).
    var titleButton: some View {
        let state = chat.state
        return Button {
            Haptics.tap()
            panel = .session
        } label: {
            VStack(spacing: 1) {
                Text(chat.meta.name)
                    .font(.ui(15, .semibold))
                    .foregroundStyle(Theme.text)
                let bg = state.background?.count ?? 0
                HStack(spacing: 5) {
                    Text(state.status == "waiting" ? tr("Waiting for you", "Ждёт вас")
                         : state.status == "thinking" ? tr("Thinking…", "Думает…")
                         : state.busy ? tr("Working…", "Работает…")
                         : chat.meta.contextTokens.map { tr("\(($0 + 500) / 1000)k context", "\(($0 + 500) / 1000)k контекста") } ?? tr("New context", "Новый контекст"))
                        .foregroundStyle(state.status == "waiting" ? Theme.attention : state.busy ? Theme.accent
                                         : chat.meta.contextTokens.map { ContextLevel(tokens: $0).color } ?? Theme.muted)
                    // What runs in the background, beside the context (the user wanted to keep
                    // seeing it): the list row's timer, with the count.
                    if bg > 0 {
                        HStack(spacing: 2) {
                            Image(systemName: "timer")
                            Text("\(bg)")
                        }
                        .foregroundStyle(Theme.accent)
                        .accessibilityElement(children: .ignore)
                        .accessibilityLabel(tr("\(bg) in background", "\(bg) в фоне"))
                    }
                }
                    .font(.ui(11).monospacedDigit())
                    .contentTransition(.opacity)
                    .animation(.smooth, value: state.status)
                    .animation(.smooth, value: bg)
            }
            .lineLimit(1)
            .padding(.horizontal, 16)
            .padding(.vertical, 5)
            .titleGlass()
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
                BalanceCoin(balance: store.balance).titleGlass()
            } else {
                TimelineView(.everyMinute) { t in // a window that resets meanwhile
                    if chat.meta.onGo {
                        LimitRing(fiveHour: store.goLimits?.goRing(at: t.date), whose: tr("OpenCode Go limit ", "Лимит OpenCode Go "))
                    } else if chat.meta.engine == .codex {
                        LimitRing(fiveHour: store.codexLimits?.windows.first?.current(at: t.date), whose: tr("Codex limit ", "Лимит Codex "))
                    } else if chat.meta.engine == .antigravity {
                        LimitRing(fiveHour: store.antigravityLimits?.of(chat.meta.model)?.goRing(at: t.date), whose: tr("Antigravity limit ", "Лимит Antigravity "))
                    } else {
                        LimitRing(fiveHour: store.limits?.current(at: t.date).fiveHour)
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
        }
    }
}

private extension View {
    func sessionSheet(_ chat: ChatView) -> some View { chat.sessionPanel(self) }
}
