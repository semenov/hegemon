import Foundation
import os

/// What the connection did lately: when something looks off on the phone, this says whether the socket dropped, a request was
/// repeated or the Mac was slow. Kept in memory only, and in the unified log (subsystem ai.semenov.hegemon). It goes with a report of
/// a problem (ProblemReport.swift), so each line is kept in two ways, the second without anything of the person's: `LogWords`.
enum Log {
    struct Line: Identifiable, Sendable {
        let id: Int
        let at: Date
        let text: String
        /// As it can be given to somebody.
        let clean: String
    }

    private static let logger = Logger(subsystem: "ai.semenov.hegemon", category: "connection")
    private static let state = OSAllocatedUnfairLock(initialState: (next: 0, lines: [Line]()))
    private static let limit = 300

    static func add(_ words: LogWords) {
        let text = words.all
        logger.info("\(text, privacy: .public)")
        #if DEBUG
        probe(text)
        #endif
        state.withLock { s in
            s.lines.append(Line(id: s.next, at: .now, text: text, clean: words.clean))
            s.next += 1
            if s.lines.count > limit { s.lines.removeFirst(s.lines.count - limit) }
        }
    }

    static var lines: [Line] { state.withLock { $0.lines } }

    /// The log for somebody else, oldest first.
    static var clean: String {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.dateFormat = "MM-dd HH:mm:ss.SSS"
        return lines.map { f.string(from: $0.at) + "  " + $0.clean.replacingOccurrences(of: "\n", with: " ") }.joined(separator: "\n")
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

    private static let today = OSAllocatedUnfairLock(initialState: "")

    static func probe(_ text: String) {
        let f = DateFormatter()
        f.dateFormat = "HH:mm:ss.SSS"
        let now = Date.now, line = f.string(from: now) + "  " + text + "\n"
        f.dateFormat = "yyyy-MM-dd"
        let day = f.string(from: now)
        let new = today.withLock { t in defer { t = day }; return t != day }
        file.withLock { _ = try? $0?.write(contentsOf: Data(((new ? "day: \(day)\n" : "") + line).utf8)) }
    }
    #else
    /// Nothing in a release. It's there so that a forgotten `#if DEBUG` around a call doesn't break its build.
    static func probe(_ text: @autoclosure () -> String) {}
    #endif
}

/// A line of the log. What's written out in the source is ours and may be shown to anybody; what's put in with `\(…)` may be a name, a path or
/// somebody's words, so in the clean line it's "…". Shown there too: numbers, yes and no, an error's domain and code, and what's said to be ours: `\(ours: …)`,
/// only for words of this source. (The server's log is cleaned by the same rule, backend/sharelog.go.)
struct LogWords: ExpressibleByStringInterpolation, Sendable {
    let all: String, clean: String
    static let hidden = "…"

    init(stringLiteral s: String) { all = s; clean = s }
    init(stringInterpolation i: StringInterpolation) { all = i.all; clean = i.clean }

    struct StringInterpolation: StringInterpolationProtocol {
        fileprivate var all = "", clean = ""
        init(literalCapacity: Int, interpolationCount: Int) {}
        private mutating func put(_ s: String, _ c: String) { all += s; clean += c }

        mutating func appendLiteral(_ s: String) { put(s, s) }
        mutating func appendInterpolation<T>(_ v: T) { put("\(v)", LogWords.hidden) }
        mutating func appendInterpolation<N: BinaryInteger>(_ n: N) { put("\(n)", "\(n)") }
        mutating func appendInterpolation(_ d: Double, _ format: String) { let s = String(format: format, d); put(s, s) }
        mutating func appendInterpolation(ours s: String) { put(s, s) }
        mutating func appendInterpolation(_ w: LogWords) { put(w.all, w.clean) }
        /// A chat's ID: random, and by it the lines are found in the computer's log.
        mutating func appendInterpolation(id: String) { let s = String(id.prefix(8)); put(s, s.allSatisfy(\.isHexDigit) ? s : LogWords.hidden) }
        mutating func appendInterpolation(_ e: any Error) {
            let n = e as NSError
            put("\(e)", "\(n.domain) \(n.code)")
        }
        /// A request's: what it asks for, without the names and IDs after that.
        mutating func appendInterpolation(path: String) {
            let parts = path.split(separator: "?")[0].split(separator: "/")
            let known = parts.first == "api" && parts.count > 1 && parts[1].allSatisfy { $0.isASCII && $0.isLowercase }
            put(path, known ? "/api/" + parts[1] + (parts.count > 2 ? "/" + LogWords.hidden : "") : LogWords.hidden)
        }
    }
}
