import PDFKit
import SwiftUI

/// One file of a project (docs/files.md): code colored and numbered, Markdown as an answer looks or as it's written, a picture, a PDF; what can't be
/// shown says what it is, and opens in another program. It goes along with the file while it's open.
struct FilePage: View {
    @State private var file: OpenedFile
    let files: ProjectFiles
    let open: (FilesPage.Step) -> Void
    @Environment(AppStore.self) private var store
    @State private var sheet: CodeSheet?
    /// Markdown as it's written.
    @State private var source = false
    @State private var fetching = false
    @State private var error: String?
    @State private var pdf: PDFDocument?
    @State private var viewing = false
    @State private var viewed = 0
    @State private var fresh = false
    @State private var writing = false

    private let path: String
    /// Those a link in another file led to.
    private let lines: ClosedRange<Int>?

    init(path: String, was: Bool, lines: ClosedRange<Int>? = nil, files: ProjectFiles, store: AppStore, open: @escaping (FilesPage.Step) -> Void) {
        (self.path, self.lines, self.files, self.open) = (path, lines, files, open)
        _source = State(initialValue: lines != nil)
        _file = State(initialValue: OpenedFile(path: path, was: was, project: files.project, store: store))
    }

    private var name: String { splitPath(path).name }
    private var isMarkdown: Bool { ["md", "markdown", "mdown", "mkd"].contains((name as NSString).pathExtension.lowercased()) }
    private var isPage: Bool { SiteLink.isPage(name) && file.part?.kind == "text" && !file.was && Sites.opens(store) }
    private var reads: Bool { isMarkdown && !source }

    var body: some View {
        VStack(spacing: 0) {
            about
            Rectangle().fill(Theme.line).frame(height: 1)
            content.frame(maxWidth: .infinity, maxHeight: .infinity)
        }
        .modifier(writes)
        .pageGround()
        .overlay(alignment: .bottom) {
            if fresh {
                PageNote(text: tr("The file has changed: updated", "Файл изменился: показан новый"), icon: "arrow.triangle.2.circlepath")
                    .accessibilityIdentifier("file.updated")
            }
        }
        .navigationTitle(name)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItemGroup(placement: .topBarTrailing) {
                if isMarkdown, file.part?.kind == "text" {
                    Button { Haptics.tap(); source.toggle() } label: {
                        Image(systemName: source ? "doc.richtext" : "chevron.left.forwardslash.chevron.right").foregroundStyle(Theme.text)
                    }
                    .accessibilityLabel(source ? tr("As a document", "Как документ") : tr("Source text", "Исходный текст"))
                    .accessibilityIdentifier("file.source")
                }
                if isPage {
                    Button { Sites.open(.page(src: path, task: nil), chat: nil, project: files.project, store: store) } label: {
                        Image(systemName: "safari").foregroundStyle(Theme.text)
                    }
                    .accessibilityLabel(tr("Open as a page", "Открыть как страницу"))
                    .accessibilityIdentifier("file.site")
                }
                menu
            }
        }
        .task { await file.watch() }
        .task(id: sheet?.count) { if let lines, let sheet, sheet.count <= lines.upperBound, file.next != nil { await file.loadNext() } }
        // A commit under the same text: its marks are others.
        .onChange(of: files.state(path)) { if file.part?.kind == "text" { Task { await file.load(whole: true) } } }
        .task(id: Drawn(text: file.text, marks: file.marks, on: file.part?.kind == "text" && !reads, grow: Fonts.grow)) { await draw() }
        .onChange(of: file.changedAt) {
            withAnimation { fresh = true }
            Task { try? await Task.sleep(for: .seconds(2.5)); withAnimation { fresh = false } }
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("file.page")
    }

    /// The project's chat: what's written about the lines goes there.
    private var chat: String? { store.projects.first { $0.name == files.project }?.chat }

    /// Under the line with the path, not around it: with the keyboard up the whole page went up by the home indicator's height, that line under the bar.
    private var writes: WritesAbout {
        WritesAbout(project: files.project, agent: store.engine(in: files.project), chat: chat ?? "", box: "files:" + files.project, words: tr("Message to the project's chat", "Сообщение в чат проекта"),
                    went: tr("It's in the project's chat", "Сообщение в чате проекта"), on: $writing) { say($0, $1) }
    }

    private func write(_ q: Quote) {
        withAnimation(.snappy) { writing = true }
        Drafts.quote(q, in: Composer.draftKey(store.mac?.id, "files:" + files.project))
    }

    /// As any message there: one that doesn't go through waits in the chat, with "Send again" (`Outbox`).
    private func say(_ text: String, _ with: Enclosed) -> String? {
        guard let chat else { return tr("Not connected", "Нет соединения") }
        let (model, new) = store.borrow(chat)
        model.send(text, images: with.images, files: with.files, secrets: with.secrets)
        if new { store.close(chat) }
        return nil
    }

    private struct Drawn: Equatable { let text: String, marks: [LineMark], on: Bool, grow: CGFloat }

    private func draw() async {
        guard file.part?.kind == "text", !reads else { return }
        let text = file.text, marks = file.marks, lang = Syntax.lang(forPath: path)
        let lines = text.utf8.reduce(1) { $1 == 10 ? $0 + 1 : $0 }
        // As many as the whole will have, about: the numbers' column doesn't grow with the parts.
        let all = file.next == nil ? lines : Int(Double(lines) * Double(file.part?.size ?? 0) / Double(max(1, text.utf8.count)) * 1.1)
        let look = CodeSheet.Look(digits: max(String(all).count, sheet.map { file.next == nil && $0.lines.count > lines ? 0 : $0.look.digits } ?? 0))
        #if DEBUG
        let began = CACurrentMediaTime()
        #endif
        let s = await Task.detached(priority: .userInitiated) { CodeSheet.make(text, lang: lang, marks: marks, look: look) }.value
        #if DEBUG
        Log.probe("file: \(lines) lines, \(text.utf16.count) letters, colored in \(Int((CACurrentMediaTime() - began) * 1000)) ms")
        #endif
        if !Task.isCancelled { sheet = s }
    }

    /// The lines to go to, once they're here: a big file comes in parts.
    private func here(_ sheet: CodeSheet) -> ClosedRange<Int>? {
        guard let lines else { return nil }
        return sheet.count > lines.upperBound || file.next == nil && sheet.text.utf8.count == file.text.utf8.count ? lines : nil
    }

    /// Where it is, how big, and what git says.
    private var about: some View {
        HStack(spacing: 10) {
            let folder = splitPath(path).folder
            Text(folder.isEmpty ? files.project : folder).font(.code(11.5)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head)
            Spacer(minLength: 0)
            if let p = file.part {
                Text(size(p)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.muted).lineLimit(1).fixedSize()
            }
            if let s = file.was ? .deleted : files.state(path) {
                Text(s.words).font(.ui(12, .semibold)).foregroundStyle(s.color)
                    .padding(.horizontal, 8).padding(.vertical, 3).background(s.color.opacity(0.13), in: Capsule()).fixedSize()
                    .accessibilityIdentifier("file.state")
            }
        }
        .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 9)
    }

    private func size(_ p: FilePart) -> String {
        guard p.kind == "text", file.next == nil, let n = sheet?.count, !reads else { return FileIcon.size(p.size) }
        return tr(n == 1 ? "1 line" : "\(n) lines", many(n, "строка", "строки", "строк")) + " · " + FileIcon.size(p.size)
    }

    private var menu: some View {
        Menu {
            if file.part?.kind == "text", !file.text.isEmpty {
                Button(tr("Copy the text", "Копировать текст"), systemImage: "doc.on.doc") {
                    if file.next == nil { UIPasteboard.general.string = file.text; Haptics.tap() } else {
                        fetch { url in UIPasteboard.general.string = try String(contentsOf: url, encoding: .utf8); Haptics.tap() }
                    }
                }
            }
            Button(tr("Copy the path", "Скопировать путь"), systemImage: "link") { UIPasteboard.general.string = path; Haptics.tap() }
            if let k = file.part?.kind, k != "secret" {
                Button(tr("Share", "Поделиться"), systemImage: "square.and.arrow.up") { fetch { share($0) } }
            }
        } label: { Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text) }
            .accessibilityLabel(tr("More", "Ещё"))
            .accessibilityIdentifier("file.menu")
    }

    @ViewBuilder private var content: some View {
        switch file.part?.kind {
        case "text" where file.text.isEmpty && file.next == nil:
            note(tr("The file is empty", "Файл пустой"))
        case "text" where reads:
            DocumentView(text: file.text) { if file.next != nil { Task { await file.loadNext() } } }
                .accessibilityIdentifier("file.document")
                .environment(\.openMacFile) { link($0) }
                .environment(\.loadPicture) { src in try await picture(src) }
        case "text":
            if let sheet {
                CodeView(sheet: sheet, path: path, write: chat == nil || file.unlocked ? nil : { write($0) }, lines: here(sheet)) { if file.next != nil { Task { await file.loadNext() } } }
                    .ignoresSafeArea(edges: .bottom)
                    .frame(maxWidth: 1100)
            } else { wait }
        case "picture":
            if let img = file.picture {
                Button { Haptics.tap(); viewing = true } label: {
                    Image(uiImage: img).resizable().scaledToFit()
                        .frame(maxWidth: img.size.width, maxHeight: img.size.height)
                        .background(Checks())
                        .padding(16)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("file.picture")
                .fullScreenCover(isPresented: $viewing) { ImageViewer(thumbs: [img], page: $viewed) { _ in img } }
            }
        case "pdf":
            if let pdf { PDFPages(doc: pdf).ignoresSafeArea(edges: .bottom) } else {
                wait.task(id: file.part?.rev) {
                    do { pdf = PDFDocument(url: try await file.file()) } catch { self.error = error.localizedDescription }
                }
            }
        case "secret":
            VStack(spacing: 14) {
                Image(systemName: "key").font(.ui(30)).foregroundStyle(Theme.muted)
                Text(tr("There may be keys or passwords in this file", "В этом файле могут быть ключи или пароли"))
                    .font(.ui(16)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
                Button { Haptics.tap(); Task { await file.unlock() } } label: { pill(tr("Show it", "Показать")) }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("file.unlock")
            }
            .padding(32)
        case .some:
            VStack(spacing: 14) {
                Image(systemName: FileIcon.name(name, secret: false)).font(.ui(30)).foregroundStyle(Theme.muted)
                Text(tr("It isn't text: \(kind), \(FileIcon.size(file.part?.size ?? 0))", "Это не текст: \(kind), \(FileIcon.size(file.part?.size ?? 0))"))
                    .font(.ui(16)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
                Button { Haptics.tap(); fetch { MacFiles.look($0) } } label: { pill(tr("Open it as a file", "Открыть файлом")) }
                    .buttonStyle(.plain).disabled(fetching)
                    .accessibilityIdentifier("file.look")
            }
            .padding(32)
        case nil:
            if let p = file.problem { note(p) } else { wait }
        }
    }

    private var wait: some View { ProgressView().tint(Theme.muted) }
    private func note(_ s: String) -> some View { Text(s).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).padding(32) }

    private func pill(_ s: String) -> some View {
        HStack(spacing: 8) {
            if fetching { ProgressView().controlSize(.mini).tint(Theme.muted) }
            Text(s).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
        }
        .padding(.horizontal, 20).frame(height: 42).background(Theme.raised, in: Capsule()).contentShape(Capsule())
    }

    /// What it is by its name, as the system calls it.
    private var kind: String {
        let ext = (name as NSString).pathExtension
        return ext.isEmpty ? tr("a program or data", "программа или данные") : ext.uppercased()
    }

    private func fetch(_ then: @escaping (URL) throws -> Void) {
        guard !fetching else { return }
        fetching = true
        let done = file.next == nil && file.part?.kind == "text" ? {} : MacFiles.wait(tr("Getting \(name)", "Получаю \(name)"))
        Task {
            do { let url = try await file.file(); done(); try then(url) } catch { done(); self.error = error.localizedDescription }
            fetching = false
        }
    }

    private func share(_ url: URL) {
        guard let top = MacFiles.topController() else { return }
        let v = UIActivityViewController(activityItems: [url], applicationActivities: nil)
        v.popoverPresentationController?.sourceView = top.view
        v.popoverPresentationController?.sourceRect = CGRect(x: top.view.bounds.maxX - 40, y: top.view.safeAreaInsets.top + 40, width: 1, height: 1)
        top.present(v, animated: true)
    }

    /// A path written in this file, as one in the project.
    private func near(_ src: String) -> String {
        var s = src.removingPercentEncoding ?? src
        if let i = s.firstIndex(where: { $0 == "#" || $0 == "?" }) { s = String(s[..<i]) }
        s = s.replacing(/:\d+(?:-\d+)?(?::\d+)?$/, with: "") // a line, main.go:12
        var parts = s.hasPrefix("/") ? [] : splitPath(path).folder.split(separator: "/").map(String.init)
        for p in s.split(separator: "/") where p != "." { if p == ".." { if !parts.isEmpty { parts.removeLast() } } else { parts.append(String(p)) } }
        return parts.joined(separator: "/")
    }

    private func link(_ src: String) {
        if let site = SiteLink.of(src) {
            if let chat = store.projects.first(where: { $0.name == files.project })?.chat { Sites.open(.port(site), chat: chat, store: store) }
            return
        }
        let to = near(src)
        if !to.isEmpty, to != path { Haptics.tap(); open(.file(to, was: false, lines: LinkTarget.lines(src))) }
    }

    private func picture(_ src: String) async throws -> ShownPicture {
        if let web = WebPicture(src) {
            let d = try await web.load()
            return try await ShownPicture(d, for: .answer) { await Task.detached { WebPicture.image(d) }.value }
        }
        let f = OpenedFile(path: near(src), project: files.project, store: store)
        await f.load()
        guard let d = f.packed else { throw AppStore.StoreError.server(f.problem ?? tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может")) }
        return try await ShownPicture(d, for: .answer) { UIImage(data: d) }
    }
}

private struct PDFPages: UIViewRepresentable {
    let doc: PDFDocument
    func makeUIView(context: Context) -> PDFView {
        let v = PDFView()
        v.autoScales = true
        v.backgroundColor = .clear
        v.document = doc
        return v
    }
    func updateUIView(_ v: PDFView, context: Context) { if v.document !== doc { v.document = doc } }
}

/// Under a picture with nothing behind it.
struct Checks: View {
    var body: some View {
        Canvas { ctx, size in
            let n: CGFloat = 10
            for y in 0...Int(size.height / n) { for x in 0...Int(size.width / n) where (x + y) % 2 == 0 {
                ctx.fill(Path(CGRect(x: CGFloat(x) * n, y: CGFloat(y) * n, width: n, height: n)), with: .color(.white.opacity(0.06)))
            } }
        }
        .background(Color.white.opacity(0.04))
        .clipped()
    }
}
