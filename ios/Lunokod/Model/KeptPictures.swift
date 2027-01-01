import CryptoKit
import Foundation

/// Messages' pictures as the chat shows them (800 px, some 60 KB), kept on the device, so that each comes from the computer once. In Caches: no backup
/// has them, iOS may empty it, and then they come again. A folder for each computer, which goes with it; over the limit those put there first go.
struct KeptPictures: Sendable {
    static let here = KeptPictures(home: URL.cachesDirectory.appendingPathComponent("pictures"), limit: 60 << 20)
    let home: URL
    let limit: Int

    private func folder(_ computer: String) -> URL { home.appendingPathComponent(Self.name(computer)) }
    private func file(_ key: String, _ computer: String) -> URL { folder(computer).appendingPathComponent(Self.name(key)) }
    private static func name(_ s: String) -> String { SHA256.hash(data: Data(s.utf8)).prefix(16).map { String(format: "%02x", $0) }.joined() }

    func get(_ key: String, of computer: String) -> Data? { try? Data(contentsOf: file(key, computer)) }

    func put(_ data: Data, _ key: String, of computer: String) {
        try? FileManager.default.createDirectory(at: folder(computer), withIntermediateDirectories: true)
        try? data.write(to: file(key, computer), options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
        trim(folder(computer))
    }

    func forget(_ computer: String) { try? FileManager.default.removeItem(at: folder(computer)) }

    private func trim(_ dir: URL) {
        let keys: Set<URLResourceKey> = [.fileSizeKey, .contentModificationDateKey]
        let all = ((try? FileManager.default.contentsOfDirectory(at: dir, includingPropertiesForKeys: Array(keys))) ?? []).map { u in
            let v = try? u.resourceValues(forKeys: keys)
            return (url: u, size: v?.fileSize ?? 0, at: v?.contentModificationDate ?? .distantPast)
        }
        var sum = all.reduce(0) { $0 + $1.size }
        guard sum > limit else { return }
        for f in all.sorted(by: { $0.at < $1.at }) where sum > limit {
            try? FileManager.default.removeItem(at: f.url)
            sum -= f.size
        }
    }
}
