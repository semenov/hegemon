import CryptoKit
import Observation
import UIKit

/// The speech model on this iPhone, iPad or Mac: asked for at the first dictation, loaded once from the relay in the background, kept in
/// Application Support, which installing a new version over the old one leaves alone; docs/dictation.md, On the device.
@MainActor @Observable
final class VoiceModel {
    static let shared = VoiceModel()

    enum State: Equatable {
        case absent
        case loading
        case checking         // put together, its checksum
        case preparing        // into memory for the first time
        case ready            // on the disk; `Recognizer` takes it into memory when it's needed
        case failed(String)
    }
    private(set) var state = State.absent
    /// Bytes here, of `Self.size`.
    private(set) var done: Int64 = 0
    /// Bytes a second, lately.
    private(set) var speed = 0.0
    /// When the last ones came: nothing for a while is a lost network, and iOS goes on by itself once it's back.
    private(set) var lastByte = Date.distantPast

    var ready: Bool { state == .ready }
    var going: Bool { [.loading, .checking, .preparing].contains(state) }
    var progress: Double { min(1, Double(done) / Double(Self.size)) }

    // MARK: What it's made of

    struct File { let name: String, size: Int64, sha: String }
    /// Never changed: another model has another name, here and in the relay's folder.
    nonisolated static let version = "gigaam-v4-rnnt-640-fp16"
    nonisolated static let files = [
        File(name: "step.mlmodelc/weights/weight.bin", size: 475_674_176, sha: "e4d9aef4de420b671f7f1c3f2a0133ac80bc65de9bc77e1986cbbc33f25e3b73"),
        File(name: "aux.bin", size: 6_774_408, sha: "675e84591def113a25e38e5ed4e05e9140b11a3bc7bddea66c8319538cd9b975"),
        File(name: "step.mlmodelc/model.mil", size: 702_339, sha: "a76a23fdfef3fc908350e3730c92b5ca01ca1075850317130d3342b2f9208ce4"),
        File(name: "step.mlmodelc/metadata.json", size: 8629, sha: "04a6036589f9d70b7bbd8c242281650daa17ae1159d3ef5902c2b7b4d54ca146"),
        File(name: "step.mlmodelc/coremldata.bin", size: 884, sha: "db62a35034f20df474138b63f2b0a2904ecbf16749d842e760d66c7c85ac738b"),
        File(name: "step.mlmodelc/analytics/coremldata.bin", size: 243, sha: "e853759dc78e8848fff06ab9d38f2aee4bdfce2fbcfb74af59c9314d5d9c8144"),
        File(name: "vocab.json", size: 9086, sha: "5f8d12349d51dadb0dc3955cfc31fec42153d12bd0a6ccdd038b1e5bd7b2a4a7"),
        File(name: "LICENSE", size: 1061, sha: "d02ed0afc408cb4ed5eb34b233096ad8c3db8b6751cd9385276a6725dbf92925"), // MIT: it goes with the copies
    ]
    nonisolated static let size = files.reduce(0) { $0 + $1.size }

    /// The files come in pieces of this size: what's here stays, whatever breaks the rest off.
    private nonisolated static let piece: Int64 = 16 << 20
    struct Piece: Hashable {
        let file: Int, n: Int
        var from: Int64 { Int64(n) * VoiceModel.piece }
        var size: Int64 { min(VoiceModel.piece, VoiceModel.files[file].size - from) }
        var name: String { "\(file)-\(n)" }
        init(file: Int, n: Int) { self.file = file; self.n = n }
        /// Of a task's description: "<version> <file>-<n>".
        init?(_ said: String?) {
            let w = (said ?? "").split(separator: " ")
            guard w.count == 2, w[0] == VoiceModel.version else { return nil }
            let k = w[1].split(separator: "-").compactMap { Int($0) }
            guard k.count == 2, VoiceModel.files.indices.contains(k[0]) else { return nil }
            self.init(file: k[0], n: k[1])
        }
    }
    private nonisolated static let pieces = files.indices.flatMap { f in
        (0..<Int((files[f].size + piece - 1) / piece)).map { Piece(file: f, n: $0) }
    }

    // MARK: Where it lies

    private nonisolated static let home: URL = {
        #if targetEnvironment(macCatalyst)
        // There Application Support is every app's: beside the keys (Keychain).
        URL.applicationSupportDirectory.appendingPathComponent("ai.semenov.hegemon/speech")
        #else
        URL.applicationSupportDirectory.appendingPathComponent("speech")
        #endif
    }()
    private nonisolated static let parts = home.appendingPathComponent("parts")
    private nonisolated static let making = home.appendingPathComponent("making")
    private nonisolated static let place = home.appendingPathComponent(version)
    /// The finished model's folder.
    nonisolated static let folder: URL = {
        #if DEBUG && targetEnvironment(simulator)
        // The simulator takes the Mac's copy, or every test would begin with loading; -speechLoad YES loads it all the same.
        if !UserDefaults.standard.bool(forKey: "speechLoad"), let mac = ProcessInfo.processInfo.environment["SIMULATOR_HOST_HOME"] {
            let u = URL(fileURLWithPath: mac).appendingPathComponent(".hegemon/speech-model/" + version)
            if FileManager.default.fileExists(atPath: u.path) { return u }
        }
        #endif
        return place
    }()

    /// Not in Caches, which iOS empties, and not in the backup, which it would fill.
    private nonisolated static func makeHome() throws {
        try FileManager.default.createDirectory(at: parts, withIntermediateDirectories: true)
        var h = home, v = URLResourceValues()
        v.isExcludedFromBackup = true
        try h.setResourceValues(v)
    }

    private nonisolated static func sizeOf(_ u: URL) -> Int64 {
        ((try? FileManager.default.attributesOfItem(atPath: u.path))?[.size] as? NSNumber)?.int64Value ?? -1
    }

    /// Here already: as a part, or put into its file (`assemble` was cut off).
    private nonisolated static func has(_ p: Piece) -> Bool {
        sizeOf(parts.appendingPathComponent(p.name)) == p.size || sizeOf(making.appendingPathComponent(files[p.file].name)) >= p.from + p.size
    }

    // MARK: Loading

    /// Asked for and not finished: the next launch goes on with it.
    private static let wantedKey = "speechWanted"
    private var wanted: Bool {
        get { UserDefaults.standard.string(forKey: Self.wantedKey) == Self.version }
        set { UserDefaults.standard.set(newValue ? Self.version : nil, forKey: Self.wantedKey) }
    }
    @ObservationIgnored private var hand: Hand?
    @ObservationIgnored private var session: URLSession?
    @ObservationIgnored private var here: Int64 = 0                 // in finished pieces
    @ObservationIgnored private var tries = 0
    @ObservationIgnored private var asking = false
    @ObservationIgnored private var retrying = false
    @ObservationIgnored private var marks: [(at: Date, done: Int64)] = []
    @ObservationIgnored private var holding = 0                     // dictations going on
    @ObservationIgnored private var idle: Task<Void, Never>?
    /// iOS woke the app for finished pieces and waits for this.
    @ObservationIgnored var wokenDone: (() -> Void)?

    private init() {
        let fm = FileManager.default
        if fm.fileExists(atPath: Self.folder.path) {
            state = .ready
            wanted = false
        } else if wanted {
            state = .loading
            count()
        }
        let c = NotificationCenter.default
        c.addObserver(forName: UIApplication.didEnterBackgroundNotification, object: nil, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { self?.rest() }
        }
        c.addObserver(forName: UIApplication.didReceiveMemoryWarningNotification, object: nil, queue: .main) { [weak self] _ in
            Log.add("speech: iOS is short of memory; \(ours: Memory.said)")
            MainActor.assumeIsolated { self?.rest() }
        }
        c.addObserver(forName: UIApplication.didBecomeActiveNotification, object: nil, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { if self?.state == .preparing { self?.prepare() } }
        }
        if state == .loading { connect() }
    }

    private func count() {
        here = Self.pieces.reduce(0) { $0 + (Self.has($1) ? $1.size : 0) }
        done = here
    }

    /// The user said yes, or tries again.
    func load(_ store: AppStore) {
        guard !going else { return }
        tries = 0
        do { try Self.makeHome() } catch { state = .failed(error.localizedDescription); return }
        wanted = true
        count()
        let need = Self.size - here + 100_000_000
        if let free = try? Self.home.resourceValues(forKeys: [.volumeAvailableCapacityForImportantUsageKey]).volumeAvailableCapacityForImportantUsage, free < need {
            state = .failed(tr("Not enough space: \((need - free) / 1_000_000 + 1) MB more is needed.", "Не хватает места: нужно освободить ещё \((need - free) / 1_000_000 + 1) МБ."))
            return
        }
        lastByte = .now
        marks = []
        state = .loading
        goOn(store)
    }

    /// Asks for the pieces that aren't here and aren't on their way. Also after a launch and once there's a connection to the computer again.
    func goOn(_ store: AppStore) {
        guard state == .loading, !asking else { return }
        asking = true
        connect()
        Task {
            defer { asking = false }
            let onWay = Set(await session!.allTasks.filter { $0.state == .running || $0.state == .suspended }.compactMap { Piece($0.taskDescription) })
            guard state == .loading else { return }
            let missing = Self.pieces.filter { !onWay.contains($0) && !Self.has($0) }
            guard !missing.isEmpty else {
                if onWay.isEmpty { assemble() }
                return
            }
            do {
                let d = try await store.call("GET", "/api/speech")
                guard state == .loading else { return }
                guard let j = try JSONSerialization.jsonObject(with: d) as? [String: String], let token = j["token"], let from = j["url"].flatMap(URL.init(string:)) else {
                    throw GigaError("no address")
                }
                for p in missing {
                    var r = URLRequest(url: from.appendingPathComponent(Self.version).appendingPathComponent(Self.files[p.file].name))
                    r.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
                    r.setValue("bytes=\(p.from)-\(p.from + p.size - 1)", forHTTPHeaderField: "Range")
                    let t = session!.downloadTask(with: r)
                    t.taskDescription = Self.version + " " + p.name
                    t.countOfBytesClientExpectsToReceive = p.size
                    t.resume()
                }
                Log.add("speech: loading, \(missing.count) pieces of \(Self.pieces.count) to go")
            } catch {
                guard state == .loading, store.connection == .online else { return } // goes on once it's back
                state = .failed(error.localizedDescription)
            }
        }
    }

    /// The session of this name is iOS's: it goes on while the app is away, and gives what came meanwhile to whoever asks for it by the name.
    func connect() {
        guard session == nil else { return }
        let h = Hand(self)
        let c = URLSessionConfiguration.background(withIdentifier: "ai.semenov.hegemon.speech")
        c.httpMaximumConnectionsPerHost = 3
        c.isDiscretionary = false
        c.sessionSendsLaunchEvents = true
        c.urlCache = nil
        hand = h
        session = URLSession(configuration: c, delegate: h, delegateQueue: h.queue)
    }

    func stop() {
        guard state != .ready else { return }
        wanted = false
        state = .absent
        session?.getAllTasks { $0.forEach { $0.cancel() } }
    }

    fileprivate func came(_ onWay: Int64) {
        guard state == .loading else { return }
        let now = Date(), sum = min(Self.size, here + onWay)
        if sum > done { lastByte = now }
        done = max(done, sum)
        marks.append((now, done))
        marks.removeAll { now.timeIntervalSince($0.at) > 6 }
        if let f = marks.first, now.timeIntervalSince(f.at) > 1 { speed = Double(done - f.done) / now.timeIntervalSince(f.at) }
    }

    fileprivate func finished(_ p: Piece, _ trouble: String?) {
        guard state == .loading else { return }
        if let trouble {
            guard !retrying else { return } // the others of the same break
            Log.add("speech: piece \(ours: p.name): \(trouble)")
            tries += 1
            guard tries <= 6 else {
                session?.getAllTasks { $0.forEach { $0.cancel() } }
                state = .failed(tr("The download broke off. What's here already stays.", "Загрузка прервалась. То, что уже скачано, сохранится."))
                return
            }
            let wait = Double(tries) * 2
            retrying = true
            Task {
                try? await Task.sleep(for: .seconds(wait))
                retrying = false
                goOn(Computers.shared.current)
            }
            return
        }
        here += p.size
        if tries > 0 { tries -= 1 }
        came(0)
        if Self.pieces.allSatisfy(Self.has) { assemble() }
    }

    private func assemble() {
        guard state == .loading else { return }
        state = .checking
        done = Self.size
        let task = UIApplication.shared.beginBackgroundTask()
        Task {
            let trouble = await Task.detached(priority: .userInitiated) { Self.puttingTogether() }.value
            UIApplication.shared.endBackgroundTask(task)
            if let trouble {
                Log.add("speech: \(trouble)")
                count()
                state = .failed(tr("The download came damaged. Try once more.", "Файл скачался с ошибкой. Попробуйте ещё раз."))
                return
            }
            wanted = false
            state = .preparing
            prepare()
        }
    }

    /// Each piece goes as soon as it's in its file, so little more room is needed than for the model, and one cut off goes on.
    private nonisolated static func puttingTogether() -> String? {
        let fm = FileManager.default
        do {
            for (i, f) in files.enumerated() {
                let to = making.appendingPathComponent(f.name)
                try fm.createDirectory(at: to.deletingLastPathComponent(), withIntermediateDirectories: true)
                if !fm.fileExists(atPath: to.path) { fm.createFile(atPath: to.path, contents: nil) }
                let out = try FileHandle(forUpdating: to)
                defer { try? out.close() }
                for p in pieces where p.file == i {
                    let part = parts.appendingPathComponent(p.name)
                    if try out.seekToEnd() < p.from + p.size {
                        try out.truncate(atOffset: UInt64(p.from))
                        try out.write(contentsOf: Data(contentsOf: part, options: .mappedIfSafe))
                        try out.synchronize()
                    }
                    try? fm.removeItem(at: part)
                }
                try out.seek(toOffset: 0)
                var sum = SHA256()
                while try autoreleasepool(invoking: {
                    guard let d = try out.read(upToCount: 4 << 20), !d.isEmpty else { return false }
                    sum.update(data: d)
                    return true
                }) {}
                guard sum.finalize().map({ String(format: "%02x", $0) }).joined() == f.sha else {
                    try? fm.removeItem(at: to)
                    return "\(f.name) isn't what it should be"
                }
            }
            try? fm.removeItem(at: place)
            try fm.moveItem(at: making, to: place)
            for u in (try? fm.contentsOfDirectory(at: home, includingPropertiesForKeys: nil)) ?? [] where u.lastPathComponent != version { try? fm.removeItem(at: u) }
            return nil
        } catch { return "putting it together: \(error)" }
    }

    /// The first time iOS makes the model ready for this device's graphics chip, a second or some; later it's in its cache.
    private func prepare() {
        guard state == .preparing, !Self.noGraphics else { return } // on coming back
        Task {
            do {
                try await Recognizer.shared.prepare(Self.folder, .graphics)
                if let ms = try await Recognizer.shared.pace() {
                    Log.add("speech: \(ms, "%.0f") ms a step here")
                    SpeechPlace.shared.measured(ms)
                }
                if state == .preparing { state = .ready; Haptics.done(); rest(after: 600) }
            } catch {
                guard state == .preparing, !Self.noGraphics else { return }
                Log.add("speech: \(error)")
                state = .ready // it's here and whole: the dictation tries again, and says what's wrong
            }
        }
    }

    func remove() {
        stop()
        state = .absent
        Task {
            await Recognizer.shared.release()
            await Task.detached { try? FileManager.default.removeItem(at: Self.home) }.value
            count()
        }
    }

    // MARK: In memory

    /// iOS gives the graphics chip to no app that isn't on the screen; macOS does.
    static var noGraphics: Bool {
        #if targetEnvironment(macCatalyst)
        false
        #else
        UIApplication.shared.applicationState == .background
        #endif
    }

    /// A dictation begins or ends: the model stays for the next one while the app is on the screen, ten minutes at most.
    func hold(_ on: Bool) {
        holding += on ? 1 : -1
        idle?.cancel()
        if !on { rest(after: UIApplication.shared.applicationState == .background ? 0 : 600) }
    }

    private func rest(after: Double = 0) {
        idle?.cancel()
        idle = Task {
            if after > 0 { try? await Task.sleep(for: .seconds(after)) }
            guard !Task.isCancelled, holding == 0 else { return }
            await Recognizer.shared.release()
        }
    }

    // MARK: What iOS tells

    private final class Hand: NSObject, URLSessionDownloadDelegate, @unchecked Sendable {
        let queue = OperationQueue()
        private weak var model: VoiceModel?
        private var onWay: [Int: Int64] = [:] // on `queue`
        private var told = Date.distantPast
        private var bad: [Int: String] = [:]

        init(_ m: VoiceModel) { model = m; queue.maxConcurrentOperationCount = 1 }

        private func tell(_ what: @escaping @MainActor (VoiceModel) -> Void) {
            DispatchQueue.main.async { [weak model] in MainActor.assumeIsolated { if let model { what(model) } } }
        }

        func urlSession(_ s: URLSession, downloadTask t: URLSessionDownloadTask, didWriteData: Int64, totalBytesWritten n: Int64, totalBytesExpectedToWrite: Int64) {
            guard Piece(t.taskDescription) != nil else { return }
            onWay[t.taskIdentifier] = n
            guard Date().timeIntervalSince(told) > 0.1 else { return }
            told = Date()
            let sum = onWay.values.reduce(0, +)
            tell { $0.came(sum) }
        }

        func urlSession(_ s: URLSession, downloadTask t: URLSessionDownloadTask, didFinishDownloadingTo at: URL) {
            guard let p = Piece(t.taskDescription) else { return }
            let status = (t.response as? HTTPURLResponse)?.statusCode ?? 0, size = VoiceModel.sizeOf(at)
            guard status == 206, size == p.size else { bad[t.taskIdentifier] = "\(status), \(size) bytes"; return }
            do {
                try VoiceModel.makeHome()
                let to = VoiceModel.parts.appendingPathComponent(p.name)
                try? FileManager.default.removeItem(at: to)
                try FileManager.default.moveItem(at: at, to: to)
            } catch { bad[t.taskIdentifier] = "\(error)" }
        }

        func urlSession(_ s: URLSession, task t: URLSessionTask, didCompleteWithError e: Error?) {
            onWay[t.taskIdentifier] = nil
            guard let p = Piece(t.taskDescription), (e as? URLError)?.code != .cancelled else { return }
            let trouble = bad.removeValue(forKey: t.taskIdentifier) ?? e.map { "\(($0 as NSError).code) \($0.localizedDescription)" }
            tell { $0.finished(p, trouble) }
        }

        func urlSessionDidFinishEvents(forBackgroundURLSession: URLSession) {
            tell { $0.wokenDone?(); $0.wokenDone = nil }
        }
    }
}
