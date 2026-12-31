import Foundation
import Observation
import UIKit

/// Where speech is recognized: on this device or, for one that doesn't manage or whose owner wants it so, on the computer
/// (docs/dictation.md, On the computer). The Mac app has GigaAM v4 itself: every Mac it runs on manages. Which model it is, and in what
/// language, is the user's choice too (docs/dictation.md, Models to choose from); all but GigaAM v4 are the computer's.
@MainActor @Observable
final class SpeechPlace {
    static let shared = SpeechPlace()
    enum Place: String { case device, computer }
    /// What was measured here, not guessed by the model's name.
    enum Trouble: String { case slow, memory }

    /// Chosen by the user; nil: nobody has asked, so this device, for as long as it manages.
    private(set) var chosen: Place?
    private(set) var trouble: Trouble?
    var place: Place { model != Self.own ? .computer : chosen ?? .device }
    /// It doesn't manage, and the user hasn't said what to do about it.
    var offers: Bool { trouble != nil && chosen == nil && model == Self.own }

    /// The one this device can run too, by the computer's name for it.
    static let own = "gigaam-v4"
    private(set) var model = SpeechPlace.own
    /// The user has said which.
    private(set) var picked = false
    /// By model: what's spoken to it. None: it finds out itself.
    private var languages: [String: [String]] = [:]
    func languages(_ model: String) -> [String] { languages[model] ?? [] }

    /// The computer does it, but this device's own model could step in: it's here and knows what's spoken.
    var spare: Bool {
        guard place == .computer, VoiceModel.shared.ready else { return false }
        let said = model == Self.own ? [] : languages(model).isEmpty ? [Language.spoken.first ?? "ru"] : languages(model)
        return said.allSatisfy { $0 == "ru" || $0 == "en" }
    }

    private static let placeKey = "speechPlace", troubleKey = "speechTrouble", tryingKey = "speechTrying", strainKey = "speechStrain", toldKey = "speechTold"
    private static let modelKey = "speechModel", languagesKey = "speechLanguages"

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
        if let m = d.string(forKey: Self.modelKey), m != "none" { model = m; picked = true }
        languages = d.dictionary(forKey: Self.languagesKey) as? [String: [String]] ?? [:]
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
        Log.add("speech: on \(ours: p == .computer ? "the computer" : "this device"), as chosen")
        #endif
    }

    func pick(_ m: String) {
        model = m; picked = true
        UserDefaults.standard.set(m, forKey: Self.modelKey)
        Log.add("speech: by \(ours: m), as chosen")
    }

    func speak(_ l: [String], to m: String) {
        languages[m] = l.isEmpty ? nil : l
        UserDefaults.standard.set(languages, forKey: Self.languagesKey)
        Log.add("speech: \(ours: m) hears \(ours: l.isEmpty ? "any language" : l.joined(separator: "-"))")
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
        Log.add("speech: this device \(ours: t.map { "doesn't manage: \($0.rawValue)" } ?? "manages"); \(ours: Memory.said)")
        #endif
    }

    // MARK: Words

    static var here: String {
        #if targetEnvironment(macCatalyst)
        tr("On this Mac", "На этом Маке")
        #else
        UIDevice.current.userInterfaceIdiom == .pad ? tr("On this iPad", "На этом айпаде") : tr("On this iPhone", "На этом айфоне")
        #endif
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

/// The speech models on the computer this device is tied to: which there are, and their loading.
@MainActor @Observable
final class ComputerVoice {
    static let shared = ComputerVoice()

    /// backend/hearing.go. The list is the computer's: a new model needs no new app.
    struct Model: Codable, Equatable, Identifiable {
        let id: String, name: String
        var about = "", aboutRU = ""
        var languages: [String] = []
        var several: Bool?
        /// absent, loading, preparing, ready, failed, cannot
        var state: String
        var size: Int64
        var done: Int64?
        var why: String?

        enum CodingKeys: String, CodingKey { case id, name, about, languages, several, state, size, done, why, aboutRU = "about_ru" }
        var goodFor: String { Language.shared.russian && !aboutRU.isEmpty ? aboutRU : about }
        var going: Bool { state == "loading" || state == "preparing" }
        var progress: Double { state == "preparing" ? 1 : size > 0 ? min(1, Double(done ?? 0) / Double(size)) : 0 }
    }
    private struct Answer: Decodable { let state: String, size: Int64, done: Int64?, why: String?, models: [Model]? }

    /// By computer: what it said last, kept for the time without a connection.
    private var said: [String: [Model]] = [:]
    /// Of the model the screen of the loading shows.
    private(set) var speed = 0.0
    private(set) var lastByte = Date.distantPast
    @ObservationIgnored private var marks: [(at: Date, done: Int64)] = []
    @ObservationIgnored private var watching: Task<Void, Never>?
    private static let key = "hearingModels"

    private init() {
        let kept = UserDefaults.standard.dictionary(forKey: Self.key) as? [String: Data] ?? [:]
        said = kept.compactMapValues { try? JSONDecoder().decode([Model].self, from: $0) }
    }

    func models(_ store: AppStore) -> [Model] { said[store.mac?.id ?? ""] ?? [] }
    /// The chosen one, or another.
    func state(_ store: AppStore, _ model: String? = nil) -> Model? { models(store).first { $0.id == model ?? SpeechPlace.shared.model } }
    func ready(_ store: AppStore) -> Bool { state(store)?.state == "ready" }
    func can(_ store: AppStore) -> Bool { store.server?.can("hearing") == true }
    /// There's a choice of models.
    func chooses(_ store: AppStore) -> Bool { store.server?.can("hearing_models") == true }

    /// The first that knows what this phone's user speaks, where this device's own model doesn't.
    func suited(_ store: AppStore) -> Model? {
        guard let l = Language.spoken.first, l != "ru", l != "en" else { return nil }
        return models(store).first { $0.id != SpeechPlace.own && $0.state != "cannot" && $0.languages.contains(l) }
    }

    private func took(_ models: [Model], _ store: AppStore) {
        let mac = store.mac?.id ?? ""
        let was = state(store)
        if said[mac] != models {
            said[mac] = models
            UserDefaults.standard.set(said.compactMapValues { try? JSONEncoder().encode($0) }, forKey: Self.key)
        }
        guard let now = state(store), now.state == "loading", let done = now.done else { return }
        if done < was?.done ?? 0 { marks = [] }
        if marks.last.map({ done > $0.done }) ?? true { lastByte = .now }
        marks.append((.now, done))
        marks.removeAll { Date.now.timeIntervalSince($0.at) > 8 }
        if let f = marks.first, Date.now.timeIntervalSince(f.at) > 1 { speed = Double(done - f.done) / Date.now.timeIntervalSince(f.at) }
    }

    private func change(_ id: String, _ store: AppStore, _ to: (inout Model) -> Void) {
        var all = models(store)
        guard let i = all.firstIndex(where: { $0.id == id }) else { return }
        to(&all[i])
        took(all, store)
    }

    func refresh(_ store: AppStore) async throws {
        let a = try Coding.decoder.decode(Answer.self, from: await store.call("GET", "/api/hearing"))
        took(a.models ?? [Model(id: SpeechPlace.own, name: "GigaAM v4", languages: ["ru", "en"], state: a.state, size: a.size, done: a.done, why: a.why)], store)
    }

    /// Has the computer load it, and follows that until it's over.
    func load(_ store: AppStore, _ model: String? = nil) {
        let id = model ?? SpeechPlace.shared.model
        lastByte = .now; marks = []; speed = 0
        change(id, store) { $0.state = "loading"; $0.done = 0; $0.why = nil }
        watching?.cancel()
        watching = Task {
            do { _ = try await store.call("POST", "/api/hearing", body: ["model": id]) } catch {
                if Task.isCancelled { return }
                change(id, store) { $0.state = "failed"; $0.why = error.localizedDescription }
                if !models(store).contains(where: \.going) { watching = nil; return } // asked again, the computer wouldn't say why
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
            if (try? await refresh(store)) != nil, !models(store).contains(where: \.going) { return } // no connection: it goes on there
            try? await Task.sleep(for: .seconds(0.7))
        }
    }

    /// Stops the loading, or removes it.
    func remove(_ store: AppStore, _ model: String? = nil) {
        let id = model ?? SpeechPlace.shared.model
        watching?.cancel(); watching = nil
        Task {
            _ = try? await store.call("DELETE", "/api/hearing", body: ["model": id])
            watch(store) // another may be on its way
        }
    }

    /// The computer hasn't got it, though we thought so.
    func gone(_ store: AppStore) { change(SpeechPlace.shared.model, store) { $0.state = "absent"; $0.done = nil } }

    // MARK: A dictation

    struct Heard: Decodable { let text: String, have: Int, final: Bool }

    /// The next piece, from `offset` on. The answer says how much is there: the next one begins with that.
    static func hear(_ store: AppStore, _ id: String, by model: String, in languages: [String], from offset: Int, _ pcm: Data, last: Bool) async throws -> Heard {
        let d = try await store.call("POST", "/api/hearing/" + id, body: ["model": model, "language": languages.joined(separator: "-"), "offset": offset, "audio": pcm.base64EncodedString(), "final": last], timeout: 40)
        return try Coding.decoder.decode(Heard.self, from: d)
    }
}
