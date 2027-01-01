import SwiftUI
import UIKit

/// Lunokod in another app's "Share" (docs/share.md).
@objc(ShareController)
final class ShareController: UIViewController {
    /// Once in the process, which iOS may keep for the next share: a second swap would undo the first.
    private static let once: Void = PlainTyping.install()

    override func viewDidLoad() {
        super.viewDidLoad()
        _ = Self.once
        overrideUserInterfaceStyle = .dark
        view.backgroundColor = UIColor(Theme.ground)
        let book = ShareBook.read()
        // The language picked in the app; before anything is said (Language.shared reads it once).
        if let l = book?.language { UserDefaults.standard.set([l], forKey: "AppleLanguages") }
        let items = extensionContext?.inputItems.compactMap { $0 as? NSExtensionItem } ?? []
        let host = UIHostingController(rootView: SharePage(book: book ?? ShareBook(), items: items) { [weak self] sent in
            guard let c = self?.extensionContext else { return }
            if sent { c.completeRequest(returningItems: nil) } else { c.cancelRequest(withError: CocoaError(.userCancelled)) }
        } typed: { [weak self] in self?.isModalInPresentation = $0 })
        addChild(host)
        host.view.frame = view.bounds
        host.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        host.view.backgroundColor = .clear
        view.addSubview(host.view)
        host.didMove(toParent: self)
    }
}

/// The way from here to the computer: kept first, then sent. What doesn't go now the app sends (ShareInbox).
@MainActor enum Sending {
    enum End: Equatable { case sent, later(String), refused(String) }

    /// More than this isn't encrypted here, where memory is short: the app does it.
    private static let most = 20 << 20

    static func go(_ m: SharedMessage, _ mac: PairedMac, _ given: Given) async -> End {
        guard let queue = ShareQueue() else { return .refused(tr("Lunokod has no folder to keep this in.", "Lunokod негде это сохранить.")) }
        do { try queue.add(m, pictures: given.pictures, files: given.files.map(\.url)) } catch { return .refused(error.localizedDescription) }
        if m.size > most {
            wake(mac)
            return .later(tr("A large file: it will go from Lunokod itself, at the latest when you open it.", "Файл большой: его отправит само приложение, самое позднее когда вы его откроете."))
        }
        let ended = DispatchSemaphore(value: 0)
        // Closed meanwhile, iOS gives it a little time to finish.
        ProcessInfo.processInfo.performExpiringActivity(withReason: "share") { expired in
            if expired { ended.signal() } else { ended.wait() }
        }
        defer { ended.signal() }
        let conn = RelayConnection.shared(for: mac)
        defer { RelayConnection.drop(mac.id) }
        do {
            try await queue.send(m.id, over: conn)
            return .sent
        } catch {
            if ShareQueue.final(error) {
                queue.remove(m.id) // it's still on the screen here
                return .refused(error.localizedDescription)
            }
            wake(mac)
            return .later((error as? RelayConnection.RelayError) == .noInternet
                ? tr("No internet now. It will go by itself once there is.", "Сейчас нет интернета. Уйдёт само, когда он появится.")
                : tr("The computer doesn't answer now. It will go by itself later.", "Компьютер сейчас не отвечает. Уйдёт само, позже."))
        }
    }

    private static func wake(_ mac: PairedMac) {
        ShareWake.onNetwork(relay: mac.relay)
        ShareWake.ask()
    }
}
