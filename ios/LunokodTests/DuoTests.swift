import XCTest
@testable import Lunokod

/// Where the list stands beside the chat on an iPhone Duo (PhoneStack, docs/duo.md).
final class DuoTests: XCTestCase {
    @MainActor func testWidths() {
        XCTAssertFalse(PhoneStack.lies(466)) // folded
        XCTAssertFalse(PhoneStack.lies(669)) // unfolded, upright
        XCTAssertTrue(PhoneStack.lies(951))
        XCTAssertEqual(PhoneStack.list(in: 951, fold: nil), 384)
        XCTAssertEqual(PhoneStack.list(in: 951, fold: 475), 475)
        XCTAssertEqual(PhoneStack.list(in: 951, fold: 200), 384) // neither part is ever narrower than a phone
        XCTAssertEqual(PhoneStack.list(in: 951, fold: 700), 384)
    }
}
