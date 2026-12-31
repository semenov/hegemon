import QuickLook
import SwiftUI
import UIKit

/// Opens a file on the Mac that an answer links: a small "Getting <name>" card while it comes,
/// then Quick Look (share, save to Files, markup), or an alert saying why it couldn't.
@MainActor
enum MacFiles {
    private static var busy = false

    static func open(chat: ChatModel, item: String, src: String, of task: SiteTask? = nil) {
        if site(chat, src, of: task, else: { try await chat.macFile(item: item, src: src) }) { return }
        open(chat: chat, src: src) { try await chat.macFile(item: item, src: src) }
    }

    /// One linked in a task's report or question.
    static func open(chat: ChatModel, task: String, src: String) {
        if site(chat, task: task, src, of: SiteTask(chat: chat.id, task: task), else: { try await chat.macFile(task: task, src: src) }) { return }
        open(chat: chat, src: src) { try await chat.macFile(task: task, src: src) }
    }

    /// A site or a page opens as one (SitePage.swift). A page that lies elsewhere than in the project comes as a file, as before.
    private static func site(_ chat: ChatModel, task: String? = nil, _ src: String, of page: SiteTask?, else get: @escaping () async throws -> URL) -> Bool {
        guard let store = chat.store else { return false }
        if let url = SiteLink.of(src) { Sites.open(.port(url), chat: chat.id, task: page, store: store); return true }
        guard SiteLink.isPage(src), Sites.opens(store) else { return false }
        Task {
            let site = Site(.page(src: src, task: task), chat: chat.id, store: store)
            if (try? await site.ask()) != nil { Sites.open(site.place, chat: chat.id, task: page, store: store) } else { open(chat: chat, src: src, get: get) }
        }
        return true
    }

    private static func open(chat: ChatModel, src: String, get: @escaping () async throws -> URL) {
        guard !busy, let top = topController() else { return }
        busy = true
        Haptics.tap()
        let name = (src.components(separatedBy: "#").first.map { ($0 as NSString).lastPathComponent } ?? src)
            .removingPercentEncoding ?? src
        let hud = Hud(text: tr("Getting \(name)", "Получаю \(name)"))
        hud.show(in: top.view.window ?? top.view)
        Task {
            defer { busy = false }
            do {
                let url = try await get()
                hud.dismiss()
                guard let top = topController() else { return }
                if ["md", "markdown", "mdown", "mkd"].contains(url.pathExtension.lowercased()),
                   let text = try? String(contentsOf: url, encoding: .utf8) {
                    let doc = UIHostingController(rootView: Group {
                        #if targetEnvironment(macCatalyst)
                        let view = MacPanel(width: 940, closes: false) { MarkdownDoc(name: url.lastPathComponent, text: text, url: url) }
                        #else
                        let view = MarkdownDoc(name: url.lastPathComponent, text: text, url: url)
                        #endif
                        if let store = chat.store { view.taskLinks(chat).environment(store) } else { view }
                    })
                    #if targetEnvironment(macCatalyst)
                    doc.overrideUserInterfaceStyle = .dark
                    doc.view.backgroundColor = .clear
                    doc.modalPresentationStyle = .overFullScreen
                    doc.modalTransitionStyle = .crossDissolve
                    #else
                    doc.view.backgroundColor = UIColor(Theme.ground)
                    doc.modalPresentationStyle = .pageSheet
                    doc.sheetPresentationController?.prefersGrabberVisible = true
                    #endif
                    top.present(doc, animated: true)
                    return
                }
                look(url)
            } catch {
                hud.dismiss()
                let alert = UIAlertController(title: tr("Couldn't open \(name)", "Не удалось открыть \(name)"), message: error.localizedDescription, preferredStyle: .alert)
                alert.addAction(UIAlertAction(title: "OK", style: .cancel))
                topController()?.present(alert, animated: true)
            }
        }
    }

    /// Quick Look.
    static func look(_ url: URL) {
        let ql = QLPreviewController()
        let source = Source(url: url)
        ql.dataSource = source
        objc_setAssociatedObject(ql, &sourceKey, source, .OBJC_ASSOCIATION_RETAIN)
        topController()?.present(ql, animated: true)
    }

    /// The pill for anything else that comes from the Mac; call what it returns to take it away.
    static func wait(_ text: String) -> () -> Void {
        let hud = Hud(text: text)
        if let top = topController() { hud.show(in: top.view.window ?? top.view) }
        return { hud.dismiss() }
    }

    nonisolated(unsafe) private static var sourceKey: UInt8 = 0

    /// The window's own, under whatever is over it.
    static var root: UIViewController? {
        let scene = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            .first { $0.activationState == .foregroundActive } ?? UIApplication.shared.connectedScenes.first as? UIWindowScene
        return (scene?.windows.first { $0.isKeyWindow } ?? scene?.windows.first)?.rootViewController // none is key for a moment as a banner is tapped
    }

    static func topController() -> UIViewController? {
        var vc = root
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

extension View {
    /// The files that a task's Markdown (its text, question or report) links and the pictures it shows come from the Mac.
    func taskFiles(_ chat: ChatModel, _ id: String, in text: String) -> some View {
        environment(\.openMacFile) { src in MacFiles.open(chat: chat, task: id, src: src) }
            .environment(\.loadPicture) { src in try await chat.taskPicture(id, text: text, src: src) }
    }
}

/// A Markdown file from the Mac, shown as answers are (headings, lists, code in color) rather
/// than as raw text in Quick Look. Share passes the file itself on.
struct MarkdownDoc: View {
    let name: String
    let text: String
    let url: URL
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                Image(systemName: "doc.richtext").font(.ui(16)).foregroundStyle(Theme.violet)
                Text(name)
                    .font(.ui(17, .semibold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.middle)
                Spacer(minLength: 8)
                ShareLink(item: url) {
                    Image(systemName: "square.and.arrow.up")
                        .font(.ui(15, .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 36, height: 36)
                        .background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                Button { dismiss() } label: {
                    Image(systemName: "xmark")
                        .font(.ui(14, .bold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 36, height: 36)
                        .background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                .keyboardShortcut(.cancelAction)
                .accessibilityIdentifier("doc.close")
            }
            .padding(.horizontal, 18)
            .padding(.top, 18)
            .padding(.bottom, 12)
            Rectangle().fill(Theme.line).frame(height: 1)
            ScrollView {
                MarkdownView(text: Self.body(text), softBreaks: true)
                    .padding(.horizontal, 18)
                    .padding(.vertical, 16)
            }
            .accessibilityIdentifier("doc.scroll")
        }
        .background(Theme.ground)
    }

    /// Without a YAML front matter block, which reads as noise.
    static func body(_ s: String) -> String {
        guard s.hasPrefix("---\n"), let end = s.range(of: "\n---\n", range: s.index(s.startIndex, offsetBy: 4)..<s.endIndex) else { return s }
        return String(s[end.upperBound...])
    }
}
