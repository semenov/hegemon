import CryptoKit
import Foundation
import UserNotifications

/// The buttons of a notification (docs/lock-screen.md). iOS takes them from a category it knows beforehand, and ours have other words each
/// time, so the extension makes the category as the notification comes. The app reads from the button's ID what was pressed.
enum NoteButtons {
    static let say = "say", allow = "allow", deny = "deny", go = "go", pick = "pick."
    /// With so many, those no notification uses any more go.
    private static let most = 40

    static func category(_ kind: String, _ picks: [String], in tongue: Tongue) -> UNNotificationCategory? {
        func tr(_ en: Phrase, _ ru: String) -> String { tongue == .english ? en.text : tongue == .russian ? ru : Wordbook.of(tongue).say(en) { ru } }
        // What gives an agent a free hand on the computer needs an unlocked phone. The answers it has made up itself don't, nor a no.
        let own = UNTextInputNotificationAction(identifier: say, title: kind == "pick" ? tr("Another answer…", "Свой ответ…") : tr("Answer…", "Ответить…"), options: [.authenticationRequired],
                                                icon: UNNotificationActionIcon(systemImageName: "text.bubble"),
                                                textInputButtonTitle: tr("Send", "Отправить"), textInputPlaceholder: tr("Your answer", "Ваш ответ"))
        var all: [UNNotificationAction]
        switch kind {
        case "pick": all = picks.enumerated().map { UNNotificationAction(identifier: pick + String($0), title: $1) } + [own]
        case "allow":
            all = [UNNotificationAction(identifier: allow, title: tr("Allow", "Разрешить"), options: [.authenticationRequired], icon: UNNotificationActionIcon(systemImageName: "checkmark")),
                   UNNotificationAction(identifier: deny, title: tr("Don't allow", "Не разрешать"), options: [.destructive], icon: UNNotificationActionIcon(systemImageName: "hand.raised")), own]
        case "go": all = [UNNotificationAction(identifier: go, title: tr("Go on", "Продолжить"), icon: UNNotificationActionIcon(systemImageName: "play"))]
        case "say": all = [own]
        default: return nil
        }
        let words = ([kind, tongue.rawValue] + picks).joined(separator: "\n")
        let id = "h-" + SHA256.hash(data: Data(words.utf8)).prefix(12).map { String(format: "%02x", $0) }.joined()
        return UNNotificationCategory(identifier: id, actions: all, intentIdentifiers: [])
    }

    /// Makes it known to iOS, then `done`: asked for the list once more, iOS has taken it in by then.
    static func register(_ c: UNNotificationCategory, _ done: @escaping @Sendable () -> Void) {
        let center = UNUserNotificationCenter.current()
        center.getNotificationCategories { known in
            if known.contains(where: { $0.identifier == c.identifier }) { return done() }
            func set(_ kept: Set<UNNotificationCategory>) {
                center.setNotificationCategories(kept.union([c]))
                center.getNotificationCategories { _ in done() }
            }
            guard known.count >= most else { return set(known) }
            center.getDeliveredNotifications { notes in
                let used = Set(notes.map(\.request.content.categoryIdentifier))
                set(known.filter { used.contains($0.identifier) })
            }
        }
    }
}
