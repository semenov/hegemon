import XCTest

/// After Send the keyboard is gone and stays gone, however the message was written: dictated after a
/// tap on the field (the field took focus back once dictation ended), dictated without one, typed.
/// After Stop the field is as it was before the microphone.
/// TEST_RUNNER_LUNOKOD_CHAT=<id>, TEST_RUNNER_LUNOKOD_WAV=<16 kHz mono wav, a few seconds>. It sends messages.
final class DictationSend: XCTestCase {
    private var app = XCUIApplication()
    private var field: XCUIElement { app.textFields["composer.field"].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var keyboard: XCUIElement { app.keyboards.firstMatch }

    override func setUp() {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", env["LUNOKOD_WAV"] ?? ""]
        app.launch()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        sleep(2)
        XCTAssertFalse(keyboard.exists)
    }

    private func dictate() {
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(5)
    }

    /// Watched for a while: the focus came back a moment after the message went.
    private func checkSent(_ how: String) {
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        for i in 0..<8 {
            usleep(400_000)
            if i > 1 { XCTAssertFalse(keyboard.exists, "\(how): the keyboard is up after Send, look \(i)") }
        }
        let left = field.value as? String ?? ""
        XCTAssertTrue(left.isEmpty || left == field.placeholderValue || left.hasPrefix("Message") || left.hasPrefix("Queue"), "\(how): \(left)")
        // The field still works.
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5), "\(how): a tap doesn't open the keyboard")
    }

    func testTapped() {
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        sleep(1)
        dictate()
        app.buttons["composer.send"].tap()
        checkSent("dictated after a tap")
    }

    func testPlain() {
        dictate()
        app.buttons["composer.send"].tap()
        checkSent("dictated")
    }

    func testTyped() {
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        field.typeText("typed")
        app.buttons["composer.send"].tap()
        checkSent("typed")
    }

    /// Stop, then Send.
    func testStopped() {
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        sleep(1)
        dictate()
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(2)
        XCTAssertTrue(keyboard.exists, "Stop didn't give the field its focus back")
        app.buttons["composer.send"].tap()
        checkSent("stopped, then sent")
    }
}
