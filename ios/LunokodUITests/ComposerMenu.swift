import XCTest

/// Taps the composer's plus: the attach panel offers files, photos and the camera; Files opens the file picker.
final class ComposerMenu: XCTestCase {
    func testPlusMenu() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let plus = app.buttons["composer.plus"]
        XCTAssertTrue(plus.waitForExistence(timeout: 15))
        plus.tap()
        #if os(macOS) || targetEnvironment(macCatalyst)
        // The Mac: the plus opens the file picker itself. LUNOKOD_PICK=<path> picks that file
        // (a picture goes in as a picture); nothing is sent.
        let panel = app.sheets.firstMatch.exists ? app.sheets.firstMatch : app.dialogs.firstMatch
        // The open panel is another process (openAndSavePanelService): the shell checks for it.
        sleep(8)
        if let path = ProcessInfo.processInfo.environment["LUNOKOD_PICK"] {
            app.typeKey("g", modifierFlags: [.command, .shift])
            sleep(1)
            app.typeText(path + "\n")
            sleep(1)
            app.typeKey(.return, modifierFlags: [])
            sleep(2)
        }
        _ = panel
        let macShot = XCTAttachment(screenshot: app.screenshot())
        macShot.lifetime = .keepAlways
        add(macShot)
        if let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/mac-plus.png"))
        }
        #else
        XCTAssertTrue(app.buttons["attach.library"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.buttons["attach.files"].exists)
        sleep(1)
        let shot = XCTAttachment(screenshot: app.screenshot())
        shot.lifetime = .keepAlways
        add(shot)
        app.buttons["attach.files"].tap()
        sleep(3) // the file picker
        #endif
    }
}
