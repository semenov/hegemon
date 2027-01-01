import XCTest

/// The example without a computer (docs/example.md), from the first screen of an app that's tied to none. TEST_RUNNER_LUNOKOD_SHOTS=<folder> for pictures, LUNOKOD_RU=1.
final class ExampleLook: XCTestCase {
    private var app: XCUIApplication!
    private var n = 0

    private func shot(_ name: String) {
        n += 1
        guard let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] else { return }
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(n)-\(name).png"))
    }
    private func any(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    @MainActor func testWalk() throws {
        continueAfterFailure = false
        let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil
        app = XCUIApplication()
        app.launchArguments = ["-startAtList", "YES"] + (ru ? ["-AppleLanguages", "(ru)"] : [])
        app.launch()
        XCTAssertTrue(any("pair.example").waitForExistence(timeout: 20))
        shot("first")
        any("pair.example").tap()
        XCTAssertTrue(any("example.close").waitForExistence(timeout: 5))
        let bakery = any("row.bakery")
        sleep(2)
        shot("list")
        for _ in 0..<4 where !(bakery.exists && bakery.isHittable) { app.swipeUp(); sleep(1) }
        shot("projects")
        bakery.tap()
        let field = any("composer.field")
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        sleep(1)
        shot("chat")
        app.swipeDown(); app.swipeDown(); sleep(1)
        shot("chat-above")
        field.tap()
        field.typeText(ru ? "Покрась кнопку в зелёный" : "Paint the button green")
        any("composer.send").tap()
        sleep(4)
        shot("answer")
        sleep(14)
        shot("done")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
        any("list.settings").tap(); sleep(2)
        shot("settings")
        app.swipeDown(velocity: .fast); sleep(1)
        for _ in 0..<3 { app.swipeDown() }
        // A page over the list has the bar too, and the example is closed from there.
        app.staticTexts[ru ? "Отправить три коммита на GitHub" : "Send three commits to GitHub"].firstMatch.tap()
        sleep(2)
        shot("permission")
        any("example.close").tap()
        XCTAssertTrue(any("pair.example").waitForExistence(timeout: 5))
        sleep(1)
        shot("closed")
    }
}
