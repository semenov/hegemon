import SwiftUI
import UIKit

extension Consent {
    /// In the example nobody's agent is there and nothing leaves the device.
    func has(_ e: Engine) -> Bool { Computers.shared.current.isExample || has(e.tag) }

    /// Whether words may go to that agent; the card asks if it isn't known yet. It comes over whatever is on the screen, by UIKit: words are sent
    /// from the chat, from panels, pages and menus alike.
    func ask(_ e: Engine) async -> Bool {
        while !has(e) {
            if let open = Self.open {
                let yes = await open.task.value
                if open.agent == e.tag { return yes }
                continue
            }
            let task = Task { await Self.card(e.tag) }
            Self.open = (e.tag, task)
            let yes = await task.value
            Self.open = nil
            return yes
        }
        return true
    }

    /// nil: go on. Else why it wasn't sent.
    func stops(_ e: Engine) async -> String? { await ask(e) ? nil : ConsentWords.no(e.tag) }

    private static var open: (agent: String, task: Task<Bool, Never>)?

    private static func card(_ agent: String) async -> Bool {
        hideKeyboard()
        // A page or a menu may be on its way out, and UIKit shows nothing over one that is.
        var top: UIViewController?
        for _ in 0..<40 {
            top = MacFiles.topController()
            if let t = top, !t.isBeingDismissed, !t.isBeingPresented, !(t is UIAlertController) { break }
            try? await Task.sleep(for: .milliseconds(50))
        }
        guard let top, !top.isBeingDismissed else { return false }
        return await withCheckedContinuation { c in top.present(ConsentHost(agent) { c.resume(returning: $0) }, animated: true) }
    }
}

struct NoConsent: LocalizedError { let errorDescription: String? }

// Whom words go to.
extension ChatModel {
    /// The one that gets the next message: another may have been picked just now.
    var hears: Engine { comingModel.map { Engine($0.model) } ?? meta.engine }
    func engine(ofTask id: String) -> Engine { todo(id)?.doer ?? meta.engine }
}

extension AppStore {
    /// What a new chat starts on.
    var firstEngine: Engine { Engine(startsOn?.model ?? settings?.model ?? "") }
    func engine(in project: String) -> Engine { chats.first { $0.project == project }?.engine ?? firstEngine }
    func engine(of e: InboxEntry) -> Engine {
        Engine(by: e.by.engine) ?? (chats + (topics ?? [])).first { $0.id == e.chat }?.engine ?? .claude
    }
}

/// The card on the screen. Closed in any way without Agree, it's a no for now.
private final class ConsentHost: UIHostingController<AnyView> {
    private var yes = false
    private var done: ((Bool) -> Void)?

    init(_ agent: String, _ done: @escaping (Bool) -> Void) {
        super.init(rootView: AnyView(EmptyView()))
        self.done = done
        let card = ConsentCard(agent: agent) { [weak self] in
            if $0 { Haptics.tap(); Consent.shared.give(agent) }
            self?.yes = $0
            self?.dismiss(animated: true)
        }
        #if targetEnvironment(macCatalyst)
        rootView = AnyView(MacPanel(width: 520) { ScrollView { card }.scrollBounceBehavior(.basedOnSize) }.environment(\.locale, Language.shared.locale))
        modalPresentationStyle = .overFullScreen
        modalTransitionStyle = .crossDissolve
        view.backgroundColor = .clear
        #else
        rootView = AnyView(ScrollView { card }.scrollBounceBehavior(.basedOnSize).environment(\.locale, Language.shared.locale))
        view.backgroundColor = UIColor(Theme.surface)
        let ruler = UIHostingController(rootView: card)
        sheetPresentationController?.detents = [.custom { [weak self] context in
            let width = self?.presentingViewController?.view.window?.bounds.width ?? 390
            return min(ruler.sizeThatFits(in: CGSize(width: min(width, 540), height: .greatestFiniteMagnitude)).height, context.maximumDetentValue)
        }]
        sheetPresentationController?.prefersGrabberVisible = true
        sheetPresentationController?.preferredCornerRadius = 28
        #endif
    }
    @MainActor required dynamic init?(coder: NSCoder) { fatalError() }

    override func viewDidDisappear(_ animated: Bool) {
        super.viewDidDisappear(animated)
        done?(yes)
        done = nil
    }
}

/// The settings' page: who gets what, and taking it back.
struct ConsentSheet: View {
    @Environment(AppStore.self) private var store
    private var consent: Consent { .shared }

    /// Those that are on the computer, and any agreed to before.
    private var agents: [Engine] {
        Engine.allCases.filter { e in consent.has(e.tag) || !store.agentsKnown || store.agent(e).state != .absent }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                Text(Self.title).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                Text(tr("Your messages, what you attach and the project's files an agent reads go to its company. Without your consent nothing goes to it from this device; what's typed stays in the box.",
                        "Ваши сообщения, приложенное к ним и файлы проекта, которые прочтёт агент, уходят его компании. Без вашего согласия с этого устройства ей ничего не отправится, набранный текст останется в поле."))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
                VStack(spacing: 0) {
                    ForEach(agents) { e in
                        if e != agents.first { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16) }
                        Toggle(isOn: Binding(get: { consent.agreed[e.tag] != nil || consent.has(e.tag) }, set: { on in
                            if on { Task { _ = await consent.ask(e) } } else { Haptics.tap(); consent.takeBack(e.tag) }
                        })) {
                            VStack(alignment: .leading, spacing: 3) {
                                Text(e.name).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                                Text(company(e)).font(.ui(13)).foregroundStyle(Theme.muted)
                            }
                        }
                        .tint(Theme.accent.opacity(0.7))
                        .padding(.horizontal, 16).padding(.vertical, 12)
                        .accessibilityIdentifier("consent." + e.tag)
                    }
                }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                Text(tr("Turned off, an agent finishes what it's already doing on the computer. To stop that, use Stop in its chat.",
                        "Если выключить, агент всё же доделает на компьютере то, что уже начал. Остановить это можно кнопкой «Остановить» в чате."))
                    .font(.ui(14)).foregroundStyle(Theme.muted)
                Text(ConsentWords.others).font(.ui(14)).foregroundStyle(Theme.muted)
                Text(ConsentWords.relay).font(.ui(14)).foregroundStyle(Theme.muted)
            }
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
        .onAppear { consent.look() }
    }

    /// Beside its row in the settings: names while there's room for them, else how many.
    static var agreed: String {
        let on = Engine.allCases.filter { Consent.shared.has($0) }.map(\.name)
        return on.count > 2 ? "\(on.count)" : on.joined(separator: ", ")
    }
    static var title: String { tr("Data for agents", "Данные для агентов") }

    private func company(_ e: Engine) -> String {
        switch e {
        case .claude: "Anthropic"
        case .codex: "OpenAI"
        case .openCode: tr("OpenCode and the model's company", "OpenCode и компания модели")
        case .antigravity: "Google"
        }
    }
}
