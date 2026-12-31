import SwiftUI

#if DEBUG
/// -demoAnswer text|list|code|table|mixed: a chat with no computer behind it, into which an answer of several screens is written in the
/// portions the server sends (every 40 ms), and where the chat was scrolled to at each frame, in Documents/follow.csv. A line with the
/// frames' times is in the probe log. `-demoAnswerBefore <n>`: how many turns stand above it (3); `-demoAnswerLength <characters>` (6000),
/// `-demoAnswerPauses YES`: it stops for a moment now and then. `-demoAnswerAfter <ms>` (2000): when it begins after the chat has opened.
/// `-demoAnswerKeyboard YES`: the field rises as over a keyboard after 4 s, and comes down after 7.
/// `-demoAnswer check` instead writes texts out letter by letter and compares each step with the whole made at once (WrittenCheck).
/// tools/follow-check.py reads the file (docs/testing.md, How smoothly the chat follows an answer).
@MainActor
struct AnswerDemo: View {
    @Environment(AppStore.self) private var store
    @State private var chat: ChatModel?

    static var kind: String? { UserDefaults.standard.string(forKey: "demoAnswer") }
    private static func number(_ key: String, _ other: Int) -> Int { UserDefaults.standard.object(forKey: key) == nil ? other : UserDefaults.standard.integer(forKey: key) }

    var body: some View {
        NavigationStack {
            if let chat { ChatView(chat: chat) } else { Theme.ground }
        }
        .preferredColorScheme(.dark)
        .task { await write() }
    }

    private static let words = "The server keeps every message until the phone has confirmed it, so a tunnel or a lift takes nothing away, and what was written meanwhile comes in one portion. "
    private static func part(_ kind: String, _ n: Int) -> String {
        switch kind {
        case "list": return (1...6).map { "- **Point \(n).\($0)**: " + words.prefix(60 + ($0 * 37) % 90) + " with `config.json`" }.joined(separator: "\n") + "\n\n"
        case "code": return "```swift\n" + (1...14).map { "    let value\($0) = compute(\(n), of: \"item \($0)\") // step \($0)" }.joined(separator: "\n") + "\n```\n\n"
        case "table": return "| Name | Where | What it does |\n|---|---|---|\n" + (1...12).map { "| `srv-\($0)` | Frankfurt | \(words.prefix(40 + ($0 * 23) % 60)) |" }.joined(separator: "\n") + "\n\n"
        default: return words + (n % 2 == 0 ? "It costs **nothing** while nobody writes, see `backend/subscribe.go`. " : "") + String(words.prefix(90)) + ".\n\n"
        }
    }

    private static func answer(_ kind: String, _ length: Int) -> String {
        var s = "", n = 0
        let kinds = kind == "mixed" ? ["text", "list", "text", "code", "text", "table"] : [kind]
        while s.count < length { s += (kind == "mixed" && n % 2 == 0 ? "## Part \(n / 2 + 1)\n\n" : "") + part(kinds[n % kinds.count], n + 1); n += 1 }
        return s
    }

    private static func json(_ v: Any) -> Data { try! JSONSerialization.data(withJSONObject: v) }

    private func write() async {
        guard chat == nil, let kind = Self.kind else { return }
        if kind == "check" { WrittenCheck.run(); return }
        let c = ChatModel(id: "demo", store: store), ts = Coding.iso.string(from: .now)
        var items: [[String: Any]] = []
        for n in 0..<Self.number("demoAnswerBefore", 3) {
            items += [["id": "u\(n)", "kind": "user", "text": "Question \(n)", "state": "sent", "ts": ts],
                      ["id": "t\(n)", "kind": "text", "text": Self.answer("mixed", 1500), "state": "done", "ts": ts],
                      ["id": "e\(n)", "kind": "turn", "duration_ms": 3000, "ts": ts]]
        }
        items.append(["id": "u", "kind": "user", "text": "Tell me everything", "state": "sent", "ts": ts])
        let meta: [String: Any] = ["id": "demo", "project": "demo", "title": "demo"]
        do {
            c.apply(try Coding.decoder.decode(SnapPush.self, from: Self.json(["chat": "demo", "seq": 1, "items": items, "state": ["status": "responding", "running": true], "meta": meta])))
        } catch { Log.probe("answer: \(error)"); return }
        chat = c
        try? await Task.sleep(for: .milliseconds(Self.number("demoAnswerAfter", 2000)))
        var seq = 1
        func send(_ e: [String: Any]) {
            seq += 1
            if let ev = try? Coding.decoder.decode(ChatEvent.self, from: Self.json(e.merging(["seq": seq]) { $1 })) { c.apply([ev]) }
        }
        let text = Array(Self.answer(kind, Self.number("demoAnswerLength", 6000)))
        FollowProbe.shared.start(c)
        send(["op": "put", "item": ["id": "a", "kind": "text", "text": "", "state": "streaming", "ts": ts]])
        if UserDefaults.standard.bool(forKey: "demoAnswerKeyboard") { // what the system says as it comes and goes; the simulator has none
            for (after, up) in [(4.0, true), (7.0, false)] {
                DispatchQueue.main.asyncAfter(deadline: .now() + after) {
                    let s = UIScreen.main.bounds
                    NotificationCenter.default.post(name: UIResponder.keyboardWillChangeFrameNotification, object: nil,
                                                    userInfo: [UIResponder.keyboardFrameEndUserInfoKey: CGRect(x: 0, y: s.height - (up ? 336 : 0), width: s.width, height: 336)])
                }
            }
        }
        // As it comes: some 300 characters a second, unevenly.
        var at = 0, step = 0
        while at < text.count {
            let n = [4, 18, 9, 0, 22, 14, 6, 25, 0, 16][step % 10]
            if n > 0 { send(["op": "append", "id": "a", "field": "text", "s": String(text[at..<min(text.count, at + n)])]) }
            at += n; step += 1
            if step % 60 == 0, UserDefaults.standard.bool(forKey: "demoAnswerPauses") { try? await Task.sleep(for: .seconds(1.5)) } // as an agent stops to think
            try? await Task.sleep(for: .milliseconds(40))
        }
        send(["op": "put", "item": ["id": "a", "kind": "text", "text": String(text), "state": "done", "ts": ts]])
        send(["op": "put", "item": ["id": "e", "kind": "turn", "duration_ms": 20000, "ts": ts]])
        send(["op": "state", "state": ["status": "idle", "running": false]])
        try? await Task.sleep(for: .seconds(2))
        FollowProbe.shared.stop("answer \(kind)")
    }
}

/// What's written on at its end (Written.swift, CodeText.write) has to be the same as made at once, at every letter. Says so in the probe log; HegemonTests/AnswerTests asks too.
@MainActor
enum WrittenCheck {
    private static let texts = [
        "First **bold** and `code` here.\n\nSecond, hgm-aaaaaa and [a link](https://example.com).\n## Head\nRight after\n\n- one\n- two **b**\n  goes on\n  - inner\n- three\n\n1. first\n2. second\n\n- [x] done\n- [ ] not\n\n---\n\nРусский текст с эмодзи 👩‍👩‍👧 и é.\n\nThe end",
        "Before\n```sh\n# a\n\nls -l\n\n```\nAfter\n\n~~~\n```\n\n~~~\n\n> quote\n>\n> - in it\n\n   \nWords\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```swift\nlet a = \"x\"\n\nopen",
        "  ```\n in\n\n ``` \n\n* a\n\n* b\n\n\n\n1) c\n\ntext\r\n\r\nmore\r\n\r\nand more",
    ]
    private static let code = "/* a\n b */ let s = \"\"\"\n one\n\"\"\"\n// words\nfunc go(_ n: Int) -> Int {\n    return n /* x\n */ + 1\n}\n\nlet end = \"a\"\n"

    static func run() {
        let (steps, bad) = check()
        Log.probe("written check: \(steps) steps, \(bad.count) apart; " + bad.prefix(12).joined(separator: "; "))
    }

    private static func view() -> PlainCopyTextView {
        let v = PlainCopyTextView(frame: CGRect(x: 0, y: 0, width: 300, height: 10))
        v.isScrollEnabled = false
        v.textContainerInset = .zero
        v.textContainer.lineFragmentPadding = 0
        v.textContainer.widthTracksTextView = false
        v.textContainer.heightTracksTextView = false
        return v
    }

    /// `views` false: only what's parsed and built; how the text views lay it out is for the simulator.
    static func check(views: Bool = true) -> (steps: Int, bad: [String]) {
        var steps = 0, bad: [String] = []
        for (t, text) in texts.enumerated() {
            let w = Written()
            lazy var v = view()
            lazy var fresh = view()
            var old: ProseText?
            for n in 1...text.count {
                let part = String(text.prefix(n)), blocks = MD.parse(part)
                if w.parse(part, softBreaks: false) != blocks { bad.append("parse \(t) at \(n)") }
                let prose = blocks.filter { switch $0 { case .code, .table, .quote, .image: false; default: true } }
                let fade = Double(n % 5 == 0 ? 0 : min(n, 7 + n % 40))
                let whole = NSMutableAttributedString(attributedString: Prose.build(prose))
                if fade >= 1 { Prose.applyFade(whole, over: fade) }
                let now = w.prose(0, prose, fade: fade, base: Prose.text)
                if !now.string.isEqual(to: whole) { bad.append("prose \(t) at \(n)") }
                steps += 1
                guard views else { continue }
                v.show(now, after: old)
                old = now
                fresh.attributedText = whole
                if !(v.attributedText?.isEqual(to: fresh.attributedText) ?? false) { bad.append("shown \(t) at \(n)") }
                // One of them rounds.
                let a = v.laidOut(width: 300), b = fresh.sizeThatFits(CGSize(width: 300, height: CGFloat.greatestFiniteMagnitude))
                if abs(a.height - b.height) > 0.5 { bad.append("height \(t) at \(n): \(a.height) \(b.height)") }
            }
        }
        guard views else { return (steps, bad) }
        // The code's colors, once its lines are done: those of the whole.
        let lang = Syntax.lang("swift"), v = UITextView(), c = CodeText.Cache()
        for n in 1...code.count {
            let part = String(code.prefix(n))
            _ = CodeText(code: part, lang: lang, cursor: true).write(v, c)
            let whole = Syntax.attributed(part + " ▍", lang, font: Fonts.block(13), plain: UIColor(Theme.text.opacity(0.92)))
            if v.text != whole.string { bad.append("code at \(n)") }
            var off = 0
            for i in 0..<whole.length where whole.attribute(.foregroundColor, at: i, effectiveRange: nil) as? UIColor != v.textStorage.attribute(.foregroundColor, at: i, effectiveRange: nil) as? UIColor { off += 1 }
            if off > 0 { bad.append("code's colors at \(n): \(off)") }
            steps += 1
        }
        return (steps, bad)
    }
}

/// Where the chat's scroll is at each frame, as it's on the screen.
@MainActor
final class FollowProbe: NSObject {
    static let shared = FollowProbe()
    private var link: CADisplayLink?
    private weak var chat: ChatModel?
    private var lines: [String] = [], cpu = 0.0

    func start(_ c: ChatModel) {
        (chat, lines, cpu) = (c, ["ms,offset,shown_offset,height,view,characters,main_ms"], Frames.mainCPU)
        Frames.shared.start(alone: true)
        link = CADisplayLink(target: self, selector: #selector(tick))
        link?.preferredFrameRateRange = CAFrameRateRange(minimum: 60, maximum: 120, preferred: 120)
        link?.add(to: .main, forMode: .common)
    }

    static func biggest() -> UIScrollView? {
        guard let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.windows.first }).first else { return nil }
        var best: UIScrollView?
        func walk(_ v: UIView) {
            if let s = v as? UIScrollView, !(s is UITextView), s.contentSize.height > (best?.contentSize.height ?? 0) { best = s }
            v.subviews.forEach(walk)
        }
        walk(w)
        return best
    }
    private weak var view: UIScrollView?

    @objc private func tick(_ l: CADisplayLink) {
        if view == nil { view = Self.biggest() }
        guard let v = view else { return }
        let now = Frames.mainCPU
        lines.append(String(format: "%.2f,%.2f,%.2f,%.2f,%.2f,%d,%.2f", CACurrentMediaTime() * 1000, v.contentOffset.y, v.layer.presentation()?.bounds.origin.y ?? -1,
                            v.contentSize.height, v.bounds.height - v.adjustedContentInset.bottom, chat?.boxes.last { $0.id == "a" }?.shown ?? 0, now - cpu))
        cpu = now
    }

    func stop(_ what: String) {
        link?.invalidate(); link = nil
        Frames.shared.stop(what, alone: true)
        let f = URL.documentsDirectory.appendingPathComponent("follow.csv")
        try? lines.joined(separator: "\n").write(to: f, atomically: true, encoding: .utf8)
        Log.probe("follow: done \(lines.count) \(f.path)")
    }
}
#endif
