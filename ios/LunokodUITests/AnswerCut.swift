import XCTest

/// An agent's question answered while there's no connection: the card doesn't show it as answered, it says that the answer wasn't sent, and it goes once the connection is
/// back. And Return in the empty "Something else…" sends nothing.
/// `tools/answer-cut.sh <dir> <port> <sim>` beside it: a server on the stand-in for Antigravity; it stops and starts the relay when asked by a file in <dir> (LUNOKOD_DIR).
final class AnswerCut: XCTestCase {
    private let dir = ProcessInfo.processInfo.environment["LUNOKOD_DIR"] ?? ""

    /// Asks the script for something and waits till it's done.
    private func tell(_ what: String) {
        FileManager.default.createFile(atPath: dir + "/" + what, contents: nil)
        for _ in 0..<100 where FileManager.default.fileExists(atPath: dir + "/" + what) { usleep(100_000) }
    }

    func testAnswer() throws {
        try XCTSkipIf(dir.isEmpty, "needs tools/answer-cut.sh")
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "eeeeeeee-1111-4222-8333-444444444444"]
        app.launch()
        let red = app.buttons["Red gate"].firstMatch, failed = app.descendants(matching: .any)["ask.failed"].firstMatch
        let answered = app.staticTexts["Red gate"].firstMatch // the outcome's line; in the button it's the button's own label
        // While the system asks about notifications the app isn't active, and doesn't connect.
        let system = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        for _ in 0..<40 where !red.exists { if system.exists { system.tap() }; usleep(500_000) }
        if !red.exists { Tasks.shot(app, "answer-none") }
        guard red.exists else { return XCTFail("no question") }
        // Return in the empty field answers nothing.
        let field = app.textFields["Something else…"].firstMatch
        field.tap()
        field.typeText("\n")
        sleep(2)
        XCTAssertTrue(red.exists && red.isEnabled, "an empty answer went out")
        tell("cut")
        red.tap()
        XCTAssertTrue(failed.waitForExistence(timeout: 90), "it isn't said")
        Tasks.shot(app, "answer-cut")
        XCTAssertTrue(red.exists && red.isEnabled, "it can't be sent again")
        tell("mend")
        sleep(8)
        red.tap()
        XCTAssertTrue(red.waitForNonExistence(timeout: 60), "not taken")
        XCTAssertTrue(answered.waitForExistence(timeout: 10))
        XCTAssertFalse(failed.exists)
        Tasks.shot(app, "answer-taken")
    }
}
