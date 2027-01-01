import XCTest

/// Opens the attach panel, picks two of the latest photos and adds them to the composer.
/// LUNOKOD_SHOTS=<dir> saves screenshots there.
final class AttachPanel: XCTestCase {
    func testAttach() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let plus = app.buttons["composer.plus"]
        XCTAssertTrue(plus.waitForExistence(timeout: 15))
        sleep(2)
        plus.tap()
        XCTAssertTrue(app.buttons["attach.files"].waitForExistence(timeout: 5))
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow Full Access"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        shot("attach1")
        let photos = app.buttons.matching(identifier: "attach.photo")
        XCTAssertTrue(photos.firstMatch.waitForExistence(timeout: 5))
        // Held: the picture shows; let go: it's gone (a screenshot mid-press runs on another thread).
        let shooter = Thread {
            Thread.sleep(forTimeInterval: 1.0)
            if let dir = env["LUNOKOD_SHOTS"] {
                try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("attach-preview.png"))
            }
        }
        shooter.start()
        photos.element(boundBy: 2).press(forDuration: 2)
        shot("attach-released")
        photos.element(boundBy: 2).tap()
        photos.element(boundBy: 1).tap()
        photos.element(boundBy: 0).tap()
        shot("attach2")
        app.buttons["attach.add"].tap()
        sleep(1)
        shot("attach3")
    }
}
