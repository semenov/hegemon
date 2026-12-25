import Foundation

/// Why there's no connection to the computer, as the list and the settings say it (`OfflineNote`).
enum Trouble: Equatable {
    case noInternet, noRelay, computer, silent, removed, oldApp, other(String)

    init(_ error: Error) {
        self = switch error {
        case RelayConnection.RelayError.noInternet: .noInternet
        case RelayConnection.RelayError.noRelay: .noRelay
        case RelayConnection.RelayError.offline: .computer
        case RelayConnection.RelayError.timeout, RelayConnection.RelayError.connectionLost: .silent
        case RelayConnection.RelayError.notPaired: .removed
        case RelayConnection.RelayError.oldApp: .oldApp
        default: .other(error.localizedDescription)
        }
    }

    func title(_ name: String) -> String {
        switch self {
        case .noInternet: tr("There's no internet on this device", "На этом устройстве нет интернета")
        case .noRelay: tr("Hegemon's server doesn't answer", "Сервер Hegemon не отвечает")
        case .computer: tr("\(name) is offline", "Компьютер \(name) не в сети")
        case .silent: tr("\(name) doesn't answer", "Компьютер \(name) не отвечает")
        case .removed: tr("This device is no longer connected to \(name)", "Это устройство больше не подключено к \(name)")
        case .oldApp: Update.appTitle
        case .other: tr("No connection to \(name)", "Нет связи с \(name)")
        }
    }

    /// What to do about it. Markdown.
    var advice: String {
        switch self {
        case .noInternet: tr("The app connects by itself once it's back.", "Когда он появится, приложение подключится само.")
        case .noRelay: tr("Check the internet here, and the VPN if there is one. The app keeps trying by itself.",
                          "Проверьте здесь интернет и VPN, если он включён. Приложение само пробует снова.")
        case .computer: tr("Check that it's on, awake and on the internet, and that `hegemon serve` runs on it. The app connects by itself then.",
                           "Проверьте, что он включён, не спит, подключён к интернету и на нём работает `hegemon serve`. Тогда приложение подключится само.")
        case .silent: tr("The internet may be slow, here or there. The app keeps trying by itself.",
                         "Возможно, интернет медленный, здесь или у него. Приложение само пробует снова.")
        case .removed: tr("The chats are still on the computer. To see them here again, connect with a new code.",
                          "Чаты остались на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду.")
        case .oldApp: tr("It's too old for this computer. ", "Оно слишком старое для этого компьютера. ") + Update.appHow
        case .other(let why): why + (why.hasSuffix(".") ? " " : ". ") + tr("The app keeps trying by itself.", "Приложение само пробует снова.")
        }
    }
}
