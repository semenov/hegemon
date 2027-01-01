import CryptoKit
import SwiftUI

// What goes with a message: pictures, files, secrets, and how a file gets to the computer. In the app and in its Share extension.

/// A file attached to a message: saved on the Mac beside the chat.
struct FileRef: Codable, Equatable, Sendable, Hashable {
    var name: String
    var size: Int

    var sizeText: String { Int64(size).formatted(.byteCount(style: .file).locale(Language.shared.locale)) }
}

/// A file picked to send. It goes to the Mac around the relay's frames: encrypted here with a
/// key of its own, uploaded to the relay, fetched and decrypted by the Mac (`AppStore.upload`).
struct FileAttachment: Identifiable, Equatable {
    let id = UUID()
    let name: String
    let data: Data

    static let maxSize = 200 << 20
    var ref: FileRef { FileRef(name: name, size: data.count) }
}

/// A token or a password for a message: it goes to the Mac beside the text, which keeps it and
/// gives Claude only a name for it (backend/secrets.go).
struct SecretAttachment: Identifiable, Equatable {
    let id = UUID()
    let value: String
    /// For all projects, not only the one it's sent to.
    var shared = false
}

struct UploadError: LocalizedError {
    let message: String
    var errorDescription: String? { message }
}

/// A picture to send: full size for Claude, a small preview for the chat.
struct Attachment: Identifiable, Equatable {
    let id = UUID()
    let data: Data // JPEG
    let thumb: Data
    let preview: UIImage

    var json: [String: Any] {
        ["data": data.base64EncodedString(), "media_type": "image/jpeg", "thumb": thumb.base64EncodedString()]
    }

    /// Kept from before (Outbox).
    init?(data: Data, thumb: Data) {
        guard let small = UIImage(data: data)?.scaled(maxSide: 480) else { return nil }
        (self.data, self.thumb, preview) = (data, thumb, small)
    }

    init?(image: UIImage) {
        guard let full = image.scaled(maxSide: 1568).jpegData(compressionQuality: 0.82),
              let small = image.scaled(maxSide: 240).jpegData(compressionQuality: 0.7) else { return nil }
        data = full
        thumb = small
        #if targetEnvironment(macCatalyst)
        preview = image.scaled(maxSide: 480) // shown bigger in the Mac's composer
        #else
        preview = image.scaled(maxSide: 240)
        #endif
    }
}

extension UIImage {
    func scaled(maxSide: CGFloat) -> UIImage {
        let scale = min(1, maxSide / max(size.width, size.height))
        let target = CGSize(width: (size.width * scale).rounded(), height: (size.height * scale).rounded())
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        return UIGraphicsImageRenderer(size: target, format: format).image { _ in draw(in: CGRect(origin: .zero, size: target)) }
    }
}

/// Uploads a file for a message: the Mac hands out where and a token, the relay gets only
/// ciphertext. Returns the message's reference to it, with the key.
@MainActor enum Upload {
    typealias Ask = (_ path: String, _ body: [String: Any]) async throws -> Data

    static func put(_ file: FileAttachment, ask: Ask) async throws -> [String: Any] {
        // Another place the second time: the way may have changed meanwhile, home or out of it.
        do { return try await once(file, ask) } catch let e as URLError where e.code != .cancelled { return try await once(file, ask) }
    }

    private static func once(_ file: FileAttachment, _ ask: Ask) async throws -> [String: Any] {
        let d = try await ask("/api/uploads", ["size": file.data.count])
        guard let up = try JSONSerialization.jsonObject(with: d) as? [String: Any],
              let id = up["id"] as? String, let url = (up["url"] as? String).flatMap(URL.init(string:)),
              let token = up["token"] as? String else { throw UploadError(message: trc("The Mac didn't give a place to upload \(file.name)", "Мак не дал места для \(file.name)")) }
        let key = SymmetricKey(size: .bits256)
        let sealed = try ChaChaPoly.seal(file.data, using: key).combined
        var req = URLRequest(url: url, timeoutInterval: 20) // with nothing going
        req.httpMethod = "PUT"
        req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        let (body, resp) = try await URLSession.shared.upload(for: req, from: sealed)
        guard (resp as? HTTPURLResponse)?.statusCode == 200 else {
            let why = (try? JSONSerialization.jsonObject(with: body) as? [String: Any])?["error"] as? String
            throw UploadError(message: tr("Couldn't upload \(file.name)", "Не удалось загрузить \(file.name)") + (why.map { ": " + $0 } ?? ""))
        }
        return ["blob": id, "key": key.withUnsafeBytes { Data($0) }.base64EncodedString(),
                "name": file.name, "size": file.data.count]
    }
}
