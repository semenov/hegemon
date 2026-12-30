import SwiftUI

/// What the user has gone over to before, on any of their devices (backend/switched.go).
struct Switched: Codable, Equatable, Sendable {
    /// A chat, to another agent.
    var before = false
    /// To a model paid from the OpenRouter balance, a chat or a task.
    var paid = false
    /// To Antigravity.
    var google = false

    /// The computer notes the same; this is until its word comes.
    mutating func note(from: String, to: String, chat: Bool) {
        let other = Engine(from) != Engine(to)
        if chat, other { before = true }
        if ModelInfo.isPaid(to), !ModelInfo.isPaid(from) { paid = true }
        if other, Engine(to) == .antigravity { google = true }
    }
}

/// What's asked before a chat or a task goes over to another agent: from whom to whom, and why it's asked. All of it, what the new
/// one gets and whose limit it takes, only before a chat's first switch; after that a switch is made at once, but where it
/// costs money, is told to Google (once each) or ends what runs (docs/engines.md, Switching to another agent). A panel of our own: the system's dialog pointed at the menu that had just closed (docs/chat-ui.md).
struct SwitchAsk: Identifiable {
    struct Side {
        var agent: String
        var model: String
        /// How hard it thinks.
        var level: String? = nil
    }

    struct Line: Identifiable {
        var icon: String
        var text: String
        var id: String { text }
    }

    let id = UUID()
    var title = tr("Switch to another agent?", "Сменить агента?")
    var button = tr("Switch", "Переключить")
    var from: Side
    var to: Side
    var lines: [Line]
    var go: () -> Void = {}

    func going(_ go: @escaping () -> Void) -> SwitchAsk { var a = self; a.go = go; return a }

    /// What has to be said before the first time only: the money, and what Google keeps.
    static func warnings(from: String, to: String, known: Switched, tasks: Bool) -> [Line] {
        if ModelInfo.isPaid(to), !ModelInfo.isPaid(from), !known.paid { return [paid(tasks: tasks)] }
        if Engine(to) == .antigravity, Engine(from) != .antigravity, !known.google { return [google] }
        return []
    }

    private static func paid(tasks: Bool) -> Line {
        Line(icon: "creditcard", text: tasks ? tr("It's paid from your OpenRouter balance, the tasks too.", "Оплачивается с баланса OpenRouter, задачи тоже.")
             : tr("It's paid from your OpenRouter balance.", "Оплачивается с баланса OpenRouter."))
    }
    private static var google: Line { Line(icon: "eye", text: Engine.googleKeeps) }

    /// Whose limits or money a model takes, and what Google does with what it's told.
    static func price(_ model: String) -> [Line] {
        let limit = { (s: String) in Line(icon: "gauge.with.dots.needle.33percent", text: s) }
        switch Engine(model) {
        case .claude: return [limit(tr("It uses your Claude plan.", "Расходуются лимиты вашего плана Claude."))]
        case .codex: return [limit(tr("It uses your ChatGPT plan.", "Расходуются лимиты вашего плана ChatGPT."))]
        case .openCode where ModelInfo.isGo(model): return [limit(tr("It uses your OpenCode Go plan.", "Расходуются лимиты подписки OpenCode Go."))]
        case .openCode: return [paid(tasks: true)]
        case .antigravity: return [limit(tr("It uses your Google account's limits.", "Расходуются лимиты вашего аккаунта Google.")), google]
        }
    }
}

extension View {
    func asksSwitch(_ ask: Binding<SwitchAsk?>) -> some View {
        panel(item: ask, width: 580, closes: false) { SwitchSheet(ask: $0) }
    }
}

private struct SwitchSheet: View {
    let ask: SwitchAsk
    @Environment(\.dismiss) private var dismiss
    @State private var height: CGFloat = 380

    var body: some View {
        SwitchQuestion(ask: ask) { _ in dismiss() }
        .imageScale(.medium) // opened from a menu's row it would take the menu's larger one
        #if targetEnvironment(macCatalyst)
        .fixedSize(horizontal: false, vertical: true)
        #else
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        #endif
        .panelLook([.height(height)])
    }
}

/// The question itself: a panel of its own, or the second page of the model's (ModelSheet).
struct SwitchQuestion: View {
    let ask: SwitchAsk
    /// After Cancel (false) or Switch, which has done it by then.
    let close: (Bool) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            Text(ask.title).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityAddTraits(.isHeader)
            HStack(spacing: 12) {
                side(ask.from, color: Theme.muted)
                Image(systemName: "arrow.right").font(.ui(16, .semibold)).foregroundStyle(Theme.accent).accessibilityHidden(true)
                side(ask.to, color: Theme.text)
            }
            .padding(.horizontal, 16).padding(.vertical, 13)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
            VStack(alignment: .leading, spacing: 13) {
                ForEach(ask.lines) { l in
                    HStack(alignment: .firstTextBaseline, spacing: 12) {
                        Image(systemName: l.icon).font(.ui(15)).foregroundStyle(Theme.violet).frame(width: 24).accessibilityHidden(true)
                        Text(l.text).font(.ui(15.5)).foregroundStyle(Theme.text)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            }
            HStack(spacing: 10) {
                button(tr("Cancel", "Отмена"), color: Theme.text, ground: AnyShapeStyle(Theme.raised)) { close(false) }
                    .keyboardShortcut(.cancelAction)
                    .accessibilityIdentifier("switch.cancel")
                button(ask.button, color: Theme.ground, ground: AnyShapeStyle(Theme.aurora)) { Haptics.tap(); ask.go(); close(true) }
                    .keyboardShortcut(.defaultAction)
                    .accessibilityIdentifier("switch.go")
            }
            .padding(.top, 2)
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        #if targetEnvironment(macCatalyst)
        .padding(.bottom, 10) // no cross: Cancel and Escape are here
        #endif
    }

    private func side(_ s: SwitchAsk.Side, color: Color) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            if s.agent != s.model { Text(s.agent).font(.ui(13)).foregroundStyle(Theme.muted) }
            Text(s.model).font(.ui(16, .semibold)).foregroundStyle(color)
                .lineLimit(3).fixedSize(horizontal: false, vertical: true)
            if let l = s.level { Text(ModelInfo.effortName(l)).font(.ui(13)).foregroundStyle(Theme.muted) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }

    private func button(_ title: String, color: Color, ground: AnyShapeStyle, _ act: @escaping () -> Void) -> some View {
        Button {
            act()
        } label: {
            Text(title)
                .font(.ui(16, .semibold)).lineLimit(1).minimumScaleFactor(0.8)
                .foregroundStyle(color)
                .frame(maxWidth: .infinity)
                .frame(height: 50)
                .background(ground, in: .rect(cornerRadius: 15, style: .continuous))
                .contentShape(.rect(cornerRadius: 15, style: .continuous))
        }
        .buttonStyle(.plain)
    }
}

extension ChatModel {
    /// The chat's agent and model now.
    var side: SwitchAsk.Side { .init(agent: meta.engine.name, model: Models.label((meta.model, meta.modelId), list: store?.models ?? []), level: store?.models.level(pick)) }

    /// What has to be asked before the chat goes over to this model; nil: nothing, it goes at once. `explains`: before the first switch
    /// all of it is told; not where the button itself says that it goes on from here.
    func question(to p: ModelPick, explains: Bool = true) -> SwitchAsk? {
        let now = meta.model ?? "", known = store?.switched ?? Switched()
        let other = Engine(p.model) != meta.engine
        let lines = other && explains && !known.before ? switchLines + SwitchAsk.price(p.model)
            : (other ? endedLine : []) + SwitchAsk.warnings(from: now, to: p.model, known: known, tasks: true)
        guard !lines.isEmpty else { return nil }
        var ask = SwitchAsk(from: side, to: .init(agent: Engine(p.model).name, model: Models.label((p.model, nil), list: store?.models ?? []), level: store?.models.level(p)), lines: lines)
        if !other { ask.title = tr("Switch to a paid model?", "Перейти на платную модель?") }
        return ask
    }

    /// What's running in the background, the chat's and that of the tasks which go along: their sessions end.
    private var endedLine: [SwitchAsk.Line] {
        let theirs = todos.contains { $0.done == nil && $0.running == true && $0.chosen != true && $0.background?.isEmpty == false }
        guard state.background?.isEmpty == false || theirs else { return [] }
        return [.init(icon: "stop.circle", text: tr("What runs in the background is ended.", "То, что работает в фоне, остановится."))]
    }

    /// The same for a task alone, for which nothing is explained: its page says that another goes on from the same place.
    /// Nil: as the chat.
    func question(for t: Todo, to p: ModelPick?) -> SwitchAsk? {
        guard let store else { return nil }
        let to = p ?? pick, name = { (m: String) in Models.label((m, nil), list: store.models) }
        let other = Engine(to.model) != t.engine
        var lines: [SwitchAsk.Line] = []
        if other, t.running == true, t.background?.isEmpty == false {
            lines.append(.init(icon: "stop.circle", text: tr("What this task runs in the background is ended.", "То, что эта задача запустила в фоне, остановится.")))
        }
        if p != nil { lines += SwitchAsk.warnings(from: t.model ?? "", to: to.model, known: store.switched, tasks: false) }
        guard !lines.isEmpty else { return nil }
        var ask = SwitchAsk(from: .init(agent: t.engine.name, model: name(t.model ?? "")), to: .init(agent: Engine(to.model).name, model: name(to.model), level: store.models.level(to)), lines: lines)
        if !other { ask.title = tr("Switch to a paid model?", "Перейти на платную модель?") }
        return ask
    }

    /// What goes over with the chat to another agent and what doesn't.
    private var switchLines: [SwitchAsk.Line] {
        var all = [SwitchAsk.Line(icon: "text.bubble", text: tr("It gets this conversation: the latest messages whole, the earlier ones in short.",
                                                                "Он получит этот разговор: последние сообщения целиком, более ранние коротко."))]
        if state.busy {
            all.append(.init(icon: "arrow.uturn.forward", text: tr("What's being done now is cut off, and it goes on from the same place.", "То, что делается сейчас, прервётся, и он продолжит с того же места.")))
        }
        all += endedLine
        let open = todos.filter { $0.done == nil }
        let go = open.filter { $0.chosen != true }, stay = open.count - go.count
        var tasks: [String] = []
        if !go.isEmpty {
            tasks.append(tr("The project's tasks go too (\(go.count))", "Задачи проекта перейдут тоже (\(go.count))")
                + (go.contains { $0.running == true } ? tr(", the one being done from where it is.", ", начатая — с того же места.") : "."))
        }
        if stay > 0 { tasks.append(tr("Those you picked an agent for stay with it (\(stay)).", "Те, для которых вы сами выбрали агента, останутся у него (\(stay)).")) }
        if !tasks.isEmpty { all.append(.init(icon: "checklist", text: tasks.joined(separator: " "))) }
        return all
    }
}
