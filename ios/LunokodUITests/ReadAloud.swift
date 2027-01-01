import XCTest

/// An answer read aloud: the button under it, pause and stop, and on in the background. No server: -demoAnswer. Without sound: the simulator plays on the Mac.
/// What was said when is in the app's log ("aloud: 3/12 said, app 2": 2 is the background).
final class ReadAloud: XCTestCase {
    @MainActor func testReads() throws {
        let app = XCUIApplication()
        app.launchArguments = ["-demoAnswer", "text", "-demoAnswerBefore", "1", "-demoAnswerLength", "500", "-demoAloudMute", "YES"]
        app.launch()
        let read = app.buttons.matching(identifier: "answer.aloud").element(boundBy: 1)
        XCTAssertTrue(read.waitForExistence(timeout: 30))
        read.tap()
        let pause = app.buttons["aloud.pause"], stop = app.buttons["aloud.stop"]
        XCTAssertTrue(pause.waitForExistence(timeout: 5))
        XCTAssertEqual(pause.label, "Pause")
        shot("reads")
        pause.tap()
        XCTAssertTrue(app.buttons["aloud.pause"].wait(for: \.label, toEqual: "Go on reading", timeout: 3))
        read.tap()
        XCTAssertTrue(app.buttons["aloud.pause"].wait(for: \.label, toEqual: "Pause", timeout: 3))
        XCUIDevice.shared.press(.home)
        sleep(20)
        app.activate()
        if stop.waitForExistence(timeout: 3) { stop.tap() }
        XCTAssertTrue(stop.waitForNonExistence(timeout: 5))
        XCTAssertEqual(read.label, "Read aloud")
    }

    @MainActor private func shot(_ name: String) {
        let png = XCUIScreen.main.screenshot().pngRepresentation
        if let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] { try? png.write(to: URL(fileURLWithPath: dir + "/\(name).png")) }
    }
}
