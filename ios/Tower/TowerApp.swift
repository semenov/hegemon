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
        }
    }
}
