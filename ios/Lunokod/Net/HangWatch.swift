import Foundation
import os

#if DEBUG
/// The main thread doesn't answer: where it is, into the phone's probe log while it hangs (hgm-gc4zcs, Dec 29: the app froze for good, the log ended
/// before it and iOS's reports have one stack each). After 2 s 20 stacks are taken in a second; again after 10 s, 30 s. Read it with `grep -A40 'hang:'`.
/// The system's own functions have no names on a phone: "UIKitCore+0x5b0f4" is read by atos with the symbols in Xcode's iOS DeviceSupport.
enum HangWatch {
    private struct State {
        var beat: UInt64 = 0
        var did: [String: Int] = [:]
        var place = ""
        var asleep = false
    }
    private static let state = OSAllocatedUnfairLock(initialState: State())
    private static let depth = 90, shots = 20
    private static let after: [UInt64] = [2000, 10_000, 30_000]
    nonisolated(unsafe) private static var main: thread_t = 0

    /// Our own code that ran since the main thread last answered.
    static func note(_ what: String) { state.withLock { $0.did[what, default: 0] += 1 } }
    /// What the screen was in, told by the one that draws it.
    static func at(_ place: String) { state.withLock { $0.place = place } }
    /// In the background the app is stopped, which is no hang.
    static func sleeps(_ on: Bool) { state.withLock { $0.asleep = on; $0.beat = now } }

    private static var now: UInt64 { clock_gettime_nsec_np(CLOCK_UPTIME_RAW) / 1_000_000 }

    @MainActor static func start() {
        guard main == 0 else { return }
        main = mach_thread_self()
        state.withLock { $0.beat = now }
        // -demoHang <s>: the main thread is busy that long after 5 s, to see what's written.
        if case let s = UserDefaults.standard.double(forKey: "demoHang"), s > 0 {
            DispatchQueue.main.asyncAfter(deadline: .now() + 5) { let end = now + UInt64(s * 1000); while now < end { note("demo") } }
        }
        Thread.detachNewThread {
            Thread.current.name = "hang watch"
            var told = 0, asked = false, last = now
            while true {
                Thread.sleep(forTimeInterval: 0.5)
                let t = now
                // This thread stood too: the whole app was stopped.
                if t - last > 2000 { state.withLock { $0.beat = t } }
                last = t
                let s = state.withLock { $0 }
                let stuck = s.asleep || t < s.beat ? 0 : t - s.beat
                if stuck < 2000 { // also right after an answer
                    if told > 0, !asked || stuck < 600 { Log.probe("hang: over"); told = 0 }
                } else if told < after.count, stuck >= after[told] {
                    told += 1
                    tell(stuck, s)
                }
                if !asked || stuck < 600 {
                    asked = true
                    DispatchQueue.main.async { state.withLock { $0.beat = now; $0.did = [:] } }
                }
            }
        }
    }

    private static func tell(_ ms: UInt64, _ s: State) {
        var seen: [UInt: Int] = [:], order: [UInt] = [], longest: [UInt] = []
        let buf = UnsafeMutablePointer<UInt>.allocate(capacity: depth)
        defer { buf.deallocate() }
        var cpu = 0.0
        for i in 0..<shots {
            let n = stack(buf)
            let one = (0..<n).map { buf[$0] }
            if one.count > longest.count { longest = one }
            for a in Set(one) { if seen[a] == nil { order.append(a) }; seen[a, default: 0] += 1 }
            if i == 0 { cpu = used() }
            Thread.sleep(forTimeInterval: 0.05)
        }
        cpu = (used() - cpu) / 0.05 / Double(shots - 1) * 100
        let did = s.did.sorted { $0.key < $1.key }.map { "\($0.key) \($0.value)" }.joined(separator: ", ")
        var text = "hang: the main thread hasn't answered for \(ms) ms, busy \(Int(cpu))%; meanwhile: \(did.isEmpty ? "nothing of ours" : did); \(s.place)"
        text += "\n  the deepest of \(shots) stacks, with how many of them have each line:"
        for a in longest { text += "\n  \(seen[a] ?? 0) \(name(a))" }
        let rest = order.filter { !longest.contains($0) }.sorted { seen[$0]! > seen[$1]! }.prefix(40)
        text += "\n  in the others:"
        for a in rest { text += "\n  \(seen[a]!) \(name(a))" }
        Log.probe(text)
    }

    private static func used() -> Double {
        var info = thread_basic_info(), n = mach_msg_type_number_t(MemoryLayout<thread_basic_info>.size / MemoryLayout<natural_t>.size)
        let ok = withUnsafeMutablePointer(to: &info) { p in
            p.withMemoryRebound(to: integer_t.self, capacity: Int(n)) { thread_info(main, thread_flavor_t(THREAD_BASIC_INFO), $0, &n) }
        }
        guard ok == KERN_SUCCESS else { return 0 }
        return Double(info.user_time.seconds + info.system_time.seconds) + Double(info.user_time.microseconds + info.system_time.microseconds) / 1e6
    }

    /// Nothing here may take memory or a lock while the main thread is stopped: it may hold the very one.
    private static func stack(_ out: UnsafeMutablePointer<UInt>) -> Int {
        #if arch(arm64)
        var regs = arm_thread_state64_t(), n = mach_msg_type_number_t(MemoryLayout<arm_thread_state64_t>.size / MemoryLayout<natural_t>.size)
        guard thread_suspend(main) == KERN_SUCCESS else { return 0 }
        defer { thread_resume(main) }
        let ok = withUnsafeMutablePointer(to: &regs) { p in
            p.withMemoryRebound(to: natural_t.self, capacity: Int(n)) { thread_get_state(main, thread_state_flavor_t(ARM_THREAD_STATE64), $0, &n) }
        }
        guard ok == KERN_SUCCESS else { return 0 }
        let clean: UInt = 0x0000_000f_ffff_ffff // without the signature in an address's upper bits
        // Read through the registers' memory: their names differ between arm64 and arm64e. 29: the frame, 32: the place.
        return withUnsafeBytes(of: &regs) { r in
            var fp = r.load(fromByteOffset: 29 * 8, as: UInt.self) & clean, count = 1
            out[0] = r.load(fromByteOffset: 32 * 8, as: UInt.self) & clean
            var pair: (UInt, UInt) = (0, 0), got: vm_size_t = 0
            while count < depth, fp > 0x1000, fp % 8 == 0 {
                let ok = withUnsafeMutableBytes(of: &pair) { vm_read_overwrite(mach_task_self_, vm_address_t(fp), 16, vm_address_t(UInt(bitPattern: $0.baseAddress!)), &got) }
                guard ok == KERN_SUCCESS, pair.1 & clean != 0 else { break }
                out[count] = pair.1 & clean
                count += 1
                let next = pair.0 & clean
                guard next > fp else { break }
                fp = next
            }
            return count
        }
        #else
        return 0
        #endif
    }

    private static func name(_ a: UInt) -> String {
        var i = Dl_info()
        guard dladdr(UnsafeRawPointer(bitPattern: a), &i) != 0, let f = i.dli_fname, let b = i.dli_fbase else { return String(a, radix: 16) }
        let at = "\((String(cString: f) as NSString).lastPathComponent)+0x\(String(a - UInt(bitPattern: b), radix: 16))"
        guard let s = i.dli_sname.map({ String(cString: $0) }), s != "<redacted>" else { return at }
        return "\(at) \(s.prefix(180))"
    }
}
#endif
