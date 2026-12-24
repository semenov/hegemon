import SwiftUI

// The chat's bar: the name's capsule, the limit's ring or the balance, and the session panel they open.

extension ChatView {
    private var openCode: Bool { ModelInfo.isOpenCode(chat.meta.model ?? "") }

    /// The name in a glass capsule with a second line, as Telegram's (the user asked): the agent and its
    /// model, and what it's doing or the context's size in its level's color. A tap opens the session. The phone's
    /// bar and the Mac's header both (the user asked the Mac to look as the phone does).
    var titleButton: some View {
        var state = chat.state
        #if DEBUG // the line in a state that's hard to stage, on any agent
        if let s = UserDefaults.standard.string(forKey: "demoStatus") { state.status = s }
        #endif
        return Button {
            Haptics.tap()
            panel = .session
        } label: {
            VStack(spacing: 1) {
                Text(chat.meta.name)
                    .font(.ui(15, .semibold))
                    .foregroundStyle(Theme.text)
                AgentLine(meta: chat.meta, state: state, models: store.models)
            }
            .lineLimit(1)
            .padding(.horizontal, 13)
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
            Group {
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
                        LimitRing(fiveHour: store.limits?.current(at: t.date).fiveHour, whose: tr("Claude limit ", "Лимит Claude "))
                    }
                }
                    .frame(width: 44, height: 44)
                    .circleGlass()
            }
            }
            .owner(openCode && !chat.meta.onGo ? "OpenRouter" : chat.meta.engine.name)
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

/// Under the chat's name: which agent and model work here, always, and beside them what the agent is doing or
/// the context's size. What doesn't fit gives way in turn: the model's level in brackets, the state's words (a dot
/// of its color stays), the end of the model's name. Never the agent, nor the context's number.
struct AgentLine: View {
    let meta: ChatMeta
    let state: ChatState
    let models: [ModelInfo]

    private var background: Int { state.background?.count ?? 0 }
    private var color: Color {
        state.status == "waiting" ? Theme.attention : state.busy ? Theme.accent
            : meta.contextTokens.map { ContextLevel(tokens: $0).color } ?? Theme.muted
    }
    private var context: String? { meta.contextTokens.map { "\(($0 + 500) / 1000)k" } }
    private var words: String {
        state.status == "waiting" ? tr("Waiting for you", "Ждёт вас")
            : state.status == "thinking" ? tr("Thinking…", "Думает…")
            : state.busy ? tr("Working…", "Работает…")
            : context ?? tr("new context", "новый контекст")
    }
    private var spoken: String { !state.busy && state.status != "waiting" ? context.map { tr("\($0) context", "\($0) контекста") } ?? words : words }

    var body: some View {
        let model = Models.label((meta.model, meta.modelId), list: models), short = Models.withoutLevel(model)
        ViewThatFits(in: .horizontal) {
            line(model, words: true)
            if short != model { line(short, words: true) }
            line(short, words: false)
        }
        .font(.ui(11).monospacedDigit())
        .contentTransition(.opacity)
        .animation(.smooth, value: state.status)
        .animation(.smooth, value: background)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel([meta.engine.name, model, spoken].joined(separator: ", ") + (background > 0 ? ", " + tr("\(background) in background", "\(background) в фоне") : ""))
    }

    private func line(_ model: String, words all: Bool) -> some View {
        let idle = !state.busy && state.status != "waiting"
        return HStack(spacing: 3) {
            Text(meta.engine.name).foregroundStyle(Theme.text.opacity(0.85)).layoutPriority(1)
            dot
            Text(model).foregroundStyle(Theme.muted)
            if all || idle && context != nil {
                dot
                Text(words).foregroundStyle(color).layoutPriority(1)
            } else if !idle {
                Circle().fill(color).frame(width: 6, height: 6).padding(.leading, 2)
            }
            // What runs in the background (the user wanted to keep seeing it): the list row's timer, with the count.
            if background > 0 {
                HStack(spacing: 2) {
                    Image(systemName: "timer")
                    Text("\(background)")
                }
                .foregroundStyle(Theme.accent)
                .layoutPriority(1)
            }
        }
    }

    private var dot: some View { Text("·").foregroundStyle(Theme.muted).layoutPriority(1) }
}

private extension View {
    /// Whose limit or money it is, on a plate over the ring's lower edge. Under the ring, without the plate, it ran
    /// into the chat's text; beside it, it took the room of the chat's name.
    func owner(_ name: String) -> some View {
        overlay(alignment: .bottom) {
            Text(name).font(.ui(9.5, .medium)).foregroundStyle(Theme.text.opacity(0.85))
                .lineLimit(1).fixedSize()
                .padding(.horizontal, 6).padding(.vertical, 1.5)
                .background(Theme.raised, in: Capsule())
                .overlay(Capsule().strokeBorder(Theme.line))
                .offset(y: 9)
                .accessibilityHidden(true) // the ring says it
        }
    }
}
