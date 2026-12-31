import XCTest

/// The example without a computer (docs/example.md), from the first screen of an app that's tied to none. TEST_RUNNER_TOWER_SHOTS=<folder> for pictures, TOWER_RU=1.
final class ExampleLook: XCTestCase {
    private var app: XCUIApplication!
    private var n = 0

    private func shot(_ name: String) {
        n += 1
        guard let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] else { return }
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(n)-\(name).png"))
    }
    private func any(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    @MainActor func testWalk() throws {
        continueAfterFailure = false
        let ru = ProcessInfo.processInfo.environment["TOWER_RU"] != nil
        app = XCUIApplication()
        app.launchArguments = ["-startAtList", "YES"] + (ru ? ["-AppleLanguages", "(ru)"] : [])
        app.launch()
        XCTAssertTrue(any("pair.example").waitForExistence(timeout: 20))
        shot("first")
        any("pair.example").tap()
        XCTAssertTrue(any("example.close").waitForExistence(timeout: 5))
        let bakery = app.staticTexts["bakery"].firstMatch
        XCTAssertTrue(bakery.waitForExistence(timeout: 5))
        sleep(1)
        shot("list")
        bakery.tap()
        let field = app.textViews.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        sleep(1)
        shot("chat")
        app.swipeDown(); app.swipeDown(); sleep(1)
        shot("chat-above")
        field.tap()
        field.typeText(ru ? "Покрась кнопку в зелёный" : "Paint the button green")
        any("composer.send").tap()
        sleep(3)
        shot("answer")
        sleep(12)
        shot("done")
        any("example.close").tap()
        XCTAssertTrue(any("pair.example").waitForExistence(timeout: 5))
        shot("closed")
    }
}
