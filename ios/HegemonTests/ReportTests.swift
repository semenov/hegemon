import XCTest
@testable import Hegemon

/// What a report of a problem takes along: nothing of the person's.
@MainActor final class ReportTests: XCTestCase {
    func testCleanWords() {
        struct Vera: Error {}
        let name = "Vera's Mac", path = "/api/projects/secretshop/file?path=/Users/vera/x"
        let w: LogWords = "couldn't connect to \(name) in \(1.234, "%.1f") s, \(3) times: \(URLError(.timedOut)) \(ours: "direct") \(path: path) \(path: "/Users/vera") \(id: "12ab34cd-11") \(id: "secretshop")"
        XCTAssertEqual(w.clean, "couldn't connect to … in 1.2 s, 3 times: NSURLErrorDomain -1001 direct /api/projects/… … 12ab34cd …")
        XCTAssertTrue(w.all.contains(name) && w.all.contains(path))
        let inner: LogWords = "x \(name)", none: String? = name
        XCTAssertEqual(("\(inner), \(none as Any), \(Vera())" as LogWords).clean.contains("Vera's"), false)
    }

    func testAttached() {
        Log.add("paired with \("Vera's Mac")")
        let s = ProblemReport.attached(AppStore(mac: nil), computerLog: nil)
        XCTAssertTrue(s.contains("paired with …") && s.contains("Lunokod") && s.contains("none connected yet"), s)
        XCTAssertFalse(s.contains("Vera"))
        XCTAssertEqual(ProblemReport.end("one\ntwo\nthree", most: 10), "(only the end)\ntwo\nthree")
        XCTAssertEqual(ProblemReport.end("one", most: 10), "one")
    }

    func testSameReportSameID() {
        let salt = UUID()
        let a = ProblemReport(words: " it stops ", mail: "", attached: "1", salt: salt), b = ProblemReport(words: "it stops", mail: "", attached: "2", salt: salt)
        XCTAssertEqual(a.id, b.id)
        XCTAssertEqual(a.id.count, 32)
        XCTAssertNotEqual(a.id, ProblemReport(words: "it stops too", mail: "", attached: "1", salt: salt).id)
        XCTAssertNil(ProblemReport.Failed(status: 200))
        XCTAssertEqual(ProblemReport.Failed(status: 404), .notYet)
    }
}
