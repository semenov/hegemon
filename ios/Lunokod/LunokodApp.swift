import SwiftUI

@main
struct LunokodApp: App {
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    /// The computer on the screen.
    private var store: AppStore { Computers.shared.current }

    init() {
        #if targetEnvironment(macCatalyst)
        OldName.takeOver()
        #endif
        #if DEBUG
        Microphone.trial()
        Recognizer.trial()
        #endif
        Away.watch()
        Task { await SiteData.clean() }
        PasteImages.install() // pictures pasted into the composer
        PlainTyping.install() // "--" and quotes stay as typed
        // Fonts only: the bar's background stays the system's.
        let bar = UINavigationBar.appearance()
        bar.largeTitleTextAttributes = [.font: Fonts.ui(34, .bold), .foregroundColor: UIColor(Theme.text)]
        bar.titleTextAttributes = [.font: Fonts.ui(17, .semibold), .foregroundColor: UIColor(Theme.text)]
        #if DEBUG
        #if targetEnvironment(macCatalyst)
        InstallHere.trial()
        #endif
        ScrollProbe.ifAsked()
        HangWatch.start()
        StackWatch.start()
        // What the system does to the app (a screenshot hid the keyboard and moved the chat).
        for (name, label) in [(UIApplication.willResignActiveNotification, "app: resign active"),
                              (UIApplication.didBecomeActiveNotification, "app: active"),
                              (UIApplication.didEnterBackgroundNotification, "app: background"),
                              (UIApplication.willEnterForegroundNotification, "app: foreground"),
                              (UIApplication.userDidTakeScreenshotNotification, "app: screenshot"),
                              (UIResponder.keyboardWillShowNotification, "keyboard: will show"),
                              (UIResponder.keyboardWillHideNotification, "keyboard: will hide"),
                              (UIWindow.didBecomeKeyNotification, "window: key"),
                              (UIWindow.didResignKeyNotification, "window: resign key")] {
            NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { n in
                Log.probe(label + (n.object.map { " " + String(describing: type(of: $0)) } ?? ""))
                if name == UIApplication.didEnterBackgroundNotification { HangWatch.sleeps(true) }
                if name == UIApplication.willEnterForegroundNotification { HangWatch.sleeps(false) }
            }
        }
        #endif
    }

    var body: some Scene {
        WindowGroup {
            Group {
                #if DEBUG
                if UserDefaults.standard.bool(forKey: "demoTables") { TableGallery() }
                else if UnknownDemo.on { UnknownDemo() } // -demoUnknown YES
                else if UsageCardDemo.page > 0 { UsageCardDemo() } // -demoUsageCard 1...4
                else if AnswerDemo.kind != nil { AnswerDemo() } // -demoAnswer mixed
                else if UserDefaults.standard.bool(forKey: "demoQuestion") { QuestionGallery() } // -demoQuestion YES
                else if let p = UserDefaults.standard.string(forKey: "demoScreen") { // -demoScreen devices|deleted|add|account|stats: in place of the list (a sheet isn't in -shot's picture)
                    Group { if p == "devices" { DevicesSheet() } else if p == "deleted" { DeletedChatsSheet() } else if p == "usage" { NavigationStack { UsageScreen() } } else if p == "stats" { NavigationStack { DoneHistory(tab: .stats) } } else if p == "add" { AddDeviceSheet(known: []) } else { AccountSheet() } }
                        .background(Theme.surface).preferredColorScheme(.dark).onAppear { store.start() }
                }
                else { RootView() }
                #else
                RootView()
                #endif
            }
                .dynamicTypeSize(...Fonts.largest)
                .background { WindowWatch() }
                .environment(store)
                .onChange(of: store.connection, initial: true) {
                    guard store.connection == .online else { return }
                    Task { await NoteAnswers.shared.drain() }
                    #if !targetEnvironment(macCatalyst)
                    LiveWork.shared.connected(store)
                    #endif
                }
                #if !targetEnvironment(macCatalyst)
                .onChange(of: store.workMark) { LiveWork.shared.look(store) }
                #endif
                .environment(\.locale, Language.shared.locale)
                .onChange(of: store.connection, initial: true) { if store.connection == .online { VoiceModel.shared.goOn(store) } } // a download that was cut off
                #if targetEnvironment(macCatalyst)
                .buttonStyle(.borderless) // the Mac's default draws a bezel behind every button
                .onAppear(perform: MacWindow.setUp)
                #endif
        }
        #if targetEnvironment(macCatalyst)
        .commands { MacCommands() }
        #endif
    }
}

extension TypeSize {
    /// Takes the size from the phone's settings, now and whenever it's changed there.
    @MainActor static func follow() {
        shared.set(UIApplication.shared.preferredContentSizeCategory)
        NotificationCenter.default.addObserver(forName: UIContentSizeCategory.didChangeNotification, object: nil, queue: .main) { _ in
            MainActor.assumeIsolated { shared.set(UIApplication.shared.preferredContentSizeCategory) }
        }
    }
}

#if targetEnvironment(macCatalyst)
/// The Mac app is the phone app in a window, the chat list as a sidebar (WideSplit, the iPad's too).
enum MacWindow {
    /// AppKit refuses to quit while a sheet is open (Cmd-Q does nothing, a restart of the Mac is called off) unless the
    /// sheet's window says otherwise. Ours lose at most a choice not yet confirmed (the model's), so all of them do. AppKit isn't there
    /// for Catalyst, hence by name.
    private static let sheetsLetQuit: Void = {
        func allow(_ window: NSObject?) {
            let key = "preventsApplicationTerminationWhenModal"
            guard let window, window.responds(to: Selector((key))), window.value(forKey: key) as? Bool == true else { return }
            window.setValue(false, forKey: key)
        }
        // The window a sheet opens over is told before the sheet is there. With the app behind others it doesn't become key.
        NotificationCenter.default.addObserver(forName: Notification.Name("NSWindowWillBeginSheetNotification"), object: nil, queue: nil) { n in
            guard let over = n.object as? NSObject else { return }
            DispatchQueue.main.async {
                guard over.responds(to: Selector(("sheets"))) else { return }
                (over.value(forKey: "sheets") as? [NSObject])?.forEach(allow)
            }
        }
        // Questions that are windows of their own.
        NotificationCenter.default.addObserver(forName: Notification.Name("NSWindowDidBecomeKeyNotification"), object: nil, queue: nil) { n in
            allow(n.object as? NSObject)
        }
    }()

    static func setUp() {
        // The blue frame macOS draws around the words in every field: ours have a look of their own (SwiftUI's focusEffectDisabled doesn't reach it).
        NotificationCenter.default.addObserver(forName: UITextField.textDidBeginEditingNotification, object: nil, queue: .main) { n in
            let field = n.object as? UITextField
            MainActor.assumeIsolated { field?.focusEffect = nil }
        }
        _ = sheetsLetQuit
        for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
            scene.sizeRestrictions?.minimumSize = CGSize(width: 760, height: 560)
            // Room for the list beside the chat (the window used to be a single column). Its
            // frame is known only once it's on screen.
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
                let f = scene.effectiveGeometry.systemFrame
                // Once: whoever made it narrow, to have it beside another window, gets it so at the next launch.
                let wide = "windowMadeWide"
                guard f.width > 0, !UserDefaults.standard.bool(forKey: wide) else { return }
                UserDefaults.standard.set(true, forKey: wide)
                if f.width < 1100 {
                    scene.requestGeometryUpdate(.Mac(systemFrame: CGRect(x: f.minX, y: f.minY, width: 1100, height: max(f.height, 760))))
                }
            }
            // No Mac title bar: the navigation bar (back, the chat's name, the session pill)
            // stays in the window as on the phone instead of moving into a Mac toolbar.
            scene.titlebar?.titleVisibility = .hidden
            scene.titlebar?.toolbar = nil
        }
        #if DEBUG
        // -demoGeometry YES: logs where the window's scroll views are and how far they're scrolled, when that changes.
        if UserDefaults.standard.bool(forKey: "demoGeometry") {
            var last = ""
            Timer.scheduledTimer(withTimeInterval: 0.25, repeats: true) { _ in
                guard let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.windows.first }).first else { return }
                var text = "geometry: window \(w.bounds.size) safe \(w.safeAreaInsets)"
                func look(_ v: UIView) {
                    if let s = v as? UIScrollView, s.bounds.width > 300, s.bounds.height > 300 {
                        text += "\n  \(type(of: s)) frame \(s.convert(s.bounds, to: w)) offset \(s.contentOffset) content \(s.contentSize) inset \(s.contentInset) adjusted \(s.adjustedContentInset) safe \(s.safeAreaInsets)"
                    }
                    v.subviews.forEach(look)
                }
                look(w)
                if text != last { last = text; Log.probe(text) }
            }
        }
        // -shot <path>: writes the window to a PNG every 2 s (screencapture needs a permission).
        if let path = UserDefaults.standard.string(forKey: "shot") {
            Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { _ in
                // All of them, the app behind others too (no key window then). Sheets on the Mac aren't among them.
                let all = UIApplication.shared.connectedScenes.flatMap { ($0 as? UIWindowScene)?.windows ?? [] }
                for (i, w) in all.enumerated() {
                    let img = UIGraphicsImageRenderer(bounds: w.bounds).image { ctx in w.layer.render(in: ctx.cgContext) }
                    try? img.pngData()?.write(to: URL(fileURLWithPath: i == 0 ? path : path.replacingOccurrences(of: ".png", with: "-\(i).png")))
                }
            }
        }
        #endif
    }
}
#endif
