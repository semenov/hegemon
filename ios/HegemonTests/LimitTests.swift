import XCTest
@testable import Hegemon

/// The answer that a limit broke off says when the chat goes on by itself (LimitWait).
final class LimitTests: XCTestCase {
    func testGoesOn() throws {
        let json = #"{"id":"t","kind":"turn","ts":"2026-12-31T08:00:00Z","error":"You've hit your limit","limit":true,"until":1772370000,"goes_on":1772370060}"#
        let d = JSONDecoder(); d.dateDecodingStrategy = .iso8601
        XCTAssertEqual(try d.decode(Item.self, from: Data(json.utf8)).goesOn, 1772370060)
    }

    /// Where to pay comes apart from the words, and only the Mac's app shows it (backend/pay.go).
    func testPayAt() throws {
        let d = JSONDecoder(); d.dateDecodingStrategy = .iso8601
        let turn = #"{"id":"t","kind":"turn","ts":"2026-12-31T08:00:00Z","error":"No money left","pay":"https://shop.example/"}"#
        XCTAssertEqual(try d.decode(Item.self, from: Data(turn.utf8)).pay, "https://shop.example/")
        let task = #"{"id":"a","text":"Paint","created":1,"failed":true,"skipped":"No money left","pay":"https://shop.example/"}"#
        XCTAssertEqual(try d.decode(Todo.self, from: Data(task.utf8)).pay, "https://shop.example/")
    }

    func testWords() {
        let now = Date.now
        let soon = LimitWait.words(now + 600, known: true, now: now)
        XCTAssertTrue(soon.contains(TimeStamp.clock(now + 600)))
        XCTAssertNotEqual(soon, LimitWait.words(now + 600, known: false, now: now))
        XCTAssertFalse(LimitWait.words(now - 5, known: true, now: now).contains(":"))
    }
}
