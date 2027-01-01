#if targetEnvironment(macCatalyst)
import Foundation

/// The server on the very Mac the app runs on: it gives the app a link by its local socket, which only this user can open, so
/// that there's no code to type on one and the same computer.
enum ThisMac {
    /// Set by "Forget this Mac": it isn't tied again by itself then.
    static var forgotten: Bool {
        get { Macs.defaults.bool(forKey: "forgotThisMac") }
        set { Macs.defaults.set(newValue, forKey: "forgotThisMac") }
    }

    /// The ID of the server here, once it was met: with several computers, forgetting another one isn't about this Mac.
    static var id: String? {
        get { Macs.defaults.string(forKey: "thisMacID") }
        set { Macs.defaults.set(newValue, forKey: "thisMacID") }
    }

    /// Asked once, by an app tied before it kept the ID.
    static func learn() { if id == nil { Task { _ = await link() } } }

    private static var path: String {
        #if DEBUG
        if let p = Macs.defaults.string(forKey: "localSocket") { return p } // -localSocket <path>: a scratch server's
        #endif
        return OldName.place(NSHomeDirectory() + "/Library/Application Support/lunokod") + "/local.sock"
    }

    static func link() async -> PairLink? {
        let path = path
        let l = await Task.detached { ask(path) }.value
        if let l, l.macID != id { id = l.macID }
        return l
    }

    private static func ask(_ path: String) -> PairLink? {
        let s = socket(AF_UNIX, SOCK_STREAM, 0)
        guard s >= 0 else { return nil }
        defer { close(s) }
        var one: Int32 = 1, wait = timeval(tv_sec: 5, tv_usec: 0)
        setsockopt(s, SOL_SOCKET, SO_NOSIGPIPE, &one, socklen_t(MemoryLayout<Int32>.size))
        setsockopt(s, SOL_SOCKET, SO_RCVTIMEO, &wait, socklen_t(MemoryLayout<timeval>.size))
        var to = sockaddr_un()
        to.sun_family = sa_family_t(AF_UNIX)
        guard path.utf8.count < MemoryLayout.size(ofValue: to.sun_path) else { return nil }
        withUnsafeMutableBytes(of: &to.sun_path) { $0.copyBytes(from: path.utf8) }
        let connected = withUnsafePointer(to: &to) {
            $0.withMemoryRebound(to: sockaddr.self, capacity: 1) { connect(s, $0, socklen_t(MemoryLayout<sockaddr_un>.size)) }
        }
        let ask = Array(#"{"cmd":"pair"}"#.utf8)
        guard connected == 0, write(s, ask, ask.count) == ask.count else { return nil }
        var answer = Data(), piece = [UInt8](repeating: 0, count: 4096)
        while answer.count < 65536 {
            let n = read(s, &piece, piece.count)
            guard n > 0 else { break }
            answer.append(contentsOf: piece[0..<n])
        }
        // A server from before answers with an error: then it's a code, as elsewhere.
        return ((try? JSONSerialization.jsonObject(with: answer) as? [String: String])?["out"]).flatMap { PairLink($0) }
    }
}
#endif
