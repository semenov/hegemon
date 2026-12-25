import SwiftUI

/// What's asked before a chat or a task goes over to another agent: from whom to whom, what the new one gets, whose
/// limit or money it takes. A panel of our own: the system's dialog pointed at the menu that had just closed (docs/chat-ui.md).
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
    var go: () -> Void

    /// Whose limits or money a model takes, and what Google does with what it's told.
    static func price(_ model: String) -> [Line] {
        let limit = { (s: String) in Line(icon: "gauge.with.dots.needle.33percent", text: s) }
        switch Engine(model) {
        case .claude: return [limit(tr("It uses your Claude plan.", "Расходуются лимиты вашего плана Claude."))]
        case .codex: return [limit(tr("It uses your ChatGPT plan.", "Расходуются лимиты вашего плана ChatGPT."))]
        case .openCode where ModelInfo.isGo(model): return [limit(tr("It uses your OpenCode Go plan.", "Расходуются лимиты подписки OpenCode Go."))]
        case .openCode: return [Line(icon: "creditcard", text: tr("It's paid from your OpenRouter balance, the tasks too.", "Оплачивается с баланса OpenRouter, задачи тоже."))]
        case .antigravity: return [limit(tr("It uses your Google account's limits.", "Расходуются лимиты вашего аккаунта Google.")), Line(icon: "eye", text: Engine.googleKeeps)]
        }
    }
}

extension View {
    func asksSwitch(_ ask: Binding<SwitchAsk?>) -> some View {
        sheet(item: ask) { SwitchSheet(ask: $0) }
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
        // The Mac ignores the detent, and its sheet left a third of the window empty under the buttons.
        .frame(width: 580)
        .fixedSize(horizontal: false, vertical: true)
        .presentationSizing(.fitted)
        #else
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        #endif
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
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
        .padding(.bottom, 10) // no macCloseButton: Cancel and Escape are here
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

    /// Before the chat goes over to another agent's model, picked in the panel.
    func asksSwitch(to p: ModelPick, go: @escaping () -> Void) -> SwitchAsk {
        SwitchAsk(from: side, to: .init(agent: Engine(p.model).name, model: Models.label((p.model, nil), list: store?.models ?? []), level: store?.models.level(p)),
                  lines: switchLines + SwitchAsk.price(p.model), go: go)
    }

    /// What goes over with the chat to another agent and what doesn't.
    var switchLines: [SwitchAsk.Line] {
        var all = [SwitchAsk.Line(icon: "text.bubble", text: tr("It gets this conversation: the latest messages whole, the earlier ones in short.",
                                                                "Он получит этот разговор: последние сообщения целиком, более ранние коротко."))]
        if state.busy {
            all.append(.init(icon: "arrow.uturn.forward", text: tr("What's being done now is cut off, and it goes on from the same place.", "То, что делается сейчас, прервётся, и он продолжит с того же места.")))
        }
        if let n = state.background?.count, n > 0 {
            all.append(.init(icon: "stop.circle", text: tr("What runs in the background is ended.", "То, что работает в фоне, остановится.")))
        }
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
