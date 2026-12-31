import AVFoundation
import Observation
import UIKit

/// Dictation: the microphone's sound goes in small pieces (`Dictation.step`, 16 kHz mono 16-bit PCM) to the speech model, which
/// answers each with the text so far, so the text grows in the composer's box (`DictationText`) while you speak. Stop gives the rest and
/// waits for the final text, which goes into the field.
///
/// The model is on the device (`Recognizer`) or, where the user chose so, on their computer (`SpeechPlace`, `ComputerVoice`; backend/hearing.go):
/// then the sound goes there, sealed as everything else, and is kept nowhere. All of it stays here until the final text, so a lost connection
/// loses nothing. The old way through the computer (steno, or Whisper; backend/dictation.go) is kept in the code, and the app never takes it.
@MainActor @Observable
final class Dictation {
    /// How often a piece goes, and so how often there's text: through the computer a word waits half
    /// of it on the way there and half on the way back. At 0.5 s that was half a second.
    private static let step: TimeInterval = 0.15

    enum Phase: Equatable { case idle, starting, recording, finishing }

    var phase: Phase = .idle
    /// Loudness of the last moment, 0...1, for the button's ring.
    var level: Float = 0
    var error: String?
    /// It couldn't be recognized; all of the sound is still here (`again`, `leave`).
    private(set) var stuck = false
    /// What was in the way, if it can be said: the computer's word.
    private(set) var stuckWhy: String?
    /// The computer doesn't answer just now; what's said is kept here and goes there later.
    private(set) var waiting = false
    /// The model is still being loaded into memory; the microphone hears already.
    private(set) var preparing = false
    /// The text so far, for the panel: Whisper's readings, held still (`SteadyText`).
    private(set) var heard = ""
    @ObservationIgnored private var steady = SteadyText()
    @ObservationIgnored private var lastReading = ""
    @ObservationIgnored private var lastRead = Date.distantPast
    @ObservationIgnored private var trips: [TimeInterval] = [] // each piece's round trip, for the log
    private(set) var startedAt = Date()

    var active: Bool { phase != .idle }

    @ObservationIgnored private var store: AppStore?
    @ObservationIgnored private var id: String?
    @ObservationIgnored private var mic: Microphone?
    @ObservationIgnored private var pending = Data()   // captured, not sent yet
    @ObservationIgnored private var sent = 0           // bytes sent
    @ObservationIgnored private var applied = -1       // the latest piece whose text is shown
    @ObservationIgnored private var timer: Timer?
    @ObservationIgnored private var onEnd: ((String) -> Void)?
    #if DEBUG
    @ObservationIgnored private var fromFile = Data() // -demoDictateFile
    #endif
    private static let onDevice = true
    @ObservationIgnored private var all = Data()        // everything said, until the final text: the model may have to hear it again
    @ObservationIgnored private var handed = 0          // of it, to the model
    @ObservationIgnored private var hearing = false     // the model has a piece now
    @ObservationIgnored private var failures = 0
    @ObservationIgnored private var run = 0             // which dictation it is, for answers that come after its end
    @ObservationIgnored private var by = SpeechPlace.Place.device // who hears this one
    @ObservationIgnored private var choice = (model: SpeechPlace.own, languages: [String]()) // chosen when it began
    @ObservationIgnored private var session = ""                  // its name at the computer
    @ObservationIgnored private var lostAt: Date?                 // no answer from the computer since
    @ObservationIgnored private var background: UIBackgroundTaskIdentifier = .invalid
    @ObservationIgnored private var back: NSObjectProtocol?
    #if DEBUG
    @ObservationIgnored private let frames = DictationFrames()
    #endif

    /// Starts. `onEnd` gets the text once, at the end: the final one, or after an error what
    /// was heard until then. Not after `cancel`.
    func start(store: AppStore, chat: String?, onEnd: @escaping (String) -> Void) {
        guard phase == .idle else { return }
        self.store = store
        self.onEnd = onEnd
        heard = ""
        steady = SteadyText()
        lastReading = ""; lastRead = .distantPast; trips = []
        startedAt = Date()
        phase = .starting
        error = nil
        by = SpeechPlace.shared.place
        choice = (SpeechPlace.shared.model, SpeechPlace.shared.languages(SpeechPlace.shared.model))
        if by == .computer, store.connection != .online, SpeechPlace.shared.spare { by = .device } // away from it, and the model is still here
        beginOnDevice()
        // Talking isn't touching: without this the screen locks mid-sentence (the user saw it),
        // and going to the background ends the dictation.
        UIApplication.shared.isIdleTimerDisabled = true
        pending = Data(); sent = 0; applied = -1
        Haptics.tap()
        let mic = Microphone { [weak self] l in
            guard let self, self.phase == .recording else { return }
            self.level = self.level * 0.5 + l * 0.5
        }
        mic.onFail = { [weak self] in self?.fail($0) }
        self.mic = mic
        Task {
            let allowed = await AVAudioApplication.requestRecordPermission()
            guard self.mic === mic else { return } // cancelled meanwhile
            guard allowed else {
                #if targetEnvironment(macCatalyst)
                fail(tr("Hegemon can't use the microphone. Allow it in System Settings → Privacy & Security → Microphone.", "У Hegemon нет доступа к микрофону. Разрешите его: «Системные настройки → Конфиденциальность и безопасность → Микрофон»."))
                #else
                fail(tr("Hegemon can't use the microphone. Allow it in Settings → Hegemon.", "У Hegemon нет доступа к микрофону. Разрешите его в «Настройки → Hegemon»."))
                #endif
                return
            }
            do {
                // The microphone starts at once; what it hears before the Mac answers waits in
                // `pending`, so the first words aren't lost to the round trip.
                if !startFile() { try await mic.start() }
                guard self.mic === mic else { return }
                phase = .recording
                timer = Timer.scheduledTimer(withTimeInterval: Self.step, repeats: true) { [weak self] _ in
                    MainActor.assumeIsolated { if Self.onDevice { self?.hear() } else { self?.flush(final: false) } }
                }
                if Self.onDevice { return }
                let d = try await store.call("POST", "/api/dictation", body: ["chat": chat ?? ""], timeout: 15)
                guard let j = try JSONSerialization.jsonObject(with: d) as? [String: Any], let id = j["id"] as? String else {
                    throw DictationError(errorDescription: trc("The Mac didn't start dictation", "Мак не начал диктовку"))
                }
                guard phase != .idle else { // cancelled meanwhile
                    Task { try? await store.call("DELETE", "/api/dictation/\(id)") }
                    return
                }
                self.id = id
                flush(final: phase == .finishing) // stopped before the Mac answered: this is the end
            } catch {
                guard self.mic === mic else { return }
                fail(error.localizedDescription)
            }
        }
    }

    /// Stops the microphone and waits for the final text.
    func finish() {
        guard phase == .recording else { if phase == .starting { cancel() }; return }
        phase = .finishing
        Haptics.tap()
        mic?.stop()
        if Self.onDevice { hear() } else if id != nil { flush(final: true) } // else when the Mac answers
    }

    /// Stops without waiting for the text (leaving the chat, an error).
    func cancel() {
        let wasID = id
        mic?.stop()
        reset()
        if let wasID, let store { Task { try? await store.call("DELETE", "/api/dictation/\(wasID)") } }
    }

    private func reset() {
        if !trips.isEmpty {
            let t = trips.sorted()
            Log.probe(String(format: "dictation: %d pieces, round trip median %.0f ms, p90 %.0f, max %.0f",
                             t.count, t[t.count / 2] * 1000, t[t.count * 9 / 10] * 1000, t[t.count - 1] * 1000))
            trips = []
        }
        endOnDevice()
        UIApplication.shared.isIdleTimerDisabled = false
        timer?.invalidate(); timer = nil
        id = nil
        mic = nil
        phase = .idle
        level = 0
        onEnd = nil
    }

    private func fail(_ message: String) {
        error = message
        Log.add("dictation: \(message)")
        if !heard.isEmpty { onEnd?(heard) } // an error doesn't lose what was said
        cancel()
    }

    /// -demoDictateFile <16 kHz mono wav> (Debug): the file instead of the microphone, at its pace
    /// (for checking in the simulator without playing anything aloud).
    private func startFile() -> Bool {
        #if DEBUG
        guard let path = UserDefaults.standard.string(forKey: "demoDictateFile"),
              let wav = FileManager.default.contents(atPath: path), wav.count > 44 else { return false }
        var pcm = wav.dropFirst(44)
        fromFile = Data()
        Timer.scheduledTimer(withTimeInterval: 0.1, repeats: true) { [weak self] t in
            MainActor.assumeIsolated {
                guard let self, self.phase == .recording || self.phase == .starting, !pcm.isEmpty else { t.invalidate(); return }
                let n = min(3200, pcm.count)
                self.fromFile.append(pcm.prefix(n))
                pcm = pcm.dropFirst(n)
                self.level = Float.random(in: 0.2...0.9)
            }
        }
        return true
        #else
        return false
        #endif
    }

    // MARK: On the device

    /// What the model gets at once: a long backlog (it had to hear all of it again) shows its text as it goes, and can be dropped.
    private static let bite = 10 * 32000

    private func beginOnDevice() {
        all = Data(); handed = 0; hearing = false; failures = 0; stuck = false; stuckWhy = nil; waiting = false; lostAt = nil
        session = UUID().uuidString
        run += 1
        #if DEBUG
        frames.begin()
        #endif
        // Loading takes half a second; the first words wait in `all`. Said on the screen only if it's long.
        let run = run
        if by == .device { takeModel() } else { hear() } // an empty piece: the computer takes its model into memory meanwhile
        Task {
            try? await Task.sleep(for: .seconds(0.4))
            if self.run == run, active, handed == 0 { preparing = true }
        }
        back = NotificationCenter.default.addObserver(forName: UIApplication.didBecomeActiveNotification, object: nil, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { self?.hear() }
        }
    }

    private func takeModel() {
        VoiceModel.shared.hold(true)
        SpeechPlace.shared.trying(true)
        Task { try? await Recognizer.shared.prepare(VoiceModel.folder, away ? .processor : .graphics) }
    }

    private func endOnDevice() {
        if let back { NotificationCenter.default.removeObserver(back) }
        back = nil
        run += 1
        all = Data(); stuck = false; stuckWhy = nil; waiting = false; preparing = false
        if active, by == .device {
            VoiceModel.shared.hold(false)
            SpeechPlace.shared.trying(false)
        } else if active, !session.isEmpty, let store { // the last piece forgets it there by itself; this is for one that was dropped
            let s = session
            Task { try? await store.call("DELETE", "/api/hearing/" + s) }
        }
        session = ""
        #if DEBUG
        frames.end()
        #endif
        UIApplication.shared.endBackgroundTask(background)
        background = .invalid
    }

    private var away: Bool { VoiceModel.noGraphics }

    /// Gives the model what was said since the last piece, one piece at a time; after Stop, until it has all of it.
    ///
    /// Gone to another app, the dictation is stopped (Composer), and what's left is heard on the processor: iOS lets no app in the background
    /// use the graphics chip. A step that was on it just then isn't trusted, and everything is heard again. If iOS stops the app before the
    /// end, it goes on when the app is back.
    private func hear() {
        all.append(mic?.take() ?? Data())
        #if DEBUG
        all.append(fromFile); fromFile = Data()
        #endif
        guard phase != .idle, !hearing, !stuck else { return }
        if by == .computer { hearThere(); return }
        guard phase != .starting else { return }
        let from = handed, to = min(all.count, from + Self.bite), last = phase == .finishing && to == all.count
        guard last || to > from else { return }
        goOnBehind()
        hearing = true
        let piece = Data(all[from..<to]), run = run, chip = away ? Recognizer.Chip.processor : .graphics
        Task {
            var text: String?, trouble: Error?
            do { text = try await Recognizer.shared.hear(piece, first: from == 0, last: last, VoiceModel.folder, chip) } catch { trouble = error }
            guard self.run == run else { return }
            hearing = false
            if chip == .graphics, away { // see above
                Log.add("speech: gone to another app during a step\(trouble.map { ": \($0)" } ?? ""), once more on the processor")
                handed = 0
                hear()
                return
            }
            guard let text else {
                Log.add("speech: \(trouble.map { "\($0)" } ?? "")")
                failures += 1
                await Recognizer.shared.release()
                guard self.run == run else { return }
                handed = 0
                if failures < 2 { hear() } else if !away { mic?.stop(); phase = .finishing; stuck = true } else { failures = 0 } // on coming back
                return
            }
            handed = to
            preparing = false
            if last {
                if let ms = await Recognizer.shared.lastPace, !away { SpeechPlace.shared.measured(ms) }
                guard self.run == run else { return }
                onEnd?(text)
                reset()
                Haptics.done()
                return
            }
            // Heard again from the start, it's shorter than what's shown until it has caught up.
            if text.count >= heard.count, text != heard { heard = text } // never reworded by this model: nothing to hold still
            if handed < all.count { hear() }
        }
    }

    /// iOS gives an app that left the screen some time to finish.
    private func goOnBehind() {
        guard away, background == .invalid else { return }
        background = UIApplication.shared.beginBackgroundTask { [weak self] in
            MainActor.assumeIsolated {
                guard let self else { return }
                UIApplication.shared.endBackgroundTask(self.background)
                self.background = .invalid
            }
        }
    }

    /// The same with the computer: one piece at a time, each with all that was said since the last, so on a slow connection there are fewer
    /// and longer ones. What's there is what its answer says; a computer started anew has nothing and hears all from the start.
    private func hearThere() {
        guard let store else { return }
        let from = handed, to = min(all.count, from + Self.bite), last = phase == .finishing && to == all.count, warm = phase == .starting
        guard last || warm || to > from else { return }
        goOnBehind()
        hearing = true
        let piece = Data(all[from..<to]), run = run
        Task {
            do {
                let r = try await ComputerVoice.hear(store, session, by: choice.model, in: choice.languages, from: from, piece, last: last)
                guard self.run == run else { return }
                hearing = false
                lostAt = nil; waiting = false; preparing = false
                if r.final {
                    onEnd?(r.text)
                    session = "" // it's forgotten there by itself
                    reset()
                    Haptics.done()
                    return
                }
                failures = r.have > from || piece.isEmpty ? 0 : failures + 1
                if failures > 3 { return elsewhere(nil) }
                handed = min(r.have, all.count)
                if r.text.count >= heard.count, r.text != heard { heard = r.text }
                if phase == .finishing || all.count - handed >= 4800 { hear() } // else with the next tick
            } catch {
                guard self.run == run else { return }
                hearing = false
                Log.add("dictation: the computer: \(error)")
                switch error {
                case AppStore.StoreError.coded("not_found", _): // started anew
                    failures += 1
                    handed = 0
                    if failures < 3 { hear() } else { elsewhere(error.localizedDescription) }
                case AppStore.StoreError.coded("no_model", let why):
                    ComputerVoice.shared.gone(store)
                    elsewhere(why)
                case AppStore.StoreError.coded(_, let why), AppStore.StoreError.server(let why):
                    failures += 1
                    if failures < 2 { hear() } else { elsewhere(why) }
                case AppStore.StoreError.oldComputer(let why):
                    elsewhere(why)
                default: // no connection: said is kept, and goes there once it's back
                    let since = lostAt ?? .now
                    lostAt = since
                    waiting = true
                    if phase == .finishing, Date.now.timeIntervalSince(since) > 12 { return elsewhere(error.localizedDescription) }
                    try? await Task.sleep(for: .seconds(1))
                    if self.run == run { hear() }
                }
            }
        }
    }

    /// The computer can't: this device then, if its model is here and knows the language. Else the user is asked; the sound stays.
    private func elsewhere(_ why: String?) {
        failures = 0; waiting = false; lostAt = nil
        guard SpeechPlace.shared.spare else {
            mic?.stop()
            hearRest()
            phase = .finishing
            stuckWhy = why
            stuck = true
            return
        }
        Log.add("dictation: goes on on this device")
        by = .device
        handed = 0
        takeModel()
        hear()
    }

    /// What the microphone had and `hear` hasn't taken yet.
    private func hearRest() { all.append(mic?.take() ?? Data()) }

    /// After it failed: all of it once more, or what was understood until then.
    func again() {
        guard stuck else { return }
        stuck = false; stuckWhy = nil
        failures = 0
        hear()
    }

    func leave() {
        guard stuck else { return }
        onEnd?(heard)
        reset()
    }

    // MARK: Through the Mac (nobody's now)

    /// Sends what was captured since the last piece; the answer's text replaces what's shown
    /// (if no later piece's text came first: requests can overtake each other).
    private func flush(final: Bool) {
        pending.append(mic?.take() ?? Data())
        #if DEBUG
        pending.append(fromFile); fromFile = Data()
        #endif
        guard let id, let store else { return }
        if !final && pending.isEmpty { return }
        let offset = sent
        let audio = pending
        sent += pending.count
        pending = Data()
        let body: [String: Any] = ["offset": offset, "audio": audio.base64EncodedString(), "final": final]
        let sentAt = Date()
        Task {
            do {
                let d = try await store.call("POST", "/api/dictation/\(id)", body: body, timeout: final ? 60 : 20)
                guard let j = try JSONSerialization.jsonObject(with: d) as? [String: Any] else { return }
                let text = j["text"] as? String ?? ""
                if final {
                    guard phase == .finishing, self.id == id else { return }
                    onEnd?(text)
                    reset()
                    Haptics.done()
                } else if offset > applied, phase == .recording, self.id == id {
                    applied = offset
                    trips.append(Date().timeIntervalSince(sentAt))
                    // Several answers bring the same reading; `SteadyText` counts readings, so
                    // the same one counts again only after a while.
                    guard text != lastReading || Date().timeIntervalSince(lastRead) >= 0.5 else { return }
                    show(text)
                }
            } catch {
                guard self.id == id else { return }
                fail(error.localizedDescription)
            }
        }
    }
}

extension Dictation {
    /// A reading, held still.
    private func show(_ text: String) {
        lastReading = text
        lastRead = Date()
        steady.read(text)
        if steady.text != heard { heard = steady.text }
    }
}

#if DEBUG
/// How evenly the screen went while the model shared the graphics chip with it, for probe.log.
@MainActor private final class DictationFrames: NSObject {
    private var link: CADisplayLink?
    private var last = 0.0, all = 0, late = 0, worst = 0.0

    func begin() {
        end()
        last = 0; all = 0; late = 0; worst = 0
        link = CADisplayLink(target: self, selector: #selector(tick))
        link?.preferredFrameRateRange = .init(minimum: 60, maximum: 120, preferred: 120)
        link?.add(to: .main, forMode: .common)
    }

    func end() {
        guard link != nil else { return }
        link?.invalidate(); link = nil
        Log.probe(String(format: "speech: %d frames, %d later than 25 ms, the worst %.0f ms", all, late, worst * 1000))
    }

    @objc private func tick(_ l: CADisplayLink) {
        defer { last = l.timestamp }
        guard last > 0, UIApplication.shared.applicationState == .active else { return }
        let gap = l.timestamp - last
        all += 1
        if gap > 0.025 { late += 1 }
        worst = max(worst, gap)
    }
}
#endif

struct DictationError: LocalizedError { let errorDescription: String? }
