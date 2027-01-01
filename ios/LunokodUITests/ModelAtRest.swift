import XCTest

/// The model picked without the keyboard: one tap in the resting box, the panel, and the box stays closed. Then a tap on the words
/// opens the keyboard as ever, and the same button goes to its row. No model is called. LUNOKOD_CHAT=<a Claude chat that isn't at
/// work>; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class ModelAtRest: XCTestCase {
    func testTap() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let ru = env["LUNOKOD_RU"] != nil
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let model = app.buttons["composer.model"], field = app.textFields["composer.field"], mic = app.buttons["composer.mic"]
        XCTAssertTrue(model.waitForExistence(timeout: 20))
        sleep(3)
        Tasks.shot(app, "rest")
        XCTAssertEqual(app.buttons.matching(identifier: "composer.model").count, 1)
        XCTAssertGreaterThanOrEqual(model.frame.height, 43)
        XCTAssertGreaterThanOrEqual(mic.frame.minX - model.frame.maxX, 10, "too near the microphone")
        let rest = model.frame

        model.tap()
        XCTAssertTrue(app.buttons["model.done"].waitForExistence(timeout: 5), "no panel")
        XCTAssertFalse(app.keyboards.firstMatch.exists, "the keyboard came with the panel")
        sleep(1)
        Tasks.shot(app, "panel")
        if app.buttons["model.row"].firstMatch.exists { ModelPanel.pick(app, nil, model.label.hasPrefix("Haiku") ? "Sonnet" : "Haiku") }
        else { app.buttons["model.done"].tap() } // the stand-in for Claude (tools/claude-mock.py) names no models
        XCTAssertTrue(app.buttons["model.done"].waitForNonExistence(timeout: 5))
        sleep(2)
        XCTAssertFalse(app.keyboards.firstMatch.exists, "the keyboard came after the panel")
        XCTAssertEqual(model.frame.midY, rest.midY, accuracy: 2, "the box didn't stay closed")
        Tasks.shot(app, "picked")

        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        sleep(2)
        XCTAssertLessThan(model.frame.minX, 80, "not in its row")
        Tasks.shot(app, "typing")
        app.swipeDown()
        sleep(2)
        XCTAssertEqual(model.frame.midY, rest.midY, accuracy: 2)
        Tasks.shot(app, "back")
    }
}
