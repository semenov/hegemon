import XCTest
@testable import Hegemon

/// The answer that a limit broke off says when the chat goes on by itself (LimitWait).
final class LimitTests: XCTestCase {
    func testGoesOn() throws {
        let json = #"{"id":"t","kind":"turn","ts":"2026-12-31T08:00:00Z","error":"You've hit your limit","limit":true,"until":1772370000,"goes_on":1772370060}"#
        let d = JSONDecoder(); d.dateDecodingStrategy = .iso8601
        XCTAssertEqual(try d.decode(Item.self, from: Data(json.utf8)).goesOn, 1772370060)
    }

    /// The computer says of an answer that a tap has it go on (backend/crash.go).
    func testCut() throws {
        let d = JSONDecoder(); d.dateDecodingStrategy = .iso8601
        let turn = #"{"id":"t","kind":"turn","ts":"2026-12-31T08:00:00Z","error":"The answer broke off: the server stopped","cut":true}"#
        XCTAssertEqual(try d.decode(Item.self, from: Data(turn.utf8)).cut, true)
    }

    /// Where to pay comes apart from the words, and only the Mac's app shows it (backend/pay.go).
    func testPayAt() throws {
        let d = JSONDecoder(); d.dateDecodingStrategy = .iso8601
        let turn = #"{"id":"t","kind":"turn","ts":"2026-12-31T08:00:00Z","error":"No money left","pay":"https://shop.example/"}"#
        XCTAssertEqual(try d.decode(Item.self, from: Data(turn.utf8)).pay, "https://shop.example/")
        let task = #"{"id":"a","text":"Paint","created":1,"failed":true,"skipped":"No money left","pay":"https://shop.example/"}"#
        XCTAssertEqual(try d.decode(Todo.self, from: Data(task.utf8)).pay, "https://shop.example/")
    }

    /// What the settings let tasks use, and what's said of the limit then: never that it runs out where the tasks are held back.
    func testPace() throws {
        let s = try JSONDecoder().decode(ServerSettings.self, from: Data(#"{"model":"","pace":{"claude":{"even":true},"codex":{"cap":70}}}"#.utf8))
        XCTAssertEqual(s.pace?["claude"]?.isEven, true)
        XCTAssertNil(s.pace?["claude"]?.ceiling)
        XCTAssertEqual(s.pace?["codex"]?.ceiling, 70)
        XCTAssertNil(try JSONDecoder().decode(ServerSettings.self, from: Data(#"{"model":""}"#.utf8)).pace)
        XCTAssertEqual(PaceCard.steps(with: 65).prefix(5), [100, 90, 80, 70, 65])

        let now = Date.now.timeIntervalSince1970
        func w(_ state: String, ends: Double? = nil) -> UsageReport.Window {
            .init(pool: "Claude", used: 0.62, at: now, resets: now + 3 * 86400, minutes: 10080, state: state, ends: ends, cap: 70)
        }
        XCTAssertGreaterThan(UsageForecast.trouble(w("short", ends: now + 86400)), 0)
        for state in ["held", "paced", "stops", "capped"] {
            let x = w(state, ends: now + 86400)
            XCTAssertEqual(UsageForecast.trouble(x), 0, state)
            XCTAssertTrue(UsageForecast.lasts(x), state)
            XCTAssertFalse(UsageForecast.words(x).isEmpty, state)
        }
        XCTAssertEqual(w("held", ends: now - 1).at(.now).state, "paced", "the wait is over")
        XCTAssertNotNil(PaceWait(until: (now + 3600) * 1000, used: 65, due: 50).till)
        XCTAssertNil(PaceWait(turn: true).till)
    }

    func testWords() {
        let now = Date.now
        let soon = LimitWait.words(now + 600, known: true, now: now)
        XCTAssertTrue(soon.contains(TimeStamp.clock(now + 600)))
        XCTAssertNotEqual(soon, LimitWait.words(now + 600, known: false, now: now))
        XCTAssertFalse(LimitWait.words(now - 5, known: true, now: now).contains(":"))
    }
}
