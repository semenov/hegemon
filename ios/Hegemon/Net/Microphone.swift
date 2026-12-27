import AVFoundation
#if targetEnvironment(macCatalyst)
import CoreAudio
#endif
import UIKit

/// The microphone for dictation, as 16 kHz mono 16-bit PCM. If one way of opening it fails, or gives no
/// sound, the next is tried (`ways`) before anybody sees an error; docs/dictation.md, The microphone on the Mac.
/// One for each dictation.
@MainActor
final class Microphone {
    enum Way {
        case engine               // AVAudioEngine, the system's default microphone
        #if targetEnvironment(macCatalyst)
        case device(MacMicrophone) // a particular one, straight from the Mac's hardware layer, past the audio session
        #endif

        var name: String {
            switch self {
            case .engine: "engine"
            #if targetEnvironment(macCatalyst)
            case .device(let d): "device \(d.name)"
            #endif
            }
        }
    }

    /// Nothing worked, or it broke while recording and couldn't be opened again.
    var onFail: ((String) -> Void)?
    private let sink: Sink
    private var engine: AVAudioEngine?
    #if targetEnvironment(macCatalyst)
    private var device: (AudioObjectID, AudioDeviceIOProcID)?
    #endif
    private var on = false
    private var at = 0 // which of the ways is open
    private var watch: Task<Void, Never>?
    #if DEBUG
    var only: [Way]? // for the trial
    #endif

    init(level: @escaping @MainActor (Float) -> Void) { sink = Sink(level: level) }

    /// What was heard since the last call.
    func take() -> Data { sink.take() }

    func start() async throws {
        on = true
        try await open(from: 0)
        #if targetEnvironment(macCatalyst)
        watch = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(0.25))
                guard let self, self.on, !Task.isCancelled else { return }
                await self.check()
            }
        }
        #endif
    }

    func stop() {
        guard on else { return }
        on = false
        watch?.cancel(); watch = nil
        close()
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }

    // MARK: Opening

    private func ways() -> [Way] {
        #if DEBUG
        if let only { return only }
        #endif
        #if targetEnvironment(macCatalyst)
        // The engine twice: a device that is just being changed is there a moment later.
        return [.engine, .engine] + MacMicrophone.all().map { .device($0) }
        #else
        return [.engine, .engine]
        #endif
    }

    private static var present: Bool {
        #if targetEnvironment(macCatalyst)
        !MacMicrophone.all().isEmpty
        #else
        AVAudioSession.sharedInstance().isInputAvailable
        #endif
    }

    private func open(from first: Int) async throws {
        var last: Error?
        for (i, way) in ways().enumerated().dropFirst(first) {
            if i > first { try? await Task.sleep(for: .seconds(0.25)) }
            guard on else { throw CancellationError() }
            do {
                sink.begin()
                switch way {
                case .engine: try openEngine()
                #if targetEnvironment(macCatalyst)
                case .device(let d): try openDevice(d)
                #endif
                }
                guard on else { close(); throw CancellationError() }
                at = i
                if i > 0 { Log.add("microphone: open by way \(i), \(way.name)") }
                return
            } catch {
                close()
                if error is CancellationError { throw error }
                last = error
                Log.add("microphone: way \(i), \(way.name): \(Self.said(error))")
            }
        }
        guard Self.present else { throw DictationError(errorDescription: tr("No microphone", "Нет микрофона")) }
        throw DictationError(errorDescription: Self.didNotStart(last.map(Self.code) ?? "no sound"))
    }

    private static func didNotStart(_ code: String) -> String {
        tr("The microphone is there, but it didn't turn on (\(code)). Try once more, or pick another one in the system's sound settings.",
           "Микрофон есть, но не включился (\(code)). Попробуйте ещё раз или выберите другой в настройках звука системы.")
    }

    private static func code(_ e: Error) -> String { (e as? Failed)?.code ?? "\((e as NSError).code)" }
    private static func said(_ e: Error) -> String {
        if let f = e as? Failed { return "\(f.what) (\(f.code))" }
        let n = e as NSError
        return "\(n.domain) \(n.code) \(n.localizedDescription)"
    }

    private struct Failed: Error { let code: String, what: String }

    private func openEngine() throws {
        let began = Date()
        // On the Mac too: without a category the session is for playing only, and the engine has no input
        // at all (rate 0, "AUIOBase Initialize error=-50" in the system's log; macOS 27).
        let session = AVAudioSession.sharedInstance()
        #if targetEnvironment(macCatalyst)
        try session.setCategory(.record, mode: .default)
        #else
        // The device's own microphone (or one on a wire), also with AirPods in: through Bluetooth a voice comes as on a telephone, and the
        // switch to it takes the beginning. As in Steno Lab, whose text the user found better (Dec 27).
        try session.setCategory(.record, mode: .measurement, options: [])
        #endif
        try session.setActive(true)
        try openEngineAsIs(began)
    }

    private func openEngineAsIs(_ began: Date = .now) throws {
        let engine = AVAudioEngine()
        self.engine = engine
        let input = engine.inputNode
        let format = input.outputFormat(forBus: 0)
        guard format.sampleRate > 0, format.channelCount > 0 else {
            throw Failed(code: "0 Hz", what: "the engine has no input: \(format)")
        }
        let sink = sink
        input.installTap(onBus: 0, bufferSize: 2048, format: format) { buf, _ in sink.add(buf) }
        engine.prepare()
        try engine.start()
        let from = AVAudioSession.sharedInstance().currentRoute.inputs.map(\.portType.rawValue).joined(separator: ", ")
        Log.add(String(format: "microphone: %@, %.0f Hz, open in %.2f s", from, format.sampleRate, Date().timeIntervalSince(began)))
    }

    #if targetEnvironment(macCatalyst)
    private func openDevice(_ d: MacMicrophone) throws {
        func check(_ status: OSStatus, _ what: String) throws {
            guard status == noErr else { throw Failed(code: "\(status)", what: what) }
        }
        var asbd = AudioStreamBasicDescription()
        var size = UInt32(MemoryLayout.size(ofValue: asbd))
        var at = AudioObjectPropertyAddress(mSelector: kAudioDevicePropertyStreamFormat, mScope: kAudioObjectPropertyScopeInput, mElement: kAudioObjectPropertyElementMain)
        try check(AudioObjectGetPropertyData(d.id, &at, 0, nil, &size, &asbd), "no format")
        guard let format = AVAudioFormat(streamDescription: &asbd) else { throw Failed(code: "format", what: "a format that can't be read: \(asbd)") }
        let sink = sink
        var proc: AudioDeviceIOProcID?
        try check(AudioDeviceCreateIOProcIDWithBlock(&proc, d.id, DispatchQueue(label: "microphone")) { _, input, _, _, _ in
            if let buf = AVAudioPCMBuffer(pcmFormat: format, bufferListNoCopy: input) { sink.add(buf) }
        }, "can't be read")
        guard let proc else { throw Failed(code: "proc", what: "can't be read") }
        device = (d.id, proc)
        try check(AudioDeviceStart(d.id, proc), "didn't start")
    }
    #endif

    private func close() {
        engine?.inputNode.removeTap(onBus: 0)
        engine?.stop()
        engine = nil
        #if targetEnvironment(macCatalyst)
        if let (id, proc) = device { AudioDeviceStop(id, proc); AudioDeviceDestroyIOProcID(id, proc) }
        device = nil
        #endif
    }

    // MARK: Sound that stops coming

    /// The Mac's: headphones pulled out or a new default device stop the engine without a word. With no sound it's opened
    /// again: from the first way if there was sound before, else by the next. As long as sound comes, nothing is touched.
    private func check() async {
        let quiet = sink.quiet
        guard quiet.time > (quiet.heard ? 0.7 : 1.5) else { return }
        Log.add(String(format: "microphone: %@ for %.1f s, opening again", quiet.heard ? "sound stopped" : "no sound at all", quiet.time))
        close()
        do { try await open(from: quiet.heard ? 0 : at + 1) } catch {
            guard on else { return }
            stop()
            onFail?(error.localizedDescription)
        }
    }

    // MARK: The sound

    /// Fed on the audio threads.
    private final class Sink: @unchecked Sendable {
        private static let to = AVAudioFormat(commonFormat: .pcmFormatInt16, sampleRate: 16000, channels: 1, interleaved: true)!
        private let level: @MainActor (Float) -> Void
        private let lock = NSLock()
        private var data = Data()
        private var converter: AVAudioConverter?
        private var last = ProcessInfo.processInfo.systemUptime
        private var heard = false // since `begin`

        init(level: @escaping @MainActor (Float) -> Void) { self.level = level }

        func begin() { lock.withLock { last = ProcessInfo.processInfo.systemUptime; heard = false; converter = nil } }
        func take() -> Data { lock.withLock { let d = data; data = Data(); return d } }
        var quiet: (time: TimeInterval, heard: Bool) { lock.withLock { (ProcessInfo.processInfo.systemUptime - last, heard) } }

        func add(_ buf: AVAudioPCMBuffer) {
            let peak: Int32? = lock.withLock {
                if converter?.inputFormat != buf.format {
                    converter = AVAudioConverter(from: buf.format, to: Self.to)
                    if buf.format.channelCount > 2 { converter?.channelMap = [0] } // no rule for mixing these
                }
                guard let converter else { return nil }
                let cap = AVAudioFrameCount(Double(buf.frameLength) * Self.to.sampleRate / buf.format.sampleRate) + 32
                guard let out = AVAudioPCMBuffer(pcmFormat: Self.to, frameCapacity: cap) else { return nil }
                var given = false
                converter.convert(to: out, error: nil) { _, status in
                    if given { status.pointee = .noDataNow; return nil }
                    given = true
                    status.pointee = .haveData
                    return buf
                }
                guard out.frameLength > 0, let p = out.int16ChannelData?[0] else { return nil }
                let n = Int(out.frameLength)
                var peak: Int32 = 0
                for i in 0..<n { peak = max(peak, abs(Int32(p[i]))) }
                data.append(Data(bytes: p, count: n * 2))
                last = ProcessInfo.processInfo.systemUptime
                heard = true
                return peak
            }
            guard let peak else { return }
            DispatchQueue.main.async { [level] in MainActor.assumeIsolated { level(min(1, Float(peak) / 12000)) } }
        }
    }

    #if DEBUG
    // MARK: Trial

    /// -demoMic <file>: opens the microphone in every way at the start, before there is a window or a connection, writes how
    /// much sound came and how loud (never the sound itself) and quits. For the Mac: a dictation can't be pressed there by a test.
    static func trial() {
        guard let path = UserDefaults.standard.string(forKey: "demoMic") else { return }
        var said: [String] = [], done = false
        func say(_ s: String) { said.append(s); try? said.joined(separator: "\n").write(toFile: path, atomically: true, encoding: .utf8) }
        func hear(_ name: String, _ ways: [Way]?, for time: Double = 1.5, then: ((Microphone) -> Void)? = nil) async {
            let mic = Microphone { _ in }
            mic.only = ways
            mic.onFail = { say("  \(name): failed later: \($0)") }
            let t = Date()
            do { try await mic.start() } catch { say("\(name): \(error.localizedDescription)"); mic.stop(); return }
            let opened = Date().timeIntervalSince(t)
            func part(_ what: String) async {
                try? await Task.sleep(for: .seconds(time))
                let d = mic.take()
                let loud = d.withUnsafeBytes { $0.bindMemory(to: Int16.self).map { abs(Int32($0)) }.max() ?? 0 }
                say(String(format: "%@: way %d, opened in %.2f s, %.2f s of sound in %.1f, peak %d", what, mic.at, opened, Double(d.count) / 32000, time, loud))
            }
            await part(name)
            if let then { then(mic); await part(name + ", after"); await part(name + ", later") }
            mic.stop()
        }
        Task { @MainActor in
            let session = AVAudioSession.sharedInstance()
            say("permission \(AVAudioApplication.shared.recordPermission.rawValue), category \(session.category.rawValue)")
            #if targetEnvironment(macCatalyst)
            say("devices: " + MacMicrophone.all().map { "\($0.name)\($0.phone ? " (iPhone)" : "")" }.joined(separator: ", "))
            #endif
            let bare = Microphone { _ in } // as before Dec 27
            do { try bare.openEngineAsIs(); say("no category: opened") } catch { say("no category: \(Microphone.said(error))") }
            bare.close()
            await hear("as dictation", nil)
            await hear("once more", nil)
            #if targetEnvironment(macCatalyst)
            for d in MacMicrophone.all() where !d.phone { // the iPhone's would wake the phone
                await hear("device", [.device(d)])
                await hear("the first two fail", [.device(.init(id: 999_999, name: "none", phone: false)), .device(.init(id: 999_998, name: "none", phone: false)), .device(d)])
            }
            await hear("all fail", [.device(.init(id: 999_999, name: "none", phone: false))])
            await hear("engine cut off", nil) { $0.engine?.stop() }
            #endif
            // After the app has played something: silence, through a session for playing.
            try? session.setCategory(.playback)
            try? session.setActive(true)
            let play = AVAudioEngine(), node = AVAudioPlayerNode()
            play.attach(node)
            let f = AVAudioFormat(standardFormatWithSampleRate: 48000, channels: 2)!
            play.connect(node, to: play.mainMixerNode, format: f)
            do {
                try play.start()
                let b = AVAudioPCMBuffer(pcmFormat: f, frameCapacity: 24000)!
                b.frameLength = 24000
                node.scheduleBuffer(b, completionHandler: nil)
                node.play()
                try? await Task.sleep(for: .seconds(0.6))
                play.stop()
                say("played")
            } catch { say("playing: \(error)") }
            await hear("after playing", nil)
            say("end")
            done = true
        }
        while !done { RunLoop.main.run(until: Date().addingTimeInterval(0.05)) }
        exit(0)
    }
    #endif
}

#if targetEnvironment(macCatalyst)
/// A microphone of the Mac. AVCaptureDevice and the audio session know there only "Microphone", the default one.
struct MacMicrophone {
    let id: AudioObjectID
    let name: String
    let phone: Bool // an iPhone's, by Continuity

    /// The default one first, whatever it is; then real ones, an iPhone's last, since using it takes the phone. No virtual
    /// ones (a sound cable of some app): they'd record silence instead of saying what's wrong.
    static func all() -> [MacMicrophone] {
        let system = AudioObjectID(kAudioObjectSystemObject)
        let first = read(system, kAudioHardwarePropertyDefaultInputDevice).first ?? 0
        let phones = [kAudioDeviceTransportTypeContinuityCaptureWired, kAudioDeviceTransportTypeContinuityCaptureWireless]
        let real = [kAudioDeviceTransportTypeBuiltIn, kAudioDeviceTransportTypeUSB, kAudioDeviceTransportTypeBluetooth, kAudioDeviceTransportTypeBluetoothLE] + phones
        return read(system, kAudioHardwarePropertyDevices).compactMap { id -> (Int, MacMicrophone)? in
            guard !read(id, kAudioDevicePropertyStreams, kAudioObjectPropertyScopeInput).isEmpty else { return nil }
            let kind = read(id, kAudioDevicePropertyTransportType).first ?? 0
            guard id == first || real.contains(kind) else { return nil }
            let phone = phones.contains(kind)
            return (id == first ? 0 : phone ? 2 : 1, MacMicrophone(id: id, name: name(id), phone: phone))
        }.sorted { $0.0 < $1.0 }.map(\.1)
    }

    private static func read(_ id: AudioObjectID, _ what: AudioObjectPropertySelector, _ scope: AudioObjectPropertyScope = kAudioObjectPropertyScopeGlobal) -> [UInt32] {
        var at = AudioObjectPropertyAddress(mSelector: what, mScope: scope, mElement: kAudioObjectPropertyElementMain)
        var size: UInt32 = 0
        guard AudioObjectGetPropertyDataSize(id, &at, 0, nil, &size) == noErr, size >= 4 else { return [] }
        var values = [UInt32](repeating: 0, count: Int(size) / 4)
        guard AudioObjectGetPropertyData(id, &at, 0, nil, &size, &values) == noErr else { return [] }
        return Array(values.prefix(Int(size) / 4))
    }

    private static func name(_ id: AudioObjectID) -> String {
        var at = AudioObjectPropertyAddress(mSelector: kAudioObjectPropertyName, mScope: kAudioObjectPropertyScopeGlobal, mElement: kAudioObjectPropertyElementMain)
        var name: Unmanaged<CFString>?
        var size = UInt32(MemoryLayout<Unmanaged<CFString>?>.size)
        guard AudioObjectGetPropertyData(id, &at, 0, nil, &size, &name) == noErr, let name else { return "\(id)" }
        return name.takeRetainedValue() as String
    }
}
#endif
