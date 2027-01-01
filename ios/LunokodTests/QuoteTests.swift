import UIKit
import XCTest
@testable import Lunokod

/// Replying to a place (docs/chat-ui.md): how a quote goes into the draft and out of it, and lines of a file as one.
@MainActor final class QuoteTests: XCTestCase {
    func testThereAndBack() {
        let a = Quote("One\n\nTwo"), b = Quote(code: "let a = 1\n\n    b()", lang: "swift", place: "a/b.swift:3-5")
        let s = Quote.join([a, b], "Why?\n\nAnd this")
        XCTAssertEqual(s, "> One\n>\n> Two\n\n> `a/b.swift:3-5`\n> ```swift\n> let a = 1\n>\n>     b()\n> ```\n\nWhy?\n\nAnd this")
        let (quotes, words) = Quote.split(s)
        XCTAssertEqual(quotes, [a, b])
        XCTAssertEqual(words, "Why?\n\nAnd this")
        XCTAssertNil(a.code)
        XCTAssertEqual(b.code?.place, "a/b.swift:3-5")
        XCTAssertEqual(b.code?.text, "let a = 1\n\n    b()")
        XCTAssertEqual(Quote.split(Quote.join([a], "")).quotes, [a])
        XCTAssertEqual(Quote(code: "```\nx\n```").code?.text, "```\nx\n```")
    }

    /// Nothing typed changes by going through the draft.
    func testAsTyped() {
        for s in ["", "> ", ">", ">a", "> a\nb", "> a\n\n", "> a\n\n\nb ", "a\n> b", "> a\n> \n> b\n\nc", "> a\n\n> b\nc", "> a\n\n ", "> > a\n\nb"] {
            let (q, w) = Quote.split(s)
            XCTAssertEqual(Quote.join(q, w), s, s)
        }
        XCTAssertEqual(Quote.split("> a\nb").words, "> a\nb")
    }

    /// A message taken back while one dictates stands before what's being said, and stays.
    func testBackWhileDictating() {
        var a = Splice("")
        a.precede("Taken back")
        XCTAssertEqual(a.text(a.fit("Said", isWord: { _ in true })), "Taken back\n\nSaid")
        var b = Splice("One two", at: NSRange(location: 3, length: 0))
        b.precede("Taken back")
        XCTAssertEqual(b.text("said"), "Taken back\n\nOne said two")
    }

    /// An answer whose arrival isn't known goes under the same number, any other under its own.
    func testSameAgain() {
        let one = SameAgain.id("t", "Yes")
        XCTAssertEqual(SameAgain.id("t", "Yes"), one)
        XCTAssertNotEqual(SameAgain.id("u", "Yes"), one)
        SameAgain.arrived("t")
        XCTAssertNotEqual(SameAgain.id("t", "Yes"), one)
        let two = SameAgain.id("t", "Yes")
        XCTAssertNotEqual(SameAgain.id("t", "Yes", Enclosed(secrets: [SecretAttachment(value: "x")])), two)
    }

    func testDraft() async {
        let box = "m|quotes"
        _ = Drafts.take(box)
        Drafts.keep("Half a thought", for: box)
        Drafts.quote(Quote("This"), in: box)
        Drafts.quote(Quote("That"), in: box)
        Drafts.quote(Quote("This"), in: box)
        XCTAssertEqual(Drafts.wanted, box)
        XCTAssertEqual(Drafts.text(box), "> This\n\n> That\n\nHalf a thought")
        let sent = Drafts.take(box).text
        // Not sent: back over what was begun meanwhile, the quotes still quotes.
        Drafts.quote(Quote("New"), in: box)
        _ = await Drafts.send(sent, Enclosed(), from: box) { "no connection" }
        XCTAssertEqual(Drafts.text(box), "> This\n\n> That\n\n> New\n\nHalf a thought")
        _ = Drafts.take(box)
    }

    func testLines() {
        let long = String(repeating: "x", count: 4500)
        let s = CodeSheet.make("one\n\ttwo\nthree\n" + long + "\nlast\n", lang: nil, marks: [], look: .init(digits: 3))
        let all = s.shown.string as NSString
        XCTAssertEqual(s.quote("a/b.go", all.range(of: "wo\nth"))?.body, "`a/b.go:2-3`\n```go\n\ttwo\nthree\n```")
        XCTAssertEqual(s.quote("a/b.go", all.range(of: "three\n"))?.code?.place, "a/b.go:3") // the line's end isn't the next line
        XCTAssertEqual(s.quote("a/b.go", all.range(of: "xxx"))?.code?.text, long) // whole again, though shown in pieces
        XCTAssertEqual(s.quote("a/b.go", all.range(of: "last"))?.code?.place, "a/b.go:5")
        XCTAssertNil(s.quote("a/b.go", NSRange(location: 0, length: 0)))
    }

    func testChange() {
        let raw = "@@ -10,3 +10,3 @@ func a()\n same\n-old\n+new\n+more\n@@ -40,2 +41,1 @@ func b()\n-gone\n-too\n"
        let s = DiffSheet.make(raw, lang: nil, look: .init(digits: 3, signs: true), later: "Later")
        let all = s.shown.string as NSString
        XCTAssertEqual(s.quote("a.swift", NSRange(location: 0, length: all.range(of: "more").upperBound))?.body, "`a.swift:10-12`\n```diff\n same\n-old\n+new\n+more\n```")
        XCTAssertEqual(s.quote("a.swift", all.range(of: "same"))?.body, "`a.swift:10`\n```swift\nsame\n```")
        XCTAssertEqual(s.quote("a.swift", all.range(of: "gone\ntoo"))?.code?.place?.hasPrefix("a.swift:40-41 ("), true)
        XCTAssertNil(s.quote("a.swift", all.range(of: "func b()"))) // what stands between the pieces isn't the file's
    }
}
