import CryptoKit
import Foundation
import Network
import os

/// The WebSocket under a `RelayConnection`; tests put a pretend Mac behind it.
protocol RelaySocket: AnyObject, Sendable {
    /// Returns once it's open, if that can be known before the first message.
    func ready() async throws
    /// Queues a binary message. Called in the order the messages must arrive.
    func send(_ data: Data, completion: @escaping @Sendable (Error?) -> Void)
    /// The next binary message; throws once the socket is closed.
    func receive() async throws -> Data
    /// Completes when the other end answers a ping. May never complete on a dead connection:
    /// callers close the socket when they stop waiting.
    func ping() async throws
    /// Closes the socket; everything waiting on it throws.
    func close()
    /// The WebSocket close code, 0 while open.
    var closeCode: Int { get }
}

extension RelaySocket {
    func ready() async throws {}
}

/// The phone's side of the relay: one WebSocket per Mac, end-to-end encrypted with the Mac.
/// The protocol is described in backend/e2e.go; this mirrors it with CryptoKit.
actor RelayConnection {
    nonisolated(unsafe) private static var pool: [String: RelayConnection] = [:] // guarded by poolLock
    private static let poolLock = NSLock()

    static func shared(for mac: PairedMac) -> RelayConnection {
        poolLock.lock()
        defer { poolLock.unlock() }
        if let c = pool[mac.id] { return c }
        let c = RelayConnection(mac: mac)
        pool[mac.id] = c
        return c
    }

    #if DEBUG
    /// One of the tests' own, with a pretend computer behind it.
    static func use(_ c: RelayConnection, for macID: String) { poolLock.withLock { pool[macID] = c } }
    #endif

    static func drop(_ macID: String) {
        poolLock.lock()
        let c = pool.removeValue(forKey: macID)
        poolLock.unlock()
        if let c { Task { await c.close() } }
    }

    /// This very one, not one made since for the same computer (forgotten and tied again within seconds).
    static func drop(_ macID: String, _ c: RelayConnection) {
        poolLock.lock()
        if pool[macID] === c { pool[macID] = nil }
        poolLock.unlock()
        Task { await c.close() }
    }

    enum RelayError: LocalizedError, Equatable {
        case offline, notPaired, refused(String), protocolError(String), timeout, connectionLost, noInternet, noRelay, oldApp

        var errorDescription: String? {
            switch self {
            case .offline: tr("The computer is offline: it's asleep, or Hegemon isn't running on it.", "Компьютер не в сети: он спит, или на нём не запущен Hegemon.")
            case .notPaired: tr("This device isn't connected to the computer any more. Connect it again from the settings, with a new code.", "Это устройство больше не подключено к компьютеру. Подключите его заново в настройках, по новому коду.")
            case .refused(let why): ServerText.show(why)
            case .protocolError(let why): tr("Connection error: \(ServerText.show(why))", "Ошибка соединения: \(ServerText.show(why))")
            case .timeout: tr("The computer didn't answer in time.", "Компьютер не ответил вовремя.")
            case .connectionLost: tr("Lost the connection to the computer.", "Соединение с компьютером потеряно.")
            case .noInternet: tr("There's no internet on this device.", "На этом устройстве нет интернета.")
            case .noRelay: tr("Hegemon's server doesn't answer. Check the internet on this device, and the VPN if there is one.", "Сервер Hegemon не отвечает. Проверьте интернет на этом устройстве и VPN, если он включён.")
            case .oldApp: tr("This app is too old for the computer. ", "Приложение слишком старое для этого компьютера. ") + Update.appTitle + ". " + Update.appHow
            }
        }
    }

    /// How long things may take; tests shorten these.
    struct Timing: Sendable {
        /// Opening the WebSocket and the handshake with the Mac, together.
        var handshake: TimeInterval = 15
        /// A ping that checks whether a connection is still there.
        var ping: TimeInterval = 4
        /// A connection unused for this long is checked with a ping before the next request:
        /// iOS kills sockets in the background, and a network change leaves them dead without a word.
        var idle: TimeInterval = 12
        /// Before the second try when the relay says the Mac is offline (the Mac reconnects).
        var offlinePause: TimeInterval = 2
    }

    typealias Connector = @Sendable (URL) -> any RelaySocket

    /// Where a computer is in this network, and the socket to it; tests have their own.
    struct Near: Sendable {
        var ends: @Sendable (String) -> [NWEndpoint] = { Direct.ends($0) }
        var socket: @Sendable (NWEndpoint) -> any RelaySocket = { DirectSocket($0) }
        /// How long the computer may take to show that it's itself.
        var proof: TimeInterval = 3
    }

    private let mac: PairedMac
    private let connector: Connector
    private let near: Near
    private let timing: Timing
    private var socket: (any RelaySocket)?
    private var sendKey: SymmetricKey?
    private var recvKey: SymmetricKey?
    private var sendN: UInt64 = 0
    private var recvN: UInt64 = 0
    private var nextID = 1
    /// Which connection this is, counted from 1: what's subscribed to holds for one of them only.
    private var number = 0
    private var pending: [Int: CheckedContinuation<(Int, Data), Error>] = [:]
    private var timers: [Int: Task<Void, Never>] = [:]
    /// Agreed in the handshake: messages carry a flag byte and the Mac may compress them.
    private var deflate = false
    /// Which start of the server this is; it remembers its answers by request key until it ends, so a start, stop or
    /// rename whose answer was lost can be sent again to the same one without happening twice (backend/repeat.go). Nil from a
    /// server before Dec 25, 0.1.0 too: it said API 2, "I remember", and did it twice.
    private var run: String?
    private var lastHeard = Date.distantPast
    /// Last response per GET path, so the Mac can answer 304 instead of resending it.
    private var etags: [String: (etag: String, body: Data)] = [:]
    private var pendingPath: [Int: String] = [:]
    private var connecting: Task<Void, Error>?
    private var way = Way.relay
    /// Going over to the direct way; when that was last tried, and in which network.
    private var moving = false
    private var tried = (at: Date.distantPast, epoch: -1)
    /// This device's key while it takes itself off the computer's list.
    private var kept: Data?
    func keep(_ key: Data?) { kept = key }

    /// What the Mac pushes without being asked (chat list, snapshots, events), and connection
    /// losses, in the order they happened. One consumer.
    /// `lost`: the connection of this number.
    /// `on`: it's connected, and which way; `moved` if it went over from the other way with nothing lost, and what was subscribed to has
    /// to be asked for anew.
    enum Event: Sendable { case push(Data), lost(Int), on(Way, moved: Bool, number: Int) }
    nonisolated let events: AsyncStream<Event>
    private let eventSink: AsyncStream<Event>.Continuation

    init(mac: PairedMac, timing: Timing = Timing(), near: Near = Near(), connector: @escaping Connector = { URLSessionSocket(url: $0) }) {
        self.mac = mac
        self.near = near
        self.timing = timing
        self.connector = connector
        (events, eventSink) = AsyncStream<Event>.makeStream(bufferingPolicy: .unbounded)
    }

    var isConnected: Bool { socket != nil && sendKey != nil }

    /// The example's computer is in the app itself: from here nothing of it gets to a socket, a key or the network (Example.swift).
    private var isExample: Bool { mac.kind == .demo }

    /// Connects now if it isn't connected; the connection's number, for subscriptions (`request`, `on`).
    @discardableResult
    func connectIfNeeded() async throws -> Int {
        #if !SHARE_EXTENSION
        if isExample {
            if number == 0 {
                number = 1
                let sink = eventSink
                await ExampleComputer.shared.connect { sink.yield(.push($0)) }
                eventSink.yield(.on(.relay, moved: false, number: 1))
            }
            return number
        }
        #endif
        do { try await ensureConnected() } catch { throw Self.plain(error) }
        guard isConnected else { throw RelayError.connectionLost } // broken again by now
        return number
    }

    /// A message nobody answers by a request's number: a site's bytes (SitePipe).
    func post(_ message: Data) async throws {
        if isExample { throw RelayError.connectionLost }
        try await ensureConnected()
        guard let socket else { throw RelayError.connectionLost }
        socket.send(try seal(message)) { error in
            if error != nil { Task { await self.reset(RelayError.connectionLost, for: socket) } }
        }
    }

    // MARK: Requests

    /// Sends a request and waits for the Mac's answer. When the connection turns out to be dead
    /// (the relay's proxy reloaded, iOS killed the socket in the background, the network changed),
    /// the request goes out once more over a new one: what can't be done twice always, anything else when the Mac
    /// recognises a repeated request by its key.
    /// `on`: over the connection of this number or not at all, and never again: a subscription alone on another one, without the rest, is worth nothing.
    func request(_ method: String, _ path: String, body: Data?, timeout: TimeInterval, on only: Int? = nil) async throws -> (Int, Data) {
        #if !SHARE_EXTENSION
        if isExample { return await ExampleComputer.shared.answer(method, path, body) }
        #endif
        let key = method == "GET" ? nil : UUID().uuidString
        if let only {
            if only == number, isConnected, Date.now.timeIntervalSince(lastHeard) >= timing.idle { _ = await alive() }
            guard only == number, isConnected else { throw RelayError.connectionLost }
            do { return try await exchange(method, path, body: body, key: key, timeout: timeout) } catch {
                if case RelayError.timeout = error, only == number { _ = await alive() } // a dead one is dropped
                throw Self.plain(error)
            }
        }
        let harmless = Self.harmless(method, path, body)
        var attempt = 0
        var lost: (error: Error, run: String)? // sent once, and it isn't known whether it was done
        while true {
            attempt += 1
            do {
                try await ensureConnected()
            } catch {
                // Nothing was sent yet, so another try is always safe.
                guard attempt == 1, Self.isConnectionError(error) else { throw Self.plain(lost?.error ?? error) }
                Log.add("connect failed (\(Self.brief(error))); trying once more")
                if case RelayError.offline = error { try? await Task.sleep(for: .seconds(timing.offlinePause)) }
                continue
            }
            if let lost, lost.run != run { throw Self.plain(lost.error) } // the server was started anew and remembers nothing
            let sentTo = run
            do {
                return try await exchange(method, path, body: body, key: key, timeout: timeout)
            } catch {
                guard attempt == 1, Self.isConnectionError(error) else { throw Self.plain(error) }
                // No answer in time: the Mac may just be slow, and then asking again doesn't help.
                if case RelayError.timeout = error, await alive() { throw error }
                if !harmless {
                    guard let sentTo else { throw Self.plain(error) }
                    lost = (error, sentTo)
                }
                Log.add("\(ours: method) \(path: path) failed (\(Self.brief(error))); sending it again")
                if case RelayError.offline = error { try? await Task.sleep(for: .seconds(timing.offlinePause)) }
            }
        }
    }

    /// Whether it may be sent twice to any server: it only asks, sets something to a value, or carries a client_id, which the
    /// server looks for among what's saved.
    private static func harmless(_ method: String, _ path: String, _ body: Data?) -> Bool {
        if ["GET", "SUB", "UNSUB"].contains(method) || path.hasSuffix("/read") || ["/api/push", "/api/device"].contains(path) { return true }
        guard method == "POST", let body, let o = try? JSONSerialization.jsonObject(with: body) as? [String: Any] else { return false }
        return o["client_id"] != nil
    }

    private static func isConnectionError(_ error: Error) -> Bool {
        switch error {
        case RelayError.timeout, RelayError.offline, RelayError.connectionLost, RelayError.protocolError: true
        case is URLError: true
        default: (error as NSError).domain == NSPOSIXErrorDomain
        }
    }

    /// iOS's own wording ("Software caused connection abort") means nothing to the user.
    static func plain(_ error: Error) -> Error {
        if let e = error as? URLError {
            switch e.code {
            case .notConnectedToInternet, .dataNotAllowed, .internationalRoamingOff: return RelayError.noInternet
            case .cannotConnectToHost, .cannotFindHost, .dnsLookupFailed, .timedOut, .badServerResponse, .secureConnectionFailed: return RelayError.noRelay
            default: return RelayError.connectionLost
            }
        }
        return (error as NSError).domain == NSPOSIXErrorDomain ? RelayError.connectionLost : error
    }

    private static func brief(_ error: Error) -> LogWords {
        if let e = error as? RelayError {
            let which = "\(e)".prefix { $0 != "(" } // after it may be the computer's words
            return which.count == "\(e)".count ? "\(ours: String(which))" : "\(ours: String(which)) \("\(e)".dropFirst(which.count))"
        }
        let e = error as NSError
        return "\(ours: e.domain) \(e.code)"
    }

    private func exchange(_ method: String, _ path: String, body: Data?, key: String?,
                          timeout: TimeInterval) async throws -> (Int, Data) {
        guard let socket else { throw RelayError.connectionLost }
        let id = nextID
        nextID += 1
        var msg: [String: Any] = ["id": id, "method": method, "path": path]
        if let body, let json = try? JSONSerialization.jsonObject(with: body) { msg["body"] = json }
        if let key { msg["key"] = key }
        if method == "GET", let cached = etags[path] { msg["if_none_match"] = cached.etag }
        let frame = try seal(JSONSerialization.data(withJSONObject: msg))
        if method == "GET" { pendingPath[id] = path }
        timers[id] = Task { [weak self] in
            guard (try? await Task.sleep(for: .seconds(timeout))) != nil else { return }
            await self?.fail(id, RelayError.timeout)
        }
        return try await withCheckedThrowingContinuation { cont in
            pending[id] = cont
            socket.send(frame) { error in
                if let error { Task { await self.fail(id, error) } }
            }
        }
    }

    private func fail(_ id: Int, _ error: Error) {
        pendingPath.removeValue(forKey: id)
        timers.removeValue(forKey: id)?.cancel()
        pending.removeValue(forKey: id)?.resume(throwing: error)
    }

    func close() {
        socket?.close()
        reset(RelayError.connectionLost)
    }

    // MARK: Connection

    private func ensureConnected() async throws {
        if isExample { throw RelayError.connectionLost } // never by the network
        if socket != nil, sendKey != nil {
            if Date.now.timeIntervalSince(lastHeard) < timing.idle { return }
            if await alive() { return }
        }
        if let connecting { return try await connecting.value }
        let t = Task { try await connect() }
        connecting = t
        defer { connecting = nil }
        try await t.value
    }

    /// Whether the connection still answers a ping. A connection that doesn't is dropped, and
    /// whatever was waiting on it fails as "connection lost".
    private func alive() async -> Bool {
        guard let s = socket, sendKey != nil else { return false }
        do {
            try await Self.within(timing.ping, on: s) { try await s.ping() }
            if s === socket { lastHeard = .now }
            return true
        } catch {
            Log.add("connection is dead (\(Self.brief(error)))")
            s.close()
            reset(RelayError.connectionLost, for: s)
            return false
        }
    }

    private func connect() async throws {
        guard let relay = mac.relay, let macKey = mac.macKey,
              let raw = Keychain.get(mac.keyAccount) ?? kept,
              let phone = try? Curve25519.KeyAgreement.PrivateKey(rawRepresentation: raw) else {
            throw RelayError.notPaired
        }
        let started = Date.now
        do {
            let (opened, way) = try await open(relay: relay, macKey: macKey, phone: phone)
            take(opened, way, moved: false)
            Log.add("connected to \(mac.name) in \(Date.now.timeIntervalSince(started), "%.2f")s, \(ours: way.rawValue) (api \(opened.api))")
        } catch {
            Log.add("couldn't connect to \(mac.name): \(Self.brief(error))")
            throw error
        }
    }

    private func take(_ o: Opened, _ way: Way, moved: Bool) {
        socket = o.socket
        number += 1
        (sendKey, recvKey) = (o.send, o.receive)
        deflate = o.deflate
        run = o.run
        (sendN, recvN) = (o.sent, o.received)
        lastHeard = .now
        self.way = way
        Direct.went(way, mac.id)
        receiveLoop(o.socket)
        eventSink.yield(.on(way, moved: moved, number: number))
    }

    /// Both ways, the direct one a little ahead: whichever is open first, and the direct one is only once the computer has shown that it's itself. Away from home the direct one costs a moment, once for each network.
    private func open(relay: String, macKey: Data, phone: Curve25519.KeyAgreement.PrivateKey) async throws -> (Opened, Way) {
        let id = mac.id, (deadline, connector, near) = (timing.handshake, connector, near)
        let ends = near.ends(id)
        guard !ends.isEmpty else {
            return (try await Self.handshake(relay: relay, macID: id, macKey: macKey, phone: phone, pairing: nil, deadline: deadline, connector: connector), .relay)
        }
        tried = (.now, Direct.epoch)
        let (came, sink) = AsyncStream<(Way, Result<Opened, Error>)>.makeStream()
        let head = Direct.headStart(id)
        let wait = Task { _ = try? await Task.sleep(for: .seconds(head)) }
        let d = Task {
            do { sink.yield((.direct, .success(try await Self.directly(ends, macID: id, macKey: macKey, phone: phone, pairing: nil, near: near)))) } catch {
                Direct.failed(id)
                sink.yield((.direct, .failure(error)))
                wait.cancel() // the relay's turn at once
            }
        }
        let r = Task {
            await wait.value
            guard !Task.isCancelled else { return }
            do {
                sink.yield((.relay, .success(try await Self.handshake(relay: relay, macID: id, macKey: macKey, phone: phone, pairing: nil, deadline: deadline, connector: connector))))
            } catch { sink.yield((.relay, .failure(error))) }
        }
        Task { await d.value; await r.value; sink.finish() }
        var why: [Way: Error] = [:]
        for await (way, result) in came {
            switch result {
            case .success(let o):
                r.cancel()
                Task { for await (_, late) in came { if case .success(let o) = late { o.socket.close() } } } // the other one isn't needed
                return (o, way)
            case .failure(let e): why[way] = e
            }
            // The computer's own word that this device isn't on its list counts only if the relay leads nowhere either: in somebody else's network
            // anybody could say it.
            if let e = why[.relay], let d = why[.direct] { throw [RelayError.notPaired, .oldApp].contains(d as? RelayError) ? d : e }
        }
        throw why[.relay] ?? RelayError.connectionLost
    }

    /// Goes over from the relay to the direct way, if there is one now (home again, or the permission has come): opened beside the connection there is, and
    /// taken in a moment when nothing waits for an answer. The other way round it's a connection that broke, and `connect`.
    func tryDirect(soon: Bool = false) async {
        guard way == .relay, let old = socket, sendKey != nil, !moving else { return }
        let ends = near.ends(mac.id), epoch = Direct.epoch
        guard !ends.isEmpty, soon || epoch != tried.epoch || Date.now.timeIntervalSince(tried.at) > 60,
              let macKey = mac.macKey, let raw = Keychain.get(mac.keyAccount) ?? kept,
              let phone = try? Curve25519.KeyAgreement.PrivateKey(rawRepresentation: raw) else { return }
        moving = true
        defer { moving = false }
        tried = (.now, epoch)
        guard let o = try? await Self.directly(ends, macID: mac.id, macKey: macKey, phone: phone, pairing: nil, near: near) else { return Direct.failed(mac.id) }
        for _ in 0..<100 where socket === old && !pending.isEmpty { try? await Task.sleep(for: .seconds(0.1)) }
        guard socket === old, pending.isEmpty else {
            tried.at = .distantPast // another time
            return o.socket.close()
        }
        Log.add("going over to the direct way")
        take(o, .direct, moved: true)
        old.close()
    }

    private func receiveLoop(_ s: any RelaySocket) {
        Task { [weak self] in
            while true {
                do {
                    let frame = try await s.receive()
                    await self?.deliver(frame, from: s)
                } catch {
                    let err: Error = s.closeCode == 4404 ? RelayError.offline : error
                    await self?.reset(err, for: s)
                    return
                }
            }
        }
    }

    private func deliver(_ frame: Data, from s: any RelaySocket) {
        guard s === socket else { return } // an old connection
        lastHeard = .now
        let plain = sendKey == nil ? nil : try? open(frame)
        let obj = plain.flatMap { try? JSONSerialization.jsonObject(with: $0) as? [String: Any] }
        if let obj, obj["id"] == nil, obj["t"] as? String == "error", let why = obj["error"] as? String { // sealed: the Mac's own word
            Log.add("the Mac closed the connection: \(why)")
            s.close()
            reset(Self.refusal(why, code: obj["code"] as? String))
            return
        }
        if let plain, let obj, obj["id"] == nil, obj["t"] != nil {
            eventSink.yield(.push(plain))
            return
        }
        guard let obj, let id = obj["id"] as? Int else {
            // Not a response, and not sealed: an error before closing, which the relay could have written too. So it's no more than a lost
            // connection; if this device was taken off the list, the Mac says so at the next handshake.
            if let obj = try? JSONSerialization.jsonObject(with: frame) as? [String: Any],
               let why = obj["error"] as? String {
                Log.add("the connection is being closed: \(why.prefix(200))")
                s.close()
                reset(RelayError.connectionLost)
            }
            return
        }
        var status = obj["status"] as? Int ?? 500
        var body = (obj["body"]).flatMap { try? JSONSerialization.data(withJSONObject: $0, options: .fragmentsAllowed) } ?? Data()
        if let path = pendingPath.removeValue(forKey: id) {
            if status == 304, let cached = etags[path] {
                (status, body) = (200, cached.body) // unchanged: the Mac sent no body
            } else if status == 200, let etag = obj["etag"] as? String {
                etags[path] = (etag, body)
            }
        }
        timers.removeValue(forKey: id)?.cancel()
        pending.removeValue(forKey: id)?.resume(returning: (status, body))
    }

    private func reset(_ error: Error, for s: (any RelaySocket)? = nil) {
        if let s, s !== socket { return } // an old connection
        if socket != nil {
            Log.add("connection closed: \(Self.brief(error))")
            eventSink.yield(.lost(number))
        }
        socket = nil
        sendKey = nil
        recvKey = nil
        let waiting = pending
        pending = [:]
        pendingPath = [:]
        for (_, t) in timers { t.cancel() }
        timers = [:]
        for (_, c) in waiting { c.resume(throwing: error) }
    }

    // MARK: Encryption

    private func seal(_ message: Data) throws -> Data {
        guard let sendKey else { throw RelayError.connectionLost }
        let plain = deflate ? Data([0]) + message : message // requests are small: sent as is
        defer { sendN += 1 }
        return try Self.seal(plain, number: sendN, key: sendKey)
    }

    private func open(_ frame: Data) throws -> Data {
        guard let recvKey else { throw RelayError.protocolError("bad frame") }
        let plain: Data
        (plain, recvN) = try Self.open(frame, from: recvN, key: recvKey)
        return deflate ? try Self.unpack(plain) : plain
    }

    // MARK: Handshake

    struct Pairing: Sendable {
        let secret: Data
        let name: String
    }

    struct Opened: Sendable {
        let socket: any RelaySocket
        let send: SymmetricKey
        let receive: SymmetricKey
        /// Whether messages may be compressed.
        let deflate: Bool
        /// The Mac's API version; 1 for Macs that don't say.
        let api: Int
        let run: String?
        /// The numbers the next messages have, each way.
        var sent: UInt64 = 0
        var received: UInt64 = 0
    }

    /// Who said "welcome" couldn't show that it's the computer: somebody else at its address, or it went away just then.
    struct Unproven: Error {}

    /// What the computer's refusal is: by its code, and from a server before Dec 31, which gives none, by the words it always used.
    static func refusal(_ why: String, code: String?) -> RelayError {
        switch code ?? (why == "not paired" ? "not_paired" : why.hasPrefix("This app is too old") ? "app_too_old" : "") {
        case "not_paired": .notPaired
        case "app_too_old": .oldApp
        default: .refused(why)
        }
    }

    /// Runs `op`, closing the socket if it takes longer than `seconds`. Closing is what ends the
    /// wait: a WebSocket's send and receive don't stop when their task is cancelled.
    static func within<T: Sendable>(_ seconds: TimeInterval, on socket: any RelaySocket,
                                    _ op: @escaping @Sendable () async throws -> T) async throws -> T {
        // A race, not "close the socket and wait for op to fail": a ping sent just before iOS
        // suspended the app never heard back, not even after the socket was closed, and the
        // reconnect loop waited on it for good (the list said "Connecting" while the chats
        // worked; the iPhone, Dec 10). Whichever ends first answers; the other is let go.
        let waiting = OSAllocatedUnfairLock<CheckedContinuation<T, Error>?>(initialState: nil)
        @Sendable func finish(_ result: Result<T, Error>) -> Bool {
            guard let c = waiting.withLock({ c in defer { c = nil }; return c }) else { return false }
            c.resume(with: result)
            return true
        }
        var work: Task<Void, Never>?
        var watchdog: Task<Void, Never>?
        defer { work?.cancel(); watchdog?.cancel() }
        return try await withCheckedThrowingContinuation { (c: CheckedContinuation<T, Error>) in
            waiting.withLock { $0 = c }
            work = Task {
                do { _ = finish(.success(try await op())) } catch { _ = finish(.failure(error)) }
            }
            watchdog = Task {
                guard (try? await Task.sleep(for: .seconds(seconds))) != nil else { return }
                if finish(.failure(RelayError.timeout)) { socket.close() }
            }
        }
    }

    // What both sides work out for themselves: the examples in protocol/crypto.json hold them together (ProtocolTests).

    static func keys(phone: Curve25519.KeyAgreement.PrivateKey, eph: Curve25519.KeyAgreement.PrivateKey, macKey: Data, macEph: Data) throws -> (send: SymmetricKey, receive: SymmetricKey) {
        let its = try Curve25519.KeyAgreement.PublicKey(rawRepresentation: macKey), itsEph = try Curve25519.KeyAgreement.PublicKey(rawRepresentation: macEph)
        var ikm = Data()
        for s in [try phone.sharedSecretFromKeyAgreement(with: its), try eph.sharedSecretFromKeyAgreement(with: itsEph), try eph.sharedSecretFromKeyAgreement(with: its)] {
            s.withUnsafeBytes { ikm.append(contentsOf: $0) }
        }
        let salt = Data(SHA256.hash(data: Data("hangar-v1".utf8) + phone.publicKey.rawRepresentation + eph.publicKey.rawRepresentation + macEph))
        func key(_ info: String) -> SymmetricKey {
            HKDF<SHA256>.deriveKey(inputKeyMaterial: SymmetricKey(data: ikm), salt: salt, info: Data(info.utf8), outputByteCount: 32)
        }
        return (key("phone→mac"), key("mac→phone"))
    }

    /// Who is being tied knows the secret of the link.
    static func proof(_ secret: Data, phoneKey: Data, ephKey: Data) -> Data {
        Data(HMAC<SHA256>.authenticationCode(for: Data("hangar-pair-v1".utf8) + phoneKey + ephKey, using: SymmetricKey(data: secret)))
    }

    /// A message with its number, sealed.
    static func seal(_ plain: Data, number: UInt64, key: SymmetricKey) throws -> Data {
        var nonce = Data(count: 4)
        withUnsafeBytes(of: number.bigEndian) { nonce.append(contentsOf: $0) }
        return try ChaChaPoly.seal(plain, using: key, nonce: ChaChaPoly.Nonce(data: nonce)).combined
    }

    /// A message opened, and the least number the next one may have.
    static func open(_ frame: Data, from least: UInt64, key: SymmetricKey) throws -> (Data, UInt64) {
        guard frame.count >= 28 else { throw RelayError.protocolError("bad frame") }
        let n = frame[frame.startIndex + 4 ..< frame.startIndex + 12].reduce(UInt64(0)) { $0 << 8 | UInt64($1) }
        guard n >= least, n < .max else { throw RelayError.protocolError("replayed frame") }
        return (try ChaChaPoly.open(ChaChaPoly.SealedBox(combined: frame), using: key), n + 1)
    }

    /// What's in a message on a connection that agreed to "deflate". Flag byte: 0 = as is, 1 = raw DEFLATE (what the Compression framework calls zlib).
    static func unpack(_ plain: Data) throws -> Data {
        guard let flag = plain.first else { throw RelayError.protocolError("empty message") }
        let rest = Data(plain.dropFirst())
        switch flag {
        case 0: return rest
        case 1: return try (rest as NSData).decompressed(using: .zlib) as Data
        default: throw RelayError.protocolError("unknown message encoding")
        }
    }

    /// Opens a WebSocket to the relay and runs the handshake; with `pairing`, it pairs first.
    static func handshake(relay: String, macID: String, macKey: Data, phone: Curve25519.KeyAgreement.PrivateKey,
                          pairing: Pairing?, deadline: TimeInterval = 15,
                          connector: Connector = { URLSessionSocket(url: $0) }) async throws -> Opened {
        guard let url = URL(string: relay.trimmingCharacters(in: CharacterSet(charactersIn: "/")) + "/v1/phone?id=" + macID) else {
            throw RelayError.protocolError("bad relay address")
        }
        return try await shake(connector(url), macID: macID, macKey: macKey, phone: phone, pairing: pairing, deadline: deadline)
    }

    /// The same straight to the computer, at the first of these addresses where it is. One of them may be another device's by now, so it counts only
    /// once the computer has shown that it's itself (`proven`).
    static func directly(_ ends: [NWEndpoint], macID: String, macKey: Data, phone: Curve25519.KeyAgreement.PrivateKey,
                         pairing: Pairing?, patience: TimeInterval = 4, near: Near = Near()) async throws -> Opened {
        let sockets = ends.map(near.socket)
        let (came, sink) = AsyncStream<(any RelaySocket)?>.makeStream()
        for s in sockets { Task { sink.yield((try? await s.ready()) == nil ? nil : s) } }
        let limit = Task { if (try? await Task.sleep(for: .seconds(patience))) != nil { sink.finish() } }
        var won: (any RelaySocket)?, why: Error = RelayError.connectionLost, left = sockets.count
        defer { limit.cancel(); for s in sockets where s !== won { s.close() } }
        for await s in came {
            // One after another: a code is good for one handshake.
            if let s {
                do {
                    let o = try await proven(shake(s, macID: macID, macKey: macKey, phone: phone, pairing: pairing, deadline: 5, direct: true), within: near.proof)
                    won = s
                    return o
                } catch { if !(why is Unproven) { why = error } } // what the next one says doesn't undo it (`tie`)
            }
            left -= 1
            if left == 0 { break }
        }
        throw why
    }

    /// The welcome comes in the open, so anybody at the computer's address can say it, and then answer pings for ever. The first sealed answer can't
    /// be made without the computer's key.
    private static func proven(_ o: Opened, within patience: TimeInterval) async throws -> Opened {
        do {
            let ask = Data(#"{"id":0,"method":"GET","path":"/api/version"}"#.utf8)
            let frame = try seal(o.deflate ? Data([0]) + ask : ask, number: o.sent, key: o.send)
            let answer = try await within(patience, on: o.socket) {
                try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
                    o.socket.send(frame) { error in
                        if let error { c.resume(throwing: error) } else { c.resume() }
                    }
                }
                return try await o.socket.receive()
            }
            var o = o
            var plain: Data
            (plain, o.received) = try open(answer, from: o.received, key: o.receive)
            o.sent += 1
            if o.deflate { plain = try unpack(plain) }
            if let obj = try? JSONSerialization.jsonObject(with: plain) as? [String: Any], obj["id"] == nil, let why = obj["error"] as? String {
                o.socket.close()
                throw refusal(why, code: obj["code"] as? String) // its own word, sealed
            }
            return o
        } catch let e as RelayError where [.notPaired, .oldApp].contains(e) {
            throw e
        } catch {
            Log.add("not the computer at its address, or it doesn't answer (\(brief(error)))")
            o.socket.close()
            throw Unproven()
        }
    }

    private static func shake(_ socket: any RelaySocket, macID: String, macKey: Data, phone: Curve25519.KeyAgreement.PrivateKey,
                              pairing: Pairing?, deadline: TimeInterval, direct: Bool = false) async throws -> Opened {
        let eph = Curve25519.KeyAgreement.PrivateKey()
        let phoneKey = phone.publicKey.rawRepresentation, ephKey = eph.publicKey.rawRepresentation
        var hello: [String: Any] = ["t": "hello", "key": phoneKey.base64EncodedString(), "eph": ephKey.base64EncodedString(),
                                    "compress": ["deflate"], "client": AppVersion.client, "app": AppVersion.number, "api": AppVersion.api]
        if direct { // that it knows whom it wants, without the ID itself for whoever listens (directSign)
            var h = SHA256()
            h.update(data: Data("hegemon-direct-v1".utf8))
            h.update(data: Data(macID.utf8))
            h.update(data: ephKey)
            hello["to"] = Data(Data(h.finalize()).prefix(16)).base64EncodedString()
        }
        if let pairing {
            hello["t"] = "pair"
            hello["name"] = pairing.name
            hello["kind"] = Device.kind
            hello["proof"] = proof(pairing.secret, phoneKey: phoneKey, ephKey: ephKey).base64EncodedString()
        }
        do {
            let helloData = try JSONSerialization.data(withJSONObject: hello)
            let data = try await within(deadline, on: socket) {
                try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
                    socket.send(helloData) { error in
                        if let error { c.resume(throwing: error) } else { c.resume() }
                    }
                }
                return try await socket.receive()
            }
            guard let obj = try JSONSerialization.jsonObject(with: data) as? [String: Any] else {
                throw RelayError.protocolError("unexpected reply")
            }
            if let why = obj["error"] as? String {
                throw refusal(why, code: obj["code"] as? String)
            }
            guard obj["t"] as? String == "welcome", let e = (obj["eph"] as? String).flatMap({ Data(base64Encoded: $0) }) else {
                throw RelayError.protocolError("unexpected reply")
            }
            let keys = try keys(phone: phone, eph: eph, macKey: macKey, macEph: e)
            return Opened(socket: socket, send: keys.send, receive: keys.receive,
                          deflate: obj["compress"] as? String == "deflate", api: obj["api"] as? Int ?? 1, run: obj["run"] as? String)
        } catch {
            let code = socket.closeCode
            socket.close()
            if code == 4404 { throw RelayError.offline }
            throw error
        }
    }

    /// The computer has taken this device by the link's code. In the same network without the relay, so without the internet too.
    static func tie(_ link: PairLink, phone: Curve25519.KeyAgreement.PrivateKey, name: String, ends: [NWEndpoint], near: Near = Near(),
                    connector: Connector = { URLSessionSocket(url: $0) }) async throws -> Opened {
        let pairing = Pairing(secret: link.secret, name: name)
        var unproven = false
        if !ends.isEmpty {
            do {
                let o = try await directly(ends, macID: link.macID, macKey: link.macKey, phone: phone, pairing: pairing, near: near)
                Log.add("tied directly")
                return o
            } catch { unproven = error is Unproven }
        }
        Log.add("tying through the relay, \(ends.count) direct addresses tried")
        func relay(_ p: Pairing?) async throws -> Opened {
            try await handshake(relay: link.relay, macID: link.macID, macKey: link.macKey, phone: phone, pairing: p, connector: connector)
        }
        do { return try await relay(pairing) } catch {
            // The code is good for once. If that was the computer after all and only its answer got lost, this device is on its list already.
            guard unproven, case RelayError.refused = error, let o = try? await relay(nil) else { throw error }
            return o
        }
    }

    /// Pairs with the Mac from a `hegemon pair` link and saves it. Tied to it before: with the same key, so that it's the same device there.
    static func pair(_ link: PairLink, phoneName: String) async throws -> PairedMac {
        let had = Keychain.get("phone-key." + link.macID).flatMap { try? Curve25519.KeyAgreement.PrivateKey(rawRepresentation: $0) }
        let phone = had ?? Curve25519.KeyAgreement.PrivateKey()
        do {
            try await tie(link, phone: phone, name: phoneName, ends: link.direct.map { Direct.ends(link.macID, $0) } ?? []).socket.close()
        } catch { throw plain(error) }
        let mac = link.mac
        guard Keychain.set(phone.rawRepresentation, for: mac.keyAccount) else {
            throw RelayError.refused(tr("Couldn't save this phone's key in the keychain.", "Не удалось сохранить ключ телефона в связке ключей."))
        }
        drop(mac.id)
        Direct.learn(link.direct, of: mac.id)
        Macs.add(mac)
        Log.add("paired with \(mac.name)")
        return mac
    }
}

/// What the app runs on, for the computer's list of devices.
enum Device {
    static var kind: String {
        #if targetEnvironment(macCatalyst)
        "mac"
        #else
        ProcessInfo.processInfo.environment["SIMULATOR_MODEL_IDENTIFIER"]?.hasPrefix("iPad") ?? machine.hasPrefix("iPad") ? "ipad" : "iphone"
        #endif
    }

    /// "iPhone17,1"; UIDevice says it only on the main thread.
    static var machine: String {
        var u = utsname()
        uname(&u)
        return withUnsafeBytes(of: &u.machine) { String(decoding: $0.prefix { $0 != 0 }, as: UTF8.self) }
    }
}

/// A real WebSocket to the relay.
final class URLSessionSocket: RelaySocket {
    private let task: URLSessionWebSocketTask

    init(url: URL) {
        task = URLSession.shared.webSocketTask(with: url)
        task.maximumMessageSize = 16 << 20
        task.resume()
    }

    func send(_ data: Data, completion: @escaping @Sendable (Error?) -> Void) {
        task.send(.data(data), completionHandler: completion)
    }

    func receive() async throws -> Data {
        while true {
            if case .data(let data) = try await task.receive() { return data }
        }
    }

    func ping() async throws {
        // The handler runs once per ping, but nothing promises that for a socket that is closed
        // meanwhile; a continuation must be resumed exactly once.
        let done = OSAllocatedUnfairLock(initialState: false)
        try await withCheckedThrowingContinuation { (c: CheckedContinuation<Void, Error>) in
            task.sendPing { error in
                guard done.withLock({ was in defer { was = true }; return !was }) else { return }
                if let error { c.resume(throwing: error) } else { c.resume() }
            }
        }
    }

    func close() { task.cancel(with: .goingAway, reason: nil) }

    var closeCode: Int { task.closeCode.rawValue }
}
