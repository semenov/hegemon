import AVFoundation
import Observation
import UIKit

/// Dictation: the microphone goes to the Mac in small pieces (`Dictation.step`, 16 kHz mono 16-bit PCM),
/// the Mac answers each with the text so far (GigaAM or Whisper, both on the Mac,
/// backend/dictation.go), so the text grows
/// in the composer's box (`DictationText`) while you speak. Stop sends the rest and
/// waits for the final, careful text, which goes into the field.
@MainActor @Observable
final class Dictation {
    /// How often a piece goes, and so how often the Mac is asked for the text: a word waits half
    /// of it on the way there and half on the way back. At 0.5 s that was half a second.
    private static let step: TimeInterval = 0.15

    enum Phase: Equatable { case idle, starting, recording, finishing }

    var phase: Phase = .idle
    /// Loudness of the last moment, 0...1, for the button's ring.
    var level: Float = 0
    var error: String?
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
                fail(tr("Hegemon can't use the microphone. Allow it in Settings → Hegemon.", "У Hegemon нет доступа к микрофону. Разрешите его в «Настройки → Hegemon»."))
                return
            }
            do {
                // The microphone starts at once; what it hears before the Mac answers waits in
                // `pending`, so the first words aren't lost to the round trip.
                if !startFile() { try await mic.start() }
                guard self.mic === mic else { return }
                phase = .recording
                timer = Timer.scheduledTimer(withTimeInterval: Self.step, repeats: true) { [weak self] _ in
                    MainActor.assumeIsolated { self?.flush(final: false) }
                }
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
        if id != nil { flush(final: true) } // else when the Mac answers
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

    // MARK: Sending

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
                    lastReading = text
                    lastRead = Date()
                    steady.read(text)
                    if steady.text != heard { heard = steady.text }
                }
            } catch {
                guard self.id == id else { return }
                fail(error.localizedDescription)
            }
        }
    }
}

struct DictationError: LocalizedError { let errorDescription: String? }
