import SwiftUI

@main
struct HegemonApp: App {
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    /// The computer on the screen.
    private var store: AppStore { Computers.shared.current }

    init() {
        PasteImages.install() // pictures pasted into the composer
        // Fonts only: the bar's background stays the system's.
        let bar = UINavigationBar.appearance()
        bar.largeTitleTextAttributes = [.font: Fonts.ui(34, .bold), .foregroundColor: UIColor(Theme.text)]
        bar.titleTextAttributes = [.font: Fonts.ui(17, .semibold), .foregroundColor: UIColor(Theme.text)]
        #if DEBUG
        #if targetEnvironment(macCatalyst)
        InstallHere.trial()
        #endif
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
            }
        }
        #endif
    }

    var body: some Scene {
        WindowGroup {
            Group {
                #if DEBUG
                if UserDefaults.standard.bool(forKey: "demoTables") { TableGallery() }
                else if UserDefaults.standard.bool(forKey: "demoQuestion") { QuestionGallery() } // -demoQuestion YES
                else if let p = UserDefaults.standard.string(forKey: "demoScreen") { // -demoScreen devices|add|account: in place of the list (a sheet isn't in -shot's picture)
                    Group { if p == "devices" { DevicesSheet() } else if p == "add" { AddDeviceSheet(known: []) } else { AccountSheet() } }
                        .background(Theme.surface).preferredColorScheme(.dark).onAppear { store.start() }
                }
                else { RootView() }
                #else
                RootView()
                #endif
            }
                .environment(store)
                .environment(\.locale, Language.shared.locale)
                #if targetEnvironment(macCatalyst)
                .buttonStyle(.borderless) // the Mac's default draws a bezel behind every button
                .onAppear(perform: MacWindow.setUp)
                #endif
        }
    }
}

#if targetEnvironment(macCatalyst)
/// The Mac app is the phone app in a window, the chat list as a sidebar (WideSplit, the iPad's too).
enum MacWindow {
    static func setUp() {
        for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
            scene.sizeRestrictions?.minimumSize = CGSize(width: 760, height: 560)
            // Room for the list beside the chat (the window used to be a single column). Its
            // frame is known only once it's on screen.
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
                let f = scene.effectiveGeometry.systemFrame
                if f.width > 0, f.width < 1100 {
                    scene.requestGeometryUpdate(.Mac(systemFrame: CGRect(x: f.minX, y: f.minY, width: 1100, height: max(f.height, 760))))
                }
            }
            // No Mac title bar: the navigation bar (back, the chat's name, the session pill)
            // stays in the window as on the phone instead of moving into a Mac toolbar.
            scene.titlebar?.titleVisibility = .hidden
            scene.titlebar?.toolbar = nil
        }
        #if DEBUG
        // -demoScroll YES: after 6 s scrolls the biggest scroll view up and down for 8 s and logs
        // frame times (the trackpad can't be driven from here).
        if UserDefaults.standard.bool(forKey: "demoScroll") {
            DispatchQueue.main.asyncAfter(deadline: .now() + 6) { ScrollProbe.run() }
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
#if DEBUG
final class ScrollProbe: NSObject {
    static var current: ScrollProbe?
    var link: CADisplayLink?
    weak var view: UIScrollView?
    var start: CFTimeInterval = 0, last: CFTimeInterval = 0, base: CGFloat = 0
    var gaps: [Double] = []

    static func run() {
        guard let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.keyWindow }).first else { return }
        var best: UIScrollView?
        func walk(_ v: UIView) {
            if let s = v as? UIScrollView, s.contentSize.height > (best?.contentSize.height ?? 0) { best = s }
            v.subviews.forEach(walk)
        }
        walk(w)
        guard let s = best else { return }
        let p = ScrollProbe()
        p.view = s
        p.base = s.contentOffset.y
        current = p
        p.link = CADisplayLink(target: p, selector: #selector(tick))
        p.link?.preferredFrameRateRange = CAFrameRateRange(minimum: 60, maximum: 120, preferred: 120)
        p.link?.add(to: .main, forMode: .common)
        Log.add("probe: content \(Int(s.contentSize.height)) pt")
    }

    @objc func tick(_ l: CADisplayLink) {
        if start == 0 { start = l.timestamp; last = l.timestamp; return }
        gaps.append((l.timestamp - last) * 1000)
        last = l.timestamp
        let t = l.timestamp - start
        view?.contentOffset.y = max(0, base - 1500 * (1 - cos(t * 1.2)))
        if t > 8 {
            l.invalidate()
            let sorted = gaps.sorted()
            let p50 = sorted[sorted.count / 2], p95 = sorted[sorted.count * 95 / 100], mx = sorted.last ?? 0
            Log.add(String(format: "probe: %d frames, median %.1f ms, p95 %.1f ms, max %.1f ms, >25ms: %d",
                           gaps.count, p50, p95, mx, gaps.filter { $0 > 25 }.count))
            ScrollProbe.current = nil
        }
    }
}
#endif
#endif
