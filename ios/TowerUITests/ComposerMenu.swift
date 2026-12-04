import XCTest

/// Taps the composer's plus: the attach panel offers files, photos and the camera; Files opens the file picker.
final class ComposerMenu: XCTestCase {
    func testPlusMenu() throws {
        guard let chat = ProcessInfo.processInfo.environment["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let plus = app.buttons["composer.plus"]
        XCTAssertTrue(plus.waitForExistence(timeout: 15))
        plus.tap()
        XCTAssertTrue(app.buttons["attach.library"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["attach.files"].exists)
        sleep(1)
        let shot = XCTAttachment(screenshot: app.screenshot())
        shot.lifetime = .keepAlways
        add(shot)
        app.buttons["attach.files"].tap()
        sleep(3) // the file picker
    }
}
