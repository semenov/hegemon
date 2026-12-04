import SwiftUI

@main
struct TowerApp: App {
    @State private var store = AppStore()

    init() {
        // Fonts only: the bar's background stays the system's.
        let bar = UINavigationBar.appearance()
        bar.largeTitleTextAttributes = [.font: Fonts.ui(34, .bold), .foregroundColor: UIColor(Theme.text)]
        bar.titleTextAttributes = [.font: Fonts.ui(17, .semibold), .foregroundColor: UIColor(Theme.text)]
    }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(store)
                #if targetEnvironment(macCatalyst)
                .buttonStyle(.borderless) // the Mac's default draws a bezel behind every button
                .onAppear(perform: MacWindow.setUp)
                #endif
        }
    }
}

#if targetEnvironment(macCatalyst)
/// The Mac app is the phone app in a window: a column about as wide as a phone held sideways at
/// most, so the chat reads as on the phone.
enum MacWindow {
    static func setUp() {
        for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
            scene.sizeRestrictions?.minimumSize = CGSize(width: 380, height: 560)
            scene.sizeRestrictions?.maximumSize = CGSize(width: 900, height: 4000)
            // No Mac title bar: the navigation bar (back, the chat's name, the session pill)
            // stays in the window as on the phone instead of moving into a Mac toolbar.
            scene.titlebar?.titleVisibility = .hidden
            scene.titlebar?.toolbar = nil
        }
        #if DEBUG
        // -shot <path>: writes the window to a PNG every 2 s (screencapture needs a permission).
        if let path = UserDefaults.standard.string(forKey: "shot") {
            Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { _ in
                guard let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.keyWindow }).first else { return }
                let img = UIGraphicsImageRenderer(bounds: w.bounds).image { ctx in w.layer.render(in: ctx.cgContext) }
                try? img.pngData()?.write(to: URL(fileURLWithPath: path))
            }
        }
        #endif
    }
}
#endif
