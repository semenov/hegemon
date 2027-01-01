import XCTest
@testable import Lunokod

/// An agent's Markdown taken apart, and the ready answers at its end.
@MainActor final class AnswerTests: XCTestCase {
    private func li(_ text: String, _ marker: String = "•", _ indent: Int = 0) -> MD.ListItem { .init(marker: marker, text: text, indent: indent) }

    func testLists() {
        XCTAssertEqual(MD.parse("Changed:\n- one\n  goes on\n  - inner\n* two\n\n1. first\n2) second\n\n- [ ] to do\n- [x] done"), [
            .paragraph("Changed:"), .list([li("one goes on"), li("inner", "•", 1), li("two")]),
            .list([li("first", "1."), li("second", "2.")]), .list([li("to do", "☐"), li("done", "☑")])])
        XCTAssertEqual(MD.parse("-5 degrees\n2026. A year\n-"), [.paragraph("-5 degrees\n2026. A year\n-")])
    }

    /// The text size of the phone's settings: nothing changes at the usual one, and what's kept from before a change isn't shown after it.
    func testTextSize() {
        defer { TypeSize.shared.set(.large) }
        let w = Written(), blocks = MD.parse("Some `code`, hgm-aaaaaa\n\n1. one\n2. two")
        func sizes() -> [CGFloat] {
            let s = w.prose(0, blocks, fade: 0, base: Prose.text).string
            var out: [CGFloat] = []
            s.enumerateAttribute(.font, in: NSRange(location: 0, length: s.length)) { f, _, _ in out.append((f as? UIFont)?.pointSize ?? 0) }
            return out
        }
        TypeSize.shared.set(.large)
        XCTAssertEqual(Fonts.grow, 1)
        XCTAssertEqual(Fonts.ui(17).pointSize, 17 * Fonts.scale)
        XCTAssertEqual(Fonts.block(13).pointSize, Fonts.code(13).pointSize)
        let usual = sizes(), word = TableBlock.longestWord("Frankfurt", head: false)
        let grow: CGFloat = 2 // by hand: on the Mac, where this runs, the system's text doesn't grow
        TypeSize.shared.set(times: grow)
        XCTAssertLessThan(Fonts.block(13).pointSize, Fonts.code(13).pointSize)
        for (a, b) in zip(usual, sizes()) where a > 0 && b > 0 { XCTAssertEqual(b, a * grow, accuracy: 0.01) }
        XCTAssertGreaterThan(TableBlock.longestWord("Frankfurt", head: false), word * 1.6)
        TypeSize.shared.set(.large)
        XCTAssertEqual(sizes(), usual)
    }

    func testTables() {
        XCTAssertEqual(MD.parse("| a | b |\n|:--|--:|\n| 1 | |\n| `x \\| y` | 2\nAfter"), [.table([["a", "b"], ["1", ""], ["`x | y`", "2"]]), .paragraph("After")])
        XCTAssertEqual(MD.parse("| a | b |\n| 1 | 2 |"), [.paragraph("| a | b |\n| 1 | 2 |")], "no line under its head")
    }

    func testCode() {
        XCTAssertEqual(MD.parse("Run:\n```sh\n# a\n\nls\n```\nThen"), [.paragraph("Run:"), .code(lang: "sh", code: "# a\n\nls", open: false), .paragraph("Then")])
        XCTAssertEqual(MD.parse("```swift\nlet a"), [.code(lang: "swift", code: "let a", open: true)], "still being written")
        XCTAssertEqual(MD.parse("````md\n```sh\nls\n```\n````\nEnd"), [.code(lang: "md", code: "```sh\nls\n```", open: false), .paragraph("End")], "one inside another")
        XCTAssertEqual(MD.parse("~~~\n```\n~~~"), [.code(lang: "", code: "```", open: false)])
        XCTAssertEqual(MD.parse("```ls -l``` lists\nmore"), [.paragraph("```ls -l``` lists\nmore")], "code in a line")
    }

    /// Commands under a step of a list keep their lines, and lose only the step's indent.
    func testCodeInList() {
        XCTAssertEqual(MD.parse("1. Build:\n   ```sh\n   cd x\n     make\n   ```\n2. Look"), [
            .list([li("Build:", "1.")]), .code(lang: "sh", code: "cd x\n  make", open: false), .list([li("Look", "2.")])])
    }

    func testOthers() {
        XCTAssertEqual(MD.parse("# Head\n#no\n---\n> said\n> - in it\n![a gate](<my gate.png>)"), [
            .heading(1, "Head"), .paragraph("#no"), .rule, .quote([.paragraph("said"), .list([li("in it")])]), .image(alt: "a gate", src: "my gate.png")])
        XCTAssertEqual(MD.parse("a \n  b  \nc\\\nd", softBreaks: true), [.paragraph("a b\nc\nd")])
        XCTAssertEqual(MD.parse(""), [])
        XCTAssertEqual(MD.plain("## Gate\n\nIt **shuts**.\n\n- a\n- `b`"), "Gate: It shuts. • a • b")
    }

    /// While it's written only its end is parsed and built anew: at every letter it has to come out as the whole would.
    func testWritten() {
        let (steps, bad) = WrittenCheck.check(views: false)
        XCTAssertGreaterThan(steps, 400)
        XCTAssertEqual(bad, [])
        for text in ["1. Build:\n   ```sh\n   cd x\n\n   make\n   ```\n\n2. Look\n\nEnd", "````md\n```sh\n\nls\n```\n\n````\n\nEnd\n\n```ls``` lists\n\nmore"] {
            let w = Written()
            for n in 1...text.count { XCTAssertEqual(w.parse(String(text.prefix(n)), softBreaks: false), MD.parse(String(text.prefix(n))), "at \(n)") }
        }
    }

    /// A link is whole from its first letter, its address isn't seen.
    func testLinkBeingWritten() {
        let t = "See [the report](/Users/x/report.pdf) now"
        XCTAssertEqual(ItemBox.wholeLink(t, upTo: 4), "See ")
        XCTAssertEqual(ItemBox.wholeLink(t, upTo: 8), "See [the ](/Users/x/report.pdf)")
        XCTAssertEqual(ItemBox.wholeLink(t, upTo: 25), "See [the report](/Users/x/report.pdf)")
        XCTAssertEqual(ItemBox.wholeLink(t, upTo: 99), t)
        XCTAssertEqual(ItemBox.wholeLink("See [it](/a b/c (1).md) now", upTo: 5), "See [i](/a b/c (1).md)")
        XCTAssertEqual(ItemBox.wholeLink("`a[0](b)`", upTo: 5), "`a[0]")
        XCTAssertEqual(ItemBox.wholeLink("Look ![gate](g.png)", upTo: 10), "Look ")
    }

    func testReplies() throws {
        let cases = try XCTUnwrap(Examples.read("replies")["cases"] as? [[String: Any]])
        XCTAssertGreaterThan(cases.count, 12)
        for c in cases {
            let text = try XCTUnwrap(c["text"] as? String), got = QuickReplies.split(text)
            XCTAssertEqual(got.text, c["body"] as? String, text)
            XCTAssertEqual(got.replies, c["replies"] as? [String], text)
        }
    }

    func testQuestion() {
        let q = QuickReplies.question("Done.\n\nPaint the gate?")
        XCTAssertEqual([q?.rest, q?.question], ["Done.", "Paint the gate?"])
        XCTAssertEqual(QuickReplies.question("Paint it?")?.rest, "")
        for no in ["", "Done.\n\n- one\n- two", "Done.\n\n```\ncode\n```"] { XCTAssertNil(QuickReplies.question(no), no) }
    }

    /// The buttons live only under the last word, once the turn is over and nothing else is asked.
    func testRepliesLive() throws {
        let ts = "2026-03-01T09:40:00Z"
        func live(_ more: [[String: Any]], _ status: String = "idle") throws -> Bool {
            let c = ChatModel(id: "a", store: AppStore(mac: nil)), items: [[String: Any]] = [["id": "t", "kind": "text", "text": "Paint it?", "state": "done", "ts": ts]] + more
            c.apply(try decoded(SnapPush.self, ["chat": "a", "seq": 1, "items": items, "state": ["status": status, "running": true]] as [String: Any]))
            return c.repliesLive(c.boxes[0])
        }
        let end: [String: Any] = ["id": "e", "kind": "turn", "ts": ts]
        XCTAssertTrue(try live([end]))
        XCTAssertTrue(try live([end, ["id": "k", "kind": "task", "ts": ts]]), "a task's card after it")
        XCTAssertFalse(try live([]), "still going on")
        XCTAssertFalse(try live([end], "thinking"))
        XCTAssertFalse(try live([end, ["id": "u", "kind": "user", "text": "No", "ts": ts]]))
        XCTAssertFalse(try live([end, ["id": "a", "kind": "ask", "state": "pending", "ts": ts]]))
    }

    /// protocol/links.json: a link and a picture lead where the server finds them, however the path is written.
    func testLinkTargets() throws {
        let cases = try XCTUnwrap(Examples.read("links")["cases"] as? [[String: Any]])
        XCTAssertGreaterThanOrEqual(cases.count, 30)
        for c in cases {
            let written = try XCTUnwrap(c["written"] as? String), src = c["src"] as? String
            XCTAssertEqual(MD.parse("![it](\(written))"), [src.map { .image(alt: "it", src: $0) } ?? .paragraph("![it](\(written))")], written)
            // As a tap has it (LinkHandler): %20 and the like are the server's to read.
            func plain(_ s: String) -> String { s.removingPercentEncoding ?? s }
            if src == nil, written.contains("://") { continue } // the system makes a bare address a link by itself
            let text = "See [it](\(written)) and (that)"
            let shown = Prose.inline(text, font: Prose.body, color: Prose.text, para: NSParagraphStyle())
            var links: [URL] = []
            shown.enumerateAttribute(.link, in: NSRange(location: 0, length: shown.length)) { v, _, _ in if let u = v as? URL { links.append(u) } }
            XCTAssertEqual(links, MD.inline(text).runs.compactMap(\.link), written)
            XCTAssertEqual(links.map { plain($0.absoluteString) }, src.map { [plain($0)] } ?? [], written)
            if src != nil { XCTAssertEqual(shown.string, "See it and (that)", written) }
            if let url = links.first, src?.hasPrefix("http") == false { XCTAssertTrue(LinkHandler.isMacFile(url), written) }
        }
        XCTAssertFalse(try XCTUnwrap(MD.inline("[a](отчёт.md:3)").runs.compactMap(\.link).first).absoluteString.contains("%3A"), "the server looks for the line by its colon")
        for web in ["mailto:a@b.co", "tel:123", "x.y:z", "https://example.org/a.go:12"] { XCTAssertFalse(LinkHandler.isMacFile(try XCTUnwrap(URL(string: web))), web) }
        let code = "`[a](b c/d.md)` and ``[a](b ` c/d.md)`` \\[a](b c/d.md)"
        XCTAssertEqual(LinkTarget.mended(code), code)
        XCTAssertEqual(LinkTarget.mended("[a](b c/d.md), [e](f g.md)"), "[a](b%20c/d.md), [e](f%20g.md)")
    }

    /// The line a link names, and the file's name without it.
    func testLinesOfALink() {
        for (src, lines) in ["src/main.go:12": 12...12, "main.go:12:3": 12...12, "/a b/main.go:12-20": 12...20, "main.go:20-12": 12...20, "main.go#L12": 12...12, "main.go#L12-L20": 12...20,
                             "main.go#L12-20": 12...20, "a%20b/main.go#L7": 7...7] {
            XCTAssertEqual(LinkTarget.lines(src), lines, src)
            XCTAssertEqual(LinkTarget.name(src), "main.go", src)
        }
        for src in ["main.go", "main.go:0", "notes.md#part", "main.go:99999999999999999999", "v1.2/file"] { XCTAssertNil(LinkTarget.lines(src), src) }
        XCTAssertEqual(LinkTarget.name("docs/notes.md#part"), "notes.md")
    }

    /// What's shown as text here, and what's left to Quick Look.
    func testWhatIsText() throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: dir) }
        func read(_ name: String, _ data: Data, asText: Bool = false) throws -> String? {
            let f = dir.appendingPathComponent(name)
            try data.write(to: f)
            return PaperText.read(f, asText: asText)
        }
        XCTAssertEqual(try read("main.go", Data("package main".utf8)), "package main")
        XCTAssertEqual(try read("Makefile", Data()), "")
        XCTAssertNil(try read("program", Data([1, 0, 2])))
        XCTAssertNil(try read("old.txt", Data([0xEF, 0xF0, 0xE8])))
        XCTAssertNil(try read("page.html", Data("<p>".utf8)))
        XCTAssertEqual(try read("page.html", Data("<p>".utf8), asText: true), "<p>")
    }
}
