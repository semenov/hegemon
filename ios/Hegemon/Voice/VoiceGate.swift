import Foundation

/// While nobody speaks near the microphone, the sound doesn't go to the model: steno's gate.go in Swift, step for step (from ~/Dev/steno/iphone-demo).

final class VoiceGate {
    static let sampleRate = 16000
    static let bytesPerSec = 32000
    static let gateFrame = 3200          // 0.1 s
    static let gateClick = 2 * 3200      // 0.2 s
    static let defaultLevel = -50.0      // dB
    static let gateLead = 3 * 3200       // 0.3 s
    static let gateTail = 8              // 0.8 s
    static let gateHush = 10             // 1.0 s pure silence

    private let level: Double
    private var buf = Data()
    private var at = 0
    private var sent = 0
    private var quiet = gateTail
    private var opened = false

    init(level: Double = VoiceGate.defaultLevel) {
        self.level = level
    }

    func reset() {
        buf.removeAll(keepingCapacity: true)
        at = 0
        sent = 0
        quiet = Self.gateTail
        opened = false
    }

    func feed(_ chunk: Data, last: Bool = false) -> Data {
        if !chunk.isEmpty {
            buf.append(chunk)
        }
        var out = Data()
        while at < buf.count {
            var end = at + Self.gateFrame
            if end > buf.count {
                if !last { break }
                end = buf.count
            }
            if at >= Self.gateClick && Self.loudness(buf, from: at, to: end) >= level {
                opened = true
                quiet = 0
                let from = max(sent, at - Self.gateLead)
                out.append(buf.subdata(in: from..<end))
                sent = end
            } else {
                quiet += 1
                if quiet <= Self.gateTail && opened {
                    out.append(buf.subdata(in: sent..<end))
                    sent = end
                } else if opened && !last && quiet <= Self.gateTail + Self.gateHush {
                    out.append(Data(count: Self.gateFrame))
                }
            }
            at = end
        }
        if last && !opened {
            out.append(buf)
        }
        return out
    }

    static func loudness(_ data: Data, from: Int = 0, to: Int? = nil) -> Double {
        let end = to ?? data.count
        let n = (end - from) / 2
        guard n > 0 else { return -120.0 }
        var sum = 0.0
        data.withUnsafeBytes { raw in
            let base = raw.baseAddress!.advanced(by: from).assumingMemoryBound(to: Int16.self)
            for i in 0..<n {
                let v = Double(Int16(littleEndian: base[i])) / 32768.0
                sum += v * v
            }
        }
        return 10.0 * log10(sum / Double(n) + 1e-12)
    }
}
