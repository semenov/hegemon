import Foundation
import os

/// What the connection did lately, for Settings → Diagnostics: when something looks off on the
/// phone, this says whether the socket dropped, a request was repeated or the Mac was slow.
/// Kept in memory only, and in the unified log (subsystem ai.semenov.hegemon).
enum Log {
    struct Line: Identifiable, Sendable {
        let id: Int
        let at: Date
        let text: String
    }

    private static let logger = Logger(subsystem: "ai.semenov.hegemon", category: "connection")
    private static let state = OSAllocatedUnfairLock(initialState: (next: 0, lines: [Line]()))
    private static let limit = 300

    static func add(_ text: String) {
        logger.info("\(text, privacy: .public)")
        #if DEBUG
        probe(text)
        #endif
        state.withLock { s in
            s.lines.append(Line(id: s.next, at: .now, text: text))
            s.next += 1
            if s.lines.count > limit { s.lines.removeFirst(s.lines.count - limit) }
        }
    }

    static var lines: [Line] { state.withLock { $0.lines } }

    /// The log as text, oldest first, for copying into a bug report.
    static var text: String {
        let f = DateFormatter()
        f.dateFormat = "HH:mm:ss.SSS"
        return lines.map { f.string(from: $0.at) + "  " + $0.text }.joined(separator: "\n")
    }

    #if DEBUG
    /// Debug builds also write the log to Documents/probe.log, which the Mac can copy off the phone
    /// (`xcrun devicectl device copy from --domain-type appDataContainer --domain-identifier
    /// ai.semenov.hegemon --source Documents/probe.log --destination ...`): the phone's own log
    /// needs root to collect.
    private static let file = OSAllocatedUnfairLock<FileHandle?>(initialState: {
        #if targetEnvironment(macCatalyst)
        // Not in Documents: macOS asks before an app opens a file there, and the app hung at launch
        // until someone answered (Dec 23, installed while the user was away).
        let dir = FileManager.default.urls(for: .libraryDirectory, in: .userDomainMask)[0].appendingPathComponent("Logs")
        let url = dir.appendingPathComponent("hegemon-app.log")
        #else
        let url = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0].appendingPathComponent("probe.log")
        #endif
        if (try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize ?? 0) ?? 0 > 2_000_000 { try? FileManager.default.removeItem(at: url) }
        if !FileManager.default.fileExists(atPath: url.path) { FileManager.default.createFile(atPath: url.path, contents: nil) }
        let h = try? FileHandle(forWritingTo: url)
        _ = try? h?.seekToEnd()
        return h
    }())

    static func probe(_ text: String) {
        let f = DateFormatter()
        f.dateFormat = "HH:mm:ss.SSS"
        let line = f.string(from: .now) + "  " + text + "\n"
        file.withLock { _ = try? $0?.write(contentsOf: Data(line.utf8)) }
    }
    #else
    /// Nothing in a release. It's there so that a forgotten `#if DEBUG` around a call doesn't break its build.
    static func probe(_ text: @autoclosure () -> String) {}
    #endif
}
