import SwiftUI

/// The privacy policy, a page of the relay's (relay/privacy.go), in the app's language. It opens with no computer connected.
enum Privacy {
    static var title: String { tr("Privacy", "Конфиденциальность") }
    static var url: URL { URL(string: "https://hegemon.semenov.ai/privacy?lang=" + Language.shared.code)! }
}

/// Paying the agents' makers. Apple lets an app of its store name no price and lead to no shop but its own (rules 3.1.1, 3.1.3), so on an iPhone
/// and an iPad it's only said what's missing, that nothing is lost, and what can be done here. The Mac's app isn't from the store.
enum Paying {
    #if targetEnvironment(macCatalyst)
    static let shown = true
    #else
    static let shown = false
    #endif
}

/// Where to pay, under an answer or a task that broke off for want of money (`pay`, backend/pay.go): on the Mac only.
struct PayLink: View {
    let at: String?
    var body: some View {
        if Paying.shown, let at, let url = URL(string: at), let host = url.host() {
            Link(destination: url) { Label(tr("Open \(host)", "Открыть \(host)"), systemImage: "arrow.up.right").font(.ui(14, .medium)).foregroundStyle(Theme.link) }
                .accessibilityIdentifier("pay.at")
        }
    }
}
