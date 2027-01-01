import ImageIO
import UIKit
import UniformTypeIdentifiers

/// What the other app gives, taken apart: pictures made small, files copied beside (never read whole: an extension has some 120 MB), text and links.
@MainActor @Observable final class Given {
    private(set) var pictures: [(data: Data, thumb: Data)] = []
    private(set) var files: [(ref: FileRef, url: URL)] = []
    private(set) var text = ""
    private(set) var loading = true
    /// What of it can't go, for the user to know.
    private(set) var left: String?

    /// Pictures go as pictures up to here, as in the composer; the rest as files.
    private static let most = 4
    /// Longer than this a text is a file: nobody reads it in a chat.
    private static let longest = 20_000

    private enum Piece: Sendable { case picture(Data, Data), file(String, URL), text(String), link(String), tooBig(String), nothing }

    var isEmpty: Bool { pictures.isEmpty && files.isEmpty && text.isEmpty }

    func load(_ items: [NSExtensionItem]) async {
        var texts: [String] = [], links: [String] = [], big: [String] = [], lost = 0
        let caption = items.compactMap { $0.attributedContentText?.string }.joined(separator: "\n")
        for p in items.flatMap({ $0.attachments ?? [] }) {
            switch await Self.piece(p, picture: pictures.count < Self.most) {
            case .picture(let d, let t): pictures.append((d, t))
            case .file(let name, let url): add(name, url)
            case .text(let s): texts.append(s)
            case .link(let s): links.append(s)
            case .tooBig(let name): big.append(name)
            case .nothing: lost += 1
            }
        }
        text = ShareText.join(caption: caption, texts: texts, links: links)
        if text.count > Self.longest {
            let url = Self.place()
            if (try? Data(text.utf8).write(to: url)) != nil { add(tr("Text.txt", "Текст.txt"), url); text = "" }
        }
        var why: [String] = []
        if !big.isEmpty { why.append(tr("Files up to \(FileAttachment.maxSize >> 20) MB: ", "Файлы до \(FileAttachment.maxSize >> 20) МБ: ") + big.joined(separator: ", ")) }
        if lost > 0, !isEmpty { why.append(tr("Couldn't read: \(lost)", "Не удалось прочитать: \(lost)")) }
        left = why.isEmpty ? nil : why.joined(separator: "\n")
        loading = false
    }

    /// Kept in the queue, or sent.
    func clean() { for f in files { try? FileManager.default.removeItem(at: f.url) } }
    func drop(file i: Int) { try? FileManager.default.removeItem(at: files.remove(at: i).url) }
    func drop(picture i: Int) { pictures.remove(at: i) }

    private func add(_ name: String, _ url: URL) {
        files.append((FileRef(name: name, size: (try? url.resourceValues(forKeys: [.fileSizeKey]))?.fileSize ?? 0), url))
    }

    private nonisolated static func place() -> URL { FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString) }

    private nonisolated static func piece(_ p: NSItemProvider, picture: Bool) async -> Piece {
        let types = p.registeredTypeIdentifiers.compactMap { UTType($0) }
        let image = types.first { $0.conforms(to: .image) }
        if let image, picture {
            if case .file(_, let url)? = await file(p, image) {
                defer { try? FileManager.default.removeItem(at: url) }
                if let s = SharePicture.small(CGImageSourceCreateWithURL(url as CFURL, nil)) { return .picture(s.data, s.thumb) }
            }
            // A screenshot just taken comes as a picture in memory, not as data.
            if let s = await item(p, image).flatMap(small) { return s }
        }
        if let url = types.first(where: { $0 == .fileURL }), case .file(let name, let copy)? = await item(p, url).flatMap({ opened($0, p) }) { return .file(name, copy) }
        if image == nil, types.contains(.url), let i = await item(p, .url), case let r? = opened(i, p) { return r }
        if image == nil, let t = types.first(where: { $0.conforms(to: .plainText) }), let i = await item(p, t), case let r? = opened(i, p) { return r }
        if let t = types.first(where: { $0.conforms(to: .data) || $0.conforms(to: .package) }) ?? types.first { return await file(p, t) ?? .nothing }
        return .nothing
    }

    /// A text file comes as an address where a text comes as words.
    private nonisolated static func opened(_ i: NSSecureCoding, _ p: NSItemProvider) -> Piece? {
        switch i {
        case let u as URL where !u.isFileURL: return .link(u.absoluteString)
        case let u as URL: return copy(u, name: u.lastPathComponent)
        case let s as String: return .text(s)
        case let s as NSAttributedString: return .text(s.string)
        case let d as Data:
            if let u = URL(dataRepresentation: d, relativeTo: nil), u.scheme != nil { return u.isFileURL ? copy(u, name: u.lastPathComponent) : .link(u.absoluteString) }
            return String(data: d, encoding: .utf8).map { .text($0) }
        default: return nil
        }
    }

    private nonisolated static func small(_ i: NSSecureCoding) -> Piece? {
        var source: CGImageSource?
        switch i {
        case let u as URL: source = CGImageSourceCreateWithURL(u as CFURL, nil)
        case let d as Data: source = CGImageSourceCreateWithData(d as CFData, nil)
        case let im as UIImage: return Attachment(image: im).map { .picture($0.data, $0.thumb) }
        default: return nil
        }
        return SharePicture.small(source).map { .picture($0.data, $0.thumb) }
    }

    private nonisolated static func item(_ p: NSItemProvider, _ type: UTType) async -> NSSecureCoding? {
        await withCheckedContinuation { (c: CheckedContinuation<Handed, Never>) in
            p.loadItem(forTypeIdentifier: type.identifier, options: nil) { i, _ in c.resume(returning: Handed(it: i)) }
        }.it
    }
    private struct Handed: @unchecked Sendable { let it: NSSecureCoding? }

    /// The system's copy is there only while it's being handed over.
    private nonisolated static func file(_ p: NSItemProvider, _ type: UTType) async -> Piece? {
        await withCheckedContinuation { c in
            _ = p.loadFileRepresentation(forTypeIdentifier: type.identifier) { url, _ in
                guard let url else { return c.resume(returning: nil) }
                var name = p.suggestedName.flatMap { $0.isEmpty ? nil : $0 } ?? url.lastPathComponent
                let ext = url.pathExtension
                if !ext.isEmpty, (name as NSString).pathExtension.lowercased() != ext.lowercased() { name += "." + ext }
                c.resume(returning: copy(url, name: name))
            }
        }
    }

    private nonisolated static func copy(_ url: URL, name: String) -> Piece? {
        let scoped = url.startAccessingSecurityScopedResource()
        defer { if scoped { url.stopAccessingSecurityScopedResource() } }
        let v = try? url.resourceValues(forKeys: [.fileSizeKey, .isDirectoryKey])
        if v?.isDirectory == true { return .nothing } // a folder isn't one file
        if v?.fileSize ?? 0 > FileAttachment.maxSize { return .tooBig(name) }
        let to = place()
        do { try FileManager.default.copyItem(at: url, to: to) } catch { return .nothing }
        return .file(name, to)
    }
}
