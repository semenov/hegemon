import Foundation
import Network

/// The way of a site on the computer to the web view (docs/site.md): a SOCKS5 proxy on this device's own loopback, for that web view alone (it has a
/// password, other apps can reach the port too). Each connection the page makes goes as a stream of messages through a sealed connection to the
/// computer, the app's ordinary kind but one of its own, so that a big file doesn't hold up the chats. So the page has its real address,
/// `localhost:5173`, and the computer looks at every port it asks for (backend/site.go).
final class SitePipe: @unchecked Sendable {
    /// What the page may be: a port of the chat's project, or the project's files.
    enum Source: Equatable, Sendable {
        case port(chat: String)
        case page(chat: String?, project: String?, page: String, copy: Int?)
    }

    private final class Stream {
        let id: Int, port: Int
        /// Where the bytes go: a connection of the web view's, or `gives`, for a page asked for without the proxy (nil: the end).
        let nw: NWConnection?, gives: ((Data?) -> Void)?
        var out = 0 // on its way to the computer
        var reading = false, over = false, last = false
        var coming = 0 // from the computer, not yet with the web view
        init(id: Int, port: Int, nw: NWConnection?, gives: ((Data?) -> Void)? = nil) { (self.id, self.port, self.nw, self.gives) = (id, port, nw, gives) }
    }

    private static let window = 256 << 10, piece = 32 << 10

    private let source: Source
    private let conn: RelayConnection
    private let q = DispatchQueue(label: "ai.semenov.hegemon.site")
    private let user = UUID().uuidString, password = UUID().uuidString
    private var listener: NWListener?
    private var streams: [Int: Stream] = [:]
    private var next = 1
    private var told: Set<String> = [] // steps in the log, each once: only on q
    private let outbox: AsyncStream<(Int, Data)>.Continuation
    private var tasks: [Task<Void, Never>] = []
    /// Why a port didn't open last: "stopped", "refused", "lost". Told on the main thread.
    var onRefused: (@MainActor (Int, String) -> Void)?

    init(mac: PairedMac, source: Source) {
        self.source = source
        conn = RelayConnection(mac: mac)
        let (mail, box) = AsyncStream<(Int, Data)>.makeStream()
        outbox = box
        // One after another: a stream's bytes have to stay in their order.
        tasks.append(Task { [conn, weak self] in
            for await (id, message) in mail {
                do { try await conn.post(message) } catch { self?.lost(id) }
            }
        })
        tasks.append(Task { [conn, weak self] in
            for await e in conn.events {
                switch e {
                case .push(let data): self?.take(data)
                case .lost: self?.lost(nil)
                case .on: break
                }
            }
        })
    }

    /// Listens anew, on another port, and gives the proxy for the web view. Again after the background: iOS takes the socket away there.
    func open() async throws -> ProxyConfiguration {
        let p = NWParameters.tcp
        p.requiredLocalEndpoint = .hostPort(host: "127.0.0.1", port: .any)
        let l = try NWListener(using: p)
        l.newConnectionHandler = { [weak self] nw in self?.greet(nw) }
        let port: NWEndpoint.Port = try await withCheckedThrowingContinuation { c in
            nonisolated(unsafe) var waiting: CheckedContinuation<NWEndpoint.Port, Error>? = c // only on q
            l.stateUpdateHandler = { [weak l] s in
                switch s {
                case .ready: if let p = l?.port { waiting?.resume(returning: p); waiting = nil }
                case .failed(let e): waiting?.resume(throwing: e); waiting = nil
                case .cancelled: waiting?.resume(throwing: CancellationError()); waiting = nil
                default: break
                }
            }
            l.start(queue: q)
        }
        Log.add("site: the proxy listens on \(Int(port.rawValue))")
        q.async { self.listener?.cancel(); self.listener = l }
        var proxy = ProxyConfiguration(socksv5Proxy: .hostPort(host: "127.0.0.1", port: port))
        proxy.applyCredential(username: user, password: password)
        proxy.matchDomains = ["localhost"] // all else goes straight to the internet, as in any browser
        return proxy
    }

    func close() {
        for t in tasks { t.cancel() }
        outbox.finish()
        q.async {
            self.listener?.cancel()
            self.listener = nil
            for s in Array(self.streams.values) { self.finish(s) }
        }
        Task { [conn] in await conn.close() }
    }

    /// How far a page got: when it doesn't open, this says where it stopped.
    private func step(_ words: LogWords) {
        if told.insert(words.all).inserted { Log.add("site: \(words)") }
    }

    // MARK: Without the proxy

    /// Asks for a file of the project's pages by itself, for `SitePlain`. `gives` is called on the pipe's queue: the answer as it comes from the
    /// computer, head and all, then nil. Returns what stops it.
    func get(_ request: Data, _ gives: @escaping @Sendable (Data?) -> Void) -> @Sendable () -> Void {
        let id = q.sync { () -> Int in
            let s = Stream(id: next, port: 80, nw: nil, gives: gives)
            next += 1
            streams[s.id] = s
            post(s.id, ["open": target(80)])
            post(s.id, ["d": request.base64EncodedString()])
            return s.id
        }
        return { [weak self] in
            self?.q.async {
                guard let self, let s = self.streams[id] else { return }
                self.post(id, ["end": true])
                self.finish(s)
            }
        }
    }

    private func target(_ port: Int) -> [String: Any] {
        var to: [String: Any] = ["port": port]
        switch source {
        case .port(let chat): to["chat"] = chat
        case .page(let chat, let project, let page, let copy):
            if port == 80 { (to["page"], to["copy"], to["project"], to["port"]) = (page, copy, project, nil) }
            to["chat"] = chat
        }
        return to
    }

    // MARK: The web view's side

    private func greet(_ nw: NWConnection) {
        step("the web view came to the proxy")
        nw.start(queue: q)
        read(nw, 2) { [self] head in
            guard head[0] == 5 else { return nw.cancel() }
            read(nw, Int(head[1])) { [self] ways in
                guard ways.contains(2) else { return answer(nw, [5, 0xFF], close: true) }
                answer(nw, [5, 2])
                read(nw, 2) { [self] a in
                    read(nw, Int(a[1]) + 1) { [self] name in
                        read(nw, Int(name[name.count - 1])) { [self] word in
                            guard name.dropLast().elementsEqual(user.utf8), word.elementsEqual(password.utf8) else { return answer(nw, [1, 1], close: true) }
                            answer(nw, [1, 0])
                            asked(nw)
                        }
                    }
                }
            }
        }
    }

    private func asked(_ nw: NWConnection) {
        read(nw, 5) { [self] h in
            guard h[1] == 1, h[3] == 3 else { return answer(nw, [5, 8, 0, 1, 0, 0, 0, 0, 0, 0], close: true) } // a name, never an address
            read(nw, Int(h[4]) + 2) { [self] rest in
                let host = String(decoding: rest.dropLast(2), as: UTF8.self).lowercased()
                let port = Int(rest[rest.count - 2]) << 8 | Int(rest[rest.count - 1])
                step("asked for port \(port), ours \(SiteLink.isOurs(host))")
                guard SiteLink.isOurs(host) else { return answer(nw, [5, 2, 0, 1, 0, 0, 0, 0, 0, 0], close: true) }
                // Said to be open at once: waiting for the computer would cost a way there and back for each connection.
                answer(nw, [5, 0, 0, 1, 0, 0, 0, 0, 0, 0])
                let s = Stream(id: next, port: port, nw: nw)
                next += 1
                streams[s.id] = s
                post(s.id, ["open": target(port)])
                more(s)
            }
        }
    }

    private func read(_ nw: NWConnection, _ n: Int, _ then: @escaping ([UInt8]) -> Void) {
        guard n > 0 else { return then([]) }
        nw.receive(minimumIncompleteLength: n, maximumLength: n) { d, _, _, _ in
            guard let d, d.count == n else { return nw.cancel() }
            then([UInt8](d))
        }
    }

    private func answer(_ nw: NWConnection, _ bytes: [UInt8], close: Bool = false) {
        nw.send(content: Data(bytes), completion: .contentProcessed { _ in if close { nw.cancel() } })
    }

    /// Reads on as long as the computer keeps up.
    private func more(_ s: Stream) {
        guard let nw = s.nw, !s.reading, !s.over, s.out + Self.piece <= Self.window else { return }
        s.reading = true
        nw.receive(minimumIncompleteLength: 1, maximumLength: Self.piece) { [self] d, _, end, error in
            s.reading = false
            guard !s.over else { return }
            if let d, !d.isEmpty {
                s.out += d.count
                post(s.id, ["d": d.base64EncodedString()])
            }
            if end || error != nil {
                post(s.id, ["end": true])
                finish(s)
            } else { more(s) }
        }
    }

    private func finish(_ s: Stream) {
        s.over = true
        streams[s.id] = nil
        s.nw?.cancel()
        s.gives?(nil)
    }

    // MARK: The computer's side

    private func post(_ id: Int, _ what: [String: Any]) {
        var m = what
        m["tun"] = id
        if let data = try? JSONSerialization.data(withJSONObject: m) { outbox.yield((id, data)) }
    }

    private func take(_ data: Data) {
        guard let m = try? JSONSerialization.jsonObject(with: data) as? [String: Any], m["t"] as? String == "tun", let id = m["tun"] as? Int else { return }
        var bytes = (m["d"] as? String).flatMap { Data(base64Encoded: $0) }
        if let z = (m["z"] as? String).flatMap({ Data(base64Encoded: $0) }) { bytes = try? (z as NSData).decompressed(using: .zlib) as Data }
        let got = m["got"] as? Int ?? 0, end = m["end"] as? Bool == true, why = m["why"] as? String
        q.async { [self] in
            guard let s = streams[id] else { return }
            if got > 0 {
                s.out = max(0, s.out - got)
                more(s)
            }
            if let bytes, !bytes.isEmpty {
                step("the computer answers")
                if let gives = s.gives {
                    gives(bytes)
                    post(id, ["got": bytes.count])
                } else if let nw = s.nw {
                    s.coming += 1
                    // Acknowledged once the web view has it: a page that takes its time holds the computer back.
                    nw.send(content: bytes, completion: .contentProcessed { [self] e in
                        s.coming -= 1
                        guard !s.over else { return }
                        if e == nil { post(id, ["got": bytes.count]) } else { finish(s); post(id, ["end": true]) }
                        if s.last, s.coming == 0 { bye(s) }
                    })
                }
            }
            if end {
                if let why { step("ended, \(ours: ["stopped", "refused"].contains(why) ? why : "?")"); tell(s.port, why) }
                s.last = true
                if s.coming == 0 { bye(s) }
            }
        }
    }

    /// The end as a server says it, after all that came before.
    private func bye(_ s: Stream) {
        guard let nw = s.nw else { return finish(s) }
        s.over = true
        streams[s.id] = nil
        nw.send(content: nil, contentContext: .finalMessage, isComplete: true, completion: .contentProcessed { [q] _ in
            q.asyncAfter(deadline: .now() + 2) { nw.cancel() }
        })
    }

    private func tell(_ port: Int, _ why: String) {
        let on = onRefused
        Task { @MainActor in on?(port, why) }
    }

    /// The connection to the computer broke, or wasn't made: one stream, or all.
    private func lost(_ id: Int?) {
        q.async { [self] in
            for s in id.map({ [streams[$0]].compactMap { $0 } }) ?? Array(streams.values) {
                tell(s.port, "lost")
                finish(s)
            }
        }
    }
}
