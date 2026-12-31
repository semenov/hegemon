import Foundation
import Observation

// Apple's rule 5.1.2(i): personal data may go to somebody else's AI only once the person has been told whose it is and has agreed. So before the first
// words go from this device to an agent, a card says what its company gets (Views/ConsentCard.swift); without a yes nothing is sent. Once for
// each agent, taken back in the settings. In the app and in "Share" (HegemonShare), which know one another's. docs/first-launch.md, Consent.

@MainActor @Observable final class Consent {
    static let shared = make()

    /// The agents agreed to, by their tags ("claude"), and when.
    private(set) var agreed: [String: Date] = [:]
    @ObservationIgnored private let kept: UserDefaults
    /// Never asks: UI tests and the simulator, which would find the card in the way of everything.
    @ObservationIgnored private let always: Bool
    private static let key = "consent"

    init(_ kept: UserDefaults, always: Bool = false) {
        (self.kept, self.always) = (kept, always)
        look()
    }

    private static func make() -> Consent {
        #if DEBUG
        if UserDefaults.standard.bool(forKey: "demoConsent"), let d = UserDefaults(suiteName: "demoConsent") { // -demoConsent YES: as on a new device
            d.removeObject(forKey: key)
            return Consent(d)
        }
        #if targetEnvironment(simulator)
        return Consent(.standard, always: true)
        #else
        if NSClassFromString("XCTestCase") != nil { return Consent(.standard, always: true) }
        #endif
        #endif
        return Consent(AppGroup.folder == nil ? .standard : UserDefaults(suiteName: AppGroup.id) ?? .standard)
    }

    /// The other one of the two, the app or "Share", may have been told since.
    func look() {
        let now = kept.dictionary(forKey: Self.key) as? [String: Date] ?? [:]
        if now != agreed { agreed = now }
    }

    func has(_ agent: String) -> Bool {
        if always { return true }
        look()
        return agreed[agent] != nil
    }

    func give(_ agent: String) {
        look()
        agreed[agent] = .now
        kept.set(agreed, forKey: Self.key)
    }

    func takeBack(_ agent: String) {
        look()
        agreed[agent] = nil
        kept.set(agreed, forKey: Self.key)
    }
}

/// What the card says, by the agent's tag: "Share" doesn't know `Engine`.
enum ConsentWords {
    /// The privacy policy, a page of the relay's (relay/privacy.go), in the app's language. It opens with no computer connected.
    @MainActor static var policy: URL { URL(string: "https://lunokod.semenov.ai/privacy?lang=" + Language.shared.code)! }

    static func name(_ agent: String) -> String {
        switch agent {
        case "codex": "Codex"
        case "opencode": "OpenCode"
        case "antigravity": "Antigravity"
        default: "Claude"
        }
    }

    static func title(_ agent: String) -> String { tr("May \(name(agent)) get your data?", "Передавать данные \(name(agent))?") }

    static func whose(_ agent: String) -> String {
        switch agent {
        case "codex": tr("Codex runs on your computer, but the model behind it is on OpenAI's servers. OpenAI gets:", "Codex работает на вашем компьютере, но сама модель находится на серверах OpenAI. OpenAI получит:")
        case "opencode": tr("OpenCode runs on your computer, but the models are on other companies' servers. OpenCode and the company whose model you've chosen get:",
                            "OpenCode работает на вашем компьютере, но сами модели находятся на чужих серверах. OpenCode и компания, чью модель вы выбрали, получат:")
        case "antigravity": tr("Antigravity runs on your computer, but the model behind it is on Google's servers. Google gets:", "Antigravity работает на вашем компьютере, но сама модель находится на серверах Google. Google получит:")
        default: tr("Claude runs on your computer, but the model behind it is on Anthropic's servers. Anthropic gets:", "Claude работает на вашем компьютере, но сама модель находится на серверах Anthropic. Anthropic получит:")
        }
    }

    static var what: [String] {
        [tr("your messages and what you attach to them", "ваши сообщения и всё, что вы к ним приложите"),
         tr("the project's files the agent reads, and what its commands print", "файлы проекта, которые агент прочтёт, и вывод его команд")]
    }

    static func more(_ agent: String) -> [String] {
        (agent == "antigravity" ? [google] : []) + [others, relay]
    }

    /// backend/gate.go (the judges), naming.go, topics.go, describe.go.
    static var others: String {
        tr("For small things Lunokod may also ask another agent you're signed in to on the computer: to check a risky step, to name a chat, to describe a project by its README and list of files. It gets only what that takes.",
           "По мелочам Lunokod может спросить и другого агента, в которого вы вошли на компьютере: проверить рискованный шаг, назвать чат, описать проект по README и списку файлов. Он получит только нужное для этого.")
    }
    static var relay: String {
        tr("Lunokod's own server passes everything on encrypted and can't read your chats.", "Сервер Lunokod передаёт всё в зашифрованном виде и прочитать ваши чаты не может.")
    }
    static var google: String {
        tr("Google keeps these conversations, its people may read them, and they're used to improve its products. Better not for private code.",
           "Google хранит эти разговоры, их могут читать его сотрудники, и по ним улучшают его продукты. Для закрытого кода лучше не брать.")
    }
    static func no(_ agent: String) -> String { tr("Without your consent \(name(agent)) gets nothing from this device.", "Без вашего согласия \(name(agent)) ничего не получит с этого устройства.") }
}
