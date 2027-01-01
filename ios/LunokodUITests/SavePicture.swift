import XCTest

/// Opens the first picture in an answer full screen and saves it to the photo library (allows
/// the permission alert if it comes). LUNOKOD_SHOTS=<dir> saves screenshots there.
final class SavePicture: XCTestCase {
    func testSave() throws {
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
        let picture = app.buttons["answer.picture"].firstMatch
        XCTAssertTrue(picture.waitForExistence(timeout: 20))
        picture.tap()
        let save = app.buttons["viewer.save"]
        XCTAssertTrue(save.waitForExistence(timeout: 5))
        shot("save0")
        addUIInterruptionMonitor(withDescription: "photos") { alert in
            for label in ["Allow", "Allow Access", "OK"] where alert.buttons[label].exists {
                alert.buttons[label].tap()
                return true
            }
            return false
        }
        save.tap()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        for label in ["Allow", "Allow Access", "OK"] where springboard.buttons[label].waitForExistence(timeout: 2) {
            springboard.buttons[label].tap()
            break
        }
        sleep(3)
        shot("save1")
        XCTAssertFalse(save.isEnabled, "\(app.debugDescription)")
    }
}
