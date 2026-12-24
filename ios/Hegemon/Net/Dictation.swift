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
    @ObservationIgnored private var engine: AVAudioEngine?
    @ObservationIgnored private var pending = Data()   // captured, not sent yet
    @ObservationIgnored private var sent = 0           // bytes sent
    @ObservationIgnored private var applied = -1       // the latest piece whose text is shown
    @ObservationIgnored private var timer: Timer?
    @ObservationIgnored private var onEnd: ((String) -> Void)?
    @ObservationIgnored private let lock = NSLock()
    @ObservationIgnored nonisolated(unsafe) private var captured = Data() // filled on the audio thread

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
        Task {
            guard await AVAudioApplication.requestRecordPermission() else {
                fail(tr("Hegemon can't use the microphone. Allow it in Settings → Hegemon.", "У Hegemon нет доступа к микрофону. Разрешите его в «Настройки → Hegemon»."))
                return
            }
            do {
                // The microphone starts at once; what it hears before the Mac answers waits in
                // `pending`, so the first words aren't lost to the round trip.
                try startEngine()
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
                fail(error.localizedDescription)
            }
        }
    }

    /// Stops the microphone and waits for the final text.
    func finish() {
        guard phase == .recording else { if phase == .starting { cancel() }; return }
        phase = .finishing
        Haptics.tap()
        stopEngine()
        if id != nil { flush(final: true) } // else when the Mac answers
    }

    /// Stops without waiting for the text (leaving the chat, an error).
    func cancel() {
        let wasID = id
        stopEngine()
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

    // MARK: Microphone

    private func startEngine() throws {
        #if DEBUG
        // -demoDictateFile <16 kHz mono wav>: the file instead of the microphone, at its pace
        // (for checking in the simulator without playing anything aloud).
        if let path = UserDefaults.standard.string(forKey: "demoDictateFile"),
           let wav = FileManager.default.contents(atPath: path), wav.count > 44 {
            var pcm = wav.dropFirst(44)
            lock.withLock { captured = Data() }
            Timer.scheduledTimer(withTimeInterval: 0.1, repeats: true) { [weak self] t in
                MainActor.assumeIsolated {
                    guard let self, self.phase == .recording || self.phase == .starting, !pcm.isEmpty else { t.invalidate(); return }
                    let n = min(3200, pcm.count)
                    let piece = pcm.prefix(n)
                    pcm = pcm.dropFirst(n)
                    self.lock.withLock { self.captured.append(piece) }
                    self.level = Float.random(in: 0.2...0.9)
                }
            }
            return
        }
        #endif
        #if !targetEnvironment(macCatalyst)
        let session = AVAudioSession.sharedInstance()
        try session.setCategory(.record, mode: .measurement, options: [.allowBluetoothHFP])
        try session.setActive(true)
        #endif
        let engine = AVAudioEngine()
        let input = engine.inputNode
        let inFormat = input.outputFormat(forBus: 0)
        guard inFormat.sampleRate > 0,
              let outFormat = AVAudioFormat(commonFormat: .pcmFormatInt16, sampleRate: 16000, channels: 1, interleaved: true),
              let converter = AVAudioConverter(from: inFormat, to: outFormat) else {
            throw DictationError(errorDescription: tr("No microphone", "Нет микрофона"))
        }
        lock.withLock { captured = Data() }
        input.installTap(onBus: 0, bufferSize: 2048, format: inFormat) { [weak self] buf, _ in
            guard let self else { return }
            let ratio = outFormat.sampleRate / inFormat.sampleRate
            let cap = AVAudioFrameCount(Double(buf.frameLength) * ratio) + 32
            guard let out = AVAudioPCMBuffer(pcmFormat: outFormat, frameCapacity: cap) else { return }
            var given = false
            converter.convert(to: out, error: nil) { _, status in
                if given { status.pointee = .noDataNow; return nil }
                given = true
                status.pointee = .haveData
                return buf
            }
            guard out.frameLength > 0, let p = out.int16ChannelData?[0] else { return }
            let n = Int(out.frameLength)
            var peak: Int32 = 0
            for i in 0..<n { peak = max(peak, abs(Int32(p[i]))) }
            let data = Data(bytes: p, count: n * 2)
            self.lock.withLock { self.captured.append(data) }
            let lvl = min(1, Float(peak) / 12000)
            DispatchQueue.main.async { self.level = self.level * 0.5 + lvl * 0.5 }
        }
        engine.prepare()
        try engine.start()
        self.engine = engine
    }

    private func stopEngine() {
        engine?.inputNode.removeTap(onBus: 0)
        engine?.stop()
        engine = nil
        #if !targetEnvironment(macCatalyst)
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        #endif
    }

    // MARK: Sending

    /// Sends what was captured since the last piece; the answer's text replaces what's shown
    /// (if no later piece's text came first: requests can overtake each other).
    private func flush(final: Bool) {
        let chunk = lock.withLock { () -> Data in let c = captured; captured = Data(); return c }
        pending.append(chunk)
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
