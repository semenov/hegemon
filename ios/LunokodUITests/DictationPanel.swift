import XCTest

/// Dictation in the composer's box: the cross drops what was said, Stop puts it into the field.
/// TEST_RUNNER_LUNOKOD_CHAT=<id>, TEST_RUNNER_LUNOKOD_WAV=<16 kHz mono wav, 25 s or more>.
final class DictationPanel: XCTestCase {
    /// The words go where the cursor is.
    func testCursor() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", env["LUNOKOD_WAV"] ?? ""]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        sleep(1)
        field.typeKey("a", modifierFlags: .command) // what an earlier run left
        field.typeText("one two")
        for _ in 0..<4 { field.typeKey(.leftArrow, modifierFlags: []) } // before " two"
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(app.buttons["dictation.discard"].waitForExistence(timeout: 5))
        sleep(6)
        if let dir = env["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("cursor.png"))
        }
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(app.buttons["dictation.discard"].waitForNonExistence(timeout: 30))
        sleep(1)
        let got = field.value as? String ?? ""
        print("CURSOR: \(got)")
        XCTAssertTrue(got.hasPrefix("one ") && got.hasSuffix(" two") && got.count > 15, got)
    }

    /// What's selected gives way to the words.
    func testSelected() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", env["LUNOKOD_WAV"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        sleep(1)
        field.typeKey("a", modifierFlags: .command)
        field.typeText("wrong right")
        // A double tap selects the word and brings up the Copy/Paste menu, as a finger does.
        field.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5)).withOffset(CGVector(dx: 30, dy: 0)).doubleTap()
        sleep(1)
        shot("selected1")
        app.buttons["composer.mic"].tap()
        sleep(1)
        shot("selected2")
        XCTAssertTrue(app.buttons["dictation.discard"].waitForExistence(timeout: 5))
        sleep(3)
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(app.buttons["dictation.discard"].waitForNonExistence(timeout: 30))
        sleep(1)
        let all = field.value as? String ?? ""
        print("SELECTED: \(all)")
        XCTAssertFalse(all.contains("wrong") || !all.hasSuffix(" right") || all.count < 15, all)
    }

    func testPanel() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", env["LUNOKOD_WAV"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() } // notifications, after a fresh install
        let mic = app.buttons["composer.mic"]
        XCTAssertTrue(mic.waitForExistence(timeout: 10))
        let field = app.textFields["composer.field"]
        let empty = field.value as? String
        let discard = app.buttons["dictation.discard"]

        shot("composer-rest")
        if empty == nil || empty == "Message" {
            XCTAssertFalse(app.buttons["composer.send"].exists, "nothing to send: the mic is alone")
        }

        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(6)
        shot("dictation1")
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
        app.buttons["composer.mic"].tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
        shot("dictation3")
        XCTAssertNotEqual(field.value as? String, empty)
        XCTAssertGreaterThan((field.value as? String ?? "").count, 20)
    }
}
