import AVFoundation
import Observation
import UIKit

/// Dictation: the microphone goes to the Mac in half-second pieces (16 kHz mono 16-bit PCM),
/// the Mac's Whisper answers each with the text so far (backend/dictation.go), so the text grows
/// in the panel over the composer (`DictationPanel`) while you speak. Stop sends the rest and
/// waits for the final, careful text, which goes into the field.
@MainActor @Observable
final class Dictation {
    enum Phase: Equatable { case idle, starting, recording, finishing }

    var phase: Phase = .idle
    /// Loudness of the last moment, 0...1, for the button's ring.
    var level: Float = 0
    var error: String?
    /// The text so far, for the panel: Whisper's readings, held still (`SteadyText`).
    private(set) var heard = ""
    @ObservationIgnored private var steady = SteadyText()
    private(set) var startedAt = Date()

    var active: Bool { phase != .idle }

    /// Reducing noise was asked for but didn't work, and the plain microphone took over.
    private(set) var noiseFailed = false
    /// Records through Apple's voice processing (calls use it): less music, TV and noise, and
    /// iOS offers its microphone modes, Voice Isolation among them. Off unless chosen: Whisper
    /// hears a clean room better as it is. Not on the Mac app.
    private(set) var reducesNoise = UserDefaults.standard.bool(forKey: "dictationReducesNoise")

    func setReducesNoise(_ on: Bool) {
        guard on != reducesNoise else { return }
        reducesNoise = on
        noiseFailed = false
        UserDefaults.standard.set(on, forKey: "dictationReducesNoise")
        Log.add("dictation: reduce background sound \(on)")
        guard engine != nil else { return }
        restartEngine(voice: on)
    }

    /// Changes how it records in the middle of a dictation; what's captured stays.
    private func restartEngine(voice: Bool) {
        stopEngine(keepSession: true)
        do { try startEngine(voice: voice) } catch {
            guard voice else { fail(error.localizedDescription); return }
            plainInstead(error.localizedDescription)
        }
    }

    private func plainInstead(_ why: String) {
        Log.add("dictation: voice processing given up (\(why)), the plain microphone instead")
        noiseFailed = true
        restartEngine(voice: false)
    }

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
    @ObservationIgnored nonisolated(unsafe) private var tapped = 0 // bytes from the microphone
    @ObservationIgnored private var voiceOn = false
    @ObservationIgnored private var heardBytes = 0     // `tapped` when it last grew
    @ObservationIgnored private var heardAt = Date()
    @ObservationIgnored private var configObserver: NSObjectProtocol?

    /// Starts. `onEnd` gets the text once, at the end: the final one, or after an error what
    /// was heard until then. Not after `cancel`.
    func start(store: AppStore, chat: String?, onEnd: @escaping (String) -> Void) {
        guard phase == .idle else { return }
        self.store = store
        self.onEnd = onEnd
        heard = ""
        steady = SteadyText()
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
                fail("Hegemon can't use the microphone. Allow it in Settings → Hegemon.")
                return
            }
            do {
                // The microphone starts at once; what it hears before the Mac answers waits in
                // `pending`, so the first words aren't lost to the round trip.
                lock.withLock { captured = Data() }
                if reducesNoise {
                    noiseFailed = false
                    restartEngine(voice: true)
                    guard phase != .idle else { return } // even the plain microphone failed
                } else {
                    try startEngine(voice: false)
                }
                phase = .recording
                timer = Timer.scheduledTimer(withTimeInterval: 0.5, repeats: true) { [weak self] _ in
                    MainActor.assumeIsolated { self?.checkVoice(); self?.flush(final: false) }
                }
                let d = try await store.call("POST", "/api/dictation", body: ["chat": chat ?? ""], timeout: 15)
                guard let j = try JSONSerialization.jsonObject(with: d) as? [String: Any], let id = j["id"] as? String else {
                    throw DictationError(errorDescription: "The Mac didn't start dictation")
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

    private func startEngine(voice: Bool) throws {
        #if DEBUG
        // -demoDictateFile <16 kHz mono wav>: the file instead of the microphone, at its pace
        // (for checking in the simulator without playing anything aloud).
        if let path = UserDefaults.standard.string(forKey: "demoDictateFile"),
           let wav = FileManager.default.contents(atPath: path), wav.count > 44 {
            var pcm = wav.dropFirst(44)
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
        if voice {
            try session.setCategory(.playAndRecord, mode: .voiceChat, options: [.allowBluetoothHFP, .defaultToSpeaker])
        } else {
            try session.setCategory(.record, mode: .measurement, options: [.allowBluetoothHFP])
        }
        try session.setActive(true)
        #endif
        let engine = AVAudioEngine()
        let input = engine.inputNode
        #if !targetEnvironment(macCatalyst)
        if voice {
            try input.setVoiceProcessingEnabled(true) // changes the format: before reading it
            input.voiceProcessingOtherAudioDuckingConfiguration = .init(enableAdvancedDucking: false, duckingLevel: .min)
            _ = engine.mainMixerNode // voice processing runs input and output together
        }
        #endif
        try installTap(on: input, voice: voice)
        engine.prepare()
        try engine.start()
        self.engine = engine
        voiceOn = voice
        guard voice else { return }
        heardAt = Date()
        heardBytes = lock.withLock { tapped }
        Log.add("dictation: voice processing on, mode \(Self.micMode)")
        // Starting voice processing changes the audio setup, and that stops the engine; so does
        // another microphone mode or a headset. The same engine goes on: building a new one
        // changed the setup again, twice a second, and nothing was ever heard (Dec 22).
        configObserver = NotificationCenter.default.addObserver(forName: .AVAudioEngineConfigurationChange, object: engine, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated {
                guard let self, self.engine === engine, self.phase == .recording, !engine.isRunning else { return }
                do {
                    engine.inputNode.removeTap(onBus: 0)
                    try self.installTap(on: engine.inputNode, voice: true)
                    engine.prepare()
                    try engine.start()
                    Log.add("dictation: the audio setup changed, goes on, mode \(Self.micMode)")
                } catch {
                    self.plainInstead(error.localizedDescription)
                }
            }
        }
    }

    /// No sound from voice processing for a while, whatever happened to it: the plain microphone.
    private func checkVoice() {
        guard voiceOn, engine != nil, phase == .recording else { return }
        let n = lock.withLock { tapped }
        if n > heardBytes { heardBytes = n; heardAt = Date(); return }
        if Date().timeIntervalSince(heardAt) > 2 { plainInstead("no sound for 2 s") }
    }

    private func installTap(on input: AVAudioInputNode, voice: Bool) throws {
        let tapFormat = input.outputFormat(forBus: 0)
        // Voice processing may give several channels, the clean voice in the first.
        let first = voice && tapFormat.channelCount > 1
        guard let inFormat = first ? AVAudioFormat(standardFormatWithSampleRate: tapFormat.sampleRate, channels: 1) : tapFormat else {
            throw DictationError(errorDescription: "No microphone")
        }
        guard inFormat.sampleRate > 0,
              let outFormat = AVAudioFormat(commonFormat: .pcmFormatInt16, sampleRate: 16000, channels: 1, interleaved: true),
              let converter = AVAudioConverter(from: inFormat, to: outFormat) else {
            throw DictationError(errorDescription: "No microphone")
        }
        if voice { Log.add("dictation: \(tapFormat.channelCount) ch \(Int(tapFormat.sampleRate)) Hz") }
        input.installTap(onBus: 0, bufferSize: 2048, format: tapFormat) { [weak self] tapBuf, _ in
            guard let self else { return }
            var buf = tapBuf
            if first {
                guard let from = tapBuf.floatChannelData?[0],
                      let mono = AVAudioPCMBuffer(pcmFormat: inFormat, frameCapacity: tapBuf.frameLength),
                      let to = mono.floatChannelData?[0] else { return }
                let step = tapBuf.stride
                for i in 0..<Int(tapBuf.frameLength) { to[i] = from[i * step] }
                mono.frameLength = tapBuf.frameLength
                buf = mono
            }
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
            self.lock.withLock { self.captured.append(data); self.tapped += data.count }
            let lvl = min(1, Float(peak) / 12000)
            DispatchQueue.main.async { self.level = self.level * 0.5 + lvl * 0.5 }
        }
    }

    /// iOS's microphone mode in use, by name.
    static var micMode: String {
        switch AVCaptureDevice.activeMicrophoneMode {
        case .voiceIsolation: "Voice Isolation"
        case .wideSpectrum: "Wide Spectrum"
        default: "Standard"
        }
    }

    /// iOS's own panel with the microphone modes: an app can open it but not choose.
    static func showMicModes() { AVCaptureDevice.showSystemUserInterface(.microphoneModes) }

    private func stopEngine(keepSession: Bool = false) {
        voiceOn = false
        if let o = configObserver { NotificationCenter.default.removeObserver(o); configObserver = nil }
        engine?.inputNode.removeTap(onBus: 0)
        engine?.stop()
        engine = nil
        #if !targetEnvironment(macCatalyst)
        if !keepSession { try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation) }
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
