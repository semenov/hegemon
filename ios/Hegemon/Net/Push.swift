import UIKit
import UserNotifications
import Observation

/// Push notifications. The Mac sends them to Apple itself (backend/push.go) with the device
/// token this registers (POST /api/push on each connect): when an answer is done, when Claude
/// waits for you, when it stopped unexpectedly. Not on the Mac app.
@MainActor @Observable
final class Push: NSObject {
    static let shared = Push()

    /// A chat whose notification was tapped; RootView opens it.
    var opened: String?
    /// The task it was about: the chat opens it (ChatView) and clears this.
    var openedTask: String?
    /// In `openedTask`: the chat's tasks, none of them in particular.
    static let taskList = "*"
    /// The chat on screen: its notifications don't show while the app is in front.
    @ObservationIgnored var visibleChat: String? {
        didSet { if let visibleChat { clearDelivered(visibleChat) } }
    }
    @ObservationIgnored private(set) var token: String?
    /// Called with a new token (the store sends it to the Mac).
    @ObservationIgnored var onToken: ((String) -> Void)?
    @ObservationIgnored private var asked = false

    static var env: String {
        #if DEBUG
        "sandbox"   // development builds get tokens for APNs' sandbox
        #else
        "production"
        #endif
    }

    /// Asks once per launch for permission, then for a token (it can change between launches).
    func enable() {
        #if !targetEnvironment(macCatalyst)
        guard !asked else { return }
        asked = true
        Task {
            _ = try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound])
            UIApplication.shared.registerForRemoteNotifications()
        }
        #endif
    }

    func didRegister(_ deviceToken: Data) {
        let t = deviceToken.map { String(format: "%02x", $0) }.joined()
        Log.add("push: token \(t.prefix(8))…")
        token = t
        onToken?(t)
    }

    private func clearDelivered(_ chat: String) {
        let c = UNUserNotificationCenter.current()
        c.getDeliveredNotifications { notes in
            let ids = notes.filter { $0.request.content.userInfo["chat"] as? String == chat }.map(\.request.identifier)
            if !ids.isEmpty { c.removeDeliveredNotifications(withIdentifiers: ids) }
        }
    }
}

// The completion-handler forms: the async ones finish off the main thread, and UIKit asserts
// on that when a tap brings the app back (a crash in _updateStateRestorationArchive...).
extension Push: UNUserNotificationCenterDelegate {
    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification,
                                            withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void) {
        let chat = notification.request.content.userInfo["chat"] as? String
        DispatchQueue.main.async {
            let visible = MainActor.assumeIsolated { Push.shared.visibleChat }
            done(chat != nil && chat == visible ? [] : [.banner, .list, .sound])
        }
    }

    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                            withCompletionHandler done: @escaping () -> Void) {
        let info = response.notification.request.content.userInfo
        let chat = info["chat"] as? String, task = info["task"] as? String
        DispatchQueue.main.async {
            if let chat, !chat.isEmpty {
                MainActor.assumeIsolated {
                    Push.shared.openedTask = task
                    Push.shared.opened = chat
                }
            }
            done()
        }
    }
}

final class AppDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication, didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        UNUserNotificationCenter.current().delegate = Push.shared
        return true
    }

    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
        Push.shared.didRegister(deviceToken)
    }

    func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: Error) {
        Log.add("push: no token: \(error.localizedDescription)")
    }
}
