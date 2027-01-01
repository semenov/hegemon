import UIKit

#if DEBUG
/// How long the chat's frames take while it's being scrolled, and what the app did meanwhile. A slow one goes into the phone's
/// probe log (docs/testing.md): the user saw "one frame in 3 seconds" (Dec 25), and the log had only scroll phases.
@MainActor
final class Frames: NSObject {
    static let shared = Frames()
    private var link: CADisplayLink?
    private var last: CFTimeInterval = 0
    private var began: CFTimeInterval = 0, cpu = 0.0
    private var gaps: [Double] = []
    private var did: [String: Int] = [:], all: [String: Int] = [:]
    private static let slow = 100.0

    /// Something that may make a frame long: a view drawn, a change that came.
    static func note(_ what: String) {
        HangWatch.note(what)
        guard shared.link != nil else { return }
        shared.did[what, default: 0] += 1
    }

    static var mainCPU: Double { Double(clock_gettime_nsec_np(CLOCK_THREAD_CPUTIME_ID)) / 1e6 }
    private static func list(_ d: [String: Int]) -> String { d.sorted { $0.key < $1.key }.map { "\($0.key) \($0.value)" }.joined(separator: ", ") }

    /// Begun by a probe, which alone ends it: the chat's own scrolls don't.
    private var alone = false

    func start(alone: Bool = false, texts: Bool = false) {
        guard link == nil else { return }
        (self.texts, was) = (texts, [:])
        self.alone = alone
        (last, began, cpu, gaps, did, all) = (0, CACurrentMediaTime(), Self.mainCPU, [], [:], [:])
        link = CADisplayLink(target: self, selector: #selector(tick))
        link?.preferredFrameRateRange = CAFrameRateRange(minimum: 60, maximum: 120, preferred: 120)
        link?.add(to: .main, forMode: .common)
    }

    @objc private func tick(_ l: CADisplayLink) {
        let now = CACurrentMediaTime()
        defer { last = now }
        guard last > 0 else { return }
        let gap = (now - last) * 1000
        watch(gap)
        gaps.append(gap)
        if gap > Self.slow { Log.probe(String(format: "slow frame: %.0f ms; ", gap) + Self.list(did)) }
        all.merge(did) { $0 + $1 }
        did = [:]
    }

    /// A text on the screen, by where it was a frame ago: one that goes otherwise than the frame before (back, or much further) has jumped,
    /// which the frames' length doesn't show. Only where asked for (`texts`): it walks the views at every frame.
    private var texts = false, was: [ObjectIdentifier: (y: CGFloat, by: CGFloat?)] = [:]

    private func watch(_ gap: Double) {
        guard texts, let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.keyWindow }).first else { return }
        var now: [ObjectIdentifier: (y: CGFloat, by: CGFloat?)] = [:], jumped: CGFloat?
        func walk(_ v: UIView) {
            if v is UITextView, v.bounds.height > 0 {
                let y = v.convert(CGPoint.zero, to: w).y
                guard y < w.bounds.height, y + v.bounds.height > 0 else { return }
                let old = was[ObjectIdentifier(v)], by = old.map { y - $0.y }
                now[ObjectIdentifier(v)] = (y, by)
                if let by, let before = old?.by, abs(by) > 12, by * before < 0 || abs(by) > abs(before) * 2.2 + 120 { jumped = by }
                return
            }
            v.subviews.forEach(walk)
        }
        walk(w)
        if let jumped, gap < 40 { Log.probe(String(format: "text jumped by %.0f pt", jumped)); Self.note("jumped") }
        was = now
    }

    func stop(_ what: String = "frames", alone: Bool = false) {
        guard link != nil, alone || !self.alone else { return }
        link?.invalidate()
        link = nil
        guard gaps.count > 5 else { return }
        let s = gaps.sorted(), t = (CACurrentMediaTime() - began) * 1000
        Log.probe(String(format: "%@: %d in %.1f s, median %.0f ms, p95 %.0f, max %.0f, over %.0f ms: %d; main thread %.0f%%; ", what, s.count, t / 1000,
                         s[s.count / 2], s[s.count * 95 / 100], s.last!, Self.slow, s.filter { $0 > Self.slow }.count, (Self.mainCPU - cpu) / t * 100) + Self.list(all))
    }
}

/// How soon something is on the screen, for tools/speed-app.py: "mark: list, 640 ms" in the probe log, from the app's start or from `from`.
@MainActor
final class Marks: NSObject {
    private static var told: Set<String> = [], waiting: [Marks] = []
    private let what: String, from: CFTimeInterval
    private var link: CADisplayLink?, ticks = 0

    /// When the process began, on the clock of `CACurrentMediaTime`.
    static let launch: CFTimeInterval = {
        var info = kinfo_proc(), size = MemoryLayout<kinfo_proc>.stride, name = [CTL_KERN, KERN_PROC, KERN_PROC_PID, getpid()]
        sysctl(&name, 4, &info, &size, nil, 0)
        let t = info.kp_proc.p_starttime
        return CACurrentMediaTime() - (Date.now.timeIntervalSince1970 - Double(t.tv_sec) - Double(t.tv_usec) / 1e6)
    }()

    static func shown(_ what: String, from: CFTimeInterval? = nil) {
        guard UserDefaults.standard.bool(forKey: "demoMarks"), from != nil || told.insert(what).inserted else { return }
        waiting.append(Marks(what, from ?? launch))
    }

    private init(_ what: String, _ from: CFTimeInterval) {
        (self.what, self.from) = (what, from)
        super.init()
        link = CADisplayLink(target: self, selector: #selector(tick))
        link?.add(to: .main, forMode: .common)
    }

    /// The second frame after it: by then what changed has been laid out and drawn.
    @objc private func tick() {
        ticks += 1
        guard ticks > 1 else { return }
        link?.invalidate()
        Log.probe(String(format: "mark: %@, %.0f ms", what, (CACurrentMediaTime() - from) * 1000))
        Marks.waiting.removeAll { $0 === self }
    }
}

/// -demoScroll YES: after 6 s scrolls the biggest scroll view up and down for 8 s (`-demoScrollFor <s>`), the frames in the log.
/// With `-demoScrollSpan <pt>` once that far down and back in this time.
@MainActor
final class ScrollProbe: NSObject {
    private static var current: ScrollProbe?
    private var link: CADisplayLink?
    private weak var view: UIScrollView?
    private var start: CFTimeInterval = 0, base: CGFloat = 0
    private let length = UserDefaults.standard.object(forKey: "demoScrollFor") == nil ? 8 : UserDefaults.standard.double(forKey: "demoScrollFor")

    static func ifAsked() {
        guard UserDefaults.standard.bool(forKey: "demoScroll") else { return }
        DispatchQueue.main.asyncAfter(deadline: .now() + (UserDefaults.standard.object(forKey: "demoScrollAfter") == nil ? 6 : UserDefaults.standard.double(forKey: "demoScrollAfter"))) { run() }
    }

    private static func run() {
        guard let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.keyWindow }).first else { return }
        var best: UIScrollView?
        func walk(_ v: UIView) {
            if let s = v as? UIScrollView, s.contentSize.height > (best?.contentSize.height ?? 0) { best = s }
            v.subviews.forEach(walk)
        }
        walk(w)
        guard let s = best else { return }
        let p = ScrollProbe()
        (p.view, p.base, current) = (s, s.contentOffset.y, p)
        Log.probe("probe: content \(Int(s.contentSize.height)) pt")
        Frames.shared.start(texts: UserDefaults.standard.double(forKey: "demoScrollSpan") > 0)
        p.link = CADisplayLink(target: p, selector: #selector(tick))
        p.link?.preferredFrameRateRange = CAFrameRateRange(minimum: 60, maximum: 120, preferred: 120)
        p.link?.add(to: .main, forMode: .common)
    }

    @objc private func tick(_ l: CADisplayLink) {
        if start == 0 { start = l.timestamp }
        let t = l.timestamp - start
        let span = UserDefaults.standard.double(forKey: "demoScrollSpan")
        view?.contentOffset.y = span > 0 ? min(base + span / 2 * (1 - cos(t / length * 2 * .pi)), max(0, (view?.contentSize.height ?? 0) - (view?.bounds.height ?? 0))) : max(0, base - 1500 * (1 - cos(t * 1.2)))
        guard t > length else { return }
        l.invalidate()
        Frames.shared.stop("probe")
        ScrollProbe.current = nil
    }
}
#endif
