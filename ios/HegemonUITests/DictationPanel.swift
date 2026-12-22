import XCTest

/// Dictation's panel: the cross drops what was said, Stop puts it into the field.
/// TEST_RUNNER_TOWER_CHAT=<id>, TEST_RUNNER_TOWER_WAV=<16 kHz mono wav, 25 s or more>.
final class DictationPanel: XCTestCase {
    func testPanel() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? "", "-demoDictateFile", env["TOWER_WAV"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() } // notifications, after a fresh install
        let mic = app.buttons["composer.mic"]
        XCTAssertTrue(mic.waitForExistence(timeout: 10))
        let field = app.textFields.firstMatch
        let empty = field.value as? String
        let discard = app.buttons["dictation.discard"]

        shot("composer-rest")
        if empty == nil || empty == "Message Claude" {
            XCTAssertFalse(app.buttons["composer.send"].exists, "nothing to send: the mic is alone")
        }

        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(2)
        let noise = app.buttons["dictation.noise"]
        noise.tap()
        let reduce = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Reduce background'")).firstMatch
        XCTAssertTrue(reduce.waitForExistence(timeout: 3), app.debugDescription)
        reduce.tap()
        sleep(1)
        noise.tap()
        sleep(1)
        shot("dictation-noise")
        XCTAssertTrue(app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Microphone mode'")).firstMatch.exists)
        reduce.tap() // off again
        sleep(2)
        shot("dictation1")
        XCTAssertEqual(field.value as? String, empty, "the field stays as it was while dictating")
        discard.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 5))
        XCTAssertEqual(field.value as? String, empty)

        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(19) // more lines than fit: a pull brings the older ones back
        let heard = app.descendants(matching: .any)["dictation.text"].firstMatch
        heard.swipeDown(velocity: .slow)
        sleep(1)
        shot("dictation2")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
        shot("dictation3")
        XCTAssertNotEqual(field.value as? String, empty)
        XCTAssertGreaterThan((field.value as? String ?? "").count, 20)
    }
}
