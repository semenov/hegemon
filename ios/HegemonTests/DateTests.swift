import XCTest
@testable import Hegemon

/// The app reads the server's times by itself (Coding.quick): the same moments the system's formatter reads.
final class DateTests: XCTestCase {
    func testAsTheSystem() {
        var texts = ["2024-02-29T23:59:59Z", "2000-02-29T00:00:00+14:00", "2100-02-28T12:00:00-09:30", "2100-03-01T00:00:00Z", "1970-01-01T00:00:00Z", "2026-12-31T15:08:56.179+01:00",
                     "2026-12-31T15:08:56.179999999+01:00", "2026-01-01T00:00:00.5Z", "2027-01-01T00:30:00.000001+01:00"]
        for i in 0..<3000 { texts.append(Coding.iso.string(from: Date(timeIntervalSince1970: Double(i) * 1_234_567.891))) }
        for t in texts {
            let was = Coding.iso.date(from: t) ?? Coding.isoPlain.date(from: t)
            XCTAssertNotNil(was, t)
            XCTAssertEqual(Coding.quick(t)?.timeIntervalSince1970 ?? 0, was?.timeIntervalSince1970 ?? 1, accuracy: 0.0011, t)
        }
    }

    func testLeftToTheSystem() {
        for t in ["", "yesterday", "2026-02-30T00:00:00Z", "2026-13-01T00:00:00Z", "2026-12-31", "2026-12-31T15:08:56", "2026-12-31T15:08:56.Z", "2026-12-31T15:08:56Zz", "2026-12-31T15:08:56+0100", "0001-01-01T00:00:00Z"] {
            XCTAssertNil(Coding.quick(t), t)
        }
    }
}
