import QuickLook
import SwiftUI
import UIKit

/// Opens a file on the Mac that an answer links: a small "Getting <name>" card while it comes,
/// then Quick Look (share, save to Files, markup), or an alert saying why it couldn't.
@MainActor
enum MacFiles {
    private static var busy = false

    static func open(chat: ChatModel, item: String, src: String) {
        guard !busy, let top = topController() else { return }
        busy = true
        Haptics.tap()
        let name = (src.components(separatedBy: "#").first.map { ($0 as NSString).lastPathComponent } ?? src)
            .removingPercentEncoding ?? src
        let hud = Hud(text: "Getting \(name)")
        hud.show(in: top.view.window ?? top.view)
        Task {
            defer { busy = false }
            do {
                let url = try await chat.macFile(item: item, src: src)
                hud.dismiss()
                guard let top = topController() else { return }
                let ql = QLPreviewController()
                let source = Source(url: url)
                ql.dataSource = source
                objc_setAssociatedObject(ql, &sourceKey, source, .OBJC_ASSOCIATION_RETAIN)
                top.present(ql, animated: true)
            } catch {
                hud.dismiss()
                let alert = UIAlertController(title: "Couldn't open \(name)", message: error.localizedDescription, preferredStyle: .alert)
                alert.addAction(UIAlertAction(title: "OK", style: .cancel))
                topController()?.present(alert, animated: true)
            }
        }
    }

    nonisolated(unsafe) private static var sourceKey: UInt8 = 0

    private static func topController() -> UIViewController? {
        let scene = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            .first { $0.activationState == .foregroundActive } ?? UIApplication.shared.connectedScenes.first as? UIWindowScene
        var vc = scene?.windows.first { $0.isKeyWindow }?.rootViewController
        while let p = vc?.presentedViewController { vc = p }
        return vc
    }

    private final class Source: NSObject, QLPreviewControllerDataSource {
        let url: URL
        init(url: URL) { self.url = url }
        func numberOfPreviewItems(in controller: QLPreviewController) -> Int { 1 }
        func previewController(_ controller: QLPreviewController, previewItemAt index: Int) -> QLPreviewItem { url as NSURL }
    }

    /// A dark pill with a spinner at the bottom of the window.
    private final class Hud {
        let view: UIView

        init(text: String) {
            let label = UILabel()
            label.text = text
            label.font = Fonts.ui(15, .medium)
            label.textColor = UIColor(Theme.text)
            label.lineBreakMode = .byTruncatingMiddle
            let spin = UIActivityIndicatorView(style: .medium)
            spin.color = UIColor(Theme.accent)
            spin.startAnimating()
            let stack = UIStackView(arrangedSubviews: [spin, label])
            stack.spacing = 10
            stack.alignment = .center
            stack.translatesAutoresizingMaskIntoConstraints = false
            view = UIView()
            view.backgroundColor = UIColor(Theme.raised)
            view.layer.cornerRadius = 22
            view.layer.cornerCurve = .continuous
            view.layer.borderWidth = 1
            view.layer.borderColor = UIColor.white.withAlphaComponent(0.08).cgColor
            view.translatesAutoresizingMaskIntoConstraints = false
            view.addSubview(stack)
            view.accessibilityIdentifier = "file.getting"
            NSLayoutConstraint.activate([
                stack.leadingAnchor.constraint(equalTo: view.leadingAnchor, constant: 18),
                stack.trailingAnchor.constraint(equalTo: view.trailingAnchor, constant: -18),
                stack.centerYAnchor.constraint(equalTo: view.centerYAnchor),
                view.heightAnchor.constraint(equalToConstant: 44),
            ])
        }

        func show(in host: UIView) {
            host.addSubview(view)
            NSLayoutConstraint.activate([
                view.centerXAnchor.constraint(equalTo: host.centerXAnchor),
                view.widthAnchor.constraint(lessThanOrEqualTo: host.widthAnchor, constant: -48),
                view.bottomAnchor.constraint(equalTo: host.safeAreaLayoutGuide.bottomAnchor, constant: -90),
            ])
            view.alpha = 0
            UIView.animate(withDuration: 0.2) { self.view.alpha = 1 }
        }

        func dismiss() {
            UIView.animate(withDuration: 0.2, animations: { self.view.alpha = 0 }) { _ in self.view.removeFromSuperview() }
        }
    }
}
