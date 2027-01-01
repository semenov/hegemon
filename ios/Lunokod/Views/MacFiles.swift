import QuickLook
import SwiftUI
import UIKit

/// Opens a file on the Mac that an answer links: a small "Getting <name>" card while it comes,
/// then its text, at the line the link names (`PaperText`), or Quick Look (share, save to Files, markup), or an alert saying why it couldn't.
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
        guard SiteLink.isPage(src), LinkTarget.lines(src) == nil, Sites.opens(store) else { return false }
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
        let name = LinkTarget.name(src), lines = LinkTarget.lines(src)
        let hud = Hud(text: tr("Getting \(name)", "Получаю \(name)"))
        hud.show(in: top.view.window ?? top.view)
        Task {
            defer { busy = false }
            do {
                let url = try await get()
                let text = await Task.detached { PaperText.read(url, asText: lines != nil) }.value
                hud.dismiss()
                guard let top = topController() else { return }
                if let text {
                    let doc = PaperHost(rootView: Group {
                        #if targetEnvironment(macCatalyst)
                        let view = MacPanel(width: 940, closes: false) { PaperText(url: url, text: text, lines: lines) }
                        #else
                        let view = PaperText(url: url, text: text, lines: lines)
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

/// The window a text comes in. On the Mac it takes Escape itself: shown by UIKit, it isn't given the keys, they stay with the chat's box under it.
private final class PaperHost<V: View>: UIHostingController<V> {
    #if targetEnvironment(macCatalyst)
    override var canBecomeFirstResponder: Bool { true }

    override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        let c = UIKeyCommand(input: UIKeyCommand.inputEscape, modifierFlags: [], action: #selector(leave))
        c.wantsPriorityOverSystemBehavior = true
        addKeyCommand(c)
        becomeFirstResponder()
    }

    @objc private func leave() { dismiss(animated: true) }
    #endif
}

/// A text from the Mac: code colored and numbered as a project's file is (`CodeView`), at the lines the link names; Markdown as answers are
/// (headings, lists, code in color), or as it's written if the link names a line. Quick Look has only a name and a size for most code.
/// Share passes the file itself on.
struct PaperText: View {
    let url: URL
    let text: String
    let lines: ClosedRange<Int>?
    @State private var source: Bool
    @State private var sheet: CodeSheet?
    @Environment(\.dismiss) private var dismiss

    init(url: URL, text: String, lines: ClosedRange<Int>?) {
        (self.url, self.text, self.lines) = (url, text, lines)
        _source = State(initialValue: lines != nil || !Self.isMarkdown(url))
    }

    nonisolated private static func isMarkdown(_ url: URL) -> Bool { ["md", "markdown", "mdown", "mkd"].contains(url.pathExtension.lowercased()) }
    /// These are text, but Quick Look draws what they mean.
    nonisolated private static let drawn: Set = ["html", "htm", "svg", "rtf", "csv", "tsv", "ics", "vcf", "pdf", "usda"]

    /// What's in it, if it's a text to be shown here; `asText`: a line of it is asked for, so also one that's otherwise drawn.
    nonisolated static func read(_ url: URL, asText: Bool) -> String? {
        guard asText || !drawn.contains(url.pathExtension.lowercased()),
              let size = try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize, size <= 4_000_000,
              let data = try? Data(contentsOf: url), !data.prefix(8000).contains(0) else { return nil }
        return String(data: data, encoding: .utf8)
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                Image(systemName: Self.isMarkdown(url) ? "doc.richtext" : FileIcon.name(url.lastPathComponent, secret: false)).font(.ui(16)).foregroundStyle(Theme.violet)
                Text(url.lastPathComponent)
                    .font(.ui(17, .semibold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.middle)
                Spacer(minLength: 8)
                if Self.isMarkdown(url) {
                    Button { Haptics.tap(); source.toggle() } label: { round(source ? "doc.richtext" : "chevron.left.forwardslash.chevron.right") }
                        .buttonStyle(.plain)
                        .accessibilityLabel(source ? tr("As a document", "Как документ") : tr("Source text", "Исходный текст"))
                        .accessibilityIdentifier("doc.source")
                }
                ShareLink(item: url) { round("square.and.arrow.up") }
                    .buttonStyle(.plain)
                Button { dismiss() } label: { round("xmark") }
                    .buttonStyle(.plain)
                    .keyboardShortcut(.cancelAction)
                    .accessibilityIdentifier("doc.close")
            }
            .padding(.horizontal, 18)
            .padding(.top, 18)
            .padding(.bottom, 12)
            Rectangle().fill(Theme.line).frame(height: 1)
            content.frame(maxWidth: .infinity, idealHeight: tall, maxHeight: .infinity)
        }
        .background(Theme.ground)
    }

    /// The Mac's panel is as high as what's in it, and the numbered text says none: the panel was its first line alone. A scroll view says its own.
    private var tall: CGFloat? { source && !text.isEmpty ? min(2000, max(240, CGFloat(text.utf8.reduce(1) { $1 == 10 ? $0 + 1 : $0 }) * 21 + 40)) : nil }

    private func round(_ icon: String) -> some View {
        Image(systemName: icon)
            .font(.ui(14, .semibold))
            .foregroundStyle(Theme.text)
            .frame(width: 36, height: 36)
            .background(Theme.raised, in: Circle())
    }

    @ViewBuilder private var content: some View {
        if text.isEmpty {
            Text(tr("The file is empty", "Файл пустой")).font(.ui(15)).foregroundStyle(Theme.muted)
        } else if !source {
            ScrollView {
                MarkdownView(text: Self.body(text), softBreaks: true)
                    .padding(.horizontal, 18)
                    .padding(.vertical, 16)
            }
            .accessibilityIdentifier("doc.scroll")
        } else if let sheet {
            CodeView(sheet: sheet, path: url.lastPathComponent, lines: lines) {}
                .ignoresSafeArea(edges: .bottom)
        } else {
            ProgressView().tint(Theme.muted).task {
                let look = CodeSheet.Look(digits: String(text.utf8.reduce(1) { $1 == 10 ? $0 + 1 : $0 }).count)
                sheet = await Task.detached(priority: .userInitiated) { [text, url] in CodeSheet.make(text, lang: Syntax.lang(forPath: url.path), marks: [], look: look) }.value
            }
        }
    }

    /// Without a YAML front matter block, which reads as noise.
    static func body(_ s: String) -> String {
        guard s.hasPrefix("---\n"), let end = s.range(of: "\n---\n", range: s.index(s.startIndex, offsetBy: 4)..<s.endIndex) else { return s }
        return String(s[end.upperBound...])
    }
}
