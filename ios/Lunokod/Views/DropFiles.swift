import SwiftUI
import UniformTypeIdentifiers

/// Files and pictures dragged onto a chat, on the Mac and the iPad: anywhere over it, and its box takes them, edged while they're held there
/// (docs/mac-ipad.md, Files dropped and pasted). They come as copies of ours, so it doesn't matter whose they were.
@MainActor @Observable
final class Drops {
    static let shared = Drops()
    static let note = Notification.Name("lunokod.dropped")
    /// The chat something is held over now.
    var over: String?

    static func take(_ providers: [NSItemProvider], for chat: String) -> Bool {
        let some = providers.filter { type($0) != nil }
        guard !some.isEmpty else { return false }
        Task {
            var urls: [URL] = []
            for p in some { if let u = await copy(p) { urls.append(u) } }
            if !urls.isEmpty { NotificationCenter.default.post(name: note, object: chat, userInfo: ["urls": urls]) }
            // Read by the box at once, in the notification.
            for u in urls { try? FileManager.default.removeItem(at: u.deletingLastPathComponent()) }
        }
        return true
    }

    /// What it's taken as. A picture out of a web page comes with its address as well: the picture is meant. A piece of text or a link alone
    /// is no file; a file of text is one, by its name.
    private static func type(_ p: NSItemProvider) -> UTType? {
        if p.hasItemConformingToTypeIdentifier(UTType.image.identifier) { return .image }
        let types = p.registeredTypeIdentifiers.compactMap { UTType($0) }
        let named = types.contains { $0.conforms(to: .fileURL) } || p.suggestedName != nil
        if let own = types.first(where: { $0.conforms(to: .item) && !$0.conforms(to: .url) }), named || !own.conforms(to: .text) { return own }
        return types.contains { $0.conforms(to: .fileURL) } ? .fileURL : nil
    }

    /// The system's own copy lives only as long as its callback.
    private static func copy(_ p: NSItemProvider) async -> URL? {
        guard let type = type(p) else { return nil }
        let folder = FileManager.default.temporaryDirectory.appendingPathComponent("drop-" + UUID().uuidString)
        @Sendable func mine(_ url: URL?) -> URL? {
            guard let url else { return nil }
            let to = folder.appendingPathComponent(url.lastPathComponent)
            var isFolder: ObjCBool = false
            FileManager.default.fileExists(atPath: url.path, isDirectory: &isFolder)
            do {
                // A folder isn't taken: only its name is wanted, to say so.
                try FileManager.default.createDirectory(at: isFolder.boolValue ? to : folder, withIntermediateDirectories: true)
                if !isFolder.boolValue { try FileManager.default.copyItem(at: url, to: to) }
                return to
            } catch { return nil }
        }
        if type.conforms(to: .directory) {
            let to = folder.appendingPathComponent(p.suggestedName ?? "folder")
            try? FileManager.default.createDirectory(at: to, withIntermediateDirectories: true)
            return to
        }
        return await withCheckedContinuation { done in
            if type == .fileURL {
                _ = p.loadObject(ofClass: URL.self) { url, _ in done.resume(returning: mine(url)) }
            } else {
                _ = p.loadFileRepresentation(forTypeIdentifier: type.identifier) { url, _ in done.resume(returning: mine(url)) }
            }
        }
    }
}

extension View {
    func takesDrops(_ chat: String) -> some View { modifier(TakesDrops(chat: chat)) }
}

private struct TakesDrops: ViewModifier {
    let chat: String
    @ViewBuilder func body(content: Content) -> some View {
        if UIDevice.current.userInterfaceIdiom == .pad { // the Mac says so too
            content.onDrop(of: Taker.types, delegate: Taker(chat: chat))
        } else {
            content
        }
    }
}

private struct Taker: DropDelegate {
    static let types: [UTType] = [.image, .fileURL, .item]
    let chat: String

    private func holds(_ on: Bool) {
        if on { Drops.shared.over = chat } else if Drops.shared.over == chat { Drops.shared.over = nil }
    }
    func dropEntered(info: DropInfo) { holds(true) }
    func dropExited(info: DropInfo) { holds(false) }
    func dropUpdated(info: DropInfo) -> DropProposal? { DropProposal(operation: .copy) }
    func performDrop(info: DropInfo) -> Bool {
        holds(false)
        let providers = info.itemProviders(for: Self.types)
        Log.probe("drop: \(providers.map { $0.registeredTypeIdentifiers.joined(separator: " ") })")
        return Drops.take(providers, for: chat)
    }
}
