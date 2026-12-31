import Foundation
import Observation
import UIKit

/// Where speech is recognized: on this device or, for one that doesn't manage or whose owner wants it so, on the computer
/// (docs/dictation.md, On the computer). The Mac app always does it itself: every Mac it runs on manages.
@MainActor @Observable
final class SpeechPlace {
    static let shared = SpeechPlace()
    enum Place: String { case device, computer }
    /// What was measured here, not guessed by the model's name.
    enum Trouble: String { case slow, memory }

    /// Chosen by the user; nil: nobody has asked, so this device, for as long as it manages.
    private(set) var chosen: Place?
    private(set) var trouble: Trouble?
    var place: Place { chosen ?? .device }
    /// It doesn't manage, and the user hasn't said what to do about it.
    var offers: Bool { trouble != nil && chosen == nil }

    private static let placeKey = "speechPlace", troubleKey = "speechTrouble", tryingKey = "speechTrying", strainKey = "speechStrain", toldKey = "speechTold"

    /// A step of the model is 640 ms of sound. One that takes longer than this leaves too little for the rest of the phone, and warm it gets slower.
    static let slow = 400.0
    /// What the app may still take, by iOS's word, before the model: it takes some 120 MB more, and its weights go through memory too.
    static let room = 350

    private init() {
        let d = UserDefaults.standard
        #if !targetEnvironment(macCatalyst)
        chosen = d.string(forKey: Self.placeKey).flatMap(Place.init)
        trouble = d.string(forKey: Self.troubleKey + "." + VoiceModel.version).flatMap(Trouble.init)
        #endif
        // The app ended in the middle of a dictation and not by the user's hand: they'd have left the screen first.
        if d.bool(forKey: Self.tryingKey) {
            d.set(false, forKey: Self.tryingKey)
            Log.add("speech: the app ended while it was dictating")
            strained()
        }
        for n in [UIApplication.didEnterBackgroundNotification, UIApplication.willTerminateNotification] {
            NotificationCenter.default.addObserver(forName: n, object: nil, queue: .main) { _ in UserDefaults.standard.set(false, forKey: Self.tryingKey) }
        }
        NotificationCenter.default.addObserver(forName: UIApplication.didReceiveMemoryWarningNotification, object: nil, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { if d.bool(forKey: Self.tryingKey) { self?.strained() } }
        }
    }

    func choose(_ p: Place) {
        #if !targetEnvironment(macCatalyst)
        chosen = p
        UserDefaults.standard.set(p.rawValue, forKey: Self.placeKey)
        Log.add("speech: on \(p == .computer ? "the computer" : "this device"), as chosen")
        #endif
    }

    // MARK: What this device manages

    /// Before the download: 483 MB for nothing would be a poor way to find out.
    func look() {
        guard trouble == nil, Memory.left < Self.room else { return }
        found(.memory)
    }

    /// The model is at work here, or no more.
    func trying(_ on: Bool) {
        #if !targetEnvironment(macCatalyst)
        UserDefaults.standard.set(on && UIApplication.shared.applicationState == .active, forKey: Self.tryingKey)
        #endif
    }

    /// So long a step took, on the graphics chip. Every dictation says it: a phone may get slower with a new iOS, or faster.
    func measured(_ ms: Double) {
        if ms > Self.slow { found(.slow) } else if trouble == .slow { found(nil) }
    }

    /// iOS was short of memory because of it, or ended the app. Once may be another app's doing.
    private func strained() {
        let n = UserDefaults.standard.integer(forKey: Self.strainKey) + 1
        UserDefaults.standard.set(n, forKey: Self.strainKey)
        if n >= 2 { found(.memory) }
    }

    private func found(_ t: Trouble?) {
        #if !targetEnvironment(macCatalyst)
        guard t != trouble else { return }
        trouble = t
        UserDefaults.standard.set(t?.rawValue, forKey: Self.troubleKey + "." + VoiceModel.version)
        Log.add("speech: this device \(t.map { "doesn't manage: \($0.rawValue)" } ?? "manages"); \(Memory.said)")
        #endif
    }

    // MARK: Words

    static var here: String {
        UIDevice.current.userInterfaceIdiom == .pad ? tr("On this iPad", "На этом айпаде") : tr("On this iPhone", "На этом айфоне")
    }
    static var there: String { tr("On the computer", "На компьютере") }
    /// Said before the first sound goes there.
    static var goes: String {
        tr("What you dictate goes to your computer encrypted, is recognized there and isn't kept.", "Звук уйдёт на ваш компьютер в зашифрованном виде, распознается там и не сохранится.")
    }

    var troubleText: String {
        let pad = UIDevice.current.userInterfaceIdiom == .pad
        return trouble == .memory
            ? (pad ? tr("This iPad has too little memory for speech recognition.", "Этому айпаду не хватает памяти для распознавания речи.")
                   : tr("This iPhone has too little memory for speech recognition.", "Этому айфону не хватает памяти для распознавания речи."))
            : (pad ? tr("This iPad recognizes speech too slowly.", "Этот айпад распознаёт речь слишком медленно.")
                   : tr("This iPhone recognizes speech too slowly.", "Этот айфон распознаёт речь слишком медленно."))
    }
}

/// The speech model on the computer this device is tied to: whether it's there, and its loading.
@MainActor @Observable
final class ComputerVoice {
    static let shared = ComputerVoice()

    struct State: Decodable, Equatable {
        /// absent, loading, preparing, ready, failed, cannot
        let state: String
        let size: Int64
        let done: Int64?
        let why: String?
    }
    /// Of the computer `of`; nil until it has said.
    private(set) var state: State?
    private var of = ""
    private(set) var speed = 0.0
    private(set) var lastByte = Date.distantPast
    @ObservationIgnored private var marks: [(at: Date, done: Int64)] = []
    @ObservationIgnored private var watching: Task<Void, Never>?

    /// Asked for at every drawing of the microphone, so what was known last is kept for the time without a connection.
    func ready(_ store: AppStore) -> Bool {
        let id = store.mac?.id ?? ""
        return of == id && state != nil ? state?.state == "ready" : UserDefaults.standard.bool(forKey: "hearsSpeech." + id)
    }
    func state(_ store: AppStore) -> State? { of == store.mac?.id ? state : nil }
    func can(_ store: AppStore) -> Bool { store.server?.can("hearing") == true }

    private func took(_ s: State, _ store: AppStore) {
        let id = store.mac?.id ?? ""
        if of != id { marks = [] }
        of = id
        if s != state { state = s }
        UserDefaults.standard.set(s.state == "ready", forKey: "hearsSpeech." + id)
        guard s.state == "loading", let done = s.done else { return }
        if marks.last.map({ done > $0.done }) ?? true { lastByte = .now }
        marks.append((.now, done))
        marks.removeAll { Date.now.timeIntervalSince($0.at) > 8 }
        if let f = marks.first, Date.now.timeIntervalSince(f.at) > 1 { speed = Double(done - f.done) / Date.now.timeIntervalSince(f.at) }
    }

    @discardableResult func refresh(_ store: AppStore) async throws -> State {
        let s = try Coding.decoder.decode(State.self, from: await store.call("GET", "/api/hearing"))
        took(s, store)
        return s
    }

    /// Has the computer load it, and follows that until it's over.
    func load(_ store: AppStore) {
        lastByte = .now; marks = []; speed = 0
        let size = state(store)?.size ?? 0
        took(State(state: "loading", size: size, done: 0, why: nil), store)
        watching?.cancel()
        watching = Task {
            do { _ = try await store.call("POST", "/api/hearing") } catch {
                if !Task.isCancelled { took(State(state: "failed", size: size, done: nil, why: error.localizedDescription), store) }
                return
            }
            await follow(store)
        }
    }

    /// Also for a load begun before, or from another device.
    func watch(_ store: AppStore) {
        guard watching == nil else { return }
        watching = Task { await follow(store) }
    }

    private func follow(_ store: AppStore) async {
        defer { if !Task.isCancelled { watching = nil } }
        while !Task.isCancelled {
            if let s = try? await refresh(store), !["loading", "preparing"].contains(s.state) { return } // no connection: it goes on there
            try? await Task.sleep(for: .seconds(0.7))
        }
    }

    /// Stops the loading, or removes it.
    func remove(_ store: AppStore) {
        watching?.cancel(); watching = nil
        Task {
            _ = try? await store.call("DELETE", "/api/hearing")
            _ = try? await refresh(store)
        }
    }

    /// The computer hasn't got it, though we thought so.
    func gone(_ store: AppStore) { took(State(state: "absent", size: state(store)?.size ?? 0, done: nil, why: nil), store) }

    // MARK: A dictation

    struct Heard: Decodable { let text: String, have: Int, final: Bool }

    /// The next piece, from `offset` on. The answer says how much is there: the next one begins with that.
    static func hear(_ store: AppStore, _ id: String, from offset: Int, _ pcm: Data, last: Bool) async throws -> Heard {
        let d = try await store.call("POST", "/api/hearing/" + id, body: ["offset": offset, "audio": pcm.base64EncodedString(), "final": last], timeout: 40)
        return try Coding.decoder.decode(Heard.self, from: d)
    }
}
