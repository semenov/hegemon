import Foundation

#if DEBUG
/// How much of the main thread's stack was ever used. An iPhone gives it 1 MB, the simulator and the Mac 8: a page that fits here crashes there
/// (hgm-mfnsfp, Dec 29: a task's page). The free part is filled with a pattern; the deepest place where it's gone is how far the stack has reached.
/// Into the probe log: "stack: 412 KB of 1008". docs/testing.md, The stack.
@MainActor enum StackWatch {
    private static let pattern: UInt64 = 0x5AFE_57AC_5AFE_57AC
    /// What a phone gives.
    static let phone = 1008 * 1024
    private static let limit = 800 * 1024
    private static var top: UInt = 0, low: UInt = 0, mark: UInt = 0
    /// The most since the app began, bytes.
    private(set) static var most = 0

    static func start() {
        guard top == 0 else { return }
        let me = pthread_self()
        top = UInt(bitPattern: pthread_get_stackaddr_np(me))
        low = top - UInt(min(pthread_get_stacksize_np(me), 4 << 20)) + 32 * 1024 // clear of the guard page
        paint()
        let t = Timer(timeInterval: 0.5, repeats: true) { _ in MainActor.assumeIsolated { look() } }
        RunLoop.main.add(t, forMode: .common)
    }

    /// Everything below this call is free: filled from here down, as a stack grows.
    private static func paint() {
        var here: UInt64 = 0
        let sp = withUnsafeMutablePointer(to: &here) { UInt(bitPattern: $0) }
        var end = (sp - 16 * 1024) & ~4095
        mark = end
        var p = pattern
        while end > low { // memset_pattern8's own frame is above, in the 16 KB
            let from = max(low, end - 4096)
            memset_pattern8(UnsafeMutableRawPointer(bitPattern: from)!, &p, Int(end - from))
            end = from
        }
    }

    private static func look() {
        guard mark > low + 16 else { return }
        // Untouched down there? The same as itself moved by one word.
        let base = UnsafeRawPointer(bitPattern: low)!
        if memcmp(base, base + 8, Int(mark - low) - 8) == 0, base.load(as: UInt64.self) == pattern { return }
        var p = low
        while p < mark, UnsafePointer<UInt64>(bitPattern: p)!.pointee == pattern { p += 8 }
        mark = p
        let used = Int(top - p)
        if used > most + 8 * 1024 { most = used; Log.probe("stack: \(used / 1024) KB of \(phone / 1024)") }
        #if targetEnvironment(simulator)
        // So that whoever tries a screen here finds out, and not the user. Not at the phone's own limit: there it goes deeper with their data.
        if used > limit, !UserDefaults.standard.bool(forKey: "deepStack") { // -deepStack YES: only measure
            fatalError("The screen took \(used / 1024) KB of the stack, a phone has \(phone / 1024): cut it with Part (docs/testing.md, The stack)")
        }
        #endif
    }
}
#endif
