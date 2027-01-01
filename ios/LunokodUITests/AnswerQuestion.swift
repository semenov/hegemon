import XCTest

/// Answers the chat's open question card by picking an option. Needs LUNOKOD_CHAT=<id> and
/// LUNOKOD_PICK=<the option's label>.
final class AnswerQuestion: XCTestCase {
    func testPick() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? ""]
        app.launch()
        let option = app.staticTexts[env["LUNOKOD_PICK"] ?? ""].firstMatch
        XCTAssertTrue(option.waitForExistence(timeout: 15), "no such option")
        option.tap()
        sleep(3)
    }
}
