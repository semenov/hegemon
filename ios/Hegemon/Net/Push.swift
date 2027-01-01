import CryptoKit
import UIKit
import UserNotifications
import Observation

/// Push notifications: when an answer is done, when Claude waits for you, when it stopped unexpectedly.
/// The Mac encrypts them (backend/push.go) and the relay passes them on to Apple with the device token this
/// registers (POST /api/push on each connect); HegemonNotify decrypts them. Not on the Mac app.
@MainActor @Observable
final class Push: NSObject {
    static let shared = Push()

    /// A chat whose notification was tapped; RootView opens it.
    var opened: String?
    /// The computer a tapped notification came from: the app goes over to it first. nil: the one on the screen.
    @ObservationIgnored var from: String?
    /// A task whose notification was tapped: RootView opens its page over what's on the screen.
    var openedTask: (chat: String, task: String)?
    /// A question, a request or a notice whose notification was tapped: its page, the same way.
    var openedEntry: (chat: String, entry: String)?
    /// A message to be shown in that chat, once it's on the screen (ChatView).
    var goTo: (chat: String, item: String)?
    /// A task to change: its number goes into that chat's box as it opens (`Composer.mention`).
    var mention: (chat: String, key: String)?
    /// A message to talk over in a topic: RootView opens the topic's draft over the chat (Topics.swift).
    var aside: Aside?
    /// A project link tapped in a message: RootView opens its chat or draft (ProjectLinks.swift).
    var openedProject: String?
    /// Grows as a chat is opened from outside the list: the pages over the list go (`taskOver`).
    private(set) var chatsOpened = 0
    /// The task pages on screen, the top one last: their notifications don't show either.
    @ObservationIgnored var visibleTasks: [String] = []
    /// What the last of them was in as it opened: something over it since hides it.
    @ObservationIgnored weak var pageTop: UIViewController?

    /// A chat is about to open: what's over the list goes, whoever opened it. Pages, panels, a picture, a file, a menu: any of them stayed over the
    /// chat a notification led to, and the tap seemed to do nothing (hgm-zhsffg). Waits until they're gone and no screen is on its way: UIKit
    /// drops a dismissal in the middle of another change without a word, and a path set 30 ms after a chat began to close was lost. Two seconds at most.
    func clearPages() async {
        SidePages.shared.closeAll()
        chatsOpened += 1
        guard let root = MacFiles.root else { return }
        if root.presentedViewController != nil { hideKeyboard() }
        for _ in 0..<40 {
            if let over = root.presentedViewController {
                if !over.isBeingPresented, !over.isBeingDismissed { root.dismiss(animated: false) }
            } else if !moves(root) { return }
            try? await Task.sleep(for: .milliseconds(50))
        }
        Log.add("push: something stays over the chat")
    }

    /// A screen is being opened or left in a stack of the window's.
    private func moves(_ c: UIViewController) -> Bool {
        (c as? UINavigationController)?.transitionCoordinator != nil || c.children.contains(where: moves)
    }

    /// The chat on screen: its notifications don't show while the app is in front.
    @ObservationIgnored var visibleChat: String? {
        didSet {
            guard let visibleChat else { return }
            clearDelivered(visibleChat)
            #if !targetEnvironment(macCatalyst)
            LastPlace.keep(visibleChat, on: Computers.shared.current.mac?.id)
            #endif
        }
    }
    @ObservationIgnored private(set) var token: String?
    /// Called with a new token (the store sends it to the Mac).
    @ObservationIgnored var onToken: ((String) -> Void)?
    @ObservationIgnored private var asked = false
    @ObservationIgnored private var mayAsk = false

    static var env: String {
        #if DEBUG
        "sandbox"   // development builds get tokens for APNs' sandbox
        #else
        "production"
        #endif
    }

    /// Asks once per launch for permission, then for a token (it can change between launches). `may` is false while nothing has been said to an
    /// agent: at the first launch the question stood over the pages, before anybody could know what there'd be to hear of.
    func enable(may: Bool) {
        #if !targetEnvironment(macCatalyst)
        if may { mayAsk = true }
        guard !asked else { return }
        #if DEBUG
        if UserDefaults.standard.bool(forKey: "quietPush") { return } // -quietPush YES: a simulator's question about them stands over everything
        #endif
        asked = true
        Task {
            let new = await UNUserNotificationCenter.current().notificationSettings().authorizationStatus == .notDetermined
            if new, !mayAsk { asked = false; return } // the list may have come meanwhile
            _ = try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound])
            UIApplication.shared.registerForRemoteNotifications()
        }
        #endif
    }

    /// What a notification from each paired Mac is opened with, left for the extension.
    static func keepKeys() {
        #if !targetEnvironment(macCatalyst)
        for mac in Macs.all {
            guard let macKey = mac.macKey, let raw = Keychain.get(mac.keyAccount),
                  let phone = try? Curve25519.KeyAgreement.PrivateKey(rawRepresentation: raw),
                  let key = PushBox.key(phone: phone, macKey: macKey) else { continue }
            let status = PushKeys.set(key, for: mac.id)
            if status != errSecSuccess { Log.add("push: couldn't keep the key (\(status))") }
        }
        #endif
    }

    func didRegister(_ deviceToken: Data) {
        let t = deviceToken.map { String(format: "%02x", $0) }.joined()
        Log.add("push: token \(t.prefix(8))…")
        token = t
        onToken?(t)
    }

    /// What was answered or gone doesn't stand among the phone's notifications either. Those of this computer that lead to a line of the inbox.
    func clear(but open: Set<String>) {
        guard Bundle.main.bundleIdentifier?.hasPrefix("ai.semenov.") == true else { return } // the tests' process has no such centre, and crashes
        let mac = Computers.shared.current.mac?.id
        let c = UNUserNotificationCenter.current()
        c.getDeliveredNotifications { notes in
            let ids = notes.filter { n in
                let i = n.request.content.userInfo
                guard let e = i["entry"] as? String, i["mac"] as? String == mac, i["reply"] == nil else { return false }
                return !open.contains(e) && Date.now.timeIntervalSince(n.date) > 20 // the list may be a moment behind it
            }.map(\.request.identifier)
            if !ids.isEmpty { c.removeDeliveredNotifications(withIdentifiers: ids) }
        }
    }

    /// Leads to what was tapped, on a notification, the widget or the lock screen.
    func open(_ l: OpenLink) {
        guard let chat = l.chat, !chat.isEmpty else { return }
        from = l.mac
        Log.add("push: tapped, about \(l.task?.isEmpty == false ? "a task" : l.entry?.isEmpty == false ? "an entry" : "a chat")")
        if let task = l.task, !task.isEmpty { openedTask = (chat, task) }
        else if let entry = l.entry, !entry.isEmpty { openedEntry = (chat, entry) } else { opened = chat }
    }

    fileprivate func answered(_ action: String, _ text: String?, _ info: [AnyHashable: Any], _ title: String, _ done: @escaping () -> Void) {
        guard let a = NoteAnswers.Answer(action: action, text: text, info: info, title: title) else { return done() }
        Log.add("answers: \(a.to.prefix(1)) given, protected data \(UIApplication.shared.isProtectedDataAvailable ? "open" : "locked")")
        let store = Computers.shared.current
        if let e = a.entry, store.mac?.id == a.computer { store.closedHere.insert(e) }
        var left: (() -> Void)? = done
        func end() { left?(); left = nil }
        Task {
            await NoteAnswers.shared.take(a)
            if let e = a.entry, !NoteAnswers.shared.waiting.contains(where: { $0.entry == e }), store.connection != .online { store.closedHere.remove(e) } // its own list will say
            end()
        }
        Task { try? await Task.sleep(for: .seconds(25)); end() }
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
        let info = notification.request.content.userInfo
        let chat = info["chat"] as? String, task = info["task"] as? String, entry = info["entry"] as? String, mac = info["mac"] as? String
        DispatchQueue.main.async {
            let visible = MainActor.assumeIsolated {
                if let mac, mac != Computers.shared.current.mac?.id { return false }
                if let top = Push.shared.visibleTasks.last, top == entry { return true }
                return chat != nil && chat == Push.shared.visibleChat && Push.shared.visibleTasks.isEmpty || task != nil && task == Push.shared.visibleTasks.last
            }
            done(visible ? [] : [.banner, .list, .sound])
        }
    }

    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                            withCompletionHandler done: @escaping () -> Void) {
        let content = response.notification.request.content, info = content.userInfo
        let action = response.actionIdentifier, text = (response as? UNTextInputNotificationResponse)?.userText
        if action != UNNotificationDefaultActionIdentifier {
            // A button, the app being closed perhaps: iOS lets it go to sleep again once `done` is called, and wants that within some 30 s.
            DispatchQueue.main.async { MainActor.assumeIsolated { Push.shared.answered(action, text, info, content.title, done) } }
            return
        }
        let chat = info["chat"] as? String, task = info["task"] as? String, entry = info["entry"] as? String, mac = info["mac"] as? String
        DispatchQueue.main.async {
            MainActor.assumeIsolated { Push.shared.open(OpenLink(mac: mac, chat: chat, task: task, entry: entry)) }
            done()
        }
    }
}

final class AppDelegate: UIResponder, UIApplicationDelegate {
    #if targetEnvironment(macCatalyst)
    /// The system's Duplicate, Move, Rename and Export are for documents: in "File" they stood gray for good. SwiftUI's commands don't reach them.
    override func buildMenu(with builder: UIMenuBuilder) {
        super.buildMenu(with: builder)
        if builder.system == .main { builder.remove(menu: .document) }
    }
    #endif

    func application(_ application: UIApplication, didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        TypeSize.follow()
        GivenFile.clear()
        UNUserNotificationCenter.current().delegate = Push.shared
        #if DEBUG
        if let picks = UserDefaults.standard.string(forKey: "demoButtons") { // simctl's notifications don't pass our extension (docs/testing.md)
            let all = [("allow", []), ("go", []), ("pick", picks.components(separatedBy: "|"))].compactMap { NoteButtons.category($0.0, $0.1, in: .english) }
            UNUserNotificationCenter.current().setNotificationCategories(Set(all))
        }
        #endif
        #if !targetEnvironment(macCatalyst)
        ShareWake.register()
        LiveWork.shared.watch()
        #endif
        return true
    }

    /// Pieces of the speech model came while the app was away.
    func application(_ application: UIApplication, handleEventsForBackgroundURLSession identifier: String, completionHandler: @escaping () -> Void) {
        #if !targetEnvironment(macCatalyst)
        if identifier == ShareWake.session { ShareWake.woken(completionHandler); return } // something shared waits, and there's a network
        #endif
        if identifier == AnswerWake.session { AnswerWake.woken(completionHandler); return } // an answer waits, and there's a network
        VoiceModel.shared.wokenDone = completionHandler
        VoiceModel.shared.connect()
    }

    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
        Push.shared.didRegister(deviceToken)
    }

    #if !targetEnvironment(macCatalyst)
    /// How the work goes, for the widget; and a moment to send what waits.
    func application(_ application: UIApplication, didReceiveRemoteNotification userInfo: [AnyHashable: Any],
                     fetchCompletionHandler done: @escaping (UIBackgroundFetchResult) -> Void) {
        let new = LiveWork.shared.woken(userInfo)
        Task { await NoteAnswers.shared.drain(); done(new ? .newData : .noData) }
    }
    #endif

    func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: Error) {
        Log.add("push: no token: \(error)")
    }
}
