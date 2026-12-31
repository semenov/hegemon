// The game as an app for the iPhone: the page, whole screen (tools/film/city/build.sh).
import SwiftUI
import WebKit

@main struct CityApp: App {
    var body: some Scene { WindowGroup { Page().ignoresSafeArea().background(.black).preferredColorScheme(.dark).persistentSystemOverlays(.hidden) } }
}

struct Page: UIViewRepresentable {
    func makeUIView(context: Context) -> WKWebView {
        let w = WKWebView(frame: .zero), home = Bundle.main.bundleURL.appending(path: "page")
        w.scrollView.contentInsetAdjustmentBehavior = .never; w.scrollView.isScrollEnabled = false; w.isOpaque = false; w.backgroundColor = .black
        w.loadFileURL(home.appending(path: "index.html"), allowingReadAccessTo: home)
        return w
    }
    func updateUIView(_ w: WKWebView, context: Context) {}
}
