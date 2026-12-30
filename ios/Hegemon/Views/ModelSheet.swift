import SwiftUI

/// The panel from the bottom where a model is picked and how hard it thinks (the user, Dec 25, in place of a menu): the agents
/// on top, an agent's models under them, the chosen one's levels, a button. Used wherever a model is picked: the composer, the
/// session panel, the settings, "Who does it" (docs/chat-ui.md).
///
/// What's picked takes effect once, when the panel closes, however it does: each change of a chat's model leaves a line there and
/// goes to its tasks. But a chat goes over to another agent only by the button, and so does whatever has a question to be answered
/// first, which comes in this same panel.
struct ModelSheet: View {
    let store: AppStore // not from the environment: the Mac's sheets don't get it by themselves
    /// What's chosen now; nil: as the chat (a task's only).
    let now: ModelPick?
    /// A task's: the row that leaves it to the chat, with what that has now.
    var asChat: String? = nil
    /// A chat that has begun: another agent's model is taken only by the button.
    var begun = false
    /// What has to be asked before this is taken; nil: nothing.
    var ask: (ModelPick?) -> SwitchAsk? = { _ in nil }
    /// The chat is at work, and its server can't switch agents then.
    var waits = false
    let set: (ModelPick?) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var tab: Engine
    @State private var picked: ModelPick?
    /// Another agent's model in a chat: only the button takes it.
    @State private var other: ModelPick?
    @State private var asking: SwitchAsk?
    /// The button was pressed for another agent, or its question answered: what's on the screen is taken.
    @State private var agreed = false
    @State private var listHeight: CGFloat = 0
    @State private var chrome: CGFloat = 0
    @State private var askHeight: CGFloat = 380
    /// The list's height is that of the agent it opened on, and stays: the agents on top don't move under the finger.
    @State private var opened: CGFloat?

    init(store: AppStore, now: ModelPick?, asChat: String? = nil, startsAt: Engine? = nil, begun: Bool = false,
         ask: @escaping (ModelPick?) -> SwitchAsk? = { _ in nil }, waits: Bool = false, set: @escaping (ModelPick?) -> Void) {
        self.store = store
        self.now = now
        self.asChat = asChat
        self.begun = begun
        self.ask = ask
        self.waits = waits
        self.set = set
        _tab = State(initialValue: startsAt ?? Engine(now?.model ?? ""))
        _picked = State(initialValue: now)
    }

    private var agents: [Engine] { Engine.allCases.filter { !models($0).isEmpty } }
    /// "Default" isn't for a task: "as the chat" is there.
    private func models(_ e: Engine) -> [ModelInfo] { store.offered(e).filter { asChat == nil || $0.value != "default" } }
    private var own: Engine { Engine(now?.model ?? "") }
    /// The tab is of an agent the chat would have to go over to.
    private var elsewhere: Bool { begun && tab != own }
    /// What's picked of the agent on the screen.
    private var here: ModelPick? {
        let p = elsewhere ? other : picked
        return p.map { Engine($0.model) } == tab ? p : nil
    }
    private var chosen: ModelInfo? { here.flatMap { p in models(tab).first { $0.holds(p.model) } ?? models(tab).first { p.model.isEmpty && $0.resolvedModel == store.models.of("")?.resolvedModel } } }

    var body: some View {
        ZStack(alignment: .top) {
            if let asking {
                SwitchQuestion(ask: asking) { go in
                    if go { dismiss() } else { withAnimation(.smooth(duration: 0.3)) { self.asking = nil } }
                }
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { askHeight = $0 }
                .transition(.move(edge: .trailing).combined(with: .opacity))
            } else {
                choice.transition(.move(edge: .leading).combined(with: .opacity))
            }
        }
        .imageScale(.medium)
        #if targetEnvironment(macCatalyst)
        .frame(height: asking == nil ? height : nil, alignment: .top)
        .fixedSize(horizontal: false, vertical: asking != nil)
        #else
        .frame(maxHeight: .infinity, alignment: .top)
        #endif
        .panelLook([.height(asking == nil ? height : askHeight)])
        .onDisappear {
            if agreed { set(over ? other : picked) }
            else if picked != now, ask(picked) == nil { set(picked) } // with a question not answered: as it was
        }
    }

    private var height: CGFloat { chrome + (opened ?? 320) }

    private var choice: some View {
        VStack(spacing: 0) {
            top.onGeometryChange(for: CGFloat.self) { $0.size.height } action: { topHeight = $0; measure() }
            list
            bottom.onGeometryChange(for: CGFloat.self) { $0.size.height } action: { bottomHeight = $0; measure() }
        }
    }
    @State private var topHeight: CGFloat = 0
    @State private var bottomHeight: CGFloat = 0

    /// Only until it's open: what comes and goes later (the levels) takes its room from the list.
    private func measure() {
        guard topHeight > 0, bottomHeight > 0, listHeight > 0, opened == nil else { return }
        chrome = topHeight + bottomHeight
        opened = min(max(listHeight, asChat == nil ? 250 : 300), 400)
    }

    // MARK: The agents

    private var top: some View {
        VStack(alignment: .leading, spacing: 14) {
            if let asChat {
                Button {
                    Haptics.tap()
                    picked = nil
                } label: {
                    HStack(spacing: 10) {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(tr("As the chat", "Как в чате")).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                            Text(asChat).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(1)
                        }
                        Spacer(minLength: 8)
                        check(picked == nil)
                    }
                    .padding(.horizontal, 16).padding(.vertical, 10)
                    .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("model.asChat")
                .accessibilityAddTraits(picked == nil ? .isSelected : [])
            }
            if agents.count > 1 {
                Segments(items: agents, selected: tab, name: \.name, id: { "model.agent." + $0.name }) { e in
                    withAnimation(.smooth(duration: 0.2)) { tab = e }
                }
            }
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
    }

    // MARK: The models

    private var list: some View {
        ScrollViewReader { scroll in
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    ForEach(parts, id: \.title) { p in
                        VStack(alignment: .leading, spacing: 7) {
                            if !p.title.isEmpty { Text(p.title).font(.ui(13)).foregroundStyle(Theme.muted).padding(.leading, 4) }
                            VStack(spacing: 0) {
                                ForEach(p.models) { x in
                                    if x != p.models.first { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16) }
                                    row(x).id(x.value)
                                }
                            }
                            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
                        }
                    }
                }
                .padding(.horizontal, 22)
                .padding(.bottom, 4)
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { listHeight = $0; measure() }
            }
            .scrollBounceBehavior(.basedOnSize)
            .onAppear { if let c = chosen { scroll.scrollTo(c.value) } }
            .onChange(of: tab) { scroll.scrollTo(chosen?.value ?? parts.first?.models.first?.value, anchor: chosen == nil ? .top : nil) }
            // The levels have come up and taken room: the one just picked mustn't go behind them.
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { _ in if let c = chosen { scroll.scrollTo(c.value) } }
        }
    }

    /// By whose limit or money they use.
    private var parts: [(title: String, models: [ModelInfo])] {
        let all = models(tab)
        let some: [(title: String, models: [ModelInfo])] = switch tab {
        case .openCode: [(tr("Go subscription", "Подписка Go"), all.filter { ModelInfo.isGo($0.value) }),
                         (tr("OpenRouter, from the balance", "OpenRouter, с баланса"), all.filter { ModelInfo.isPaid($0.value) })]
        case .antigravity: [(tr("Google keeps the conversations", "Google хранит разговоры"), all.filter { ModelInfo.isGemini($0.value) }),
                            (tr("Others, with a limit of their own", "Другие, со своим лимитом"), all.filter { !ModelInfo.isGemini($0.value) })]
        default: [("", all)]
        }
        return some.filter { !$0.models.isEmpty }
    }

    private func row(_ x: ModelInfo) -> some View {
        let on = x.value == chosen?.value
        return Button {
            Haptics.tap()
            pick(x)
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                    if let d = x.note { Text(d).font(.ui(13)).foregroundStyle(Theme.muted) }
                }
                Spacer(minLength: 8)
                check(on)
            }
            .padding(.horizontal, 16).padding(.vertical, 7)
            .frame(minHeight: 46)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(elsewhere && waits)
        .opacity(elsewhere && waits ? 0.4 : 1)
        .accessibilityIdentifier("model.row")
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    private func check(_ on: Bool) -> some View {
        Image(systemName: "checkmark").font(.ui(14, .bold)).foregroundStyle(Theme.accent).opacity(on ? 1 : 0).accessibilityHidden(true)
    }

    /// Another model of the same agent keeps the level that was chosen, if it has it. The agents' levels cost
    /// differently, so another agent's starts on its usual one.
    private func pick(_ x: ModelInfo) {
        let was = here
        let kept = was.flatMap { p in p.effort.isEmpty ? chosen?.levels?.first { $0.model == p.model }?.id : p.effort }
        take(x.pick(kept ?? ""))
    }

    private func take(_ p: ModelPick) {
        withAnimation(.smooth(duration: 0.2)) { if elsewhere { other = p } else { picked = p } }
    }

    /// The button gives the chat to another agent.
    private var over: Bool { elsewhere && here != nil }
    /// What the button has to ask first.
    private var pending: SwitchAsk? { over ? ask(other) : !elsewhere && picked != now ? ask(picked) : nil }

    // MARK: The levels and the button

    @ViewBuilder private var bottom: some View {
        VStack(alignment: .leading, spacing: 14) {
            if let x = chosen, let p = here, let levels = x.levels, !levels.isEmpty {
                VStack(alignment: .leading, spacing: 8) {
                    Text(tr("Effort", "Уровень размышления")).font(.ui(15, .semibold)).foregroundStyle(Theme.text).padding(.leading, 4)
                    // Where the usual one isn't known (OpenCode), it's a choice of its own.
                    let ids = (x.level == nil ? [""] : []) + levels.map(\.id)
                    Segments(items: ids, selected: x.effort(p), name: { $0.isEmpty ? tr("Usual", "Обычный") : ModelInfo.effortName($0) }, id: { "model.effort." + ($0.isEmpty ? "usual" : $0) }) { take(x.pick($0)) }
                    Text(about(x, p)).font(.ui(13)).foregroundStyle(Theme.muted)
                        .lineLimit(2, reservesSpace: true)
                        .fixedSize(horizontal: false, vertical: true).padding(.horizontal, 4)
                }
                .transition(.opacity)
            }
            Button {
                Haptics.tap()
                if let q = pending {
                    withAnimation(.smooth(duration: 0.3)) { asking = q.going { agreed = true } }
                } else {
                    agreed = over
                    dismiss()
                }
            } label: {
                let more = pending == nil ? "" : "…" // a question comes first
                Text(over ? tr("Switch to \(tab.name)", "Сменить на \(tab.name)") + more : more.isEmpty ? tr("Done", "Готово") : tr("Next", "Далее"))
                    .font(.ui(16, .semibold))
                    .foregroundStyle(over ? Theme.ground : Theme.text)
                    .frame(maxWidth: .infinity).frame(height: 50)
                    .background(over ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised), in: .rect(cornerRadius: 15, style: .continuous))
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .keyboardShortcut(.defaultAction)
            .accessibilityIdentifier("model.done")
        }
        .padding(.horizontal, 22)
        .padding(.top, 14)
        .padding(.bottom, 12)
        #if targetEnvironment(macCatalyst)
        .padding(.bottom, 10)
        #endif
    }

    private func about(_ x: ModelInfo, _ p: ModelPick) -> String {
        if x.effort(p) == "ultra" {
            return tr("Ultra also gives parts of the work to several subagents at once. The limit goes fastest.", "Ultra ещё и раздаёт части работы нескольким субагентам сразу. Лимит уходит быстрее всего.")
        }
        let usual = x.level.map { tr("Usual for it: \(ModelInfo.effortName($0)). ", "Обычный для неё: \(ModelInfo.effortName($0)). ") } ?? ""
        return usual + (ModelInfo.isPaid(x.value) ? tr("Higher thinks longer and costs more.", "Чем выше, тем дольше думает и дороже стоит.")
            : tr("Higher thinks longer and uses more of the limit.", "Чем выше, тем дольше думает и больше тратит лимит."))
    }
}

/// A row of a few choices of equal width.
private struct Segments<T: Hashable>: View {
    let items: [T]
    let selected: T?
    let name: (T) -> String
    let id: (T) -> String
    let pick: (T) -> Void

    var body: some View {
        HStack(spacing: 2) {
            ForEach(items, id: \.self) { x in
                let on = x == selected
                Button {
                    Haptics.tap()
                    pick(x)
                } label: {
                    Text(name(x))
                        .font(.ui(items.count > 5 ? 13 : 14, on ? .semibold : .medium)).lineLimit(1).minimumScaleFactor(0.7)
                        .foregroundStyle(on ? Theme.accent : Theme.text.opacity(0.75))
                        .padding(.horizontal, 1)
                        .frame(maxWidth: .infinity).frame(height: 38)
                        .background(on ? Theme.accent.opacity(0.14) : .clear, in: .rect(cornerRadius: 11, style: .continuous))
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier(id(x))
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
        .padding(3)
        .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
    }
}
