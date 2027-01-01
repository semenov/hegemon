import SwiftUI

// Secrets on cards in the chat (backend/secret_cards.go): one the agent gives, seen, copied or shared by Face ID; and one it asks for, pasted here.
// The value is fetched when it's asked for, and is only in the view that shows it. Typed in a sheet of its own, so that the chat's keyboard
// and scrolling have nothing to do with it. docs/secrets-push.md.

struct SecretOnCard: Codable, Equatable, Sendable {
    /// give | ask
    var kind: String
    var name: String
    /// give: a file on the computer.
    var path: String?
    var size: Int?
    /// ask: the agent proposes it for all projects.
    var shared: Bool?
    /// ask: given
    var state: String?

    var asks: Bool { kind == "ask" }

    init?(_ v: JSONValue?) {
        guard let v, let k = v["kind"]?.string, let n = v["name"]?.string, ["give", "ask"].contains(k) else { return nil }
        (kind, name, path, state) = (k, n, v["path"]?.string, v["state"]?.string)
        if case .number(let s)? = v["size"] { size = Int(s) }
        if case .bool(let s)? = v["shared"] { shared = s }
    }
}

extension Item {
    var secretCard: SecretOnCard? { kind == "notice" ? SecretOnCard(input?["secret"]) : nil }
}

extension AppStore {
    enum Given { case words(String), file(String, Data) }

    /// What a card holds.
    func given(chat: String, item: String) async throws -> Given {
        struct R: Decodable { var value: String?, name: String?, data: Data? }
        let q = item.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? item
        let r = try Coding.decoder.decode(R.self, from: try await call("GET", "/api/chats/\(chat)/secret?item=" + q))
        if let d = r.data { return .file(r.name ?? "file", d) }
        return .words(r.value ?? "")
    }

    /// The key a question or a task waits for; the agent goes on with it. What went wrong, in words.
    func give(_ value: String, shared: Bool, for entry: String, chat: String, clientID: String) async -> String? {
        if let e = inbox?.open.first(where: { $0.id == entry }), let no = await Consent.shared.stops(engine(of: e)) { return no }
        withAnimation(.snappy) { _ = closedHere.insert(entry) }
        do {
            try await call("POST", "/api/secrets/given", body: ["entry": entry, "value": value, "shared": shared, "client_id": clientID], timeout: 40)
            return nil
        } catch {
            withAnimation(.snappy) { _ = closedHere.remove(entry) }
            return error.localizedDescription
        }
    }
}

/// The card's head: what it is and its name.
private struct SecretHead: View {
    let icon: String
    let title: String
    let name: String
    var on = true

    var body: some View {
        HStack(alignment: .top, spacing: 11) {
            Image(systemName: icon).font(.ui(16, .semibold)).foregroundStyle(on ? Theme.accent : Theme.muted).frame(width: 22)
            VStack(alignment: .leading, spacing: 3) {
                Text(title).font(.ui(13, .semibold)).foregroundStyle(on ? Theme.accent : Theme.muted)
                Text(verbatim: name).font(.code(15)).foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .accessibilityElement(children: .combine)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

private struct SecretCardLook: ViewModifier {
    let edge: AnyShapeStyle
    func body(content: Content) -> some View {
        let shape = RoundedRectangle(cornerRadius: 18, style: .continuous)
        content.padding(14).background(Theme.surface, in: shape).overlay(shape.strokeBorder(edge))
    }
}

/// In the feed.
struct SecretCardRow: View {
    let item: Item
    let card: SecretOnCard
    let chat: ChatModel

    var body: some View {
        if card.asks { AskedKeyCard(item: item, card: card, chat: chat) } else {
            GivenSecret(chat: chat.id, item: item.id, card: card).modifier(SecretCardLook(edge: AnyShapeStyle(Theme.accent.opacity(0.35))))
        }
    }
}

// MARK: - from the computer

/// A secret or a file the agent gives: dots till it's opened.
struct GivenSecret: View {
    let chat: String
    let item: String
    let card: SecretOnCard
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    @State private var lock = SecretLock()
    @State private var shown: String?
    @State private var copied = false
    @State private var busy = false
    @State private var error: String?

    private var file: Bool { card.path != nil }

    var body: some View {
        VStack(alignment: .leading, spacing: 13) {
            SecretHead(icon: file ? "doc.badge.gearshape" : "key.fill", title: file ? tr("A file for you", "Файл для вас") : tr("A secret for you", "Секрет для вас"), name: card.name)
            if file {
                if let n = card.size { Text(Int64(n), format: .byteCount(style: .file)).font(.ui(14)).foregroundStyle(Theme.muted) }
            } else {
                Button { Haptics.tap(); if shown == nil { open { show($0) } } else { withAnimation(.snappy) { shown = nil } } } label: {
                    HStack(spacing: 10) {
                        Text(verbatim: shown ?? "••••••••••••").font(.code(14)).foregroundStyle(shown == nil ? Theme.muted : Theme.codeText)
                            .multilineTextAlignment(.leading).frame(maxWidth: .infinity, alignment: .leading)
                        Image(systemName: shown == nil ? "eye" : "eye.slash").font(.ui(14)).foregroundStyle(Theme.muted)
                    }
                    .padding(.horizontal, 14).padding(.vertical, 12)
                    .background(Theme.raised, in: .rect(cornerRadius: 12, style: .continuous)).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(shown == nil ? tr("Show the secret", "Показать секрет") : tr("Hide the secret", "Скрыть секрет"))
                .accessibilityIdentifier("given.show")
            }
            HStack(spacing: 10) {
                if !file {
                    Button { open(copy) } label: {
                        Label(copied ? tr("For a minute", "На минуту") : tr("Copy", "Копировать"), systemImage: copied ? "checkmark" : "doc.on.doc")
                            .lineLimit(1).minimumScaleFactor(0.75).frame(maxWidth: .infinity)
                    }
                    .accessibilityIdentifier("given.copy")
                }
                Button { open(share) } label: {
                    Label(tr("Share", "Поделиться"), systemImage: "square.and.arrow.up").lineLimit(1).minimumScaleFactor(0.75).frame(maxWidth: .infinity)
                }
                .accessibilityIdentifier("given.share")
            }
            .buttonStyle(QuietButton())
            .disabled(busy)
        }
        .onChange(of: phase) {
            if phase != .active { shown = nil } // not in the picture iOS keeps of the app, either
            if phase == .background { lock.close() }
        }
        .onDisappear { shown = nil }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("given.card")
    }

    /// Face ID, then the value from the computer.
    private func open(_ then: @escaping (AppStore.Given) throws -> Void) {
        guard !busy else { return }
        Haptics.tap()
        busy = true
        Task {
            defer { busy = false }
            guard await lock.opens() else { return }
            do { try then(try await store.given(chat: chat, item: item)) } catch { self.error = error.localizedDescription }
        }
    }

    private func show(_ g: AppStore.Given) {
        if case .words(let v) = g, phase != .background { withAnimation(.snappy) { shown = v } }
    }

    private func copy(_ g: AppStore.Given) {
        guard case .words(let v) = g else { return }
        SecretClipboard.copy(v)
        withAnimation(.snappy) { copied = true }
        Task {
            try? await Task.sleep(for: .seconds(SecretClipboard.stays))
            withAnimation(.snappy) { copied = false }
        }
    }

    private func share(_ g: AppStore.Given) throws {
        guard let top = MacFiles.topController() else { return }
        var what: Any, folder: URL?
        switch g {
        case .words(let v): what = v
        case .file(let name, let data): // other apps take a file from the disk; it goes as the panel closes
            let url = try GivenFile.write(name, data)
            (what, folder) = (url, url.deletingLastPathComponent())
        }
        let v = UIActivityViewController(activityItems: [what], applicationActivities: nil)
        v.completionWithItemsHandler = { _, _, _, _ in if let folder { try? FileManager.default.removeItem(at: folder) } }
        v.popoverPresentationController?.sourceView = top.view
        v.popoverPresentationController?.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.midY, width: 1, height: 1)
        top.present(v, animated: true)
    }
}

/// A key file while it's being shared.
enum GivenFile {
    static let place = URL.temporaryDirectory.appending(path: "given", directoryHint: .isDirectory)

    static func write(_ name: String, _ data: Data) throws -> URL {
        let folder = place.appending(path: UUID().uuidString, directoryHint: .isDirectory)
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let last = (name as NSString).lastPathComponent
        let url = folder.appending(path: ["", ".", "..", "/"].contains(last) ? "file" : last, directoryHint: .notDirectory)
        try data.write(to: url, options: [.atomic, .completeFileProtection])
        return url
    }

    /// What an app that was closed in the middle left behind.
    static func clear() { try? FileManager.default.removeItem(at: place) }
}

// MARK: - to the computer

/// The agent needs a key: a card in the feed, till it's given or put away.
struct AskedKeyCard: View {
    let item: Item
    let card: SecretOnCard
    let chat: ChatModel
    @Environment(AppStore.self) private var store
    @State private var sent = false

    private var entry: String { "q/\(chat.id)/\(item.id)" }

    var body: some View {
        let open = chat.openQuestions.first { $0.id == item.id }
        VStack(alignment: .leading, spacing: 13) {
            HStack(alignment: .top, spacing: 6) {
                SecretHead(icon: "key.fill", title: tr("A key is needed", "Нужен ключ"), name: card.name, on: open != nil)
                if let open {
                    Button {
                        Haptics.tap()
                        withAnimation(.snappy(duration: 0.25)) { chat.dropQuestion(open) }
                    } label: {
                        Image(systemName: "xmark").font(.ui(12.5, .semibold)).foregroundStyle(Theme.faint).frame(width: 34, height: 34).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain).padding(.top, -8).padding(.trailing, -8)
                    .accessibilityLabel(tr("Don't give the key", "Не давать ключ"))
                    .accessibilityIdentifier("key.close")
                }
            }
            if open != nil {
                if let why = item.input?["happened"]?.string, !why.isEmpty { MarkdownView(text: why) }
                KeyForm(card: card, everywhere: chat.meta.project.isEmpty) { value, shared, id in
                    sent = true
                    withAnimation(.smooth(duration: 0.3)) { _ = chat.answeredHere.insert(item.id) }
                    let wrong = await store.give(value, shared: shared, for: entry, chat: chat.id, clientID: id)
                    if wrong != nil { sent = false; withAnimation(.smooth(duration: 0.3)) { _ = chat.answeredHere.remove(item.id) } }
                    return wrong
                }
                if store.inbox != nil {
                    let e = chat.entry(of: item.id)
                    DiscussLink(comments: e?.comments ?? 0, busy: e?.busy == true) { chat.tappedEntry = e?.id ?? entry }
                }
            } else {
                let given = sent || card.state == "given"
                Label(given ? tr("Given to the agent", "Передан агенту") : tr("Not needed any more", "Больше не нужно"), systemImage: given ? "checkmark" : "minus")
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier(given ? "key.given" : "key.gone")
            }
        }
        .modifier(SecretCardLook(edge: AnyShapeStyle(open == nil ? Theme.line : Theme.attention.opacity(0.45))))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("key.card")
    }
}

/// Where a key is pasted, whom it's for, and the button that gives it. The value is only here, as dots.
struct KeyForm: View {
    let card: SecretOnCard
    let everywhere: Bool
    /// Gives it under that ID; what went wrong, if something did.
    let give: (_ value: String, _ shared: Bool, _ id: String) async -> String?
    @Environment(AppStore.self) private var store
    @State private var value = ""
    @State private var shared = false
    @State private var id = UUID().uuidString.lowercased()
    @State private var typing = false
    @State private var giving = false
    @State private var error: String?

    private var trimmed: String { value.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        VStack(alignment: .leading, spacing: 11) {
            // Opens the sheet, where the system's Paste is: inside a scrolled page, as the feed is, that button gets no touches.
            Button { Haptics.tap(); hideKeyboard(); typing = true } label: {
                HStack(spacing: 10) {
                    Text(verbatim: trimmed.isEmpty ? tr("Token, key or password", "Токен, ключ или пароль") : String(repeating: "•", count: min(trimmed.count, 16)))
                        .font(.ui(15.5)).foregroundStyle(trimmed.isEmpty ? Theme.faint : Theme.text).lineLimit(1).minimumScaleFactor(0.8)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    Label(tr("Paste", "Вставить"), systemImage: "doc.on.clipboard").font(.ui(15, .medium)).foregroundStyle(.white)
                        .padding(.horizontal, 14).frame(height: 36).background(Theme.violet, in: .capsule)
                }
                .padding(.leading, 16).padding(.trailing, 9).frame(height: 54)
                .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous)).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(trimmed.isEmpty ? tr("Paste the key", "Вставить ключ") : tr("The key, \(trimmed.count) characters", "Ключ, знаков: \(trimmed.count)"))
            .accessibilityIdentifier("key.type")
            if !everywhere { SharedSwitch(on: $shared) }
            Button(action: done) { Text(tr("Give it to the agent", "Передать агенту")).frame(maxWidth: .infinity) }
                .buttonStyle(AmberButton()).disabled(trimmed.isEmpty || giving)
                .accessibilityIdentifier("key.give")
        }
        .onAppear { if card.shared == true { shared = true } }
        .sheet(isPresented: $typing) {
            SecretSheet(name: card.name) { v, _ in value = v; typing = false }.environment(store)
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
    }

    private func done() {
        guard !trimmed.isEmpty, !giving else { return }
        Haptics.send()
        giving = true
        let v = trimmed
        Task {
            error = await give(v, shared || everywhere, id)
            giving = false
            if error == nil { value = "" }
        }
    }
}
