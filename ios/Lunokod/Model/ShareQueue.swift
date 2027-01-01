import Foundation
import ImageIO
import UIKit

// "Share" in other apps (docs/share.md): what the extension has to know of the computers, what was shared and isn't sent yet, and how it's sent.
// In the app and in the extension (LunokodShare): whichever of them has a connection sends it.

/// Where something shared can go.
struct SharePlace: Codable, Equatable, Identifiable, Sendable {
    enum Kind: String, Codable, Sendable { case project, topic, newTopic, general }
    var kind: Kind
    var chat: String?
    /// A project's name.
    var project: String?
    var title = ""
    var at: Date?
    /// Whose words arrive there, by its tag; nil in a list from before Dec 31.
    var agent: String?

    static let newTopic = SharePlace(kind: .newTopic)
    var id: String { kind.rawValue + "|" + (project ?? chat ?? "") }
    var name: String {
        switch kind {
        case .newTopic: tr("New topic", "Новая тема")
        case .general: tr("General chat", "Общий чат")
        case .project, .topic: title
        }
    }
}

/// What the app leaves for the extension, which can't ask it: the computers and their chats, as last known.
struct ShareBook: Codable, Equatable {
    struct Computer: Codable, Equatable, Identifiable {
        var mac: PairedMac
        /// The latest first; a new topic, where there are topics, before all.
        var places: [SharePlace] = []
        var id: String { mac.id }
    }
    var language = "en"
    var current: String?
    var computers: [Computer] = []

    static let file = "share-book.json"
    static func read(_ dir: URL? = AppGroup.folder) -> ShareBook? {
        dir.flatMap { try? Data(contentsOf: $0.appendingPathComponent(file)) }.flatMap { try? JSONDecoder().decode(ShareBook.self, from: $0) }
    }
    func write(_ dir: URL? = AppGroup.folder) {
        guard let dir, self != Self.read(dir) else { return }
        do { try JSONEncoder().encode(self).write(to: dir.appendingPathComponent(Self.file), options: .atomic) } catch { Log.add("share: the list isn't kept: \(error.localizedDescription)") }
    }
}

/// One thing shared, on the disk until the computer has it: a folder with message.json, the pictures and the files.
struct SharedMessage: Codable, Identifiable, Equatable, Sendable {
    /// The `client_id`, the same however often and by whom it's sent: the computer takes it once.
    var id = UUID().uuidString
    var computer: String
    var place: SharePlace
    var text: String
    var at = Date.now
    /// Someone is sending it until then: the other one of the two keeps off.
    var until: Date?
    /// The computer refused it, and why. It isn't sent again by itself then.
    var error: String?
    var images = 0
    var files: [FileRef] = []

    var size: Int { files.reduce(0) { $0 + $1.size } }
}

struct ShareQueue {
    let home: URL

    /// nil: no shared folder (the Mac).
    init?(_ dir: URL? = AppGroup.folder) {
        guard let dir else { return nil }
        home = dir.appendingPathComponent("shared")
        try? FileManager.default.createDirectory(at: home, withIntermediateDirectories: true)
        var u = home, v = URLResourceValues()
        v.isExcludedFromBackup = true
        try? u.setResourceValues(v)
    }

    private func folder(_ id: String) -> URL { home.appendingPathComponent(id) }
    private func list(_ id: String) -> URL { folder(id).appendingPathComponent("message.json") }

    /// Keeps a new one; `files` are copied, which takes no room on this disk: a refused one is still on the screen. message.json comes last: without it there's no message.
    func add(_ m: SharedMessage, pictures: [(data: Data, thumb: Data)] = [], files: [URL] = []) throws {
        let dir = folder(m.id), fm = FileManager.default
        do {
            try fm.createDirectory(at: dir, withIntermediateDirectories: true)
            for (n, p) in pictures.enumerated() {
                try p.data.write(to: dir.appendingPathComponent("\(n).jpg"))
                try p.thumb.write(to: dir.appendingPathComponent("\(n).thumb"))
            }
            for (n, f) in files.enumerated() { try fm.copyItem(at: f, to: dir.appendingPathComponent("\(n).file")) }
            var m = m
            m.images = pictures.count
            try JSONEncoder().encode(m).write(to: list(m.id), options: .atomic)
        } catch {
            try? fm.removeItem(at: dir)
            throw error
        }
    }

    /// Changes one that's still there.
    func keep(_ m: SharedMessage) {
        guard FileManager.default.fileExists(atPath: list(m.id).path) else { return }
        do { try JSONEncoder().encode(m).write(to: list(m.id), options: .atomic) } catch { Log.add("share: a message isn't kept: \(error.localizedDescription)") }
    }

    subscript(id: String) -> SharedMessage? { (try? Data(contentsOf: list(id))).flatMap { try? JSONDecoder().decode(SharedMessage.self, from: $0) } }

    func remove(_ id: String) { try? FileManager.default.removeItem(at: folder(id)) }

    /// The oldest first. One cut off before it was whole goes after a day.
    func all() -> [SharedMessage] {
        let fm = FileManager.default
        var out: [SharedMessage] = []
        for dir in (try? fm.contentsOfDirectory(at: home, includingPropertiesForKeys: [.creationDateKey])) ?? [] {
            let id = dir.lastPathComponent
            if let m = self[id] { out.append(m); continue }
            let made = (try? dir.resourceValues(forKeys: [.creationDateKey]))?.creationDate ?? .now
            if !fm.fileExists(atPath: list(id).path), made < .now.addingTimeInterval(-86400) { remove(id) }
        }
        return out.sorted { $0.at < $1.at }
    }

    func pictures(_ m: SharedMessage) throws -> [[String: Any]] {
        try (0..<m.images).map { n in
            let dir = folder(m.id)
            return ["data": try Data(contentsOf: dir.appendingPathComponent("\(n).jpg")).base64EncodedString(), "media_type": "image/jpeg",
                    "thumb": try Data(contentsOf: dir.appendingPathComponent("\(n).thumb")).base64EncodedString()]
        }
    }
    func thumb(_ m: SharedMessage) -> UIImage? { m.images == 0 ? nil : UIImage(contentsOfFile: folder(m.id).appendingPathComponent("0.thumb").path) }

    /// Not read into memory at once: an extension has little.
    func file(_ m: SharedMessage, _ n: Int) throws -> FileAttachment {
        FileAttachment(name: m.files[n].name, data: try Data(contentsOf: folder(m.id).appendingPathComponent("\(n).file"), options: .mappedIfSafe))
    }

    // MARK: Sending

    /// What the computer says no to: sending it again as it is would come to the same.
    struct Refused: LocalizedError {
        let why: String
        var status = 0
        var errorDescription: String? { why }
    }

    /// How long one try may take; `until` goes by it.
    static func patience(_ m: SharedMessage) -> TimeInterval { m.files.isEmpty ? 45 : 330 }

    /// Sends it and takes it off the disk. `Refused` or a file that's gone: `error` is kept with it. Anything else: it waits for another try.
    @MainActor func send(_ id: String, over conn: RelayConnection) async throws {
        guard var m = self[id] else { return }
        m.until = .now.addingTimeInterval(Self.patience(m))
        m.error = nil
        keep(m)
        do {
            try await post(m, conn)
            remove(id)
        } catch {
            guard var now = self[id] else { return }
            now.until = nil
            if Self.final(error) { now.error = error.localizedDescription }
            keep(now)
            throw error
        }
    }

    static func final(_ error: Error) -> Bool {
        switch error {
        case is Refused, is UploadError, is CocoaError, RelayConnection.RelayError.notPaired, RelayConnection.RelayError.oldApp, RelayConnection.RelayError.refused: true
        default: false
        }
    }

    @MainActor private func post(_ m: SharedMessage, _ conn: RelayConnection) async throws {
        let timeout: TimeInterval = m.files.isEmpty ? 40 : 300
        @MainActor func call(_ path: String, _ body: [String: Any], _ timeout: TimeInterval) async throws -> Data {
            let (status, resp) = try await conn.request("POST", path, body: JSONSerialization.data(withJSONObject: body), timeout: timeout)
            guard (200..<300).contains(status) else {
                let why = (try? JSONSerialization.jsonObject(with: resp) as? [String: Any])?["error"] as? String
                throw Refused(why: why.map(ServerText.show) ?? trc("Something went wrong on the Mac (\(status)).", "На Маке что-то пошло не так (\(status))."), status: status)
            }
            return resp
        }
        var refs: [[String: Any]] = []
        for n in m.files.indices { refs.append(try await Upload.put(file(m, n)) { try await call($0, $1, 20) }) }
        var body: [String: Any] = ["text": m.text, "client_id": m.id, "images": try pictures(m), "files": refs]
        if m.place.kind == .newTopic { _ = try await call("/api/topics", body, timeout); return }
        if let chat = m.place.chat {
            do { _ = try await call("/api/chats/\(chat)/messages", body, timeout); return } catch let e as Refused where e.status == 404 && m.place.kind != .topic {
                // The project's chat was deleted; the project may be there, and gets a new one.
            }
        }
        body["project"] = m.place.kind == .general ? "*planning" : m.place.project ?? ""
        _ = try await call("/api/chats", body, timeout)
    }
}

// MARK: What's shared, as a message

enum ShareText {
    /// The user's own words first. What they shared below them is quoted, so that nobody takes it for theirs; alone it stays as it is.
    static func message(_ words: String, _ shared: String) -> String {
        let w = words.trimmingCharacters(in: .whitespacesAndNewlines), s = shared.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !w.isEmpty, !s.isEmpty else { return w + s }
        let lines = s.components(separatedBy: "\n")
        if lines.count <= 2, let l = lines.last, !l.contains(where: \.isWhitespace), URL(string: l)?.scheme != nil { return w + "\n\n" + s } // a link, with its page's title
        return w + "\n\n" + lines.map { $0.isEmpty ? ">" : "> " + $0 }.joined(separator: "\n")
    }

    /// One text from what an app gives: its caption (a page's title), its texts and its links, each once.
    static func join(caption: String?, texts: [String], links: [String]) -> String {
        var out: [String] = []
        for s in [caption ?? ""] + texts + links {
            let t = s.trimmingCharacters(in: .whitespacesAndNewlines)
            if t.isEmpty || out.contains(where: { $0.contains(t) }) { continue }
            out.removeAll { t.contains($0) }
            out.append(t)
        }
        return out.joined(separator: "\n")
    }
}

enum SharePicture {
    /// As the composer sends pictures (`Attachment`), but never whole in memory: 48 megapixels would end the extension.
    static func small(_ source: CGImageSource?) -> (data: Data, thumb: Data)? {
        guard let source, let full = scaled(source, 1568)?.jpegData(compressionQuality: 0.82),
              let thumb = scaled(source, 240)?.jpegData(compressionQuality: 0.7) else { return nil }
        return (full, thumb)
    }

    static func scaled(_ s: CGImageSource?, _ side: Int) -> UIImage? {
        guard let s else { return nil }
        let o: [CFString: Any] = [kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                                  kCGImageSourceThumbnailMaxPixelSize: side, kCGImageSourceShouldCacheImmediately: true]
        return CGImageSourceCreateThumbnailAtIndex(s, 0, o as CFDictionary).map { UIImage(cgImage: $0) }
    }
}
