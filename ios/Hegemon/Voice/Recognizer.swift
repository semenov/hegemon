import CoreML
import Foundation

/// Speech to text on this device (docs/dictation.md, On the device): the model, held between dictations, and the quiet
/// gate. The text is the model's own, no word is put right after it (the user, Dec 27). On a thread of its own: a step takes 40 ms, loading seconds.
actor Recognizer {
    static let shared = Recognizer()
    private let queue = DispatchSerialQueue(label: "ai.semenov.hegemon.recognizer", qos: .userInitiated)
    nonisolated var unownedExecutor: UnownedSerialExecutor { queue.asUnownedSerialExecutor() }

    /// The graphics chip, which iOS takes away from an app that isn't on the screen; then the processor goes on, slower.
    enum Chip { case graphics, processor }

    private var engine: GigaAMEngine?
    private var chip = Chip.graphics
    private var gate = VoiceGate()

    func prepare(_ folder: URL, _ on: Chip) throws {
        #if targetEnvironment(simulator)
        let on = Chip.processor // its graphics chip isn't for Core ML
        #endif
        if engine != nil, chip == on { return }
        let t = Date()
        let c = MLModelConfiguration()
        c.computeUnits = on == .graphics ? .cpuAndGPU : .cpuOnly
        let model = try MLModel(contentsOf: folder.appendingPathComponent("step.mlmodelc"), configuration: c)
        let loaded = Date()
        if let engine { engine.model = model } else { engine = try GigaAMEngine(aux: GigaAuxWeights(folder), model: model) }
        chip = on
        Log.add(String(format: "speech: the model on the %@: loaded in %.2f s, ready in %.2f; %@",
                       on == .graphics ? "graphics chip" : "processor", loaded.timeIntervalSince(t), Date().timeIntervalSince(t), Memory.said))
    }

    /// How long a step takes here, ms, by a few of silence: right after the download, before anybody speaks.
    func pace() throws -> Double? { try engine?.pace() }
    /// The same of the last dictation; nil if it was too short to say, or not on the graphics chip.
    private(set) var lastPace: Double?

    /// The next piece of a dictation, 16 kHz mono 16-bit; `first` begins one. All of its text so far.
    func hear(_ pcm: Data, first: Bool, last: Bool, _ folder: URL, _ on: Chip) throws -> String {
        try prepare(folder, on)
        #if DEBUG
        try trouble(on)
        #endif
        guard let engine else { throw GigaError("no model") }
        if first {
            try engine.reset()
            gate = VoiceGate()
        }
        try engine.feed(gate.feed(pcm))
        // The end apart, as steno does it: a pause inside a last piece that is long (heard again, or a model that was late) keeps its silence.
        if last { try engine.feed(gate.feed(Data(), last: true), final: true) }
        if last { lastPace = on == .graphics && engine.steps >= 3 ? engine.stepSeconds / Double(engine.steps) * 1000 : nil }
        if last, engine.steps > 0 {
            Log.add(String(format: "speech: %d steps, %.0f ms each; %@", engine.steps, engine.stepSeconds / Double(engine.steps) * 1000, Memory.said))
        }
        return engine.text.trimmingCharacters(in: .whitespacesAndNewlines)
    }

    #if DEBUG
    /// -speechFails <n>: n pieces fail, from the tenth on; -speechSlow YES: each on the graphics chip takes half a second, so that leaving the app
    /// falls into one.
    private var pieces = 0, failed = 0
    private func trouble(_ on: Chip) throws {
        pieces += 1
        if on == .graphics, UserDefaults.standard.bool(forKey: "speechSlow") { Thread.sleep(forTimeInterval: 0.5) }
        if pieces >= 10, failed < UserDefaults.standard.integer(forKey: "speechFails") { failed += 1; throw GigaError("a failure for the test") }
    }
    #endif

    #if DEBUG
    /// -demoHear <a folder with 16 kHz mono wavs> -demoHearOut <file> [-demoHearModel <the model's folder>] [-demoHearOn processor]: hears each
    /// as a dictation does, in pieces of 0.15 s, before there's a window or a connection, writes a line per file, "<name>\t<text>", and
    /// quits. Two builds' texts are compared so.
    nonisolated static func trial() {
        let d = UserDefaults.standard
        guard let from = d.string(forKey: "demoHear"), let out = d.string(forKey: "demoHearOut") else { return }
        let folder = d.string(forKey: "demoHearModel").map { URL(fileURLWithPath: $0) } ?? VoiceModel.folder
        let on = d.string(forKey: "demoHearOn") == "processor" ? Chip.processor : .graphics
        let wait = DispatchSemaphore(value: 0)
        Task.detached {
            var said: [String] = []
            func say(_ s: String) { said.append(s); try? (said.joined(separator: "\n") + "\n").write(toFile: out, atomically: true, encoding: .utf8) }
            say("# before: \(Memory.said)")
            let names = ((try? FileManager.default.contentsOfDirectory(atPath: from)) ?? []).filter { $0.hasSuffix(".wav") }.sorted()
            var sound = 0.0, spent = 0.0
            for n in names {
                guard let wav = FileManager.default.contents(atPath: from + "/" + n), wav.count > 44 else { continue }
                let pcm = Data(wav.dropFirst(44)), t = Date()
                var at = 0, text = ""
                do {
                    while at < pcm.count {
                        let to = min(pcm.count, at + 4800)
                        text = try await shared.hear(Data(pcm[at..<to]), first: at == 0, last: to == pcm.count, folder, on)
                        at = to
                    }
                    say("\(n)\t\(text)")
                } catch { say("\(n)\t! \(error)") }
                sound += Double(pcm.count) / 32000; spent += Date().timeIntervalSince(t)
            }
            say(String(format: "# %.0f s of sound in %.1f s; %@", sound, spent, Memory.said))
            await shared.release()
            try? await Task.sleep(for: .seconds(2))
            say("# released: \(Memory.said)")
            wait.signal()
        }
        wait.wait()
        exit(0)
    }
    #endif

    /// Out of memory; the next dictation loads it again (0.5 s).
    func release() {
        guard engine != nil else { return }
        engine = nil
        Log.add("speech: the model is out of memory; \(Memory.said)")
    }
}

/// What this app holds: iOS counts the first number, the model's weights are mostly in the second.
enum Memory {
    /// MB this app may still take, by iOS's word.
    static var left: Int {
        #if DEBUG
        if let mb = UserDefaults.standard.string(forKey: "speechMemory").flatMap(Int.init) { return mb } // -speechMemory <MB>
        #endif
        #if targetEnvironment(macCatalyst) || targetEnvironment(simulator)
        return .max
        #else
        return os_proc_available_memory() >> 20
        #endif
    }
    static var said: String {
        var i = task_vm_info_data_t(), n = mach_msg_type_number_t(MemoryLayout<task_vm_info_data_t>.size / MemoryLayout<natural_t>.size)
        let r = withUnsafeMutablePointer(to: &i) { p in
            p.withMemoryRebound(to: integer_t.self, capacity: Int(n)) { task_info(mach_task_self_, task_flavor_t(TASK_VM_INFO), $0, &n) }
        }
        guard r == KERN_SUCCESS else { return "" }
        #if targetEnvironment(macCatalyst)
        return "memory \(i.phys_footprint >> 20) MB"
        #else
        return "memory \(i.phys_footprint >> 20) MB, resident \(i.resident_size >> 20), left \(os_proc_available_memory() >> 20)"
        #endif
    }
}
